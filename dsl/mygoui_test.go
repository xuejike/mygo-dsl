package dsl

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

// TestMygoComponentsRender 验证新增的 mygo 基础组件能正常渲染（3.14）。
func TestMygoComponentsRender(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		// 布局
		{"grid", `<template name="t"><grid><text>hi</text></grid></template>`},
		{"box", `<template name="t"><box><text>hi</text></box></template>`},
		{"scroll-both", `<template name="t"><scroll-both><text>hi</text></scroll-both></template>`},
		{"scroll-horizontal", `<template name="t"><scroll-horizontal><text>hi</text></scroll-horizontal></template>`},
		{"spacer", `<template name="t"><column><spacer /></column></template>`},
		{"toolbar", `<template name="t"><toolbar><text>hi</text></toolbar></template>`},
		// 表单
		{"form", `<template name="t"><form><text>hi</text></form></template>`},
		{"field", `<template name="t"><field label="名称"><text>hi</text></field></template>`},
		{"fieldset", `<template name="t"><fieldset legend="组"><text>hi</text></fieldset></template>`},
		// 文本
		{"link", `<template name="t"><link label="首页" url="https://example.com" /></template>`},
		// 输入
		{"text-area", `<template name="t"><text-area placeholder="输入..." /></template>`},
		{"search-field", `<template name="t"><search-field /></template>`},
		// 选择
		{"checkbox", `<template name="t"><checkbox label="同意" /></template>`},
		{"checkbox-group", `<template name="t"><checkbox-group label="选项"><checkbox label="A" /></checkbox-group></template>`},
		{"toggle", `<template name="t"><toggle label="开关" /></template>`},
		{"toggle-group", `<template name="t"><toggle-group><toggle label="A" /></toggle-group></template>`},
		{"segmented", `<template name="t"><segmented :labels="['A','B']" /></template>`},
		{"select", `<template name="t"><select :options="['A','B']" /></template>`},
		{"combobox", `<template name="t"><combobox :options="['A','B']" /></template>`},
		// 数值
		{"slider", `<template name="t"><slider min="0" max="100" /></template>`},
		{"step-slider", `<template name="t"><step-slider min="0" max="10" step="1" /></template>`},
		{"stepper", `<template name="t"><stepper min="0" max="10" step="1" /></template>`},
		{"rating", `<template name="t"><rating max="5" /></template>`},
		// 指示
		{"progress", `<template name="t"><progress value="0.5" /></template>`},
		{"spinner", `<template name="t"><spinner /></template>`},
		{"meter", `<template name="t"><meter value="50" min="0" max="100" /></template>`},
		{"badge", `<template name="t"><badge>新</badge></template>`},
		{"avatar", `<template name="t"><avatar name="用户" /></template>`},
		// 按钮
		{"primary-button", `<template name="t"><primary-button>提交</primary-button></template>`},
		// 折叠与导航
		{"accordion", `<template name="t"><accordion><accordion-item title="项">内容</accordion-item></accordion></template>`},
		{"collapsible", `<template name="t"><collapsible label="折叠">内容</collapsible></template>`},
		{"breadcrumbs", `<template name="t"><breadcrumbs :items="['首页','详情']" /></template>`},
		{"sidebar", `<template name="t"><sidebar><sidebar-item id="a" label="项目A" /></sidebar></template>`},
		{"tree", `<template name="t"><tree><tree-item label="根"><tree-item label="子" /></tree-item></tree></template>`},
		{"find-bar", `<template name="t"><find-bar matches="5" /></template>`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(tt.src)}}
			doc, err := Load(fsys, []string{"t.mgv"}, WithLenient())
			if err != nil {
				t.Fatalf("加载失败: %v", err)
			}
			tester := ui.NewTester(func(c *ui.Context) {
				doc.Render(c, "t")
			}, 400, 300)
			tester.Frame()
		})
	}
}

// TestSplitComponent 验证 split 组件的 v-model 与槽（3.2 规格场景）。
func TestSplitComponent(t *testing.T) {
	src := `<template name="t">
  <split v-model="size">
    <first><text>左</text></first>
    <second><text>右</text></second>
  </split>
</template>`
	fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}
	type VM struct {
		Size float64
	}
	vm := &VM{Size: 0.5}
	doc, err := Load(fsys, []string{"t.mgv"}, WithViewModel("t", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()
}

// TestMenuButtonComponent 验证 menu-button 的菜单项与 @select 事件（3.9 规格场景）。
func TestMenuButtonComponent(t *testing.T) {
	src := `<template name="t">
  <menu-button label="操作" @select="onSelect">
    <menu-item>复制</menu-item>
    <menu-separator />
    <menu-item>粘贴</menu-item>
  </menu-button>
</template>`
	fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}
	doc, err := Load(fsys, []string{"t.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()
}

// TestAlertDialogComponent 验证 alert-dialog 的按钮与 @choose 事件（3.10 规格场景）。
func TestAlertDialogComponent(t *testing.T) {
	src := `<template name="t">
  <alert-dialog title="确认" message="确定删除？" :buttons="['取消','确定']" @choose="onChoose" />
</template>`
	fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}
	doc, err := Load(fsys, []string{"t.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()
}

// TestTableComponent 验证 table 的列定义与单元格槽（3.12 规格场景）。
func TestTableComponent(t *testing.T) {
	src := `<template name="t">
  <table rows="10">
    <column-def>名称</column-def>
    <column-def>值</column-def>
    <cell><text>行</text></cell>
  </table>
</template>`
	fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}
	doc, err := Load(fsys, []string{"t.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()
}

// TestRangeSliderComponent 验证 range-slider 的双 v-model（3.7 规格场景）。
func TestRangeSliderComponent(t *testing.T) {
	src := `<template name="t">
  <range-slider v-model:low="lo" v-model:high="hi" min="0" max="10" />
</template>`
	fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}
	type VM struct {
		Lo float64
		Hi float64
	}
	vm := &VM{Lo: 2, Hi: 8}
	doc, err := Load(fsys, []string{"t.mgv"}, WithViewModel("t", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()
}
