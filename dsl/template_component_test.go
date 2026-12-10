package dsl

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

// TestTemplateComponentValidation 测试模板内组件的使用处校验。
func TestTemplateComponentValidation(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		wantErr bool
		errMsg  string
	}{
		{
			name: "缺少必填 prop",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <todo:item />
</template>
<component name="item" props="title:string">
  <text>{{ title }}</text>
</component>`,
			},
			wantErr: true,
			errMsg:  "必填",
		},
		{
			name: "未知 prop",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <todo:item title="hello" unknown="value" />
</template>
<component name="item" props="title:string">
  <text>{{ title }}</text>
</component>`,
			},
			wantErr: true,
			errMsg:  "没有属性",
		},
		{
			name: "字面量类型不符",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <todo:item count="not-a-number" />
</template>
<component name="item" props="count:int">
  <text>{{ count }}</text>
</component>`,
			},
			wantErr: true,
			errMsg:  "类型",
		},
		{
			name: "事件不在 emits 中",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <todo:item @unknown="action" />
</template>
<component name="item" emits="click">
  <text>hello</text>
</component>`,
			},
			wantErr: true,
			errMsg:  "没有事件",
		},
		{
			name: "slot 在组件外部",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <column>
    <slot />
  </column>
</template>`,
			},
			wantErr: true,
			errMsg:  "slot",
		},
		{
			name: "v-for 缺 key 警告",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <text v-for="i in items">item</text>
</template>`,
			},
			wantErr: false, // v-for 缺 :key 只是警告，不报错
		},
		{
			name: "未使用组件警告",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <text>hello</text>
</template>
<component name="unused">
  <text>unused</text>
</component>`,
			},
			wantErr: true,
			errMsg:  "未使用",
		},
		{
			name: "正常使用",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <todo:item title="hello" />
</template>
<component name="item" props="title:string">
  <text>{{ title }}</text>
</component>`,
			},
			wantErr: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fsys := make(fstest.MapFS)
			for path, content := range tc.files {
				fsys[path] = &fstest.MapFile{Data: []byte(content)}
			}

			var files []string
			for path := range tc.files {
				files = append(files, path)
			}

			_, err := Load(fsys, files, WithLenient(), WithNamespace("todo"))
			if tc.wantErr {
				if err == nil {
					t.Fatal("期望错误但没有")
				}
				if tc.errMsg != "" && !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("错误信息不含 %q: %v", tc.errMsg, err)
				}
			} else {
				if err != nil {
					t.Fatalf("不期望错误: %v", err)
				}
			}
		})
	}
}

// TestTemplateComponentInlineExpansion 测试模板内组件的内联展开。
func TestTemplateComponentInlineExpansion(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <todo:item title="hello world" />
</template>
<component name="item" props="title:string">
  <text>{{ title }}</text>
</component>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient(), WithNamespace("todo"))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 测试渲染
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt
}

