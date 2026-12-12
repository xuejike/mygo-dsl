package render

import (
	"testing"
)

// --- stringify ---

func TestStringify(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  string
	}{
		{name: "字符串", input: "hello", want: "hello"},
		{name: "整数", input: 42, want: "42"},
		{name: "浮点", input: 3.14, want: "3.14"},
		{name: "布尔", input: true, want: "true"},
		{name: "nil", input: nil, want: "<nil>"},
		{name: "空字符串", input: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := stringify(tt.input)
			if got != tt.want {
				t.Errorf("stringify(%v) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}

// --- toSlice ---

func TestToSlice(t *testing.T) {
	// []any
	t.Run("[]any", func(t *testing.T) {
		got := toSlice([]any{1, "two", 3.0})
		if len(got) != 3 {
			t.Fatalf("长度 = %d, 期望 3", len(got))
		}
		if got[0] != 1 {
			t.Errorf("[0] = %v, 期望 1", got[0])
		}
		if got[1] != "two" {
			t.Errorf("[1] = %v, 期望 two", got[1])
		}
	})

	// []string
	t.Run("[]string", func(t *testing.T) {
		got := toSlice([]string{"a", "b", "c"})
		if len(got) != 3 {
			t.Fatalf("长度 = %d, 期望 3", len(got))
		}
		if got[0] != "a" {
			t.Errorf("[0] = %v, 期望 a", got[0])
		}
	})

	// []int
	t.Run("[]int", func(t *testing.T) {
		got := toSlice([]int{10, 20, 30})
		if len(got) != 3 {
			t.Fatalf("长度 = %d, 期望 3", len(got))
		}
		if got[0] != 10 {
			t.Errorf("[0] = %v, 期望 10", got[0])
		}
	})

	// 命名切片类型
	t.Run("命名切片类型", func(t *testing.T) {
		type MyStrings []string
		got := toSlice(MyStrings{"x", "y"})
		if len(got) != 2 {
			t.Fatalf("长度 = %d, 期望 2", len(got))
		}
		if got[0] != "x" {
			t.Errorf("[0] = %v, 期望 x", got[0])
		}
	})

	// nil
	t.Run("nil", func(t *testing.T) {
		got := toSlice(nil)
		if got != nil {
			t.Errorf("nil 应返回 nil, 得到 %v", got)
		}
	})

	// 非切片
	t.Run("非切片", func(t *testing.T) {
		got := toSlice(42)
		if got != nil {
			t.Errorf("非切片应返回 nil, 得到 %v", got)
		}
	})

	// 空切片
	t.Run("空切片", func(t *testing.T) {
		got := toSlice([]any{})
		if len(got) != 0 {
			t.Errorf("空切片长度 = %d, 期望 0", len(got))
		}
	})
}

// --- toStrSlice ---

func TestToStrSlice(t *testing.T) {
	// []string
	t.Run("[]string", func(t *testing.T) {
		got, ok := toStrSlice([]string{"a", "b"})
		if !ok {
			t.Fatal("应返回 true")
		}
		if len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("得到 %v", got)
		}
	})

	// []any 全是字符串
	t.Run("[]any 字符串", func(t *testing.T) {
		got, ok := toStrSlice([]any{"x", "y"})
		if !ok {
			t.Fatal("应返回 true")
		}
		if len(got) != 2 || got[0] != "x" {
			t.Errorf("得到 %v", got)
		}
	})

	// []any 混合类型（非字符串会格式化）
	t.Run("[]any 混合", func(t *testing.T) {
		got, ok := toStrSlice([]any{"a", 42})
		if !ok {
			t.Fatal("应返回 true")
		}
		if got[1] != "42" {
			t.Errorf("[1] = %q, 期望 42", got[1])
		}
	})

	// 非切片
	t.Run("非切片", func(t *testing.T) {
		_, ok := toStrSlice(42)
		if ok {
			t.Error("非切片应返回 false")
		}
	})

	// 空切片
	t.Run("空切片", func(t *testing.T) {
		got, ok := toStrSlice([]string{})
		if !ok {
			t.Fatal("应返回 true")
		}
		if len(got) != 0 {
			t.Errorf("长度 = %d, 期望 0", len(got))
		}
	})
}

// --- toBool ---

func TestToBool(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  bool
	}{
		{name: "true", input: true, want: true},
		{name: "false", input: false, want: false},
		{name: "非零数字", input: float64(1), want: true},
		{name: "零", input: float64(0), want: false},
		{name: "非空字符串", input: "hello", want: true},
		{name: "空字符串", input: "", want: false},
		{name: "nil", input: nil, want: false},
		{name: "非空切片", input: []any{1}, want: true},
		{name: "空切片", input: []any{}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := toBool(tt.input)
			if got != tt.want {
				t.Errorf("toBool(%v) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- toFloat ---

func TestToFloat(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		want    float64
		wantOk  bool
	}{
		{name: "float64", input: float64(3.14), want: 3.14, wantOk: true},
		{name: "int", input: 42, want: 42.0, wantOk: true},
		{name: "int 类型", input: int(10), want: 10.0, wantOk: true},
		{name: "float32", input: float32(2.5), want: 2.5, wantOk: true},
		{name: "字符串数字", input: "42", want: 0, wantOk: false},
		{name: "字符串", input: "hello", want: 0, wantOk: false},
		{name: "nil", input: nil, want: 0, wantOk: false},
		{name: "bool", input: true, want: 0, wantOk: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := toFloat(tt.input)
			if ok != tt.wantOk {
				t.Errorf("toFloat(%v) ok = %v, 期望 %v", tt.input, ok, tt.wantOk)
				return
			}
			if ok && got != tt.want {
				t.Errorf("toFloat(%v) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}
}
