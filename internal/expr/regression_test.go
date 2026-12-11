package expr

import (
	"testing"
)

type memCtx struct{ vars map[string]any }

func (c memCtx) GetVar(n string) (any, bool)             { v, ok := c.vars[n]; return v, ok }
func (c memCtx) CallFunc(n string, a []any) (any, error) { return nil, nil }

type memItem struct {
	Name string
	Sub  struct{ N int }
}

func TestModFractionNoPanic(t *testing.T) {
	e, err := Compile("7 % 0.5")
	if err != nil {
		t.Fatal(err)
	}
	v, err := e.Eval(memCtx{})
	if err != nil || v.(float64) != 0 {
		t.Fatalf("7 %% 0.5 应为 0，得到 %v %v", v, err)
	}
	e, _ = Compile("7 % 0")
	if _, err := e.Eval(memCtx{}); err == nil {
		t.Fatal("除数为 0 应返回错误")
	}
	e, _ = Compile("7 % 3")
	if v, _ := e.Eval(memCtx{}); v.(float64) != 1 {
		t.Fatalf("7 %% 3 应为 1，得到 %v", v)
	}
}

func TestReflectMember(t *testing.T) {
	it := memItem{Name: "n"}
	it.Sub.N = 3
	ctx := memCtx{vars: map[string]any{"it": it, "p": &it, "m": map[string]any{"k": 5}}}
	for src, want := range map[string]any{"it.Name": "n", "p.Name": "n", "it.name": "n", "m.k": 5} {
		e, err := Compile(src)
		if err != nil {
			t.Fatal(err)
		}
		v, err := e.Eval(ctx)
		if err != nil || v != want {
			t.Errorf("%s = %v (%v)，期望 %v", src, v, err, want)
		}
	}
	e, _ := Compile("it.Sub.N")
	if v, err := e.Eval(ctx); err != nil || v != 3 {
		t.Errorf("嵌套成员: %v %v", v, err)
	}
	e, _ = Compile("it.Nope")
	if _, err := e.Eval(ctx); err == nil {
		t.Error("不存在的字段应返回错误")
	}
}

func TestRefs(t *testing.T) {
	e, _ := Compile("a + f(b, c.d) + x.m(y)")
	vars, funcs := Refs(e)
	if len(vars) != 5 || len(funcs) != 1 || funcs[0] != "f" {
		t.Fatalf("vars=%v funcs=%v", vars, funcs)
	}
}
