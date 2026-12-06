package codegen

// manifest.go 是生成清单与「生成物是否干净」的判定。
//
// 清单记录一次生成的三件事：声明文件的内容摘要、每个非用户文件（owned/
// seeded）的归属与落盘字节摘要、以及格式版本。它把「生成物最新」从不可判定
// 变成可判定：
//   - --check：按当前声明在内存里重算整棵树，与磁盘逐字节比对（零写入），
//     任何 owned 差异 / 缺失 / 清单缺失或过期都判为不干净并列出差异路径；
//   - --adopt：覆盖 owned 文件（seeded 文件播种后归用户，永不覆盖）并重写
//     清单（--adopt 的覆盖语义）；同时删除「上次清单记为 owned、
//     本次不再生成」的旧产物——生成物是声明的函数，陈旧的绑定/路由清单
//     不能继续编译而 --check 看不见。
//
// 清单本身不进入 Files（否则自指）：--check 以「重新渲染的清单字节」为期望值
// 单独比对。

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/kalandramo/bald/cli/internal/fsatomic"
	"go/format"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// manifestVersion 是清单格式版本；格式变化时递增，旧清单据此判为过期。
const manifestVersion = 1

// 两个生成器各持一份清单：gen app 覆盖整个目录树，gen domain 只覆盖域
// 相关生成物；同根目录下共存时不互相覆盖。
const (
	appManifestName    = "appspec.manifest.json"
	domainManifestName = "domains.manifest.json"
)

// genManifest 是一次生成的记录。
type genManifest struct {
	Version int             `json:"version"`
	Tool    string          `json:"tool"`
	Spec    string          `json:"spec"` // 声明文件（AppSpec JSON）内容的 sha256
	Files   []manifestEntry `json:"files"`
}

// manifestEntry 是单条生成物记录。Path 恒为斜杠形态，跨平台可比。
type manifestEntry struct {
	Path      string `json:"path"`
	Ownership string `json:"ownership"` // owned | seeded
	Hash      string `json:"hash"`      // 落盘字节（.go 已 gofmt）的 sha256
}

// prepareContent 返回生成物的最终落盘字节：.go 先 gofmt，其余原样。
// 生成与校验共用这一通道，保证清单摘要与磁盘字节同源。
func prepareContent(f genFile) ([]byte, error) {
	if !f.GoSrc {
		return f.Raw, nil
	}
	formatted, err := format.Source(f.Raw)
	if err != nil {
		return nil, fmt.Errorf("gofmt %s: %w", f.Path, err)
	}
	return formatted, nil
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// buildManifest 依据生成计划构建清单与落盘字节（不含清单自身，见包注释）。
func buildManifest(tool, specPath string, files []genFile) (*genManifest, []byte, error) {
	spec, err := os.ReadFile(specPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read spec: %w", err)
	}
	m := &genManifest{Version: manifestVersion, Tool: tool, Spec: sha256Hex(spec)}
	for _, f := range files {
		if f.Own == User {
			continue // 用户文件不属于生成物
		}
		entry := manifestEntry{Path: filepath.ToSlash(f.Path), Ownership: "owned"}
		if f.Own == Seeded {
			// seeded 播种后归用户，内容差异是合法的——摘要恒为标记值，
			// 用户修改骨架不会让清单过期（--check 只判存在性）。
			entry.Ownership, entry.Hash = "seeded", "seeded"
			m.Files = append(m.Files, entry)
			continue
		}
		content, err := prepareContent(f)
		if err != nil {
			return nil, nil, err
		}
		entry.Hash = sha256Hex(content)
		m.Files = append(m.Files, entry)
	}
	sort.Slice(m.Files, func(i, j int) bool { return m.Files[i].Path < m.Files[j].Path })
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("marshal manifest: %w", err)
	}
	return m, append(raw, '\n'), nil
}

// errcodeGenDrift 是生成物漂移的稳定码。
//
// 这里写字面量而不是 import errcode：cli 是零 replace 的独立 module，只能按已发布
// tag 依赖库；为了一个常量把 cli 的 require 拉前一个版本不值得。两处一致性由
// internal/docscheck 的 TestErrorCodes 对账（它会解析本文件里的这个常量并与
// errcode 注册表比对）——「不许漂移」因此是判据，而不是口头约定。
const errcodeGenDrift = "BALD-E301"

// driftFinding 是一条漂移发现（P1-5 的 JSON 面）：kind 是类别，path 是清单身份
// （slash），code 是稳定错误码。文本形态与 JSON 形态共用同一份数据，不各算一遍
// ——那正是「两条错误通道」的开端。
type driftFinding struct {
	Code string `json:"code"`
	Kind string `json:"kind"` // missing | out-of-date | stale
	Path string `json:"path"`
}

// checkReport 是 `gen --check --json` 的输出体（使用者与 AI 消费）。
type checkReport struct {
	Clean    bool           `json:"clean"`
	Findings []driftFinding `json:"findings"`
}

