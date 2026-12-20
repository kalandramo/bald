package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	"github.com/kalandramo/bald/bconf"
)

// deepMerge 返回 src 覆盖 dst 后的新 map（递归合并嵌套 map，叶子值覆盖）。
//
// 结果每层都新建（copy-on-write）：dst/src 的子树不被原地修改，
// 因此已发布的快照（Store.Settings 旧引用）不受后续重合并影响。
// 典型用法（优先级低 → 高）：deepMerge(remote, file) → deepMerge(_, env) → deepMerge(_, flag)。
func deepMerge(dst, src map[string]any) map[string]any {
	out := make(map[string]any, len(dst)+len(src))
	for k, v := range dst {
		out[k] = v
	}
	for k, v := range src {
		if sub, ok := v.(map[string]any); ok {
			if base, ok := out[k].(map[string]any); ok {
				out[k] = deepMerge(base, sub)
				continue
			}
			out[k] = deepMerge(nil, sub)
			continue
		}
		out[k] = v
	}
	return out
}

// mergeInto 把 src 合并进调用方独占的 dst。dst 的嵌套 map 可以原地更新，
// src 的嵌套 map 在需要新建时递归复制，供 remerge 避免重复复制中间结果。
func mergeInto(dst, src map[string]any) {
	for k, v := range src {
		if sub, ok := v.(map[string]any); ok {
			if base, ok := dst[k].(map[string]any); ok {
				mergeInto(base, sub)
				continue
			}
			dst[k] = deepCopyMap(sub)
			continue
		}
		dst[k] = v
	}
}

// setPath 把值写入点路径（"server.http.addr" → {"server":{"http":{"addr":...}}}）。
// 路径与 bconf.BindFlags 的 flag 名、契约键路径一致。
func setPath(m map[string]any, path string, value any) {
	parts := strings.Split(path, ".")
	cur := m
	for i, p := range parts {
		if i == len(parts)-1 {
			cur[p] = value
			return
		}
		sub, ok := cur[p].(map[string]any)
		if !ok {
			sub = map[string]any{}
			cur[p] = sub
		}
		cur = sub
	}
}

// flattenFlags 把 FlagSet 中「用户显式传入」（Changed==true）的 flag 展开为嵌套 map。
//
// 对齐 viper BindPFlags 语义：未传的 flag 不参与合并（零值 flag 压过 env/文件的
// 反直觉行为）。值取 Value.String()（bindflags.go 的 setter 均返回字符串形式），
// 类型规范化交由下游 bconf.UnmarshalMap 的 coerce 处理。
//
// 引导 flag（--config）不落树：它由 loadConfig 自己消费（指定配置文件路径），
// 且 bconf 契约顶层存在同名 message 字段（Config *Config），string 值落树会在
// Unmarshal 时触发 coerce 报错。
func flattenFlags(fs *pflag.FlagSet) map[string]any {
	if fs == nil {
		return nil
	}
	m := map[string]any{}
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Changed && f.Name != "config" {
			// slice 型 flag（StringSliceVar/StringArrayVar）取 GetSlice()：
			// String() 返回 "[a,b]" 字面量，落树后下游把字符串包成单元素
			// 列表，repeated 字段得到 ["[a,b]"] 而非 ["a","b"]。
			if sv, ok := f.Value.(pflag.SliceValue); ok {
				if vals := sv.GetSlice(); vals != nil {
					anyVals := make([]any, len(vals))
					for i, v := range vals {
						anyVals[i] = v
					}
					setPath(m, f.Name, anyVals)
					return
				}
			}
			setPath(m, f.Name, f.Value.String())
		}
	})
	if len(m) == 0 {
		return nil
	}
	return m
}

