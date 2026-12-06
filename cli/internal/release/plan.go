package release

import (
	"encoding/json"
	"fmt"
	"github.com/kalandramo/bald/cli/internal/fsatomic"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
)

// PlanVersion 是计划文件的 schema 版本；字段结构变化时递增，旧计划会被拒绝。
// v3：新增 Deferred（发布自锁延期，见 toolHostDir 与 resolveToolHostLock）。
// v4：新增 HostDeferred（消费者形态的宿主归位延期，见 consumerUpdates）。
// v5：新增 Change.Api（导出面差分定级，见 apidiff.go）——旧计划里没有这个字段，
// 结论可能已被后续提交推翻，必须重算。
const PlanVersion = 5

// Plan 是一次发布计算的结果。Head 记录计算时的提交，tag 阶段用它判断
// HEAD 是否只多了「发布提交」（go.mod 归位 + CHANGELOG）以外的改动。
type Plan struct {
	Version     int              `json:"version"`
	Head        string           `json:"head"`
	GeneratedAt string           `json:"generated_at"`
	Changes     []Change         `json:"changes"`
	Consumers   []ConsumerUpdate `json:"consumers,omitempty"`
	// Deferred 是因「发布自锁」被推迟到下一批的模块（见 DeferredModule）。
	Deferred []DeferredModule `json:"deferred,omitempty"`
	// HostDeferred 是宿主形态之外、消费者形态的自锁延期（risk-review #57 补全）：
	// 工具宿主本轮不进批，但它的 require 指向批内模块的未发布版本。零 replace
	// 宿主同样不能由 sync 顶行（发布提交不含 tidy，go.sum 补不了哈希，后续
	// go run 即锁死），该行移出 Consumers 记在这里，tag 落地后走
	// go get+tidy 的单独 chore(deps) 归位（《多模块发布》2026-11-05 先例）。
	HostDeferred []RequireUpdate `json:"host_deferred,omitempty"`
}

// DeferredModule 是有发版提交、但被自动推迟出本批的模块。
//
// 触发条件（发布自锁，risk-review #57）：发布工具住在 cli module 里，四步流的
// 后两步（changelog/tag）仍要 `cd cli && go run ./cmd/bald` 执行。cli 按
// 零 replace 不变量（风险评审 §3.4）不能引用未发布版本——若 cli 与它依赖的
// 同批模块一起进批，sync 会把 cli 的 go.mod 升到「尚未打 tag」的版本，
// go.sum 随即缺哈希，后续每一步 go run 都编译失败，发布流程自锁。
// 历史先例（2026-11-07 批）是人工执行「bconf tag 落地后 cli 单独归位再发」；
// 本类型把该做法固化为计划期的自动延期：deferred 模块不进 Changes，
// sync/tag/changelog 都不动它；依赖的 tag 推送后重跑 plan，它自然进批。
type DeferredModule struct {
	Module  string          `json:"module"`
	Dir     string          `json:"dir"`
	Current string          `json:"current"`
	Next    string          `json:"next"`
	Tag     string          `json:"tag"`
	Blocks  []RequireUpdate `json:"blocks,omitempty"`
}

// toolHostDir 是发布工具的宿主 module（Taskfile 的四条 release-* 任务都在这里
// `go run`）。AGENTS.md 的硬约束：该目录的 go.mod 永远零 replace。
const toolHostDir = "cli"

// Change 是一个待发布模块：当前版本、下一版本与触发它的提交。
type Change struct {
	Module   string          `json:"module"`
	Dir      string          `json:"dir"`
	Current  string          `json:"current"`
	Next     string          `json:"next"`
	Tag      string          `json:"tag"`
	Bump     string          `json:"bump"` // initial/patch/minor/major
	Commits  []Commit        `json:"commits"`
	Requires []RequireUpdate `json:"requires,omitempty"`
	// Api 是提交类型之外的定级依据：导出面（非 internal、非测试）增删。
	// 为空表示本模块的对外 API 无变化，版本完全由提交类型决定。
	Api *ApiDelta `json:"api,omitempty"`
}

