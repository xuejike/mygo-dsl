package render

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// --- Handle 基础方法 ---

func TestHandleNil(t *testing.T) {
	var h *Handle

	if h.Tag() != "" {
		t.Error("nil Handle.Tag() 应返回空")
	}
	if h.Exists() {
		t.Error("nil Handle.Exists() 应返回 false")
	}
	if _, ok := h.Prop("x"); ok {
		t.Error("nil Handle.Prop() 应返回 false")
	}
	if _, ok := h.Value(); ok {
		t.Error("nil Handle.Value() 应返回 false")
	}
	if h.Rect() != (Rect{}) {
		t.Error("nil Handle.Rect() 应返回零值")
	}
	if h.State() != (ComponentState{}) {
		t.Error("nil Handle.State() 应返回零值")
	}
}

func TestHandleNotExists(t *testing.T) {
	h := &Handle{exists: false}

	if h.Tag() != "" {
		t.Error("不存在的 Handle.Tag() 应返回空")
	}
	if h.Exists() {
		t.Error("不存在的 Handle.Exists() 应返回 false")
	}
	if _, ok := h.Prop("x"); ok {
		t.Error("不存在的 Handle.Prop() 应返回 false")
	}
	if _, ok := h.Value(); ok {
		t.Error("不存在的 Handle.Value() 应返回 false")
	}
}

func TestHandleTag(t *testing.T) {
	h := &Handle{tag: "button", exists: true}
	if h.Tag() != "button" {
		t.Errorf("Tag() = %q，期望 button", h.Tag())
	}
}

func TestHandleProp(t *testing.T) {
	h := &Handle{
		exists: true,
		props:  map[string]any{"title": "hello", "count": 42},
	}

	v, ok := h.Prop("title")
	if !ok || v != "hello" {
		t.Errorf("Prop(title) = %v, %v，期望 hello, true", v, ok)
	}

	v, ok = h.Prop("count")
	if !ok || v != 42 {
		t.Errorf("Prop(count) = %v, %v，期望 42, true", v, ok)
	}

	_, ok = h.Prop("nonexistent")
	if ok {
		t.Error("不存在的属性应返回 false")
	}
}

func TestHandlePropNilMap(t *testing.T) {
	h := &Handle{exists: true, props: nil}
	if _, ok := h.Prop("x"); ok {
		t.Error("props 为 nil 时应返回 false")
	}
}

func TestHandleValue(t *testing.T) {
	h := &Handle{
		exists: true,
		values: map[string]any{"": "default", "low": 10, "high": 90},
	}

	// 默认 key
	v, ok := h.Value()
	if !ok || v != "default" {
		t.Errorf("Value() = %v, %v，期望 default, true", v, ok)
	}

	// 指定 key
	v, ok = h.Value("low")
	if !ok || v != 10 {
		t.Errorf("Value(low) = %v, %v，期望 10, true", v, ok)
	}

	v, ok = h.Value("high")
	if !ok || v != 90 {
		t.Errorf("Value(high) = %v, %v，期望 90, true", v, ok)
	}
}

func TestHandleValueNilMap(t *testing.T) {
	h := &Handle{exists: true, values: nil}
	if _, ok := h.Value(); ok {
		t.Error("values 为 nil 时应返回 false")
	}
}

func TestHandleRect(t *testing.T) {
	h := &Handle{
		exists: true,
		rect:   Rect{X: 10, Y: 20, Width: 100, Height: 50},
	}
	r := h.Rect()
	if r.X != 10 || r.Y != 20 || r.Width != 100 || r.Height != 50 {
		t.Errorf("Rect() = %+v，期望 {10 20 100 50}", r)
	}
}

func TestHandleState(t *testing.T) {
	h := &Handle{
		exists: true,
		state:  ComponentState{Hovered: true, Focused: false, Visible: true},
	}
	s := h.State()
	if !s.Hovered || s.Focused || !s.Visible {
		t.Errorf("State() = %+v，期望 {true false false false true}", s)
	}
}

