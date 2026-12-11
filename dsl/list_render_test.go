package dsl

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

// listTestVM 是列表虚拟化测试用的 ViewModel。
type listTestVM struct {
	List    ui.ListState
	Renders int // mark 被调用次数（即实际渲染的行数）
}

// Mark 每渲染一行调用一次，用于统计实际渲染次数。
func (vm *listTestVM) Mark(i int) string {
	vm.Renders++
	return "row"
}

// TestListRendersOnlyVisible 验证 1000 项列表只渲染可见行（虚拟化）。
func TestListRendersOnlyVisible(t *testing.T) {
	src := `<template name="panel">
  <list state="list" count="1000" grow="1">
    <item><text>{{ mark(i) }}</text></item>
  </list>
</template>`
	fsys := fstest.MapFS{"panel.mgv": {Data: []byte(src)}}
	vm := &listTestVM{}
	doc, err := Load(fsys, []string{"panel.mgv"}, WithViewModel("panel", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	view := func(c *ui.Context) { doc.Render(c, "panel") }
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	if vm.Renders == 0 {
		t.Fatal("应至少渲染若干可见行")
	}
	// 400x300 窗口可见行远少于 1000；若全量渲染则虚拟化失效。
	if vm.Renders > 100 {
		t.Fatalf("应只渲染可见行，实际渲染 %d 行（共 1000 项）", vm.Renders)
	}
	t.Logf("1000 项列表实际渲染 %d 行", vm.Renders)
}
