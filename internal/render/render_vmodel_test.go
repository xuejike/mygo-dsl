package render

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// --- findVModel ---

func TestFindVModel(t *testing.T) {
	bindings := []*VModelBinding{
		{Name: "", Field: "default"},
		{Name: "low", Field: "lowVal"},
		{Name: "high", Field: "highVal"},
	}

	// 默认（空名字）
	if vb := findVModel(bindings, ""); vb == nil || vb.Field != "default" {
		t.Error("应找到默认 v-model")
	}

	// 命名
	if vb := findVModel(bindings, "low"); vb == nil || vb.Field != "lowVal" {
		t.Error("应找到 low v-model")
	}
	if vb := findVModel(bindings, "high"); vb == nil || vb.Field != "highVal" {
		t.Error("应找到 high v-model")
	}

	// 不存在
	if vb := findVModel(bindings, "missing"); vb != nil {
		t.Error("不存在的 v-model 应返回 nil")
	}

	// nil 切片
	if vb := findVModel(nil, "x"); vb != nil {
		t.Error("nil 切片应返回 nil")
	}
}

// --- modelPtrMatches ---

func TestModelPtrMatches(t *testing.T) {
	s := ""
	i := 0
	f := 0.0
	b := false
	ss := []string{}
	tm := time.Time{}
	c := ui.Color{}

	tests := []struct {
		name string
		ptr  any
		typ  ext.ModelType
		want bool
	}{
		{"string 匹配", &s, ext.ModelString, true},
		{"string 不匹配", &i, ext.ModelString, false},
		{"int 匹配", &i, ext.ModelInt, true},
		{"int 不匹配", &s, ext.ModelInt, false},
		{"float 匹配", &f, ext.ModelFloat, true},
		{"float 不匹配", &i, ext.ModelFloat, false},
		{"bool 匹配", &b, ext.ModelBool, true},
		{"bool 不匹配", &s, ext.ModelBool, false},
		{"strings 匹配", &ss, ext.ModelStrings, true},
		{"strings 不匹配", &s, ext.ModelStrings, false},
		{"time 匹配", &tm, ext.ModelTime, true},
		{"time 不匹配", &s, ext.ModelTime, false},
		{"color 匹配", &c, ext.ModelColor, true},
		{"color 不匹配", &s, ext.ModelColor, false},
		{"nil", nil, ext.ModelString, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelPtrMatches(tt.ptr, tt.typ); got != tt.want {
				t.Errorf("modelPtrMatches(%T, %v) = %v, 期望 %v", tt.ptr, tt.typ, got, tt.want)
			}
		})
	}
}

// --- newModelPtr ---

func TestNewModelPtr(t *testing.T) {
	// string
	ptr := newModelPtr(ext.ModelString, "hello")
	if p, ok := ptr.(*string); !ok || *p != "hello" {
		t.Errorf("ModelString = %v, 期望 *string(hello)", ptr)
	}

	// int
	ptr = newModelPtr(ext.ModelInt, 42)
	if p, ok := ptr.(*int); !ok || *p != 42 {
		t.Errorf("ModelInt = %v, 期望 *int(42)", ptr)
	}

	// float64
	ptr = newModelPtr(ext.ModelFloat, 3.14)
	if p, ok := ptr.(*float64); !ok || *p != 3.14 {
		t.Errorf("ModelFloat = %v, 期望 *float64(3.14)", ptr)
	}

	// bool
	ptr = newModelPtr(ext.ModelBool, true)
	if p, ok := ptr.(*bool); !ok || *p != true {
		t.Errorf("ModelBool = %v, 期望 *bool(true)", ptr)
	}

	// []string
	ptr = newModelPtr(ext.ModelStrings, []string{"a", "b"})
	if p, ok := ptr.(*[]string); !ok || len(*p) != 2 {
		t.Errorf("ModelStrings = %v, 期望 *[]string", ptr)
	}

	// time
	now := time.Now()
	ptr = newModelPtr(ext.ModelTime, now)
	if p, ok := ptr.(*time.Time); !ok || !p.Equal(now) {
		t.Errorf("ModelTime = %v, 期望 *time.Time", ptr)
	}

	// color
	c := ui.RGB(100, 200, 50)
	ptr = newModelPtr(ext.ModelColor, c)
	if p, ok := ptr.(*ui.Color); !ok || *p != c {
		t.Errorf("ModelColor = %v, 期望 *ui.Color", ptr)
	}

	// 类型不匹配返回零值指针
	ptr = newModelPtr(ext.ModelString, 42) // int 不是 string
	if p, ok := ptr.(*string); !ok || *p != "" {
		t.Errorf("类型不匹配 = %v, 期望 *string(\"\")", ptr)
	}
}

// --- modelDeref ---

