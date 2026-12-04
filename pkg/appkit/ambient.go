package appkit

import (
	"fmt"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// ambientWarnings 把环境注入的接线显式化；顺序无关由 Plan 收尾统一排序去重。
// 重名裁决在此完成（顺序无关）：同 Detail 合并，异 Detail 报错。
func ambientWarnings(notes []api.Ambient) ([]api.Diagnostic, error) {
	if len(notes) == 0 {
		return nil, nil
	}
	byName := make(map[string]string, len(notes))
	for _, note := range notes {
		if note.Name == "" {
			return nil, fmt.Errorf("appkit: ambient declaration requires a Name")
		}
		msg := note.Detail
		if msg == "" {
			msg = "wiring injected by the build environment is not described by the plan"
		}
		if prev, ok := byName[note.Name]; ok {
			if prev != msg {
				return nil, fmt.Errorf("appkit: ambient %q declared twice with conflicting Detail", note.Name)
			}
			continue
		}
		byName[note.Name] = msg
	}
	out := make([]api.Diagnostic, 0, len(byName))
	for _, note := range notes {
		msg, ok := byName[note.Name]
		if !ok {
			continue
		}
		delete(byName, note.Name)
		out = append(out, api.Diagnostic{
			Level:   api.DiagWarn,
			Code:    "ambient",
			Subject: note.Name,
			Message: msg,
		})
	}
	return out, nil
}
