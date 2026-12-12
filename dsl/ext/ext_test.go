package ext

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func noopRender(c *ui.Context, n *Node) {}

func TestClaimNamespaceErrors(t *testing.T) {
	tests := []struct {
		name    string
		ns      string
		wantErr string
	}{
		{name: "非法名字", ns: "Bad", wantErr: "非法命名空间"},
		{name: "太短", ns: "a", wantErr: "非法命名空间"},
		{name: "ui 保留", ns: "ui", wantErr: "保留字"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ClaimNamespace(tc.ns)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("ClaimNamespace(%q) = %v，期望包含 %q", tc.ns, err, tc.wantErr)
			}
		})
	}
	if err := ClaimNamespace("exttest"); err != nil {
		t.Fatalf("首次声明失败: %v", err)
	}
	if err := ClaimNamespace("exttest"); err == nil || !strings.Contains(err.Error(), "已被声明") {
		t.Errorf("重复声明应报错，得到 %v", err)
	}
}

func TestDefineErrors(t *testing.T) {
	if err := ClaimNamespace("extdef"); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		ns      string
		spec    Spec
		wantErr string
	}{
		{
			name: "未声明命名空间", ns: "nosuchns",
			spec:    Spec{Tag: "demo", Render: noopRender},
			wantErr: "未声明",
		},
		{
			name: "非法标签", ns: "extdef",
			spec:    Spec{Tag: "BadTag", Render: noopRender},
			wantErr: "非法标签",
		},
		{
			name: "带前缀标签", ns: "extdef",
			spec:    Spec{Tag: "extdef:demo", Render: noopRender},
			wantErr: "非法标签",
		},
		{
			name: "缺少 Render", ns: "extdef",
			spec:    Spec{Tag: "no-render"},
			wantErr: "缺少 Render",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := Define(tc.ns, tc.spec)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("Define = %v，期望包含 %q", err, tc.wantErr)
			}
		})
	}

	if err := Define("extdef", Spec{Tag: "demo", Render: noopRender}); err != nil {
		t.Fatalf("首次注册失败: %v", err)
	}
	err := Define("extdef", Spec{Tag: "demo", Render: noopRender})
	if err == nil || !strings.Contains(err.Error(), "重复注册") {
		t.Errorf("重复标签应报错，得到 %v", err)
	}
}

func TestOverrideAndLookup(t *testing.T) {
	if err := ClaimNamespace("extovr"); err != nil {
		t.Fatal(err)
	}
	base := Spec{Tag: "widget", Render: noopRender, Constructor: "Base"}
	if err := Define("extovr", base); err != nil {
		t.Fatal(err)
	}
	// 覆盖未注册组件应报错
	if err := Override("extovr", "absent", Spec{Tag: "absent", Render: noopRender}); err == nil {
		t.Error("覆盖未注册组件应报错")
	}
	over := Spec{Tag: "widget", Render: noopRender, Constructor: "Over"}
	if err := Override("extovr", "widget", over); err != nil {
		t.Fatal(err)
	}
	if got := Lookup("extovr", "widget"); got == nil || got.Constructor != "Over" {
		t.Errorf("Lookup 应返回覆盖层，得到 %+v", got)
	}
	if got := LookupBase("extovr", "widget"); got == nil || got.Constructor != "Base" {
		t.Errorf("LookupBase 应返回基础层，得到 %+v", got)
	}
	if got := LookupFull("extovr:widget"); got == nil || got.Constructor != "Over" {
		t.Errorf("LookupFull 应返回覆盖层，得到 %+v", got)
	}
	// Specs 应用覆盖层，SpecsBase 不应用
	for _, s := range Specs("extovr") {
		if s.Tag == "widget" && s.Constructor != "Over" {
			t.Error("Specs 应包含覆盖层")
		}
	}
	for _, s := range SpecsBase("extovr") {
		if s.Tag == "widget" && s.Constructor != "Base" {
			t.Error("SpecsBase 应只含基础层")
		}
	}
}

func TestSplitTag(t *testing.T) {
	tests := []struct {
		full, ns, tag string
	}{
		{"button", "", "button"},
		{"onevra:badge", "onevra", "badge"},
		{"a:b:c", "a", "b:c"},
	}
	for _, tc := range tests {
		ns, tag := SplitTag(tc.full)
		if ns != tc.ns || tag != tc.tag {
			t.Errorf("SplitTag(%q) = (%q, %q)，期望 (%q, %q)", tc.full, ns, tag, tc.ns, tc.tag)
		}
	}
}

