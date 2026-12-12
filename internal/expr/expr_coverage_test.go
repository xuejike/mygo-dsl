package expr

import (
	"fmt"
	"testing"
)

// TestExprStringMethods 测试所有表达式类型的 String() 方法
func TestExprStringMethods(t *testing.T) {
	tests := []struct {
		name string
		expr string
	}{
		// 字面量
		{"数字字面量", "42"},
		{"浮点字面量", "3.14"},
		{"字符串字面量", `"hello"`},
		{"true", "true"},
		{"false", "false"},

		// 标识符
		{"变量", "x"},
		{"长变量名", "myVariable"},

		// 二元表达式
		{"加法", "1 + 2"},
		{"减法", "10 - 3"},
		{"乘法", "4 * 5"},
		{"除法", "10 / 2"},
		{"取模", "10 % 3"},
		{"等于", "a == b"},
		{"不等于", "a != b"},
		{"小于", "a < b"},
		{"大于", "a > b"},
		{"小于等于", "a <= b"},
		{"大于等于", "a >= b"},
		{"逻辑与", "a && b"},
		{"逻辑或", "a || b"},

		// 一元表达式
		{"负号", "-5"},
		{"逻辑非", "!true"},

		// 三元表达式
		{"三元", "a ? b : c"},

		// 函数调用
		{"无参函数", "foo()"},
		{"单参函数", "foo(1)"},
		{"多参函数", "foo(1, 2, 3)"},
		{"嵌套函数", "foo(bar(1))"},

		// 成员访问
		{"成员访问", "obj.prop"},
		{"链式成员访问", "obj.prop1.prop2"},

		// 方法调用
		{"方法调用", "obj.method()"},
		{"带参方法", "obj.method(1, 2)"},

		// 数组
		{"空数组", "[]"},
		{"单元素数组", "[1]"},
		{"多数组", "[1, 2, 3]"},

		// 复杂表达式
		{"复杂运算", "a + b * c"},
		{"括号运算", "(a + b) * c"},
		{"嵌套三元", "a ? (b ? c : d) : e"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, err := Compile(tt.expr)
			if err != nil {
				t.Fatalf("编译失败: %v", err)
			}
			s := e.String()
			if s == "" {
				t.Error("String() 返回空")
			}
			// 注意：某些 String() 输出（如 "foo(...)"）无法再次编译，这是预期的
			// 因此不做 round-trip 验证
		})
	}
}

// TestExprEvalEdgeCases 测试 Eval 的边界情况
func TestExprEvalEdgeCases(t *testing.T) {
	ctx := &testContext{
		vars: map[string]any{
			"a":   float64(10),
			"b":   float64(0),
			"s":   "hello",
			"nil": nil,
		},
		funcs: map[string]func([]any) (any, error){
			"identity": func(args []any) (any, error) {
				if len(args) > 0 {
					return args[0], nil
				}
				return nil, nil
			},
			"error": func(args []any) (any, error) {
				return nil, fmt.Errorf("test error")
			},
		},
	}

	tests := []struct {
		name    string
		expr    string
		want    any
		wantErr bool
	}{
		// 逻辑短路返回值
		{"短路与返回左", "false && true", false, false},
		{"短路或返回左", "true || false", true, false},
		{"短路与返回右", "true && false", false, false},
		{"短路或返回右", "false || true", true, false},

		// 字符串运算
		{"字符串比较", `"abc" == "abc"`, true, false},
		{"字符串不等", `"abc" != "def"`, true, false},

		// nil 值
		{"nil 比较", "nil == nil", true, false},

		// 一元运算符错误
		{"负号非数字", "-s", nil, true},

		// 函数错误传播
		{"函数错误", "error()", nil, true},

		// 成员访问错误
		{"未定义成员", "undefined.prop", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e, err := Compile(tt.expr)
			if err != nil {
				t.Fatalf("编译失败: %v", err)
			}

			got, err := e.Eval(ctx)
			if tt.wantErr {
				if err == nil {
					t.Fatal("期望错误但没有")
				}
				return
			}
			if err != nil {
				t.Fatalf("求值失败: %v", err)
			}

			if tt.want != nil {
				if fmt.Sprintf("%v", got) != fmt.Sprintf("%v", tt.want) {
					t.Errorf("得到 %v (%T)，期望 %v (%T)", got, got, tt.want, tt.want)
				}
			}
		})
	}
}

