// Command mygo-dsl-gen 扫描 mygo ui 包源码，自动生成 ext.Spec 声明代码。
//
// 用法：
//
//	go run ./cmd/mygo-dsl-gen -pkg github.com/egoist/mygo/ui -out generated_specs.go
//
// 约定规则：
//   - 构造函数：func Xxx(c *Context, ...) T → 组件标签 xxx（kebab-case）
//   - 属性方法：接收者 *T，返回 *T（链式），单值参数 → 属性
//   - 事件方法：On 前缀，参数为 func() → 事件
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/xuejike/mygo-dsl/internal/strutil"
)

// ComponentMeta 从 mygo 源码提取的组件元数据
type ComponentMeta struct {
	Name        string // 构造函数名（如 Button）
	Tag         string // kebab-case 标签（如 button）
	Props       []PropMeta
	Events      []string
	Constructor string // 构造函数名
	IsExisting  bool   // 手写 Spec 已覆盖（仅输出补充属性）
}

// PropMeta 属性元数据
type PropMeta struct {
	Name    string // kebab-case 属性名
	GoName  string // Go 方法名
	Type    string // 类型（string, bool, float64, int 等）
	ExtType string // ext.PropType（ext.String, ext.Bool 等）
}

// ModuleInfo go list -m -json 的输出
type ModuleInfo struct {
	Dir string `json:"Dir"`
}

// excluded 明确排除的构造函数
var excluded = map[string]bool{
	// 需要平台对象
	"NativeView": true, "WebView": true, "Video": true,
	"KeyCapture": true, "PointerArea": true, "Canvas": true,
	// Base 构造
	"ColumnBase": true, "RowBase": true, "ButtonBase": true,
	"SwitchBase": true, "TextInputBase": true, "CheckboxBase": true,
	"ToggleBase": true, "SliderBase": true, "AccordionBase": true,
	"CollapsibleBase": true, "ComboboxBase": true, "PopoverBase": true,
	"SegmentedBase": true, "TabsBase": true, "TextAreaBase": true,
	"TreeBase": true, "ContextMenuBase": true, "DialogBase": true,
	"MenuBase": true, "ToastBase": true, "ToastViewportBase": true,
	"TooltipBase": true, "CheckboxStateBase": true, "TextAreaBufferBase": true,
	"TextInputBufferBase": true,
	// 不适合声明式
	"Stack": true, "Overlay": true, "Themed": true,
	"BackButton": true, "ForwardButton": true, "SplitButton": true,
	"PrimarySplitButton": true, "CheckboxState": true, "RadioGroup": true,
	"TextBuffer": true, "TextBufferBase": true, "TextAreaBuffer": true,
	"TextInputBuffer": true,
	// Split 变体
	"SplitPercent": true, "SplitVertical": true, "SplitVerticalPercent": true,
	// 测试工具
	"NewRecorder": true, "NewTester": true, "NewTesterWith": true,
	"Render": true, "View": true,
	// 其他
	"AlertDialogWith": true, "Textf": true,
}