// Commit 是变更日志与版本推导的输入。
type Commit struct {
	Hash     string `json:"hash"`
	Subject  string `json:"subject"`
	Breaking bool   `json:"breaking,omitempty"`
	Type     string `json:"-"`
	// Migration 是提交正文里 `BREAKING CHANGE:` 之后的人读迁移说明。
	// 它只在 Breaking 时非空，且**只从提交正文取**——变更日志里的迁移段
	// 因此不可能与提交记录分叉（手写 CHANGELOG 会被下次发版覆盖）。
	Migration string `json:"migration,omitempty"`
}

// RequireUpdate 是发布前需要归位的一条内部依赖。
type RequireUpdate struct {
	Module string `json:"module"`
	From   string `json:"from"`
	To     string `json:"to"`
}

// ConsumerUpdate 是不进本轮 Changes、但需要随本轮发布归位内部依赖的模块：
// 消费者/演示程序（_example 与 examples），以及本次没有会触发发版提交的
// 可发布模块——它们的 go.mod 也要跟上新版本，否则 tidy 闸门报漂移。
type ConsumerUpdate struct {
	Module   string          `json:"module"`
	Dir      string          `json:"dir"`
	Requires []RequireUpdate `json:"requires"`
}

var conventionalPattern = regexp.MustCompile(`^([A-Za-z]+)(?:\([^)]*\))?(!)?:`)

// nonReleasingTypes 是只改文档/流程、不单独触发发布的提交类型。
var nonReleasingTypes = map[string]bool{
	"docs": true, "chore": true, "test": true, "tests": true,
	"ci": true, "style": true, "build": true,
}

// BuildPlan 计算自上次 tag 以来每个模块的下一版本，并为计划内模块列出
// 需要归位的内部依赖。
func (r *Repo) BuildPlan(now time.Time) (*Plan, error) {
	head, err := r.head()
	if err != nil {
		return nil, err
	}
	plan := &Plan{
		Version:     PlanVersion,
		Head:        head,
		GeneratedAt: now.UTC().Format(time.RFC3339),
	}

	for _, m := range r.Modules {
		if !m.Releasable {
			continue
		}
		commits, err := r.commitsFor(m)
		if err != nil {
			return nil, err
		}
		delta, err := r.apiDelta(m)
		if err != nil {
			return nil, err
		}
		bump, next := m.nextVersion(commits)
		// 提交类型说「不发版/只发 patch」而导出面真的动了，以导出面为准：
		// 版本要反映 API，而不是作者选的 commit type（见 apidiff.go 包内说明）。
		if apiBump := m.apiBump(delta); bumpRank(apiBump) > bumpRank(bump) {
			bump, next = apiBump, bumpVersion(m.Latest, apiBump)
		}
		if bump == "" {
			continue
		}
		change := Change{
			Module:  m.Path,
			Dir:     m.Dir,
			Current: m.Latest,
			Next:    next,
			Tag:     m.tagFor(next),
			Bump:    bump,
			Commits: commits,
			Api:     delta,
		}
		plan.Changes = append(plan.Changes, change)
	}

	byPath := make(map[string]*Change, len(plan.Changes))
	for i := range plan.Changes {
		byPath[plan.Changes[i].Module] = &plan.Changes[i]
	}
	for i := range plan.Changes {
		updates, err := r.requireUpdates(&plan.Changes[i], byPath)
		if err != nil {
			return nil, err
		}
		plan.Changes[i].Requires = updates
	}
	// 发布自锁检测（#57）：工具宿主模块与「同批未发布的依赖」不能同批进发布——
	// sync 会把它的 go.mod 推到未 tag 版本，后续 changelog/tag 步的 go run 因
	// go.sum 缺哈希编译失败。命中即整模块延期，本批其余模块对它的归位随之取消。
	if deferred, hit := r.toolHostSelfLock(plan, byPath); hit {
		delete(byPath, deferred.Module)
		kept := make([]Change, 0, len(plan.Changes))
		for _, c := range plan.Changes {
			if c.Module == deferred.Module {
				continue
			}
			kept = append(kept, c)
		}
		plan.Changes = kept
		for i := range plan.Changes {
			updates, err := r.requireUpdates(&plan.Changes[i], byPath)
			if err != nil {
				return nil, err
			}
			plan.Changes[i].Requires = updates
		}
		plan.Deferred = append(plan.Deferred, *deferred)
	}
	deferredDirs := make(map[string]bool, len(plan.Deferred))
	for _, d := range plan.Deferred {
		deferredDirs[d.Dir] = true
	}
	consumers, hostDeferred, err := r.consumerUpdates(byPath, deferredDirs)
	if err != nil {
		return nil, err
	}
	plan.Consumers = consumers
	plan.HostDeferred = hostDeferred
	return plan, nil
}

