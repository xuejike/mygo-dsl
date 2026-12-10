package render

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/reflectmeta"
)

// 测试用自定义组件
type BenchBadge struct {
	Text  string
	Size  float32
	Color ui.Color
	OnTap func()
}

func (b *BenchBadge) Render(c *ui.Context) {
	ui.Text(c, b.Text).FontSize(b.Size).TextColor(b.Color)
}

// BenchmarkCustomComponentRender_Cached 测试使用缓存的渲染性能
func BenchmarkCustomComponentRender_Cached(b *testing.B) {
	// 预构建缓存
	meta := reflectmeta.Get(reflect.TypeOf(BenchBadge{}))
	if meta == nil {
		b.Fatal("failed to build meta")
	}

	// 模拟渲染循环
	proto := &BenchBadge{Text: "test", Size: 12}
	t := reflect.TypeOf(proto).Elem()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 创建实例
		instance := reflect.New(t)
		instance.Elem().Set(reflect.ValueOf(proto).Elem())
		instVal := instance.Elem()

		// 按索引赋值（缓存路径）
		for propName, propMeta := range meta.Props {
			field := instVal.Field(propMeta.FieldIndex)
			if !field.CanSet() {
				continue
			}
			switch propName {
			case "text":
				field.SetString("benchmark")
			case "size":
				field.SetFloat(14.0)
			}
		}
	}
}

// BenchmarkCustomComponentRender_NoCache 测试不使用缓存的渲染性能（对比基线）
func BenchmarkCustomComponentRender_NoCache(b *testing.B) {
	proto := &BenchBadge{Text: "test", Size: 12}
	t := reflect.TypeOf(proto).Elem()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 创建实例
		instance := reflect.New(t)
		instance.Elem().Set(reflect.ValueOf(proto).Elem())
		instVal := instance.Elem()

		// FieldByName（无缓存路径）
		field := instVal.FieldByName("Text")
		if field.IsValid() && field.CanSet() {
			field.SetString("benchmark")
		}
		field = instVal.FieldByName("Size")
		if field.IsValid() && field.CanSet() {
			field.SetFloat(14.0)
		}
	}
}

// BenchmarkReflectMetaBuild 测试元数据构建性能（注册期一次性开销）
func BenchmarkReflectMetaBuild(b *testing.B) {
	t := reflect.TypeOf(BenchBadge{})
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reflectmeta.Build(t)
	}
}

// BenchmarkReflectMetaGet 测试缓存获取性能
func BenchmarkReflectMetaGet(b *testing.B) {
	t := reflect.TypeOf(BenchBadge{})
	// 预热缓存
	reflectmeta.Get(t)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		reflectmeta.Get(t)
	}
}

// TestRenderCustomComponent_Cached 验证缓存渲染正确性
func TestRenderCustomComponent_Cached(t *testing.T) {
	meta := reflectmeta.Get(reflect.TypeOf(BenchBadge{}))
	if meta == nil {
		t.Fatal("failed to build meta")
	}

	// 验证属性索引
	if _, ok := meta.Props["text"]; !ok {
		t.Error("missing prop 'text'")
	}
	if _, ok := meta.Props["size"]; !ok {
		t.Error("missing prop 'size'")
	}

	// 验证事件索引
	if _, ok := meta.Events["tap"]; !ok {
		t.Error("missing event 'tap'")
	}

	// 验证 Render 方法索引
	if meta.RenderIdx < 0 {
		t.Error("missing Render method")
	}
}

// 确保 ext 包被导入（避免 unused import）
var _ = ext.Spec{}
