package render

import (
	"fmt"
	"reflect"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

func findVModel(vms []*VModelBinding, name string) *VModelBinding {
	for _, vb := range vms {
		if vb.Name == name {
			return vb
		}
	}
	return nil
}

// modelWriteback 记录 Resolver 模式下帧末需要回写的 v-model。
type modelWriteback struct {
	pos     parser.Pos
	field   string
	typ     ext.ModelType
	ptr     any
	initial any
}

// fieldPtr 取字段的类型化指针（ViewModel 模式）。
// 优先 GetField 接口，其次 Binding 字段地址，最后兼容把指针作为变量暴露的 resolver。
func (r *Renderer) fieldPtr(name string) any {
	return fieldPtrOf(r.resolver, name)
}

// fieldPtrOf 从指定 resolver 取字段的类型化指针。
func fieldPtrOf(res Resolver, name string) any {
	if f, ok := res.(interface{ GetField(name string) any }); ok {
		if p := f.GetField(name); p != nil {
			return p
		}
	}
	if b, ok := res.(*viewmodel.Binding); ok {
		if field, ok := b.Fields[name]; ok {
			fv := field.Value
			// 指针字段（如 Query *string 直连宿主状态）直接返回指针本身
			if fv.Kind() == reflect.Ptr {
				if fv.IsNil() {
					return nil
				}
				return fv.Interface()
			}
			if fv.CanAddr() {
				return fv.Addr().Interface()
			}
		}
	}
	if v, ok := res.GetVar(name); ok {
		switch v.(type) {
		case *string, *int, *float64, *bool, *[]string, *time.Time, *ui.Color:
			return v
		}
	}
	return nil
}

// modelPtrMatches 检查指针类型与 Spec 声明的模型类型是否一致。
func modelPtrMatches(ptr any, t ext.ModelType) bool {
	switch t {
	case ext.ModelString:
		_, ok := ptr.(*string)
		return ok
	case ext.ModelInt:
		_, ok := ptr.(*int)
		return ok
	case ext.ModelFloat:
		_, ok := ptr.(*float64)
		return ok
	case ext.ModelBool:
		_, ok := ptr.(*bool)
		return ok
	case ext.ModelStrings:
		_, ok := ptr.(*[]string)
		return ok
	case ext.ModelTime:
		_, ok := ptr.(*time.Time)
		return ok
	case ext.ModelColor:
		_, ok := ptr.(*ui.Color)
		return ok
	}
	return false
}

// newModelPtr 按模型类型创建帧内临时指针。
func newModelPtr(t ext.ModelType, val any) any {
	switch t {
	case ext.ModelString:
		v, _ := val.(string)
		return &v
	case ext.ModelInt:
		v, _ := val.(int)
		return &v
	case ext.ModelFloat:
		v, _ := val.(float64)
		return &v
	case ext.ModelBool:
		v, _ := val.(bool)
		return &v
	case ext.ModelStrings:
		v, _ := val.([]string)
		return &v
	case ext.ModelTime:
		v, _ := val.(time.Time)
		return &v
	case ext.ModelColor:
		v, _ := val.(ui.Color)
		return &v
	}
	return nil
}

// resolverModelValue 从 resolver 取 v-model 初值并转为声明类型。
func (r *Renderer) resolverModelValue(vb *VModelBinding, t ext.ModelType) any {
	v, ok := r.resolver.GetVar(vb.Field)
	if !ok {
		v = nil
	}
	// 指针值（宿主直连字段）解引用后再转换
	if dv := modelDeref(v); dv != nil {
		v = dv
	}
	switch t {
	case ext.ModelString:
		if v == nil {
			return ""
		}
		return stringify(v)
	case ext.ModelInt:
		if f, ok := toFloat(v); ok {
			return int(f)
		}
		return 0
	case ext.ModelFloat:
		if f, ok := toFloat(v); ok {
			return f
		}
		return 0.0
	case ext.ModelBool:
		return toBool(v)
	case ext.ModelStrings:
		if ss, ok := toStrSlice(v); ok {
			return ss
		}
		return []string(nil)
	case ext.ModelTime:
		if tt, ok := v.(time.Time); ok {
			return tt
		}
		if s, ok := v.(string); ok && s != "" {
			if tt, err := time.Parse(time.RFC3339, s); err == nil {
				return tt
			}
			r.logError(vb.Pos, fmt.Errorf("v-model 字段 %q 不是合法 RFC 3339 时间: %q", vb.Field, s))
		}
		return time.Time{}
	case ext.ModelColor:
		if col, ok := asColor(v); ok {
			return col
		}
		if s, ok := v.(string); ok {
			return r.staticColor(s)
		}
		return ui.Color{}
	}
	return nil
}

// modelDeref 解引用类型化指针取当前值；nil 指针返回 nil。
func modelDeref(ptr any) any {
	switch p := ptr.(type) {
	case *string:
		if p == nil {
			return nil
		}
		return *p
	case *int:
		if p == nil {
			return nil
		}
		return *p
	case *float64:
		if p == nil {
			return nil
		}
		return *p
	case *bool:
		if p == nil {
			return nil
		}
		return *p
	case *[]string:
		if p == nil {
			return nil
		}
		return *p
	case *time.Time:
		if p == nil {
			return nil
		}
		return *p
	case *ui.Color:
		if p == nil {
			return nil
		}
		return *p
	}
	return nil
}

// modelEqual 比较模型值；标量直接比较，数组逐项比较。
func modelEqual(a, b any) bool {
	switch av := a.(type) {
	case string:
		bv, ok := b.(string)
		return ok && av == bv
	case int:
		bv, ok := b.(int)
		return ok && av == bv
	case float64:
		bv, ok := b.(float64)
		return ok && av == bv
	case bool:
		bv, ok := b.(bool)
		return ok && av == bv
	case []string:
		bv, ok := b.([]string)
		if !ok || len(av) != len(bv) {
			return false
		}
		for i := range av {
			if av[i] != bv[i] {
				return false
			}
		}
		return true
	case time.Time:
		bv, ok := b.(time.Time)
		return ok && av.Equal(bv)
	case ui.Color:
		bv, ok := b.(ui.Color)
		return ok && av == bv
	}
	return reflect.DeepEqual(a, b)
}
