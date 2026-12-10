package dsl

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestAutoHeightParse(t *testing.T) {
	// 测试解析器正确识别 auto-height 属性
	src := `<template name="dialog" auto-height>
  <column padding="16" gap="8">
    <text>第一行</text>
    <text>第二行</text>
  </column>
</template>`

	// T3 修复：使用 fstest.MapFS 而不是写入源码目录
	fsys := fstest.MapFS{
		"test_auto_height.mgv": &fstest.MapFile{Data: []byte(src)},
	}

	doc, err := Load(fsys, []string{"test_auto_height.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	// 验证视图存在
	views := doc.Views()
	if len(views) != 1 || views[0] != "dialog" {
		t.Errorf("期望视图 [dialog]，得到 %v", views)
	}

	// 验证 NeedsAutoHeight
	if !doc.NeedsAutoHeight("dialog") {
		t.Error("NeedsAutoHeight(dialog) 期望 true")
	}
	if doc.NeedsAutoHeight("nonexistent") {
		t.Error("NeedsAutoHeight(nonexistent) 期望 false")
	}
}

func TestAutoHeightWithoutFlag(t *testing.T) {
	// 测试没有 auto-height 的模板
	src := `<template name="panel">
  <column>
    <text>内容</text>
  </column>
</template>`

	// T3 修复：使用 fstest.MapFS
	fsys := fstest.MapFS{
		"test_no_auto_height.mgv": &fstest.MapFile{Data: []byte(src)},
	}

	doc, err := Load(fsys, []string{"test_no_auto_height.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	if doc.NeedsAutoHeight("panel") {
		t.Error("NeedsAutoHeight(panel) 期望 false（无 auto-height 属性）")
	}
}

func TestAutoHeightMultiple视图(t *testing.T) {
	// 测试多个视图，部分有 auto-height
	src1 := `<template name="dialog" auto-height>
  <column>
    <text>对话框</text>
  </column>
</template>`
	src2 := `<template name="sidebar">
  <column>
    <text>侧边栏</text>
  </column>
</template>`

	// T3 修复：使用临时目录
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "dialog.mgv"), []byte(src1), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "sidebar.mgv"), []byte(src2), 0644); err != nil {
		t.Fatal(err)
	}

	fsys := os.DirFS(tmpDir)
	doc, err := Load(fsys, []string{"dialog.mgv", "sidebar.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	if !doc.NeedsAutoHeight("dialog") {
		t.Error("NeedsAutoHeight(dialog) 期望 true")
	}
	if doc.NeedsAutoHeight("sidebar") {
		t.Error("NeedsAutoHeight(sidebar) 期望 false")
	}
}