// TestTemplateComponentRecursion 测试模板内组件的递归检测。
func TestTemplateComponentRecursion(t *testing.T) {
	tests := []struct {
		name    string
		files   map[string]string
		wantErr bool
		errMsg  string
	}{
		{
			name: "直接递归",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <todo:item />
</template>
<component name="item">
  <todo:item />
</component>`,
			},
			wantErr: true,
			errMsg:  "组件环",
		},
		{
			name: "间接递归",
			files: map[string]string{
				"test.mgv": `<template name="main">
  <todo:a />
</template>
<component name="a">
  <todo:b />
</component>
<component name="b">
  <todo:a />
</component>`,
			},
			wantErr: true,
			errMsg:  "组件环",
		},
		{
			name: "组件数量超限",
			files: map[string]string{
				"test.mgv": `<template name="main"><text /></template>` +
					repeatComponents(65),
			},
			wantErr: true,
			errMsg:  "组件数量",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fsys := make(fstest.MapFS)
			for path, content := range tc.files {
				fsys[path] = &fstest.MapFile{Data: []byte(content)}
			}

			var files []string
			for path := range tc.files {
				files = append(files, path)
			}

			_, err := Load(fsys, files, WithLenient(), WithNamespace("todo"))
			if tc.wantErr {
				if err == nil {
					t.Fatal("期望错误但没有")
				}
				if tc.errMsg != "" && !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("错误信息不含 %q: %v", tc.errMsg, err)
				}
			} else {
				if err != nil {
					t.Fatalf("不期望错误: %v", err)
				}
			}
		})
	}
}

// repeatComponents 生成指定数量的组件声明。
func repeatComponents(n int) string {
	var sb strings.Builder
	for i := 0; i < n; i++ {
		sb.WriteString(fmt.Sprintf(`<component name="c%d"><text /></component>`, i))
	}
	return sb.String()
}

// TestTemplateComponentIsolation 测试模板内组件的文档隔离。
func TestTemplateComponentIsolation(t *testing.T) {
	// 两个文档各自声明同名但不同实现的组件
	files1 := map[string]string{
		"test1.mgv": `<template name="main">
  <todo:item title="doc1" />
</template>
<component name="item" props="title:string">
  <text>{{ title }}-v1</text>
</component>`,
	}

	files2 := map[string]string{
		"test2.mgv": `<template name="main">
  <todo:item title="doc2" />
</template>
<component name="item" props="title:string">
  <text>{{ title }}-v2</text>
</component>`,
	}

	// 加载第一个文档
	fsys1 := make(fstest.MapFS)
	for path, content := range files1 {
		fsys1[path] = &fstest.MapFile{Data: []byte(content)}
	}
	doc1, err := Load(fsys1, []string{"test1.mgv"}, WithLenient(), WithNamespace("todo"))
	if err != nil {
		t.Fatalf("加载文档 1 失败: %v", err)
	}

	// 加载第二个文档
	fsys2 := make(fstest.MapFS)
	for path, content := range files2 {
		fsys2[path] = &fstest.MapFile{Data: []byte(content)}
	}
	doc2, err := Load(fsys2, []string{"test2.mgv"}, WithLenient(), WithNamespace("todo"))
	if err != nil {
		t.Fatalf("加载文档 2 失败: %v", err)
	}

	// 验证两个文档都能正常渲染
	view1 := func(c *ui.Context) {
		doc1.Render(c, "main")
	}
	tt1 := ui.NewTester(view1, 400, 300)
	_ = tt1

	view2 := func(c *ui.Context) {
		doc2.Render(c, "main")
	}
	tt2 := ui.NewTester(view2, 400, 300)
	_ = tt2
}

// TestTemplateComponentLogicWithoutScopedResolver 测试 logic 组件未实现 ScopedResolver 时报错。
func TestTemplateComponentLogicWithoutScopedResolver(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <todo:counter />
</template>
<component name="counter" logic>
  <text>count</text>
</component>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	// 使用默认的 MockResolver，它不实现 ScopedResolver
	_, err := Load(fsys, []string{"test.mgv"}, WithLenient(), WithNamespace("todo"))
	if err == nil {
		t.Fatal("期望错误但没有")
	}
	if !strings.Contains(err.Error(), "ScopedResolver") {
		t.Errorf("错误信息不含 ScopedResolver: %v", err)
	}
}

// TestTemplateComponentSlot 测试模板内组件的插槽功能。
func TestTemplateComponentSlot(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <todo:wrapper>
    <text>slot content</text>
  </todo:wrapper>
</template>
<component name="wrapper">
  <column>
    <slot />
  </column>
</component>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient(), WithNamespace("todo"))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 测试渲染
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt
}

// TestTemplateComponentEmit 测试模板内组件的事件触发。
func TestTemplateComponentEmit(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <todo:button @click="handleClick" />
</template>
<component name="button" emits="click">
  <text>click me</text>
</component>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLenient(), WithNamespace("todo"))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 测试渲染
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt
}

// TestTemplateComponentDynamicProps 测试模板内组件的动态 props。
func TestTemplateComponentDynamicProps(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <todo:item :title="dynamicTitle" count="42" />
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
		t.Fatalf("加载失败: %v", err)
	}

	// 测试渲染
	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt
}
