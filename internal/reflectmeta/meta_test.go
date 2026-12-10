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

// TestToKebabCase 测试 kebab-case 转换
func TestToKebabCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Text", "text"},
		{"FontSize", "font-size"},
		{"ClipId", "clip-id"},
		{"OnTap", "on-tap"},
		{"", ""},
	}

	for _, tt := range tests {
		result := toKebabCase(tt.input)
		if result != tt.expected {
			t.Errorf("toKebabCase(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
