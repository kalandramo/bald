// plan_cache.go 实现设计 §4.9 的计划缓存：启动期把当前计划按 (Role,
// InputHash) 记入缓存文件，doctor 读同一文件报告相对基线的节点级差异。
//
// 缓存**不是执行依据**：它只记录「上一次真实启动看到了什么计划」，供运维与
// CI 判断「这次装配相对上次变了什么」。因此读写失败一律降级——写失败记一条
// 告警、读失败在报告里给一行提示，绝不改变装配结果或启动成败。

package appkit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"time"

	"github.com/kalandramo/bald/log"
	"github.com/kalandramo/bald/pkg/appkit/api"
)

const (
	planCacheVersion = 1
	// planCacheMaxEntries 限制缓存条目数（不同 InputHash 的历次基线）；
	// 超出按记录时间丢弃最旧条目，文件不会无界增长。
	planCacheMaxEntries = 16
)

// planCacheFile 是缓存文件格式（entries 内每个 (Role, InputHash) 一条）。
type planCacheFile struct {
	Version int              `json:"version"`
	Entries []planCacheEntry `json:"entries"`
}

// planCacheEntry 是一次启动的计划基线。Plan 存整份计划：节点级对比需要
// DesiredHash 与依赖集合，只存哈希无法回答「变了什么」。
type planCacheEntry struct {
	Role       string    `json:"role,omitempty"`
	InputHash  string    `json:"inputHash"`
	PlanHash   string    `json:"planHash"`
	RecordedAt string    `json:"recordedAt"`
	Plan       *api.Plan `json:"plan"`
}

// RouteChange 是 REST 路由清单在两次计划之间的差异。路由是声明面的一部分
// （Q5：Domain.RouteTable → Plan.Routes），增删改同样改变运行期行为，不能在
// 基线对比里隐身——节点身份对比为空不代表「装配没变」。
type RouteChange struct {
	Domain  string `json:"domain"`
	Method  string `json:"method"`
	Path    string `json:"path"`
	RPC     string `json:"rpc,omitempty"`
	Added   bool   `json:"added,omitempty"`
	Removed bool   `json:"removed,omitempty"`
}

// DiagnosticChange 是计划诊断（告警/逃逸舱可见化）在两次计划之间的差异。
// 诊断不进装配拓扑，但 ambient 接线、覆盖裁决等变化同样值得运维看见。
type DiagnosticChange struct {
	Level   api.DiagnosticLevel `json:"level"`
	Code    string              `json:"code"`
	Subject string              `json:"subject,omitempty"`
	Message string              `json:"message"`
	Added   bool                `json:"added,omitempty"`
	Removed bool                `json:"removed,omitempty"`
}

// VariantChange 是构建变体声明（Q7：AppSpec.variants → Plan.Variants）在两次
// 计划之间的差异。变体声明面的增删、条件表达式改写与命中态（Active，由二进制
// 实际的构建约束求值决定）同样改变装配口径：同一份声明换一套 tag 构建就是
// 另一套接线，不能在基线对比里隐身。
type VariantChange struct {
	Name           string `json:"name"`
	When           string `json:"when,omitempty"`
	Active         bool   `json:"active,omitempty"`
	WhenChanged    bool   `json:"whenChanged,omitempty"`
	DetailChanged  bool   `json:"detailChanged,omitempty"`
	EffectsChanged bool   `json:"effectsChanged,omitempty"`
	ActiveChanged  bool   `json:"activeChanged,omitempty"`
	Added          bool   `json:"added,omitempty"`
	Removed        bool   `json:"removed,omitempty"`
}

// planCacheBaseline 是 doctor 对基线的对比结果（Err 非 nil 表示缓存不可读，
// 此时 Entry 为 nil——报告只给一行提示）。
type planCacheBaseline struct {
	Path         string
	Err          error
	Entry        *planCacheEntry
	InputChanged bool
	// PlanChanged 报告整份计划哈希是否变化——节点对比为空不等于计划未变
	//（命令式槽位、告警、段视图同样进 Hash）。
	PlanChanged bool
	Change      PlanChange
	Routes      []RouteChange
	Variants    []VariantChange
	Diagnostics []DiagnosticChange
}

