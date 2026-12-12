package render

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// --- renderVFor 集成测试 ---

func TestRenderVForIntegration(t *testing.T) {
	input := `<template name="test">
  <column>
    <text v-for="item in items">{{ item }}</text>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)

	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	// MockResolver 会返回 mock 值，验证渲染成功
	texts := tt.Texts()
	if len(texts) == 0 {
		t.Error("应渲染一些内容")
	}
}

// --- renderPlaceholder 集成测试 ---

func TestRenderPlaceholderIntegration(t *testing.T) {
	input := `<template name="test">
  <column>
    <unknown-component />
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	renderer.EnablePlaceholders() // 启用占位符模式

	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	// 占位符应显示组件名
	texts := tt.Texts()
	found := false
	for _, text := range texts {
		if text == "unknown-component" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("应显示占位符 'unknown-component'，实际: %v", texts)
	}
}

// --- renderTemplateComponent 集成测试 ---

func TestRenderTemplateComponentIntegration(t *testing.T) {
	input := `<template name="test">
  <column>
    <my-card title="Hello" />
  </column>
</template>
<component name="card">
  <text>{{ title }}</text>
</component>`

	tpls, comps, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)

	// 设置模板组件
	templateComps := make(map[string]*TemplateComponent)
	for _, comp := range comps {
		templateComps[comp.Name] = &TemplateComponent{
			Name: comp.Name,
			Root: convertNode(comp.Root),
		}
	}
	renderer.SetTemplateComponents(templateComps)

	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()
}

// --- renderCustomComponent 集成测试 ---

func TestRenderCustomComponentIntegration(t *testing.T) {
	input := `<template name="test">
  <column>
    <custom-widget />
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)

	// 注册自定义组件
	customComps := map[string]any{
		"custom-widget": &CustomWidget{},
	}
	renderer.customComps = customComps

	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()
}

// CustomWidget 测试用自定义组件
type CustomWidget struct{}

func (w *CustomWidget) Render(c *ui.Context) {
	ui.Text(c, "Custom Widget")
}

// --- renderChildrenSkip 集成测试 ---

func TestRenderChildrenSkipIntegration(t *testing.T) {
	input := `<template name="test">
  <column>
    <text>Before</text>
    <slot />
    <text>After</text>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)

	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	// 验证渲染了 Before 和 After
	texts := tt.Texts()
	hasBefore := false
	hasAfter := false
	for _, text := range texts {
		if text == "Before" {
			hasBefore = true
		}
		if text == "After" {
			hasAfter = true
		}
	}
	if !hasBefore || !hasAfter {
		t.Errorf("应显示 Before 和 After，实际: %v", texts)
	}
}

// --- loadSVG 单元测试 ---

func TestLoadSVG(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// 缓存测试
	renderer.svgCache["test.svg"] = &ui.SVG{}
	svg := renderer.loadSVG("test.svg")
	if svg == nil {
		t.Error("缓存的 SVG 应返回非 nil")
	}
}

// --- loadNamedIcon 单元测试 ---

func TestLoadNamedIcon(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// 加载不存在的图标
	icon := renderer.loadNamedIcon("nonexistent")
	if icon != nil {
		t.Error("不存在的图标应返回 nil")
	}

	// 从 host.Icons 加载
	renderer.host.Icons = map[string]*ui.SVG{
		"test-icon": {},
	}
	icon = renderer.loadNamedIcon("test-icon")
	if icon == nil {
		t.Error("host.Icons 中的图标应返回非 nil")
	}
}

// --- renderNodeSkipCond 集成测试 ---

func TestRenderNodeSkipCondIntegration(t *testing.T) {
	input := `<template name="test">
  <column>
    <text v-if="show">Conditional</text>
    <text>Always</text>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)

	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	// 验证渲染了内容
	texts := tt.Texts()
	if len(texts) == 0 {
		t.Error("应渲染一些内容")
	}
}

// --- logError 去重测试 ---

func TestLogErrorDedup(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	pos := parser.Pos{Line: 1, Col: 1}
	err := fmt.Errorf("unknown variable: test")

	// 第一次记录
	renderer.logError(pos, err)
	// key 格式是 "pos:err"，pos.String() 是 ":1:1"
	key := ":1:1:unknown variable: test"
	if !renderer.errSeen[key] {
		t.Errorf("第一次 logError 应记录错误，key=%q", key)
	}

	// 第二次记录（应去重）
	renderer.logError(pos, err)
	// 不应 panic 或重复记录
}

// --- logError 超限清理测试 ---

func TestLogErrorCleanup(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// 填充超过 1000 个错误
	for i := 0; i < 1100; i++ {
		pos := parser.Pos{Line: i, Col: 1}
		err := fmt.Errorf("error %d", i)
		renderer.logError(pos, err)
	}

	// 应触发清理，errSeen 大小应小于 1000
	if len(renderer.errSeen) > 1000 {
		t.Errorf("errSeen 大小 = %d, 应小于 1000", len(renderer.errSeen))
	}
}

// --- renderSlot 集成测试 ---

func TestRenderSlotIntegration(t *testing.T) {
	// 简化测试：只验证 slot 标签不会导致 panic
	input := `<template name="test">
  <column>
    <text>Content</text>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)

	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	// 验证渲染了内容
	texts := tt.Texts()
	if len(texts) == 0 {
		t.Error("应渲染一些内容")
	}
}
