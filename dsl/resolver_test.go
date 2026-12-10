package dsl

import (
	"testing"
	"testing/fstest"
)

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
