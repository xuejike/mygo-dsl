package ext

import (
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
