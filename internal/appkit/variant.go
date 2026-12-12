package appkit

import (
	"fmt"
	"net/http"
	"sort"
	"strings"

	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/kalandramo/bald/api"
	bootstrapv1 "github.com/kalandramo/bald/bconf/gen/go/bootstrap/v1"
)

// variantProjection 把变体声明规范化为计划字段：Name 必填、重复 Name 报错
// （一个身份不能描述两个变体），When 与 BuildTags 合并为唯一表达式、按当前
// 二进制的构建约束求值出 Active；说明为空时补默认 Detail（说明必须能独立
// 读懂）。最终顺序由 Plan 收尾统一排序（置换不变）。
func variantProjection(vs []api.VariantDecl) ([]api.VariantDecl, error) {
	if len(vs) == 0 {
		return nil, nil
	}
	seen := make(map[string]bool, len(vs))
	out := make([]api.VariantDecl, 0, len(vs))
	for _, v := range vs {
		if v.Name == "" {
			return nil, fmt.Errorf("appkit: variant declaration requires a Name")
		}
		if seen[v.Name] {
			return nil, fmt.Errorf("appkit: variant %q declared twice", v.Name)
		}
		seen[v.Name] = true
		when, err := canonicalWhen(v)
		if err != nil {
			return nil, err
		}
		active, err := EvaluateBuildConstraint(when)
		if err != nil {
			return nil, fmt.Errorf("appkit: variant %q: %w", v.Name, err)
		}
		detail := v.Detail
		if detail == "" {
			if when == "" {
				detail = "variant declared in AppSpec.variants (unconditional)"
			} else {
				detail = "build-tag variant declared in AppSpec.variants (when: " + when + ")"
			}
		}
		out = append(out, api.VariantDecl{
			Name:      v.Name,
			When:      when,
			BuildTags: append([]string(nil), v.BuildTags...),
			Detail:    detail,
			Effects:   v.Effects,
			Active:    active,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// canonicalWhen 把 When/BuildTags 两种声明形式归一为唯一表达式：两者互斥，
// BuildTags 以 && 连接；结果必须是 go/build/constraint 能解析的表达式。
// 空表达式 = 无条件（仅手写声明可达；生成物由 Gate1 要求条件非空）。
func canonicalWhen(v api.VariantDecl) (string, error) {
	when := strings.TrimSpace(v.When)
	if when != "" && len(v.BuildTags) > 0 {
		return "", fmt.Errorf("appkit: variant %q declares both When and BuildTags (use When; BuildTags is join-by-&& sugar)", v.Name)
	}
	if when == "" && len(v.BuildTags) > 0 {
		tags := make([]string, 0, len(v.BuildTags))
		for _, t := range v.BuildTags {
			if t = strings.TrimSpace(t); t == "" {
				return "", fmt.Errorf("appkit: variant %q has an empty build tag", v.Name)
			}
			tags = append(tags, t)
		}
		when = strings.Join(tags, " && ")
	}
	if when == "" {
		return "", nil
	}
	if _, err := EvaluateBuildConstraint(when); err != nil {
		return "", fmt.Errorf("appkit: variant %q: %w", v.Name, err)
	}
	return when, nil
}

// rejectAmbientVariants 拒绝用手写 ambient 重复描述已声明的变体：声明面
// 只有一套身份空间（I11）——变体进计划就不能再有 ambient 旁白，否则同一
// 分叉会出现两种口径（声明增量 vs 注入说明）。
func rejectAmbientVariants(ambients []api.Ambient, vs []api.VariantDecl) error {
	if len(ambients) == 0 || len(vs) == 0 {
		return nil
	}
	declared := make(map[string]bool, len(vs))
	for _, v := range vs {
		declared[v.Name] = true
	}
	for _, a := range ambients {
		name, ok := strings.CutPrefix(a.Name, "variant:")
		if ok && declared[name] {
			return fmt.Errorf("appkit: variant %q is declared in AppSpec.variants; remove the WithAmbient(%q) escape (declared variants carry their effects in the plan)", name, a.Name)
		}
	}
	return nil
}

// variantPlan 是生效变体的计划视图：组件名→变体名（节点来源）、路由清单与
// 诊断。由 applyVariantEffects 产出，planFrom 消费；未生效变体只在
// VariantDecls 里出现，不产生节点/路由。
type variantPlan struct {
	variants   []api.VariantDecl
	components map[string]string
	routes     []api.Route
	// wraps 是命中变体的 HTTP 包装函数（声明序）。只登记、不在这里套用：
	// 推导阶段（--plan / doctor）也可能走到这里，而契约钩子形态下 handler 尚未
	// 求值——套 nil 会把 panic 留给启动后的第一个请求。构建阶段把这份清单按序
	// 套到最终 handler 上（见 buildFromPlan）。
	wraps    []func(http.Handler) http.Handler
	warnings []api.Diagnostic
}

// variantState 记录「效果已并入 Decl」的第一次应用结果：运行期配置变更重算
// 计划会对同一份 Decl 重复调用 applyVariantEffects，组件与 HTTP 包装不能装
// 两遍；补丁则每次重放（契约被重载后仍须生效，同值改写是幂等的）。
type variantState struct {
	plan    *variantPlan
	patches []api.VariantPatch
}

// applyVariantEffects 把变体声明并入装配：校验声明与实现的对账（I12），把
// 生效变体的组件、路由、契约补丁落到 Decl/cfg，并返回计划视图。
//
// 它会原地改写传进来的 d/cfg——这是**有意的**：调用方（derivePlan）交出来的两份
// 都是它自己持有的副本（声明副本 d 与有效配置 eff），不是调用方给 App 的原始
// 声明与快照。于是本函数的写入不会外溢到 planInputs，「同一份快照可反复推导」
// 由那个边界保证，而不是靠这里小心行事（位于 Compile/assemble 的装配前处理段，
// 与 composeDomainServices 同层）。
func applyVariantEffects(d *api.Decl, cfg *bootstrapv1.BootstrapConfig, base *variantState) (*variantPlan, *variantState, error) {
	vs, err := variantProjection(d.Variants)
	if err != nil {
		return nil, nil, err
	}
	if base != nil {
		// 二次调用（配置热更重算）：契约可能被重载，补丁重放；组件/包装只应用
		// 一次。基线原样返回（住在 App.variantBase，不污染纯数据声明）。
		if err := replayVariantPatches(cfg, base.patches); err != nil {
			return nil, base, err
		}
		return base.plan, base, nil
	}

	vp := &variantPlan{variants: vs, components: map[string]string{}}
	if len(vs) == 0 && len(d.VariantImpls) == 0 {
		st := &variantState{plan: vp}
		return vp, st, nil
	}

	if err := validateVariantEffects(vs, cfg); err != nil {
		return nil, nil, err
	}

	byName := make(map[string]api.VariantDecl, len(vs))
	for _, v := range vs {
		byName[v.Name] = v
	}
	impls := make(map[string]api.VariantImpl, len(d.VariantImpls))
	for _, impl := range d.VariantImpls {
		if impl.Name == "" {
			return nil, nil, fmt.Errorf("appkit: variant implementation requires a Name")
		}
		if _, ok := impls[impl.Name]; ok {
			return nil, nil, fmt.Errorf("appkit: variant %q implementation registered twice", impl.Name)
		}
		decl, ok := byName[impl.Name]
		if !ok {
			return nil, nil, fmt.Errorf("appkit: variant %q implementation is not declared (add it to AppSpec.variants)", impl.Name)
		}
		if !decl.Active {
			// I12：编译进来的实现必须与声明的条件一致——不一致就是 //go:build
			// 约束漂移，让装配与声明各说各话。
			return nil, nil, fmt.Errorf("appkit: variant %q implementation is compiled in but its condition %q is false; the //go:build constraint has drifted from the declaration", impl.Name, api.VariantWhenLabel(decl))
		}
		impls[impl.Name] = impl
	}

	patches := map[string]variantPatchOwner{}
	var applied []api.VariantPatch
	for _, v := range vs {
		if !v.Active {
			continue
		}
		impl, hasImpl := impls[v.Name]
		eff := v.Effects

		// 组件：声明的名字与实现提供的组件必须一一对应。
		if len(eff.Components) > 0 {
			if !hasImpl {
				return nil, nil, fmt.Errorf("appkit: variant %q declares %d component(s) but no implementation is compiled in", v.Name, len(eff.Components))
			}
			have := make(map[string]api.Component, len(impl.Components))
			for _, c := range impl.Components {
				have[c.Name()] = c
			}
			for _, c := range eff.Components {
				comp, ok := have[c.Name]
				if !ok {
					return nil, nil, fmt.Errorf("appkit: variant %q declares component %q but the implementation does not provide it (I12: declaration and implementation must agree)", v.Name, c.Name)
				}
				delete(have, c.Name)
				if prev, ok := vp.components[c.Name]; ok {
					return nil, nil, fmt.Errorf("appkit: component %q is added by both variant %q and %q; component names are plan node identities", c.Name, prev, v.Name)
				}
				vp.components[c.Name] = v.Name
				d.Components = append(d.Components, comp)
			}
			if extra := sortedComponentNames(have); len(extra) > 0 {
				return nil, nil, fmt.Errorf("appkit: variant %q implementation provides undeclared component(s) %s (declare them in AppSpec.variants)", v.Name, strings.Join(extra, ", "))
			}
		} else if hasImpl && len(impl.Components) > 0 {
			return nil, nil, fmt.Errorf("appkit: variant %q implementation provides component(s) %s but the declaration lists none", v.Name, strings.Join(componentNames(impl.Components), ", "))
		}

		// 路由：声明与 WrapHTTP 必须成对；挂载点必须是 HTTP 面。
		if len(eff.Routes) > 0 {
			if !hasImpl || impl.WrapHTTP == nil {
				return nil, nil, fmt.Errorf("appkit: variant %q declares %d route(s) but the implementation provides no WrapHTTP", v.Name, len(eff.Routes))
			}
			if !hasHTTPFace(d) {
				return nil, nil, fmt.Errorf("appkit: variant %q declares REST routes but the app has no HTTP face (WithHTTP/WithHTTPContract)", v.Name)
			}
			// 包装只登记，不在这里套用——推导阶段 handler 可能尚未求值（契约钩子
			// 形态），构建阶段统一按登记序套到最终 handler 上。
			vp.wraps = append(vp.wraps, impl.WrapHTTP)
			for _, r := range eff.Routes {
				vp.routes = append(vp.routes, api.Route{
					Domain:  "variant:" + v.Name,
					Method:  strings.ToUpper(strings.TrimSpace(r.Method)),
					Path:    strings.TrimSpace(r.Path),
					RPC:     r.RPC,
					Variant: v.Name,
				})
			}
		} else if hasImpl && impl.WrapHTTP != nil {
			return nil, nil, fmt.Errorf("appkit: variant %q implementation wraps HTTP but the declaration lists no routes", v.Name)
		}

		// 实现自带的普通装配声明：能力面/Provider 等，按声明顺序末者胜。
		for _, opt := range impl.Opts {
			opt.Apply(d)
		}

		// 契约补丁：跨变体同一路径不同值即冲突（I4：不猜谁赢）。
		for _, p := range eff.Patches {
			if prev, ok := patches[p.Path]; ok && prev.value != p.Value {
				return nil, nil, fmt.Errorf("appkit: bootstrap field %q is patched to %q by variant %q and to %q by variant %q; two active variants cannot disagree",
					p.Path, prev.value, prev.variant, p.Value, v.Name)
			}
			patches[p.Path] = variantPatchOwner{variant: v.Name, value: p.Value}
			applied = append(applied, p)
		}
	}

	warns, err := applyVariantPatches(cfg, applied)
	if err != nil {
		return nil, nil, err
	}
	vp.warnings = warns
	return vp, &variantState{plan: vp, patches: applied}, nil
}

// replayVariantPatches 在二次应用时重放补丁（契约可能被配置热更重载）。
func replayVariantPatches(cfg *bootstrapv1.BootstrapConfig, patches []api.VariantPatch) error {
	_, err := applyVariantPatches(cfg, patches)
	return err
}

// variantPatchOwner 是补丁的归属（跨变体冲突检测用）。
type variantPatchOwner struct {
	variant string
	value   string
}

// validateVariantEffects 校验全部声明增量的形状（未命中也校验——声明面必须
// 自洽，否则命中那天才发现就晚了）。
func validateVariantEffects(vs []api.VariantDecl, cfg *bootstrapv1.BootstrapConfig) error {
	components := map[string]string{}
	for _, v := range vs {
		for _, c := range v.Effects.Components {
			if strings.TrimSpace(c.Name) == "" {
				return fmt.Errorf("appkit: variant %q declares a component with an empty name", v.Name)
			}
			if prev, ok := components[c.Name]; ok {
				return fmt.Errorf("appkit: component %q is declared by variant %q and %q", c.Name, prev, v.Name)
			}
			components[c.Name] = v.Name
		}
		for _, r := range v.Effects.Routes {
			method := strings.ToUpper(strings.TrimSpace(r.Method))
			if !httpRoutingMethods[method] {
				return fmt.Errorf("appkit: variant %q route method %q is not a supported HTTP method", v.Name, r.Method)
			}
			if err := validateRouteShape("variant:"+v.Name, method, strings.TrimSpace(r.Path)); err != nil {
				return err
			}
		}
		for _, p := range v.Effects.Patches {
			if strings.TrimSpace(p.Path) == "" {
				return fmt.Errorf("appkit: variant %q declares a patch with an empty path", v.Name)
			}
			// 路径必须在契约 schema 里可解析（值的存在性在生效时校验——未生效
			// 变体不改契约，但路径写错是声明错误，任何构建都该报）。
			if _, err := bootstrapStringField(cfg, p.Path); err != nil {
				return fmt.Errorf("appkit: variant %q patch: %w", v.Name, err)
			}
		}
	}
	return nil
}

// bootstrapStringField 按点路径解析契约里的字符串字段（返回当前值）。路径
// 不存在、中间节点缺失或末字段非字符串都是声明错误。
func bootstrapStringField(cfg *bootstrapv1.BootstrapConfig, path string) (protoreflect.FieldDescriptor, error) {
	if cfg == nil {
		return nil, fmt.Errorf("bootstrap config is nil")
	}
	parts := strings.Split(path, ".")
	m := cfg.ProtoReflect()
	for i, name := range parts {
		if !m.IsValid() {
			return nil, fmt.Errorf("bootstrap field %q: parent section is not set", path)
		}
		fd := m.Descriptor().Fields().ByName(protoreflect.Name(name))
		if fd == nil {
			return nil, fmt.Errorf("bootstrap field %q does not exist", path)
		}
		if i == len(parts)-1 {
			if fd.Kind() != protoreflect.StringKind {
				return nil, fmt.Errorf("bootstrap field %q is not a string field", path)
			}
			return fd, nil
		}
		if fd.Kind() != protoreflect.MessageKind || fd.IsList() {
			return nil, fmt.Errorf("bootstrap field %q is not a message section", path)
		}
		m = m.Get(fd).Message()
	}
	return nil, fmt.Errorf("bootstrap field %q does not exist", path)
}

// applyVariantPatches 把补丁写到契约：覆盖非空值必须给 Reason（产
// variant-patch 诊断），同值改写幂等。返回诊断（不是错误——覆盖是显式声明的
// 逃逸舱，可见但不阻断）。
func applyVariantPatches(cfg *bootstrapv1.BootstrapConfig, patches []api.VariantPatch) ([]api.Diagnostic, error) {
	var warns []api.Diagnostic
	for _, p := range patches {
		fd, err := bootstrapStringField(cfg, p.Path)
		if err != nil {
			return nil, err
		}
		m := cfg.ProtoReflect()
		parts := strings.Split(p.Path, ".")
		for _, name := range parts[:len(parts)-1] {
			m = m.Get(m.Descriptor().Fields().ByName(protoreflect.Name(name))).Message()
		}
		prev := m.Get(fd).String()
		if prev == p.Value {
			continue
		}
		if prev != "" && p.Reason == "" {
			return nil, fmt.Errorf("appkit: variant patch %q overrides existing value %q; provide a Reason", p.Path, prev)
		}
		m.Set(fd, protoreflect.ValueOfString(p.Value))
		if prev != "" {
			warns = append(warns, api.Diagnostic{
				Level:   api.DiagWarn,
				Code:    "variant-patch",
				Subject: p.Path,
				Message: fmt.Sprintf("variant patch overrides %q with %q (reason: %s)", prev, p.Value, p.Reason),
			})
		}
	}
	return warns, nil
}

func componentNames(cs []api.Component) []string {
	out := make([]string, 0, len(cs))
	for _, c := range cs {
		out = append(out, c.Name())
	}
	sort.Strings(out)
	return out
}

func sortedComponentNames(byName map[string]api.Component) []string {
	out := make([]string, 0, len(byName))
	for n := range byName {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
