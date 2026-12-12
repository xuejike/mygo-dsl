package dsl

import (
	"testing"
	"testing/fstest"
)

// --- WithComponentViewModel ---

func TestWithComponentViewModel(t *testing.T) {
	// 模板组件使用 ns:name 语法
	src := `<template name="v">
  <column>
    <todo:item />
  </column>
</template>
<component name="item">
  <text>{{ title }}</text>
</component>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Title string
	}
	type CompVM struct {
		Title string
	}

	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Title: "main"}),
		WithNamespace("todo"),
		WithComponentViewModel("item", &CompVM{Title: "test"}),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}

// --- WithComponentViewModelFactory ---

func TestWithComponentViewModelFactory(t *testing.T) {
	src := `<template name="v">
  <column>
    <todo:item />
  </column>
</template>
<component name="item">
  <text>{{ count }}</text>
</component>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}
	type CompVM struct {
		Count int
	}

	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Name: "main"}),
		WithNamespace("todo"),
		WithComponentViewModelFactory("item", func() any {
			return &CompVM{Count: 10}
		}),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}

// --- WithProvide ---

func TestWithProvide(t *testing.T) {
	src := `<template name="v">
  <text>hello</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}
	type MyService struct {
		Name string
	}

	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Name: "test"}),
		WithProvide(&MyService{Name: "svc"}),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}

// --- WithoutGlobals ---

func TestWithoutGlobals(t *testing.T) {
	src := `<template name="v">
  <text>hello</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}

	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Name: "test"}),
		WithoutGlobals(),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}

// --- WithComponentLimits ---

func TestWithComponentLimits(t *testing.T) {
	src := `<template name="v">
  <text>hello</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}

	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Name: "test"}),
		WithComponentLimits(8, 1000, 32),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}

func TestWithComponentLimitsZero(t *testing.T) {
	// 零值不应覆盖默认值
	src := `<template name="v">
  <text>hello</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}

	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Name: "test"}),
		WithComponentLimits(0, 0, 0),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}

// --- WithWindow (nil 窗口防御) ---

func TestWithWindowNil(t *testing.T) {
	src := `<template name="v">
  <text>hello</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}

	// nil 窗口不应 panic
	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Name: "test"}),
		WithWindow(nil),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}

// --- LoadOption 组合 ---

func TestMultipleOptions(t *testing.T) {
	src := `<template name="v">
  <text>hello</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}

	doc, err := Load(fsys, []string{"v.mgv"},
		WithViewModel("v", &VM{Name: "test"}),
		WithLenient(),
		WithStrictProps(),
		WithMockRepeat(3),
		WithPlaceholders(),
		WithNamespace("test"),
		WithImageHandles("avatar", "cover"),
		WithComponentLimits(8, 1000, 32),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if doc == nil {
		t.Error("doc 不应为 nil")
	}
}