// toolHostSelfLock 判定工具宿主（toolHostDir）本轮进批是否锁死发布流程：
// 它的 go.mod require 了某个「同批待发模块的下一版本」，且该依赖没有指向
// 本地目录的 replace 兜底。命中时返回延期条目（Blocks 记录锁源依赖）。
func (r *Repo) toolHostSelfLock(plan *Plan, byPath map[string]*Change) (*DeferredModule, bool) {
	for _, c := range plan.Changes {
		if c.Dir != toolHostDir {
			continue
		}
		replaces, err := r.replaceTargets(toolHostDir)
		if err != nil {
			return nil, false // 读不了清单就不挡（宁可放行也不误延期）
		}
		var blocks []RequireUpdate
		for _, u := range c.Requires {
			if _, inBatch := byPath[u.Module]; inBatch && !replaces[u.Module] {
				blocks = append(blocks, u)
			}
		}
		if len(blocks) == 0 {
			return nil, false
		}
		return &DeferredModule{
			Module:  c.Module,
			Dir:     c.Dir,
			Current: c.Current,
			Next:    c.Next,
			Tag:     c.Tag,
			Blocks:  blocks,
		}, true
	}
	return nil, false
}

// replaceTargets 返回 dir 下 go.mod 所有 replace 左侧的 module 路径集合。
func (r *Repo) replaceTargets(dir string) (map[string]bool, error) {
	data, err := os.ReadFile(filepath.Join(r.Root, dir, "go.mod"))
	if err != nil {
		return nil, err
	}
	return parseReplaces(string(data)), nil
}

// parseReplaces 宽松行解析，覆盖单行 `replace A => B`、块内 `A => B` 与
// 带版本的 `A v1 => B v2`；只取左侧路径（是否有本地兜底按路径判断）。
func parseReplaces(src string) map[string]bool {
	out := map[string]bool{}
	inBlock := false
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if !inBlock && trimmed == "replace (" {
			inBlock = true
			continue
		}
		if inBlock && trimmed == ")" {
			inBlock = false
			continue
		}
		if strings.HasPrefix(trimmed, "replace ") {
			trimmed = strings.TrimPrefix(trimmed, "replace ")
		} else if !inBlock {
			continue
		}
		i := strings.Index(trimmed, "=>")
		if i <= 0 {
			continue
		}
		left := strings.Fields(trimmed[:i])
		if len(left) >= 1 {
			out[left[0]] = true
		}
	}
	return out
}

func (m *Module) tagFor(version string) string {
	if m.Dir == "." {
		return version
	}
	return m.Dir + "/" + version
}

