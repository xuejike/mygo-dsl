package expr

import (
	"fmt"
	"strings"
	"testing"
)

// testContext 用于测试的简单上下文。
type testContext struct {
	vars  map[string]any
	funcs map[string]func([]any) (any, error)
}

func (c *testContext) GetVar(name string) (any, bool) {
	v, ok := c.vars[name]
	return v, ok
}

func (c *testContext) CallFunc(name string, args []any) (any, error) {
	fn, ok := c.funcs[name]
	if !ok {
		return nil, fmt.Errorf("未定义函数 %q", name)
	}
	return fn(args)
}

func TestExprEval(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		vars    map[string]any
		funcs   map[string]func([]any) (any, error)
		want    any
		wantErr bool
	}{
		// 字面量
		{name: "数字", expr: "42", want: float64(42)},
		{name: "浮点", expr: "3.14", want: float64(3.14)},
		{name: "字符串", expr: `"hello"`, want: "hello"},
		{name: "单引号字符串", expr: `'hello'`, want: "hello"},
		{name: "true", expr: "true", want: true},
		{name: "false", expr: "false", want: false},

		// 算术
		{name: "加法", expr: "1 + 2", want: float64(3)},
		{name: "减法", expr: "10 - 3", want: float64(7)},
		{name: "乘法", expr: "4 * 5", want: float64(20)},
		{name: "除法", expr: "10 / 2", want: float64(5)},
		{name: "取模", expr: "10 % 3", want: float64(1)},
		{name: "字符串拼接", expr: `"hello" + " " + "world"`, want: "hello world"},

		// 比较
		{name: "等于", expr: "1 == 1", want: true},
		{name: "不等于", expr: "1 != 2", want: true},
		{name: "小于", expr: "1 < 2", want: true},
		{name: "大于", expr: "2 > 1", want: true},
		{name: "小于等于", expr: "1 <= 1", want: true},
		{name: "大于等于", expr: "2 >= 1", want: true},

		// 逻辑
		{name: "逻辑与", expr: "true && true", want: true},
		{name: "逻辑与短路", expr: "false && true", want: false},
		{name: "逻辑或", expr: "false || true", want: true},
		{name: "逻辑或短路", expr: "true || false", want: true},
		{name: "逻辑非", expr: "!false", want: true},

		// 三元
		{name: "三元真", expr: "true ? 1 : 2", want: float64(1)},
		{name: "三元假", expr: "false ? 1 : 2", want: float64(2)},

		// 变量
		{name: "变量", expr: "x", vars: map[string]any{"x": float64(42)}, want: float64(42)},
		{name: "变量运算", expr: "x + 1", vars: map[string]any{"x": float64(10)}, want: float64(11)},

		// 函数调用
		{
			name: "函数调用",
			expr: `t('key')`,
			funcs: map[string]func([]any) (any, error){
				"t": func(args []any) (any, error) { return args[0], nil },
			},
			want: "key",
		},
		{
			name: "len 函数",
			expr: `len(x)`,
			vars: map[string]any{"x": []any{1, 2, 3}},
			funcs: map[string]func([]any) (any, error){
				"len": func(args []any) (any, error) {
					if s, ok := args[0].([]any); ok {
						return float64(len(s)), nil
					}
					return float64(0), nil
				},
			},
			want: float64(3),
		},

		// 数组
		{name: "空数组", expr: "[]", want: []any(nil)},
		{name: "数组", expr: "[1, 2, 3]", want: []any{float64(1), float64(2), float64(3)}},

		// 一元
		{name: "负数", expr: "-5", want: float64(-5)},
		{name: "一元非", expr: "!true", want: false},

		// 优先级
		{name: "优先级", expr: "1 + 2 * 3", want: float64(7)},
		{name: "括号", expr: "(1 + 2) * 3", want: float64(9)},

		// 错误
		{name: "未定义变量", expr: "undefined", wantErr: true},
		{name: "语法错误", expr: "1 +", wantErr: true},
		{name: "除以零", expr: "1 / 0", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e, err := Compile(tc.expr)
			if err != nil {
				if tc.wantErr {
					return
				}
				t.Fatalf("编译失败: %v", err)
			}

			ctx := &testContext{
				vars:  tc.vars,
				funcs: tc.funcs,
			}
			if ctx.vars == nil {
				ctx.vars = map[string]any{}
			}
			if ctx.funcs == nil {
				ctx.funcs = map[string]func([]any) (any, error){}
			}

			got, err := e.Eval(ctx)
			if tc.wantErr {
				if err == nil {
					t.Fatal("期望错误但没有")
				}
				return
			}
			if err != nil {
				t.Fatalf("求值失败: %v", err)
			}

			// 比较结果
			if fmt.Sprintf("%v", got) != fmt.Sprintf("%v", tc.want) {
				t.Errorf("得到 %v (%T)，期望 %v (%T)", got, got, tc.want, tc.want)
			}
		})
	}
}

func TestExprCompile(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr bool
		errMsg  string
	}{
		{name: "简单", expr: "1 + 2"},
		{name: "嵌套调用", expr: "f(g(1))"},
		{name: "成员访问", expr: "theme.accent"},
		{name: "方法调用", expr: "theme.accent.alpha(0.5)"},
		{name: "三元", expr: "a ? b : c"},
		{name: "数组", expr: "[1, 2, 3]"},

		// 拒绝赋值
		{name: "赋值", expr: "a = 1", wantErr: true},

		// 语法错误
		{name: "缺少操作数", expr: "+ 1", wantErr: true},
		{name: "多余括号", expr: "(1 + 2))", wantErr: true, errMsg: "多余"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Compile(tc.expr)
			if tc.wantErr {
				if err == nil {
					t.Fatal("期望错误但没有")
				}
				if tc.errMsg != "" && !strings.Contains(err.Error(), tc.errMsg) {
					t.Errorf("错误信息不含 %q: %v", tc.errMsg, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("不期望错误: %v", err)
			}
		})
	}
}

func TestExprString(t *testing.T) {
	e, err := Compile("1 + 2 * 3")
	if err != nil {
		t.Fatal(err)
	}
	s := e.String()
	if s == "" {
		t.Error("String() 返回空")
	}
}
