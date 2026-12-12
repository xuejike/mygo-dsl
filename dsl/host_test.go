package dsl

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/schema"
)

// --- toInt ---

func TestToInt(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		want   int
		wantOk bool
	}{
		// int 系列
		{name: "int", input: int(42), want: 42, wantOk: true},
		{name: "int 负数", input: int(-10), want: -10, wantOk: true},
		{name: "int8", input: int8(8), want: 8, wantOk: true},
		{name: "int16", input: int16(16), want: 16, wantOk: true},
		{name: "int32", input: int32(32), want: 32, wantOk: true},
		{name: "int64", input: int64(64), want: 64, wantOk: true},

		// uint 系列
		{name: "uint", input: uint(5), want: 5, wantOk: true},
		{name: "uint8", input: uint8(8), want: 8, wantOk: true},
		{name: "uint16", input: uint16(16), want: 16, wantOk: true},
		{name: "uint32", input: uint32(32), want: 32, wantOk: true},
		{name: "uint64", input: uint64(64), want: 64, wantOk: true},

		// 浮点
		{name: "float64 整数", input: float64(42), want: 42, wantOk: true},
		{name: "float64 非整数", input: float64(3.14), want: 3, wantOk: true},
		{name: "float32", input: float32(2.5), want: 2, wantOk: true},

		// 不支持的类型
		{name: "字符串", input: "42", want: 0, wantOk: false},
		{name: "nil", input: nil, want: 0, wantOk: false},
		{name: "bool", input: true, want: 0, wantOk: false},
		{name: "切片", input: []int{1}, want: 0, wantOk: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := toInt(tt.input)
			if ok != tt.wantOk {
				t.Errorf("toInt(%v) ok = %v, 期望 %v", tt.input, ok, tt.wantOk)
				return
			}
			if ok && got != tt.want {
				t.Errorf("toInt(%v) = %d, 期望 %d", tt.input, got, tt.want)
			}
		})
	}
}

// --- goTypeToSchemaType ---

func TestGoTypeToSchemaType(t *testing.T) {
	type testCase struct {
		name string
		typ  reflect.Type
		want schema.PropType
	}

	tests := []testCase{
		// 基础类型
		{name: "string", typ: reflect.TypeOf(""), want: schema.TypeString},
		{name: "int", typ: reflect.TypeOf(int(0)), want: schema.TypeInt},
		{name: "int8", typ: reflect.TypeOf(int8(0)), want: schema.TypeInt},
		{name: "int16", typ: reflect.TypeOf(int16(0)), want: schema.TypeInt},
		{name: "int32", typ: reflect.TypeOf(int32(0)), want: schema.TypeInt},
		{name: "int64", typ: reflect.TypeOf(int64(0)), want: schema.TypeInt},
		{name: "uint", typ: reflect.TypeOf(uint(0)), want: schema.TypeInt},
		{name: "uint8", typ: reflect.TypeOf(uint8(0)), want: schema.TypeInt},
		{name: "uint16", typ: reflect.TypeOf(uint16(0)), want: schema.TypeInt},
		{name: "uint32", typ: reflect.TypeOf(uint32(0)), want: schema.TypeInt},
		{name: "uint64", typ: reflect.TypeOf(uint64(0)), want: schema.TypeInt},
		{name: "float32", typ: reflect.TypeOf(float32(0)), want: schema.TypeFloat},
		{name: "float64", typ: reflect.TypeOf(float64(0)), want: schema.TypeFloat},
		{name: "bool", typ: reflect.TypeOf(false), want: schema.TypeBool},

		// 复合类型
		{name: "[]string", typ: reflect.TypeOf([]string{}), want: schema.TypeStrings},
		{name: "[]float64", typ: reflect.TypeOf([]float64{}), want: schema.TypeFloatList},
		{name: "[]float32", typ: reflect.TypeOf([]float32{}), want: schema.TypeFloatList},
		{name: "[]int", typ: reflect.TypeOf([]int{}), want: schema.TypeList},
		{name: "map", typ: reflect.TypeOf(map[string]any{}), want: schema.TypeAny},
		{name: "interface", typ: reflect.TypeOf((*any)(nil)).Elem(), want: schema.TypeAny},

		// 特殊类型
		{name: "ui.Color", typ: reflect.TypeOf(ui.Color{}), want: schema.TypeColor},

		// 指针
		{name: "*string", typ: reflect.TypeOf((*string)(nil)), want: schema.TypeString},
		{name: "*int", typ: reflect.TypeOf((*int)(nil)), want: schema.TypeInt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := goTypeToSchemaType(tt.typ)
			if got != tt.want {
				t.Errorf("goTypeToSchemaType(%s) = %v, 期望 %v", tt.name, got, tt.want)
			}
		})
	}
}

