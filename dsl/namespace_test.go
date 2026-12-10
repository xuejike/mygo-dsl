package dsl

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
)

// TestNamespaceErrors 验证命名空间解析错误（dsl-namespaces 规格）。
func TestNamespaceErrors(t *testing.T) {
	tests := []struct {
		name    string
		src     string
		opts    []LoadOption
		wantErr string
	}{
		{
			name: "ui: 前缀提示去掉",
			src: `<template name="v">
  <ui:column><text>hi</text></ui:column>
</template>`,
			opts:    []LoadOption{WithLenient()},
			wantErr: "去掉 ui:",
		},
		{
			name: "未声明命名空间",
			src: `<template name="v">
  <onevra:select />
</template>`,
			opts:    []LoadOption{WithLenient()},
			wantErr: "未声明",
		},
		{
			name: "未知命名空间不属于当前文档",
			src: `<template name="v">
  <other:item />
</template>`,
			opts:    []LoadOption{WithLenient(), WithNamespace("todo")},
			wantErr: "不属于当前文档",
		},
		{
			name: "WithNamespace 非法名字",
			src: `<template name="v">
  <text>hi</text>
</template>`,
			opts:    []LoadOption{WithLenient(), WithNamespace("Bad")},
			wantErr: "非法命名空间",
		},
		{
			name: "WithNamespace 保留字",
			src: `<template name="v">
  <text>hi</text>
</template>`,
			opts:    []LoadOption{WithLenient(), WithNamespace("onevra")},
			wantErr: "被保留",
		},
		{
			name: "近似名提示",
			src: `<template name="v">
  <colun><text>hi</text></colun>
</template>`,
			opts:    []LoadOption{WithLenient()},
			wantErr: "是否想用 column",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fsys := fstest.MapFS{"v.mgv": {Data: []byte(tc.src)}}
			_, err := Load(fsys, []string{"v.mgv"}, tc.opts...)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("期望错误包含 %q，得到 %v", tc.wantErr, err)
			}
		})
	}
}

// TestRegisterRestrictions 验证全局 Go 组件的命名限制（dsl-namespaces 规格）。
func TestRegisterRestrictions(t *testing.T) {
	type dummy struct{}

	// 保留命名空间前缀
	err := TryRegister(&dummy{}, As("onevra:x"))
	if err == nil || !strings.Contains(err.Error(), "保留") {
		t.Errorf("保留命名空间应报错，得到 %v", err)
	}

	// 任何命名空间前缀
	err = TryRegister(&dummy{}, As("fancy:widget"))
	if err == nil || !strings.Contains(err.Error(), "必须无前缀") {
		t.Errorf("带前缀应报错，得到 %v", err)
	}

	// 与核心组件重名
	err = TryRegister(&dummy{}, As("column"))
	if err == nil || !strings.Contains(err.Error(), "重名") {
		t.Errorf("核心重名应报错，得到 %v", err)
	}
}

// TestExcludedComponents 验证排除清单的专用错误信息（dsl-mygo-components 规格）
func TestExcludedComponents(t *testing.T) {
	tests := []struct {
		tag     string
		wantErr string
	}{
		{"web-view", "需要 Go 平台对象"},
		{"native-view", "需要 Go 平台对象"},
		{"video", "需要 Go 平台对象"},
		{"key-capture", "mygo 无对应控件"},
		{"stack", "mygo 无对应控件"},
		{"canvas", "mygo 无对应控件"},
		{"pointer-area", "mygo 无对应控件"},
		{"split-button", "请使用 menu-button"},
		{"checkbox-base", "*Base 构造不由 DSL 提供"},
	}

	for _, tt := range tests {
		t.Run(tt.tag, func(t *testing.T) {
			src := fmt.Sprintf(`<template name="t"><%s /></template>`, tt.tag)
			fsys := fstest.MapFS{"t.mgv": &fstest.MapFile{Data: []byte(src)}}
			_, err := Load(fsys, []string{"t.mgv"})
			if err == nil {
				t.Fatalf("期望加载失败")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("错误信息应包含 %q，实际：%v", tt.wantErr, err)
			}
			if !strings.Contains(err.Error(), "dsl.Register") {
				t.Errorf("错误信息应建议使用 dsl.Register，实际：%v", err)
			}
		})
	}
}