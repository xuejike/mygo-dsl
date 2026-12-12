package render

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/reflectmeta"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// --- collectText ---

func TestCollectText(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// 无子文本节点
	n := &Node{Tag: "text", Text: "hello"}
	text := renderer.collectText(n)
	if text != "hello" {
		t.Errorf("collectText(无子节点) = %q, 期望 hello", text)
	}

	// 有子文本节点
	n = &Node{
		Tag: "column",
		Children: []*Node{
			{Tag: "", Text: "child1"},
			{Tag: "text", Text: "ignored"},
			{Tag: "", Text: "child2"},
		},
	}
	text = renderer.collectText(n)
	if text != "child1child2" {
		t.Errorf("collectText(有子节点) = %q, 期望 child1child2", text)
	}

	// 空文本
	n = &Node{Tag: "text", Text: ""}
	text = renderer.collectText(n)
	if text != "" {
		t.Errorf("collectText(空文本) = %q, 期望空", text)
	}
}

// --- setFieldWithConvert ---

func TestSetFieldWithConvert(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// ConvertDirect: 类型可直接赋值
	type Target struct {
		Name string
	}
	target := &Target{}
	field := reflect.ValueOf(target).Elem().Field(0)
	meta := &reflectmeta.PropMeta{
		FieldType: reflect.TypeOf(""),
		Kind:      reflect.String,
		Convert:   reflectmeta.ConvertDirect,
	}
	renderer.setFieldWithConvert(field, "hello", meta)
	if target.Name != "hello" {
		t.Errorf("setFieldWithConvert(ConvertDirect) = %q, 期望 hello", target.Name)
	}

	// ConvertNumeric: 数值类型转换
	type NumTarget struct {
		Count int
	}
	numTarget := &NumTarget{}
	field = reflect.ValueOf(numTarget).Elem().Field(0)
	meta = &reflectmeta.PropMeta{
		FieldType: reflect.TypeOf(0),
		Kind:      reflect.Int,
		Convert:   reflectmeta.ConvertNumeric,
	}
	renderer.setFieldWithConvert(field, float64(42), meta)
	if numTarget.Count != 42 {
		t.Errorf("setFieldWithConvert(ConvertNumeric) = %d, 期望 42", numTarget.Count)
	}

	// ConvertColor: 颜色转换
	type ColorTarget struct {
		Color ui.Color
	}
	colorTarget := &ColorTarget{}
	field = reflect.ValueOf(colorTarget).Elem().Field(0)
	meta = &reflectmeta.PropMeta{
		FieldType: reflect.TypeOf(ui.Color{}),
		Kind:      reflect.Struct,
		Convert:   reflectmeta.ConvertColor,
	}
	renderer.setFieldWithConvert(field, ui.RGB(100, 200, 50), meta)
	if colorTarget.Color != ui.RGB(100, 200, 50) {
		t.Errorf("setFieldWithConvert(ConvertColor) = %v, 期望 RGB(100,200,50)", colorTarget.Color)
	}
}

// --- captureScope / withScope ---

func TestCaptureScopeAndWithScope(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)
	renderer.scope = scopeStack{}

	// 设置一些作用域变量
	renderer.scope.push()
	renderer.scope.set("x", 100)
	renderer.scope.set("y", "hello")

	// 捕获作用域
	cs := renderer.captureScope()
	if cs.resolver != resolver {
		t.Error("captureScope 应捕获当前 resolver")
	}
	if len(cs.data) != 2 {
		t.Errorf("captureScope 应捕获 2 个变量，实际 %d", len(cs.data))
	}

	// 修改当前作用域
	renderer.scope.set("x", 200)
	renderer.scope.set("z", "new")

	// withScope 应临时恢复到捕获的状态
	called := false
	renderer.withScope(cs, func() {
		called = true
		// 应恢复到捕获的状态
		v, ok := renderer.scope.get("x")
		if !ok || v != 100 {
			t.Errorf("withScope 内 x = %v, 期望 100", v)
		}
		v, ok = renderer.scope.get("y")
		if !ok || v != "hello" {
			t.Errorf("withScope 内 y = %v, 期望 hello", v)
		}
		// z 不应存在
		_, ok = renderer.scope.get("z")
		if ok {
			t.Error("withScope 内 z 不应存在")
		}
	})
	if !called {
		t.Error("withScope 应调用回调")
	}

	// withScope 后应恢复
	v, ok := renderer.scope.get("x")
	if !ok || v != 200 {
		t.Errorf("withScope 后 x = %v, 期望 200", v)
	}
	v, ok = renderer.scope.get("z")
	if !ok || v != "new" {
		t.Errorf("withScope 后 z = %v, 期望 new", v)
	}
}

// --- renderSlot ---