func TestNodeAccessors(t *testing.T) {
	s := "hello"
	i := 3
	f := 2.5
	n := &Node{
		Props: map[string]any{
			"label":   "文本",
			"count":   7,
			"ratio":   0.5,
			"padding": []float64{16, 18},
			"labels":  []any{"甲", "乙"},
			"color":   ui.RGB(1, 2, 3),
		},
		Models: map[string]*ModelBinding{
			"":     {Type: ModelString, Ptr: &s},
			"low":  {Type: ModelFloat, Ptr: &f},
			"high": {Type: ModelInt, Ptr: &i},
		},
	}
	if n.Str("label") != "文本" || n.Str("absent") != "" {
		t.Error("Str 取值错误")
	}
	if n.Int("count") != 7 || n.Float("ratio") != 0.5 {
		t.Error("Int/Float 取值错误")
	}
	if got := n.FloatList("padding"); len(got) != 2 || got[0] != 16 || got[1] != 18 {
		t.Errorf("FloatList = %v", got)
	}
	if got := n.Strings("labels"); len(got) != 2 || got[0] != "甲" {
		t.Errorf("Strings = %v", got)
	}
	if n.Color("color") != ui.RGB(1, 2, 3) {
		t.Error("Color 取值错误")
	}
	if n.Model() != "hello" || n.Model("low") != 2.5 || n.Model("high") != 3 {
		t.Error("Model 取值错误")
	}
	if n.Model("absent") != nil {
		t.Error("未绑定模型应返回 nil")
	}
	if p, ok := n.ModelPtr().(*string); !ok || p != &s {
		t.Error("ModelPtr 应返回类型化指针")
	}
}

func TestNodeSlot(t *testing.T) {
	var order []string
	n := &Node{
		Slots: map[string][]*Child{
			"item": {
				{Tag: "item", Text: "一", Render: func() { order = append(order, "一") }},
				{Tag: "item", Text: "二", Render: func() { order = append(order, "二") }},
			},
		},
	}
	if n.Slot("absent") != nil {
		t.Error("无该槽应返回 nil")
	}
	slot := n.Slot("item")
	if slot == nil {
		t.Fatal("item 槽应存在")
	}
	slot()
	if len(order) != 2 || order[0] != "一" || order[1] != "二" {
		t.Errorf("槽渲染顺序错误: %v", order)
	}
	if chs := n.SlotChildren("item"); len(chs) != 2 || chs[1].Text != "二" {
		t.Errorf("SlotChildren = %+v", chs)
	}
}

// --- PropType.String ---