// existingTags 手写 Spec 已覆盖的标签（生成器跳过这些）
var existingTags = map[string]bool{
	// 布局
	"column": true, "row": true, "grid": true, "box": true,
	"scroll": true, "scroll-both": true, "scroll-horizontal": true,
	"spacer": true, "divider": true, "toolbar": true, "split": true,
	"form": true, "field": true, "fieldset": true,
	// 文本与媒体
	"text": true, "link": true, "editable-text": true, "rich-text": true,
	"icon": true, "image": true,
	// 控件
	"button": true, "primary-button": true, "switch": true, "tabs": true,
	"number-input": true,
	// 按钮与菜单
	"menu-button": true, "popover-menu-button": true,
	"menu-item": true, "menu-separator": true,
	// 浮层
	"popover": true, "modal": true, "alert-dialog": true,
	"anchor": true, "content": true,
	// 折叠与导航
	"accordion": true, "accordion-item": true, "collapsible": true,
	"breadcrumbs": true, "sidebar": true, "sidebar-item": true,
	"sidebar-section": true, "tree": true, "tree-item": true, "find-bar": true,
	// 数据
	"table": true, "grid-view": true, "column-def": true, "cell": true,
	// 指示
	"progress": true, "spinner": true, "meter": true, "badge": true, "avatar": true,
	// 数值
	"slider": true, "range-slider": true, "step-slider": true, "stepper": true, "rating": true,
	// 选择
	"checkbox": true, "checkbox-group": true, "toggle": true, "toggle-group": true,
	"segmented": true, "select": true, "combobox": true,
	// 输入
	"text-input": true, "text-area": true, "search-field": true,
	"autocomplete": true, "token-field": true, "decimal-input": true,
	"date-input": true, "time-input": true, "calendar": true,
	"color-picker": true, "color-well": true, "list": true,
	// 结构标签
	"item": true, "empty": true, "tab": true,
}

func main() {
	pkg := flag.String("pkg", "github.com/egoist/mygo/ui", "目标包路径")
	out := flag.String("out", "generated_specs.go", "输出文件")
	flag.Parse()

	// 定位模块
	dir, err := locateModule(*pkg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}

	// 扫描源码
	components, err := scanPackage(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "扫描失败: %v\n", err)
		os.Exit(1)
	}

	// 过滤：排除列表；手写 Spec 已覆盖的组件标记为 existing（仅输出补充属性）
	var filtered []ComponentMeta
	for _, c := range components {
		if excluded[c.Name] {
			continue
		}
		if existingTags[c.Tag] {
			c.IsExisting = true
			filtered = append(filtered, c) // 保留用于补充属性输出
			continue
		}
		filtered = append(filtered, c)
	}

	// 生成代码
	if err := generate(*out, filtered); err != nil {
		fmt.Fprintf(os.Stderr, "生成失败: %v\n", err)
		os.Exit(1)
	}

	newCount := 0
	suppCount := 0
	totalProps := 0
	for _, c := range filtered {
		if c.IsExisting {
			suppCount++
			totalProps += len(c.Props)
		} else {
			newCount++
		}
	}
	// P1-1 修复：准确输出统计信息
	fmt.Printf("生成 %d 个新组件，%d 个已有组件共 %d 个补充属性到 %s\n", newCount, suppCount, totalProps, *out)
}

// locateModule 通过 go list 定位模块目录
func locateModule(pkg string) (string, error) {
	// 提取模块路径（去掉 /ui 等子包）
	parts := strings.Split(pkg, "/")
	if len(parts) < 3 {
		return "", fmt.Errorf("无效的包路径: %s", pkg)
	}
	// 假设模块路径是前 3 部分（如 github.com/egoist/mygo）
	modPath := strings.Join(parts[:3], "/")

	cmd := exec.Command("go", "list", "-m", "-json", modPath)
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list 失败: %v（请先执行 go mod download）", err)
	}

	var info ModuleInfo
	if err := json.Unmarshal(output, &info); err != nil {
		return "", fmt.Errorf("解析 go list 输出失败: %v", err)
	}

	if info.Dir == "" {
		return "", fmt.Errorf("模块目录为空")
	}

	// 拼接子包路径
	subPath := strings.Join(parts[3:], "/")
	return filepath.Join(info.Dir, subPath), nil
}

