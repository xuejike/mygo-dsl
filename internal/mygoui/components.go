// Package mygoui 用 ext.Spec 声明核心库的 mygo 基础组件（无前缀标签）。
//
// 渲染器按 Spec 调度：表达式求值、v-model 回写与事件分发由渲染器完成，
// 这里只描述“如何调用控件”。属性表同时驱动加载期校验、components 清单
// 与预览占位，无需为单个组件另写代码。
//
// 核心库只依赖 mygo ui；onevra 外观见扩展库 mygo-dsl-onevra 与 compat。
package mygoui

import (
	"reflect"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

// specs 是全部核心组件的声明（含列表行模板等结构标签）。
var specs = []ext.Spec{
	// 布局
	columnSpec(),
	rowSpec(),
	gridSpec(),
	boxSpec(),
	scrollSpec(),
	scrollBothSpec(),
	scrollHorizontalSpec(),
	spacerSpec(),
	dividerSpec(),
	toolbarSpec(),
	splitSpec(),
	formSpec(),
	fieldSpec(),
	fieldsetSpec(),
	// 文本与媒体
	textSpec(),
	linkSpec(),
	editableTextSpec(),
	richTextSpec(),
	iconSpec(),
	imageSpec(),
	// 控件
	buttonSpec(),
	primaryButtonSpec(),
	switchSpec(),
	tabsSpec(),
	numberInputSpec(),
	// 按钮与菜单
	menuButtonSpec(),
	popoverMenuButtonSpec(),
	menuItemSpec(),
	menuSeparatorSpec(),
	splitButtonSpec(),
	primarySplitButtonSpec(),
	// 浮层
	popoverSpec(),
	modalSpec(),
	alertDialogSpec(),
	structuralSpec("anchor"),
	structuralSpec("content"),
	// 折叠与导航
	accordionSpec(),
	accordionItemSpec(),
	collapsibleSpec(),
	breadcrumbsSpec(),
	sidebarSpec(),
	sidebarItemSpec(),
	sidebarSectionSpec(),
	treeSpec(),
	treeItemSpec(),
	findBarSpec(),
	backButtonSpec(),
	forwardButtonSpec(),
	// 数据
	tableSpec(),
	gridViewSpec(),
	columnDefSpec(),
	cellSpec(),
	outlineSpec(),
	outlineTableSpec(),
	// 指示
	progressSpec(),
	spinnerSpec(),
	meterSpec(),
	badgeSpec(),
	avatarSpec(),
	// 数值
	sliderSpec(),
	rangeSliderSpec(),
	stepSliderSpec(),
	stepperSpec(),
	ratingSpec(),
	// 选择
	checkboxSpec(),
	checkboxStateSpec(),
	checkboxGroupSpec(),
	radioSpec(),
	radioGroupSpec(),
	toggleSpec(),
	toggleGroupSpec(),
	segmentedSpec(),
	selectSpec(),
	comboboxSpec(),
	// 输入
	textInputSpec(),
	textAreaSpec(),
	searchFieldSpec(),
	autocompleteSpec(),
	tokenFieldSpec(),
	decimalInputSpec(),
	dateInputSpec(),
	timeInputSpec(),
	calendarSpec(),
	colorPickerSpec(),
	colorWellSpec(),
	listSpec(),
	// 通知
	toastSpec(),
	// 结构标签
	structuralSpec("item"),  // list 的行模板（作用域变量 i 为行号）
	structuralSpec("empty"), // list 的空态内容
	structuralSpec("tab"),   // tabs 的标签子节点（文本即标签名）
}

func init() {
	for _, s := range specs {
		if err := ext.Define("", s); err != nil {
			panic("mygoui: " + err.Error())
		}
	}
}

// Specs 返回全部核心组件声明（供 schema 生成属性表）。
// Specs 返回全部核心组件声明（含列表行模板等结构标签）。
// 合并手写 Spec 与生成器补充属性（SupplementProps）。
func Specs() []ext.Spec {
	result := make([]ext.Spec, len(specs))
	copy(result, specs)

	// 合并补充属性到对应的 Spec
	for i := range result {
		if supp, ok := SupplementProps[result[i].Tag]; ok {
			// 创建新的 Props 切片，避免修改原始 specs
			newProps := make([]ext.Prop, len(result[i].Props), len(result[i].Props)+len(supp))
			copy(newProps, result[i].Props)

			// 添加补充属性（跳过已存在的）
			existing := make(map[string]bool)
			for _, p := range result[i].Props {
				existing[p.Name] = true
			}
			for _, p := range supp {
				if !existing[p.Name] {
					newProps = append(newProps, p)
				}
			}
			result[i].Props = newProps
		}
	}

	return result
}

// layoutProps 是通用布局属性（ui.Element 通用方法的子集）。
func layoutProps() []ext.Prop {
	return []ext.Prop{
		{Name: "padding", Type: ext.FloatList},
		{Name: "gap", Type: ext.Float},
		{Name: "grow", Type: ext.Float},
		{Name: "fill", Type: ext.Bool},
		{Name: "width", Type: ext.Float},
		{Name: "height", Type: ext.Float},
		{Name: "radius", Type: ext.Float},
		{Name: "background", Type: ext.Color},
		{Name: "border", Type: ext.Color},
		{Name: "tooltip", Type: ext.String},
		{Name: "disabled", Type: ext.Bool},
		{Name: "hidden", Type: ext.Bool},
	}
}

// withLayout 在通用布局属性上追加组件专有属性。
func withLayout(extra ...ext.Prop) []ext.Prop {
	return append(layoutProps(), extra...)
}

// structuralSpec 声明结构标签：本身不产生控件，仅渲染子内容。
func structuralSpec(tag string) ext.Spec {
	return ext.Spec{
		Tag:       tag,
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			if n.Children != nil {
				n.Children()
			}
		},
	}
}

