package reflectmeta

import (
	"reflect"
	"testing"
)

// 测试用结构体

type TestBadge struct {
	Text   string  // 属性 text
	Size   float32 // 属性 size
	Count  int     // 属性 count
	OnTap  func()  // 事件 tap
	OnDone func()  // 事件 done
}

func (b *TestBadge) Render(c interface{}) {}

type TestWithDeps struct {
	Name   string
	Logger TestLogger // 依赖：接口
	DB     *TestDB    // 依赖：指针
}

func (w *TestWithDeps) Render(c interface{}) {}

type TestLogger interface {
	Log(msg string)
}

type TestDB struct {
	Conn string
}

type TestNoRender struct {
	Value string
}

// TestBuild_Props 测试属性索引构建
func TestBuild_Props(t *testing.T) {
	meta := Build(reflect.TypeOf(TestBadge{}))

	if meta == nil {
		t.Fatal("Build returned nil")
	}

	// 检查属性
	if len(meta.Props) != 3 {
		t.Errorf("expected 3 props, got %d", len(meta.Props))
	}

	// text 属性
	textMeta, ok := meta.Props["text"]
	if !ok {
		t.Error("missing prop 'text'")
	} else {
		if textMeta.FieldIndex != 0 {
			t.Errorf("text FieldIndex = %d, want 0", textMeta.FieldIndex)
		}
		if textMeta.Kind != reflect.String {
			t.Errorf("text Kind = %v, want String", textMeta.Kind)
		}
		if textMeta.Convert != ConvertDirect {
			t.Errorf("text Convert = %v, want Direct", textMeta.Convert)
		}
	}

	// size 属性（数值收窄）
	sizeMeta, ok := meta.Props["size"]
	if !ok {
		t.Error("missing prop 'size'")
	} else {
		if sizeMeta.FieldIndex != 1 {
			t.Errorf("size FieldIndex = %d, want 1", sizeMeta.FieldIndex)
		}
		if sizeMeta.Kind != reflect.Float32 {
			t.Errorf("size Kind = %v, want Float32", sizeMeta.Kind)
		}
		if sizeMeta.Convert != ConvertNumeric {
			t.Errorf("size Convert = %v, want Numeric", sizeMeta.Convert)
		}
	}

	// count 属性
	countMeta, ok := meta.Props["count"]
	if !ok {
		t.Error("missing prop 'count'")
	} else {
		if countMeta.Kind != reflect.Int {
			t.Errorf("count Kind = %v, want Int", countMeta.Kind)
		}
	}
}

// TestBuild_Events 测试事件索引构建
func TestBuild_Events(t *testing.T) {
	meta := Build(reflect.TypeOf(TestBadge{}))

	if len(meta.Events) != 2 {
		t.Errorf("expected 2 events, got %d", len(meta.Events))
	}

	// tap 事件
	tapMeta, ok := meta.Events["tap"]
	if !ok {
		t.Error("missing event 'tap'")
	} else {
		if tapMeta.FieldIndex != 3 {
			t.Errorf("tap FieldIndex = %d, want 3", tapMeta.FieldIndex)
		}
		if tapMeta.FuncType == nil {
			t.Error("tap FuncType is nil")
		}
	}

	// done 事件
	doneMeta, ok := meta.Events["done"]
	if !ok {
		t.Error("missing event 'done'")
	} else {
		if doneMeta.FieldIndex != 4 {
			t.Errorf("done FieldIndex = %d, want 4", doneMeta.FieldIndex)
		}
	}
}

// TestBuild_Deps 测试依赖注入字段识别
func TestBuild_Deps(t *testing.T) {
	meta := Build(reflect.TypeOf(TestWithDeps{}))

	if len(meta.Deps) != 2 {
		t.Errorf("expected 2 deps, got %d", len(meta.Deps))
	}

	// Logger 接口
	if len(meta.Deps) < 1 {
		t.Fatal("missing Logger dep")
	}
	if meta.Deps[0].FieldIndex != 1 {
		t.Errorf("Logger FieldIndex = %d, want 1", meta.Deps[0].FieldIndex)
	}
	if meta.Deps[0].Kind != reflect.Interface {
		t.Errorf("Logger Kind = %v, want Interface", meta.Deps[0].Kind)
	}

	// DB 指针
	if len(meta.Deps) < 2 {
		t.Fatal("missing DB dep")
	}
	if meta.Deps[1].FieldIndex != 2 {
		t.Errorf("DB FieldIndex = %d, want 2", meta.Deps[1].FieldIndex)
	}
	if meta.Deps[1].Kind != reflect.Ptr {
		t.Errorf("DB Kind = %v, want Ptr", meta.Deps[1].Kind)
	}

	// Name 不应在 Deps 中（值类型）
	if len(meta.Deps) > 2 {
		t.Error("unexpected dep: Name should not be in Deps")
	}
}

// TestBuild_RenderIdx 测试 Render 方法索引
func TestBuild_RenderIdx(t *testing.T) {
	// 有 Render 方法
	meta := Build(reflect.TypeOf(TestBadge{}))
	if meta.RenderIdx < 0 {
		t.Error("expected RenderIdx >= 0 for TestBadge")
	}

	// 无 Render 方法
	meta2 := Build(reflect.TypeOf(TestNoRender{}))
	if meta2.RenderIdx >= 0 {
		t.Error("expected RenderIdx < 0 for TestNoRender")
	}
}