// environMap 枚举环境变量为嵌套 map（NAME_ 前缀语义）。
//
// 规则：BALD_DEMO_SERVER_HTTP_ADDR → 去前缀 → 全小写 → 下划线/连字符一律解释为
// 点路径分隔符 → server.http.addr。即环境变量名按下划线切段映射点路径。
//
// 与 viper 的「查询驱动 + replacer」不同，本实现为枚举驱动。
//
// ⚠ 已知限制：契约字段名**大量含下划线**（server_addrs / data_id /
// max_open_connections …，共 179 个字段分布于 62 个 message），与本函数
// 「下划线即分隔符」的规则直接冲突——SERVER_ADDRS 会被切成 {server:{addrs}},
// 而契约字段是 server_addrs。弥合方式是落树后立刻按契约把嵌套链折回规范键
// （[envLayer] → [bconf.FoldEnvKeys]），因此本函数本身无须感知契约。
// **业务自持键**没有契约描述符可折；显式放入 AllowBusinessSections 的路径会保留
// 叶键中的下划线（例如 workflow.engine.default_backend），其余业务路径仍按点路径
// 语义处理。
func environMap(name string, businessSections ...string) map[string]any {
	// 前缀规范化：连字符转下划线（name "bald-demo" → 前缀 "BALD_DEMO_"），
	// 与 K8s/etcd 环境变量命名习惯一致；负载内的 "_"/"-" 均视为路径分隔。
	prefix := strings.ToUpper(strings.NewReplacer("-", "_").Replace(name)) + "_"
	m := map[string]any{}
	for _, kv := range os.Environ() {
		k, v, ok := strings.Cut(kv, "=")
		if !ok || !strings.HasPrefix(k, prefix) {
			continue
		}
		path := strings.ToLower(strings.TrimPrefix(k, prefix))
		if businessPath, ok := businessEnvPath(path, businessSections); ok {
			path = businessPath
		} else {
			path = strings.NewReplacer("_", ".", "-", ".").Replace(path)
		}
		if path == "" {
			continue
		}
		setPath(m, path, v)
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

// businessEnvPath preserves underscores in the leaf keys of an explicitly
// allowed business path. Framework contract fields are folded by
// bconf.FoldEnvKeys; business fields have no descriptor, so an env name such as
// BALD_WORKFLOW_ENGINE_DEFAULT_BACKEND must retain default_backend.
func businessEnvPath(raw string, sections []string) (string, bool) {
	raw = strings.NewReplacer("-", "_").Replace(strings.ToLower(raw))
	var best string
	var bestPrefix string
	for _, section := range sections {
		section = strings.Trim(strings.ToLower(strings.TrimSpace(section)), ".")
		if section == "" {
			continue
		}
		envPrefix := strings.NewReplacer(".", "_", "-", "_").Replace(section)
		if (raw == envPrefix || strings.HasPrefix(raw, envPrefix+"_")) && len(envPrefix) > len(bestPrefix) {
			best, bestPrefix = section, envPrefix
		}
	}
	if best == "" {
		return "", false
	}
	// 顶层业务段保持既有「下划线即路径分隔符」语义；只有显式点路径
	// 才需要保留叶键下划线。否则 BALD_BIZ_GREET_DELAY 会被误落成
	// biz.greet_delay，破坏原有业务段环境变量（应为 biz.greet.delay）。
	if !strings.Contains(best, ".") {
		return "", false
	}
	if raw == bestPrefix {
		return best, true
	}
	return best + "." + strings.TrimPrefix(raw, bestPrefix+"_"), true
}

// envLayer 构造 env 层：[environMap] 落树之后立刻按框架契约把「下划线被当分隔符」
// 切出的嵌套链折回规范字段名（[bconf.FoldEnvKeys]）。
//
// 为什么在合树之前：合并之后 env 的折叠链与文件层的规范键同处一棵树，读侧的
// 「平级匹配优先」让 env 永远输给它——env > file 的分层承诺静默失效；而严格门禁
// 的未知键扫描没有折叠兜底，会把这条合法的注入姿势判成笔误并拒绝启动。折在任何
// 一层落树之前，两个后果一起消失。
func envLayer(name string, businessSections ...string) map[string]any {
	m := environMap(name, businessSections...)
	if m == nil {
		return nil
	}
	bconf.FoldEnvKeys(m, bconf.NewBootstrap())
	return m
}

// decodeDocument 把原始字节按格式解码为嵌套 map。
// 仅支持 yaml/yml/json：proto-first 框架收敛配置格式（toml/hcl/ini 随 viper 退役）。
//
// YAML 多文档流（"---" 分隔，k8s merge-all 片段连接形态）按片段解码后深合并——
// 单文档解码只取第一个文档，其余静默丢弃。
func decodeDocument(data []byte, format string) (map[string]any, error) {
	if len(data) == 0 {
		return nil, nil
	}
	if isMultiDocument(data) {
		return decodeMultiDocument(data, format)
	}
	var m map[string]any
	var err error
	switch strings.ToLower(format) {
	case "yaml", "yml":
		err = yaml.Unmarshal(data, &m)
	case "json":
		err = json.Unmarshal(data, &m)
	default:
		return nil, fmt.Errorf("config: unsupported format %q (only yaml/yml/json)", format)
	}
	if err != nil {
		return nil, fmt.Errorf("config: decode %s document: %w", format, err)
	}
	return m, nil
}

// isMultiDocument 判断是否 YAML 多文档流："---" 只在行首出现时才是文档分隔符
// （块标量内部的 "---" 带缩进，不会误判）。
func isMultiDocument(data []byte) bool {
	trimmed := bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte("---\n")) || bytes.Equal(trimmed, []byte("---")) {
		return true
	}
	return bytes.Contains(data, []byte("\n---\n"))
}

// decodeMultiDocument 逐片段解码（各片段走单文档路径，JSON 片段按 json 解、
// 其余按 yaml）后深合并。
func decodeMultiDocument(data []byte, format string) (map[string]any, error) {
	merged := make(map[string]any)
	for _, frag := range splitDocuments(data) {
		if len(bytes.TrimSpace(frag)) == 0 {
			continue
		}
		m, err := decodeDocument(frag, format)
		if err != nil {
			return nil, err
		}
		merged = deepMerge(merged, m)
	}
	return merged, nil
}

// splitDocuments 按 YAML 文档分隔符切分多文档流。
func splitDocuments(data []byte) [][]byte {
	var frags [][]byte
	trimmed := bytes.TrimSpace(data)
	if bytes.HasPrefix(trimmed, []byte("---\n")) {
		trimmed = trimmed[len("---\n"):]
	}
	frags = bytes.Split(trimmed, []byte("\n---\n"))
	return frags
}

// FormatOf 返回文件扩展名对应的配置格式名（yaml/yml/json）；无法识别时返回空串。
// 供 bootstrap 的 file 适配器在契约未声明 format 时推断层格式。
func FormatOf(path string) string {
	ext := strings.TrimPrefix(filepath.Ext(path), ".")
	switch strings.ToLower(ext) {
	case "yaml":
		return "yaml"
	case "yml":
		return "yml"
	case "json":
		return "json"
	default:
		return ""
	}
}

// deepCopyMap 递归拷贝嵌套 map，产出与源结构完全隔离的副本。
func deepCopyMap(m map[string]any) map[string]any {
	if m == nil {
		return make(map[string]any)
	}
	out := maps.Clone(m)
	for k, v := range out {
		if sub, ok := v.(map[string]any); ok {
			out[k] = deepCopyMap(sub)
		}
	}
	return out
}