// --- validatePropType ---

func TestValidatePropType(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		propType ext.PropType
		want     bool
	}{
		// nil 允许任何类型
		{"nil 任何类型", nil, ext.String, true},
		{"nil 整数", nil, ext.Int, true},

		// String
		{"字符串匹配", "hello", ext.String, true},
		{"字符串不匹配", 42, ext.String, false},

		// Int
		{"int 匹配", int(42), ext.Int, true},
		{"int64 匹配", int64(42), ext.Int, true},
		{"float64 匹配 int", float64(42), ext.Int, true},
		{"string 不匹配 int", "42", ext.Int, false},

		// Float
		{"float64 匹配", float64(3.14), ext.Float, true},
		{"float32 匹配", float32(3.14), ext.Float, true},
		{"int 匹配 float", int(42), ext.Float, true},
		{"string 不匹配 float", "3.14", ext.Float, false},

		// Bool
		{"bool 匹配", true, ext.Bool, true},
		{"bool 不匹配", "true", ext.Bool, false},

		// Color
		{"Color 匹配", ui.Color{}, ext.Color, true},
		{"Color 不匹配", "#fff", ext.Color, false},

		// List
		{"切片匹配", []any{1, 2}, ext.List, true},
		{"数组匹配", [2]int{1, 2}, ext.List, true},
		{"非切片不匹配", 42, ext.List, false},

		// Strings
		{"字符串切片匹配", []string{"a", "b"}, ext.Strings, true},
		{"非切片不匹配", "ab", ext.Strings, false},

		// 未知类型
		{"未知类型允许", 42, ext.PropType(99), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validatePropType(tt.value, tt.propType)
			if got != tt.want {
				t.Errorf("validatePropType(%v, %v) = %v，期望 %v", tt.value, tt.propType, got, tt.want)
			}
		})
	}
}

// --- findNodeByID ---

func TestFindNodeByID(t *testing.T) {
	root := &Node{
		ID:  "root",
		Tag: "column",
		Children: []*Node{
			{ID: "child1", Tag: "text"},
			{
				ID:  "child2",
				Tag: "row",
				Children: []*Node{
					{ID: "grandchild", Tag: "button"},
				},
			},
		},
	}

	// 查找根节点
	found := findNodeByID(root, "root")
	if found != root {
		t.Error("应找到根节点")
	}

	// 查找直接子节点
	found = findNodeByID(root, "child1")
	if found == nil || found.Tag != "text" {
		t.Error("应找到 child1")
	}

	// 查找嵌套节点
	found = findNodeByID(root, "grandchild")
	if found == nil || found.Tag != "button" {
		t.Error("应找到 grandchild")
	}

	// 查找不存在的节点
	found = findNodeByID(root, "nonexistent")
	if found != nil {
		t.Error("不存在的节点应返回 nil")
	}

	// nil 输入
	found = findNodeByID(nil, "root")
	if found != nil {
		t.Error("nil 输入应返回 nil")
	}
}

func TestFindNodeByIDTemplateComp(t *testing.T) {
	root := &Node{
		ID:           "root",
		Tag:          "my-comp",
		IsTemplateComp: true,
		TemplateRoot: &Node{
			ID:  "inner",
			Tag: "text",
		},
	}

	// 查找模板内组件内部的节点
	found := findNodeByID(root, "inner")
	if found == nil || found.Tag != "text" {
		t.Error("应找到模板内组件的节点")
	}
}

// --- ClearIDRegistry ---

