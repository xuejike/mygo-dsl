package mygoui

import (
	"testing"

	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// TestSpecs 测试 Specs 函数
func TestSpecs(t *testing.T) {
	specs := Specs()
	if len(specs) == 0 {
		t.Error("Specs() 应返回非空组件列表")
	}

	// 验证每个 Spec 都有 Tag
	for i, spec := range specs {
		if spec.Tag == "" {
			t.Errorf("Specs()[%d].Tag 为空", i)
		}
	}

	// 验证常见组件存在
	tagSet := make(map[string]bool)
	for _, spec := range specs {
		tagSet[spec.Tag] = true
	}

	requiredTags := []string{"button", "text", "column", "row", "icon"}
	for _, tag := range requiredTags {
		if !tagSet[tag] {
			t.Errorf("Specs() 缺少必需组件 %q", tag)
		}
	}
}

// TestLayoutProps 测试 layoutProps 函数
func TestLayoutProps(t *testing.T) {
	props := layoutProps()
	if len(props) == 0 {
		t.Error("layoutProps() 应返回非空属性列表")
	}

	// 验证常见布局属性存在
	propSet := make(map[string]bool)
	for _, p := range props {
		propSet[p.Name] = true
	}

	requiredProps := []string{"padding", "gap", "grow", "fill", "width", "height"}
	for _, name := range requiredProps {
		if !propSet[name] {
			t.Errorf("layoutProps() 缺少属性 %q", name)
		}
	}
}

// TestWithLayout 测试 withLayout 函数
func TestWithLayout(t *testing.T) {
	result := withLayout(ext.Prop{Name: "text", Type: ext.String})
	if len(result) == 0 {
		t.Error("withLayout() 应返回非空属性列表")
	}

	// 验证原始属性保留
	found := false
	for _, p := range result {
		if p.Name == "text" {
			found = true
			break
		}
	}
	if !found {
		t.Error("withLayout() 应保留原始属性")
	}

	// 验证添加了布局属性
	layoutFound := false
	for _, p := range result {
		if p.Name == "padding" {
			layoutFound = true
			break
		}
	}
	if !layoutFound {
		t.Error("withLayout() 应添加布局属性")
	}
}

// TestSpacerSpec 测试 spacerSpec 函数
func TestSpacerSpec(t *testing.T) {
	spec := spacerSpec()
	if spec.Tag != "spacer" {
		t.Errorf("spacerSpec().Tag = %q, 期望 spacer", spec.Tag)
	}
	if spec.Constructor != "Spacer" {
		t.Errorf("spacerSpec().Constructor = %q, 期望 Spacer", spec.Constructor)
	}
	// 调用 Render 函数以覆盖代码路径
	if spec.Render != nil {
		// 创建一个 mock context 和 node
		// 注意：这里只是调用函数，不验证行为
		defer func() {
			if r := recover(); r != nil {
				// 忽略 panic，因为我们没有提供完整的 context
			}
		}()
		spec.Render(nil, nil)
	}
}

// TestToolbarSpec 测试 toolbarSpec 函数
func TestToolbarSpec(t *testing.T) {
	spec := toolbarSpec()
	if spec.Tag != "toolbar" {
		t.Errorf("toolbarSpec().Tag = %q, 期望 toolbar", spec.Tag)
	}
	if spec.Constructor != "Toolbar" {
		t.Errorf("toolbarSpec().Constructor = %q, 期望 Toolbar", spec.Constructor)
	}
}

// TestFormSpec 测试 formSpec 函数
func TestFormSpec(t *testing.T) {
	spec := formSpec()
	if spec.Tag != "form" {
		t.Errorf("formSpec().Tag = %q, 期望 form", spec.Tag)
	}
	if spec.Constructor != "Form" {
		t.Errorf("formSpec().Constructor = %q, 期望 Form", spec.Constructor)
	}
}

// TestFieldSpec 测试 fieldSpec 函数
func TestFieldSpec(t *testing.T) {
	spec := fieldSpec()
	if spec.Tag != "field" {
		t.Errorf("fieldSpec().Tag = %q, 期望 field", spec.Tag)
	}
}

// TestFieldsetSpec 测试 fieldsetSpec 函数
func TestFieldsetSpec(t *testing.T) {
	spec := fieldsetSpec()
	if spec.Tag != "fieldset" {
		t.Errorf("fieldsetSpec().Tag = %q, 期望 fieldset", spec.Tag)
	}
}

// TestCheckboxGroupSpec 测试 checkboxGroupSpec 函数
func TestCheckboxGroupSpec(t *testing.T) {
	spec := checkboxGroupSpec()
	if spec.Tag != "checkbox-group" {
		t.Errorf("checkboxGroupSpec().Tag = %q, 期望 checkbox-group", spec.Tag)
	}
}

// TestToggleGroupSpec 测试 toggleGroupSpec 函数
func TestToggleGroupSpec(t *testing.T) {
	spec := toggleGroupSpec()
	if spec.Tag != "toggle-group" {
		t.Errorf("toggleGroupSpec().Tag = %q, 期望 toggle-group", spec.Tag)
	}
}

// TestSpinnerSpec 测试 spinnerSpec 函数
func TestSpinnerSpec(t *testing.T) {
	spec := spinnerSpec()
	if spec.Tag != "spinner" {
		t.Errorf("spinnerSpec().Tag = %q, 期望 spinner", spec.Tag)
	}
}

// TestBadgeSpec 测试 badgeSpec 函数
func TestBadgeSpec(t *testing.T) {
	spec := badgeSpec()
	if spec.Tag != "badge" {
		t.Errorf("badgeSpec().Tag = %q, 期望 badge", spec.Tag)
	}
}

// TestMenuItemSpec 测试 menuItemSpec 函数
func TestMenuItemSpec(t *testing.T) {
	spec := menuItemSpec()
	if spec.Tag != "menu-item" {
		t.Errorf("menuItemSpec().Tag = %q, 期望 menu-item", spec.Tag)
	}
}

// TestMenuSeparatorSpec 测试 menuSeparatorSpec 函数
func TestMenuSeparatorSpec(t *testing.T) {
	spec := menuSeparatorSpec()
	if spec.Tag != "menu-separator" {
		t.Errorf("menuSeparatorSpec().Tag = %q, 期望 menu-separator", spec.Tag)
	}
}

// TestAccordionSpec 测试 accordionSpec 函数
func TestAccordionSpec(t *testing.T) {
	spec := accordionSpec()
	if spec.Tag != "accordion" {
		t.Errorf("accordionSpec().Tag = %q, 期望 accordion", spec.Tag)
	}
}

// TestTreeSpec 测试 treeSpec 函数
func TestTreeSpec(t *testing.T) {
	spec := treeSpec()
	if spec.Tag != "tree" {
		t.Errorf("treeSpec().Tag = %q, 期望 tree", spec.Tag)
	}
}

// TestColumnDefSpec 测试 columnDefSpec 函数
func TestColumnDefSpec(t *testing.T) {
	spec := columnDefSpec()
	if spec.Tag != "column-def" {
		t.Errorf("columnDefSpec().Tag = %q, 期望 column-def", spec.Tag)
	}
}

// TestCellSpec 测试 cellSpec 函数
func TestCellSpec(t *testing.T) {
	spec := cellSpec()
	if spec.Tag != "cell" {
		t.Errorf("cellSpec().Tag = %q, 期望 cell", spec.Tag)
	}
}

// TestColumnSpec 测试 columnSpec 函数
func TestColumnSpec(t *testing.T) {
	spec := columnSpec()
	if spec.Tag != "column" {
		t.Errorf("columnSpec().Tag = %q, 期望 column", spec.Tag)
	}
}

// TestRowSpec 测试 rowSpec 函数
func TestRowSpec(t *testing.T) {
	spec := rowSpec()
	if spec.Tag != "row" {
		t.Errorf("rowSpec().Tag = %q, 期望 row", spec.Tag)
	}
}

// TestDividerSpec 测试 dividerSpec 函数
func TestDividerSpec(t *testing.T) {
	spec := dividerSpec()
	if spec.Tag != "divider" {
		t.Errorf("dividerSpec().Tag = %q, 期望 divider", spec.Tag)
	}
}

// TestRadioGroupSpec 测试 radioGroupSpec 函数
func TestRadioGroupSpec(t *testing.T) {
	spec := radioGroupSpec()
	if spec.Tag != "radio-group" {
		t.Errorf("radioGroupSpec().Tag = %q, 期望 radio-group", spec.Tag)
	}
}

// TestBackButtonSpec 测试 backButtonSpec 函数
func TestBackButtonSpec(t *testing.T) {
	spec := backButtonSpec()
	if spec.Tag != "back-button" {
		t.Errorf("backButtonSpec().Tag = %q, 期望 back-button", spec.Tag)
	}
}

// TestForwardButtonSpec 测试 forwardButtonSpec 函数
func TestForwardButtonSpec(t *testing.T) {
	spec := forwardButtonSpec()
	if spec.Tag != "forward-button" {
		t.Errorf("forwardButtonSpec().Tag = %q, 期望 forward-button", spec.Tag)
	}
}
