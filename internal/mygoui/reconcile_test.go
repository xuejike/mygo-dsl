package mygoui

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestComponentReconciliation 验证 mygo ui 构造函数与 DSL 组件的映射完整性。
// 对账范围包括手写 Spec 和生成的补充属性。
// 未映射时提示运行 go generate。
func TestComponentReconciliation(t *testing.T) {
	// 通过 go list 定位 mygo 模块
	apiFile, err := locateMygoAPI()
	if err != nil {
		t.Skipf("无法定位 mygo API 文件: %v", err)
	}

	funcs, err := extractMygoConstructors(apiFile)
	if err != nil {
		t.Skipf("无法读取 mygo API 文件: %v", err)
	}

	// DSL 已映射的组件（构造函数名）
	// 包括手写 Spec 和生成的补充属性
	mapped := buildMappedSet()

	// 明确排除的构造函数（mygo 有但不适合 DSL 声明式）
	excluded := buildExcludedSet()

	// 检查未映射且未排除的构造函数
	var unmapped []string
	for _, fn := range funcs {
		if mapped[fn] {
			continue
		}
		if _, ok := excluded[fn]; ok {
			continue
		}
		unmapped = append(unmapped, fn)
	}

	if len(unmapped) > 0 {
		sort.Strings(unmapped)
		t.Errorf("发现 %d 个未映射的 mygo 构造函数:\n  %s\n\n请运行 go generate ./internal/mygoui/... 重新生成适配代码",
			len(unmapped), strings.Join(unmapped, "\n  "))
	}

	// 输出映射统计
	t.Logf("mygo 构造函数总数: %d", len(funcs))
	t.Logf("DSL 已映射: %d", len(mapped))
	t.Logf("明确排除: %d", len(excluded))
}

// locateMygoAPI 通过 go list 定位 mygo 模块的 api_gen.go 文件。
func locateMygoAPI() (string, error) {
	// 优先使用环境变量
	if apiFile := os.Getenv("MYGO_API_FILE"); apiFile != "" {
		return apiFile, nil
	}

	// 通过 go list 获取模块信息
	cmd := exec.Command("go", "list", "-m", "-json", "github.com/egoist/mygo")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list 失败: %w", err)
	}

	var mod struct {
		Dir string `json:"Dir"`
	}
	if err := json.Unmarshal(output, &mod); err != nil {
		return "", fmt.Errorf("解析 go list 输出失败: %w", err)
	}

	if mod.Dir == "" {
		return "", fmt.Errorf("mygo 模块目录为空")
	}

	return filepath.Join(mod.Dir, "ui", "api_gen.go"), nil
}

// buildMappedSet 构建已映射的构造函数集合（手写 + 生成）。
func buildMappedSet() map[string]bool {
	mapped := map[string]bool{
		// 布局
		"Column": true, "Row": true, "Grid": true, "Box": true,
		"Scroll": true, "ScrollBoth": true, "ScrollHorizontal": true,
		"Spacer": true, "Divider": true, "Toolbar": true, "Split": true,
		// 表单
		"Form": true, "Field": true, "Fieldset": true,
		// 文本
		"Text": true, "Link": true, "EditableText": true, "RichText": true,
		"Icon": true, "Image": true,
		// 控件
		"Button": true, "PrimaryButton": true, "Switch": true, "Tabs": true,
		"NumberInput": true, "TextInput": true,
		// 输入
		"TextArea": true, "SearchField": true, "Autocomplete": true,
		"TokenField": true, "DecimalInput": true, "DateInput": true,
		"TimeInput": true, "Calendar": true, "ColorPicker": true, "ColorWell": true,
		// 选择
		"Checkbox": true, "CheckboxGroup": true, "Toggle": true, "ToggleGroup": true,
		"Segmented": true, "Select": true, "Combobox": true,
		// 数值
		"Slider": true, "RangeSlider": true, "StepSlider": true, "Stepper": true, "Rating": true,
		// 指示
		"Progress": true, "Spinner": true, "Meter": true, "Badge": true, "Avatar": true,
		// 按钮与菜单
		"MenuButton": true, "PopoverMenuButton": true,
		// 浮层
		"Popover": true, "Modal": true, "AlertDialog": true,
		// 折叠与导航
		"Accordion": true, "AccordionItem": true, "Collapsible": true,
		"Breadcrumbs": true, "Sidebar": true, "SidebarItem": true,
		"SidebarSection": true, "Tree": true, "TreeItem": true, "FindBar": true,
		// 数据
		"Table": true, "GridView": true,
	}

	// 合并生成的补充属性对应的构造函数
	// SupplementProps 的 key 是 tag，需要反查构造函数名
	for tag := range SupplementProps {
		// 查找对应的 Spec 获取构造函数名
		for _, s := range specs {
			if s.Tag == tag && s.Constructor != "" {
				mapped[s.Constructor] = true
				break
			}
		}
	}

	return mapped
}

