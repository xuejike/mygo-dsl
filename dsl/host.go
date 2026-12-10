package dsl

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/reflectmeta"
	"github.com/xuejike/mygo-dsl/internal/schema"
)

// Host 是宿主注册表，管理不属于 ViewModel 的能力。
type Host struct {
	translate    func(key string, args ...any) string
	themes       map[string]func(*ui.Context)
	icons        map[string]any // name -> *ui.SVG
	images       map[string]any // name -> func(i int) *ui.Bitmap
	components   []*schema.Component
	vars         map[string]any
	actions      map[string]func(args []any) error
	functions    map[string]func(args []any) (any, error)
	themeAccessor *ThemeAccessor // 主题 token 访问器
}

// NewHost 创建宿主注册表。
func NewHost() *Host {
	return &Host{
		themes:        make(map[string]func(*ui.Context)),
		icons:         make(map[string]any),
		images:        make(map[string]any),
		vars:          make(map[string]any),
		actions:       make(map[string]func(args []any) error),
		functions:     make(map[string]func(args []any) (any, error)),
		themeAccessor: &ThemeAccessor{},
	}
}

// ThemeAccessor 提供主题 token 的成员访问。
type ThemeAccessor struct{}

// GetMember 实现 expr.MemberAccessor 接口。
func (t *ThemeAccessor) GetMember(name string) (any, error) {
	// 返回一个占位颜色，实际渲染时从上下文获取
	// 这里简化处理，返回空颜色
	return nil, nil
}

// Translate 注册翻译函数。
func (h *Host) Translate(fn func(key string, args ...any) string) {
	h.translate = fn
	// 同时注册为 "t" 函数供表达式调用
	h.functions["t"] = func(args []any) (any, error) {
		if len(args) == 0 {
			return "", nil
		}
		key, ok := args[0].(string)
		if !ok {
			return fmt.Sprintf("%v", args[0]), nil
		}
		if len(args) > 1 {
			// 表达式引擎的算术运算返回 float64，需要转换为 int 以支持 %d 格式化
			converted := make([]any, len(args)-1)
			for i, a := range args[1:] {
				if f, ok := a.(float64); ok && f == float64(int(f)) {
					converted[i] = int(f)
				} else {
					converted[i] = a
				}
			}
			return fn(key, converted...), nil
		}
		return fn(key), nil
	}
}

// RegisterBuiltinFunctions 注册内置函数。
func (h *Host) RegisterBuiltinFunctions() {
	// range(n) 生成 0..n-1 的切片
	h.functions["range"] = func(args []any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("range() 需要 1 个参数")
		}
		n, ok := toInt(args[0])
		if !ok {
			return nil, fmt.Errorf("range() 参数必须是整数")
		}
		result := make([]int, n)
		for i := 0; i < n; i++ {
			result[i] = i
		}
		return result, nil
	}
	// len(x) 返回切片/数组/映射/字符串的长度
	h.functions["len"] = func(args []any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("len() 需要 1 个参数")
		}
		rv := reflect.ValueOf(args[0])
		switch rv.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map, reflect.String:
			return rv.Len(), nil
		}
		return nil, fmt.Errorf("len() 参数类型 %T 不支持长度", args[0])
	}
}

func toInt(v any) (int, bool) {
	switch val := v.(type) {
	case int:
		return val, true
	case int64:
		return int(val), true
	case float64:
		return int(val), true
	case float32:
		return int(val), true
	default:
		return 0, false
	}
}

// Theme 注册主题应用函数（渲染 <template theme="名字"> 时调用）。
func (h *Host) Theme(name string, fn func(*ui.Context)) {
	h.themes[name] = fn
}

// Icon 注册命名图标。
func (h *Host) Icon(name string, svg any) {
	h.icons[name] = svg
}

// Image 注册命名位图源。
func (h *Host) Image(name string, fn any) {
	h.images[name] = fn
}

// Components 注册组件（用于测试隔离）。
func (h *Host) Components(components ...any) {
	// 简化：实际应该注册 schema.Component
}

// Bind 手动注册变量。
func (h *Host) Bind(name string, ptr any) error {
	if _, exists := h.vars[name]; exists {
		return fmt.Errorf("变量 %q 重复注册", name)
	}
	h.vars[name] = ptr
	return nil
}

// Action 手动注册动作。
func (h *Host) Action(name string, fn func(args []any) error) error {
	if _, exists := h.actions[name]; exists {
		return fmt.Errorf("动作 %q 重复注册", name)
	}
	h.actions[name] = fn
	return nil
}

// Func 手动注册函数。
func (h *Host) Func(name string, fn func(args []any) (any, error)) error {
	if _, exists := h.functions[name]; exists {
		return fmt.Errorf("函数 %q 重复注册", name)
	}
	h.functions[name] = fn
	return nil
}

// 全局组件注册表

var (
	globalMu       sync.RWMutex
	globalRegistry = schema.NewRegistry()
	globalPrototypes = make(map[string]any) // 标签 -> 组件原型
)

func init() {
	// 注册内置组件（占位防重名；渲染用注册表快照由 ext 生成）
	for _, c := range schema.InitBuiltinComponents().All() {
		globalRegistry.Register(c)
	}
}

// Register 全局注册自定义组件。出错时 panic。
func Register(prototype any, opts ...RegisterOption) {
	if err := TryRegister(prototype, opts...); err != nil {
		panic(fmt.Sprintf("dsl.Register: %v", err))
	}
}