// WithPlanCache 声明计划缓存文件路径（如 ".bald/plan-cache.json"）。启动期
// 经 Serve 记录当前计划为基线；doctor 读同一路径报告相对基线的新增/移除/
// 期望态变化。空路径（缺省）= 不落盘。缓存只作对比基线，读写失败不影响装配。
func WithPlanCache(path string) api.Option {
	return optionFunc(func(d *api.Decl) { d.PlanCache = path })
}

// recordPlanCache 把启动期计划记入缓存（best-effort：失败只告警）。在装配
// 成功后、Run 之前调用——记录的是即将生效的那份计划，而不是试算结果。
func (a *App) recordPlanCache(ctx context.Context, path string) {
	if path == "" {
		return
	}
	a.plan.mu.RLock()
	p := a.plan.current
	a.plan.mu.RUnlock()
	if p == nil {
		return
	}
	if err := writePlanCacheEntry(path, p, time.Now()); err != nil {
		// 缓存不是执行依据：只读工作目录等环境下写失败属预期，降级为 debug。
		log.Debug(ctx, "appkit: plan cache not written", "path", path, "error", err.Error())
	}
}

// writePlanCacheEntry 写入一条基线：同 (Role, InputHash) 覆盖，条目数超上限
// 丢弃最旧记录。写临时文件后 rename，避免半写文件被下次读取当成基线。
func writePlanCacheEntry(path string, p *api.Plan, now time.Time) error {
	if path == "" || p == nil {
		return nil
	}
	f, err := readPlanCacheFile(path)
	if err != nil {
		// 损坏/缺失的缓存不是错误源：视为无基线，整体重建。
		f = &planCacheFile{Version: planCacheVersion}
	}
	entry := planCacheEntry{
		Role:       p.Role,
		InputHash:  p.InputHash,
		RecordedAt: now.UTC().Format(time.RFC3339),
		Plan:       p,
	}
	// 摘要失败不落基线：空 PlanHash 会让两条都失败的记录互相「一致」（J4）。
	hash, err := p.Hash()
	if err != nil {
		return err
	}
	entry.PlanHash = hash
	idx := -1
	for i, e := range f.Entries {
		if e.Role == entry.Role && e.InputHash == entry.InputHash {
			idx = i
			break
		}
	}
	if idx >= 0 {
		f.Entries[idx] = entry
	} else {
		f.Entries = append(f.Entries, entry)
	}
	sort.SliceStable(f.Entries, func(i, j int) bool {
		return f.Entries[i].RecordedAt < f.Entries[j].RecordedAt
	})
	if len(f.Entries) > planCacheMaxEntries {
		f.Entries = f.Entries[len(f.Entries)-planCacheMaxEntries:]
	}
	f.Version = planCacheVersion

	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// readPlanCacheFile 读取缓存文件（不存在的错误原样返回，调用方区分处理）。
func readPlanCacheFile(path string) (*planCacheFile, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f := &planCacheFile{}
	if err := json.Unmarshal(b, f); err != nil {
		return nil, fmt.Errorf("appkit: plan cache %s: %w", path, err)
	}
	if f.Version != planCacheVersion {
		return nil, fmt.Errorf("appkit: plan cache %s: unsupported version %d (want %d)",
			path, f.Version, planCacheVersion)
	}
	return f, nil
}

// planAssemblyHash 是「装配声明」的投影哈希：节点 + 命令式槽位 + REST 路由
// 清单 + 构建变体声明。输入哈希、告警与段视图不在其中——它们各自有独立报告
// 面（input changed / warnings / segments），混进来会让无关配置改动被误报成
// 装配变化。路由进判据：域声明的 RouteTable 决定实际挂载的 REST 面，换一条
// 路径就是换运行期行为，不能因为「没有节点变化」被报成 plan unchanged。
// 变体同理（Q7 对账口径）：声明增删与命中态（Active，由二进制实际 -tags
// 决定）都进判据，否则「同一份 spec 换 tag 构建」会在缓存里显示未变。
func planAssemblyHash(p *api.Plan) (string, error) {
	if p == nil {
		return "", nil
	}
	q := api.Plan{Nodes: p.Nodes, Imperative: p.Imperative, Routes: p.Routes, Variants: p.Variants}
	return q.Hash()
}

// comparePlanCache 只读对比当前计划与基线：优先同 (Role, InputHash)，否则
// 取同 Role 最近一次记录（契约变化时仍能回答「装配变了什么」）。path 为空
// 或缓存不可读时返回带 Err 的基线——doctor 以一行提示呈现，不报错。
func comparePlanCache(path string, p *api.Plan) *planCacheBaseline {
	if path == "" {
		return nil
	}
	b := &planCacheBaseline{Path: path}
	f, err := readPlanCacheFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			b.Err = err
			return b
		}
		return b
	}
	var fallback *planCacheEntry
	for i := range f.Entries {
		e := &f.Entries[i]
		if e.Role != p.Role {
			continue
		}
		if e.InputHash == p.InputHash {
			b.Entry = e
			break
		}
		if fallback == nil || e.RecordedAt > fallback.RecordedAt {
			fallback = e
		}
	}
	if b.Entry == nil {
		b.Entry = fallback
	}
	if b.Entry == nil {
		return b
	}
	b.InputChanged = b.Entry.InputHash != p.InputHash
	// 输入与诊断（Warnings/Segments）另有自己的报告面；这里的 PlanChanged
	// 只回答「装配声明是否变了」——节点 + 命令式槽位 + 路由清单 + 变体投影。
	// 摘要失败按「变了」保守报出并带上错误——不能把无法比对说成未变（J4）。
	newHash, err1 := planAssemblyHash(p)
	oldHash, err2 := planAssemblyHash(b.Entry.Plan)
	switch {
	case err1 != nil || err2 != nil:
		b.PlanChanged = true
		if b.Err == nil {
			b.Err = errors.Join(err1, err2)
		}
	default:
		b.PlanChanged = oldHash != newHash
	}
	if b.Entry.Plan != nil {
		b.Change = diffPlan(b.Entry.Plan, p)
		b.Routes = diffRoutes(b.Entry.Plan, p)
		b.Variants = diffVariants(b.Entry.Plan, p)
	}
	b.Diagnostics = diffDiagnostics(b.Entry.Plan, p)
	return b
}

