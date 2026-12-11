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
