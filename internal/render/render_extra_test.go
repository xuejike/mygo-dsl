package render

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// --- kebabToPascal ---

func TestKebabToPascal(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"hello", "Hello"},
		{"hello-world", "HelloWorld"},
		{"helloWorld", "HelloWorld"},
		{"font-size", "FontSize"},
		{"bg-color", "BgColor"},
		{"a", "A"},
		{"", ""},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := kebabToPascal(tt.input); got != tt.want {
				t.Errorf("kebabToPascal(%q) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}

// --- isNumericKind ---

func TestIsNumericKindRender(t *testing.T) {
	tests := []struct {
		kind reflect.Kind
		want bool
	}{
		{reflect.Int, true},
		{reflect.Int8, true},
		{reflect.Int16, true},
		{reflect.Int32, true},
		{reflect.Int64, true},
		{reflect.Uint, true},
		{reflect.Uint8, true},
		{reflect.Uint16, true},
		{reflect.Uint32, true},
		{reflect.Uint64, true},
		{reflect.Float32, true},
		{reflect.Float64, true},
		{reflect.String, false},
		{reflect.Bool, false},
		{reflect.Slice, false},
	}
	for _, tt := range tests {
		t.Run(tt.kind.String(), func(t *testing.T) {
			if got := isNumericKind(tt.kind); got != tt.want {
				t.Errorf("isNumericKind(%v) = %v, 期望 %v", tt.kind, got, tt.want)
			}
		})
	}
}

// --- specPropType ---

func TestSpecPropType(t *testing.T) {
	// nil spec
	if got := specPropType(nil, "x"); got != ext.Any {
		t.Errorf("specPropType(nil, x) = %v, 期望 Any", got)
	}

	// 有 spec 但属性不存在
	spec := &ext.Spec{
		Props: []ext.Prop{
			{Name: "text", Type: ext.String},
		},
		PropTypes: map[string]ext.PropType{
			"text": ext.String,
		},
	}
	if got := specPropType(spec, "missing"); got != ext.Any {
		t.Errorf("specPropType(spec, missing) = %v, 期望 Any", got)
	}

	// 属性存在
	if got := specPropType(spec, "text"); got != ext.String {
		t.Errorf("specPropType(spec, text) = %v, 期望 String", got)
	}
}

// --- scopeStack ---

func TestScopeStack(t *testing.T) {
	var s scopeStack

	// 空栈 get
	if _, ok := s.get("x"); ok {
		t.Error("空栈 get 应返回 false")
	}

	// push + set + get
	s.push()
	s.set("x", 42)
	s.set("y", "hello")

	if v, ok := s.get("x"); !ok || v != 42 {
		t.Errorf("get(x) = %v, %v, 期望 42, true", v, ok)
	}
	if v, ok := s.get("y"); !ok || v != "hello" {
		t.Errorf("get(y) = %v, %v, 期望 hello, true", v, ok)
	}

	// 嵌套作用域
	s.push()
	s.set("x", 100) // 遮蔽外层 x
	if v, ok := s.get("x"); !ok || v != 100 {
		t.Errorf("内层 get(x) = %v, %v, 期望 100, true", v, ok)
	}

	// pop 后恢复外层
	s.pop()
	if v, ok := s.get("x"); !ok || v != 42 {
		t.Errorf("外层 get(x) = %v, %v, 期望 42, true", v, ok)
	}

	// pop 空栈不 panic
	s.pop()
	s.pop()
}

// --- componentResolverView ---

// mockOwnerResolver 实现 OwnerResolver 接口
type mockOwnerResolver struct {
	*viewmodel.MockResolver
	owned map[string]bool
}

func (m *mockOwnerResolver) Owns(name string) bool {
	return m.owned[name]
}

func TestComponentResolverView(t *testing.T) {
	inner := &mockOwnerResolver{
		MockResolver: viewmodel.NewMockResolver(),
		owned:        map[string]bool{"title": true, "doAction": true},
	}
	outer := viewmodel.NewMockResolver()

	v := &componentResolverView{inner: inner, outer: outer}

	// GetVar: 属于 inner 的走 inner
	v.GetVar("title")
	// GetVar: 不属于 inner 的走 outer
	v.GetVar("other")

	// CallFunc: 属于 inner
	v.CallFunc("doAction", nil)
	// CallFunc: 不属于 inner
	v.CallFunc("otherFunc", nil)

	// CallAction: 属于 inner
	_ = v.CallAction("doAction", nil)
	// CallAction: 不属于 inner
	_ = v.CallAction("otherAction", nil)

	// SetField: 属于 inner
	_ = v.SetField("title", "new")
	// SetField: 不属于 inner
	_ = v.SetField("other", "val")

	// GetField: 属于 inner
	_ = v.GetField("title")
	// GetField: 不属于 inner
	_ = v.GetField("other")
}

// --- SetComponentResolvers ---

func TestSetComponentResolvers(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	r := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	m := map[string]OwnerResolver{
		"item": &mockOwnerResolver{
			MockResolver: viewmodel.NewMockResolver(),
			owned:        map[string]bool{"title": true},
		},
	}
	r.SetComponentResolvers(m)

	if r.componentResolvers == nil {
		t.Error("componentResolvers 不应为 nil")
	}
	if len(r.componentResolvers) != 1 {
		t.Errorf("componentResolvers 长度 = %d, 期望 1", len(r.componentResolvers))
	}
}

// --- enterComponentResolver ---

func TestEnterComponentResolver(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	outerResolver := viewmodel.NewMockResolver()
	r := New(map[string]*View{}, nil, reg, outerResolver, HostAccess{}, nil)

	inner := &mockOwnerResolver{
		MockResolver: viewmodel.NewMockResolver(),
		owned:        map[string]bool{"title": true},
	}
	r.SetComponentResolvers(map[string]OwnerResolver{
		"item": inner,
	})

	// 有匹配的组件
	n := &Node{TemplateName: "item"}
	restore := r.enterComponentResolver(n)
	if r.resolver == outerResolver {
		t.Error("enterComponentResolver 应切换 resolver")
	}
	restore()
	if r.resolver != outerResolver {
		t.Error("restore 应恢复外层 resolver")
	}

	// 无匹配的组件
	n2 := &Node{TemplateName: "unknown"}
	restore2 := r.enterComponentResolver(n2)
	if r.resolver != outerResolver {
		t.Error("无匹配时 resolver 不应改变")
	}
	restore2()
}

// --- Handle.SetProp ---

func TestHandleSetProp(t *testing.T) {
	// nil Handle
	var h *Handle
	if err := h.SetProp("x", 1); err == nil {
		t.Error("nil Handle.SetProp 应返回错误")
	}

	// 不存在的 Handle
	h = &Handle{exists: false}
	if err := h.SetProp("x", 1); err == nil {
		t.Error("不存在的 Handle.SetProp 应返回错误")
	}

	// 无 renderer
	h = &Handle{exists: true}
	if err := h.SetProp("x", 1); err == nil {
		t.Error("无 renderer 的 Handle.SetProp 应返回错误")
	}
}

// --- Handle.ClearProp ---

func TestHandleClearProp(t *testing.T) {
	// nil Handle
	var h *Handle
	if err := h.ClearProp("x"); err == nil {
		t.Error("nil Handle.ClearProp 应返回错误")
	}

	// 不存在的 Handle
	h = &Handle{exists: false}
	if err := h.ClearProp("x"); err == nil {
		t.Error("不存在的 Handle.ClearProp 应返回错误")
	}

	// 无 renderer
	h = &Handle{exists: true}
	if err := h.ClearProp("x"); err == nil {
		t.Error("无 renderer 的 Handle.ClearProp 应返回错误")
	}

	// 正常清除
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, viewmodel.NewMockResolver(), HostAccess{}, nil)
	h = &Handle{id: "btn1", exists: true, renderer: r}
	r.overrides["btn1"] = map[string]any{"text": "hello"}
	if err := h.ClearProp("text"); err != nil {
		t.Errorf("ClearProp 不应返回错误: %v", err)
	}
	if _, ok := r.overrides["btn1"]; ok {
		t.Error("清除最后一个属性后应删除整个 overrides 条目")
	}
}

// --- Handle.Find ---

func TestHandleFind(t *testing.T) {
	// nil Handle
	var h *Handle
	if _, ok := h.Find("x"); ok {
		t.Error("nil Handle.Find 应返回 false")
	}

	// 不存在的 Handle
	h = &Handle{exists: false}
	if _, ok := h.Find("x"); ok {
		t.Error("不存在的 Handle.Find 应返回 false")
	}

	// 无 node
	h = &Handle{exists: true}
	if _, ok := h.Find("x"); ok {
		t.Error("无 node 的 Handle.Find 应返回 false")
	}

	// 有 node 但找不到
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, viewmodel.NewMockResolver(), HostAccess{}, nil)
	h = &Handle{
		exists:   true,
		renderer: r,
		node:     &Node{ID: "parent", Tag: "column"},
	}
	if _, ok := h.Find("missing"); ok {
		t.Error("找不到时应返回 false")
	}

	// 找到子节点
	child := &Node{ID: "child1", Tag: "text"}
	h.node.Children = []*Node{child}
	found, ok := h.Find("child1")
	if !ok {
		t.Error("应找到子节点")
	}
	if found.Tag() != "text" {
		t.Errorf("找到节点的 Tag = %q, 期望 text", found.Tag())
	}
}

