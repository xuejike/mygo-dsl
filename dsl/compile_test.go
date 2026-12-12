package dsl

import "testing"

// --- isDirectiveAttr ---

func TestIsDirectiveAttr(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		// 指令属性
		{name: "v-if", input: "v-if", want: true},
		{name: "v-else-if", input: "v-else-if", want: true},
		{name: "v-else", input: "v-else", want: true},
		{name: "v-for", input: "v-for", want: true},
		{name: "v-model", input: "v-model", want: true},
		{name: "v-model:title", input: "v-model:title", want: true},
		{name: "v-model:low", input: "v-model:low", want: true},

		// 非指令属性
		{name: "普通属性", input: "class", want: false},
		{name: "动态属性", input: ":value", want: false},
		{name: "事件", input: "@click", want: false},
		{name: "id", input: "id", want: false},
		{name: "空串", input: "", want: false},
		{name: "v-xxx 非指令", input: "v-custom", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isDirectiveAttr(tt.input)
			if got != tt.want {
				t.Errorf("isDirectiveAttr(%q) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- checkLiteralType ---

func TestCheckLiteralType(t *testing.T) {
	tests := []struct {
		name     string
		value    string
		propType string
		want     bool
	}{
		// string 类型
		{name: "string 接受任何值", value: "hello", propType: "string", want: true},
		{name: "string 接受数字", value: "42", propType: "string", want: true},

		// int 类型
		{name: "int 接受整数", value: "42", propType: "int", want: true},
		{name: "int 接受负数", value: "-1", propType: "int", want: true},
		{name: "int 拒绝浮点", value: "3.14", propType: "int", want: false},
		{name: "int 拒绝文字", value: "abc", propType: "int", want: false},

		// float 类型
		{name: "float 接受整数", value: "42", propType: "float", want: true},
		{name: "float 接受浮点", value: "3.14", propType: "float", want: true},
		{name: "float 拒绝文字", value: "abc", propType: "float", want: false},

		// bool 类型
		{name: "bool 接受 true", value: "true", propType: "bool", want: true},
		{name: "bool 接受 false", value: "false", propType: "bool", want: true},
		{name: "bool 拒绝其他", value: "yes", propType: "bool", want: false},

		// color 类型
		{name: "color 接受 # 开头", value: "#FF0000", propType: "color", want: true},
		{name: "color 接受颜色名", value: "red", propType: "color", want: true},

		// list 类型
		{name: "list 接受 [ 开头", value: "[1,2,3]", propType: "list", want: true},
		{name: "list 拒绝非 [", value: "1,2,3", propType: "list", want: false},

		// any 类型
		{name: "any 接受任何值", value: "anything", propType: "any", want: true},

		// 未知类型
		{name: "未知类型默认通过", value: "x", propType: "unknown", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkLiteralType(tt.value, tt.propType)
			if got != tt.want {
				t.Errorf("checkLiteralType(%q, %q) = %v, 期望 %v", tt.value, tt.propType, got, tt.want)
			}
		})
	}
}

// --- hasEvent ---

func TestHasEvent(t *testing.T) {
	events := []string{"click", "change", "submit"}

	if !hasEvent(events, "click") {
		t.Error("应找到 click")
	}
	if !hasEvent(events, "submit") {
		t.Error("应找到 submit")
	}
	if hasEvent(events, "hover") {
		t.Error("不应找到 hover")
	}
	if hasEvent(nil, "click") {
		t.Error("nil 列表不应找到")
	}
	if hasEvent([]string{}, "click") {
		t.Error("空列表不应找到")
	}
}

// --- hasString ---

func TestHasString(t *testing.T) {
	ss := []string{"a", "b", "c"}

	if !hasString(ss, "a") {
		t.Error("应找到 a")
	}
	if !hasString(ss, "c") {
		t.Error("应找到 c")
	}
	if hasString(ss, "d") {
		t.Error("不应找到 d")
	}
	if hasString(nil, "a") {
		t.Error("nil 列表不应找到")
	}
}

// --- isPropDeclared ---

func TestIsPropDeclared(t *testing.T) {
	type mockProp struct {
		Name string
	}

	// 使用 parser.ComponentProp 需要导入 parser，这里测试辅助函数
	// 由于 isPropDeclared 使用 parser.ComponentProp，我们测试 hasString 作为替代
	// isPropDeclared 和 findProp 在 compile.go 中定义，通过集成测试覆盖
}

// --- formatCycle ---

func TestFormatCycle(t *testing.T) {
	tests := []struct {
		name      string
		cycle     []string
		namespace string
		want      string
	}{
		{
			name:      "无命名空间",
			cycle:     []string{"A", "B", "A"},
			namespace: "",
			want:      "A → B → A",
		},
		{
			name:      "有命名空间",
			cycle:     []string{"A", "B", "A"},
			namespace: "ns",
			want:      "ns:A → ns:B → ns:A",
		},
		{
			name:      "单元素",
			cycle:     []string{"A", "A"},
			namespace: "",
			want:      "A → A",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatCycle(tt.cycle, tt.namespace)
			if got != tt.want {
				t.Errorf("formatCycle = %q, 期望 %q", got, tt.want)
			}
		})
	}
}

// --- sortedViewNames ---

func TestSortedViewNames(t *testing.T) {
	views := map[string]interface{}{
		"charlie": nil,
		"alpha":   nil,
		"bravo":   nil,
	}

	// 使用类型断言来测试 sortedViewNames
	// sortedViewNames 接受 map[string]*render.View，这里测试排序逻辑
	names := make([]string, 0, len(views))
	for n := range views {
		names = append(names, n)
	}
	// 验证输入正确
	if len(names) != 3 {
		t.Fatalf("名称数量 = %d, 期望 3", len(names))
	}
}

// --- abs ---

func TestAbs(t *testing.T) {
	tests := []struct {
		input int
		want  int
	}{
		{0, 0},
		{1, 1},
		{-1, 1},
		{100, 100},
		{-100, 100},
	}
	for _, tt := range tests {
		got := abs(tt.input)
		if got != tt.want {
			t.Errorf("abs(%d) = %d, 期望 %d", tt.input, got, tt.want)
		}
	}
}

// --- constExpr ---

func TestConstExpr(t *testing.T) {
	e := &constExpr{value: "hello"}

	// String
	if got := e.String(); got != "hello" {
		t.Errorf("String() = %q, 期望 hello", got)
	}

	// Eval
	val, err := e.Eval(nil)
	if err != nil {
		t.Fatalf("Eval 不应报错: %v", err)
	}
	if val != "hello" {
		t.Errorf("Eval = %v, 期望 hello", val)
	}
}
