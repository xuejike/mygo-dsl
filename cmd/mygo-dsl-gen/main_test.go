package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"testing"

	"github.com/xuejike/mygo-dsl/internal/strutil"
)

// parseTestCode 解析测试用 Go 源码
func parseTestCode(t *testing.T, src string) map[string]*ast.FuncDecl {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "test.go", src, 0)
	if err != nil {
		t.Fatalf("解析测试代码失败: %v", err)
	}
	funcs := make(map[string]*ast.FuncDecl)
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok {
			funcs[fd.Name.Name] = fd
		}
	}
	return funcs
}

func TestIsConstructor(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{
			name: "标准构造函数",
			code: `package ui
func Button(c *Context) *Button {}`,
			want: true,
		},
		{
			name: "带额外参数的构造函数",
			code: `package ui
func Text(c *Context, label string) *Text {}`,
			want: true,
		},
		{
			name: "非构造函数（无 Context 参数）",
			code: `package ui
func Helper() *Button {}`,
			want: false,
		},
		{
			name: "非构造函数（参数名不是 c）",
			code: `package ui
func Button(ctx *Context) *Button {}`,
			want: false,
		},
		{
			name: "无返回值的函数",
			code: `package ui
func DoSomething(c *Context) {}`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			funcs := parseTestCode(t, tt.code)
			for _, fn := range funcs {
				got := isConstructor(fn)
				if got != tt.want {
					t.Errorf("isConstructor(%s) = %v, want %v", fn.Name.Name, got, tt.want)
				}
			}
		})
	}
}

func TestIsPropMethod(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		typeName string
		want     bool
	}{
		{
			name: "链式属性方法（bool）",
			code: `package ui
func (b *Button) Disabled(v bool) *Button { return b }`,
			typeName: "Button",
			want:     true,
		},
		{
			name: "链式属性方法（string）",
			code: `package ui
func (b *Button) Label(v string) *Button { return b }`,
			typeName: "Button",
			want:     true,
		},
		{
			name: "排除 func 参数（Children 方法）",
			code: `package ui
func (c *Column) Children(fn func()) *Column { return c }`,
			typeName: "Column",
			want:     false,
		},
		{
			name: "排除 slice 参数",
			code: `package ui
func (c *Column) Items(v []string) *Column { return c }`,
			typeName: "Column",
			want:     false,
		},
		{
			name: "排除 interface 参数",
			code: `package ui
func (c *Column) Data(v interface{}) *Column { return c }`,
			typeName: "Column",
			want:     false,
		},
		{
			name: "排除 map 参数",
			code: `package ui
func (c *Column) Meta(v map[string]string) *Column { return c }`,
			typeName: "Column",
			want:     false,
		},
		{
			name: "On 前缀方法不是属性",
			code: `package ui
func (b *Button) OnClick(fn func()) *Button { return b }`,
			typeName: "Button",
			want:     false,
		},
		{
			name: "返回值不是 *T（非链式）",
			code: `package ui
func (b *Button) Value() bool { return false }`,
			typeName: "Button",
			want:     false,
		},
		{
			name: "无参数方法",
			code: `package ui
func (b *Button) Reset() *Button { return b }`,
			typeName: "Button",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			funcs := parseTestCode(t, tt.code)
			for _, fn := range funcs {
				got := isPropMethod(fn, tt.typeName)
				if got != tt.want {
					t.Errorf("isPropMethod(%s, %s) = %v, want %v",
						fn.Name.Name, tt.typeName, got, tt.want)
				}
			}
		})
	}
}

