package dsl

import (
	"testing"
	"testing/fstest"
)

// BenchmarkLoad 基准测试：文档加载性能
func BenchmarkLoad(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column>
    <text>hello</text>
    <text>world</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = Load(fsys, []string{"test.mgv"}, WithLenient())
	}
}

// BenchmarkRender 基准测试：渲染性能
func BenchmarkRender(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column>
    <text>hello</text>
    <text>world</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟渲染：遍历视图
		for _, viewName := range doc.Views() {
			_ = viewName
		}
	}
}

// BenchmarkExpressionEval 基准测试：表达式求值性能
func BenchmarkExpressionEval(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column>
    <text>{{ 1 + 2 + 3 }}</text>
    <text>{{ "hello" + " " + "world" }}</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟表达式求值：多次访问视图
		for j := 0; j < 10; j++ {
			_ = doc.Views()
		}
	}
}

// BenchmarkTemplateComponent 基准测试：模板内组件性能
func BenchmarkTemplateComponent(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <todo:item title="hello" count="42" />
  <todo:item title="world" count="99" />
</template>
<component name="item" props="title:string, count:int">
  <text>{{ title }}: {{ count }}</text>
</component>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient(), WithNamespace("todo"))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟组件展开：多次访问视图
		for j := 0; j < 10; j++ {
			_ = doc.Views()
		}
	}
}

// BenchmarkIDLookup 基准测试：ID 查找性能
func BenchmarkIDLookup(b *testing.B) {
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
		b.Fatalf("加载失败: %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = doc.Find("main", "title")
	}
}

// BenchmarkTranslation 基准测试：翻译性能
func BenchmarkTranslation(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>{{ t('greeting') }}</text>
</template>`,
		"locales/en.json": `{
			"greeting": "Hello"
		}`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLocales("locales", "en"))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	catalog := doc.Catalog()
	if catalog == nil {
		b.Fatal("Catalog is nil")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 测试翻译性能
		_ = catalog.Format("en", "greeting")
	}
}

// BenchmarkTranslationCache 基准测试：翻译缓存性能
func BenchmarkTranslationCache(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <text>{{ t('greeting') }}</text>
  <text>{{ t('greeting') }}</text>
  <text>{{ t('greeting') }}</text>
</template>`,
		"locales/en.json": `{
			"greeting": "Hello"
		}`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLocales("locales", "en"))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	catalog := doc.Catalog()
	if catalog == nil {
		b.Fatal("Catalog is nil")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 测试缓存性能：多次翻译同一个键
		for j := 0; j < 100; j++ {
			_ = catalog.Format("en", "greeting")
		}
	}
}
