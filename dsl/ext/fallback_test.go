package ext

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestApplyFallback_NoMethodSilentSkip(t *testing.T) {
	// 测试：无对应方法时静默跳过，不 panic
	n := &Node{
		Tag: "button",
		Props: map[string]any{
			"foo": "bar", // 不存在 Foo 方法
		},
		specPropSet: map[string]bool{},
	}

	// 不应该 panic
	el := ui.Box(nil)
	_ = n.ApplyFallback(el) // 返回值是 ui.Element 接口，不检查 nil
}

func TestApplyFallback_TypeMismatchSilentSkip(t *testing.T) {
	// 测试：类型不匹配时静默跳过，不 panic
	n := &Node{
		Tag: "box",
		Props: map[string]any{
			"grow": "not-a-number", // Grow 方法期望 float32，但传入 string
		},
		specPropSet: map[string]bool{},
	}

	// 不应该 panic
	el := ui.Box(nil)
	_ = n.ApplyFallback(el)
}

func TestApplyFallback_SpecPropSkipped(t *testing.T) {
	// 测试：Spec 已声明的属性不触发兜底
	n := &Node{
		Tag: "box",
		Props: map[string]any{
			"grow": float64(2.0), // Spec 已声明，应跳过
		},
		specPropSet: map[string]bool{
			"grow": true,
		},
	}

	el := ui.Box(nil)
	_ = n.ApplyFallback(el)
}

func TestApplyFallback_EmptyProps(t *testing.T) {
	// 测试：空 Props 不触发兜底
	n := &Node{
		Tag:         "box",
		Props:       map[string]any{},
		specPropSet: map[string]bool{},
	}

	el := ui.Box(nil)
	_ = n.ApplyFallback(el)
}

func TestApplyFallback_MethodCacheReuse(t *testing.T) {
	// 测试：方法缓存复用
	// 获取 Box 类型
	el := ui.Box(nil)
	elType := reflect.TypeOf(el)

	// 第一次调用应构建缓存
	methods1 := getElementMethods(elType)
	if len(methods1) == 0 {
		t.Error("getElementMethods 应返回非空方法表")
	}

	// 第二次调用应使用缓存（结果相同）
	methods2 := getElementMethods(elType)
	if len(methods2) != len(methods1) {
		t.Errorf("缓存前后方法数量不一致: %d vs %d", len(methods1), len(methods2))
	}
}

func TestKebabToPascal(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"loading", "Loading"},
		{"max-count", "MaxCount"},
		{"clip-id", "ClipId"},
		{"", ""},
		{"already", "Already"},
		{"a-b-c", "ABC"},
		{"font-size", "FontSize"},
	}

	for _, tc := range tests {
		result := kebabToPascal(tc.input)
		if result != tc.expected {
			t.Errorf("kebabToPascal(%q) = %q，期望 %q", tc.input, result, tc.expected)
		}
	}
}

func TestSetSpecProps(t *testing.T) {
	n := &Node{}
	props := map[string]bool{"label": true, "disabled": true}
	n.SetSpecProps(props)

	if n.specPropSet == nil {
		t.Error("SetSpecProps 应设置 specPropSet")
	}
	if !n.specPropSet["label"] {
		t.Error("specPropSet 应包含 label")
	}
	if !n.specPropSet["disabled"] {
		t.Error("specPropSet 应包含 disabled")
	}
}