// nextVersion 返回 bump 与下一版本；空 bump 表示本轮不发版。
func (m *Module) nextVersion(commits []Commit) (string, string) {
	if m.Latest == "" {
		if len(commits) == 0 {
			return "", ""
		}
		return "initial", "v0.1.0"
	}
	bump := classify(commits, m.Latest)
	if bump == "" {
		return "", ""
	}
	return bump, bumpVersion(m.Latest, bump)
}

// classify 取所有提交里最高的 bump 等级。同一模块只要有一个 feat 就是 minor；
// 纯 docs/chore 之类的提交不触发发布。
func classify(commits []Commit, current string) string {
	major, _, _ := parseVersion(current)
	bump := ""
	for _, c := range commits {
		var candidate string
		switch {
		case c.Breaking:
			if major >= 1 {
				candidate = "major"
			} else {
				candidate = "minor" // 0.x 的 breaking 由 minor 承载
			}
		case c.Type == "feat":
			candidate = "minor"
		case c.Type == "":
			candidate = "patch" // 非 Conventional 提交按普通改动处理
		case nonReleasingTypes[c.Type]:
			candidate = ""
		default:
			candidate = "patch"
		}
		if bumpRank(candidate) > bumpRank(bump) {
			bump = candidate
		}
	}
	return bump
}

func bumpRank(bump string) int {
	switch bump {
	case "major":
		return 3
	case "minor":
		return 2
	case "patch":
		return 1
	default:
		return 0
	}
}

// bumpVersion 只处理正式版本（vX.Y.Z）；模块 tag 约定不含预发布后缀。
func bumpVersion(version, bump string) string {
	major, minor, patch := parseVersion(version)
	switch bump {
	case "major":
		return fmt.Sprintf("v%d.0.0", major+1)
	case "minor":
		return fmt.Sprintf("v%d.%d.0", major, minor+1)
	default:
		return fmt.Sprintf("v%d.%d.%d", major, minor, patch+1)
	}
}

// parseVersion 解析 vX.Y.Z 为三段数字。AR-10：子目录 module 的 tag 形如
// "pkg/v1.2.3"——latestTag 返回的是完整 tag，剥掉目录前缀再剥 "v"，否则
// "pkg/v1" 段 Atoi 失败按 0 处理，feat 提交会算出 v0.3.0 的降级版本。
// 无法解析的段按 0 兜底（与既有行为一致）。
func parseVersion(version string) (major, minor, patch int) {
	v := version
	if i := strings.LastIndex(v, "/"); i >= 0 {
		v = v[i+1:]
	}
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	nums := make([]int, 3)
	for i := 0; i < len(parts) && i < 3; i++ {
		n, _ := strconv.Atoi(parts[i])
		nums[i] = n
	}
	return nums[0], nums[1], nums[2]
}

func compareVersion(a, b string) int {
	amaj, amin, apat := parseVersion(a)
	bmaj, bmin, bpat := parseVersion(b)
	switch {
	case amaj != bmaj:
		return amaj - bmaj
	case amin != bmin:
		return amin - bmin
	default:
		return apat - bpat
	}
}

// commitsFor 返回真正改动了本模块文件的提交（新到旧）。
//
// 先按目录取提交与文件列表，再用「最深 module」归属过滤：cobramcp/examples/*
// 这类嵌套 module 的文件不会被算进 cobramcp 的变更。merge 提交没有独立改动，
// 不参与发版判断。
func (r *Repo) commitsFor(m *Module) ([]Commit, error) {
	rangeSpec := "HEAD"
	if m.Latest != "" {
		rangeSpec = m.Latest + "..HEAD"
	}
	path := m.Dir

	out, err := r.git("log", "--no-merges", "--format=%x1e%H%x1f%s", "--name-only", rangeSpec, "--", path)
	if err != nil {
		return nil, err
	}

	type record struct {
		hash    string
		subject string
	}
	var records []record
	for _, chunk := range strings.Split(out, "\x1e") {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		lines := strings.Split(chunk, "\n")
		fields := strings.SplitN(lines[0], "\x1f", 2)
		if len(fields) != 2 {
			continue
		}
		files := make([]string, 0, len(lines)-1)
		for _, line := range lines[1:] {
			if line = strings.TrimSpace(line); line != "" {
				files = append(files, line)
			}
		}
		if r.owns(m, files) {
			records = append(records, record{hash: fields[0], subject: fields[1]})
		}
	}
	if len(records) == 0 {
		return nil, nil
	}

	bodies, err := r.commitBodies(rangeSpec, path)
	if err != nil {
		return nil, err
	}

	commits := make([]Commit, 0, len(records))
	for _, rec := range records {
		typ, bang := parseSubject(rec.subject)
		body := bodies[rec.hash]
		commits = append(commits, Commit{
			Hash:      rec.hash,
			Subject:   rec.subject,
			Breaking:  bang || hasBreakingFooter(body),
			Type:      typ,
			Migration: breakingNote(body),
		})
	}
	return commits, nil
}