// scanPackage 扫描 Go 包，提取组件元数据
func scanPackage(dir string) ([]ComponentMeta, error) {
	fset := token.NewFileSet()
	// P1-1 修复：过滤 _test.go 文件，避免扫描测试代码
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("解析包失败: %v", err)
	}

	// 收集所有类型和方法
	types := make(map[string]*ast.TypeSpec)
	methods := make(map[string][]*ast.FuncDecl)
	funcs := make(map[string]*ast.FuncDecl)

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				switch d := decl.(type) {
				case *ast.GenDecl:
					for _, spec := range d.Specs {
						if ts, ok := spec.(*ast.TypeSpec); ok {
							types[ts.Name.Name] = ts
						}
					}
				case *ast.FuncDecl:
					if d.Recv != nil {
						// 方法
						recvType := getReceiverType(d.Recv)
						if recvType != "" {
							methods[recvType] = append(methods[recvType], d)
						}
					} else {
						// 函数
						if d.Name.IsExported() {
							funcs[d.Name.Name] = d
						}
					}
				}
			}
		}
	}

	// 提取构造函数（func Xxx(c *Context, ...) T）
	var components []ComponentMeta
	// P1-1 修复：mygo 的所有方法挂在 Element 值接收者上，
	// 所以按返回类型（Element）查找方法，而非按构造函数名。
	elementMethods := methods["Element"]
	for name, fn := range funcs {
		if !isConstructor(fn) {
			continue
		}
		// P1-1 修复：允许有额外参数（含变参）的构造函数
		// 只跳过有非可选必需参数的（如 callback func()）
		if hasRequiredNonOptionalParams(fn) {
			continue
		}
		comp := ComponentMeta{
			Name:        name,
			Tag:         strutil.ToKebabCase(name),
			Constructor: name,
		}

		// P1-1 修复：从 Element 方法表查找属性和事件方法
		for _, m := range elementMethods {
			if isPropMethod(m, "Element") {
				comp.Props = append(comp.Props, extractProp(m))
			} else if isEventMethod(m) {
				comp.Events = append(comp.Events, extractEvent(m))
			}
		}

		// 排序属性和事件
		sort.Slice(comp.Props, func(i, j int) bool {
			return comp.Props[i].Name < comp.Props[j].Name
		})
		sort.Strings(comp.Events)

		components = append(components, comp)
	}

	// 按标签排序
	sort.Slice(components, func(i, j int) bool {
		return components[i].Tag < components[j].Tag
	})

	return components, nil
}

// getReceiverType 获取方法的接收者类型名
func getReceiverType(recv *ast.FieldList) string {
	if recv == nil || len(recv.List) == 0 {
		return ""
	}
	t := recv.List[0].Type
	switch tt := t.(type) {
	case *ast.StarExpr:
		if ident, ok := tt.X.(*ast.Ident); ok {
			return ident.Name
		}
	case *ast.Ident:
		return tt.Name
	}
	return ""
}

// isConstructor 判断是否为构造函数
// 约定：func Xxx(c *Context, ...) T 形式
func isConstructor(fn *ast.FuncDecl) bool {
	if fn.Type.Params == nil || len(fn.Type.Params.List) == 0 {
		return false
	}
	// 第一个参数必须是 c *Context
	first := fn.Type.Params.List[0]
	if len(first.Names) == 0 || first.Names[0].Name != "c" {
		return false
	}
	star, ok := first.Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	ident, ok := star.X.(*ast.Ident)
	if !ok || ident.Name != "Context" {
		return false
	}
	// 必须有返回值
	if fn.Type.Results == nil || len(fn.Type.Results.List) == 0 {
		return false
	}
	return true
}

// hasRequiredParams 判断构造函数是否有必需参数（除 *Context 外）
// 已废弃，使用 hasRequiredNonOptionalParams 代替
//
// Deprecated: 保留用于向后兼容
func hasRequiredParams(fn *ast.FuncDecl) bool {
	if fn.Type.Params == nil {
		return false
	}
	// 跳过第一个参数（*Context），检查其余参数
	for i := range fn.Type.Params.List {
		if i == 0 {
			continue // 跳过 *Context
		}
		// 有任何额外参数都视为必需
		return true
	}
	return false
}

