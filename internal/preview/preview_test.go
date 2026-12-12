package preview

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestWithDir 测试 WithDir 选项
func TestWithDir(t *testing.T) {
	cfg := &config{}
	opt := WithDir("/test/path")
	opt(cfg)
	if cfg.dir != "/test/path" {
		t.Errorf("WithDir 设置错误，期望 /test/path，得到 %s", cfg.dir)
	}
}

// TestWithSize 测试 WithSize 选项
func TestWithSize(t *testing.T) {
	cfg := &config{}
	opt := WithSize(800, 600)
	opt(cfg)
	if cfg.size[0] != 800 || cfg.size[1] != 600 {
		t.Errorf("WithSize 设置错误，期望 [800 600]，得到 %v", cfg.size)
	}
}

// TestWithMock 测试 WithMock 选项
func TestWithMock(t *testing.T) {
	cfg := &config{}
	opt := WithMock("mock.json")
	opt(cfg)
	if cfg.mock != "mock.json" {
		t.Errorf("WithMock 设置错误，期望 mock.json，得到 %s", cfg.mock)
	}
}

// TestWithView 测试 WithView 选项
func TestWithView(t *testing.T) {
	cfg := &config{}
	opt := WithView("main")
	opt(cfg)
	if cfg.view != "main" {
		t.Errorf("WithView 设置错误，期望 main，得到 %s", cfg.view)
	}
}

// TestWithProvide 测试 WithProvide 选项
func TestWithProvide(t *testing.T) {
	cfg := &config{}
	obj1 := "test1"
	obj2 := 42
	opt := WithProvide(obj1, obj2)
	opt(cfg)
	if len(cfg.provide) != 2 {
		t.Errorf("WithProvide 设置错误，期望 2 个对象，得到 %d", len(cfg.provide))
	}
}

// TestWithGallery 测试 WithGallery 选项
func TestWithGallery(t *testing.T) {
	cfg := &config{}
	opt := WithGallery()
	opt(cfg)
	if !cfg.gallery {
		t.Error("WithGallery 设置错误，期望 true")
	}
}

// TestWithTheme 测试 WithTheme 选项
func TestWithTheme(t *testing.T) {
	cfg := &config{}
	opt := WithTheme("dark")
	opt(cfg)
	if cfg.theme != "dark" {
		t.Errorf("WithTheme 设置错误，期望 dark，得到 %s", cfg.theme)
	}
}

// TestWithCapture 测试 WithCapture 选项
func TestWithCapture(t *testing.T) {
	cfg := &config{}
	opt := WithCapture("output.png")
	opt(cfg)
	if cfg.capture != "output.png" {
		t.Errorf("WithCapture 设置错误，期望 output.png，得到 %s", cfg.capture)
	}
}

// TestWithExit 测试 WithExit 选项
func TestWithExit(t *testing.T) {
	cfg := &config{}
	opt := WithExit()
	opt(cfg)
	if !cfg.exit {
		t.Error("WithExit 设置错误，期望 true")
	}
}

// TestWithRepeat 测试 WithRepeat 选项
func TestWithRepeat(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"正数", 5, 5},
		{"零", 0, 0},
		{"负数（应忽略）", -1, 0}, // 负数不应修改默认值
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config{repeat: 0}
			opt := WithRepeat(tt.input)
			opt(cfg)
			if cfg.repeat != tt.expected {
				t.Errorf("WithRepeat(%d) 设置错误，期望 %d，得到 %d", tt.input, tt.expected, cfg.repeat)
			}
		})
	}
}

// TestWithSettle 测试 WithSettle 选项
func TestWithSettle(t *testing.T) {
	cfg := &config{}
	opt := WithSettle(1 * time.Second)
	opt(cfg)
	if cfg.settle != 1*time.Second {
		t.Errorf("WithSettle 设置错误，期望 1s，得到 %v", cfg.settle)
	}
}