func (r *Repo) commitBodies(rangeSpec, path string) (map[string]string, error) {
	out, err := r.git("log", "--no-merges", "--format=%x1e%H%x1f%b", rangeSpec, "--", path)
	if err != nil {
		return nil, err
	}
	bodies := map[string]string{}
	for _, chunk := range strings.Split(out, "\x1e") {
		if chunk == "" {
			continue
		}
		idx := strings.Index(chunk, "\x1f")
		if idx < 0 {
			continue
		}
		hash := strings.TrimSpace(chunk[:idx])
		bodies[hash] = chunk[idx+1:]
	}
	return bodies, nil
}

func (r *Repo) owns(m *Module, files []string) bool {
	for _, file := range files {
		if owner := r.owner(file); owner != nil && owner.Dir == m.Dir {
			return true
		}
	}
	return false
}

func parseSubject(subject string) (typ string, breaking bool) {
	match := conventionalPattern.FindStringSubmatch(subject)
	if match == nil {
		return "", false
	}
	return strings.ToLower(match[1]), match[2] == "!"
}

// breakingNote 取 `BREAKING CHANGE:` 之后的迁移说明（同行的余下内容 + 其后的
// 续行，直到空行或下一个 footer）。
//
// 为什么要有它：CHANGELOG 的「迁移」小节此前根本不存在——破坏性变更只被标一个
// `**(breaking)**`，读者拿不到「我该怎么改」。把说明做成提交正文的一部分，
// 写代码的人与写迁移的人必须是同一个，且发版时不需要任何人再手工誊一遍。
func breakingNote(body string) string {
	var out []string
	collecting := false
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		upper := strings.ToUpper(trimmed)
		if strings.HasPrefix(upper, "BREAKING CHANGE:") || strings.HasPrefix(upper, "BREAKING-CHANGE:") {
			collecting = true
			rest := trimmed[strings.Index(trimmed, ":")+1:]
			if r := strings.TrimSpace(rest); r != "" {
				out = append(out, r)
			}
			continue
		}
		if !collecting {
			continue
		}
		if trimmed == "" {
			// 空行结束本段；之后的续行不再并入。
			break
		}
		out = append(out, trimmed)
	}
	return joinBreakingNote(out)
}

// joinBreakingNote 拼接多行迁移说明：中日文字符之间不插空格（中文没有词间
// 空格，插了会读成「此前是 静默末者胜」），其余按空格拼接。
func joinBreakingNote(lines []string) string {
	var b strings.Builder
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if i > 0 && b.Len() > 0 {
			if !(endsCJK(lastRune(b.String())) && startsCJK(firstRune(line))) {
				b.WriteString(" ")
			}
		}
		b.WriteString(line)
	}
	return strings.TrimSpace(b.String())
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func lastRune(s string) rune {
	var last rune
	for _, r := range s {
		last = r
	}
	return last
}

