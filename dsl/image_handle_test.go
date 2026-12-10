package dsl

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestImageHandleSrcMutualExclusion(t *testing.T) {
	src := `<template name="v">
  <image src="./test.png" handle="avatar" />
</template>`
	fsys := fstest.MapFS{
		"v.mgv":     {Data: []byte(src)},
		"test.png": {Data: []byte("fake png")},
	}

	_, err := Load(fsys, []string{"v.mgv"}, WithLenient())
	if err == nil {
		t.Fatal("期望报错，因为 image 同时指定了 src 和 handle")
	}
	if !strings.Contains(err.Error(), "互斥") {
		t.Errorf("期望错误信息包含 '互斥'，得到: %v", err)
	}
}

func TestAvatarHandleSrcMutualExclusion(t *testing.T) {
	// avatar 没有 src 属性，所以这个测试不适用
	// 只测试 handle 属性未声明的情况
	src := `<template name="v">
  <avatar name="test" handle="unknown" />
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	_, err := Load(fsys, []string{"v.mgv"},
		WithLenient(),
		WithImageHandles("avatar", "logo"), // 只声明了 avatar 和 logo
	)
	if err == nil {
		t.Fatal("期望报错，因为 handle 'unknown' 未在 WithImageHandles 中声明")
	}
	if !strings.Contains(err.Error(), "未在 WithImageHandles 中声明") {
		t.Errorf("期望错误信息包含 '未在 WithImageHandles 中声明'，得到: %v", err)
	}
}

func TestImageHandleNotDeclared(t *testing.T) {
	src := `<template name="v">
  <image handle="unknown" />
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	_, err := Load(fsys, []string{"v.mgv"},
		WithLenient(),
		WithImageHandles("avatar", "logo"), // 只声明了 avatar 和 logo
	)
	if err == nil {
		t.Fatal("期望报错，因为 handle 'unknown' 未在 WithImageHandles 中声明")
	}
	if !strings.Contains(err.Error(), "未在 WithImageHandles 中声明") {
		t.Errorf("期望错误信息包含 '未在 WithImageHandles 中声明'，得到: %v", err)
	}
}

func TestImageHandleDeclared(t *testing.T) {
	src := `<template name="v">
  <image handle="avatar" />
</template>`
	fsys := fstest.MapFS{"v.mgv": {Data: []byte(src)}}

	// 不应该报错
	_, err := Load(fsys, []string{"v.mgv"},
		WithLenient(),
		WithImageHandles("avatar", "logo"),
	)
	if err != nil {
		t.Errorf("不应该报错: %v", err)
	}
}
