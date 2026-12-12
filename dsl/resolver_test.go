package dsl

import (
	"fmt"
	"sort"
	"testing"
	"testing/fstest"
)

// --- MockResolver ---

func TestMockResolverGetVar(t *testing.T) {
	m := NewMockResolver()
	m.SetVar("name", "hello")
	m.SetField("count", 42)

	// 从 vars 获取
	v, ok := m.GetVar("name")
	if !ok || v != "hello" {
		t.Errorf("GetVar(name) = %v, %v，期望 hello, true", v, ok)
	}

	// 从 fields 获取（回落）
	v, ok = m.GetVar("count")
	if !ok || v != 42 {
		t.Errorf("GetVar(count) = %v, %v，期望 42, true", v, ok)
	}

	// 不存在的变量
	_, ok = m.GetVar("nonexistent")
	if ok {
		t.Error("不存在的变量应返回 false")
	}
}

func TestMockResolverCallFunc(t *testing.T) {
	m := NewMockResolver()
	m.SetFunction("add", func(args []any) (any, error) {
		if len(args) != 2 {
			return nil, fmt.Errorf("期望 2 个参数")
		}
		a, _ := args[0].(int)
		b, _ := args[1].(int)
		return a + b, nil
	})

	// 正常调用
	result, err := m.CallFunc("add", []any{1, 2})
	if err != nil {
		t.Fatalf("CallFunc(add) 错误: %v", err)
	}
	if result != 3 {
		t.Errorf("CallFunc(add, [1,2]) = %v，期望 3", result)
	}

	// 不存在的函数
	result, err = m.CallFunc("nonexistent", nil)
	if err != nil {
		t.Errorf("不存在的函数不应返回错误，得到: %v", err)
	}
	if result != nil {
		t.Errorf("不存在的函数应返回 nil，得到: %v", result)
	}
}

func TestMockResolverCallAction(t *testing.T) {
	m := NewMockResolver()
	called := false
	m.SetAction("doSomething", func(args []any) error {
		called = true
		return nil
	})

	// 正常调用
	err := m.CallAction("doSomething", nil)
	if err != nil {
		t.Fatalf("CallAction(doSomething) 错误: %v", err)
	}
	if !called {
		t.Error("动作应被调用")
	}

	// 带错误的动作
	m.SetAction("fail", func(args []any) error {
		return fmt.Errorf("故意失败")
	})
	err = m.CallAction("fail", nil)
	if err == nil || err.Error() != "故意失败" {
		t.Errorf("CallAction(fail) = %v，期望 '故意失败'", err)
	}

	// 不存在的动作
	err = m.CallAction("nonexistent", nil)
	if err != nil {
		t.Errorf("不存在的动作不应返回错误，得到: %v", err)
	}
}

func TestMockResolverSetField(t *testing.T) {
	m := NewMockResolver()

	err := m.SetField("name", "world")
	if err != nil {
		t.Fatalf("SetField 错误: %v", err)
	}

	// SetField 后应能通过 GetVar 获取（回落）
	v, ok := m.GetVar("name")
	if !ok || v != "world" {
		t.Errorf("SetField 后 GetVar(name) = %v, %v，期望 world, true", v, ok)
	}
}

// --- ChangeTracker ---

func TestChangeTrackerBasic(t *testing.T) {
	ct := NewChangeTracker()

	// 初始无变更
	if ct.HasChanges() {
		t.Error("新建的 ChangeTracker 不应有变更")
	}
	if fields := ct.ChangedFields(); len(fields) != 0 {
		t.Errorf("新建的 ChangedFields 应为空，得到 %v", fields)
	}

	// 标记变更
	ct.Changed("name")
	if !ct.HasChanges() {
		t.Error("标记变更后应有变更")
	}

	// 重复标记同一字段
	ct.Changed("name")
	fields := ct.ChangedFields()
	if len(fields) != 1 || fields[0] != "name" {
		t.Errorf("ChangedFields = %v，期望 [name]", fields)
	}

	// 标记多个字段
	ct.Changed("count")
	fields = ct.ChangedFields()
	sort.Strings(fields)
	if len(fields) != 2 || fields[0] != "count" || fields[1] != "name" {
		t.Errorf("ChangedFields = %v，期望 [count name]", fields)
	}

	// 重置
	ct.Reset()
	if ct.HasChanges() {
		t.Error("重置后不应有变更")
	}
	if fields := ct.ChangedFields(); len(fields) != 0 {
		t.Errorf("重置后 ChangedFields 应为空，得到 %v", fields)
	}
}

func TestWithResolverMutualExclusion(t *testing.T) {
	src := `<template name="v">
  <text>{{ name }}</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	// 创建 mock resolver
	mockResolver := NewMockResolver()
	mockResolver.SetVar("name", "test")

	// 创建 ViewModel
	type VM struct {
		Name string
	}
	vm := &VM{Name: "test"}

	// 测试同时使用 WithResolver 和 WithViewModel 应该报错
	_, err := Load(fsys, []string{"v.mgv"},
		WithResolver("v", mockResolver),
		WithViewModel("v", vm),
		WithLenient(),
	)

	if err == nil {
		t.Error("期望报错，因为同时使用了 WithResolver 和 WithViewModel")
	}
	if err != nil && !contains(err.Error(), "互斥") {
		t.Errorf("期望错误信息包含 '互斥'，得到: %v", err)
	}
}

func TestWithResolverAlone(t *testing.T) {
	src := `<template name="v">
  <text>{{ name }}</text>
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	// 创建 mock resolver
	mockResolver := NewMockResolver()
	mockResolver.SetVar("name", "test")

	// 单独使用 WithResolver 应该成功
	doc, err := Load(fsys, []string{"v.mgv"},
		WithResolver("v", mockResolver),
	)

	if err != nil {
		t.Errorf("不应该报错: %v", err)
	}
	if doc == nil {
		t.Error("文档不应该为 nil")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