func TestClearIDRegistry(t *testing.T) {
	r := &Renderer{
		idRegistry:   map[string]*Handle{"a": {}, "b": {}},
		idDuplicates: map[string]bool{},
		idByView:     map[string]map[string]bool{"v1": {"a": true}},
		overrides:    map[string]map[string]any{"a": {"x": 1}, "c": {"y": 2}},
	}

	r.ClearIDRegistry()

	if len(r.idRegistry) != 0 {
		t.Error("idRegistry 应被清空")
	}
	if len(r.idByView) != 0 {
		t.Error("idByView 应被清空")
	}
	// prevFrameIDs 应保存之前的 ID
	if len(r.prevFrameIDs) != 2 {
		t.Errorf("prevFrameIDs 长度 = %d，期望 2", len(r.prevFrameIDs))
	}
	// overrides 中不在 prevFrameIDs 的应被清理
	if _, ok := r.overrides["c"]; ok {
		t.Error("不在 prevFrameIDs 的 overrides 应被清理")
	}
	// 在 prevFrameIDs 的应保留一帧
	if _, ok := r.overrides["a"]; !ok {
		t.Error("在 prevFrameIDs 的 overrides 应保留一帧")
	}
}

// --- RegisterID ---

func TestRegisterID(t *testing.T) {
	r := &Renderer{
		idRegistry:   make(map[string]*Handle),
		idDuplicates: make(map[string]bool),
		idByView:     make(map[string]map[string]bool),
		overrides:    make(map[string]map[string]any),
	}

	n := &Node{ID: "test", Tag: "button"}
	r.RegisterID("test", n, "view1", false, map[string]any{"title": "hi"})

	// 应注册成功
	h, ok := r.idRegistry["test"]
	if !ok {
		t.Fatal("ID 应被注册")
	}
	if h.tag != "button" {
		t.Errorf("tag = %q，期望 button", h.tag)
	}
	if !h.exists {
		t.Error("exists 应为 true")
	}

	// 应按视图索引
	if !r.idByView["view1"]["test"] {
		t.Error("应按视图索引")
	}
}

func TestRegisterIDEmpty(t *testing.T) {
	r := &Renderer{
		idRegistry:   make(map[string]*Handle),
		idDuplicates: make(map[string]bool),
		idByView:     make(map[string]map[string]bool),
	}

	// 空 ID 应跳过
	r.RegisterID("", &Node{}, "view1", false, nil)
	if len(r.idRegistry) != 0 {
		t.Error("空 ID 不应注册")
	}
}

func TestRegisterIDDuplicate(t *testing.T) {
	r := &Renderer{
		idRegistry:   make(map[string]*Handle),
		idDuplicates: make(map[string]bool),
		idByView:     make(map[string]map[string]bool),
	}

	n := &Node{ID: "dup", Tag: "button"}
	r.RegisterID("dup", n, "view1", false, nil)
	r.RegisterID("dup", n, "view1", false, nil) // 重复

	// 应只注册一次
	if len(r.idRegistry) != 1 {
		t.Error("重复 ID 应只注册一次")
	}
}

func TestRegisterIDDuplicateDynamic(t *testing.T) {
	r := &Renderer{
		idRegistry:   make(map[string]*Handle),
		idDuplicates: make(map[string]bool),
		idByView:     make(map[string]map[string]bool),
		errSeen:      make(map[string]bool), // logError 需要
	}

	n := &Node{ID: "dup", Tag: "button"}
	r.RegisterID("dup", n, "view1", true, nil)
	r.RegisterID("dup", n, "view1", true, nil) // 动态 ID 重复

	// 应标记为重复
	if !r.idDuplicates["dup"] {
		t.Error("动态 ID 重复应被标记")
	}
}

func TestRegisterIDDefaultView(t *testing.T) {
	r := &Renderer{
		idRegistry:   make(map[string]*Handle),
		idDuplicates: make(map[string]bool),
		idByView:     make(map[string]map[string]bool),
		currentView:  "default-view",
	}

	n := &Node{ID: "test", Tag: "button"}
	r.RegisterID("test", n, "", false, nil) // viewName 为空

	// 应使用 currentView
	if !r.idByView["default-view"]["test"] {
		t.Error("应使用 currentView 作为默认视图")
	}
}
