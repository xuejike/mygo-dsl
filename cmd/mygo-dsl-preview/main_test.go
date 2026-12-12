package main

import (
	"testing"
)

func TestParseArgs_View(t *testing.T) {
	args := []string{"--view", "main"}
	result := parseArgs(args)

	if len(result.opts) != 1 {
		t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
	}
	if result.listComponents {
		t.Error("listComponents 应为 false")
	}
}

func TestParseArgs_Size(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		valid bool
	}{
		{"有效尺寸", []string{"--size", "800x600"}, true},
		{"无效格式", []string{"--size", "invalid"}, false},
		{"零宽度", []string{"--size", "0x600"}, false},
		{"零高度", []string{"--size", "800x0"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseArgs(tt.args)
			if tt.valid && len(result.opts) != 1 {
				t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
			}
			if !tt.valid && len(result.opts) != 0 {
				t.Errorf("无效尺寸不应生成选项，得到 %d", len(result.opts))
			}
		})
	}
}

func TestParseArgs_Theme(t *testing.T) {
	args := []string{"--theme", "dark"}
	result := parseArgs(args)

	if len(result.opts) != 1 {
		t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
	}
}

func TestParseArgs_Mock(t *testing.T) {
	args := []string{"--mock", "data.json"}
	result := parseArgs(args)

	if len(result.opts) != 1 {
		t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
	}
}

func TestParseArgs_Capture(t *testing.T) {
	args := []string{"--capture", "output.png"}
	result := parseArgs(args)

	if len(result.opts) != 1 {
		t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
	}
}

func TestParseArgs_Exit(t *testing.T) {
	args := []string{"--exit"}
	result := parseArgs(args)

	if len(result.opts) != 1 {
		t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
	}
}

func TestParseArgs_Settle(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		valid bool
	}{
		{"有效毫秒", []string{"--settle", "500"}, true},
		{"零毫秒", []string{"--settle", "0"}, false},
		{"负数", []string{"--settle", "-100"}, false},
		{"非数字", []string{"--settle", "abc"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseArgs(tt.args)
			if tt.valid && len(result.opts) != 1 {
				t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
			}
			if !tt.valid && len(result.opts) != 0 {
				t.Errorf("无效 settle 不应生成选项，得到 %d", len(result.opts))
			}
		})
	}
}

func TestParseArgs_Repeat(t *testing.T) {
	tests := []struct {
		name  string
		args  []string
		valid bool
	}{
		{"正数", []string{"--repeat", "5"}, true},
		{"零", []string{"--repeat", "0"}, true},
		{"负数", []string{"--repeat", "-1"}, false},
		{"非数字", []string{"--repeat", "abc"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseArgs(tt.args)
			if tt.valid && len(result.opts) != 1 {
				t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
			}
			if !tt.valid && len(result.opts) != 0 {
				t.Errorf("无效 repeat 不应生成选项，得到 %d", len(result.opts))
			}
		})
	}
}

func TestParseArgs_Components(t *testing.T) {
	args := []string{"--components"}
	result := parseArgs(args)

	if !result.listComponents {
		t.Error("listComponents 应为 true")
	}
	if len(result.opts) != 0 {
		t.Errorf("不应生成预览选项，得到 %d", len(result.opts))
	}
}

func TestParseArgs_Gallery(t *testing.T) {
	args := []string{"--gallery"}
	result := parseArgs(args)

	if len(result.opts) != 1 {
		t.Errorf("期望 1 个选项，得到 %d", len(result.opts))
	}
}

func TestParseArgs_Files(t *testing.T) {
	args := []string{"template1.yaml", "template2.yaml"}
	result := parseArgs(args)

	if len(result.files) != 2 {
		t.Errorf("期望 2 个文件，得到 %d", len(result.files))
	}
	if result.files[0] != "template1.yaml" {
		t.Errorf("第一个文件应为 template1.yaml，得到 %s", result.files[0])
	}
	if result.files[1] != "template2.yaml" {
		t.Errorf("第二个文件应为 template2.yaml，得到 %s", result.files[1])
	}
}

func TestParseArgs_Combined(t *testing.T) {
	args := []string{
		"--view", "main",
		"--size", "1024x768",
		"--theme", "dark",
		"--gallery",
		"template.yaml",
	}
	result := parseArgs(args)

	if len(result.opts) != 4 {
		t.Errorf("期望 4 个选项，得到 %d", len(result.opts))
	}
	if len(result.files) != 1 {
		t.Errorf("期望 1 个文件，得到 %d", len(result.files))
	}
	if result.files[0] != "template.yaml" {
		t.Errorf("文件应为 template.yaml，得到 %s", result.files[0])
	}
}

func TestParseArgs_Empty(t *testing.T) {
	args := []string{}
	result := parseArgs(args)

	if len(result.opts) != 0 {
		t.Errorf("空参数不应有选项，得到 %d", len(result.opts))
	}
	if len(result.files) != 0 {
		t.Errorf("空参数不应有文件，得到 %d", len(result.files))
	}
	if result.listComponents {
		t.Error("空参数时 listComponents 应为 false")
	}
}

func TestParseArgs_MissingValue(t *testing.T) {
	// 测试参数后缺少值的情况
	tests := []struct {
		name string
		args []string
	}{
		{"缺少 view 值", []string{"--view"}},
		{"缺少 size 值", []string{"--size"}},
		{"缺少 theme 值", []string{"--theme"}},
		{"缺少 mock 值", []string{"--mock"}},
		{"缺少 capture 值", []string{"--capture"}},
		{"缺少 settle 值", []string{"--settle"}},
		{"缺少 repeat 值", []string{"--repeat"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseArgs(tt.args)
			// 缺少值时不应生成选项
			if len(result.opts) != 0 {
				t.Errorf("缺少值时不应生成选项，得到 %d", len(result.opts))
			}
		})
	}
}