// hasRequiredNonOptionalParams 判断构造函数是否有不可选的必需参数。
// P1-1 修复：只跳过有 func/callback 类型参数的构造函数，
// 允许 string/int/bool 等简单参数（如 Text(c, content)）。
func hasRequiredNonOptionalParams(fn *ast.FuncDecl) bool {
	if fn.Type.Params == nil {
		return false
	}
	// 跳过第一个参数（*Context），检查其余参数
	for i := range fn.Type.Params.List {
		if i == 0 {
			continue // 跳过 *Context
		}
		param := fn.Type.Params.List[i]
		// 跳过 func/callback 类型参数（需要手写 Spec）
		if _, isFunc := param.Type.(*ast.FuncType); isFunc {
			return true
		}
	}
	return false
}

// isPropMethod 判断是否为属性方法
// A3 修复：支持 mygo 真实 API 形状（Element 值接收者，返回 Element）
// 约定：接收者为 Element 或 *T，返回 Element 或 *T（链式），单值参数，参数非 func/slice/interface/map
func isPropMethod(m *ast.FuncDecl, typeName string) bool {
	// 方法名以 On 开头的是事件
	if strings.HasPrefix(m.Name.Name, "On") {
		return false
	}
	// 必须有返回值
	if m.Type.Results == nil || len(m.Type.Results.List) == 0 {
		return false
	}
	// A3 修复：返回值可以是 Element 或 *T（链式）
	retType := m.Type.Results.List[0].Type
	isElementReturn := false

	// 检查是否返回 Element
	if ident, ok := retType.(*ast.Ident); ok && ident.Name == "Element" {
		isElementReturn = true
	}
	// 检查是否返回 *T
	if retStar, ok := retType.(*ast.StarExpr); ok {
		if retIdent, ok := retStar.X.(*ast.Ident); ok && retIdent.Name == typeName {
			isElementReturn = true
		}
	}
	if !isElementReturn {
		return false
	}
	// 必须有且仅有一个参数
	if m.Type.Params == nil || len(m.Type.Params.List) != 1 {
		return false
	}
	param := m.Type.Params.List[0]
	// 排除 func/slice/interface/map 参数
	switch param.Type.(type) {
	case *ast.FuncType, *ast.ArrayType, *ast.InterfaceType, *ast.MapType:
		return false
	}
	return true
}

// isEventMethod 判断是否为事件方法
// 约定：On 前缀，参数为 func()
func isEventMethod(m *ast.FuncDecl) bool {
	if !strings.HasPrefix(m.Name.Name, "On") {
		return false
	}
	if m.Type.Params == nil || len(m.Type.Params.List) != 1 {
		return false
	}
	_, ok := m.Type.Params.List[0].Type.(*ast.FuncType)
	return ok
}

// extractProp 提取属性元数据
func extractProp(m *ast.FuncDecl) PropMeta {
	name := m.Name.Name
	kebab := strutil.ToKebabCase(name)
	goType := getParamType(m.Type.Params.List[0])
	extType := goTypeToExtType(goType)
	return PropMeta{
		Name:    kebab,
		GoName:  name,
		Type:    goType,
		ExtType: extType,
	}
}

// extractEvent 提取事件名
func extractEvent(m *ast.FuncDecl) string {
	name := m.Name.Name[2:] // 去掉 On 前缀
	return strutil.ToKebabCase(name)
}

// getParamType 获取参数类型的字符串表示
func getParamType(field *ast.Field) string {
	switch t := field.Type.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		if x, ok := t.X.(*ast.Ident); ok {
			return x.Name + "." + t.Sel.Name
		}
	case *ast.StarExpr:
		if ident, ok := t.X.(*ast.Ident); ok {
			return "*" + ident.Name
		}
	case *ast.ArrayType:
		return "[]" + getParamType(&ast.Field{Type: t.Elt})
	}
	return "any"
}

