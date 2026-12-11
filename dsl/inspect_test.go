package dsl

import (
	"testing"
	"testing/fstest"
)

// TestInspectTree 验证模板树导出的字段完整性
func TestInspectTree(t *testing.T) {
	src := `<template name="demo" auto-height>
  <column id="root" padding="8 12" gap="6">
    <text font-size="12" :color="theme.textMuted">标题</text>
    <button @click="save">保存</button>
    <text>{{ count() }} 项</text>
    <row v-for="item in items" v-if="ready">
      <text :id="item.id">{{ item.name }}</text>
    </row>
    <input v-model="name" v-model:low="lowVal" />
  </column>
</template>`
	fsys := fstest.MapFS{"demo.mgv": &fstest.MapFile{Data: []byte(src)}}
	res, err := Inspect(fsys, []string{"demo.mgv"})
	if err != nil {
		t.Fatalf("Inspect 失败: %v", err)
	}
	if res.Version != InspectSchemaVersion {
		t.Errorf("版本 = %d, 期望 %d", res.Version, InspectSchemaVersion)
	}
	if len(res.Views) != 1 {
		t.Fatalf("视图数 = %d, 期望 1", len(res.Views))
	}
	v := res.Views[0]
	if v.Name != "demo" || !v.AutoHeight {
		t.Errorf("视图元信息错误: %+v", v)
	}
	root := v.Root
	if root.Tag != "column" || root.ID != "root" {
		t.Fatalf("根节点错误: %+v", root)
	}
	if root.Props["padding"] != "8 12" || root.Props["gap"] != "6" {
		t.Errorf("静态属性错误: %v", root.Props)
	}
	if len(root.Children) != 5 {
		t.Fatalf("子节点数 = %d, 期望 5", len(root.Children))
	}

	title := root.Children[0]
	if title.Text != "标题" || title.DynamicProps["color"] != "theme.textMuted" {
		t.Errorf("文本节点错误: %+v", title)
	}
	btn := root.Children[1]
	if btn.Events["click"] != "save" {
		t.Errorf("事件导出错误: %v", btn.Events)
	}
	interp := root.Children[2]
	if len(interp.Interpolations) != 1 || interp.Interpolations[0] != "count()" {
		t.Errorf("插值导出错误: %+v", interp)
	}
	loop := root.Children[3]
	if loop.VFor != "items" || loop.VIf != "ready" {
		t.Errorf("指令导出错误: vFor=%q vIf=%q", loop.VFor, loop.VIf)
	}
	input := root.Children[4]
	if input.VModels[""] != "name" || input.VModels["low"] != "lowVal" {
		t.Errorf("v-model 导出错误: %v", input.VModels)
	}
}

// TestInspectViewOrder 验证多视图按名称排序（输出确定性）
func TestInspectViewOrder(t *testing.T) {
	src := `<template name="zeta"><text>Z</text></template>
<template name="alpha"><text>A</text></template>`
	fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}
	res, err := Inspect(fsys, []string{"t.mgv"})
	if err != nil {
		t.Fatalf("Inspect 失败: %v", err)
	}
	if len(res.Views) != 2 || res.Views[0].Name != "alpha" || res.Views[1].Name != "zeta" {
		t.Errorf("视图顺序错误: %+v", res.Views)
	}
}

// TestInspectComponent 验证模板内组件声明导出
func TestInspectComponent(t *testing.T) {
	src := `<component name="card" props="title:string=默认" emits="close">
  <column><text>{{ title }}</text></column>
</component>
<template name="main"><card title="你好" /></template>`
	fsys := fstest.MapFS{"c.mgv": &fstest.MapFile{Data: []byte(src)}}
	res, err := Inspect(fsys, []string{"c.mgv"})
	if err != nil {
		t.Fatalf("Inspect 失败: %v", err)
	}
	if len(res.Components) != 1 {
		t.Fatalf("组件数 = %d, 期望 1", len(res.Components))
	}
	c := res.Components[0]
	if c.Name != "card" || len(c.Emits) != 1 || c.Emits[0] != "close" {
		t.Errorf("组件声明错误: %+v", c)
	}
	if c.Root == nil || c.Root.Tag != "column" {
		t.Errorf("组件模板树错误: %+v", c.Root)
	}
}

// TestInspectParseError 验证语法错误会返回错误
func TestInspectParseError(t *testing.T) {
	fsys := fstest.MapFS{"bad.mgv": &fstest.MapFile{Data: []byte(`<template name="x"><text>未闭合</template>`)}}
	if _, err := Inspect(fsys, []string{"bad.mgv"}); err == nil {
		t.Errorf("语法错误应返回错误")
	}
}
