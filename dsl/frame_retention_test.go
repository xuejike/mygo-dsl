package dsl

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestFrameRetention 验证 mygo 立即模式下，第二帧不调用 ui 函数时画面是否保留。
// 这决定了"静止帧跳过整帧渲染"方案是否可行。
func TestFrameRetention(t *testing.T) {
	frame := 0
	tt := ui.NewTester(func(c *ui.Context) {
		if frame == 0 {
			ui.Text(c, "hello-retention")
		}
		// 第二帧什么都不画
		frame++
	}, 400, 300)

	tt.Frame() // 第一帧：画 "hello-retention"
	tt.Frame() // 第二帧：不调用任何 ui 函数

	_, ok := tt.Access("hello-retention")
	t.Logf("帧保留行为: %v（true=上帧画面保留，false=画面清空）", ok)
	if !ok {
		t.Log("结论：mygo 每帧清空，不能跳过整帧渲染")
	} else {
		t.Log("结论：mygo 保留上帧画面，静止帧可跳过整帧渲染！")
	}
}