// TestGet_Cache 测试缓存去重
func TestGet_Cache(t *testing.T) {
	Clear()

	t1 := reflect.TypeOf(TestBadge{})
	m1 := Get(t1)
	m2 := Get(t1)

	if m1 != m2 {
		t.Error("Get should return same pointer for same type")
	}

	// 不同指针类型应返回相同缓存（都指向 TestBadge）
	ptrType := reflect.TypeOf(&TestBadge{})
	m3 := Get(ptrType)
	if m1 != m3 {
		t.Error("Get should dereference pointer type")
	}
}

// --- inferConvertRule ---

func TestInferConvertRule(t *testing.T) {
	tests := []struct {
		name string
		typ  reflect.Type
		want ConvertRule
	}{
		// 字符串类型
		{"string", reflect.TypeOf(""), ConvertDirect},
		// 数值类型
		{"int", reflect.TypeOf(0), ConvertNumeric},
		{"int8", reflect.TypeOf(int8(0)), ConvertNumeric},
		{"int16", reflect.TypeOf(int16(0)), ConvertNumeric},
		{"int32", reflect.TypeOf(int32(0)), ConvertNumeric},
		{"int64", reflect.TypeOf(int64(0)), ConvertNumeric},
		{"uint", reflect.TypeOf(uint(0)), ConvertNumeric},
		{"uint8", reflect.TypeOf(uint8(0)), ConvertNumeric},
		{"uint16", reflect.TypeOf(uint16(0)), ConvertNumeric},
		{"uint32", reflect.TypeOf(uint32(0)), ConvertNumeric},
		{"uint64", reflect.TypeOf(uint64(0)), ConvertNumeric},
		{"float32", reflect.TypeOf(float32(0)), ConvertNumeric},
		{"float64", reflect.TypeOf(float64(0)), ConvertNumeric},
		// 布尔类型
		{"bool", reflect.TypeOf(false), ConvertDirect},
		// 切片类型
		{"[]string", reflect.TypeOf([]string{}), ConvertDirect},
		// 结构体类型
		{"struct", reflect.TypeOf(struct{}{}), ConvertDirect},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := inferConvertRule(tt.typ); got != tt.want {
				t.Errorf("inferConvertRule(%v) = %v, 期望 %v", tt.typ, got, tt.want)
			}
		})
	}
}

// --- isNumericKind ---

func TestIsNumericKind(t *testing.T) {
	tests := []struct {
		kind reflect.Kind
		want bool
	}{
		// 整数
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
		{reflect.Float32, true},
		{reflect.Float64, true},
		// 非数值
		{reflect.String, false},
		{reflect.Bool, false},
		{reflect.Slice, false},
		{reflect.Map, false},
		{reflect.Ptr, false},
		{reflect.Struct, false},
		{reflect.Interface, false},
	}

	for _, tt := range tests {
		t.Run(tt.kind.String(), func(t *testing.T) {
			if got := isNumericKind(tt.kind); got != tt.want {
				t.Errorf("isNumericKind(%v) = %v, 期望 %v", tt.kind, got, tt.want)
			}
		})
	}
}

// --- Clear ---

func TestClear(t *testing.T) {
	// 先添加一些缓存
	Clear()
	t1 := reflect.TypeOf(TestBadge{})
	_ = Get(t1)

	// 清空缓存
	Clear()

	// 验证缓存已清空（通过再次获取应该重新构建）
	m := Get(t1)
	if m == nil {
		t.Error("Clear 后 Get 应返回非 nil")
	}
}

// --- GetElementMethods ---

type TestElement struct {
	Value string
}

func (e *TestElement) MethodA() {}
func (e *TestElement) MethodB() {}
func (e *TestElement) MethodC() int { return 0 }

func TestGetElementMethods(t *testing.T) {
	ClearElementMethods()

	// nil 类型
	if methods := GetElementMethods(nil); methods != nil {
		t.Errorf("GetElementMethods(nil) 应返回 nil, 得到 %v", methods)
	}

	// 有方法的类型
	elemType := reflect.TypeOf(&TestElement{})
	methods := GetElementMethods(elemType)

	if methods == nil {
		t.Fatal("GetElementMethods 返回 nil")
	}

	// 检查方法是否存在
	expectedMethods := []string{"MethodA", "MethodB", "MethodC"}
	for _, name := range expectedMethods {
		if _, ok := methods[name]; !ok {
			t.Errorf("缺少方法 %s", name)
		}
	}

	// 验证缓存（再次调用应返回相同结果）
	methods2 := GetElementMethods(elemType)
	if len(methods) != len(methods2) {
		t.Errorf("缓存前后方法数量不一致: %d vs %d", len(methods), len(methods2))
	}
}

// --- ClearElementMethods ---

func TestClearElementMethods(t *testing.T) {
	// 先添加一些缓存
	ClearElementMethods()
	elemType := reflect.TypeOf(&TestElement{})
	_ = GetElementMethods(elemType)

	// 清空缓存
	ClearElementMethods()

	// 验证缓存已清空
	methods := GetElementMethods(elemType)
	if methods == nil {
		t.Error("ClearElementMethods 后 GetElementMethods 应返回非 nil")
	}
}