// endsCJK/startsCJK 用「是否落在 CJK 标点或汉字区」的粗判据：这里只需要
// 区分「中文句末」与「英文词间」，精确的 Unicode 分类反而更容易误伤。
func endsCJK(r rune) bool {
	return r >= 0x2E80 && r <= 0x9FFF || r >= 0xFF00 && r <= 0xFF65
}

func startsCJK(r rune) bool {
	return endsCJK(r)
}

func hasBreakingFooter(body string) bool {
	for _, line := range strings.Split(body, "\n") {
		upper := strings.ToUpper(strings.TrimSpace(line))
		if strings.HasPrefix(upper, "BREAKING CHANGE:") || strings.HasPrefix(upper, "BREAKING-CHANGE:") {
			return true
		}
	}
	return false
}

// requireUpdates 列出模块 go.mod 中需要随本轮发布归位的内部依赖。
// 只关心计划内的模块——不发版的依赖即使版本更旧也不动，避免把发布范围
// 无限扩大。
func (r *Repo) requireUpdates(c *Change, byPath map[string]*Change) ([]RequireUpdate, error) {
	return r.requireUpdatesFor(c.Dir, c.Module, byPath)
}

// requireUpdatesFor 计算 dir 下 go.mod 对计划内模块的 require 归位，
// 排除模块自身。
func (r *Repo) requireUpdatesFor(dir, modulePath string, byPath map[string]*Change) ([]RequireUpdate, error) {
	data, err := os.ReadFile(filepath.Join(r.Root, dir, "go.mod"))
	if err != nil {
		return nil, err
	}
	var updates []RequireUpdate
	for _, req := range parseRequires(string(data)) {
		dep, ok := byPath[req.Path]
		if !ok || req.Path == modulePath {
			continue
		}
		if compareVersion(req.Version, dep.Next) < 0 {
			updates = append(updates, RequireUpdate{Module: req.Path, From: req.Version, To: dep.Next})
		}
	}
	sort.Slice(updates, func(i, j int) bool { return updates[i].Module < updates[j].Module })
	return updates, nil
}

// consumerUpdates 列出不进本轮 Changes、但需要跟随归位的模块：消费者
// （_example / examples，无 tag）与本次不发布的可发布模块。后者同样要归位
// 对计划内模块的 require，否则其 go.mod 会停在旧版本、CI 的
// `go mod tidy -diff` 闸门报漂移。
//
// skip 是被延期出本批的模块目录：它们保持原 require 不动——下一批 plan 会把
// 它们连同归位一起算进来。
//
// 工具宿主（toolHostDir，零 replace）在这里走第二种延期：宿主不进批但它是
// 批内模块的消费者时，sync 写它的 require 同样会造成 go.sum 缺哈希自锁
// （#57 的消费者形态）。该行不进 Consumers，改由调用方记入
// Plan.HostDeferred，tag 后以 chore(deps) 单独归位。宿主若对某依赖配有
// replace（临时联调窗口），该依赖的归位行照常保留。
func (r *Repo) consumerUpdates(byPath map[string]*Change, skip map[string]bool) ([]ConsumerUpdate, []RequireUpdate, error) {
	var consumers []ConsumerUpdate
	var hostDeferred []RequireUpdate
	for _, m := range r.Modules {
		if _, releasing := byPath[m.Path]; releasing {
			continue
		}
		if skip[m.Dir] {
			continue
		}
		updates, err := r.requireUpdatesFor(m.Dir, m.Path, byPath)
		if err != nil {
			return nil, nil, err
		}
		if m.Dir == toolHostDir && len(updates) > 0 {
			replaces, err := r.replaceTargets(toolHostDir)
			if err != nil {
				return nil, nil, err
			}
			keep := updates[:0]
			for _, u := range updates {
				if replaces[u.Module] {
					keep = append(keep, u)
					continue
				}
				hostDeferred = append(hostDeferred, u)
			}
			updates = keep
		}
		if len(updates) == 0 {
			continue
		}
		consumers = append(consumers, ConsumerUpdate{Module: m.Path, Dir: m.Dir, Requires: updates})
	}
	return consumers, hostDeferred, nil
}