// TestHelperFunctions 测试辅助函数
func TestHelperFunctions(t *testing.T) {
	// isDigit
	if !isDigit('0') {
		t.Error("isDigit('0') 应为 true")
	}
	if !isDigit('9') {
		t.Error("isDigit('9') 应为 true")
	}
	if isDigit('a') {
		t.Error("isDigit('a') 应为 false")
	}

	// isIdentStart
	if !isIdentStart('a') {
		t.Error("isIdentStart('a') 应为 true")
	}
	if !isIdentStart('Z') {
		t.Error("isIdentStart('Z') 应为 true")
	}
	if !isIdentStart('_') {
		t.Error("isIdentStart('_') 应为 true")
	}
	if isIdentStart('0') {
		t.Error("isIdentStart('0') 应为 false")
	}

	// isIdentPart
	if !isIdentPart('a') {
		t.Error("isIdentPart('a') 应为 true")
	}
	if !isIdentPart('0') {
		t.Error("isIdentPart('0') 应为 true")
	}
	if !isIdentPart('_') {
		t.Error("isIdentPart('_') 应为 true")
	}
	if isIdentPart('+') {
		t.Error("isIdentPart('+') 应为 false")
	}
}

// TestKindName 测试 kindName 函数
func TestKindName(t *testing.T) {
	tests := []struct {
		kind tokenKind
		want string
	}{
		{tokEOF, "EOF"},
		{tokNumber, "数字"},
		{tokString, "字符串"},
		{tokBool, "布尔"},
		{tokIdent, "标识符"},
		{tokRParen, ")"},
		{tokRBracket, "]"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := kindName(tt.kind)
			if got != tt.want {
				t.Errorf("kindName(%v) = %q, 期望 %q", tt.kind, got, tt.want)
			}
		})
	}

	// 测试未处理的 token 类型
	got := kindName(tokPlus)
	if got != "token(5)" {
		t.Errorf("kindName(tokPlus) = %q, 期望 token(5)", got)
	}
}

// TestLiteralExprDirect 直接测试 literalExpr
func TestLiteralExprDirect(t *testing.T) {
	e := &literalExpr{val: 42}

	// Eval
	ctx := &testContext{}
	val, err := e.Eval(ctx)
	if err != nil {
		t.Errorf("Eval 不应返回错误: %v", err)
	}
	if val != 42 {
		t.Errorf("Eval = %v, 期望 42", val)
	}

	// String
	s := e.String()
	if s != "42" {
		t.Errorf("String() = %q, 期望 42", s)
	}
}

// TestIdentExprDirect 直接测试 identExpr
func TestIdentExprDirect(t *testing.T) {
	e := &identExpr{name: "x"}

	// Eval 成功
	ctx := &testContext{vars: map[string]any{"x": 100}}
	val, err := e.Eval(ctx)
	if err != nil {
		t.Errorf("Eval 不应返回错误: %v", err)
	}
	if val != 100 {
		t.Errorf("Eval = %v, 期望 100", val)
	}

	// Eval 失败（未定义变量）
	ctx = &testContext{vars: map[string]any{}}
	_, err = e.Eval(ctx)
	if err == nil {
		t.Error("Eval 应返回错误")
	}

	// String
	s := e.String()
	if s != "x" {
		t.Errorf("String() = %q, 期望 x", s)
	}
}

