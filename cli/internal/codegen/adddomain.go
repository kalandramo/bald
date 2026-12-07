// adddomain.go 承载 `bald add domain` 的一步加域逻辑（任务型命令面，Q2 候补 2）。
//
// 与 `bald gen domain --adopt` 完全同源——声明追加、proto 骨架、域产物重派生
// 都在本包既有实现上，`bald add domain` 把「给既有服务加一个域」压成一条命令：
//
//	bald add domain greet
//
// 它做三件事：
//
//  1. 在 appspec.json 追加一条 DomainSpec（name / proto_package / service /
//     go_package 全部按既定约定派生；声明了 roles 的树同步补进角色 domains
//     ——Gate1 要求两者并集恒等）；--http-only 域只追加声明、不落 proto。
//  2. 落一份 proto 服务骨架（与 bald gen proto 同一模板，写进既有 proto 根；
//     树还没有 proto 根时建 api/proto——buf 模块根与 gen domain 的扫描序都在
//     这里）。
//  3. 重跑 gen domain --adopt：域产物与清单重派生，域包声明值骨架 seeded
//     （已有 Domain 值的域包消费跳过）。
//
// 守卫（新服务的命令面对漂移要诚实）：
//   - 域名过 Gate1 形状（^[a-z][a-z0-9-]*$）、不与既有域重名；
//   - 目标树必须先 --check 干净——不在漂移的树上叠改动，报错指路 gen app --adopt；
//   - proto 文件已存在即拒绝（骨架只播种一次，既有文件归用户）。
//
// 派生约定：域名里的连字符在 proto 包名 / service 名 / Go 包段中剥掉
// （my-thing → mything.v1.MythingService、<module>/mythingv1）——proto 与 Go
// 的标识符都不收连字符；REST 段（plural，进 google.api.http 路径）保留原名。
package codegen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	appspecv1 "github.com/kalandramo/bald/bconf/gen/go/bald/appspec/v1"
	"github.com/kalandramo/bald/cli/internal/fsatomic"
)

// addDomainOptions 是 add domain 叶子命令的领域配置。
type addDomainOptions struct {
	Name     string // 位置参数：域名（Gate1 形状）
	Dir      string // --dir：项目根（含 appspec.json）
	Spec     string // --spec：AppSpec 路径（缺省 <dir>/appspec.json）
	Role     string // --role：服务该域的角色（roles 声明了多个时必填）
	HTTPOnly bool   // --http-only：纯 HTTP 域（不落 proto 骨架）
	Plural   string // --plural：REST 资源段（默认 <name>s；仅 service 域消费）
	NoBind   bool   // --no-bind：透传 gen domain——跳过注解派生绑定与路由清单（buf 不可用 / REST 面手写时的显式逃生口）

	ioStreams
}

