package strutil

import "testing"

func TestToKebabCase(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		// 基础 PascalCase
		{name: "PascalCase 单词", input: "FontSize", want: "font-size"},
		{name: "camelCase", input: "backgroundColor", want: "background-color"},
		{name: "简单单词", input: "Color", want: "color"},
		{name: "全小写", input: "hello", want: "hello"},
		{name: "空串", input: "", want: ""},

		// 缩写词处理（P2 修复）
		{name: "URL 缩写", input: "URLParser", want: "url-parser"},
		{name: "XML 缩写", input: "XMLHttpRequest", want: "xml-http-request"},
		{name: "全大写", input: "URL", want: "url"},
		{name: "HTML 开头", input: "HTMLElement", want: "html-element"},

		// 多段
		{name: "三段", input: "MyLongName", want: "my-long-name"},
		{name: "带数字", input: "Item2Value", want: "item2-value"},

		// 单字符
		{name: "单大写", input: "A", want: "a"},
		{name: "单小写", input: "x", want: "x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToKebabCase(tt.input)
			if got != tt.want {
				t.Errorf("ToKebabCase(%q) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestKebabToPascal(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "基础转换", input: "font-size", want: "FontSize"},
		{name: "单段", input: "color", want: "Color"},
		{name: "多段", input: "my-long-name", want: "MyLongName"},
		{name: "空串", input: "", want: ""},
		{name: "已有大写", input: "my-Long-Name", want: "MyLongName"},
		{name: "开头有连字符", input: "-hello", want: "Hello"},
		{name: "连续连字符", input: "a--b", want: "AB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := KebabToPascal(tt.input)
			if got != tt.want {
				t.Errorf("KebabToPascal(%q) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestUpperFirst(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "小写开头", input: "hello", want: "Hello"},
		{name: "已大写", input: "Hello", want: "Hello"},
		{name: "空串", input: "", want: ""},
		{name: "单字符", input: "a", want: "A"},
		{name: "中文字符", input: "中文", want: "中文"},
		{name: "数字开头", input: "1abc", want: "1abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := UpperFirst(tt.input)
			if got != tt.want {
				t.Errorf("UpperFirst(%q) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestToKebabCaseKebabToPascalRoundTrip 验证 kebab ↔ Pascal 互转一致性。
func TestToKebabCaseKebabToPascalRoundTrip(t *testing.T) {
	pairs := []struct {
		kebab  string
		pascal string
	}{
		{"font-size", "FontSize"},
		{"background-color", "BackgroundColor"},
		{"my-long-name", "MyLongName"},
	}
	for _, p := range pairs {
		got := KebabToPascal(p.kebab)
		if got != p.pascal {
			t.Errorf("KebabToPascal(%q) = %q, 期望 %q", p.kebab, got, p.pascal)
		}
		got2 := ToKebabCase(p.pascal)
		if got2 != p.kebab {
			t.Errorf("ToKebabCase(%q) = %q, 期望 %q", p.pascal, got2, p.kebab)
		}
	}
}
