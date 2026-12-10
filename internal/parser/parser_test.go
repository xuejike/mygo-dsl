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
			name: "auto-height 模板",
			input: `<template name="dialog" auto-height>
  <column padding="16" gap="8">
    <text>第一行</text>
    <text>第二行</text>
  </column>
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				if len(tpls) != 1 {
					t.Fatalf("期望 1 个模板，得到 %d", len(tpls))
				}
				if !tpls[0].AutoHeight {
					t.Error("期望 AutoHeight = true，得到 false")
				}
			},
		},
		{
			name: "无 auto-height 的模板",
			input: `<template name="panel">
  <column />
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				if tpls[0].AutoHeight {
					t.Error("期望 AutoHeight = false，得到 true")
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
				if len(input.VModels) != 1 || input.VModels[0].Name != "" || input.VModels[0].Expr != "query" {
					t.Errorf("VModels = %+v，期望无参 v-model=\"query\"", input.VModels)
				}
			},
		},
		{
			name: "v-model 带参数",
			input: `<template name="x">
  <range-slider v-model:low="a" v-model:high="b" />
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				rs := findNode(tpls[0].Root, "range-slider")
				if rs == nil {
					t.Fatal("未找到 range-slider")
				}
				if len(rs.VModels) != 2 {
					t.Fatalf("期望 2 个 v-model，得到 %d", len(rs.VModels))
				}
				if rs.VModels[0].Name != "low" || rs.VModels[0].Expr != "a" {
					t.Errorf("第一个 v-model = %+v，期望 low=a", rs.VModels[0])
				}
				if rs.VModels[1].Name != "high" || rs.VModels[1].Expr != "b" {
					t.Errorf("第二个 v-model = %+v，期望 high=b", rs.VModels[1])
				}
			},
		},
		{
			name: "命名空间标签",
			input: `<template name="x">
  <onevra:badge text="新" />
</template>`,
			check: func(t *testing.T, tpls []*Template, scs []*Shortcut) {
				badge := findNode(tpls[0].Root, "onevra:badge")
				if badge == nil {
					t.Fatal("未找到 onevra:badge")
				}
				if !badge.SelfClosing {
					t.Error("onevra:badge 应该是自闭合")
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
			tpls, _, scs, errs := Parse("test.mgv", []byte(tc.input))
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

	tpls, _, scs, errs := Parse("test.mgv", []byte(input))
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

	tpls, _, _, errs := Parse("test.mgv", []byte(input))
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

// findSlot 在节点树中查找 <slot /> 标签。
func findSlot(n *Node) *Node {
	if n == nil {
		return nil
	}
	if n.IsSlot {
		return n
	}
	for _, c := range n.Children {
		if found := findSlot(c); found != nil {
			return found
		}
	}
	return nil
}

func TestParseComponent(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		errMsg  string
		check   func(t *testing.T, comps []*Component)
	}{
		{
			name: "合法声明",
			input: `<component name="item" props="title:string, done:bool=false" emits="toggle">
  <text>{{ title }}</text>
</component>`,
			check: func(t *testing.T, comps []*Component) {
				if len(comps) != 1 {
					t.Fatalf("期望 1 个组件，得到 %d", len(comps))
				}
				c := comps[0]
				if c.Name != "item" {
					t.Errorf("Name = %q，期望 item", c.Name)
				}
				if len(c.Props) != 2 {
					t.Fatalf("期望 2 个 props，得到 %d", len(c.Props))
				}
				if c.Props[0].Name != "title" || c.Props[0].Type != "string" || !c.Props[0].Required {
					t.Errorf("props[0] 不正确: %+v", c.Props[0])
				}
				if c.Props[1].Name != "done" || c.Props[1].Type != "bool" || c.Props[1].Default != "false" || c.Props[1].Required {
					t.Errorf("props[1] 不正确: %+v", c.Props[1])
				}
				if len(c.Emits) != 1 || c.Emits[0] != "toggle" {
					t.Errorf("Emits = %v，期望 [toggle]", c.Emits)
				}
			},
		},
		{
			name: "带 logic 属性",
			input: `<component name="counter" logic>
  <text>{{ count }}</text>
</component>`,
			check: func(t *testing.T, comps []*Component) {
				if !comps[0].Logic {
					t.Error("期望 Logic = true")
				}
			},
		},
		{
			name: "含 slot",
			input: `<component name="wrapper">
  <column>
    <slot />
  </column>
</component>`,
			check: func(t *testing.T, comps []*Component) {
				slot := findSlot(comps[0].Root)
				if slot == nil {
					t.Fatal("未找到 <slot />")
				}
				if !slot.IsSlot {
					t.Error("IsSlot 应为 true")
				}
			},
		},
		{
			name:    "缺少 name",
			input:   `<component props="x:string"><text /></component>`,
			wantErr: true,
			errMsg:  "name",
		},
		{
			name:    "name 格式错误",
			input:   `<component name="Item"><text /></component>`,
			wantErr: true,
			errMsg:  "格式错误",
		},
		{
			name:    "props 类型错误",
			input:   `<component name="x" props="y:invalid"><text /></component>`,
			wantErr: true,
			errMsg:  "类型",
		},
		{
			name:    "props 超过 16 个",
			input:   `<component name="x" props="a:string,b:string,c:string,d:string,e:string,f:string,g:string,h:string,i:string,j:string,k:string,l:string,m:string,n:string,o:string,p:string,q:string"><text /></component>`,
			wantErr: true,
			errMsg:  "超过上限",
		},
		{
			name:    "emits 超过 8 个",
			input:   `<component name="x" emits="a,b,c,d,e,f,g,h,i"><text /></component>`,
			wantErr: true,
			errMsg:  "超过上限",
		},
		{
			name:    "prop 名字重复",
			input:   `<component name="x" props="a:string, a:int"><text /></component>`,
			wantErr: true,
			errMsg:  "重复",
		},
		{
			name:    "prop 名字格式错误",
			input:   `<component name="x" props="Invalid:string"><text /></component>`,
			wantErr: true,
			errMsg:  "格式错误",
		},
		{
			name:  "自闭合",
			input: `<component name="empty" />`,
			check: func(t *testing.T, comps []*Component) {
				if len(comps) != 1 {
					t.Fatalf("期望 1 个组件，得到 %d", len(comps))
				}
				if comps[0].Name != "empty" {
					t.Errorf("Name = %q，期望 empty", comps[0].Name)
				}
			},
		},
		{
			name:  "多个组件",
			input: `<component name="a"><text /></component><component name="b"><text /></component>`,
			check: func(t *testing.T, comps []*Component) {
				if len(comps) != 2 {
					t.Fatalf("期望 2 个组件，得到 %d", len(comps))
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, comps, _, errs := Parse("test.mgv", []byte(tc.input))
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
				tc.check(t, comps)
			}
		})
	}
}

func TestParseSlot(t *testing.T) {
	input := `<component name="wrapper">
  <column>
    <slot />
  </column>
</component>`

	_, comps, _, errs := Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("不期望错误: %v", errs)
	}
	if len(comps) != 1 {
		t.Fatalf("期望 1 个组件，得到 %d", len(comps))
	}

	slot := findSlot(comps[0].Root)
	if slot == nil {
		t.Fatal("未找到 <slot />")
	}
	if !slot.IsSlot {
		t.Error("IsSlot 应为 true")
	}
	if slot.Tag != "slot" {
		t.Errorf("Tag = %q，期望 slot", slot.Tag)
	}
}

func TestParseComponentWithTemplate(t *testing.T) {
	// 测试 <component> 与 <template> 共存
	input := `<template name="main">
  <my:item title="hello" />
</template>

<component name="item" props="title:string">
  <text>{{ title }}</text>
</component>`

	tpls, comps, _, errs := Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("不期望错误: %v", errs)
	}
	if len(tpls) != 1 {
		t.Fatalf("期望 1 个模板，得到 %d", len(tpls))
	}
	if len(comps) != 1 {
		t.Fatalf("期望 1 个组件，得到 %d", len(comps))
	}
	if tpls[0].Name != "main" {
		t.Errorf("模板名 = %q，期望 main", tpls[0].Name)
	}
	if comps[0].Name != "item" {
		t.Errorf("组件名 = %q，期望 item", comps[0].Name)
	}
}
