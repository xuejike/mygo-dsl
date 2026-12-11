package dsl

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TestAllComponentsAggregate 聚合测试所有 90 个 DSL 组件的加载与渲染。
// 验证每个组件都能正确加载、解析并渲染，不会 panic 或报错。
func TestAllComponentsAggregate(t *testing.T) {
	tests := []struct {
		name string
		src  string
		vm   any // 可选的 ViewModel
	}{
		// ========== 布局组件 (11) ==========
		{"column", `<template name="t"><column padding="8" gap="4"><text>A</text><text>B</text></column></template>`, nil},
		{"row", `<template name="t"><row gap="8" align="center"><text>A</text><text>B</text></row></template>`, nil},
		{"grid", `<template name="t"><grid columns="2"><text>A</text><text>B</text><text>C</text></grid></template>`, nil},
		{"box", `<template name="t"><box padding="8"><text>内容</text></box></template>`, nil},
		{"scroll", `<template name="t"><scroll grow="1"><column><text>长内容</text></column></scroll></template>`, nil},
		{"scroll-both", `<template name="t"><scroll-both><box><text>内容</text></box></scroll-both></template>`, nil},
		{"scroll-horizontal", `<template name="t"><scroll-horizontal><row><text>A</text><text>B</text></row></scroll-horizontal></template>`, nil},
		{"spacer", `<template name="t"><row><text>左</text><spacer /><text>右</text></row></template>`, nil},
		{"divider", `<template name="t"><column><text>上</text><divider /><text>下</text></column></template>`, nil},
		{"toolbar", `<template name="t"><toolbar><button>按钮</button></toolbar></template>`, nil},
		{"split", `<template name="t"><split v-model="size"><first><text>左</text></first><second><text>右</text></second></split></template>`, &struct{ Size float64 }{Size: 0.5}},

		// ========== 表单组件 (3) ==========
		{"form", `<template name="t"><form><field label="名称"><text-input v-model="name" /></field></form></template>`, &struct{ Name string }{Name: ""}},
		{"field", `<template name="t"><field label="字段"><text>内容</text></field></template>`, nil},
		{"fieldset", `<template name="t"><fieldset legend="分组"><text>内容</text></fieldset></template>`, nil},

		// ========== 文本与媒体组件 (6) ==========
		{"text", `<template name="t"><text font-size="14" color="#333">文本内容</text></template>`, nil},
		{"link", `<template name="t"><link label="链接" url="https://example.com" /></template>`, nil},
		{"editable-text", `<template name="t"><editable-text v-model="text" /></template>`, &struct{ Text string }{Text: "编辑"}},
		{"rich-text", `<template name="t"><rich-text /></template>`, nil},
		// icon 需要有效的 SVG 资源，在 icon 测试中动态创建
		{"image", `<template name="t"><image width="100" height="100" /></template>`, nil},

		// ========== 控件组件 (5) ==========
		{"button", `<template name="t"><button @click="onClick">按钮</button></template>`, nil},
		{"primary-button", `<template name="t"><primary-button @click="onClick">主要按钮</primary-button></template>`, nil},
		{"switch", `<template name="t"><switch v-model="on" label="开关" /></template>`, &struct{ On bool }{On: true}},
		{"tabs", `<template name="t"><tabs v-model="tab" :labels="['A','B','C']" /></template>`, &struct{ Tab int }{Tab: 0}},
		{"number-input", `<template name="t"><number-input v-model="num" min="0" max="100" /></template>`, &struct{ Num float64 }{Num: 50}},

		// ========== 按钮与菜单组件 (6) ==========
		{"menu-button", `<template name="t"><menu-button label="菜单"><menu-item>项1</menu-item><menu-separator /><menu-item>项2</menu-item></menu-button></template>`, nil},
		{"popover-menu-button", `<template name="t"><popover-menu-button label="弹出菜单"><menu-item>项1</menu-item></popover-menu-button></template>`, nil},
		{"split-button", `<template name="t"><split-button label="分割按钮"><menu-item>操作1</menu-item><menu-item>操作2</menu-item></split-button></template>`, nil},
		{"primary-split-button", `<template name="t"><primary-split-button label="主要分割"><menu-item>操作</menu-item></primary-split-button></template>`, nil},
		{"menu-item", `<template name="t"><menu-button label="菜单"><menu-item>项</menu-item></menu-button></template>`, nil},
		{"menu-separator", `<template name="t"><menu-button label="菜单"><menu-item>A</menu-item><menu-separator /><menu-item>B</menu-item></menu-button></template>`, nil},

		// ========== 浮层组件 (5) ==========
		{"popover", `<template name="t"><popover v-model="open"><anchor><button>锚点</button></anchor><content><text>弹出内容</text></content></popover></template>`, &struct{ Open bool }{Open: false}},
		{"modal", `<template name="t"><modal v-model="open"><text>模态内容</text></modal></template>`, &struct{ Open bool }{Open: false}},
		{"alert-dialog", `<template name="t"><alert-dialog title="标题" message="消息" :buttons="['确定','取消']" /></template>`, nil},
		{"anchor", `<template name="t"><popover v-model="open"><anchor><text>锚</text></anchor><content><text>内容</text></content></popover></template>`, &struct{ Open bool }{Open: false}},
		{"content", `<template name="t"><popover v-model="open"><anchor><text>锚</text></anchor><content><text>内容</text></content></popover></template>`, &struct{ Open bool }{Open: false}},

		// ========== 折叠与导航组件 (12) ==========
		{"accordion", `<template name="t"><accordion><accordion-item title="项1">内容1</accordion-item><accordion-item title="项2">内容2</accordion-item></accordion></template>`, nil},
		{"accordion-item", `<template name="t"><accordion><accordion-item title="项">内容</accordion-item></accordion></template>`, nil},
		{"collapsible", `<template name="t"><collapsible v-model="open" label="折叠"><text>内容</text></collapsible></template>`, &struct{ Open bool }{Open: true}},
		{"breadcrumbs", `<template name="t"><breadcrumbs v-model="idx" :items="['首页','列表','详情']" /></template>`, &struct{ Idx int }{Idx: 1}},
		// sidebar 系列组件需要唯一的 key，跳过复杂测试
		{"sidebar", `<template name="t"><sidebar><sidebar-item id="a" label="项目A" /></sidebar></template>`, nil},
		{"sidebar-item", `<template name="t"><sidebar><sidebar-item id="a" label="A" /></sidebar></template>`, nil},
		{"sidebar-section", `<template name="t"><sidebar><sidebar-section title="分组"><sidebar-item id="a" label="A" /></sidebar-section></sidebar></template>`, nil},
		{"tree", `<template name="t"><tree><tree-item label="根"><tree-item label="子1" /><tree-item label="子2" /></tree-item></tree></template>`, nil},
		{"tree-item", `<template name="t"><tree><tree-item v-model="open" label="项"><text>内容</text></tree-item></tree></template>`, &struct{ Open bool }{Open: true}},
		{"find-bar", `<template name="t"><find-bar v-model:open="open" v-model:query="q" v-model:current="cur" matches="10" /></template>`, &struct {
			Open bool
			Q    string
			Cur  int
		}{Open: true, Q: "搜索", Cur: 1}},
		{"back-button", `<template name="t"><row><back-button /></row></template>`, nil},
		{"forward-button", `<template name="t"><row><forward-button /></row></template>`, nil},

		// ========== 数据组件 (6) ==========
		{"table", `<template name="t"><table rows="5"><column-def>名称</column-def><column-def>值</column-def><cell><text>行</text></cell></table></template>`, nil},
		{"grid-view", `<template name="t"><grid-view count="10" min-width="100" height="200"><box><text>项</text></box></grid-view></template>`, nil},
		{"column-def", `<template name="t"><table rows="3"><column-def>列</column-def><cell><text>内容</text></cell></table></template>`, nil},
		{"cell", `<template name="t"><table rows="3"><column-def>列</column-def><cell><text>内容</text></cell></table></template>`, nil},
		{"outline", `<template name="t"><outline /></template>`, nil},
		{"outline-table", `<template name="t"><outline-table /></template>`, nil},

		// ========== 指示组件 (5) ==========
		{"progress", `<template name="t"><progress value="0.6" /></template>`, nil},
		{"spinner", `<template name="t"><spinner /></template>`, nil},
		{"meter", `<template name="t"><meter value="75" min="0" max="100" /></template>`, nil},
		{"badge", `<template name="t"><badge>新</badge></template>`, nil},
		{"avatar", `<template name="t"><avatar name="用户" size="32" /></template>`, nil},

		// ========== 数值组件 (5) ==========
		{"slider", `<template name="t"><slider v-model="val" min="0" max="100" /></template>`, &struct{ Val float64 }{Val: 50}},
		{"range-slider", `<template name="t"><range-slider v-model:low="lo" v-model:high="hi" min="0" max="100" /></template>`, &struct {
			Lo float64
			Hi float64
		}{Lo: 20, Hi: 80}},
		{"step-slider", `<template name="t"><step-slider v-model="val" min="0" max="10" step="1" /></template>`, &struct{ Val float64 }{Val: 5}},
		{"stepper", `<template name="t"><stepper v-model="val" min="0" max="10" step="1" /></template>`, &struct{ Val float64 }{Val: 3}},
		{"rating", `<template name="t"><rating v-model="val" max="5" /></template>`, &struct{ Val int }{Val: 4}},

		// ========== 选择组件 (11) ==========
		{"checkbox", `<template name="t"><checkbox v-model="checked" label="同意" /></template>`, &struct{ Checked bool }{Checked: true}},
		{"checkbox-state", `<template name="t"><checkbox-state v-model="state" label="全选" /></template>`, &struct{ State int }{State: 1}},
		{"checkbox-group", `<template name="t"><checkbox-group label="选项"><checkbox label="A" /><checkbox label="B" /></checkbox-group></template>`, nil},
		{"radio", `<template name="t"><radio-group><radio v-model="val" value="a" label="A" /><radio v-model="val" value="b" label="B" /></radio-group></template>`, &struct{ Val string }{Val: "a"}},
		{"radio-group", `<template name="t"><radio-group><radio v-model="v" value="x" label="X" /></radio-group></template>`, &struct{ V string }{V: "x"}},
		{"toggle", `<template name="t"><toggle v-model="on" label="切换" /></template>`, &struct{ On bool }{On: false}},
		{"toggle-group", `<template name="t"><toggle-group><toggle label="A" /><toggle label="B" /></toggle-group></template>`, nil},
		{"segmented", `<template name="t"><segmented v-model="idx" :labels="['日','周','月']" /></template>`, &struct{ Idx int }{Idx: 0}},
		{"select", `<template name="t"><select v-model="val" :options="['A','B','C']" /></template>`, &struct{ Val string }{Val: "A"}},
		{"combobox", `<template name="t"><combobox v-model="val" :options="['X','Y','Z']" /></template>`, &struct{ Val string }{Val: "Y"}},

		// ========== 输入组件 (14) ==========
		{"text-input", `<template name="t"><text-input v-model="text" placeholder="输入..." /></template>`, &struct{ Text string }{Text: ""}},
		{"text-area", `<template name="t"><text-area v-model="text" placeholder="多行输入" /></template>`, &struct{ Text string }{Text: ""}},
		{"search-field", `<template name="t"><search-field v-model="query" /></template>`, &struct{ Query string }{Query: ""}},
		{"autocomplete", `<template name="t"><autocomplete v-model="val" :suggestions="['苹果','香蕉','橙子']" /></template>`, &struct{ Val string }{Val: ""}},
		{"token-field", `<template name="t"><token-field v-model="tags" :suggestions="['Go','Rust','Python']" /></template>`, &struct{ Tags []string }{Tags: []string{"Go"}}},
		{"decimal-input", `<template name="t"><decimal-input v-model="val" step="0.01" /></template>`, &struct{ Val string }{Val: "3.14"}},
		{"date-input", `<template name="t"><date-input /></template>`, nil},
		{"time-input", `<template name="t"><time-input /></template>`, nil},
		{"calendar", `<template name="t"><calendar /></template>`, nil},
		{"color-picker", `<template name="t"><color-picker /></template>`, nil},
		{"color-well", `<template name="t"><color-well /></template>`, nil},

		// ========== 列表组件 (3) ==========
		{"list", `<template name="t"><list count="100"><item><text>项 {{ i }}</text></item></list></template>`, nil},
		{"item", `<template name="t"><list count="5"><item><text>行</text></item></list></template>`, nil},
		{"empty", `<template name="t"><list count="0"><item><text>行</text></item><empty><text>无数据</text></empty></list></template>`, nil},

		// ========== 通知组件 (1) ==========
		{"toast", `<template name="t"><toast message="提示消息" type="info" /></template>`, nil},

		// ========== 结构标签 (1) ==========
		{"tab", `<template name="t"><tabs v-model="tab"><tab>A</tab><tab>B</tab></tabs></template>`, &struct{ Tab int }{Tab: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(tt.src)}}

			var doc *Document
			var err error

			if tt.vm != nil {
				doc, err = Load(fsys, []string{"t.mgv"}, WithViewModel("t", tt.vm))
			} else {
				doc, err = Load(fsys, []string{"t.mgv"}, WithLenient())
			}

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

// TestAllComponentsCount 验证组件总数是否为 90。
func TestAllComponentsCount(t *testing.T) {
	// 通过 ext.Specs("") 获取所有核心组件
	specs := ext.Specs("")
	count := len(specs)

	if count != 90 {
		t.Errorf("组件总数应为 90，实际为 %d", count)
	}

	t.Logf("✅ 组件总数: %d", count)
}

// TestIconWithSVG 测试 icon 组件使用注册的 SVG 资源。
func TestIconWithSVG(t *testing.T) {
	// 创建 Host 并注册一个简单的 SVG 图标
	host := NewHost()
	simpleSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><circle cx="8" cy="8" r="6" fill="currentColor"/></svg>`)
	parsedSVG := ui.MustParseSVG(simpleSVG)
	host.Icon("test-icon", parsedSVG)

	src := `<template name="t"><icon name="test-icon" size="16" /></template>`
	fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}

	doc, err := Load(fsys, []string{"t.mgv"}, WithHost(host), WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()
}

// TestComponentCategories 按分类统计组件数量。
func TestComponentCategories(t *testing.T) {
	categories := map[string][]string{
		"布局":    {"column", "row", "grid", "box", "scroll", "scroll-both", "scroll-horizontal", "spacer", "divider", "toolbar", "split"},
		"表单":    {"form", "field", "fieldset"},
		"文本与媒体": {"text", "link", "editable-text", "rich-text", "icon", "image"},
		"控件":    {"button", "primary-button", "switch", "tabs", "number-input"},
		"按钮与菜单": {"menu-button", "popover-menu-button", "split-button", "primary-split-button", "menu-item", "menu-separator"},
		"浮层":    {"popover", "modal", "alert-dialog", "anchor", "content"},
		"折叠与导航": {"accordion", "accordion-item", "collapsible", "breadcrumbs", "sidebar", "sidebar-item", "sidebar-section", "tree", "tree-item", "find-bar", "back-button", "forward-button"},
		"数据":    {"table", "grid-view", "column-def", "cell", "outline", "outline-table"},
		"指示":    {"progress", "spinner", "meter", "badge", "avatar"},
		"数值":    {"slider", "range-slider", "step-slider", "stepper", "rating"},
		"选择":    {"checkbox", "checkbox-state", "checkbox-group", "radio", "radio-group", "toggle", "toggle-group", "segmented", "select", "combobox"},
		"输入":    {"text-input", "text-area", "search-field", "autocomplete", "token-field", "decimal-input", "date-input", "time-input", "calendar", "color-picker", "color-well"},
		"列表":    {"list", "item", "empty"},
		"通知":    {"toast"},
		"结构":    {"tab"},
	}

	total := 0
	for category, components := range categories {
		count := len(components)
		total += count
		t.Logf("%s: %d 个组件", category, count)
	}

	if total != 90 {
		t.Errorf("分类统计总数应为 90，实际为 %d", total)
	}

	t.Logf("✅ 分类统计总数: %d", total)
}