// --- Renderer.Find ---

func TestRendererFind(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, viewmodel.NewMockResolver(), HostAccess{}, nil)

	// 视图不存在
	if _, ok := r.Find("missing-view", "id"); ok {
		t.Error("不存在的视图应返回 false")
	}

	// 视图存在但 ID 不存在
	r.views = map[string]*View{
		"test": {
			Name: "test",
			Root: &Node{ID: "root", Tag: "column"},
		},
	}
	if _, ok := r.Find("test", "missing"); ok {
		t.Error("不存在的 ID 应返回 false")
	}

	// 找到节点
	child := &Node{ID: "btn", Tag: "button"}
	r.views["test"].Root.Children = []*Node{child}
	h, ok := r.Find("test", "btn")
	if !ok {
		t.Error("应找到节点")
	}
	if h.Tag() != "button" {
		t.Errorf("Tag = %q, 期望 button", h.Tag())
	}

	// 通过 idRegistry 查找
	r.idByView["test"] = map[string]bool{"registered": true}
	r.idRegistry["registered"] = &Handle{id: "registered", tag: "text", exists: true}
	h, ok = r.Find("test", "registered")
	if !ok {
		t.Error("应通过 idRegistry 找到")
	}
	if h.id != "registered" {
		t.Errorf("id = %q, 期望 registered", h.id)
	}
}