// buildExcludedSet 构建排除的构造函数集合。
func buildExcludedSet() map[string]string {
	return map[string]string{
		// 需要平台对象
		"NativeView": "需要 Go 平台对象",
		"WebView":    "需要 Go 平台对象",
		"Video":      "需要 Go 平台对象",
		// *Base 构造（主题化版本已提供）
		"ColumnBase":           "Base 构造",
		"RowBase":              "Base 构造",
		"ButtonBase":           "Base 构造",
		"SwitchBase":           "Base 构造",
		"TextInputBase":        "Base 构造",
		"CheckboxBase":         "Base 构造",
		"ToggleBase":           "Base 构造",
		"SliderBase":           "Base 构造",
		"AccordionBase":        "Base 构造",
		"CollapsibleBase":      "Base 构造",
		"ComboboxBase":         "Base 构造",
		"PopoverBase":          "Base 构造",
		"SegmentedBase":        "Base 构造",
		"TabsBase":             "Base 构造",
		"TextAreaBase":         "Base 构造",
		"TreeBase":             "Base 构造",
		"ContextMenuBase":      "Base 构造",
		"DialogBase":           "Base 构造",
		"MenuBase":             "Base 构造",
		"ToastBase":            "Base 构造",
		"ToastViewportBase":    "Base 构造",
		"TooltipBase":          "Base 构造",
		"CheckboxStateBase":    "Base 构造",
		"TextAreaBufferBase":   "Base 构造",
		"TextInputBufferBase":  "Base 构造",
		// 不适合声明式
		"Stack":      "mygo 无对应控件（DSL 用 column/row）",
		"KeyCapture": "需要 Go 平台对象",
		"PointerArea": "需要 Go 平台对象",
		"Canvas":      "需要 Go 平台对象",
		"Overlay":     "DSL 用 popover/modal",
		"Themed":      "主题由扩展库提供",
		// 导航按钮
		"BackButton":        "导航按钮",
		"ForwardButton":     "导航按钮",
		"SplitButton":       "用 menu-button 替代",
		"PrimarySplitButton": "用 primary-button + menu-button 替代",
		"CheckboxState":     "用 checkbox 替代",
		"RadioGroup":        "用 segmented/select 替代",
		// TextBuffer 变体
		"TextBuffer":        "底层缓冲",
		"TextBufferBase":    "底层缓冲",
		"TextAreaBuffer":    "底层缓冲",
		"TextInputBuffer":   "底层缓冲",
		// Split 变体（DSL 用属性控制）
		"SplitPercent":         "用 split + percent 属性",
		"SplitVertical":        "用 split + vertical 属性",
		"SplitVerticalPercent": "用 split + vertical + percent 属性",
		// 测试/工具函数
		"NewRecorder":   "测试工具",
		"NewTester":     "测试工具",
		"NewTesterWith": "测试工具",
		"Render":        "测试工具",
		"View":          "测试工具",
		// 其他
		"AlertDialogWith": "用 alert-dialog + buttons 属性",
		"Textf":           "用 text + 插值表达式",
	}
}

// extractMygoConstructors 从 api_gen.go 提取所有 func Xxx(c *Context, ...) 形式的构造函数。
func extractMygoConstructors(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	
	var funcs []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		// 匹配 func Xxx(c *Context, ...) 形式
		if strings.HasPrefix(line, "func ") && strings.Contains(line, "c *Context") {
			// 提取函数名：func 和 ( 之间的部分
			line = strings.TrimPrefix(line, "func ")
			idx := strings.Index(line, "(")
			if idx > 0 {
				name := strings.TrimSpace(line[:idx])
				// 只取公开函数（首字母大写），且不含泛型参数 [
				if len(name) > 0 && name[0] >= 'A' && name[0] <= 'Z' && !strings.Contains(name, "[") {
					funcs = append(funcs, name)
				}
			}
		}
	}
	
	return funcs, scanner.Err()
}

// TestPrintComponentList 打印当前 DSL 提供的所有组件清单（调试用）。
func TestPrintComponentList(t *testing.T) {
	if !testing.Verbose() {
		t.Skip("使用 -v 查看组件清单")
	}
	
	fmt.Println("\n=== DSL 组件清单 ===")
	for _, s := range specs {
		tag := s.Tag
		constructor := s.Constructor
		if constructor == "" {
			constructor = "(结构标签)"
		}
		fmt.Printf("  %-20s -> %s\n", tag, constructor)
	}
	fmt.Printf("总计: %d 个组件\n", len(specs))
}