func TestPropTypeString(t *testing.T) {
	tests := []struct {
		pt   PropType
		want string
	}{
		{String, "string"},
		{Int, "int"},
		{Float, "float"},
		{Bool, "bool"},
		{Color, "color"},
		{List, "list"},
		{Any, "any"},
		{FloatList, "float[]"},
		{Strings, "string[]"},
		{PropType(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.pt.String(); got != tt.want {
			t.Errorf("PropType(%d).String() = %q，期望 %q", tt.pt, got, tt.want)
		}
	}
}

// --- ModelType.String ---

func TestModelTypeString(t *testing.T) {
	tests := []struct {
		mt   ModelType
		want string
	}{
		{ModelString, "string"},
		{ModelInt, "int"},
		{ModelFloat, "float"},
		{ModelBool, "bool"},
		{ModelStrings, "[]string"},
		{ModelTime, "time"},
		{ModelColor, "color"},
		{ModelType(99), "unknown"},
	}
	for _, tt := range tests {
		if got := tt.mt.String(); got != tt.want {
			t.Errorf("ModelType(%d).String() = %q，期望 %q", tt.mt, got, tt.want)
		}
	}
}

// --- Node.ID / SetID / Has / Prop ---

func TestNodeIDAndHas(t *testing.T) {
	n := &Node{
		Props: map[string]any{
			"title": "hello",
		},
	}

	// 初始 ID 为空
	if n.ID() != "" {
		t.Errorf("初始 ID 应为空，得到 %q", n.ID())
	}

	// SetID
	n.SetID("my-id")
	if n.ID() != "my-id" {
		t.Errorf("SetID 后 ID = %q，期望 my-id", n.ID())
	}

	// Has
	if !n.Has("title") {
		t.Error("Has(title) 应返回 true")
	}
	if n.Has("nonexistent") {
		t.Error("Has(nonexistent) 应返回 false")
	}

	// Prop
	if n.Prop("title") != "hello" {
		t.Errorf("Prop(title) = %v，期望 hello", n.Prop("title"))
	}
	if n.Prop("nonexistent") != nil {
		t.Errorf("Prop(nonexistent) 应返回 nil，得到 %v", n.Prop("nonexistent"))
	}
}

// --- Node.Bool ---

func TestNodeBool(t *testing.T) {
	tests := []struct {
		name  string
		props map[string]any
		key   string
		want  bool
	}{
		{"bool true", map[string]any{"v": true}, "v", true},
		{"bool false", map[string]any{"v": false}, "v", false},
		{"int 非零", map[string]any{"v": 1}, "v", true},
		{"int 零", map[string]any{"v": 0}, "v", false},
		{"float64 非零", map[string]any{"v": 1.5}, "v", true},
		{"float64 零", map[string]any{"v": 0.0}, "v", false},
		{"string 非空", map[string]any{"v": "hi"}, "v", true},
		{"string 空", map[string]any{"v": ""}, "v", false},
		{"nil", map[string]any{"v": nil}, "v", false},
		{"不存在", map[string]any{}, "v", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &Node{Props: tt.props}
			if got := n.Bool(tt.key); got != tt.want {
				t.Errorf("Bool(%q) = %v，期望 %v", tt.key, got, tt.want)
			}
		})
	}
}

// --- Node.HasEvent ---

func TestNodeHasEvent(t *testing.T) {
	n := &Node{
		Events: map[string]bool{
			"click": true,
		},
	}
	if !n.HasEvent("click") {
		t.Error("HasEvent(click) 应返回 true")
	}
	if n.HasEvent("hover") {
		t.Error("HasEvent(hover) 应返回 false")
	}
}

// --- Node.Float ---

func TestNodeFloat(t *testing.T) {
	tests := []struct {
		name  string
		props map[string]any
		key   string
		want  float64
	}{
		{"float64", map[string]any{"v": 3.14}, "v", 3.14},
		{"float32", map[string]any{"v": float32(2.5)}, "v", float64(float32(2.5))},
		{"int", map[string]any{"v": 42}, "v", 42.0},
		{"int8", map[string]any{"v": int8(8)}, "v", 8.0},
		{"int16", map[string]any{"v": int16(16)}, "v", 16.0},
		{"int32", map[string]any{"v": int32(32)}, "v", 32.0},
		{"int64", map[string]any{"v": int64(64)}, "v", 64.0},
		{"uint", map[string]any{"v": uint(5)}, "v", 5.0},
		{"uint8", map[string]any{"v": uint8(8)}, "v", 8.0},
		{"uint16", map[string]any{"v": uint16(16)}, "v", 16.0},
		{"uint32", map[string]any{"v": uint32(32)}, "v", 32.0},
		{"uint64", map[string]any{"v": uint64(64)}, "v", 64.0},
		{"不存在", map[string]any{}, "v", 0},
		{"非数值", map[string]any{"v": "not a number"}, "v", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &Node{Props: tt.props}
			if got := n.Float(tt.key); got != tt.want {
				t.Errorf("Float(%q) = %v, 期望 %v", tt.key, got, tt.want)
			}
		})
	}
}

// --- Node.Int ---