// --- NewHost ---

func TestNewHost(t *testing.T) {
	h := NewHost()
	if h == nil {
		t.Fatal("NewHost 返回 nil")
	}
	if h.themes == nil {
		t.Error("themes 不应为 nil")
	}
	if h.icons == nil {
		t.Error("icons 不应为 nil")
	}
	if h.images == nil {
		t.Error("images 不应为 nil")
	}
	if h.vars == nil {
		t.Error("vars 不应为 nil")
	}
	if h.actions == nil {
		t.Error("actions 不应为 nil")
	}
	if h.functions == nil {
		t.Error("functions 不应为 nil")
	}
}

// --- Host.Bind ---

func TestHostBind(t *testing.T) {
	h := NewHost()
	val := "hello"
	if err := h.Bind("name", &val); err != nil {
		t.Fatalf("Bind 失败: %v", err)
	}
	// 重复绑定
	if err := h.Bind("name", &val); err == nil {
		t.Error("重复 Bind 应报错")
	}
}

// --- Host.Action ---

func TestHostAction(t *testing.T) {
	h := NewHost()
	fn := func(args []any) error { return nil }
	if err := h.Action("save", fn); err != nil {
		t.Fatalf("Action 失败: %v", err)
	}
	// 重复注册
	if err := h.Action("save", fn); err == nil {
		t.Error("重复 Action 应报错")
	}
}

// --- Host.Func ---

func TestHostFunc(t *testing.T) {
	h := NewHost()
	fn := func(args []any) (any, error) { return nil, nil }
	if err := h.Func("calc", fn); err != nil {
		t.Fatalf("Func 失败: %v", err)
	}
	// 重复注册
	if err := h.Func("calc", fn); err == nil {
		t.Error("重复 Func 应报错")
	}
}

// --- Host.Theme ---

func TestHostTheme(t *testing.T) {
	h := NewHost()
	fn := func(c *ui.Context) {}
	h.Theme("dark", fn)
	// 验证主题已注册（通过 themeSnapshot）
	snap := themeSnapshot(h)
	if _, ok := snap["dark"]; !ok {
		t.Error("主题 dark 应已注册")
	}
}

// --- Host.Icon ---

func TestHostIcon(t *testing.T) {
	h := NewHost()
	h.Icon("test-icon", "svg-data")
	h.mu.RLock()
	defer h.mu.RUnlock()
	if _, ok := h.icons["test-icon"]; !ok {
		t.Error("图标 test-icon 应已注册")
	}
}

// --- Host.Image ---

func TestHostImage(t *testing.T) {
	h := NewHost()
	h.Image("bg", "bitmap-data")
	h.mu.RLock()
	defer h.mu.RUnlock()
	if _, ok := h.images["bg"]; !ok {
		t.Error("位图 bg 应已注册")
	}
}

// --- Host.RegisterBuiltinFunctions ---

func TestHostRegisterBuiltinFunctions(t *testing.T) {
	h := NewHost()
	h.RegisterBuiltinFunctions()

	h.mu.RLock()
	defer h.mu.RUnlock()

	// range 函数
	rangeFn, ok := h.functions["range"]
	if !ok {
		t.Fatal("range 函数未注册")
	}
	result, err := rangeFn([]any{3})
	if err != nil {
		t.Fatalf("range(3) 报错: %v", err)
	}
	arr, ok := result.([]int)
	if !ok || len(arr) != 3 {
		t.Errorf("range(3) = %v, 期望 [0,1,2]", result)
	}

	// range 负数
	result, err = rangeFn([]any{-1})
	if err != nil {
		t.Fatalf("range(-1) 报错: %v", err)
	}
	arr, _ = result.([]int)
	if len(arr) != 0 {
		t.Errorf("range(-1) 应为空, 得到 %v", arr)
	}

	// len 函数
	lenFn, ok := h.functions["len"]
	if !ok {
		t.Fatal("len 函数未注册")
	}
	l, err := lenFn([]any{[]int{1, 2, 3}})
	if err != nil {
		t.Fatalf("len 报错: %v", err)
	}
	if l != 3 {
		t.Errorf("len([1,2,3]) = %v, 期望 3", l)
	}

	// len 字符串
	l, err = lenFn([]any{"hello"})
	if err != nil {
		t.Fatalf("len 报错: %v", err)
	}
	if l != 5 {
		t.Errorf("len(hello) = %v, 期望 5", l)
	}

	// len 不支持类型
	_, err = lenFn([]any{42})
	if err == nil {
		t.Error("len(42) 应报错")
	}
}

