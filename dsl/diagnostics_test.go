package dsl

import "testing"

// --- editDistance ---

func TestEditDistance(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want int
	}{
		{name: "相同", a: "hello", b: "hello", want: 0},
		{name: "空 vs 空", a: "", b: "", want: 0},
		{name: "空 vs 非空", a: "", b: "abc", want: 3},
		{name: "非空 vs 空", a: "abc", b: "", want: 3},
		{name: "替换一个", a: "cat", b: "bat", want: 1},
		{name: "插入一个", a: "abc", b: "abcd", want: 1},
		{name: "删除一个", a: "abcd", b: "abc", want: 1},
		{name: "大小写不敏感", a: "Hello", b: "hello", want: 0},
		{name: "完全不同", a: "abc", b: "xyz", want: 3},
		{name: "按钮 vs 按钮", a: "button", b: "buton", want: 1},
		{name: "text vs txt", a: "text", b: "txt", want: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := editDistance(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("editDistance(%q, %q) = %d, 期望 %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// --- closestName ---

func TestClosestName(t *testing.T) {
	candidates := []string{"button", "text", "column", "row", "image", "input"}

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "近似 button", input: "buton", want: "button"},
		{name: "近似 text", input: "txt", want: "text"},
		{name: "近似 column", input: "colum", want: "column"},
		{name: "完全匹配", input: "row", want: "row"},
		{name: "太远", input: "zzzzzzz", want: ""},
		{name: "空串", input: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := closestName(tt.input, candidates)
			if got != tt.want {
				t.Errorf("closestName(%q) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestClosestNameEmpty(t *testing.T) {
	got := closestName("test", nil)
	if got != "" {
		t.Errorf("空候选列表应返回空串, 得到 %q", got)
	}
	got = closestName("test", []string{})
	if got != "" {
		t.Errorf("空候选列表应返回空串, 得到 %q", got)
	}
}
