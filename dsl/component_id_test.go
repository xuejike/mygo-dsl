package dsl

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

// TestComponentID 测试组件 id 支持。
func TestComponentID(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text id="title">hello</text>
  <text :id="'dynamic-' + i">world</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	_, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
}

// TestComponentIDDuplicate 测试静态 id 重复检查。
func TestComponentIDDuplicate(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text id="title">hello</text>
  <text id="title">world</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	_, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err == nil {
		t.Fatal("期望错误但没有")
	}
	if !strings.Contains(err.Error(), "重复") {
		t.Errorf("错误信息不含 '重复': %v", err)
	}
}

// TestComponentIDInDifferentViews 测试不同视图可以有相同 id。
func TestComponentIDInDifferentViews(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="view1">
  <text id="title">hello</text>
</template>
<template name="view2">
  <text id="title">world</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	_, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
}

// TestDocumentFind 测试 Document.Find 功能。
func TestDocumentFind(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text id="title">hello</text>
  <column id="panel">
    <text id="content">world</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 渲染一帧
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt

	// 查找组件
	handle, ok := doc.Find("main", "title")
	if !ok {
		t.Fatal("未找到 id='title' 的组件")
	}
	if !handle.Exists() {
		t.Error("组件应该存在")
	}
	if handle.Tag() != "text" {
		t.Errorf("Tag() = %q, 期望 'text'", handle.Tag())
	}

	// 查找嵌套组件
	handle2, ok := doc.Find("main", "content")
	if !ok {
		t.Fatal("未找到 id='content' 的组件")
	}
	if handle2.Tag() != "text" {
		t.Errorf("Tag() = %q, 期望 'text'", handle2.Tag())
	}

	// 查找不存在的 id
	_, ok = doc.Find("main", "nonexistent")
	if ok {
		t.Error("不应该找到不存在的 id")
	}
}

// TestHandleFind 测试 Handle.Find 子树查找。
func TestHandleFind(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column id="panel">
    <text id="inner">hello</text>
  </column>
  <text id="outer">world</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 渲染一帧
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt

	// 从 panel 句柄查找子树内的 inner
	panel, ok := doc.Find("main", "panel")
	if !ok {
		t.Fatal("未找到 id='panel' 的组件")
	}

	inner, ok := panel.Find("inner")
	if !ok {
		t.Fatal("在 panel 子树内未找到 id='inner' 的组件")
	}
	if inner.Tag() != "text" {
		t.Errorf("Tag() = %q, 期望 'text'", inner.Tag())
	}

	// 从 panel 子树查找 outer 应该找不到（不在子树内）
	_, ok = panel.Find("outer")
	if ok {
		t.Error("在 panel 子树内不应该找到 outer")
	}
}

// TestDynamicID 测试动态 id。
func TestDynamicID(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text :id="'dynamic-' + 'id'">hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 渲染一帧
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt

	// 查找动态 id
	handle, ok := doc.Find("main", "dynamic-id")
	if !ok {
		t.Fatal("未找到动态 id='dynamic-id' 的组件")
	}
	if !handle.Exists() {
		t.Error("组件应该存在")
	}
}

// TestSetPropClearProp 测试属性覆盖。
func TestSetPropClearProp(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text id="title" color="red">hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 渲染一帧
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt

	// 查找组件
	handle, ok := doc.Find("main", "title")
	if !ok {
		t.Fatal("未找到 id='title' 的组件")
	}

	// 设置覆盖
	err = handle.SetProp("disabled", true)
	if err != nil {
		t.Fatalf("SetProp 失败: %v", err)
	}

	// 清除覆盖
	err = handle.ClearProp("disabled")
	if err != nil {
		t.Fatalf("ClearProp 失败: %v", err)
	}

	// 设置不存在的属性应该报错
	err = handle.SetProp("nonexistent", "value")
	if err == nil {
		t.Error("设置不存在的属性应该报错")
	}
}