// collectDrift 收集漂移：零写入，按生成计划顺序。seeded 文件只判存在性——
// 播种后归用户，内容差异是合法的。
func collectDrift(root, manifestName string, files []genFile, wantRaw []byte) ([]driftFinding, error) {
	var diffs []driftFinding
	for _, f := range files {
		if f.Own == User {
			continue
		}
		// 读侧与写侧用同一越界判据（R-2）：--check 不应读到产出根之外。
		if err := guardWithinRoot(root, f.Path); err != nil {
			return nil, err
		}
		path := filepath.Join(root, f.Path)
		// 差异按清单身份（slash）报告：清单本身写的是 ToSlash(f.Path)，
		// 用本机分隔符会让 Windows 上的 `out-of-date: cmd\...` 与调用方按
		// 清单路径匹配的上游文案对不上。
		id := filepath.ToSlash(f.Path)
		got, err := os.ReadFile(path)
		switch {
		case os.IsNotExist(err):
			diffs = append(diffs, driftFinding{Code: string(errcodeGenDrift), Kind: "missing", Path: id})
			continue
		case err != nil:
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		if f.Own == Seeded {
			continue
		}
		want, err := prepareContent(f)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(got, want) {
			diffs = append(diffs, driftFinding{Code: string(errcodeGenDrift), Kind: "out-of-date", Path: id})
		}
	}
	manifestPath := filepath.Join(root, manifestName)
	gotManifest, err := os.ReadFile(manifestPath)
	switch {
	case os.IsNotExist(err):
		diffs = append(diffs, driftFinding{Code: string(errcodeGenDrift), Kind: "missing", Path: manifestName})
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", manifestPath, err)
	case !bytes.Equal(gotManifest, wantRaw):
		diffs = append(diffs, driftFinding{Code: string(errcodeGenDrift), Kind: "out-of-date", Path: manifestName})
	}
	// 上次清单里 owned、本次不再生成的文件：--check 不比对计划外文件，但
	// 它们仍留在树里继续参与编译，必须显式报告（--adopt 会删除）。
	keep := make(map[string]bool, len(files))
	for _, f := range files {
		keep[filepath.ToSlash(f.Path)] = true
	}
	for _, p := range staleOwned(gotManifest, keep) {
		diffs = append(diffs, driftFinding{Code: string(errcodeGenDrift), Kind: "stale", Path: p})
	}
	return diffs, nil
}

// checkTree 是文本形态：差异收集为一条错误（列出路径与类别），干净时打一行。
func checkTree(root, manifestName string, files []genFile, wantRaw []byte, streams ioStreams) error {
	diffs, err := collectDrift(root, manifestName, files, wantRaw)
	if err != nil {
		return err
	}
	if len(diffs) > 0 {
		lines := make([]string, 0, len(diffs))
		for _, d := range diffs {
			lines = append(lines, d.Kind+": "+d.Path)
		}
		return fmt.Errorf("generated tree is not clean (%d difference(s)); rerun with --adopt:\n  %s",
			len(diffs), strings.Join(lines, "\n  "))
	}
	fmt.Fprintln(streams.Out, "clean:", len(files), "files in sync with spec")
	return nil
}

// checkTreeJSON 是 JSON 形态：结构化输出到 stdout，判据不变（不干净即非零退出）。
//
// 输出体固定为 {clean, findings[{code,kind,path}]}；新增字段必须同步扩
// docs/参考/错误码.md 的围栏与 cli 的 schema 判据。
func checkTreeJSON(root, manifestName string, files []genFile, wantRaw []byte, streams ioStreams) error {
	diffs, err := collectDrift(root, manifestName, files, wantRaw)
	if err != nil {
		return err
	}
	report := checkReport{Clean: len(diffs) == 0, Findings: diffs}
	if report.Findings == nil {
		report.Findings = []driftFinding{}
	}
	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintln(streams.Out, string(raw))
	if !report.Clean {
		return fmt.Errorf("generated tree is not clean (%d difference(s))", len(diffs))
	}
	return nil
}

// staleOwned 返回上次清单里记为 owned、本次计划不再生成的文件路径。
// 清单缺失/损坏/版本不符时无法判定归属，返回 nil（--check 会另行报告清单
// 本身的问题）。
func staleOwned(raw []byte, keep map[string]bool) []string {
	var old genManifest
	if err := json.Unmarshal(raw, &old); err != nil || old.Version != manifestVersion {
		return nil
	}
	var stale []string
	for _, e := range old.Files {
		if e.Ownership == "owned" && !keep[e.Path] {
			stale = append(stale, e.Path)
		}
	}
	return stale
}

// pruneStaleOwned 删除「上次清单记录为 owned、本次不再生成」的文件。
// 生成物是声明的函数：声明变化后旧产物必须退场，否则编译继续生效而
// --check 看不见（它只比对本次计划内的文件）。只在 --adopt 下调用——删除
// 与覆盖同属显式接管语义。seeded 播种后归用户、user 从不在清单里，两者
// 都不删；清单损坏或版本不符时无法判定归属，整体跳过。
func pruneStaleOwned(root, manifestName string, files []genFile, streams ioStreams) error {
	raw, err := os.ReadFile(filepath.Join(root, manifestName))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", manifestName, err)
	}
	var old genManifest
	if err := json.Unmarshal(raw, &old); err != nil || old.Version != manifestVersion {
		return nil
	}
	keep := make(map[string]bool, len(files))
	for _, f := range files {
		keep[filepath.ToSlash(f.Path)] = true
	}
	for _, e := range old.Files {
		if e.Ownership != "owned" || keep[e.Path] {
			continue
		}
		rel := filepath.Clean(filepath.FromSlash(e.Path))
		if rel == "." || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue // 防御：清单被改写也不越出产出根
		}
		if err := os.Remove(filepath.Join(root, rel)); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return fmt.Errorf("remove stale generated file %s: %w", e.Path, err)
		}
		fmt.Fprintln(streams.Out, "removed:", e.Path)
	}
	return nil
}

// writeManifest 把清单落盘。清单是派生元数据（每次生成必然变化），
// 恒覆盖写，不参与 owned 的「默认拒绝」守卫。
func writeManifest(root, name string, raw []byte, streams ioStreams) error {
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := fsatomic.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("write manifest: %w", err)
	}
	fmt.Fprintln(streams.Out, "manifest:", path)
	return nil
}
