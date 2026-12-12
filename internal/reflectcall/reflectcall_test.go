package reflectcall

import (
	"reflect"
	"testing"
)

type target struct{}

func (target) Int(n int) int              { return n }
func (target) U8(n uint8) uint8           { return n }
func (target) Str(s string) string        { return s }
func (target) Fail() error                { return nil }
func (target) Var(p string, r ...int) int { return len(r) }

func call(t *testing.T, name string, args ...any) (any, error) {
	t.Helper()
	return Call(name, reflect.ValueOf(target{}).MethodByName(name), args)
}

func TestCallNarrowing(t *testing.T) {
	if v, err := call(t, "Int", float64(3)); err != nil || v != 3 {
		t.Fatalf("float64→int: %v %v", v, err)
	}
	if _, err := call(t, "Int", 1.5); err == nil {
		t.Fatal("小数不应静默截断为 int")
	}
	if _, err := call(t, "U8", float64(300)); err == nil {
		t.Fatal("超出 uint8 范围应报错")
	}
}

func TestCallTypeMismatchNoPanic(t *testing.T) {
	if _, err := call(t, "Int", "abc"); err == nil {
		t.Fatal("string→int 应返回错误而非 panic")
	}
	if _, err := call(t, "Str", 65); err == nil {
		t.Fatal("int→string 不应做 rune 转换")
	}
	if _, err := call(t, "Int"); err == nil {
		t.Fatal("参数个数不足应报错")
	}
}

func TestCallVariadic(t *testing.T) {
	if v, err := call(t, "Var", "a", float64(1), float64(2)); err != nil || v != 2 {
		t.Fatalf("变参: %v %v", v, err)
	}
}

// --- isInt ---

func TestIsInt(t *testing.T) {
	tests := []struct {
		kind reflect.Kind
		want bool
	}{
		// 有符号整数
		{reflect.Int, true},
		{reflect.Int8, true},
		{reflect.Int16, true},
		{reflect.Int32, true},
		{reflect.Int64, true},
		// 无符号整数
		{reflect.Uint, true},
		{reflect.Uint8, true},
		{reflect.Uint16, true},
		{reflect.Uint32, true},
		{reflect.Uint64, true},
		// 浮点数
		{reflect.Float32, false},
		{reflect.Float64, false},
		// 其他类型
		{reflect.String, false},
		{reflect.Bool, false},
		{reflect.Slice, false},
		{reflect.Map, false},
		{reflect.Ptr, false},
		{reflect.Struct, false},
	}

	for _, tt := range tests {
		t.Run(tt.kind.String(), func(t *testing.T) {
			if got := isInt(tt.kind); got != tt.want {
				t.Errorf("isInt(%v) = %v, 期望 %v", tt.kind, got, tt.want)
			}
		})
	}
}

// --- isNumber ---

func TestIsNumber(t *testing.T) {
	tests := []struct {
		kind reflect.Kind
		want bool
	}{
		// 整数
		{reflect.Int, true},
		{reflect.Int64, true},
		{reflect.Uint, true},
		{reflect.Uint64, true},
		// 浮点数
		{reflect.Float32, true},
		{reflect.Float64, true},
		// 非数值
		{reflect.String, false},
		{reflect.Bool, false},
		{reflect.Slice, false},
	}

	for _, tt := range tests {
		t.Run(tt.kind.String(), func(t *testing.T) {
			if got := isNumber(tt.kind); got != tt.want {
				t.Errorf("isNumber(%v) = %v, 期望 %v", tt.kind, got, tt.want)
			}
		})
	}
}

// --- toFloat ---

func TestToFloat(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  float64
	}{
		// 有符号整数
		{"int 正数", int(42), 42.0},
		{"int 负数", int(-10), -10.0},
		{"int8", int8(8), 8.0},
		{"int16", int16(16), 16.0},
		{"int32", int32(32), 32.0},
		{"int64", int64(64), 64.0},
		// 无符号整数
		{"uint", uint(5), 5.0},
		{"uint8", uint8(8), 8.0},
		{"uint16", uint16(16), 16.0},
		{"uint32", uint32(32), 32.0},
		{"uint64", uint64(64), 64.0},
		// 浮点数
		{"float32", float32(3.14), float64(float32(3.14))},
		{"float64", float64(3.14), 3.14},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			v := reflect.ValueOf(tt.value)
			if got := toFloat(v); got != tt.want {
				t.Errorf("toFloat(%v) = %v, 期望 %v", tt.value, got, tt.want)
			}
		})
	}
}
