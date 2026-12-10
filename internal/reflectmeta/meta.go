// Package reflectmeta 提供组件反射元数据的缓存。
//
// 注册期一次性构建 ComponentMeta（属性索引、事件索引、依赖列表、Render 方法索引），
// 渲染期按索引直接访问，消除每帧 FieldByName / MethodByName 字符串查找。
package reflectmeta

import (
	"reflect"
	"strings"
	"sync"
	"unicode"

	"github.com/xuejike/mygo-dsl/internal/strutil"
)

// ConvertRule 属性值到字段的类型转换规则。
type ConvertRule int

const (
	// ConvertDirect 直接赋值（类型可赋值）。
	ConvertDirect ConvertRule = iota
	// ConvertNumeric 数值收窄（float64→float32/int 等）。
	ConvertNumeric
	// ConvertColor ui.Color 解包（colorAccessor → ui.Color）。
	ConvertColor
	// ConvertNone 无法转换，跳过。
	ConvertNone
)

// PropMeta 描述一个属性的字段元数据。
type PropMeta struct {
	// FieldIndex 字段在结构体中的索引。
	FieldIndex int
	// FieldType 字段的 reflect.Type。
	FieldType reflect.Type
	// Kind 字段的 reflect.Kind（快速判断，避免每帧 Kind() 调用）。
	Kind reflect.Kind
	// Convert 类型转换规则。
	Convert ConvertRule
}

// EventMeta 描述一个事件的字段元数据。
type EventMeta struct {
	// FieldIndex 字段在结构体中的索引。
	FieldIndex int
	// FuncType 缓存的 func() 类型，避免每帧推导。
	FuncType reflect.Type
}

// DepMeta 描述一个依赖注入字段的元数据。
type DepMeta struct {
	// FieldIndex 字段在结构体中的索引。
	FieldIndex int
	// FieldType 字段类型（接口或指针）。
	FieldType reflect.Type
	// Kind Interface 或 Ptr。
	Kind reflect.Kind
}

// ComponentMeta 描述一个组件类型的反射元数据。
type ComponentMeta struct {
	// Type 结构体类型（非指针）。
	Type reflect.Type
	// Props kebab-case 属性名 → 字段元数据。
	Props map[string]*PropMeta
	// Events kebab-case 事件名 → 字段元数据。
	Events map[string]*EventMeta
	// Deps 依赖注入字段列表（接口/指针）。
	Deps []*DepMeta
	// RenderIdx Render 方法索引（-1 表示无）。
	RenderIdx int
}

// colorType 缓存 ui.Color 的类型标识（避免每帧比较）。
// 由于 reflectmeta 不直接依赖 ui 包，这里用字符串匹配。
// 实际判断由渲染器通过 PropMeta.Convert == ConvertColor 处理。
var colorTypeName = "ui.Color"

// Build 扫描结构体类型，构建 ComponentMeta。
// t 必须是结构体类型（非指针）。
func Build(t reflect.Type) *ComponentMeta {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil
	}

	meta := &ComponentMeta{
		Type:      t,
		Props:     make(map[string]*PropMeta),
		Events:    make(map[string]*EventMeta),
		RenderIdx: -1,
	}

	// 扫描字段
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}

		ft := f.Type

		// 函数字段：On* 且签名 func() → 事件
		if ft.Kind() == reflect.Func {
			if strings.HasPrefix(f.Name, "On") && ft.NumIn() == 0 && ft.NumOut() == 0 {
				eventName := strutil.ToKebabCase(f.Name[2:])
				meta.Events[eventName] = &EventMeta{
					FieldIndex: i,
					FuncType:   ft,
				}
			}
			continue
		}

		// 接口/指针字段 → 依赖注入候选
		if ft.Kind() == reflect.Interface || ft.Kind() == reflect.Ptr {
			meta.Deps = append(meta.Deps, &DepMeta{
				FieldIndex: i,
				FieldType:  ft,
				Kind:       ft.Kind(),
			})
			// 接口/指针字段不作为属性
			continue
		}

		// 普通值字段 → 属性
		propName := strutil.ToKebabCase(f.Name)
		meta.Props[propName] = &PropMeta{
			FieldIndex: i,
			FieldType:  ft,
			Kind:       ft.Kind(),
			Convert:    inferConvertRule(ft),
		}
	}

	// 查找 Render 方法
	renderMethod, ok := reflect.PointerTo(t).MethodByName("Render")
	if ok {
		meta.RenderIdx = renderMethod.Index
	}

	return meta
}

// inferConvertRule 根据字段类型推导转换规则。
func inferConvertRule(ft reflect.Type) ConvertRule {
	// ui.Color 检测：类型名为 Color 且在 ui 包
	if ft.Name() == "Color" && ft.PkgPath() == "github.com/egoist/mygo/ui" {
		return ConvertColor
	}
	// 数值类型：可能需要收窄
	if isNumericKind(ft.Kind()) {
		return ConvertNumeric
	}
	return ConvertDirect
}

// isNumericKind 判断是否为数值类型。
func isNumericKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

// 全局缓存

var (
	cacheMu sync.RWMutex
	cache   = make(map[reflect.Type]*ComponentMeta)
)

// Get 获取缓存的 ComponentMeta，不存在则构建并缓存。
func Get(t reflect.Type) *ComponentMeta {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// 快路径：读锁
	cacheMu.RLock()
	if m, ok := cache[t]; ok {
		cacheMu.RUnlock()
		return m
	}
	cacheMu.RUnlock()

	// 慢路径：构建
	m := Build(t)
	if m == nil {
		return nil
	}

	cacheMu.Lock()
	// 双重检查：可能其他 goroutine 已构建
	if existing, ok := cache[t]; ok {
		cacheMu.Unlock()
		return existing
	}
	cache[t] = m
	cacheMu.Unlock()

	return m
}

// Clear 清空缓存（测试用）。
func Clear() {
	cacheMu.Lock()
	cache = make(map[reflect.Type]*ComponentMeta)
	cacheMu.Unlock()
}

// Element 方法缓存（用于 Spec 组件反射兜底）

var (
	elementMethodCache   = make(map[reflect.Type]map[string]reflect.Method)
	elementMethodCacheMu sync.RWMutex
)

// GetElementMethods 获取 Element 类型的方法缓存（按方法名索引）。
func GetElementMethods(t reflect.Type) map[string]reflect.Method {
	if t == nil {
		return nil
	}

	// 快路径：读锁
	elementMethodCacheMu.RLock()
	if m, ok := elementMethodCache[t]; ok {
		elementMethodCacheMu.RUnlock()
		return m
	}
	elementMethodCacheMu.RUnlock()

	// 慢路径：构建
	methods := make(map[string]reflect.Method)
	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)
		methods[m.Name] = m
	}

	elementMethodCacheMu.Lock()
	if existing, ok := elementMethodCache[t]; ok {
		elementMethodCacheMu.Unlock()
		return existing
	}
	elementMethodCache[t] = methods
	elementMethodCacheMu.Unlock()

	return methods
}

// ClearElementMethods 清空 Element 方法缓存（测试用）。
func ClearElementMethods() {
	elementMethodCacheMu.Lock()
	elementMethodCache = make(map[reflect.Type]map[string]reflect.Method)
	elementMethodCacheMu.Unlock()
}

// toKebabCase 将 PascalCase 转为 kebab-case。
func toKebabCase(s string) string {
	var result []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result = append(result, '-')
		}
		result = append(result, unicode.ToLower(r))
	}
	return string(result)
}