func TestRenderSlotDirect(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// 空 slotStack 不应 panic
	view := func(c *ui.Context) {
		renderer.renderSlot(c)
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	// 有 slotStack
	renderer.slotStack = []slotFrame{
		{
			children: []*Node{
				{Tag: "text", Text: "slot content"},
			},
			scopeLen: 0,
			resolver: resolver,
		},
	}
	view = func(c *ui.Context) {
		renderer.renderSlot(c)
	}
	tt = ui.NewTester(view, 400, 300)
	tt.Frame()
}

// --- renderTemplateComponent ---

func TestRenderTemplateComponentDirect(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)
	renderer.scope = scopeStack{}

	// 模板组件节点
	n := &Node{
		Tag:            "my-card",
		IsTemplateComp: true,
		TemplateName:   "card",
		TemplateRoot: &Node{
			Tag:  "column",
			Text: "card content",
		},
		TemplateProps: map[string]expr.Expr{},
	}

	// 设置模板组件
	renderer.templateComps = map[string]*TemplateComponent{
		"card": {
			Name: "card",
			Root: n.TemplateRoot,
		},
	}

	view := func(c *ui.Context) {
		renderer.renderTemplateComponent(c, n)
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()
}

// --- scopedResolverView ---

// mockExprContext 实现 expr.Context
type mockExprContext struct {
	vars map[string]any
}

func (m *mockExprContext) GetVar(name string) (any, bool) {
	v, ok := m.vars[name]
	return v, ok
}

func (m *mockExprContext) CallFunc(name string, args []any) (any, error) {
	return nil, fmt.Errorf("未定义函数 %q", name)
}

func TestScopedResolverViewBasic(t *testing.T) {
	outer := viewmodel.NewMockResolver()
	scope := &mockExprContext{
		vars: map[string]any{
			"scopeVar": "from-scope",
		},
	}

	v := &scopedResolverView{outer: outer, scope: scope}

	// GetVar: scope 有的走 scope
	val, ok := v.GetVar("scopeVar")
	if !ok || val != "from-scope" {
		t.Errorf("GetVar(scopeVar) = %v, %v, 期望 from-scope, true", val, ok)
	}

	// GetVar: scope 没有的回落 outer
	_, ok = v.GetVar("outerVar")
	// MockResolver 总是返回 true
	if !ok {
		t.Error("GetVar(outerVar) 应回落 outer")
	}

	// CallFunc: scope 没有的回落 outer
	_, err := v.CallFunc("someFunc", nil)
	// MockResolver 返回 mock 值
	if err != nil {
		t.Errorf("CallFunc 不应返回错误: %v", err)
	}

	// CallAction: scope 没有 ScopeActions 接口，回落 outer
	_ = v.CallAction("someAction", nil)

	// SetField: scope 没有 ScopeFields 接口，回落 outer
	_ = v.SetField("someField", "value")
}

// mockScopeActions 实现 ScopeActions 接口
type mockScopeActions struct {
	mockExprContext
	actions map[string]bool
}

func (m *mockScopeActions) CallScopeAction(name string, args []any) (bool, error) {
	if m.actions[name] {
		return true, nil
	}
	return false, nil
}

func TestScopedResolverViewWithActions(t *testing.T) {
	outer := viewmodel.NewMockResolver()
	scope := &mockScopeActions{
		mockExprContext: mockExprContext{vars: map[string]any{}},
		actions:         map[string]bool{"doSomething": true},
	}

	v := &scopedResolverView{outer: outer, scope: scope}

	// CallAction: scope 有的走 scope
	err := v.CallAction("doSomething", nil)
	if err != nil {
		t.Errorf("CallAction(doSomething) 不应返回错误: %v", err)
	}

	// CallAction: scope 没有的回落 outer
	err = v.CallAction("otherAction", nil)
	if err != nil {
		t.Errorf("CallAction(otherAction) 不应返回错误: %v", err)
	}
}

// --- endScopedFrame ---

func TestEndScopedFrame(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// complete = false 时不应卸载
	renderer.scoped.seen = map[string]bool{}
	renderer.scoped.complete = false
	renderer.endScopedFrame() // 不应 panic

	// complete = true 但无实例
	renderer.scoped.complete = true
	renderer.endScopedFrame() // 不应 panic
}

// --- instanceID ---

func TestInstanceIDWithForPath(t *testing.T) {
	renderer := &Renderer{
		currentView: "main",
		forPath:     []int{0, 1, 2},
	}
	n := &Node{
		Pos: parser.Pos{Line: 10, Col: 5},
	}

	id := renderer.instanceID(n)
	expected := "main@:10:5/0/1/2"
	if id != expected {
		t.Errorf("instanceID = %q, 期望 %q", id, expected)
	}
}

// --- resolveAttrValue ---

func TestResolveAttrValue(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// 静态值
	a := &Attr{Value: "static", IsDynamic: false}
	val := renderer.resolveAttrValue(a)
	if val != "static" {
		t.Errorf("resolveAttrValue(静态) = %v, 期望 static", val)
	}

	// 已转换的值
	a = &Attr{Converted: 42, IsDynamic: false}
	val = renderer.resolveAttrValue(a)
	if val != 42 {
		t.Errorf("resolveAttrValue(已转换) = %v, 期望 42", val)
	}
}

// --- renderChildrenSkip ---

func TestRenderChildrenSkip(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	children := []*Node{
		{Tag: "text", Text: "keep"},
		{Tag: "slot", Text: "skip"},
		{Tag: "button", Text: "keep2"},
	}

	skip := map[string]bool{"slot": true}

	view := func(c *ui.Context) {
		renderer.renderChildrenSkip(c, children, skip)
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	// 验证渲染了 keep 和 keep2，跳过了 slot
	texts := tt.Texts()
	hasKeep := false
	hasKeep2 := false
	hasSkip := false
	for _, text := range texts {
		if text == "keep" {
			hasKeep = true
		}
		if text == "keep2" {
			hasKeep2 = true
		}
		if text == "skip" {
			hasSkip = true
		}
	}
	if !hasKeep || !hasKeep2 {
		t.Errorf("应渲染 keep 和 keep2，实际: %v", texts)
	}
	if hasSkip {
		t.Error("不应渲染 skip")
	}
}

// --- renderNodeSkipCond ---

func TestRenderNodeSkipCond(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// 普通节点
	n := &Node{Tag: "text", Text: "hello"}

	view := func(c *ui.Context) {
		renderer.renderNodeSkipCond(c, n)
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Frame()

	if !tt.HasText("hello") {
		t.Errorf("应显示 hello，实际: %v", tt.Texts())
	}
}
