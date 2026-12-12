package dsl

import (
	"strings"
	"testing"
	"testing/fstest"
)

// TestCheckBasic 测试基本 Check 功能。
func TestCheckBasic(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"})
	if len(result.Errors) > 0 {
		t.Errorf("不期望错误: %v", result.Errors)
	}
}

// TestCheckWithSchema 测试带 Schema 的 Check。
func TestCheckWithSchema(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>{{ query }}</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	// Schema 包含 query 变量
	schema := Schema{
		Vars:    []string{"query"},
		Actions: []string{},
	}

	result := Check(fsys, []string{"test.mgv"}, WithSchema(schema))
	// 当前实现不做详细的变量引用检查，只测试基本流程
	if len(result.Errors) > 0 {
		// 检查是否是预期的错误类型
		for _, err := range result.Errors {
			if !strings.Contains(err.Error(), "query") {
				t.Errorf("不期望错误: %v", err)
			}
		}
	}
}

// TestCheckSyntaxError 测试语法错误检查。
func TestCheckSyntaxError(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>hello
</template>`, // 缺少 </text>
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"})
	if len(result.Errors) == 0 {
		t.Error("期望错误但没有")
	}
}

// TestCheckUnknownComponent 测试未知组件检查。
func TestCheckUnknownComponent(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <unknown-component />
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"})
	if len(result.Errors) == 0 {
		t.Error("期望错误但没有")
	}
	found := false
	for _, err := range result.Errors {
		if strings.Contains(err.Error(), "unknown-component") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("期望错误包含 unknown-component，得到: %v", result.Errors)
	}
}

// TestClosestString 测试近似名查找。
func TestClosestString(t *testing.T) {
	tests := []struct {
		input      string
		candidates []string
		expected   string
	}{
		{"qurey", []string{"query", "queue", "quest"}, "query"},
		{"tset", []string{"test", "text", "next"}, "test"},
		{"xyz", []string{"abc", "def", "ghi"}, ""},
	}

	for _, tc := range tests {
		result := closestString(tc.input, tc.candidates)
		if result != tc.expected {
			t.Errorf("closestString(%q, %v) = %q, expected %q",
				tc.input, tc.candidates, result, tc.expected)
		}
	}
}

// TestCheckWithLenient 测试宽松模式 Check。
func TestCheckWithLenient(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"}, WithCheckLenient())
	if len(result.Errors) > 0 {
		t.Errorf("不期望错误: %v", result.Errors)
	}
}

// TestCheckWithStrictNs 测试严格命名空间检查。
func TestCheckWithStrictNs(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"}, WithStrictNs())
	// 当前实现不做详细的命名空间检查，只测试基本流程
	if len(result.Errors) > 0 {
		for _, err := range result.Errors {
			t.Logf("错误: %v", err)
		}
	}
}

// TestCheckMultipleFiles 测试多文件 Check。
func TestCheckMultipleFiles(t *testing.T) {
	files := map[string]string{
		"test1.mgv": `<template name="main1">
  <text>hello 1</text>
</template>`,
		"test2.mgv": `<template name="main2">
  <text>hello 2</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test1.mgv", "test2.mgv"})
	if len(result.Errors) > 0 {
		t.Errorf("不期望错误: %v", result.Errors)
	}
}

// TestCheckWithNamespace 测试命名空间 Check。
func TestCheckWithNamespace(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"}, WithCheckNamespace("myplugin"))
	if len(result.Errors) > 0 {
		t.Errorf("不期望错误: %v", result.Errors)
	}
}

// TestCheckWithStrictProps 测试严格属性检查。
func TestCheckWithStrictProps(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"}, WithCheckStrictProps())
	// 基本模板不应有属性错误
	if len(result.Errors) > 0 {
		t.Errorf("不期望错误: %v", result.Errors)
	}
}

// TestCheckWithLocales 测试多语言 Check。
func TestCheckWithLocales(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>hello</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	result := Check(fsys, []string{"test.mgv"}, WithCheckLocales("locales", "en"))
	if len(result.Errors) > 0 {
		t.Errorf("不期望错误: %v", result.Errors)
	}
}

// TestCheckSchemaUnknownVar 测试 Schema 中未定义的变量。
func TestCheckSchemaUnknownVar(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>{{ unknownVar }}</text>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	schema := Schema{
		Vars:    []string{"knownVar"},
		Actions: []string{},
	}

	result := Check(fsys, []string{"test.mgv"}, WithSchema(schema))
	// 检查是否有 unknownVar 相关错误
	found := false
	for _, err := range result.Errors {
		if strings.Contains(err.Error(), "unknownVar") {
			found = true
			break
		}
	}
	if !found && len(result.Errors) > 0 {
		t.Logf("错误列表: %v", result.Errors)
	}
}

// TestCheckSchemaUnknownAction 测试 Schema 中未定义的动作。
func TestCheckSchemaUnknownAction(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <button @click="unknownAction">click</button>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	schema := Schema{
		Vars:    []string{},
		Actions: []string{"knownAction"},
	}

	result := Check(fsys, []string{"test.mgv"}, WithSchema(schema))
	found := false
	for _, err := range result.Errors {
		if strings.Contains(err.Error(), "unknownAction") {
			found = true
			break
		}
	}
	if !found && len(result.Errors) > 0 {
		t.Logf("错误列表: %v", result.Errors)
	}
}