// diffRoutes 对比路由清单（按域名+方法+路径+RPC 身份），声明序不影响结果。
func diffRoutes(old, next *api.Plan) []RouteChange {
	var oldList, nextList []api.Route
	if old != nil {
		oldList = append(oldList, old.Routes...)
	}
	if next != nil {
		nextList = append(nextList, next.Routes...)
	}
	key := func(r api.Route) string {
		return r.Domain + "\x00" + r.Method + "\x00" + r.Path + "\x00" + r.RPC
	}
	sort.Slice(oldList, func(i, j int) bool { return key(oldList[i]) < key(oldList[j]) })
	sort.Slice(nextList, func(i, j int) bool { return key(nextList[i]) < key(nextList[j]) })
	var out []RouteChange
	i, j := 0, 0
	for i < len(oldList) || j < len(nextList) {
		switch {
		case j >= len(nextList) || (i < len(oldList) && key(oldList[i]) < key(nextList[j])):
			out = append(out, RouteChange{
				Domain: oldList[i].Domain, Method: oldList[i].Method,
				Path: oldList[i].Path, RPC: oldList[i].RPC, Removed: true,
			})
			i++
		case i >= len(oldList) || key(nextList[j]) < key(oldList[i]):
			out = append(out, RouteChange{
				Domain: nextList[j].Domain, Method: nextList[j].Method,
				Path: nextList[j].Path, RPC: nextList[j].RPC, Added: true,
			})
			j++
		default:
			i++
			j++
		}
	}
	return out
}

