package render

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// --- New ---

func TestNewRenderer(t *testing.T) {
	views := map[string]*View{
		"test": {Name: "test"},
	}
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, resolver, HostAccess{}, nil)

	if r == nil {
		t.Fatal("New 返回 nil")
	}
	if r.views == nil {
		t.Error("views 不应为 nil")
	}
	if r.resolvers == nil {
		t.Error("resolvers 不应为 nil")
	}
	if r.idRegistry == nil {
		t.Error("idRegistry 不应为 nil")
	}
	if r.overrides == nil {
		t.Error("overrides 不应为 nil")
	}
}

// --- SetResolvers ---

func TestSetResolvers(t *testing.T) {
	views := map[string]*View{
		"view1": {Name: "view1"},
		"view2": {Name: "view2"},
	}
	reg := schema.InitBuiltinComponents()
	defaultResolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, defaultResolver, HostAccess{}, nil)

	resolver1 := viewmodel.NewMockResolver()
	resolver2 := viewmodel.NewMockResolver()

	resolvers := map[string]Resolver{
		"view1": resolver1,
		"view2": resolver2,
	}

	r.SetResolvers(resolvers)

	if len(r.resolvers) != 2 {
		t.Errorf("resolvers 长度 = %d, 期望 2", len(r.resolvers))
	}
	if r.resolvers["view1"] != resolver1 {
		t.Error("view1 resolver 不匹配")
	}
	if r.resolvers["view2"] != resolver2 {
		t.Error("view2 resolver 不匹配")
	}
}

// --- EnablePlaceholders ---

func TestEnablePlaceholders(t *testing.T) {
	views := map[string]*View{}
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, resolver, HostAccess{}, nil)

	if r.placeholders {
		t.Error("初始 placeholders 应为 false")
	}

	r.EnablePlaceholders()

	if !r.placeholders {
		t.Error("EnablePlaceholders 后应为 true")
	}
}

// --- SetTemplateComponents ---

func TestSetTemplateComponents(t *testing.T) {
	views := map[string]*View{}
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, resolver, HostAccess{}, nil)

	comps := map[string]*TemplateComponent{
		"my-comp": {Name: "my-comp"},
	}

	r.SetTemplateComponents(comps)

	if len(r.templateComps) != 1 {
		t.Errorf("templateComps 长度 = %d, 期望 1", len(r.templateComps))
	}
	if r.templateComps["my-comp"] == nil {
		t.Error("my-comp 应存在")
	}
}

// --- MarkHeightDirty ---

func TestMarkHeightDirty(t *testing.T) {
	views := map[string]*View{
		"test": {Name: "test", AutoHeight: true},
	}
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, resolver, HostAccess{}, nil)

	// MarkHeightDirty 不应 panic
	r.MarkHeightDirty("test")
}

// --- ContentSize ---

func TestContentSize(t *testing.T) {
	views := map[string]*View{}
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, resolver, HostAccess{}, nil)

	// 未渲染时返回零值
	w, h, ok := r.ContentSize("test")
	if ok {
		t.Errorf("未渲染时 ContentSize 应返回 false，得到 %v, %v, %v", w, h, ok)
	}
}

// --- ViewAutoHeight ---

func TestViewAutoHeight(t *testing.T) {
	views := map[string]*View{
		"test": {Name: "test", AutoHeight: true},
	}
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, resolver, HostAccess{}, nil)

	if !r.ViewAutoHeight("test") {
		t.Error("test 视图应启用自动高度")
	}

	if r.ViewAutoHeight("nonexistent") {
		t.Error("不存在的视图应返回 false")
	}
}

// --- Render 非存在视图 ---

func TestRenderNonexistentView(t *testing.T) {
	views := map[string]*View{}
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	r := New(views, nil, reg, resolver, HostAccess{}, nil)

	// 渲染不存在的视图不应 panic
	view := func(c *ui.Context) {
		r.Render(c, "nonexistent")
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()
}