func TestNodeInt(t *testing.T) {
	tests := []struct {
		name  string
		props map[string]any
		key   string
		want  int
	}{
		{"int", map[string]any{"v": 42}, "v", 42},
		{"int8", map[string]any{"v": int8(8)}, "v", 8},
		{"int16", map[string]any{"v": int16(16)}, "v", 16},
		{"int32", map[string]any{"v": int32(32)}, "v", 32},
		{"int64", map[string]any{"v": int64(64)}, "v", 64},
		{"uint", map[string]any{"v": uint(5)}, "v", 5},
		{"uint8", map[string]any{"v": uint8(8)}, "v", 8},
		{"uint16", map[string]any{"v": uint16(16)}, "v", 16},
		{"uint32", map[string]any{"v": uint32(32)}, "v", 32},
		{"uint64", map[string]any{"v": uint64(64)}, "v", 64},
		{"float64 整数", map[string]any{"v": float64(42)}, "v", 42},
		{"float64 小数截断", map[string]any{"v": 3.9}, "v", 3},
		{"float32", map[string]any{"v": float32(2.5)}, "v", 2},
		{"不存在", map[string]any{}, "v", 0},
		{"非数值", map[string]any{"v": "not a number"}, "v", 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &Node{Props: tt.props}
			if got := n.Int(tt.key); got != tt.want {
				t.Errorf("Int(%q) = %v, 期望 %v", tt.key, got, tt.want)
			}
		})
	}
}

// --- Node.Bool (扩展) ---

func TestNodeBoolExtended(t *testing.T) {
	tests := []struct {
		name  string
		props map[string]any
		key   string
		want  bool
	}{
		// 数值类型
		{"int8 非零", map[string]any{"v": int8(1)}, "v", true},
		{"int8 零", map[string]any{"v": int8(0)}, "v", false},
		{"int16 非零", map[string]any{"v": int16(1)}, "v", true},
		{"int16 零", map[string]any{"v": int16(0)}, "v", false},
		{"int32 非零", map[string]any{"v": int32(1)}, "v", true},
		{"int32 零", map[string]any{"v": int32(0)}, "v", false},
		{"int64 非零", map[string]any{"v": int64(1)}, "v", true},
		{"int64 零", map[string]any{"v": int64(0)}, "v", false},
		{"uint 非零", map[string]any{"v": uint(1)}, "v", true},
		{"uint 零", map[string]any{"v": uint(0)}, "v", false},
		{"uint8 非零", map[string]any{"v": uint8(1)}, "v", true},
		{"uint8 零", map[string]any{"v": uint8(0)}, "v", false},
		{"uint16 非零", map[string]any{"v": uint16(1)}, "v", true},
		{"uint16 零", map[string]any{"v": uint16(0)}, "v", false},
		{"uint32 非零", map[string]any{"v": uint32(1)}, "v", true},
		{"uint32 零", map[string]any{"v": uint32(0)}, "v", false},
		{"uint64 非零", map[string]any{"v": uint64(1)}, "v", true},
		{"uint64 零", map[string]any{"v": uint64(0)}, "v", false},
		{"float32 非零", map[string]any{"v": float32(1.5)}, "v", true},
		{"float32 零", map[string]any{"v": float32(0)}, "v", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := &Node{Props: tt.props}
			if got := n.Bool(tt.key); got != tt.want {
				t.Errorf("Bool(%q) = %v, 期望 %v", tt.key, got, tt.want)
			}
		})
	}
}

// --- Reserved / Namespaces / HasNamespace ---

func TestReserved(t *testing.T) {
	// ui 是保留字
	if !Reserved("ui") {
		t.Error("ui 应是保留字")
	}
	if Reserved("myplugin") {
		t.Error("myplugin 不应是保留字")
	}
}

func TestNamespaces(t *testing.T) {
	// 先声明一个命名空间
	if err := ClaimNamespace("extns"); err != nil {
		t.Fatal(err)
	}
	ns := Namespaces()
	found := false
	for _, n := range ns {
		if n == "extns" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Namespaces 应包含 extns，得到 %v", ns)
	}
}

func TestHasNamespace(t *testing.T) {
	if err := ClaimNamespace("exthas"); err != nil {
		t.Fatal(err)
	}
	if !HasNamespace("exthas") {
		t.Error("HasNamespace(exthas) 应返回 true")
	}
	if HasNamespace("nosuch") {
		t.Error("HasNamespace(nosuch) 应返回 false")
	}
}

// --- isNumericKind ---

func TestIsNumericKind(t *testing.T) {
	tests := []struct {
		kind reflect.Kind
		want bool
	}{
		{reflect.Int, true},
		{reflect.Float64, true},
		{reflect.Uint, true},
		{reflect.String, false},
		{reflect.Bool, false},
	}
	for _, tt := range tests {
		if got := isNumericKind(tt.kind); got != tt.want {
			t.Errorf("isNumericKind(%v) = %v，期望 %v", tt.kind, got, tt.want)
		}
	}
}