func NewAddCommand(streams ioStreams) *cobra.Command {
	cmd := &cobra.Command{
		Use:              "add [command]",
		Short:            "向既有生成树追加声明（domain；与 gen 同一流水线）",
		TraverseChildren: true,
		SilenceUsage:     true,
		RunE:             func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(addDomainCmd(streams))
	return cmd
}

func addDomainCmd(streams ioStreams) *cobra.Command {
	o := &addDomainOptions{ioStreams: streams}
	cmd := &cobra.Command{
		Use:   "domain <name>",
		Short: "向 appspec.json 追加一个业务域并重派生域产物",
		Long: `在既有生成树（bald new / gen app 的产物）里声明一个新业务域，一步完成：
appspec.json 追加 DomainSpec → proto 服务骨架落盘 → gen domain --adopt 重派生
域产物与清单。跑完即可编译，业务逻辑写在 seeded 的域包骨架里。

派生（域名 my-thing 为例）：proto 包 mything.v1、service mything.v1.MythingService、
Go 域包 <module>/mythingv1、REST 段 /v1/<plural>。连字符在标识符中剥掉，URL 段
保留原名；派生结果全部可手改（声明与骨架归你维护）。

http_only 域（--http-only）不声明 proto service：只追加声明 + 派生域包骨架，
REST 面由域包手写。复杂形态（services 复数、deps、grpc 骨架）请手改声明后
跑 bald gen domain --adopt——add 只覆盖最常见的一条路。`,
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(_ *cobra.Command, args []string) error {
			o.Name = args[0]
			if err := o.Validate(); err != nil {
				return err
			}
			return o.Run()
		},
	}
	cmd.Flags().StringVar(&o.Dir, "dir", ".", "项目根（含 appspec.json 的生成树根；默认当前目录）")
	cmd.Flags().StringVar(&o.Spec, "spec", "", "AppSpec JSON 路径（默认 <dir>/appspec.json）")
	cmd.Flags().StringVar(&o.Role, "role", "", "服务该域的角色名（声明了多个 roles 时必填；单角色自动归入）")
	cmd.Flags().BoolVar(&o.HTTPOnly, "http-only", false, "纯 HTTP 域：不声明 proto service，不落 proto 骨架")
	cmd.Flags().StringVar(&o.Plural, "plural", "", "REST 资源段（默认 <name>s；仅 service 域消费）")
	cmd.Flags().BoolVar(&o.NoBind, "no-bind", false, "透传 gen domain：跳过注解派生的 gin 绑定与路由清单（REST 面手写或本机无 buf 时使用）")
	_ = cmd.MarkFlagFilename("spec", ".json")
	cmd.SetErr(streams.ErrOut)
	return cmd
}

func (o *addDomainOptions) Validate() error {
	if o.Dir == "" {
		o.Dir = "."
	}
	if o.Spec == "" {
		o.Spec = filepath.Join(o.Dir, "appspec.json")
	}
	if o.Plural == "" {
		o.Plural = o.Name + "s"
	}
	return nil
}

// addDomainNameRe 比 Gate1 的 nameShapeRe 更严：本刀不收连字符。gen domain 的
// convert/bind 产物以域名作 Go 标识符（var <Title>Actions 等），连字符域名会
// 产出非法 Go——那是 gen domain 的既有形状问题，add 不把它藏在自己的派生里；
// 修好标识符派生前，连字符域请手改 appspec.json 声明。
var addDomainNameRe = regexp.MustCompile(`^[a-z][a-z0-9]*$`)

// addSpecMutation 是声明追加的结果：改动落地前先整体算好，域产物派生失败时
// 不留半份改动（声明与 proto 同写、gen domain 失败即报错退出——树处于
// 「声明已加、产物已重派生」的一致态，重跑 add 会因重名拒绝，指引 gen domain --adopt）。
func (o *addDomainOptions) Run() error {
	if !addDomainNameRe.MatchString(o.Name) {
		return fmt.Errorf("domain name %q is not valid (must match %s; hyphenated domains are not scaffolded yet — declare them by hand in %s and run bald gen domain --adopt)", o.Name, addDomainNameRe, o.Spec)
	}
	raw, err := os.ReadFile(o.Spec)
	if err != nil {
		return fmt.Errorf("read AppSpec: %w (bald add works on a generated tree; start with bald new or bald gen app)", err)
	}
	as := &appspecv1.AppSpec{}
	if err := protojson.Unmarshal(raw, as); err != nil {
		return fmt.Errorf("parse AppSpec (protojson): %w", err)
	}
	module := as.GetMeta().GetModule()
	if module == "" {
		return fmt.Errorf("AppSpec has no meta.module (add works on a generated tree)")
	}
	for _, d := range as.GetDomains() {
		if d.GetName() == o.Name {
			return fmt.Errorf("domain %q is already declared in %s (rerun \"bald gen domain --spec %s --out %s --adopt\" to refresh its artifacts)",
				o.Name, o.Spec, o.Spec, o.Dir)
		}
	}

	// 角色归属：Gate1 要求 roles[].domains 并集恒等于 domains 全集，新域必须
	// 落进某个角色。单角色自动归入；多角色要 --role 指名（猜就是静默改部署面）。
	roles := as.GetMeta().GetRoles()
	roleIdx := -1
	switch len(roles) {
	case 0:
		// 单角色应用：domains 全集无需角色背书。
	case 1:
		roleIdx = 0
	default:
		if o.Role == "" {
			names := make([]string, 0, len(roles))
			for _, r := range roles {
				names = append(names, r.GetName())
			}
			return fmt.Errorf("app declares %d roles; pass --role <name> to pick which one serves domain %q (declared: %s)",
				len(roles), o.Name, strings.Join(names, ", "))
		}
		for i, r := range roles {
			if r.GetName() == o.Role {
				roleIdx = i
				break
			}
		}
		if roleIdx < 0 {
			return fmt.Errorf("--role %q is not declared in meta.roles", o.Role)
		}
	}

	// 前置守卫：目标树必须 --check 干净。在漂移的树上叠改动会让「声明的改动」
	// 与「树的漂移」混进一次 adopt，回滚时拆不开。
	var guardOut, guardErr bytes.Buffer
	if err := runGenAppSpec(o.Spec, o.Dir, false, true, false, ioStreams{Out: &guardOut, ErrOut: &guardErr}); err != nil {
		return fmt.Errorf("target tree is not clean; resolve drift first (bald gen app --spec %s --out %s --adopt): %w",
			o.Spec, o.Dir, err)
	}

	// 1) proto 骨架（service 域）。写进既有 proto 根（gen domain 扫描序第一个）；
	//    树还没有 proto 根时建 api/proto——它同时是 gen app 播种的 buf 模块根。
	seg := o.Name // 连字符已在形状门拒收：标识符段与域名同串
	if !o.HTTPOnly {
		root, err := protoRootFor(o.Dir)
		if err != nil {
			return err
		}
		content, err := renderTmpl("proto", protoTmpl, map[string]string{
			"Name":         seg,
			"Plural":       o.Plural,
			"GoPackage":    module + "/api/gen/go/" + seg + "/v1",
			"ProtoPackage": seg + ".v1",
		})
		if err != nil {
			return err
		}
		if err := writeGuarded(filepath.Join(o.Dir, root, o.Name+".proto"), content, owned, false, o.ioStreams); err != nil {
			return err
		}
	}

	// 2) 声明追加 + 角色补位，protojson 规整化写回（与 applyPresetOverrides 同一序列化）。
	d := &appspecv1.DomainSpec{GoPackage: module + "/" + seg + "v1"}
	if o.HTTPOnly {
		d.Name = o.Name
		d.HttpOnly = true
	} else {
		d.Name = o.Name
		d.ProtoPackage = seg + ".v1"
		d.Service = seg + ".v1." + title(seg) + "Service"
	}
	as.Domains = append(as.Domains, d)
	if roleIdx >= 0 {
		r := as.GetMeta().GetRoles()[roleIdx]
		r.Domains = append(r.GetDomains(), o.Name)
	}
	out, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(as)
	if err != nil {
		return fmt.Errorf("marshal AppSpec: %w", err)
	}
	if err := fsatomic.WriteFile(o.Spec, append(out, '\n'), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", o.Spec, err)
	}

	// 3) gen domain --adopt：域产物与清单重派生（proto Go 类型缺失时按树的
	//    buf 布局执行 proto 生成——缺 buf / 依赖时的报错由那一步给出修法）。
	do := &domainOptions{ioStreams: o.ioStreams, Spec: o.Spec, OutDir: o.Dir, Adopt: true, NoBind: o.NoBind}
	if err := do.Complete(); err != nil {
		return err
	}
	if err := do.Validate(); err != nil {
		return err
	}
	if err := do.Run(); err != nil {
		return err
	}

	// 4) gen app --adopt：appspec.manifest.json 记录的是 spec 文件哈希
	//   （buildManifest 的 Spec 字段），本命令改了 appspec.json，app 侧清单
	//   不刷新则 gen app --check 永远 dirty。clean 树上的 adopt 是确定性重算
	//   （domains.gen.go 与 gen domain 共用同一模板与标识，字节一致；其余
	//   owned 产物在 spec 未变段上同样是 no-op），只刷清单。
	if err := runGenAppSpec(o.Spec, o.Dir, true, false, false, o.ioStreams); err != nil {
		return fmt.Errorf("refresh app manifest: %w", err)
	}
	// 5) 收尾自验：两道门都干净才算加完——声明、proto、域产物、双清单同态。
	if err := runGenAppSpec(o.Spec, o.Dir, false, true, false, o.ioStreams); err != nil {
		return fmt.Errorf("post-check (gen app) failed after add: %w", err)
	}
	dc := &domainOptions{ioStreams: o.ioStreams, Spec: o.Spec, OutDir: o.Dir, Check: true, NoBind: o.NoBind}
	if err := dc.Complete(); err != nil {
		return err
	}
	if err := dc.Run(); err != nil {
		return fmt.Errorf("post-check (gen domain): %w", err)
	}

	if o.HTTPOnly {
		fmt.Fprintf(o.ioStreams.Out, "next: implement the %q domain (REST face is yours to write in %s/%sv1; the seeded domain.gen.go declares the appkit.Domain value)\n",
			o.Name, o.Dir, seg)
	} else {
		fmt.Fprintf(o.ioStreams.Out, "next: implement %sService in %s/%sv1 (skeleton seeded; add fields to api/proto/%s.proto then rerun \"bald gen domain --spec %s --adopt\"), then go mod tidy && go build ./...\n",
			seg, o.Dir, seg, o.Name, o.Spec)
	}
	return nil
}

// protoRootFor 返回 proto 骨架落盘的根：扫描序（api/proto、api/protos、proto）
// 里第一个已存在的目录；都没有则建 api/proto（gen app 播种的 buf 模块根）。
func protoRootFor(dir string) (string, error) {
	for _, r := range protoRoots {
		if fi, err := os.Stat(filepath.Join(dir, filepath.FromSlash(r))); err == nil && fi.IsDir() {
			return r, nil
		}
	}
	p := filepath.Join(dir, "api", "proto")
	if err := os.MkdirAll(p, 0o755); err != nil {
		return "", fmt.Errorf("create proto root api/proto: %w", err)
	}
	return "api/proto", nil
}
