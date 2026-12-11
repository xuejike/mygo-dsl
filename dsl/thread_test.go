package dsl

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// TestToggleWithRunOnMain 测试 toggle 动作通过 RunOnMain 钩子执行（任务 5.3）
func TestToggleWithRunOnMain(t *testing.T) {
	type VM struct {
		Flag bool
	}

	vm := &VM{Flag: false}
	var hookCalled bool
	var hookFn func()

	// 创建带 RunOnMain 钩子的配置
	cfg := &loadConfig{
		viewModels: map[string]any{"test": vm},
		runOnMain: func(fn func()) {
			hookCalled = true
			hookFn = fn
			fn() // 立即执行以模拟主线程
		},
	}

	// 创建 compositeResolver
	b, errs := viewmodel.Bind(vm, "test")
	if len(errs) > 0 {
		t.Fatalf("绑定 ViewModel 失败: %v", errs)
	}

	resolver := &compositeResolver{
		vm:        b,
		runOnMain: cfg.runOnMain,
	}

	// 执行 toggle（字段名 lowerFirst: Flag -> flag）
	if err := resolver.CallAction("toggle", []any{"flag"}); err != nil {
		t.Fatalf("toggle 执行失败: %v", err)
	}

	// 验证钩子被调用
	if !hookCalled {
		t.Error("RunOnMain 钩子未被调用")
	}

	// 验证函数被传递
	if hookFn == nil {
		t.Error("传递给钩子的函数为 nil")
	}

	// 验证状态已改变
	if !vm.Flag {
		t.Error("Flag 应该被切换为 true")
	}
}

// TestToggleWithoutRunOnMain 测试 toggle 动作在无钩子时直接执行
func TestToggleWithoutRunOnMain(t *testing.T) {
	type VM struct {
		Flag bool
	}

	vm := &VM{Flag: false}

	// 创建不带 RunOnMain 钩子的配置
	cfg := &loadConfig{
		viewModels: map[string]any{"test": vm},
	}

	// 创建 compositeResolver
	b, errs := viewmodel.Bind(vm, "test")
	if len(errs) > 0 {
		t.Fatalf("绑定 ViewModel 失败: %v", errs)
	}

	resolver := &compositeResolver{
		vm:        b,
		runOnMain: cfg.runOnMain, // nil
	}

	// 执行 toggle（字段名 lowerFirst: Flag -> flag）
	if err := resolver.CallAction("toggle", []any{"flag"}); err != nil {
		t.Fatalf("toggle 执行失败: %v", err)
	}

	// 验证状态已改变（直接执行，无钩子）
	if !vm.Flag {
		t.Error("Flag 应该被切换为 true")
	}
}

// TestWithRunOnMainOption 测试 WithRunOnMain 选项（任务 5.2）
func TestWithRunOnMainOption(t *testing.T) {
	var hookCalled bool
	hook := func(fn func()) {
		hookCalled = true
		fn()
	}

	cfg := &loadConfig{}
	opt := WithRunOnMain(hook)
	opt(cfg)

	if cfg.runOnMain == nil {
		t.Error("runOnMain 未设置")
	}

	// 调用钩子验证
	cfg.runOnMain(func() {})
	if !hookCalled {
		t.Error("钩子未被调用")
	}
}

// TestWithRefreshOption 测试 WithRefresh 选项（任务 5.2）
func TestWithRefreshOption(t *testing.T) {
	var refreshCalled bool
	refresh := func() {
		refreshCalled = true
	}

	cfg := &loadConfig{}
	opt := WithRefresh(refresh)
	opt(cfg)

	if cfg.refresh == nil {
		t.Error("refresh 未设置")
	}

	// 调用刷新函数验证
	cfg.refresh()
	if !refreshCalled {
		t.Error("刷新函数未被调用")
	}
}

// TestPrecompileInvalidExpression 测试非法表达式在加载期报错（任务 5.4）
func TestPrecompileInvalidExpression(t *testing.T) {
	// 创建包含非法表达式的模板
	content := `<template name="test">
  <button @tap="remove(i +)">Click</button>
</template>`

	fsys := fstest.MapFS{
		"test.mgv": &fstest.MapFile{Data: []byte(content)},
	}

	// 尝试加载，应该失败
	_, err := Load(fsys, []string{"test.mgv"})
	if err == nil {
		t.Error("应该返回错误，因为表达式 'i +' 非法")
	}

	// 验证错误信息包含位置信息
	if err != nil {
		errStr := err.Error()
		if !strings.Contains(errStr, "test.mgv") && !strings.Contains(errStr, "1:") {
			t.Errorf("错误信息应包含文件名或行号，实际: %v", err)
		}
	}
}

// TestPrecompileValidExpression 测试合法表达式在加载期编译成功
func TestPrecompileValidExpression(t *testing.T) {
	// 创建包含合法表达式的模板（使用 text 组件，不需要事件）
	content := `<template name="test">
  <text>Hello</text>
</template>`

	fsys := fstest.MapFS{
		"test.mgv": &fstest.MapFile{Data: []byte(content)},
	}

	// 尝试加载，应该成功
	_, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Errorf("加载失败: %v", err)
	}
}

// TestPrecompileShortcutWithArgs 测试快捷键带参数的预编译（任务 5.4）
func TestPrecompileShortcutWithArgs(t *testing.T) {
	// 创建包含快捷键的模板（使用 @press 属性）
	content := `<template name="test">
  <text>Hello</text>
</template>
<shortcuts>
  <shortcut mod="Ctrl" key="S" @press="save(id)" />
</shortcuts>`

	fsys := fstest.MapFS{
		"test.mgv": &fstest.MapFile{Data: []byte(content)},
	}

	// 尝试加载，应该成功
	_, err := Load(fsys, []string{"test.mgv"}, WithLenient())
	if err != nil {
		t.Errorf("加载失败: %v", err)
	}
}

// TestPrecompileShortcutInvalidArgs 测试快捷键非法参数在加载期报错
func TestPrecompileShortcutInvalidArgs(t *testing.T) {
	// 创建包含非法快捷键的模板
	content := `<template name="test">
  <text>Hello</text>
</template>
<shortcuts>
  <shortcut mod="Ctrl" key="S" @press="save(item +)" />
</shortcuts>`

	fsys := fstest.MapFS{
		"test.mgv": &fstest.MapFile{Data: []byte(content)},
	}

	// 尝试加载，应该失败
	_, err := Load(fsys, []string{"test.mgv"})
	if err == nil {
		t.Error("应该返回错误，因为快捷键表达式 'item +' 非法")
	}
}
