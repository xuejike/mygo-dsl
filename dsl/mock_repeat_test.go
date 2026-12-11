package dsl

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

// 宽松模式下 mock 列表按 WithMockRepeat 展开为 n 行。
func TestMockRepeatExpandsVFor(t *testing.T) {
	src := `<template name="p"><column><text v-for="it in items" :key="it">{{ it }}</text></column></template>`
	fsys := fstest.MapFS{"p.mgv": {Data: []byte(src)}}
	doc, err := Load(fsys, []string{"p.mgv"}, WithLenient(), WithMockRepeat(3))
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "p") }, 300, 300)
	tt.Frame()
	for _, name := range []string{"⟨items[0]⟩", "⟨items[2]⟩"} {
		if _, ok := tt.Access(name); !ok {
			t.Errorf("应渲染 mock 行 %s", name)
		}
	}
	if _, ok := tt.Access("⟨items[3]⟩"); ok {
		t.Error("不应超过 repeat 行数")
	}
}

// WithStrictProps 把未声明属性升级为加载错误，并给出近似属性提示。
func TestStrictPropsRejectsTypo(t *testing.T) {
	src := `<template name="p"><column paddign="8"><text>x</text></column></template>`
	fsys := fstest.MapFS{"p.mgv": {Data: []byte(src)}}
	if _, err := Load(fsys, []string{"p.mgv"}, WithLenient()); err != nil {
		t.Fatalf("默认模式只应警告: %v", err)
	}
	_, err := Load(fsys, []string{"p.mgv"}, WithLenient(), WithStrictProps())
	if err == nil {
		t.Fatal("严格模式应报错")
	}
	if !strings.Contains(err.Error(), "paddign") || !strings.Contains(err.Error(), "padding") {
		t.Fatalf("错误应包含拼写与近似属性提示: %v", err)
	}
}

// :key 不应被当作未声明属性告警。
func TestKeyAttrNoWarning(t *testing.T) {
	src := `<template name="p"><column><text v-for="x in [1,2]" :key="x">{{ x }}</text></column></template>`
	fsys := fstest.MapFS{"p.mgv": {Data: []byte(src)}}
	doc, err := Load(fsys, []string{"p.mgv"}, WithLenient(), WithStrictProps())
	if err != nil {
		t.Fatalf("key 不应触发严格模式错误: %v", err)
	}
	for _, w := range doc.Warnings {
		if strings.Contains(w, `"key"`) {
			t.Errorf("不应有 key 警告: %s", w)
		}
	}
}