// --- colorAttr ---

func TestColorAttr(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, viewmodel.NewMockResolver(), HostAccess{}, nil)

	// 静态颜色
	a := &Attr{Value: "#ff0000", IsDynamic: false}
	c := r.colorAttr(a)
	if c != ui.RGB(255, 0, 0) {
		t.Errorf("colorAttr(静态 #ff0000) = %v, 期望红色", c)
	}

	// 静态主题色
	r.theme = &ui.Theme{Accent: ui.RGB(0, 120, 215)}
	a = &Attr{Value: "accent", IsDynamic: false}
	c = r.colorAttr(a)
	if c != ui.RGB(0, 120, 215) {
		t.Errorf("colorAttr(静态 accent) = %v, 期望主题色", c)
	}
}

// --- handlePtr ---

func TestHandlePtr(t *testing.T) {
	resolver := viewmodel.NewMockResolver()
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// resolver 无 GetField 接口，GetVar 返回 false
	ptr := r.handlePtr("missing")
	if ptr != nil {
		t.Error("handlePtr(missing) 应返回 nil")
	}
}

// --- listStatePtr ---

func TestListStatePtr(t *testing.T) {
	resolver := viewmodel.NewMockResolver()
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// resolver 无相关接口，GetVar 返回 false
	ptr := r.listStatePtr("missing")
	if ptr != nil {
		t.Error("listStatePtr(missing) 应返回 nil")
	}
}

// --- fingerprintAdd ---

func TestFingerprintAdd(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, viewmodel.NewMockResolver(), HostAccess{}, nil)
	// 不应 panic
	r.fingerprintAdd(1)
	r.fingerprintAdd(2)
	r.fingerprintAdd(3)
}
