package render

import (
	"testing"

	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// --- ContentSize 测试 ---

func TestContentSizeFunc(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)
	
	// 初始化 contentSizes map
	renderer.contentSizes = make(map[string][2]float32)

	// 未渲染时返回 ok=false
	w, h, ok := renderer.ContentSize("test")
	if ok {
		t.Error("ContentSize 未渲染时应返回 ok=false")
	}
	if w != 0 || h != 0 {
		t.Errorf("ContentSize 未渲染时应返回 0,0，得到 %v,%v", w, h)
	}

	// 手动设置内容尺寸
	renderer.contentSizes["test"] = [2]float32{100, 200}
	w, h, ok = renderer.ContentSize("test")
	if !ok {
		t.Error("ContentSize 应返回 ok=true")
	}
	if w != 100 || h != 200 {
		t.Errorf("ContentSize = %v,%v，期望 100,200", w, h)
	}
}

// --- ViewAutoHeight 测试 ---

func TestViewAutoHeightFunc(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"auto": {
			Name:       "auto",
			AutoHeight: true,
		},
		"fixed": {
			Name:       "fixed",
			AutoHeight: false,
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)

	// auto-height 视图
	if !renderer.ViewAutoHeight("auto") {
		t.Error("ViewAutoHeight(auto) 应返回 true")
	}

	// 固定高度视图
	if renderer.ViewAutoHeight("fixed") {
		t.Error("ViewAutoHeight(fixed) 应返回 false")
	}

	// 不存在的视图
	if renderer.ViewAutoHeight("nonexistent") {
		t.Error("ViewAutoHeight(nonexistent) 应返回 false")
	}
}

// --- specPropType 测试 ---

func TestSpecPropTypeFunc(t *testing.T) {
	// nil spec
	pt := specPropType(nil, "test")
	if pt != ext.Any {
		t.Errorf("specPropType(nil, test) = %v，期望 Any", pt)
	}

	// 空 spec
	spec := &ext.Spec{}
	pt = specPropType(spec, "test")
	if pt != ext.Any {
		t.Errorf("specPropType(empty, test) = %v，期望 Any", pt)
	}

	// 有属性的 spec
	spec = &ext.Spec{
		Props: []ext.Prop{
			{Name: "name", Type: ext.String},
			{Name: "count", Type: ext.Float},
			{Name: "active", Type: ext.Bool},
		},
		PropTypes: map[string]ext.PropType{
			"name":   ext.String,
			"count":  ext.Float,
			"active": ext.Bool,
		},
	}

	pt = specPropType(spec, "name")
	if pt != ext.String {
		t.Errorf("specPropType(spec, name) = %v，期望 String", pt)
	}

	pt = specPropType(spec, "count")
	if pt != ext.Float {
		t.Errorf("specPropType(spec, count) = %v，期望 Float", pt)
	}

	pt = specPropType(spec, "active")
	if pt != ext.Bool {
		t.Errorf("specPropType(spec, active) = %v，期望 Bool", pt)
	}

	// 未声明的属性
	pt = specPropType(spec, "unknown")
	if pt != ext.Any {
		t.Errorf("specPropType(spec, unknown) = %v，期望 Any", pt)
	}
}

// --- getSpecPropSet 测试 ---

func TestGetSpecPropSetFunc(t *testing.T) {
	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()
	renderer := New(map[string]*View{}, nil, reg, resolver, HostAccess{}, nil)

	// nil spec
	set := renderer.getSpecPropSet(nil)
	if set != nil {
		t.Error("getSpecPropSet(nil) 应返回 nil")
	}

	// 有属性的 spec
	spec := &ext.Spec{
		Props: []ext.Prop{
			{Name: "name"},
			{Name: "count"},
			{Name: "active"},
		},
	}

	set = renderer.getSpecPropSet(spec)
	if len(set) != 3 {
		t.Errorf("getSpecPropSet 返回 %d 个属性，期望 3", len(set))
	}
	if !set["name"] {
		t.Error("getSpecPropSet 应包含 name")
	}
	if !set["count"] {
		t.Error("getSpecPropSet 应包含 count")
	}
	if !set["active"] {
		t.Error("getSpecPropSet 应包含 active")
	}

	// 缓存测试：再次调用应返回相同结果
	set2 := renderer.getSpecPropSet(spec)
	if len(set2) != 3 {
		t.Errorf("缓存的 getSpecPropSet 返回 %d 个属性，期望 3", len(set2))
	}
}
