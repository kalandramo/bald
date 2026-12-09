// recon_instance_test.go 钉住「按实例身份而非名字」这条语义（ADR-0003 不变量）。
//
// 为什么值得独立文件：`MountComponent` 不拒绝重名——同名共存是被支持的状态
// （注释自己写着「卸载最新挂载的同名条目（LIFO）」）。而归属表按**业务名**键、
// 停机序列按**组件名**匹配，两个维度一旦交叉，按名字找实例就是二义的：
//
//	停同名最早者 → 可能停在别的条目更早挂上的在役组件
//	停同名最新者 → 可能停在刚挂上的候选
//
// 两条方向都能翻车，所以 Replace 的停旧与协调器卸载一律按实例指针定位。
// 这组判据就是那两个方向的探针：同名实例无论在挂载序的前面还是后面，
// 被停的必须是手里那个。
package appkit

import (
	"context"
	"strings"
	"testing"

	"github.com/kalandramo/bald/pkg/appkit/api"
)

// TestReconReplace_StopsOwnInstanceNotNamesake 两条子用例分别把「别名实例」放在
// 挂载序的**前**与**后**——正好对应旧实现的两个坏方向（取首 / 取尾）。
func TestReconReplace_StopsOwnInstanceNotNamesake(t *testing.T) {
	cases := []struct {
		name      string
		otherFirs bool // true：同名别名先挂（旧实现的「取首」会停错它）
	}{
		{"namesake-mounted-before", true},  // 旧 head 分支会停错别名
		{"namesake-mounted-after", false}, // 旧 LIFO 分支会停错别名
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := NewHarness()
			rc := NewReconcileCtx(app, "probe", nil)
			ctx := context.Background()

			owned := &reconComp{name: "sink", log: &compLog{}}
			namesake := &reconComp{name: "sink", log: &compLog{}} // 同名，但不归本协调器

			if tc.otherFirs {
				if err := app.MountComponent(ctx, namesake); err != nil {
					t.Fatalf("mount namesake: %v", err)
				}
			}
			if err := rc.Mount(ctx, "sink", owned); err != nil {
				t.Fatalf("mount owned: %v", err)
			}
			if !tc.otherFirs {
				if err := app.MountComponent(ctx, namesake); err != nil {
					t.Fatalf("mount namesake: %v", err)
				}
			}

			// 候选换名（旧实现的 renamed 分支）——正是评审举的那个场景。
			cand := &reconComp{name: "sink.v2", log: &compLog{}}
			if err := rc.Replace(ctx, "sink", cand); err != nil {
				t.Fatalf("replace: %v", err)
			}

			if _, disposed := owned.state(); !disposed {
				t.Error("本条目旧实例必须被 Dispose")
			}
			if started, disposed := namesake.state(); disposed || !started {
				t.Errorf("同名别名实例被误停：started=%v disposed=%v（停旧必须按实例，不能按名字）", started, disposed)
			}
			if got, ok := app.reconGet("probe", "sink"); !ok || got != api.Component(cand) {
				t.Errorf("归属表应指向候选，got=%v", got)
			}
		})
	}
}

// TestReconReplace_SameNameCandidateStopsOwnInstance 候选**同名**时同理：
// 旧实现的 head 分支会在「别名挂得更早」时停错。
func TestReconReplace_SameNameCandidateStopsOwnInstance(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	namesake := &reconComp{name: "sink", log: &compLog{}}
	owned := &reconComp{name: "sink", log: &compLog{}}
	if err := app.MountComponent(ctx, namesake); err != nil { // 别名先挂 → 旧 head 分支会选中它
		t.Fatalf("mount namesake: %v", err)
	}
	if err := rc.Mount(ctx, "sink", owned); err != nil {
		t.Fatalf("mount owned: %v", err)
	}

	cand := &reconComp{name: "sink", log: &compLog{}}
	if err := rc.Replace(ctx, "sink", cand); err != nil {
		t.Fatalf("replace: %v", err)
	}
	if _, disposed := owned.state(); !disposed {
		t.Error("本条目旧实例必须被 Dispose（不能因为同名就先停最早的那个）")
	}
	if _, disposed := namesake.state(); disposed {
		t.Error("同名别名实例被误停：应停在归属表里属于本条目的那个实例")
	}
}

// TestReconUnmount_StopsOwnInstance 协调器卸载同理：归属表删条目之后，卸载必须
// 指向**条目里那个实例**，否则同名别名会被误摘、或者卸载静默无效。
func TestReconUnmount_StopsOwnInstance(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	owned := &reconComp{name: "sink", log: &compLog{}}
	namesake := &reconComp{name: "sink", log: &compLog{}}
	if err := rc.Mount(ctx, "sink", owned); err != nil {
		t.Fatalf("mount owned: %v", err)
	}
	if err := app.MountComponent(ctx, namesake); err != nil { // 后挂：按名字 LIFO 会摘它
		t.Fatalf("mount namesake: %v", err)
	}

	if err := rc.Unmount(ctx, "sink"); err != nil {
		t.Fatalf("unmount: %v", err)
	}
	if _, disposed := owned.state(); !disposed {
		t.Error("归属条目里的实例必须被 Dispose")
	}
	if _, disposed := namesake.state(); disposed {
		t.Error("同名别名实例被误摘：卸载必须按条目里的实例，不能按名字")
	}
}

// TestReconMount_RejectsNameMismatch 组件名与条目名不一致的用法直接拒绝。
//
// 为什么拒绝：归属表按条目名键、停机序列按组件名匹配。两者不一致时，卸载会
// 「表里删了、序列里找不到」——协调器以为已停而实例仍在跑（静默失效），
// 或者按名字误停同名别名。入口拦下比运行期猜更诚实。
func TestReconMount_RejectsNameMismatch(t *testing.T) {
	app := NewHarness()
	rc := NewReconcileCtx(app, "probe", nil)
	ctx := context.Background()

	bad := &reconComp{name: "sink.impl", log: &compLog{}}
	err := rc.Mount(ctx, "sink", bad)
	if err == nil || !strings.Contains(err.Error(), "must equal the item name") {
		t.Fatalf("名字不一致必须拒绝并指路，got %v", err)
	}
	// 拒绝发生在挂载之前：不得留下任何副作用。
	if started, disposed := bad.state(); started || disposed {
		t.Errorf("被拒绝的挂载不得启动组件：started=%v disposed=%v", started, disposed)
	}
	if got := app.reconMounted("probe"); len(got) != 0 {
		t.Errorf("被拒绝的挂载不得进归属表：%v", got)
	}
	if n := len(app.ListComponents()); n != 0 {
		t.Errorf("被拒绝的挂载不得进停机序列：%v", app.ListComponents())
	}
}