// --- Host.Translate ---

func TestHostTranslate(t *testing.T) {
	h := NewHost()
	h.Translate(func(key string, args ...any) string {
		if len(args) > 0 {
			return key + ":" + args[0].(string)
		}
		return key
	})

	h.mu.RLock()
	defer h.mu.RUnlock()

	tFn, ok := h.functions["t"]
	if !ok {
		t.Fatal("t 函数未注册")
	}

	// 简单翻译
	result, err := tFn([]any{"hello"})
	if err != nil {
		t.Fatalf("t 报错: %v", err)
	}
	if result != "hello" {
		t.Errorf("t(hello) = %v, 期望 hello", result)
	}

	// 带参数翻译
	result, err = tFn([]any{"greet", "world"})
	if err != nil {
		t.Fatalf("t 报错: %v", err)
	}
	if result != "greet:world" {
		t.Errorf("t(greet, world) = %v, 期望 greet:world", result)
	}

	// 空参数
	result, err = tFn([]any{})
	if err != nil {
		t.Fatalf("t 报错: %v", err)
	}
	if result != "" {
		t.Errorf("t() = %v, 期望空串", result)
	}
}

// --- Host.Components (废弃) ---

func TestHostComponentsDeprecated(t *testing.T) {
	h := NewHost()
	// Components 是空操作，不应 panic
	h.Components("something")
}

// --- 全局 Register / TryRegister ---

func TestTryRegisterBasic(t *testing.T) {
	// 使用唯一名字避免影响其他测试
	type testCompBasic struct {
		Title string
	}

	err := TryRegister(&testCompBasic{})
	if err != nil {
		t.Fatalf("TryRegister 失败: %v", err)
	}
}

func TestTryRegisterDuplicate(t *testing.T) {
	type testCompDup struct {
		Name string
	}

	err := TryRegister(&testCompDup{})
	if err != nil {
		t.Fatalf("首次 TryRegister 失败: %v", err)
	}

	// 重复注册应报错
	err = TryRegister(&testCompDup{})
	if err == nil {
		t.Error("重复 TryRegister 应报错")
	}
}

func TestTryRegisterWithAlias(t *testing.T) {
	type testCompAlias struct {
		Value int
	}

	err := TryRegister(&testCompAlias{}, As("my-custom-alias"))
	if err != nil {
		t.Fatalf("TryRegister with alias 失败: %v", err)
	}
}

func TestRegisterPanics(t *testing.T) {
	type testCompPanic struct {
		X int
	}

	// 首次注册成功
	Register(&testCompPanic{})

	// 重复注册应 panic
	defer func() {
		if r := recover(); r == nil {
			t.Error("Register 重复注册应 panic")
		}
	}()
	Register(&testCompPanic{})
}

// --- RegisterFunc (废弃) ---

func TestRegisterFuncDeprecated(t *testing.T) {
	// RegisterFunc 是空操作，不应 panic
	RegisterFunc("test-func", func() {})
}

// --- ListComponents ---

func TestListComponents(t *testing.T) {
	comps := ListComponents()
	if len(comps) == 0 {
		t.Error("ListComponents 应返回至少一个内置组件")
	}

	// 检查是否有 text 组件
	found := false
	for _, c := range comps {
		if c.Tag == "text" {
			found = true
			break
		}
	}
	if !found {
		t.Error("ListComponents 应包含 text 组件")
	}
}

func TestListComponentsSorted(t *testing.T) {
	comps := ListComponents()
	// 验证按标签升序
	for i := 1; i < len(comps); i++ {
		if comps[i].Tag < comps[i-1].Tag {
			t.Errorf("ListComponents 未按升序排列: %q 在 %q 之后", comps[i].Tag, comps[i-1].Tag)
		}
	}
}
