package dsl

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// 测试用扩展组件：具名子槽与多 v-model。
func init() {
	if err := ext.ClaimNamespace("dsltest"); err != nil {
		panic(err)
	}
	err := ext.Define("dsltest", ext.Spec{
		Tag:       "split-demo",
		Slots:     []string{"first", "second"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			ui.Row(c).Children(func() {
				ui.Column(c).Grow(1).Children(func() {
					if s := n.Slot("first"); s != nil {
						s()
					}
				})
				ui.Column(c).Grow(1).Children(func() {
					if s := n.Slot("second"); s != nil {
						s()
					}
				})
			})
		},
	})
	if err != nil {
		panic(err)
	}
	err = ext.Define("dsltest", ext.Spec{
		Tag: "range-demo",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
		},
		Models: []ext.Model{
			{Name: "low", Type: ext.ModelFloat},
			{Name: "high", Type: ext.ModelFloat},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			lo, hi := 0.0, 0.0
			if p, ok := n.ModelPtr("low").(*float64); ok && p != nil {
				lo = *p
			}
			if p, ok := n.ModelPtr("high").(*float64); ok && p != nil {
				hi = *p
			}
			label := n.Str("label")
			if label == "" {
				label = "区间"
			}
			ui.Text(c, fmt.Sprintf("%s %.0f-%.0f", label, lo, hi))
		},
	})
	if err != nil {
		panic(err)
	}
	// 第二个测试命名空间：与 dsltest 有同名标签 range-demo，但属性不同
	if err := ext.ClaimNamespace("dsltest2"); err != nil {
		panic(err)
	}
	err = ext.Define("dsltest2", ext.Spec{
		Tag: "range-demo",
		Props: []ext.Prop{
			{Name: "title", Type: ext.String},
			{Name: "label", Type: ext.String},
			{Name: "extra-prop", Type: ext.String},
		},
		Models: []ext.Model{
			{Name: "low", Type: ext.ModelFloat},
			{Name: "high", Type: ext.ModelFloat},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			ui.Text(c, "dsltest2 range-demo")
		},
	})
	if err != nil {
		panic(err)
	}
}

func TestNamedSlots(t *testing.T) {
	src := `<template name="v">
  <dsltest:split-demo>
    <first><text>左侧内容</text></first>
    <second><text>右侧内容</text></second>
  </dsltest:split-demo>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}
	doc, err := Load(fsys, []string{"v.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "v") }, 400, 300)
	tt.Frame()
	if !tt.HasText("左侧内容") || !tt.HasText("右侧内容") {
		t.Errorf("具名子槽内容未渲染: %v", tt.Texts())
	}
}

// rangeVM 用指针字段直连宿主状态（与 openDitto PanelVM 一致）。
type rangeVM struct {
	Low  float64
	High float64
}

func TestNamedVModel(t *testing.T) {
	src := `<template name="v">
  <dsltest:range-demo v-model:low="low" v-model:high="high" />
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}
	vm := &rangeVM{Low: 10, High: 90}
	doc, err := Load(fsys, []string{"v.mgv"}, WithViewModel("v", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "v") }, 400, 300)
	tt.Frame()
	if !tt.HasText("区间 10-90") {
		t.Errorf("v-model:name 取值错误: %v", tt.Texts())
	}
}

func TestSpecValidation(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		wantErr     string
		wantWarning string
	}{
		{
			name: "未知属性降级为警告",
			src: `<template name="v">
  <text nosuchprop="1">x</text>
</template>`,
			wantWarning: "未声明属性",
		},
		{
			name: "未知属性降级为警告（命名空间组件）",
			src: `<template name="v">
  <dsltest:range-demo unknownprop="1" />
</template>`,
			wantWarning: "未声明属性",
		},
		{
			name: "未知属性降级为警告（额外属性）",
			src: `<template name="v">
  <dsltest:range-demo extra-prop="1" />
</template>`,
			wantWarning: "未声明属性",
		},
		{
			name: "未导入扩展库提示",
			src: `<template name="v">
  <onevra:carousel />
</template>`,
			wantErr: "请导入",
		},
		{
			name: "未知事件",
			src: `<template name="v">
  <text @nosuchevent="act">x</text>
</template>`,
			wantErr: "没有事件",
		},
		{
			name: "不支持 v-model",
			src: `<template name="v">
  <divider v-model="x" />
</template>`,
			wantErr: "不支持 v-model",
		},
		{
			name: "不支持 v-model 参数",
			src: `<template name="v">
  <dsltest:range-demo v-model:mid="x" />
</template>`,
			wantErr: "不支持 v-model:mid",
		},
		{
			name: "v-model 参数重复",
			src: `<template name="v">
  <dsltest:range-demo v-model:low="a" v-model:low="b" />
</template>`,
			wantErr: "重复",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"v.mgv": {Data: []byte(tc.src)}}
			doc, err := Load(fsys, []string{"v.mgv"}, WithLenient())
			
			if tc.wantErr != "" {
				// 期望错误的情况
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Errorf("期望错误包含 %q，得到 %v", tc.wantErr, err)
				}
			} else if tc.wantWarning != "" {
				// 期望警告的情况
				if err != nil {
					t.Errorf("期望加载成功但得到错误: %v", err)
					return
				}
				if doc == nil {
					t.Error("期望返回 Document 但得到 nil")
					return
				}
				// 检查警告
				hasWarning := false
				for _, w := range doc.Warnings {
					if strings.Contains(w, tc.wantWarning) {
						hasWarning = true
						break
					}
				}
				if !hasWarning {
					t.Errorf("期望警告包含 %q，得到警告: %v", tc.wantWarning, doc.Warnings)
				}
			}
		})
	}
}

func TestVModelTypeMismatch(t *testing.T) {
	src := `<template name="v">
  <dsltest:range-demo v-model:low="low" />
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}
	vm := &struct{ Low string }{Low: "not-a-number"}
	_, err := Load(fsys, []string{"v.mgv"}, WithViewModel("v", vm))
	if err == nil || !strings.Contains(err.Error(), "期望 float") {
		t.Errorf("期望类型不符错误，得到 %v", err)
	}
}

func TestPlaceholders(t *testing.T) {
	src := `<template name="v">
  <column>
    <fancy:badge text="新" />
  </column>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}
	// 未声明命名空间：宽松 + 占位应加载成功
	doc, err := Load(fsys, []string{"v.mgv"}, WithLenient(), WithPlaceholders())
	if err != nil {
		t.Fatalf("占位模式加载失败: %v", err)
	}
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "v") }, 400, 300)
	tt.Frame()
	if !tt.HasText("fancy:badge") || !tt.HasText("命名空间 fancy 未声明") {
		t.Errorf("应渲染占位框并提示命名空间未声明: %v", tt.Texts())
	}
	// 非占位模式应报命名空间错误
	_, err = Load(fsys, []string{"v.mgv"}, WithLenient())
	if err == nil || !strings.Contains(err.Error(), "命名空间") {
		t.Errorf("期望命名空间错误，得到 %v", err)
	}
}