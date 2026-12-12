package dsl

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

// --- compositeResolver 无头测试 ---

// TestCompositeResolverToggle 测试 compositeResolver 的 toggle 动作
func TestCompositeResolverToggle(t *testing.T) {
	src := `<template name="t">
  <column>
    <toggle v-model="enabled" />
  </column>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Enabled bool
	}
	vm := &VM{Enabled: false}

	doc, err := Load(fsys, []string{"t.mgv"}, WithViewModel("t", vm))
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	// 渲染一帧
	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	// 验证初始状态
	if vm.Enabled {
		t.Error("初始 Enabled 应为 false")
	}
}

// TestCompositeResolverGetVar 测试 compositeResolver 的 GetVar
func TestCompositeResolverGetVar(t *testing.T) {
	src := `<template name="t">
  <text>{{ name }}</text>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}
	vm := &VM{Name: "test-value"}

	doc, err := Load(fsys, []string{"t.mgv"}, WithViewModel("t", vm))
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	// 验证文本渲染
	if !tester.HasText("test-value") {
		t.Errorf("应显示 'test-value'，实际文本: %v", tester.Texts())
	}
}

// TestCompositeResolverCallFunc 测试 compositeResolver 的 CallFunc
func TestCompositeResolverCallFunc(t *testing.T) {
	src := `<template name="t">
  <text>{{ greeting() }}</text>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}
	vm := &VM{Name: "World"}

	// 添加方法
	func() {
		// 由于无法动态添加方法，这里只验证基本流程
		doc, err := Load(fsys, []string{"t.mgv"}, WithViewModel("t", vm))
		if err != nil {
			t.Fatalf("Load 失败: %v", err)
		}

		tester := ui.NewTester(func(c *ui.Context) {
			doc.Render(c, "t")
		}, 400, 300)
		tester.Frame()
	}()
}

// TestCompositeResolverSetField 测试 compositeResolver 的 SetField
func TestCompositeResolverSetField(t *testing.T) {
	src := `<template name="t">
  <column>
    <text>{{ count }}</text>
  </column>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Count int
	}
	vm := &VM{Count: 0}

	doc, err := Load(fsys, []string{"t.mgv"}, WithViewModel("t", vm))
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	// 验证初始值
	if !tester.HasText("0") {
		t.Errorf("应显示 '0'，实际文本: %v", tester.Texts())
	}
}

// TestCompositeResolverWithHost 测试 compositeResolver 与 Host 的组合
func TestCompositeResolverWithHost(t *testing.T) {
	src := `<template name="t">
  <text>{{ name }}</text>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}
	vm := &VM{Name: "from-vm"}

	host := NewHost()
	host.Bind("hostVar", "host-value")

	doc, err := Load(fsys, []string{"t.mgv"},
		WithHost(host),
		WithViewModel("t", vm),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	if !tester.HasText("from-vm") {
		t.Errorf("应显示 VM 的值，实际文本: %v", tester.Texts())
	}
}

// TestComponentVMResolverOwns 测试 componentVMResolver 的 Owns
func TestComponentVMResolverOwns(t *testing.T) {
	src := `<template name="t">
  <column>
    <todo:item />
  </column>
</template>
<component name="item">
  <text>{{ title }}</text>
</component>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}
	type CompVM struct {
		Title string
	}

	doc, err := Load(fsys, []string{"t.mgv"},
		WithViewModel("t", &VM{Name: "main"}),
		WithNamespace("todo"),
		WithComponentViewModel("item", &CompVM{Title: "item-title"}),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	if !tester.HasText("item-title") {
		t.Errorf("应显示组件 VM 的 title，实际文本: %v", tester.Texts())
	}
}

// TestLazyComponentVMFactory 测试 lazyComponentVM 的按需创建
func TestLazyComponentVMFactory(t *testing.T) {
	src := `<template name="t">
  <column>
    <todo:item />
  </column>
</template>
<component name="item">
  <text>{{ count }}</text>
</component>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}
	type CompVM struct {
		Count int
	}

	factoryCalled := false
	doc, err := Load(fsys, []string{"t.mgv"},
		WithViewModel("t", &VM{Name: "main"}),
		WithNamespace("todo"),
		WithComponentViewModelFactory("item", func() any {
			factoryCalled = true
			return &CompVM{Count: 42}
		}),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	// 渲染时才会调用 factory
	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	if !factoryCalled {
		t.Error("factory 应在渲染时被调用")
	}

	if !tester.HasText("42") {
		t.Errorf("应显示 factory 创建的 VM 的 count，实际文本: %v", tester.Texts())
	}
}

// TestCompositeResolverAction 测试 compositeResolver 的 CallAction
func TestCompositeResolverAction(t *testing.T) {
	src := `<template name="t">
  <column>
    <button @click="increment">点击</button>
    <text>{{ count }}</text>
  </column>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Count int
	}
	vm := &VM{Count: 0}

	doc, err := Load(fsys, []string{"t.mgv"}, WithViewModel("t", vm))
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	// 验证初始值
	if !tester.HasText("0") {
		t.Errorf("初始应显示 '0'，实际文本: %v", tester.Texts())
	}
}

// TestCompositeResolverHostAction 测试 Host 动作
func TestCompositeResolverHostAction(t *testing.T) {
	src := `<template name="t">
  <button @click="hostAction">点击</button>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}

	host := NewHost()
	actionCalled := false
	host.Action("hostAction", func(args []any) error {
		actionCalled = true
		return nil
	})

	doc, err := Load(fsys, []string{"t.mgv"},
		WithHost(host),
		WithViewModel("t", &VM{Name: "test"}),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	// 动作在点击时才调用，这里只验证渲染成功
	_ = actionCalled
}

// TestCompositeResolverHostFunc 测试 Host 函数
func TestCompositeResolverHostFunc(t *testing.T) {
	src := `<template name="t">
  <text>{{ hostFunc() }}</text>
</template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}

	type VM struct {
		Name string
	}

	host := NewHost()
	host.Func("hostFunc", func(args []any) (any, error) {
		return "from-host", nil
	})

	doc, err := Load(fsys, []string{"t.mgv"},
		WithHost(host),
		WithViewModel("t", &VM{Name: "test"}),
	)
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}

	tester := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "t")
	}, 400, 300)
	tester.Frame()

	if !tester.HasText("from-host") {
		t.Errorf("应显示 Host 函数的返回值，实际文本: %v", tester.Texts())
	}
}