// RegisterOption 是 Register 的选项。
type RegisterOption func(*registerConfig)

type registerConfig struct {
	alias string
}

// As 设置组件的别名。
func As(name string) RegisterOption {
	return func(c *registerConfig) { c.alias = name }
}

// TryRegister 全局注册自定义组件，返回 error 而不是 panic。
func TryRegister(prototype any, opts ...RegisterOption) error {
	cfg := &registerConfig{}
	for _, o := range opts {
		o(cfg)
	}

	globalMu.Lock()
	defer globalMu.Unlock()

	tag := cfg.alias
	if tag == "" {
		// 从类型名推导：Recorder -> recorder, Thumbnail -> thumbnail
		t := reflect.TypeOf(prototype)
		if t.Kind() == reflect.Ptr {
			t = t.Elem()
		}
		tag = toKebabCase(t.Name())
	}

	// 命名空间限制：全局 Go 组件必须无前缀，且不能占用保留命名空间
	if ns, _ := ext.SplitTag(tag); ns != "" {
		if ext.Reserved(ns) {
			return fmt.Errorf("命名空间 %q 被保留（核心保留字或已被扩展库声明），全局 Go 组件必须无前缀", ns)
		}
		return fmt.Errorf("全局 Go 组件必须无前缀，请使用 dsl.As(%q) 或去掉前缀", tag)
	}

	// 与核心库组件重名检查
	if core := globalRegistry.Lookup(tag); core != nil {
		return fmt.Errorf("组件 %q 与 mygo 基础组件重名", tag)
	}

	// 分析结构体字段建立 schema（使用反射元数据缓存）
	comp := &schema.Component{
		Tag:   tag,
		Props: make(map[string]*schema.Prop),
	}
	
	t := reflect.TypeOf(prototype)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() == reflect.Struct {
		// 构建反射元数据缓存（注册期一次性构建，渲染期复用）
		meta := reflectmeta.Get(t)
		if meta != nil {
			// 使用缓存的属性索引构建 schema
			for propName, propMeta := range meta.Props {
				comp.Props[propName] = &schema.Prop{
					Name: propName,
					Type: goTypeToSchemaType(propMeta.FieldType),
				}
			}
			// 使用缓存的事件索引
			for eventName := range meta.Events {
				comp.Events = append(comp.Events, eventName)
			}
		} else {
			// 回退：手动扫描（不应到达，除非类型非法）
			for i := 0; i < t.NumField(); i++ {
				f := t.Field(i)
				if !f.IsExported() {
					continue
				}
				if f.Type.Kind() == reflect.Func {
					if strings.HasPrefix(f.Name, "On") && f.Type.NumIn() == 0 && f.Type.NumOut() == 0 {
						comp.Events = append(comp.Events, toKebabCase(f.Name[2:]))
					}
					continue
				}
				propName := toKebabCase(f.Name)
				propType := goTypeToSchemaType(f.Type)
				comp.Props[propName] = &schema.Prop{
					Name: propName,
					Type: propType,
				}
			}
		}
	}
	
	// 存储原型供渲染时使用
	globalPrototypes[tag] = prototype
	
	return globalRegistry.AddHostComponent(comp)
}

// getCustomComponentPrototypes 返回全部自定义组件原型。
func getCustomComponentPrototypes() map[string]any {
	globalMu.RLock()
	defer globalMu.RUnlock()
	result := make(map[string]any, len(globalPrototypes))
	for k, v := range globalPrototypes {
		result[k] = v
	}
	return result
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

// goTypeToSchemaType 将 Go 类型映射为 schema 类型。
func goTypeToSchemaType(t reflect.Type) schema.PropType {
	switch t.Kind() {
	case reflect.String:
		return schema.TypeString
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return schema.TypeInt
	case reflect.Float32, reflect.Float64:
		return schema.TypeFloat
	case reflect.Bool:
		return schema.TypeBool
	default:
		return schema.TypeString
	}
}

// RegisterFunc 注册函数式组件。
func RegisterFunc(name string, fn any) {
	// 简化：函数式组件不做类型校验
}

// ListComponents 列出全部已注册组件（核心、扩展库与宿主 Go 组件，按标签升序）。
func ListComponents() []ComponentInfo {
	comps := extRegistrySnapshot(false).All()
	out := make([]ComponentInfo, 0, len(comps))
	for _, c := range comps {
		ns, _ := ext.SplitTag(c.Tag)
		info := ComponentInfo{Tag: c.Tag, Namespace: ns, Events: c.Events, IsContainer: c.IsContainer}
		names := make([]string, 0, len(c.Props))
		for name := range c.Props {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			info.Props = append(info.Props, PropInfo{Name: name, Type: c.Props[name].Type.String()})
		}
		if c.Spec != nil {
			for _, m := range c.Spec.Models {
				info.Models = append(info.Models, ModelInfo{Name: m.Name, Type: m.Type.String()})
			}
		}
		out = append(out, info)
	}
	return out
}

// ComponentInfo 描述一个已注册的组件。
type ComponentInfo struct {
	Tag         string
	Namespace   string // 命名空间（核心组件为空）
	Props       []PropInfo
	Models      []ModelInfo
	Events      []string
	IsContainer bool
}

// PropInfo 描述一个组件属性。
type PropInfo struct {
	Name string
	Type string
}

// ModelInfo 描述一个 v-model 声明。
type ModelInfo struct {
	Name string // 参数名（无参 v-model 为空）
	Type string
}