// TestBinaryExprShortCircuit 测试二元表达式短路求值
func TestBinaryExprShortCircuit(t *testing.T) {
	ctx := &testContext{vars: map[string]any{}}

	// && 短路：左为 falsy 时不计算右
	e := &binaryExpr{
		op:    "&&",
		left:  &literalExpr{val: false},
		right: &identExpr{name: "undefined"}, // 如果计算会报错
	}
	val, err := e.Eval(ctx)
	if err != nil {
		t.Errorf("短路 && 不应返回错误: %v", err)
	}
	if val != false {
		t.Errorf("短路 && = %v, 期望 false", val)
	}

	// || 短路：左为 truthy 时不计算右
	e = &binaryExpr{
		op:    "||",
		left:  &literalExpr{val: true},
		right: &identExpr{name: "undefined"},
	}
	val, err = e.Eval(ctx)
	if err != nil {
		t.Errorf("短路 || 不应返回错误: %v", err)
	}
	if val != true {
		t.Errorf("短路 || = %v, 期望 true", val)
	}
}

// TestUnaryExprDirect 直接测试 unaryExpr
func TestUnaryExprDirect(t *testing.T) {
	ctx := &testContext{vars: map[string]any{}}

	// !
	e := &unaryExpr{op: "!", operand: &literalExpr{val: true}}
	val, err := e.Eval(ctx)
	if err != nil {
		t.Errorf("! true 不应返回错误: %v", err)
	}
	if val != false {
		t.Errorf("! true = %v, 期望 false", val)
	}

	// -
	e = &unaryExpr{op: "-", operand: &literalExpr{val: float64(5)}}
	val, err = e.Eval(ctx)
	if err != nil {
		t.Errorf("- 5 不应返回错误: %v", err)
	}
	if val != float64(-5) {
		t.Errorf("- 5 = %v, 期望 -5", val)
	}

	// - 非数字错误
	e = &unaryExpr{op: "-", operand: &literalExpr{val: "not a number"}}
	_, err = e.Eval(ctx)
	if err == nil {
		t.Error("- 'not a number' 应返回错误")
	}

	// 未知运算符
	e = &unaryExpr{op: "~", operand: &literalExpr{val: float64(5)}}
	_, err = e.Eval(ctx)
	if err == nil {
		t.Error("~ 5 应返回错误")
	}

	// String
	e = &unaryExpr{op: "-", operand: &identExpr{name: "x"}}
	s := e.String()
	if s != "(-x)" {
		t.Errorf("String() = %q, 期望 (-x)", s)
	}
}

// TestTernaryExprDirect 直接测试 ternaryExpr
func TestTernaryExprDirect(t *testing.T) {
	ctx := &testContext{vars: map[string]any{}}

	// 条件为真
	e := &ternaryExpr{
		cond:  &literalExpr{val: true},
		then:  &literalExpr{val: "yes"},
		else_: &literalExpr{val: "no"},
	}
	val, err := e.Eval(ctx)
	if err != nil {
		t.Errorf("Eval 不应返回错误: %v", err)
	}
	if val != "yes" {
		t.Errorf("Eval = %v, 期望 yes", val)
	}

	// 条件为假
	e = &ternaryExpr{
		cond:  &literalExpr{val: false},
		then:  &literalExpr{val: "yes"},
		else_: &literalExpr{val: "no"},
	}
	val, err = e.Eval(ctx)
	if err != nil {
		t.Errorf("Eval 不应返回错误: %v", err)
	}
	if val != "no" {
		t.Errorf("Eval = %v, 期望 no", val)
	}

	// String
	e = &ternaryExpr{
		cond:  &identExpr{name: "a"},
		then:  &identExpr{name: "b"},
		else_: &identExpr{name: "c"},
	}
	s := e.String()
	if s != "(a ? b : c)" {
		t.Errorf("String() = %q, 期望 (a ? b : c)", s)
	}
}