func TestModelDeref(t *testing.T) {
	// *string
	s := "hello"
	if v := modelDeref(&s); v != "hello" {
		t.Errorf("modelDeref(*string) = %v, 期望 hello", v)
	}

	// *int
	i := 42
	if v := modelDeref(&i); v != 42 {
		t.Errorf("modelDeref(*int) = %v, 期望 42", v)
	}

	// *float64
	f := 3.14
	if v := modelDeref(&f); v != 3.14 {
		t.Errorf("modelDeref(*float64) = %v, 期望 3.14", v)
	}

	// *bool
	b := true
	if v := modelDeref(&b); v != true {
		t.Errorf("modelDeref(*bool) = %v, 期望 true", v)
	}

	// *[]string
	ss := []string{"a", "b"}
	if v := modelDeref(&ss); len(v.([]string)) != 2 {
		t.Errorf("modelDeref(*[]string) = %v, 期望 [a b]", v)
	}

	// *time.Time
	tm := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if v := modelDeref(&tm); !v.(time.Time).Equal(tm) {
		t.Errorf("modelDeref(*time.Time) = %v", v)
	}

	// *ui.Color
	c := ui.RGB(100, 200, 50)
	if v := modelDeref(&c); v != c {
		t.Errorf("modelDeref(*ui.Color) = %v, 期望 %v", v, c)
	}

	// nil 指针
	var nilStr *string
	if v := modelDeref(nilStr); v != nil {
		t.Errorf("modelDeref(nil *string) = %v, 期望 nil", v)
	}

	var nilInt *int
	if v := modelDeref(nilInt); v != nil {
		t.Errorf("modelDeref(nil *int) = %v, 期望 nil", v)
	}

	// 非指针类型
	if v := modelDeref("not a pointer"); v != nil {
		t.Errorf("modelDeref(string) = %v, 期望 nil", v)
	}
}

// --- modelEqual ---

func TestModelEqual(t *testing.T) {
	tests := []struct {
		name string
		a, b any
		want bool
	}{
		// string
		{"string 相等", "hello", "hello", true},
		{"string 不等", "hello", "world", false},
		{"string 类型不同", "hello", 42, false},

		// int
		{"int 相等", 42, 42, true},
		{"int 不等", 42, 43, false},

		// float64
		{"float 相等", 3.14, 3.14, true},
		{"float 不等", 3.14, 2.71, false},

		// bool
		{"bool 相等", true, true, true},
		{"bool 不等", true, false, false},

		// []string
		{"[]string 相等", []string{"a", "b"}, []string{"a", "b"}, true},
		{"[]string 长度不同", []string{"a"}, []string{"a", "b"}, false},
		{"[]string 内容不同", []string{"a", "b"}, []string{"a", "c"}, false},
		{"[]string 类型不同", []string{"a"}, 42, false},

		// time.Time
		{"time 相等", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), true},
		{"time 不等", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC), false},

		// ui.Color
		{"color 相等", ui.RGB(100, 200, 50), ui.RGB(100, 200, 50), true},
		{"color 不等", ui.RGB(100, 200, 50), ui.RGB(50, 200, 100), false},

		// 其他类型（DeepEqual）
		{"nil 相等", nil, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelEqual(tt.a, tt.b); got != tt.want {
				t.Errorf("modelEqual(%v, %v) = %v, 期望 %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

// --- fieldPtrOf ---

func TestFieldPtrOf(t *testing.T) {
	// MockResolver 无 GetField 接口
	resolver := viewmodel.NewMockResolver()
	ptr := fieldPtrOf(resolver, "missing")
	if ptr != nil {
		t.Errorf("fieldPtrOf(MockResolver, missing) = %v, 期望 nil", ptr)
	}
}

// --- instanceID ---

func TestInstanceID(t *testing.T) {
	r := &Renderer{
		currentView: "test",
		forPath:     nil,
	}
	n := &Node{
		Pos: parser_Pos(1, 2),
	}

	id := r.instanceID(n)
	if id == "" {
		t.Error("instanceID 不应返回空")
	}

	// 带 forPath
	r.forPath = []int{0, 1, 2}
	id2 := r.instanceID(n)
	if id2 == id {
		t.Error("带 forPath 的 instanceID 应不同")
	}
}

// parser_Pos 创建 parser.Pos（避免直接导入 parser）
func parser_Pos(line, col int) Pos {
	return Pos{Line: line, Col: col}
}

// --- beginScopedFrame ---

func TestBeginScopedFrame(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, viewmodel.NewMockResolver(), HostAccess{}, nil)

	// 不应 panic
	r.beginScopedFrame()

	if r.scoped.seen == nil {
		t.Error("beginScopedFrame 后 seen 不应为 nil")
	}
	if r.scoped.complete {
		t.Error("beginScopedFrame 后 complete 应为 false")
	}
}

// --- callScoped ---

func TestCallScoped(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	r := New(map[string]*View{}, nil, reg, viewmodel.NewMockResolver(), HostAccess{}, nil)

	// 正常调用
	called := false
	r.callScoped("Test", func() { called = true })
	if !called {
		t.Error("callScoped 应调用函数")
	}

	// panic 恢复
	r.callScoped("Panic", func() { panic("test panic") })
	// 不应传播 panic
}