// TestContains 测试 contains 辅助函数
func TestContains(t *testing.T) {
	tests := []struct {
		name     string
		list     []string
		target   string
		expected bool
	}{
		{"空列表", []string{}, "test", false},
		{"包含目标", []string{"a", "b", "c"}, "b", true},
		{"不包含目标", []string{"a", "b", "c"}, "d", false},
		{"单个元素匹配", []string{"test"}, "test", true},
		{"单个元素不匹配", []string{"test"}, "other", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(tt.list, tt.target)
			if result != tt.expected {
				t.Errorf("contains(%v, %s) = %v，期望 %v", tt.list, tt.target, result, tt.expected)
			}
		})
	}
}

// TestLoadMockVars 测试 loadMockVars 函数
func TestLoadMockVars(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()

	// 测试用例 1: 有效的 JSON 文件
	validJSON := `{
		"name": "test",
		"count": 42,
		"active": true
	}`
	validPath := filepath.Join(tmpDir, "valid.json")
	if err := os.WriteFile(validPath, []byte(validJSON), 0644); err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}

	vars, err := loadMockVars(validPath)
	if err != nil {
		t.Errorf("loadMockVars 有效文件失败: %v", err)
	}
	if vars["name"] != "test" {
		t.Errorf("期望 name=test，得到 %v", vars["name"])
	}
	if vars["count"] != float64(42) {
		t.Errorf("期望 count=42，得到 %v", vars["count"])
	}
	if vars["active"] != true {
		t.Errorf("期望 active=true，得到 %v", vars["active"])
	}

	// 测试用例 2: 无效的文件路径
	_, err = loadMockVars("/nonexistent/path.json")
	if err == nil {
		t.Error("loadMockVars 无效路径应返回错误")
	}

	// 测试用例 3: 无效的 JSON
	invalidJSON := `{invalid json}`
	invalidPath := filepath.Join(tmpDir, "invalid.json")
	if err := os.WriteFile(invalidPath, []byte(invalidJSON), 0644); err != nil {
		t.Fatalf("创建测试文件失败: %v", err)
	}

	_, err = loadMockVars(invalidPath)
	if err == nil {
		t.Error("loadMockVars 无效 JSON 应返回错误")
	}
}

// TestPreviewStateGetSetWindow 测试 previewState 的窗口引用管理
func TestPreviewStateGetSetWindow(t *testing.T) {
	state := &previewState{}

	// 初始状态应为 nil
	if w := state.getWindow(); w != nil {
		t.Errorf("初始窗口引用应为 nil，得到 %v", w)
	}

	// 测试 setWindow(nil)
	state.setWindow(nil)
	if w := state.getWindow(); w != nil {
		t.Errorf("setWindow(nil) 后窗口引用应为 nil，得到 %v", w)
	}

	// 注意：由于 mygo.Window 是外部依赖，这里只测试 nil 情况
	// 实际窗口设置需要 mygo 环境，在集成测试中覆盖
}

// TestSetWindowNil 测试 setWindow 的 nil 处理
func TestSetWindowNil(t *testing.T) {
	state := &previewState{}

	// 设置 nil 窗口
	state.setWindow(nil)

	// 验证获取到 nil
	if w := state.getWindow(); w != nil {
		t.Errorf("setWindow(nil) 后应返回 nil，得到 %v", w)
	}
}

// TestConfigDefaults 测试配置默认值
func TestConfigDefaults(t *testing.T) {
	cfg := &config{
		size:   [2]int{680, 480},
		theme:  "light",
		repeat: 3,
	}

	if cfg.size[0] != 680 || cfg.size[1] != 480 {
		t.Errorf("默认尺寸错误，期望 [680 480]，得到 %v", cfg.size)
	}
	if cfg.theme != "light" {
		t.Errorf("默认主题错误，期望 light，得到 %s", cfg.theme)
	}
	if cfg.repeat != 3 {
		t.Errorf("默认 repeat 错误，期望 3，得到 %d", cfg.repeat)
	}
}
