package render

import (
	"testing"

	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// --- ParseActionCall 测试 ---

func TestParseActionCall(t *testing.T) {
	tests := []struct {
		input       string
		expectName  string
		expectArgs  []string
	}{
		{"remove", "remove", nil},
		{"remove(i)", "remove", []string{"i"}},
		{"save(name, age)", "save", []string{"name", "age"}},
		{"call()", "call", nil},
		{"call( )", "call", nil},
		{"test(a, b, c)", "test", []string{"a", "b", "c"}},
		{"nested(func(x))", "nested", []string{"func(x)"}},
		{"withString(\"hello, world\")", "withString", []string{"\"hello, world\""}},
	}

	for _, tt := range tests {
		name, args := ParseActionCall(tt.input)
		if name != tt.expectName {
			t.Errorf("ParseActionCall(%q) name = %q, 期望 %q", tt.input, name, tt.expectName)
		}
		if len(args) != len(tt.expectArgs) {
			t.Errorf("ParseActionCall(%q) args = %v, 期望 %v", tt.input, args, tt.expectArgs)
			continue
		}
		for i, arg := range args {
			if arg != tt.expectArgs[i] {
				t.Errorf("ParseActionCall(%q) args[%d] = %q, 期望 %q", tt.input, i, arg, tt.expectArgs[i])
			}
		}
	}
}

// --- splitTopLevelArgs 测试 ---

func TestSplitTopLevelArgs(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"a", []string{"a"}},
		{"a, b", []string{"a", "b"}},
		{"a, b, c", []string{"a", "b", "c"}},
		{"func(x), y", []string{"func(x)", "y"}},
		{"\"hello, world\", test", []string{"\"hello, world\"", "test"}},
		{"'a, b', c", []string{"'a, b'", "c"}},
		{"[1, 2], 3", []string{"[1, 2]", "3"}},
		{"{a: 1}, b", []string{"{a: 1}", "b"}},
	}

	for _, tt := range tests {
		result := splitTopLevelArgs(tt.input)
		if len(result) != len(tt.expected) {
			t.Errorf("splitTopLevelArgs(%q) = %v, 期望 %v", tt.input, result, tt.expected)
			continue
		}
		for i, part := range result {
			if part != tt.expected[i] {
				t.Errorf("splitTopLevelArgs(%q)[%d] = %q, 期望 %q", tt.input, i, part, tt.expected[i])
			}
		}
	}
}

// --- executeAction 测试 ---

func TestExecuteAction(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	pos := parser.Pos{Line: 1, Col: 1}

	// 不应 panic
	renderer.executeAction("testAction", []any{"arg1", "arg2"}, pos)
}

// --- callActionWithArgs 测试 ---

func TestCallActionWithArgs(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	attr := &Attr{
		EventName: "click",
		Pos:       parser.Pos{Line: 1, Col: 1},
	}

	// 无 EventArgExprs 时使用 runtimeArgs
	renderer.callActionWithArgs(attr, []any{"runtime-arg"})
}

// --- dispatchAction 测试 ---

func TestDispatchAction(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	pos := parser.Pos{Line: 1, Col: 1}

	// 无 RunOnMain 时同步执行
	renderer.dispatchAction("testAction", []any{"arg"}, pos)
}

// --- prepareActionArgs 测试 ---

func TestPrepareActionArgs(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	pos := parser.Pos{Line: 1, Col: 1}

	// 无参数表达式
	name, args, ok := renderer.prepareActionArgs("test", nil, pos)
	if !ok {
		t.Error("prepareActionArgs 应返回 true")
	}
	if name != "test" {
		t.Errorf("prepareActionArgs name = %q, 期望 test", name)
	}
	if len(args) != 0 {
		t.Errorf("prepareActionArgs args = %v, 期望空", args)
	}
}