// goTypeToExtType 将 Go 类型映射为 ext.PropType
func goTypeToExtType(goType string) string {
	switch goType {
	case "string":
		return "ext.String"
	case "bool":
		return "ext.Bool"
	case "int", "int8", "int16", "int32", "int64",
		"uint", "uint8", "uint16", "uint32", "uint64":
		return "ext.Int"
	case "float32", "float64":
		return "ext.Float"
	case "ui.Color":
		return "ext.Color"
	case "[]string":
		return "ext.Strings"
	default:
		return "ext.Any"
	}
}

// generate 生成代码文件
func generate(outPath string, components []ComponentMeta) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()

	// 创建带函数的模板
	tmpl := template.Must(template.New("code").Funcs(template.FuncMap{
		"getter": func(t string) string {
			switch t {
			case "string":
				return "Str"
			case "bool":
				return "Bool"
			case "int", "int8", "int16", "int32", "int64":
				return "Int"
			case "float32", "float64":
				return "Float"
			default:
				return "Prop"
			}
		},
		"pascal": func(s string) string {
			if s == "" {
				return s
			}
			runes := []rune(s)
			if runes[0] >= 'a' && runes[0] <= 'z' {
				runes[0] -= 'a' - 'A'
			}
			return string(runes)
		},
	}).Parse(codeTemplateStr))

	return tmpl.Execute(f, components)
}

var codeTemplateStr = `// Code generated by mygo-dsl-gen; DO NOT EDIT.

// Package mygoui 包含自动生成的组件 Spec 声明。
// 这些声明覆盖 mygo ui 包中手写 Spec 未包含的组件。
package mygoui

// A3 修复：始终包含 import，避免产物无法编译
import (
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
)

{{- $newComps := false }}
{{- range . }}{{- if not .IsExisting }}{{ $newComps = true }}{{ end }}{{ end }}
{{- if $newComps }}

func init() {
{{- range .}}
{{- if not .IsExisting }}
	// {{.Name}} 组件
	// G3 修复：统一错误策略，Define 失败时 panic（与 components.go init 一致）
	if err := ext.Define("", {{.Name}}GenSpec()); err != nil {
		panic(err)
	}
{{- end }}
{{- end}}
}

{{range .}}
{{- if not .IsExisting }}
// {{.Name}}GenSpec 返回 {{.Tag}} 组件的 Spec（自动生成）。
func {{.Name}}GenSpec() ext.Spec {
	return ext.Spec{
		Tag:         "{{.Tag}}",
		Constructor: "{{.Constructor}}",
		Props: []ext.Prop{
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
			{{- range .Props}}
			{Name: "{{.Name}}", Type: {{.ExtType}}},
			{{- end}}
		},
		Events: []string{
			{{- range .Events}}
			"{{.}}",
			{{- end}}
		},
		Render: func(c *ui.Context, n *ext.Node) {
			el := ui.{{.Constructor}}(c)
			el = n.Layout(el)
			{{- range .Props}}
			if n.Has("{{.Name}}") {
				el = el.{{.GoName}}(n.{{getter .Type}}("{{.Name}}"))
			}
			{{- end}}
			{{- range .Events}}
			if n.HasEvent("{{.}}") {
				el = el.On{{pascal .}}(func() { n.Emit("{{.}}") })
			}
			{{- end}}
		},
	}
}
{{- end }}
{{end}}
{{- end }}

// SupplementProps 返回手写 Spec 已覆盖组件的补充属性（由 mygo 升级新增）。
// 返回 map[tag][]Prop，供 schema 合并到组件属性表。
var SupplementProps = map[string][]ext.Prop{
{{- range .}}
{{- if .IsExisting }}
{{- if .Props }}
	"{{.Tag}}": {
		{{- range .Props}}
		{Name: "{{.Name}}", Type: {{.ExtType}}},
		{{- end}}
	},
{{- end }}
{{- end }}
{{- end }}
}

// 当前没有需要自动生成的新组件（手写 Spec 已覆盖全部）。
// 当 mygo 升级新增组件时，运行 go generate 重新生成。
`