type requirement struct {
	Path    string
	Version string
}

// parseRequires 只解析 module 路径与版本，不追求完整 go.mod 语法：发布工具
// 只需要改写仓库内部 module 的 require 行。
func parseRequires(src string) []requirement {
	var reqs []requirement
	inBlock := false
	for _, line := range strings.Split(src, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}
		if inBlock {
			if trimmed == ")" {
				inBlock = false
				continue
			}
			fields := strings.Fields(trimmed)
			if len(fields) >= 2 && !strings.HasPrefix(fields[0], "//") {
				reqs = append(reqs, requirement{Path: fields[0], Version: fields[1]})
			}
			continue
		}
		switch {
		case trimmed == "require (":
			inBlock = true
		case strings.HasPrefix(trimmed, "require "):
			fields := strings.Fields(trimmed)
			if len(fields) >= 3 {
				reqs = append(reqs, requirement{Path: fields[1], Version: fields[2]})
			}
		}
	}
	return reqs
}

// PrintPlan 输出给人看的计划表；依赖归位单独列在表后，便于确认 sync 会改什么。
func PrintPlan(w io.Writer, plan *Plan, root string) error {
	if len(plan.Changes) == 0 {
		_, err := fmt.Fprintf(w, "自上次 tag 以来没有需要发版的提交（HEAD %s）。\n", shortHash(plan.Head))
		return err
	}
	_, _ = fmt.Fprintf(w, "发布计划（HEAD %s，%d 个模块）\n\n", shortHash(plan.Head), len(plan.Changes))

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, c := range plan.Changes {
		current := versionOf(c, c.Current)
		if current == "" {
			current = "-"
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d 个提交\n",
			changelogLabel(root, c), current, c.Next, c.Bump, len(c.Commits))
	}
	if err := tw.Flush(); err != nil {
		return err
	}

	anyApi := false
	for _, c := range plan.Changes {
		if c.Api.empty() {
			continue
		}
		if !anyApi {
			_, _ = fmt.Fprintln(w, "\n导出面差分（定级依据，与提交类型无关；判据 `git diff --no-renames --name-only <tag>..HEAD`）：")
			anyApi = true
		}
		if len(c.Api.Removed) > 0 {
			_, _ = fmt.Fprintf(w, "  %s 移除 %d 个导出声明：%s\n",
				changelogLabel(root, c), len(c.Api.Removed), strings.Join(c.Api.Removed, ", "))
		}
		if len(c.Api.Added) > 0 {
			_, _ = fmt.Fprintf(w, "  %s 新增 %d 个导出声明：%s\n",
				changelogLabel(root, c), len(c.Api.Added), strings.Join(c.Api.Added, ", "))
		}
	}

	anyRequires := false
	for _, c := range plan.Changes {
		for _, u := range c.Requires {
			if !anyRequires {
				_, _ = fmt.Fprintln(w, "\n依赖归位（bald release sync --write）：")
				anyRequires = true
			}
			_, _ = fmt.Fprintf(w, "  %s: require %s %s -> %s\n", goModPath(c.Dir), u.Module, u.From, u.To)
		}
	}

	anyConsumers := false
	for _, c := range plan.Consumers {
		for _, u := range c.Requires {
			if !anyConsumers {
				_, _ = fmt.Fprintln(w, "\n消费者与非发版模块归位（bald release sync --write）：")
				anyConsumers = true
			}
			_, _ = fmt.Fprintf(w, "  %s: require %s %s -> %s\n", goModPath(c.Dir), u.Module, u.From, u.To)
		}
	}
	if len(plan.Deferred) > 0 {
		_, _ = fmt.Fprintln(w, "\n发布自锁延期（risk-review #57，不进本批）：")
		for _, d := range plan.Deferred {
			deps := make([]string, 0, len(d.Blocks))
			for _, b := range d.Blocks {
				deps = append(deps, fmt.Sprintf("%s→%s", b.Module, b.To))
			}
			_, _ = fmt.Fprintf(w, "  %s（%s→%s）：零 replace 宿主 require 同批未发版 %s\n",
				d.Dir, versionOf(Change{Dir: d.Dir}, d.Current), d.Next, strings.Join(deps, ", "))
			_, _ = fmt.Fprintln(w, "    处置：本批 tag 推送后重跑 plan，该模块自然进批并归位（历史先例 2026-11-07）")
		}
	}
	if len(plan.HostDeferred) > 0 {
		_, _ = fmt.Fprintln(w, "\n工具宿主 require 归位延期（risk-review #57 消费者形态，本批 sync 不写）：")
		for _, u := range plan.HostDeferred {
			_, _ = fmt.Fprintf(w, "  %s: require %s %s -> %s\n", goModPath(toolHostDir), u.Module, u.From, u.To)
		}
		_, _ = fmt.Fprintln(w, "    处置：本批 tag 落地后对相应代理 go get -C cli <module>@<版本> + tidy，单独 chore(deps) 提交归位（2026-11-05 先例口径）")
	}
	return nil
}