func gridSpec() ext.Spec {
	return ext.Spec{
		Tag:         "grid",
		Constructor: "Grid",
		Props: withLayout(
			ext.Prop{Name: "columns", Type: ext.Int},
		),
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Grid(c)
			if v := n.Int("columns"); v > 0 {
				el = el.Columns(v)
			}
			el = n.Layout(el)
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

func boxSpec() ext.Spec {
	return ext.Spec{
		Tag:         "box",
		Constructor: "Box",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := n.Layout(ui.Box(c))
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

func scrollBothSpec() ext.Spec {
	return ext.Spec{
		Tag:         "scroll-both",
		Constructor: "ScrollBoth",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := n.Layout(ui.ScrollBoth(c))
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

func scrollHorizontalSpec() ext.Spec {
	return ext.Spec{
		Tag:         "scroll-horizontal",
		Constructor: "ScrollHorizontal",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := n.Layout(ui.ScrollHorizontal(c))
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

func spacerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "spacer",
		Constructor: "Spacer",
		Props:       layoutProps(),
		Render: func(c *ui.Context, n *ext.Node) {
			n.Layout(ui.Spacer(c))
		},
	}
}

func toolbarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "toolbar",
		Constructor: "Toolbar",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Toolbar(c, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func splitSpec() ext.Spec {
	return ext.Spec{
		Tag:         "split",
		Constructor: "Split",
		Props: []ext.Prop{
			{Name: "vertical", Type: ext.Bool},
			{Name: "percent", Type: ext.Bool},
		},
		Models:    []ext.Model{{Type: ext.ModelFloat}},
		Slots:     []string{"first", "second"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *float32
			if p, ok := n.ModelPtr().(*float32); ok {
				ptr = p
			} else if p, ok := n.ModelPtr().(*float64); ok && p != nil {
				// ViewModel 字段是 float64 时转为 float32 指针
				tmp := float32(*p)
				ptr = &tmp
				defer func() { *p = float64(tmp) }()
			}
			if ptr == nil {
				tmp := float32(0.5)
				ptr = &tmp
			}

			first := n.Slot("first")
			second := n.Slot("second")
			firstFn := func() {
				if first != nil {
					first()
				}
			}
			secondFn := func() {
				if second != nil {
					second()
				}
			}

			var el ui.Element
			switch {
			case n.Bool("percent") && n.Bool("vertical"):
				el = ui.SplitVerticalPercent(c, ptr, firstFn, secondFn)
			case n.Bool("percent"):
				el = ui.SplitPercent(c, ptr, firstFn, secondFn)
			case n.Bool("vertical"):
				el = ui.SplitVertical(c, ptr, firstFn, secondFn)
			default:
				el = ui.Split(c, ptr, firstFn, secondFn)
			}
			n.Layout(el)
		},
	}
}

func formSpec() ext.Spec {
	return ext.Spec{
		Tag:         "form",
		Constructor: "Form",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Form(c, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func fieldSpec() ext.Spec {
	return ext.Spec{
		Tag:         "field",
		Constructor: "Field",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Field(c, n.Str("label"), func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func fieldsetSpec() ext.Spec {
	return ext.Spec{
		Tag:         "fieldset",
		Constructor: "Fieldset",
		Props: withLayout(
			ext.Prop{Name: "legend", Type: ext.String},
		),
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Fieldset(c, n.Str("legend"), func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func linkSpec() ext.Spec {
	return ext.Spec{
		Tag:         "link",
		Constructor: "Link",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
			ext.Prop{Name: "url", Type: ext.String},
		),
		Events: []string{"click"},
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Link(c, n.Str("label"), n.Str("url"))
			el = n.Layout(el)
			if n.HasEvent("click") {
				el.OnClick(func() { n.Emit("click") })
			}
		},
	}
}

func editableTextSpec() ext.Spec {
	return ext.Spec{
		Tag:         "editable-text",
		Constructor: "EditableText",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelString}},
		Events:      []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			el := n.Layout(ui.EditableText(c, ptr))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

func richTextSpec() ext.Spec {
	return ext.Spec{
		Tag:         "rich-text",
		Constructor: "RichText",
		Props: withLayout(
			ext.Prop{Name: "spans", Type: ext.List},
		),
		Render: func(c *ui.Context, n *ext.Node) {
			// :spans 动态绑定，渲染期从 Props 取 ui.Span 数组
			// 如果类型不符或为空，渲染空内容
			var spans []ui.Span
			if v := n.Prop("spans"); v != nil {
				if arr, ok := v.([]ui.Span); ok {
					spans = arr
				}
				// 其他类型（如 []any）渲染期回退纯文本由宿主处理
			}
			el := n.Layout(ui.RichText(c, spans...))
			_ = el
		},
	}
}

func textAreaSpec() ext.Spec {
	return ext.Spec{
		Tag:         "text-area",
		Constructor: "TextArea",
		Props: withLayout(
			ext.Prop{Name: "monospace", Type: ext.Bool},
			ext.Prop{Name: "read-only", Type: ext.Bool},
			ext.Prop{Name: "lines", Type: ext.Int},
			ext.Prop{Name: "wrap", Type: ext.Bool},
			ext.Prop{Name: "placeholder", Type: ext.String},
		),
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			el := ui.TextArea(c, ptr)
			if n.Bool("read-only") {
				el = el.ReadOnly(true)
			}
			if v := n.Int("lines"); v > 0 {
				el = el.Lines(v, v*2) // min, max
			}
			if n.Bool("wrap") {
				el = el.Wrap()
			}
			if s := n.Str("placeholder"); s != "" {
				el = el.Placeholder(s)
			}
			el = n.Layout(el)
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

func searchFieldSpec() ext.Spec {
	return ext.Spec{
		Tag:         "search-field",
		Constructor: "SearchField",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelString}},
		Events:      []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			el := n.Layout(ui.SearchField(c, ptr))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

func autocompleteSpec() ext.Spec {
	return ext.Spec{
		Tag:         "autocomplete",
		Constructor: "Autocomplete",
		Props: withLayout(
			ext.Prop{Name: "suggestions", Type: ext.Strings},
		),
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			suggestions := n.Strings("suggestions")
			el := n.Layout(ui.Autocomplete(c, ptr, suggestions))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

func tokenFieldSpec() ext.Spec {
	return ext.Spec{
		Tag:         "token-field",
		Constructor: "TokenField",
		Props: withLayout(
			ext.Prop{Name: "suggestions", Type: ext.Strings},
		),
		Models: []ext.Model{{Type: ext.ModelStrings}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *[]string
			if p, ok := n.ModelPtr().(*[]string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := []string{}
				ptr = &tmp
			}
			suggestions := n.Strings("suggestions")
			el := n.Layout(ui.TokenField(c, ptr, suggestions))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func decimalInputSpec() ext.Spec {
	return ext.Spec{
		Tag:         "decimal-input",
		Constructor: "DecimalInput",
		Props: withLayout(
			ext.Prop{Name: "min", Type: ext.String},
			ext.Prop{Name: "max", Type: ext.String},
			ext.Prop{Name: "step", Type: ext.String},
		),
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			lo := n.Str("min")
			hi := n.Str("max")
			step := n.Str("step")
			el := n.Layout(ui.DecimalInput(c, ptr, lo, hi, step))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

func dateInputSpec() ext.Spec {
	return ext.Spec{
		Tag:         "date-input",
		Constructor: "DateInput",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelTime}},
		Events:      []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *time.Time
			if p, ok := n.ModelPtr().(*time.Time); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := time.Time{}
				ptr = &tmp
			}
			el := n.Layout(ui.DateInput(c, ptr))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func timeInputSpec() ext.Spec {
	return ext.Spec{
		Tag:         "time-input",
		Constructor: "TimeInput",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelTime}},
		Events:      []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *time.Time
			if p, ok := n.ModelPtr().(*time.Time); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := time.Time{}
				ptr = &tmp
			}
			el := n.Layout(ui.TimeInput(c, ptr))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func calendarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "calendar",
		Constructor: "Calendar",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelTime}},
		Events:      []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *time.Time
			if p, ok := n.ModelPtr().(*time.Time); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := time.Time{}
				ptr = &tmp
			}
			el := n.Layout(ui.Calendar(c, ptr))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func colorPickerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "color-picker",
		Constructor: "ColorPicker",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelColor}},
		Events:      []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *ui.Color
			if p, ok := n.ModelPtr().(*ui.Color); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ui.Color{}
				ptr = &tmp
			}
			el := n.Layout(ui.ColorPicker(c, ptr))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func colorWellSpec() ext.Spec {
	return ext.Spec{
		Tag:         "color-well",
		Constructor: "ColorWell",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelColor}},
		Events:      []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *ui.Color
			if p, ok := n.ModelPtr().(*ui.Color); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ui.Color{}
				ptr = &tmp
			}
			el := n.Layout(ui.ColorWell(c, ptr))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func checkboxSpec() ext.Spec {
	return ext.Spec{
		Tag:         "checkbox",
		Constructor: "Checkbox",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			el := n.Layout(ui.Checkbox(c, ptr, n.Str("label")))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func checkboxGroupSpec() ext.Spec {
	return ext.Spec{
		Tag:         "checkbox-group",
		Constructor: "CheckboxGroup",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.CheckboxGroup(c, n.Str("label"), func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func toggleSpec() ext.Spec {
	return ext.Spec{
		Tag:         "toggle",
		Constructor: "Toggle",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			el := n.Layout(ui.Toggle(c, ptr, n.Str("label")))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func toggleGroupSpec() ext.Spec {
	return ext.Spec{
		Tag:         "toggle-group",
		Constructor: "ToggleGroup",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.ToggleGroup(c, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func segmentedSpec() ext.Spec {
	return ext.Spec{
		Tag:         "segmented",
		Constructor: "Segmented",
		Props: withLayout(
			ext.Prop{Name: "labels", Type: ext.Strings},
		),
		Models: []ext.Model{{Type: ext.ModelInt}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *int
			if p, ok := n.ModelPtr().(*int); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := 0
				ptr = &tmp
			}
			labels := n.Strings("labels")
			el := n.Layout(ui.Segmented(c, ptr, labels...))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func selectSpec() ext.Spec {
	return ext.Spec{
		Tag:         "select",
		Constructor: "Select",
		Props: withLayout(
			ext.Prop{Name: "options", Type: ext.Strings},
		),
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			options := n.Strings("options")
			el := n.Layout(ui.Select(c, ptr, options))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func comboboxSpec() ext.Spec {
	return ext.Spec{
		Tag:         "combobox",
		Constructor: "Combobox",
		Props: withLayout(
			ext.Prop{Name: "options", Type: ext.Strings},
		),
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			options := n.Strings("options")
			el := n.Layout(ui.Combobox(c, ptr, options))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func sliderSpec() ext.Spec {
	return ext.Spec{
		Tag:         "slider",
		Constructor: "Slider",
		Props: withLayout(
			ext.Prop{Name: "min", Type: ext.Float},
			ext.Prop{Name: "max", Type: ext.Float},
		),
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *float64
			if p, ok := n.ModelPtr().(*float64); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := 0.0
				ptr = &tmp
			}
			lo := n.Float("min")
			hi := n.Float("max")
			if hi == 0 {
				hi = 100
			}
			el := n.Layout(ui.Slider(c, ptr, lo, hi))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func rangeSliderSpec() ext.Spec {
	return ext.Spec{
		Tag:         "range-slider",
		Constructor: "RangeSlider",
		Props: withLayout(
			ext.Prop{Name: "min", Type: ext.Float},
			ext.Prop{Name: "max", Type: ext.Float},
			ext.Prop{Name: "step", Type: ext.Float},
		),
		Models: []ext.Model{
			{Name: "low", Type: ext.ModelFloat},
			{Name: "high", Type: ext.ModelFloat},
		},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var lowPtr, highPtr *float64
			if p, ok := n.ModelPtr("low").(*float64); ok {
				lowPtr = p
			}
			if p, ok := n.ModelPtr("high").(*float64); ok {
				highPtr = p
			}
			if lowPtr == nil {
				tmp := 0.0
				lowPtr = &tmp
			}
			if highPtr == nil {
				tmp := 100.0
				highPtr = &tmp
			}
			lo := n.Float("min")
			hi := n.Float("max")
			step := n.Float("step")
			if hi == 0 {
				hi = 100
			}
			if step == 0 {
				step = 1
			}
			el := n.Layout(ui.RangeSlider(c, lowPtr, highPtr, lo, hi, step))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func stepSliderSpec() ext.Spec {
	return ext.Spec{
		Tag:         "step-slider",
		Constructor: "StepSlider",
		Props: withLayout(
			ext.Prop{Name: "min", Type: ext.Float},
			ext.Prop{Name: "max", Type: ext.Float},
			ext.Prop{Name: "step", Type: ext.Float},
		),
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *float64
			if p, ok := n.ModelPtr().(*float64); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := 0.0
				ptr = &tmp
			}
			lo := n.Float("min")
			hi := n.Float("max")
			step := n.Float("step")
			if hi == 0 {
				hi = 100
			}
			if step == 0 {
				step = 1
			}
			el := n.Layout(ui.StepSlider(c, ptr, lo, hi, step))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func stepperSpec() ext.Spec {
	return ext.Spec{
		Tag:         "stepper",
		Constructor: "Stepper",
		Props: withLayout(
			ext.Prop{Name: "min", Type: ext.Float},
			ext.Prop{Name: "max", Type: ext.Float},
			ext.Prop{Name: "step", Type: ext.Float},
		),
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *float64
			if p, ok := n.ModelPtr().(*float64); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := 0.0
				ptr = &tmp
			}
			lo := n.Float("min")
			hi := n.Float("max")
			step := n.Float("step")
			if hi == 0 {
				hi = 100
			}
			if step == 0 {
				step = 1
			}
			el := n.Layout(ui.Stepper(c, ptr, lo, hi, step))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func ratingSpec() ext.Spec {
	return ext.Spec{
		Tag:         "rating",
		Constructor: "Rating",
		Props: withLayout(
			ext.Prop{Name: "max", Type: ext.Int},
		),
		Models: []ext.Model{{Type: ext.ModelInt}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *int
			if p, ok := n.ModelPtr().(*int); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := 0
				ptr = &tmp
			}
			max := n.Int("max")
			if max == 0 {
				max = 5
			}
			el := n.Layout(ui.Rating(c, ptr, max))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

func progressSpec() ext.Spec {
	return ext.Spec{
		Tag:         "progress",
		Constructor: "Progress",
		Props: withLayout(
			ext.Prop{Name: "value", Type: ext.Float},
		),
		Render: func(c *ui.Context, n *ext.Node) {
			value := n.Float("value")
			n.Layout(ui.Progress(c, value))
		},
	}
}

func spinnerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "spinner",
		Constructor: "Spinner", // M6 修复：添加 Constructor 字段
		Props:       layoutProps(),
		Render: func(c *ui.Context, n *ext.Node) {
			n.Layout(ui.Spinner(c))
		},
	}
}

func meterSpec() ext.Spec {
	return ext.Spec{
		Tag:         "meter",
		Constructor: "Meter",
		Props: withLayout(
			ext.Prop{Name: "value", Type: ext.Float},
			ext.Prop{Name: "min", Type: ext.Float},
			ext.Prop{Name: "max", Type: ext.Float},
		),
		Render: func(c *ui.Context, n *ext.Node) {
			value := n.Float("value")
			lo := n.Float("min")
			hi := n.Float("max")
			if hi == 0 {
				hi = 100
			}
			n.Layout(ui.Meter(c, value, lo, hi, nil))
		},
	}
}

func badgeSpec() ext.Spec {
	return ext.Spec{
		Tag:         "badge",
		Constructor: "Badge",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			text := n.Text
			if text == "" && n.Children != nil {
				// 子节点文本由渲染器收集
				text = n.Text
			}
			n.Layout(ui.Badge(c, text))
		},
	}
}

func avatarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "avatar",
		Constructor: "Avatar",
		Props: withLayout(
			ext.Prop{Name: "name", Type: ext.String},
			ext.Prop{Name: "handle", Type: ext.String},
			ext.Prop{Name: "size", Type: ext.Float},
		),
		Render: func(c *ui.Context, n *ext.Node) {
			name := n.Str("name")
			var bmp *ui.Bitmap

			// :handle 提供头像图片（宿主注册的位图，实时查找）
			if handleName := n.Str("handle"); handleName != "" && n.Bitmap != nil {
				bmp = n.Bitmap(handleName)
			}

			el := ui.Avatar(c, name, bmp)
			if v := n.Float("size"); v > 0 {
				el = el.Size(float32(v), float32(v))
			}
			n.Layout(el)
		},
	}
}

func primaryButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "primary-button",
		Constructor: "PrimaryButton",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Events:    []string{"click"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			label := n.Str("label")
			if label == "" {
				label = n.Text
			}
			el := n.Layout(ui.PrimaryButton(c, label))
			if n.HasEvent("click") {
				el.OnClick(func() { n.Emit("click") })
			}
		},
	}
}

func menuButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "menu-button",
		Constructor: "MenuButton",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Slots:     []string{"menu-item", "menu-separator"},
		Container: true,
		Events:    []string{"select"},
		Render: func(c *ui.Context, n *ext.Node) {
			label := n.Str("label")
			if label == "" {
				label = n.Text
			}
			el := ui.MenuButton(c, label, func(m *ui.Menu) {
				// 按声明顺序构建菜单项（保持 menu-item/menu-separator 顺序）
				for _, ch := range n.OrderedChildren {
					switch ch.Tag {
					case "menu-item":
						text := ch.Text
						it := m.Item(text)
						if v, ok := ch.Props["disabled"].(bool); ok && v {
							it.Disabled(true)
						}
						// Chosen() 返回 true 表示用户刚点击了该项
						if it.Chosen() && n.HasEvent("select") {
							n.Emit("select", text)
						}
					case "menu-separator":
						m.Separator()
					}
				}
			})
			n.Layout(el)
		},
	}
}

func popoverMenuButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "popover-menu-button",
		Constructor: "PopoverMenuButton",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Slots:     []string{"menu-item", "menu-separator"},
		Container: true,
		Events:    []string{"select"},
		Render: func(c *ui.Context, n *ext.Node) {
			label := n.Str("label")
			if label == "" {
				label = n.Text
			}
			el := ui.PopoverMenuButton(c, label, func(m *ui.Menu) {
				for _, ch := range n.OrderedChildren {
					switch ch.Tag {
					case "menu-item":
						text := ch.Text
						it := m.Item(text)
						if v, ok := ch.Props["disabled"].(bool); ok && v {
							it.Disabled(true)
						}
						if it.Chosen() && n.HasEvent("select") {
							n.Emit("select", text)
						}
					case "menu-separator":
						m.Separator()
					}
				}
			})
			n.Layout(el)
		},
	}
}

func menuItemSpec() ext.Spec {
	return structuralSpec("menu-item")
}

func menuSeparatorSpec() ext.Spec {
	return structuralSpec("menu-separator")
}

func popoverSpec() ext.Spec {
	return ext.Spec{
		Tag:         "popover",
		Constructor: "Popover",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelBool}},
		Slots:       []string{"anchor", "content"},
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			// anchor 槽渲染为锚点元素
			anchorChildren := n.SlotChildren("anchor")
			if len(anchorChildren) == 0 {
				return
			}
			// 用 Box 包裹 anchor 内容作为锚点元素
			var anchorEl ui.Element
			if anchorChildren[0].Render != nil {
				// 渲染 anchor 到临时上下文获取元素
				// mygo Popover 需要一个 Element 参数，这里用 Box 包裹
				anchorEl = ui.Box(c)
				// 实际渲染 anchor 内容
				anchorChildren[0].Render()
			}
			// content 槽渲染为弹出内容
			contentFn := n.Slot("content")
			if contentFn == nil {
				contentFn = func() {}
			}
			el := ui.Popover(c, anchorEl, ptr, contentFn)
			n.Layout(el)
		},
	}
}

func modalSpec() ext.Spec {
	return ext.Spec{
		Tag:         "modal",
		Constructor: "Modal",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelBool}},
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			el := ui.Modal(c, ptr, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func alertDialogSpec() ext.Spec {
	return ext.Spec{
		Tag:         "alert-dialog",
		Constructor: "AlertDialog",
		Props: withLayout(
			ext.Prop{Name: "title", Type: ext.String},
			ext.Prop{Name: "message", Type: ext.String},
			ext.Prop{Name: "buttons", Type: ext.Strings},
		),
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"choose"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			title := n.Str("title")
			message := n.Str("message")
			buttons := n.Strings("buttons")
			if len(buttons) == 0 {
				buttons = []string{"确定"}
			}
			// AlertDialog 返回选择的按钮索引
			idx := ui.AlertDialog(c, ptr, title, message, buttons...)
			// 触发 @choose 事件，传递索引
			if n.HasEvent("choose") && idx >= 0 {
				n.Emit("choose", idx)
			}
		},
	}
}

func accordionSpec() ext.Spec {
	return ext.Spec{
		Tag:         "accordion",
		Constructor: "Accordion",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Accordion(c, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func accordionItemSpec() ext.Spec {
	return ext.Spec{
		Tag:         "accordion-item",
		Constructor: "AccordionItem",
		Props: withLayout(
			ext.Prop{Name: "title", Type: ext.String},
		),
		Models:    []ext.Model{{Type: ext.ModelBool}},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			title := n.Str("title")
			el := ui.AccordionItem(c, title, ptr, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func collapsibleSpec() ext.Spec {
	return ext.Spec{
		Tag:         "collapsible",
		Constructor: "Collapsible",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Models:    []ext.Model{{Type: ext.ModelBool}},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			label := n.Str("label")
			el := ui.Collapsible(c, label, ptr, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func breadcrumbsSpec() ext.Spec {
	return ext.Spec{
		Tag:         "breadcrumbs",
		Constructor: "Breadcrumbs",
		Props: withLayout(
			ext.Prop{Name: "items", Type: ext.Strings},
		),
		Models: []ext.Model{{Type: ext.ModelInt}},
		Events: []string{"choose"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *int
			if p, ok := n.ModelPtr().(*int); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := 0
				ptr = &tmp
			}
			items := n.Strings("items")
			// 记录当前值，用于检测变化
			prev := *ptr
			el := ui.Breadcrumbs(c, items, ptr)
			el = n.Layout(el)
			// 如果 ptr 值变化，触发 @choose 事件
			if n.HasEvent("choose") && *ptr != prev {
				n.Emit("choose", *ptr)
			}
		},
	}
}

func sidebarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "sidebar",
		Constructor: "Sidebar",
		Props:       layoutProps(),
		Models:      []ext.Model{{Type: ext.ModelString}},
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			el := ui.Sidebar(c, ptr, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func sidebarItemSpec() ext.Spec {
	return ext.Spec{
		Tag:         "sidebar-item",
		Constructor: "SidebarItem",
		Props: withLayout(
			ext.Prop{Name: "id", Type: ext.String},
			ext.Prop{Name: "label", Type: ext.String},
			ext.Prop{Name: "icon", Type: ext.String},
		),
		Render: func(c *ui.Context, n *ext.Node) {
			id := n.Str("id")
			label := n.Str("label")
			// icon 属性：支持 src 路径或 name 命名图标
			var svg *ui.SVG
			if iconName := n.Str("icon"); iconName != "" && n.SVG != nil {
				svg = n.SVG(iconName, iconName)
			}
			ui.SidebarItem(c, id, svg, label)
		},
	}
}

func sidebarSectionSpec() ext.Spec {
	return ext.Spec{
		Tag:         "sidebar-section",
		Constructor: "SidebarSection",
		Props: withLayout(
			ext.Prop{Name: "title", Type: ext.String},
		),
		Models:    []ext.Model{{Type: ext.ModelBool}},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			title := n.Str("title")
			el := ui.SidebarSection(c, title, ptr, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func treeSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tree",
		Constructor: "Tree",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Tree(c, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

func treeItemSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tree-item",
		Constructor: "TreeItem",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Models:    []ext.Model{{Type: ext.ModelBool}},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := false
				ptr = &tmp
			}
			label := n.Str("label")
			el := ui.TreeItem(c, label, ptr, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			el = n.Layout(el)
			// mygo 原生只在点击箭头时展开；有子节点时点击整行也切换展开状态
			if n.Children != nil {
				el.OnClick(func() { *ptr = !*ptr })
			}
		},
	}
}

func findBarSpec() ext.Spec {
	return ext.Spec{
		Tag:         "find-bar",
		Constructor: "FindBar",
		Props: withLayout(
			ext.Prop{Name: "matches", Type: ext.Int},
		),
		Models: []ext.Model{
			{Name: "open", Type: ext.ModelBool},
			{Name: "query", Type: ext.ModelString},
			{Name: "current", Type: ext.ModelInt},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			var openPtr *bool
			if p, ok := n.ModelPtr("open").(*bool); ok {
				openPtr = p
			}
			if openPtr == nil {
				tmp := false
				openPtr = &tmp
			}
			var queryPtr *string
			if p, ok := n.ModelPtr("query").(*string); ok {
				queryPtr = p
			}
			if queryPtr == nil {
				tmp := ""
				queryPtr = &tmp
			}
			var currentPtr *int
			if p, ok := n.ModelPtr("current").(*int); ok {
				currentPtr = p
			}
			if currentPtr == nil {
				tmp := 0
				currentPtr = &tmp
			}
			matches := n.Int("matches")
			ui.FindBar(c, openPtr, queryPtr, matches, currentPtr)
		},
	}
}

func tableSpec() ext.Spec {
	return ext.Spec{
		Tag:         "table",
		Constructor: "Table",
		Props: withLayout(
			ext.Prop{Name: "rows", Type: ext.Int},
			ext.Prop{Name: "state", Type: ext.String},
		),
		Slots:     []string{"column-def", "cell"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			// 收集列定义
			var columns []ui.TableColumn
			for _, ch := range n.SlotChildren("column-def") {
				col := ui.TableColumn{
					Title: ch.Text,
				}
				if id, ok := ch.Props["id"].(string); ok {
					col.ID = id
				}
				if width, ok := ch.Props["width"].(float64); ok {
					col.Width = float32(width)
				}
				columns = append(columns, col)
			}
			if len(columns) == 0 {
				return
			}
			rows := n.Int("rows")
			// ListState 支持：通过 state 属性绑定 ViewModel 中的 ui.ListState 字段
			var state *ui.ListState
			if n.ListState != nil {
				state = n.ListState(n.Str("state"))
			}
			el := ui.Table(c, state, columns, rows, func(row, col int) {
				// 渲染 cell 槽，传递 row/col 作用域变量
				cellChildren := n.SlotChildren("cell")
				if len(cellChildren) > 0 && cellChildren[0].Render != nil {
					n.WithScope(map[string]any{"row": row, "col": col}, func() {
						cellChildren[0].Render()
					})
				}
			})
			n.Layout(el)
		},
	}
}

func gridViewSpec() ext.Spec {
	return ext.Spec{
		Tag:         "grid-view",
		Constructor: "GridView",
		Props: withLayout(
			ext.Prop{Name: "count", Type: ext.Int},
			ext.Prop{Name: "min-width", Type: ext.Float},
			ext.Prop{Name: "height", Type: ext.Float},
			ext.Prop{Name: "state", Type: ext.String},
		),
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			count := n.Int("count")
			minWidth := float32(n.Float("min-width"))
			if minWidth == 0 {
				minWidth = 100
			}
			height := float32(n.Float("height"))
			if height == 0 {
				height = 100
			}
			// GridState 支持：通过 state 属性绑定 ViewModel 中的 ui.GridState 字段
			var state *ui.GridState
			if n.Var != nil {
				if stateName := n.Str("state"); stateName != "" {
					if v, ok := n.Var(stateName); ok {
						if gs, ok := v.(*ui.GridState); ok {
							state = gs
						}
					}
				}
			}
			el := ui.GridView(c, state, count, minWidth, height, func(i int) {
				// 渲染子节点，传递 i 作用域变量
				if n.Children != nil {
					n.WithScope(map[string]any{"i": i}, func() {
						n.Children()
					})
				}
			})
			n.Layout(el)
		},
	}
}

func columnDefSpec() ext.Spec {
	return structuralSpec("column-def")
}

func cellSpec() ext.Spec {
	return structuralSpec("cell")
}

func columnSpec() ext.Spec {
	return ext.Spec{
		Tag:         "column",
		Constructor: "Column",
		Props:       layoutProps(),
		Events:      []string{"click"},
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := n.Layout(ui.Column(c))
			el = n.ApplyClick(el)
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

func rowSpec() ext.Spec {
	return ext.Spec{
		Tag:         "row",
		Constructor: "Row",
		Props:       withLayout(ext.Prop{Name: "align", Type: ext.String}),
		Events:      []string{"click"},
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.Row(c)
			// align-items 需要在 Row 类型上调用
			switch n.Str("align") {
			case "center":
				el.AlignItems(ui.Center)
			case "start":
				el.AlignItems(ui.Start)
			case "end":
				el.AlignItems(ui.End)
			}
			el = n.Layout(el)
			el = n.ApplyClick(el)
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

func scrollSpec() ext.Spec {
	return ext.Spec{
		Tag:         "scroll",
		Constructor: "Scroll",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := n.Layout(ui.Scroll(c))
			if n.Children != nil {
				el.Children(n.Children)
			}
		},
	}
}

func dividerSpec() ext.Spec {
	return ext.Spec{
		Tag:         "divider",
		Constructor: "Divider",
		Render: func(c *ui.Context, n *ext.Node) {
			ui.Divider(c)
		},
	}
}

func textSpec() ext.Spec {
	return ext.Spec{
		Tag:         "text",
		Constructor: "Text",
		Props: withLayout(
			ext.Prop{Name: "font-size", Type: ext.Float},
			ext.Prop{Name: "color", Type: ext.Color},
			ext.Prop{Name: "single-line", Type: ext.Bool},
			ext.Prop{Name: "cursor", Type: ext.String},
			ext.Prop{Name: "bold", Type: ext.Bool},
		),
		Events:    []string{"click"},
		Container: true, // 文本节点可以有插值子节点
		Render: func(c *ui.Context, n *ext.Node) {
			el := n.Layout(ui.Text(c, n.Text))
			el = n.ApplyClick(el)
			if v := n.Float("font-size"); v > 0 {
				el.FontSize(float32(v))
			}
			if col := n.Color("color"); col != (ui.Color{}) {
				el.TextColor(col)
			}
			if n.Bool("single-line") {
				el.SingleLine()
			}
			if n.Str("cursor") == "pointer" {
				el.Cursor(ui.CursorPointer)
			}
			if n.Bool("bold") {
				el.Bold()
			}
		},
	}
}

func iconSpec() ext.Spec {
	return ext.Spec{
		Tag:         "icon",
		Constructor: "Icon",
		Props: []ext.Prop{
			{Name: "src", Type: ext.String},
			{Name: "name", Type: ext.String},
			{Name: "size", Type: ext.Float},
			{Name: "color", Type: ext.Color},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			var svg *ui.SVG
			if n.SVG != nil {
				svg = n.SVG(n.Str("src"), n.Str("name"))
			}
			if svg == nil {
				svg = &ui.SVG{}
			}
			el := ui.Icon(c, svg)
			if v := n.Float("size"); v > 0 {
				el.FontSize(float32(v))
			}
			if col := n.Color("color"); col != (ui.Color{}) {
				el.TextColor(col)
			}
		},
	}
}

func imageSpec() ext.Spec {
	return ext.Spec{
		Tag:         "image",
		Constructor: "Image",
		Props: []ext.Prop{
			{Name: "src", Type: ext.String},
			{Name: "handle", Type: ext.String},
			{Name: "width", Type: ext.Float},
			{Name: "height", Type: ext.Float},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			var source ui.ImageSource

			// :handle 与 src 互斥（加载期已校验）
			handleName := n.Str("handle")
			src := n.Str("src")

			if handleName != "" {
				// 通过宿主注册的位图 handle 获取图像（实时查找，支持懒注册）
				// 宿主通过 WithImageHandles 声明可用的 handle 名字
				if n.Bitmap != nil {
					if bmp := n.Bitmap(handleName); bmp != nil {
						source = bmp
					}
				}
			} else if src != "" {
				// 尝试作为 SVG 加载
				if n.SVG != nil {
					if svg := n.SVG(src, ""); svg != nil {
						source = svg
					}
				}
			}

			el := ui.Image(c, source)
			if v := n.Float("width"); v > 0 {
				el.Width(float32(v))
			}
			if v := n.Float("height"); v > 0 {
				el.Height(float32(v))
			}
		},
	}
}

// buttonSpec 是 mygo 按钮；variant="primary" 用 PrimaryButton，其余用 Button。
// onevra 外观的 variant（outline/secondary/ghost）见 mygo-dsl-onevra 与 compat。
func buttonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "button",
		Constructor: "Button",
		Props: withLayout(
			ext.Prop{Name: "variant", Type: ext.String},
			ext.Prop{Name: "label", Type: ext.String},
		),
		Events:    []string{"click"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var el ui.Element
			if n.Str("variant") == "primary" {
				el = ui.PrimaryButton(c, n.Text)
			} else {
				el = ui.Button(c, n.Text)
			}
			el = n.Layout(el)
			if n.Has("label") {
				el.Label(n.Str("label"))
			}
			if n.HasEvent("click") {
				el.OnClick(func() { n.Emit("click") })
			}
			// 透传 Spec 未声明的属性到 Element 方法
			el = n.ApplyFallback(el)
		},
	}
}

// switchSpec 是 mygo 开关；label 通过 Element.Label 设置。
func switchSpec() ext.Spec {
	return ext.Spec{
		Tag:         "switch",
		Constructor: "Switch",
		Props: []ext.Prop{
			{Name: "label", Type: ext.String},
			{Name: "hide-label", Type: ext.Bool},
		},
		Models: []ext.Model{{Type: ext.ModelBool}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *bool
			if p, ok := n.ModelPtr().(*bool); ok {
				ptr = p
			}
			el := ui.Switch(c, ptr)
			if !n.Bool("hide-label") && n.Has("label") {
				el.Label(n.Str("label"))
			}
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			// 透传 Spec 未声明的属性到 Element 方法
			el = n.ApplyFallback(el)
		},
	}
}

// tabsSpec 是 mygo 标签页；labels 属性或 <tab> 子节点文本。
// variant/segmented/underline 属性仅为兼容声明，mygo 实现不区分外观。
func tabsSpec() ext.Spec {
	return ext.Spec{
		Tag:         "tabs",
		Constructor: "Tabs",
		Props: []ext.Prop{
			{Name: "labels", Type: ext.Strings},
			{Name: "variant", Type: ext.String},
			{Name: "segmented", Type: ext.Bool},
			{Name: "underline", Type: ext.Bool},
		},
		Models:    []ext.Model{{Type: ext.ModelInt}},
		Slots:     []string{"tab"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var selected *int
			if p, ok := n.ModelPtr().(*int); ok {
				selected = p
			}
			// 标签：优先 labels 属性，否则取 <tab> 子节点文本
			labels := n.Strings("labels")
			if len(labels) == 0 {
				for _, ch := range n.SlotChildren("tab") {
					labels = append(labels, ch.Text)
				}
			}
			ui.Tabs(c, selected, labels...)
		},
	}
}

// numberInputSpec 是 mygo 数值输入（min/max/step/width）。
func numberInputSpec() ext.Spec {
	return ext.Spec{
		Tag:         "number-input",
		Constructor: "NumberInput",
		Props: withLayout(
			ext.Prop{Name: "min", Type: ext.Float},
			ext.Prop{Name: "max", Type: ext.Float},
			ext.Prop{Name: "step", Type: ext.Float},
		),
		Models: []ext.Model{{Type: ext.ModelFloat}},
		Events: []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *float64
			if p, ok := n.ModelPtr().(*float64); ok {
				ptr = p
			}
			lo, hi, step := 0.0, 100.0, 1.0
			if v := n.Float("min"); v != 0 {
				lo = v
			}
			if v := n.Float("max"); v != 0 {
				hi = v
			}
			if v := n.Float("step"); v > 0 {
				step = v
			}
			// 确保 ptr 不为 nil 且值有效
			if ptr == nil {
				tmp := 0.0
				ptr = &tmp
			}
			// P1-7 修复：移除渲染期写回，避免违反纯读契约
			// 钳制应在用户输入时处理，而非渲染时
			el := n.Layout(ui.NumberInput(c, ptr, lo, hi, step))
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

func textInputSpec() ext.Spec {
	return ext.Spec{
		Tag:         "text-input",
		Constructor: "TextInput",
		Props: withLayout(
			ext.Prop{Name: "bare", Type: ext.Bool},
			ext.Prop{Name: "bind", Type: ext.String},
			ext.Prop{Name: "font-size", Type: ext.Float},
			ext.Prop{Name: "placeholder", Type: ext.String},
			ext.Prop{Name: "label", Type: ext.String},
			ext.Prop{Name: "auto-focus", Type: ext.Bool},
			ext.Prop{Name: "password", Type: ext.Bool},
		),
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change", "submit"},
		Render: func(c *ui.Context, n *ext.Node) {
			// C3 修复：统一「未绑定→帧内临时变量」策略
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok && p != nil {
				ptr = p
			} else {
				// 未绑定 v-model 时使用帧内临时变量
				var temp string
				ptr = &temp
			}
			// bare：无内边距/背景/边框的裸输入框（ui.TextInputBase）
			var el ui.Element
			if n.Bool("bare") {
				el = ui.TextInputBase(c, ptr)
			} else {
				el = ui.TextInput(c, ptr)
			}
			el = n.Layout(el)
			if v := n.Float("font-size"); v > 0 {
				el.FontSize(float32(v))
			}
			if n.Has("placeholder") {
				el.Placeholder(n.Str("placeholder"))
			}
			if n.Has("label") {
				el.Label(n.Str("label"))
			}
			// password：密码输入，内容以掩码显示（mygo ui 的 Password）
			if n.Bool("password") {
				el.Password()
			}
			// bind 属性：从 resolver 获取 ui.Handle
			if n.Has("bind") && n.Handle != nil {
				if h := n.Handle(n.Str("bind")); h != nil {
					el.Bind(h)
				}
			}
			// auto-focus 属性：自动获取焦点（在元素出现的帧生效）
			if n.Bool("auto-focus") {
				el.AutoFocus()
			}
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
		},
	}
}

// checkboxStateSpec 是三态复选框（ui.CheckboxState）。
// v-model 绑定 int 字段：0=CheckOff, 1=CheckOn, 2=CheckMixed。
func checkboxStateSpec() ext.Spec {
	return ext.Spec{
		Tag:         "checkbox-state",
		Constructor: "CheckboxState",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Models: []ext.Model{{Type: ext.ModelInt}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			// 将 int 指针转为 CheckState 指针
			var state ui.CheckState
			var statePtr *ui.CheckState = &state
			if p, ok := n.ModelPtr().(*int); ok && p != nil {
				switch *p {
				case 1:
					state = ui.CheckOn
				case 2:
					state = ui.CheckMixed
				default:
					state = ui.CheckOff
				}
			}
			el := ui.CheckboxState(c, statePtr, n.Str("label"))
			el = n.Layout(el)
			// C1 修复：无条件注册 OnChange 做回写，Emit 仅在 HasEvent 时调用
			el.OnChange(func() {
				// 回写 int 字段
				if p, ok := n.ModelPtr().(*int); ok && p != nil {
					switch *statePtr {
					case ui.CheckOn:
						*p = 1
					case ui.CheckMixed:
						*p = 2
					default:
						*p = 0
					}
				}
				if n.HasEvent("change") {
					n.Emit("change")
				}
			})
		},
	}
}

// radioSpec 是单选按钮（ui.Radio[string] 特化）。
// v-model 绑定 string 字段，value 属性为该选项的值。
func radioSpec() ext.Spec {
	return ext.Spec{
		Tag:         "radio",
		Constructor: "Radio",
		Props: withLayout(
			ext.Prop{Name: "value", Type: ext.String},
			ext.Prop{Name: "label", Type: ext.String},
		),
		Models: []ext.Model{{Type: ext.ModelString}},
		Events: []string{"change"},
		Render: func(c *ui.Context, n *ext.Node) {
			var ptr *string
			if p, ok := n.ModelPtr().(*string); ok {
				ptr = p
			}
			if ptr == nil {
				tmp := ""
				ptr = &tmp
			}
			value := n.Str("value")
			label := n.Str("label")
			el := ui.Radio(c, ptr, value, label)
			el = n.Layout(el)
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}

// radioGroupSpec 是单选按钮组容器（ui.RadioGroup）。
func radioGroupSpec() ext.Spec {
	return ext.Spec{
		Tag:         "radio-group",
		Constructor: "RadioGroup",
		Props:       layoutProps(),
		Container:   true,
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.RadioGroup(c, func() {
				if n.Children != nil {
					n.Children()
				}
			})
			n.Layout(el)
		},
	}
}

// splitButtonSpec 是分割按钮（ui.SplitButton）。
// 包含主按钮和下拉菜单箭头。
func splitButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "split-button",
		Constructor: "SplitButton",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Slots:     []string{"menu-item", "menu-separator"},
		Container: true,
		Events:    []string{"click", "select"},
		Render: func(c *ui.Context, n *ext.Node) {
			label := n.Str("label")
			if label == "" {
				label = n.Text
			}
			parts := ui.SplitButton(c, label)
			// 主按钮点击事件
			if n.HasEvent("click") {
				if parts.Button.Clicked() {
					n.Emit("click")
				}
			}
			// 箭头菜单
			parts.Arrow.Menu(func(m *ui.Menu) {
				for _, ch := range n.OrderedChildren {
					switch ch.Tag {
					case "menu-item":
						text := ch.Text
						it := m.Item(text)
						if v, ok := ch.Props["disabled"].(bool); ok && v {
							it.Disabled(true)
						}
						if it.Chosen() && n.HasEvent("select") {
							n.Emit("select", text)
						}
					case "menu-separator":
						m.Separator()
					}
				}
			})
			n.Layout(parts.Group)
		},
	}
}

// primarySplitButtonSpec 是主要分割按钮（ui.PrimarySplitButton）。
func primarySplitButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "primary-split-button",
		Constructor: "PrimarySplitButton",
		Props: withLayout(
			ext.Prop{Name: "label", Type: ext.String},
		),
		Slots:     []string{"menu-item", "menu-separator"},
		Container: true,
		Events:    []string{"click", "select"},
		Render: func(c *ui.Context, n *ext.Node) {
			label := n.Str("label")
			if label == "" {
				label = n.Text
			}
			parts := ui.PrimarySplitButton(c, label)
			// 主按钮点击事件
			if n.HasEvent("click") {
				if parts.Button.Clicked() {
					n.Emit("click")
				}
			}
			// 箭头菜单
			parts.Arrow.Menu(func(m *ui.Menu) {
				for _, ch := range n.OrderedChildren {
					switch ch.Tag {
					case "menu-item":
						text := ch.Text
						it := m.Item(text)
						if v, ok := ch.Props["disabled"].(bool); ok && v {
							it.Disabled(true)
						}
						if it.Chosen() && n.HasEvent("select") {
							n.Emit("select", text)
						}
					case "menu-separator":
						m.Separator()
					}
				}
			})
			n.Layout(parts.Group)
		},
	}
}

// backButtonSpec 是后退按钮（ui.BackButton）。
// 需要 ViewModel 中提供 ui.Router 字段，通过 router 属性绑定。
func backButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "back-button",
		Constructor: "BackButton",
		Props: withLayout(
			ext.Prop{Name: "router", Type: ext.String},
		),
		Render: func(c *ui.Context, n *ext.Node) {
			var router *ui.Router
			if n.Var != nil {
				if routerName := n.Str("router"); routerName != "" {
					if v, ok := n.Var(routerName); ok {
						if r, ok := v.(*ui.Router); ok {
							router = r
						}
					}
				}
			}
			if router != nil {
				el := ui.BackButton(c, router)
				n.Layout(el)
			}
		},
	}
}

// forwardButtonSpec 是前进按钮（ui.ForwardButton）。
// 需要 ViewModel 中提供 ui.Router 字段，通过 router 属性绑定。
func forwardButtonSpec() ext.Spec {
	return ext.Spec{
		Tag:         "forward-button",
		Constructor: "ForwardButton",
		Props: withLayout(
			ext.Prop{Name: "router", Type: ext.String},
		),
		Render: func(c *ui.Context, n *ext.Node) {
			var router *ui.Router
			if n.Var != nil {
				if routerName := n.Str("router"); routerName != "" {
					if v, ok := n.Var(routerName); ok {
						if r, ok := v.(*ui.Router); ok {
							router = r
						}
					}
				}
			}
			if router != nil {
				el := ui.ForwardButton(c, router)
				n.Layout(el)
			}
		},
	}
}

// outlineSpec 是大纲树（ui.Outline[any] 特化）。
// 用于显示树形结构数据，如文件浏览器。
func outlineSpec() ext.Spec {
	return ext.Spec{
		Tag:         "outline",
		Constructor: "Outline",
		Props: withLayout(
			ext.Prop{Name: "state", Type: ext.String},
			ext.Prop{Name: "roots", Type: ext.List},
			ext.Prop{Name: "children-fn", Type: ext.String},
		),
		Events:    []string{"select"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			// 获取 roots 数据
			var roots []any
			if v := n.Prop("roots"); v != nil {
				if arr, ok := v.([]any); ok {
					roots = arr
				}
			}
			if len(roots) == 0 {
				return
			}
			// 获取 children 函数
			var childrenFn func(any) []any
			if fnName := n.Str("children-fn"); fnName != "" && n.Var != nil {
				if v, ok := n.Var(fnName); ok {
					if fn, ok := v.(func(any) []any); ok {
						childrenFn = fn
					}
				}
			}
			if childrenFn == nil {
				return
			}
			// 获取 state
			var state *ui.OutlineState[any]
			if n.Var != nil {
				if stateName := n.Str("state"); stateName != "" {
					if v, ok := n.Var(stateName); ok {
						if s, ok := v.(*ui.OutlineState[any]); ok {
							state = s
						}
					}
				}
			}
			el := ui.Outline(c, state, roots, childrenFn, func(item any) {
				if n.Children != nil {
					n.WithScope(map[string]any{"item": item}, func() {
						n.Children()
					})
				}
			})
			n.Layout(el)
		},
	}
}

// outlineTableSpec 是大纲表格（ui.OutlineTable[any] 特化）。
// 用于显示树形结构数据的表格形式。
func outlineTableSpec() ext.Spec {
	return ext.Spec{
		Tag:         "outline-table",
		Constructor: "OutlineTable",
		Props: withLayout(
			ext.Prop{Name: "state", Type: ext.String},
			ext.Prop{Name: "roots", Type: ext.List},
			ext.Prop{Name: "children-fn", Type: ext.String},
		),
		Slots:     []string{"column-def", "cell"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			// 收集列定义
			var columns []ui.TableColumn
			for _, ch := range n.SlotChildren("column-def") {
				col := ui.TableColumn{
					Title: ch.Text,
				}
				if id, ok := ch.Props["id"].(string); ok {
					col.ID = id
				}
				if width, ok := ch.Props["width"].(float64); ok {
					col.Width = float32(width)
				}
				columns = append(columns, col)
			}
			if len(columns) == 0 {
				return
			}
			// 获取 roots 数据
			var roots []any
			if v := n.Prop("roots"); v != nil {
				if arr, ok := v.([]any); ok {
					roots = arr
				}
			}
			if len(roots) == 0 {
				return
			}
			// 获取 children 函数
			var childrenFn func(any) []any
			if fnName := n.Str("children-fn"); fnName != "" && n.Var != nil {
				if v, ok := n.Var(fnName); ok {
					if fn, ok := v.(func(any) []any); ok {
						childrenFn = fn
					}
				}
			}
			if childrenFn == nil {
				return
			}
			// 获取 state
			var state *ui.OutlineState[any]
			if n.Var != nil {
				if stateName := n.Str("state"); stateName != "" {
					if v, ok := n.Var(stateName); ok {
						if s, ok := v.(*ui.OutlineState[any]); ok {
							state = s
						}
					}
				}
			}
			el := ui.OutlineTable(c, state, columns, roots, childrenFn, func(item any, col int) {
				cellChildren := n.SlotChildren("cell")
				if len(cellChildren) > 0 && cellChildren[0].Render != nil {
					n.WithScope(map[string]any{"item": item, "col": col}, func() {
						cellChildren[0].Render()
					})
				}
			})
			n.Layout(el)
		},
	}
}

// toastSpec 是 Toast 通知组件。
// 通过 Context 方法显示通知，不是传统 UI 组件。
// 属性：message（消息）、type（类型：error/success/info/warning）、
// timeout（超时时间，毫秒）、action（操作按钮文字）、on-action（操作事件）。
func toastSpec() ext.Spec {
	return ext.Spec{
		Tag:         "toast",
		Constructor: "Toast",
		Props: withLayout(
			ext.Prop{Name: "message", Type: ext.String},
			ext.Prop{Name: "title", Type: ext.String},
			ext.Prop{Name: "description", Type: ext.String},
			ext.Prop{Name: "type", Type: ext.String},
			ext.Prop{Name: "timeout", Type: ext.Int},
			ext.Prop{Name: "action", Type: ext.String},
		),
		Events: []string{"action", "close"},
		Render: func(c *ui.Context, n *ext.Node) {
			message := n.Str("message")
			title := n.Str("title")
			if title == "" {
				title = message
			}
			if title == "" {
				return
			}
			toast := ui.Toast{
				ID:          title,
				Title:       title,
				Description: n.Str("description"),
				Type:        n.Str("type"),
				Action:      n.Str("action"),
			}
			if timeout := n.Int("timeout"); timeout > 0 {
				toast.Timeout = time.Duration(timeout) * time.Millisecond
			}
			if n.HasEvent("action") {
				toast.OnAction = func() {
					n.Emit("action")
				}
			}
			if n.HasEvent("close") {
				toast.OnClose = func() {
					n.Emit("close")
				}
			}
			c.AddToast(toast)
		},
	}
}

func listSpec() ext.Spec {
	return ext.Spec{
		Tag:         "list",
		Constructor: "List",
		Props: withLayout(
			ext.Prop{Name: "state", Type: ext.String},
			ext.Prop{Name: "count", Type: ext.Int},
			ext.Prop{Name: "selected", Type: ext.String},
			ext.Prop{Name: "keep-accent", Type: ext.Bool},
			ext.Prop{Name: "key", Type: ext.String},
			ext.Prop{Name: "label", Type: ext.String},
			ext.Prop{Name: "source", Type: ext.List},
		),
		Slots:     []string{"item", "empty"},
		Events:    []string{"submit", "change"},
		Container: true,
		Render: func(c *ui.Context, n *ext.Node) {
			var state *ui.ListState
			if n.ListState != nil {
				state = n.ListState(n.Str("state"))
			}
			count := n.Int("count")

			// Resolver 模式：从 source 属性获取数据源
			// C2 修复：使用 reflect 支持各种切片类型（[]string, []int 等）
			if count == 0 && n.Var != nil {
				if srcName := n.Str("source"); srcName != "" {
					if src, ok := n.Var(srcName); ok {
						rv := reflect.ValueOf(src)
						switch rv.Kind() {
						case reflect.Slice, reflect.Array:
							count = rv.Len()
						}
					}
				}
			}

			// ListState 配置须在构建前写入
			if state != nil {
				if n.Has("selected") && n.FieldPtr != nil {
					if p, ok := n.FieldPtr(n.Str("selected")).(*int); ok {
						state.Selected = p
					}
				}
				if n.Bool("keep-accent") {
					state.KeepAccent = true
				}
				if n.Has("key") && n.Var != nil {
					if v, ok := n.Var(n.Str("key")); ok {
						if fn, ok := v.(func(int) any); ok {
							state.Key = fn
						}
					}
				}
				if n.Has("label") && n.Var != nil {
					if v, ok := n.Var(n.Str("label")); ok {
						if fn, ok := v.(func(int) string); ok {
							state.Label = fn
						}
					}
				}
			}

			var el ui.Element
			item := n.Slot("item")
			if item != nil {
				el = ui.List(c, state, count, func(i int) {
					if n.WithScope != nil {
						n.WithScope(map[string]any{"i": i}, item)
					} else {
						item()
					}
				})
			} else {
				el = ui.List(c, state, count, func(int) {})
			}
			el = n.Layout(el)

			// 空态内容
			if count == 0 {
				if empty := n.Slot("empty"); empty != nil {
					el.Children(empty)
				}
			}

			if n.HasEvent("submit") {
				el.OnSubmit(func() { n.Emit("submit") })
			}
			if n.HasEvent("change") {
				el.OnChange(func() { n.Emit("change") })
			}
		},
	}
}