// diffVariants 对比构建变体声明（按 Name 身份，计划投影已按 Name 排序）。
// Added/Removed 携带变更后的（Removed 时为基准的）命中态；同名声明再按
// tags / detail / active 三项标注属性变化。
func diffVariants(old, next *api.Plan) []VariantChange {
	var oldList, nextList []api.VariantDecl
	if old != nil {
		oldList = old.Variants
	}
	if next != nil {
		nextList = next.Variants
	}
	oldIdx := make(map[string]api.VariantDecl, len(oldList))
	for _, v := range oldList {
		oldIdx[v.Name] = v
	}
	nextIdx := make(map[string]api.VariantDecl, len(nextList))
	for _, v := range nextList {
		nextIdx[v.Name] = v
	}
	names := make([]string, 0, len(oldIdx)+len(nextIdx))
	for n := range oldIdx {
		names = append(names, n)
	}
	for n := range nextIdx {
		if _, ok := oldIdx[n]; !ok {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var out []VariantChange
	for _, n := range names {
		o, hadOld := oldIdx[n]
		x, hasNew := nextIdx[n]
		switch {
		case !hadOld:
			out = append(out, VariantChange{
				Name: x.Name, When: x.When, Active: x.Active, Added: true,
			})
		case !hasNew:
			out = append(out, VariantChange{
				Name: o.Name, When: o.When, Active: o.Active, Removed: true,
			})
		default:
			whenChanged := o.When != x.When
			detailChanged := o.Detail != x.Detail
			effectsChanged := !reflect.DeepEqual(o.Effects, x.Effects)
			activeChanged := o.Active != x.Active
			if !whenChanged && !detailChanged && !effectsChanged && !activeChanged {
				continue
			}
			out = append(out, VariantChange{
				Name:           x.Name,
				When:           x.When,
				Active:         x.Active,
				WhenChanged:    whenChanged,
				DetailChanged:  detailChanged,
				EffectsChanged: effectsChanged,
				ActiveChanged:  activeChanged,
			})
		}
	}
	return out
}

// diffDiagnostics 对比计划诊断（按 Level+Code+Subject+Message 身份）。同一
// 诊断集合的声明序不影响结果。
func diffDiagnostics(old, next *api.Plan) []DiagnosticChange {
	var oldList, nextList []api.Diagnostic
	if old != nil {
		oldList = append(oldList, old.Warnings...)
	}
	if next != nil {
		nextList = append(nextList, next.Warnings...)
	}
	key := func(d api.Diagnostic) string {
		return string(d.Level) + "\x00" + d.Code + "\x00" + d.Subject + "\x00" + d.Message
	}
	sort.Slice(oldList, func(i, j int) bool { return key(oldList[i]) < key(oldList[j]) })
	sort.Slice(nextList, func(i, j int) bool { return key(nextList[i]) < key(nextList[j]) })
	var out []DiagnosticChange
	i, j := 0, 0
	for i < len(oldList) || j < len(nextList) {
		switch {
		case j >= len(nextList) || (i < len(oldList) && key(oldList[i]) < key(nextList[j])):
			out = append(out, DiagnosticChange{
				Level: oldList[i].Level, Code: oldList[i].Code,
				Subject: oldList[i].Subject, Message: oldList[i].Message, Removed: true,
			})
			i++
		case i >= len(oldList) || key(nextList[j]) < key(oldList[i]):
			out = append(out, DiagnosticChange{
				Level: nextList[j].Level, Code: nextList[j].Code,
				Subject: nextList[j].Subject, Message: nextList[j].Message, Added: true,
			})
			j++
		default:
			i++
			j++
		}
	}
	return out
}