func goModPath(dir string) string {
	if dir == "." {
		return "go.mod"
	}
	return dir + "/go.mod"
}

// WritePlan 把计划写成 JSON；目录不存在时自动创建。
func WritePlan(path string, plan *Plan) error {
	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return fsatomic.WriteFile(path, data, 0o644)
}

// ReadPlan 读取并校验计划文件。
func ReadPlan(path string) (*Plan, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read plan: %w", err)
	}
	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("parse plan %s: %w", path, err)
	}
	if plan.Version != PlanVersion {
		return nil, fmt.Errorf("plan %s has schema version %d, want %d; rerun `bald release plan`", path, plan.Version, PlanVersion)
	}
	return &plan, nil
}

// CheckPlanFresh 拒绝让 HEAD 已经领先的计划继续派生写入。
//
// 为什么单独一条而不是塞进 ReadPlan：tag 的合法窗口里本来就含 sync/changelog
// 产生的发布提交，它要的是「只允许发布类改动」那种守卫（Tag 里的
// onlyReleaseEdits），不是「HEAD 一字未动」。sync 与 changelog 则不同——它们
// 写进仓库的每一行都由计划派生，计划旧了结论就变了。
//
// 实测过的失效形状：拿一份 HEAD 落后 25 个模块的计划跑 `release sync`，它打印
// 「依赖已是最新，无需归位。」并 exit 0。这句绿在这里不是证据，而是把「没检查」
// 表达成了「检查过且没问题」。
func CheckPlanFresh(root string, plan *Plan) error {
	if plan.Head == "" {
		return nil // 手工构造的计划（测试与脚本）不假设它绑定某个提交
	}
	head, err := (&Repo{Root: root}).head()
	if err != nil {
		return fmt.Errorf("resolve HEAD: %w", err)
	}
	if plan.Head != head {
		return fmt.Errorf("计划生成于 %s，HEAD 现在是 %s；先重跑 `bald release plan`（本步的写入全由计划派生，过期计划报的「已是最新」不代表真的最新）",
			shortHash(plan.Head), shortHash(head))
	}
	return nil
}

func changelogLabel(root string, c Change) string {
	if c.Dir == "." {
		return filepath.Base(root)
	}
	return c.Dir
}

// versionOf 从完整 tag 里取出纯版本号；根模块 tag 本身就是版本。
func versionOf(c Change, tag string) string {
	if c.Dir == "." {
		return tag
	}
	return strings.TrimPrefix(tag, c.Dir+"/")
}

func shortHash(hash string) string {
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}
