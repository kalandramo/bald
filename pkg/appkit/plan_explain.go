package appkit

import (
	"fmt"
	"io"
	"strings"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// writePlan 按 --plan-format 输出计划。
func writePlan(w io.Writer, p *api.Plan, format string) error {
	switch strings.ToLower(format) {
	case "", "text":
		p.Explain(w)
		return nil
	case "json":
		b, err := p.JSON()
		if err != nil {
			return err
		}
		if _, err := w.Write(append(b, '\n')); err != nil {
			return err
		}
		return nil
	default:
		return fmt.Errorf("appkit: unknown --plan-format %q (want text or json)", format)
	}
}