func TestIsEventMethod(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{
			name: "标准事件方法",
			code: `package ui
func (b *Button) OnClick(fn func()) *Button { return b }`,
			want: true,
		},
		{
			name: "OnChange 事件",
			code: `package ui
func (t *TextInput) OnChange(fn func()) *TextInput { return t }`,
			want: true,
		},
		{
			name: "非 On 前缀不是事件",
			code: `package ui
func (b *Button) Click(fn func()) *Button { return b }`,
			want: false,
		},
		{
			name: "参数不是 func 不是事件",
			code: `package ui
func (b *Button) OnData(v string) *Button { return b }`,
			want: false,
		},
		{
			name: "无参数不是事件",
			code: `package ui
func (b *Button) OnClick() *Button { return b }`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			funcs := parseTestCode(t, tt.code)
			for _, fn := range funcs {
				got := isEventMethod(fn)
				if got != tt.want {
					t.Errorf("isEventMethod(%s) = %v, want %v", fn.Name.Name, got, tt.want)
				}
			}
		})
	}
}

func TestExcludedList(t *testing.T) {
	// 验证排除列表包含预期的构造函数
	mustExclude := []string{
		"NativeView", "WebView", "Video", // 平台对象
		"ColumnBase", "RowBase", "ButtonBase", // Base 构造
		"Stack", "Overlay", "Themed", // 不适合声明式
		"BackButton", "ForwardButton", // 导航按钮
		"NewRecorder", "NewTester", // 测试工具
	}
	for _, name := range mustExclude {
		if !excluded[name] {
			t.Errorf("excluded 列表应包含 %q", name)
		}
	}
}

func TestExistingTagsCovered(t *testing.T) {
	// 验证手写 Spec 已覆盖的关键标签
	mustCover := []string{
		"button", "column", "row", "text", "icon",
		"switch", "tabs", "table", "modal", "popover",
	}
	for _, tag := range mustCover {
		if !existingTags[tag] {
			t.Errorf("existingTags 应包含 %q", tag)
		}
	}
}

func TestToKebabCase(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Button", "button"},
		{"PrimaryButton", "primary-button"},
		{"NumberInput", "number-input"},
		{"AlertDialog", "alert-dialog"},
		{"HTML", "html"},                       // P2 修复：缩写词不再逐字母加杠
		{"URLParser", "url-parser"},            // P2 修复：缩写+单词
		{"XMLHttpRequest", "xml-http-request"}, // P2 修复：多缩写
		{"text", "text"},
		{"", ""},
	}
	for _, tt := range tests {
		got := strutil.ToKebabCase(tt.input)
		if got != tt.want {
			t.Errorf("ToKebabCase(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestGoTypeToExtType(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"string", "ext.String"},
		{"bool", "ext.Bool"},
		{"int", "ext.Int"},
		{"float32", "ext.Float"},
		{"float64", "ext.Float"},
		{"ui.Color", "ext.Color"},
		{"[]string", "ext.Strings"},
		{"SomeStruct", "ext.Any"},
	}
	for _, tt := range tests {
		got := goTypeToExtType(tt.input)
		if got != tt.want {
			t.Errorf("goTypeToExtType(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestExtractProp(t *testing.T) {
	src := `package ui
func (b *Button) Disabled(v bool) *Button { return b }`
	funcs := parseTestCode(t, src)
	for _, fn := range funcs {
		prop := extractProp(fn)
		if prop.Name != "disabled" {
			t.Errorf("extractProp: name = %q, want %q", prop.Name, "disabled")
		}
		if prop.GoName != "Disabled" {
			t.Errorf("extractProp: GoName = %q, want %q", prop.GoName, "Disabled")
		}
		if prop.Type != "bool" {
			t.Errorf("extractProp: Type = %q, want %q", prop.Type, "bool")
		}
		if prop.ExtType != "ext.Bool" {
			t.Errorf("extractProp: ExtType = %q, want %q", prop.ExtType, "ext.Bool")
		}
	}
}

func TestExtractEvent(t *testing.T) {
	src := `package ui
func (b *Button) OnClick(fn func()) *Button { return b }`
	funcs := parseTestCode(t, src)
	for _, fn := range funcs {
		event := extractEvent(fn)
		if event != "click" {
			t.Errorf("extractEvent: got %q, want %q", event, "click")
		}
	}
}

func TestHasRequiredParams(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{
			name: "只有 Context 参数",
			code: `package ui
func Button(c *Context) *Button {}`,
			want: false,
		},
		{
			name: "有额外必需参数",
			code: `package ui
func Text(c *Context, label string) *Text {}`,
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			funcs := parseTestCode(t, tt.code)
			for _, fn := range funcs {
				got := hasRequiredParams(fn)
				if got != tt.want {
					t.Errorf("hasRequiredParams(%s) = %v, want %v", fn.Name.Name, got, tt.want)
				}
			}
		})
	}
}

func TestGetReceiverType(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{
			name: "指针接收者",
			code: `package ui
func (b *Button) Method() {}`,
			want: "Button",
		},
		{
			name: "值接收者",
			code: `package ui
func (e Element) Method() {}`,
			want: "Element",
		},
		{
			name: "无接收者（函数）",
			code: `package ui
func Helper() {}`,
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "test.go", tt.code, 0)
			if err != nil {
				t.Fatalf("解析失败: %v", err)
			}
			for _, decl := range f.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok {
					got := getReceiverType(fd.Recv)
					if got != tt.want {
						t.Errorf("getReceiverType() = %q, want %q", got, tt.want)
					}
				}
			}
		})
	}
}

