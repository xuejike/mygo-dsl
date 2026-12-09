package parser

import (
	"strings"
	"testing"
)

func TestParseBasicTemplate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		errMsg  string
		check   func(t *testing.T, tpls []*Template, scs []*Shortcut)
	}{
		{
			name: "简单模板",
			input: `<template name="panel">
  <column fill>
    <text>hello</text>
  </column>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				if len(tpls) != 1 {
					t.Fatalf("期望 1 个模板，得到 %d", len(tpls))
				}
				if tpls[0].Name != "panel" {
					t.Errorf("模板名 = %q，期望 panel", tpls[0].Name)
				}
			},
		},
		{
			name: "带主题的模板",
			input: `<template name="settings" theme="onevra">
  <column />
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				if tpls[0].Theme != "onevra" {
					t.Errorf("Theme = %q，期望 onevra", tpls[0].Theme)
				}
			},
		},
		{
			name: "多个模板",
			input: `<template name="a"><column /></template>
<template name="b"><row /></template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				if len(tpls) != 2 {
					t.Fatalf("期望 2 个模板，得到 %d", len(tpls))
				}
			},
		},
		{
			name:    "缺少 name",
			input:   `<template><column /></template>`,
			wantErr: true,
			errMsg:  "name",
		},
		{
			name:    "标签未闭合",
			input:   `<template name="x"><column></template>`,
			wantErr: true,
			errMsg:  "未闭合",
		},
		{
			name: "无值属性",
			input: `<template name="x">
  <column fill>
    <text single-line>hello</text>
  </column>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				root := tpls[0].Root
				if root == nil {
					t.Fatal("Root 为 nil")
				}
				// 找到 column 节点
				col := findNode(root, "column")
				if col == nil {
					t.Fatal("未找到 column 节点")
				}
				hasFill := false
				for _, a := range col.Attrs {
					if a.Name == "fill" && a.Value == "true" {
						hasFill = true
					}
				}
				if !hasFill {
					t.Error("column 缺少 fill=true 属性")
				}
			},
		},
		{
			name: "动态属性",
			input: `<template name="x">
  <column :gap="theme.space(2)">
    <text :color="theme.textMuted">hello</text>
  </column>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				col := findNode(tpls[0].Root, "column")
				if col == nil {
					t.Fatal("未找到 column")
				}
				hasGap := false
				for _, a := range col.Attrs {
					if a.Name == "gap" && a.IsDynamic && a.Value == "theme.space(2)" {
						hasGap = true
					}
				}
				if !hasGap {
					t.Error("column 缺少 :gap 动态属性")
				}
			},
		},
		{
			name: "事件属性",
			input: `<template name="x">
  <button @click="doSomething">click</button>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				btn := findNode(tpls[0].Root, "button")
				if btn == nil {
					t.Fatal("未找到 button")
				}
				hasClick := false
				for _, a := range btn.Attrs {
					if a.Name == "click" && a.IsEvent && a.Value == "doSomething" {
						hasClick = true
					}
				}
				if !hasClick {
					t.Error("button 缺少 @click 事件")
				}
			},
		},
		{
			name: "v-if/v-else",
			input: `<template name="x">
  <column>
    <text v-if="recording">recording</text>
    <text v-else>idle</text>
  </column>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				col := findNode(tpls[0].Root, "column")
				if col == nil || len(col.Children) < 2 {
					t.Fatal("column 子节点不足")
				}
				if col.Children[0].VIf == nil {
					t.Error("第一个 text 缺少 v-if")
				}
				if !col.Children[1].VElse {
					t.Error("第二个 text 缺少 v-else")
				}
			},
		},
		{
			name: "v-for 单变量",
			input: `<template name="x">
  <row v-for="i in range(10)">
    <text>{{ i }}</text>
  </row>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				row := findNode(tpls[0].Root, "row")
				if row == nil {
					t.Fatal("未找到 row")
				}
				if row.VFor == nil {
					t.Fatal("row 缺少 v-for")
				}
				if row.VFor.Var != "i" {
					t.Errorf("VFor.Var = %q，期望 i", row.VFor.Var)
				}
				if row.VFor.Expr != "range(10)" {
					t.Errorf("VFor.Expr = %q，期望 range(10)", row.VFor.Expr)
				}
			},
		},
		{
			name: "v-for 双变量",
			input: `<template name="x">
  <row v-for="(rule, i) in ignore">
    <text>{{ rule }}</text>
  </row>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				row := findNode(tpls[0].Root, "row")
				if row == nil || row.VFor == nil {
					t.Fatal("row 或 v-for 为 nil")
				}
				if row.VFor.Item != "rule" {
					t.Errorf("VFor.Item = %q，期望 rule", row.VFor.Item)
				}
				if row.VFor.Index != "i" {
					t.Errorf("VFor.Index = %q，期望 i", row.VFor.Index)
				}
			},
		},
		{
			name: "v-model",
			input: `<template name="x">
  <text-input v-model="query" />
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				input := findNode(tpls[0].Root, "text-input")
				if input == nil {
					t.Fatal("未找到 text-input")
				}
				if input.VModel != "query" {
					t.Errorf("VModel = %q，期望 query", input.VModel)
				}
			},
		},
		{
			name: "文本插值",
			input: `<template name="x">
  <text>{{ t('hello') }}</text>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				text := findNode(tpls[0].Root, "text")
				if text == nil {
					t.Fatal("未找到 text")
				}
				// 插值可能在子文本节点中
				hasInterp := len(text.Interpolations) > 0
				if !hasInterp {
					for _, child := range text.Children {
						if len(child.Interpolations) > 0 {
							hasInterp = true
							break
						}
					}
				}
				if !hasInterp {
					t.Error("text 或其子节点缺少插值")
				}
			},
		},
		{
			name: "注释",
			input: `<template name="x">
  <!-- 这是注释 -->
  <text>hello</text>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				if len(tpls) != 1 {
					t.Fatalf("期望 1 个模板，得到 %d", len(tpls))
				}
			},
		},
		{
			name: "自闭合标签",
			input: `<template name="x">
  <divider />
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				div := findNode(tpls[0].Root, "divider")
				if div == nil {
					t.Fatal("未找到 divider")
				}
				if !div.SelfClosing {
					t.Error("divider 应该是自闭合")
				}
			},
		},
		{
			name: "script 标签报错",
			input: `<template name="x"><text>hi</text></template>
<script>var x = 1;</script>`,
			wantErr: true,
			errMsg:  "script",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tpls, scs, errs := Parse("test.mgv", []byte(tc.input))
			if tc.wantErr {
				if len(errs) == 0 {
					t.Fatal("期望错误但没有")
				}
				if tc.errMsg != "" {
					found := false
					for _, e := range errs {
						if strings.Contains(e.Error(), tc.errMsg) {
							found = true
							break
						}
					}
					if !found {
						t.Errorf("错误信息不含 %q: %v", tc.errMsg, errs)
					}
				}
				return
			}
			if len(errs) > 0 {
				t.Fatalf("不期望错误: %v", errs)
			}
			if tc.check != nil {
				tc.check(t, tpls, scs)
			}
		})
	}
}

func TestParseShortcuts(t *testing.T) {
	input := `<template name="x"><text>hi</text></template>
<shortcuts>
  <shortcut mod="Cmd" key="Q" global @press="quit" />
  <shortcut key="Escape" :when="selActive" @press="clearSelection" />
</shortcuts>`

	tpls, scs, errs := Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("不期望错误: %v", errs)
	}
	if len(tpls) != 1 {
		t.Fatalf("期望 1 个模板，得到 %d", len(tpls))
	}
	if len(scs) != 2 {
		t.Fatalf("期望 2 个快捷键，得到 %d", len(scs))
	}
	if scs[0].Mod != "Cmd" || scs[0].Key != "Q" || !scs[0].Global || scs[0].Action != "quit" {
		t.Errorf("快捷键 0 不正确: %+v", scs[0])
	}
	if scs[1].Key != "Escape" || scs[1].WhenExpr != "selActive" || scs[1].Action != "clearSelection" {
		t.Errorf("快捷键 1 不正确: %+v", scs[1])
	}
}

func TestParseKeepsCase(t *testing.T) {
	input := `<template name="x">
  <text fontSize="11" singleLine>hello</text>
</template>`

	tpls, _, errs := Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("不期望错误: %v", errs)
	}
	text := findNode(tpls[0].Root, "text")
	if text == nil {
		t.Fatal("未找到 text")
	}
	hasFontSize := false
	for _, a := range text.Attrs {
		if a.Name == "fontSize" {
			hasFontSize = true
		}
	}
	if !hasFontSize {
		t.Error("属性名大小写未保持")
	}
}

func findNode(n *Node, tag string) *Node {
	if n == nil {
		return nil
	}
	if n.Tag == tag {
		return n
	}
	for _, c := range n.Children {
		if found := findNode(c, tag); found != nil {
			return found
		}
	}
	return nil
}