func TestHasRequiredNonOptionalParams(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{
			name: "只有 Context 参数",
			code: `package ui
func Button(c *Context) *Button {}`,
			want: false,
		},
		{
			name: "有 func 参数（应跳过）",
			code: `package ui
func Column(c *Context, children func()) *Column {}`,
			want: true,
		},
		{
			name: "有 string 参数",
			code: `package ui
func Text(c *Context, label string) *Text {}`,
			want: false,
		},
		{
			name: "有多个简单参数",
			code: `package ui
func Input(c *Context, placeholder string, value int) *Input {}`,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			funcs := parseTestCode(t, tt.code)
			for _, fn := range funcs {
				got := hasRequiredNonOptionalParams(fn)
				if got != tt.want {
					t.Errorf("hasRequiredNonOptionalParams(%s) = %v, want %v", fn.Name.Name, got, tt.want)
				}
			}
		})
	}
}

func TestGetParamType(t *testing.T) {
	tests := []struct {
		name string
		code string
		want string
	}{
		{
			name: "简单类型",
			code: `package ui
func (b *Button) Method(v string) *Button {}`,
			want: "string",
		},
		{
			name: "指针类型",
			code: `package ui
func (b *Button) Method(v *Element) *Button {}`,
			want: "*Element",
		},
		{
			name: "数组类型",
			code: `package ui
func (b *Button) Method(v []string) *Button {}`,
			want: "[]string",
		},
		{
			name: "选择器类型",
			code: `package ui
func (b *Button) Method(v ui.Color) *Button {}`,
			want: "ui.Color",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "test.go", tt.code, 0)
			if err != nil {
				t.Fatalf("解析失败: %v", err)
			}
			for _, decl := range f.Decls {
				if fd, ok := decl.(*ast.FuncDecl); ok {
					if fd.Type.Params != nil && len(fd.Type.Params.List) > 0 {
						got := getParamType(fd.Type.Params.List[0])
						if got != tt.want {
							t.Errorf("getParamType() = %q, want %q", got, tt.want)
						}
					}
				}
			}
		})
	}
}

func TestGenerate(t *testing.T) {
	// 创建临时目录
	tmpDir := t.TempDir()
	outPath := tmpDir + "/test_output.go"

	// 准备测试数据
	components := []ComponentMeta{
		{
			Name:        "Button",
			Tag:         "button",
			Constructor: "Button",
			Props: []PropMeta{
				{Name: "disabled", GoName: "Disabled", Type: "bool", ExtType: "ext.Bool"},
			},
			Events: []string{"click"},
		},
	}

	// 调用 generate
	err := generate(outPath, components)
	if err != nil {
		t.Fatalf("generate 失败: %v", err)
	}

	// 验证文件已创建
	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Error("输出文件未创建")
	}
}
