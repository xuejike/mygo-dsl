// Package viewmodel 实现 ViewModel 结构体的反射绑定。
package viewmodel

import (
	"fmt"
	"reflect"
	"strings"
	"unicode"

	"github.com/xuejike/mygo-dsl/internal/expr"
)

// Binding 表示一个 ViewModel 的绑定结果。
type Binding struct {
	ViewModel any           // 原始结构体指针
	Fields    map[string]*FieldBinding
	Actions   map[string]*ActionBinding
	Functions map[string]*FuncBinding
	snapshot  map[string]any // v-model 字段快照，用于变更通知
	fieldNames []string      // 缓存的全部字段名，避免每帧遍历 map 分配
}

// FieldBinding 表示一个字段的绑定。
type FieldBinding struct {
	Name     string
	Value    reflect.Value
	Type     reflect.Type
	ReadOnly bool
}

// ActionBinding 表示一个动作的绑定。
type ActionBinding struct {
	Name   string
	Method reflect.Value
	ArgTypes []reflect.Type
}

// FuncBinding 表示一个函数的绑定。
type FuncBinding struct {
	Name      string
	Method    reflect.Value
	ReturnType reflect.Type
	ArgTypes  []reflect.Type
}

// Bind 反射分析结构体指针，建立绑定。
func Bind(ptr any, viewName string) (*Binding, []error) {
	v := reflect.ValueOf(ptr)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return nil, []error{fmt.Errorf("WithViewModel(%q) 需要结构体指针，得到 %T", viewName, ptr)}
	}

	b := &Binding{
		ViewModel: ptr,
		Fields:    make(map[string]*FieldBinding),
		Actions:   make(map[string]*ActionBinding),
		Functions: make(map[string]*FuncBinding),
	}

	var errs []error
	t := v.Elem().Type()

	// 分析字段
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		tag := f.Tag.Get("mgv")
		if tag == "-" {
			continue
		}

		name := fieldName(f, tag)
		readonly := strings.Contains(tag, "readonly")

		if _, exists := b.Fields[name]; exists {
			errs = append(errs, fmt.Errorf("视图 %q: 字段名 %q 冲突", viewName, name))
			continue
		}

		fv := v.Elem().Field(i)
		b.Fields[name] = &FieldBinding{
			Name:     name,
			Value:    fv,
			Type:     f.Type,
			ReadOnly: readonly,
		}
		b.fieldNames = append(b.fieldNames, name)
	}

	// 分析方法
	for i := 0; i < v.Type().NumMethod(); i++ {
		m := v.Type().Method(i)
		if !m.IsExported() {
			continue
		}
		name := lowerFirst(m.Name)
		mt := m.Type

		// 跳过 receiver
		numArgs := mt.NumIn() - 1
		var argTypes []reflect.Type
		for j := 1; j < mt.NumIn(); j++ {
			argTypes = append(argTypes, mt.In(j))
		}

		if mt.NumOut() == 0 || (mt.NumOut() == 1 && mt.Out(0).Implements(reflect.TypeOf((*error)(nil)).Elem())) {
			// 动作
			b.Actions[name] = &ActionBinding{
				Name:     name,
				Method:   v.Method(i),
				ArgTypes: argTypes,
			}
		} else if mt.NumOut() > 0 {
			// 函数
			b.Functions[name] = &FuncBinding{
				Name:       name,
				Method:     v.Method(i),
				ReturnType: mt.Out(0),
				ArgTypes:   argTypes,
			}
		}
		_ = numArgs
	}

	return b, errs
}

// FieldNames 返回缓存的全部字段名（顺序稳定）。
func (b *Binding) FieldNames() []string { return b.fieldNames }

// TakeSnapshot 拍摄当前 v-model 字段快照（帧开始时调用）。
func (b *Binding) TakeSnapshot(boundFields []string) {
	if b.snapshot == nil {
		b.snapshot = make(map[string]any, len(boundFields))
	}
	for _, name := range boundFields {
		if f, ok := b.Fields[name]; ok {
			b.snapshot[name] = f.Value.Interface()
		}
	}
}

// Snapshot 返回当前快照（用于检查是否已初始化）。
func (b *Binding) Snapshot() map[string]any {
	return b.snapshot
}

// CheckChanges 对比快照，对变化的字段调用 On<字段>Changed()（帧结束后调用）。
// 返回被调用的回调名列表。比较后快照即更新为当前值，调用方无需再 TakeSnapshot。
func (b *Binding) CheckChanges(boundFields []string) []string {
	var changed []string
	for _, name := range boundFields {
		f, ok := b.Fields[name]
		if !ok {
			continue
		}
		oldVal, hadOld := b.snapshot[name]
		if !hadOld {
			b.snapshot[name] = f.Value.Interface()
			continue
		}
		// 标量快路径：不做 Interface() 装箱，直接按类型比较
		if equalScalar(f.Value, oldVal) {
			continue
		}
		newVal := f.Value.Interface()
		if reflect.DeepEqual(newVal, oldVal) {
			continue
		}
		// 查找 On<FieldName>Changed 方法
		// 需要找到原始字段名来构造回调名
		callbackName := "on" + upperFirst(name) + "Changed"
		if act, ok := b.Actions[callbackName]; ok {
			act.Method.Call(nil)
			changed = append(changed, callbackName)
		}
		// 更新快照
		b.snapshot[name] = newVal
	}
	return changed
}

// equalScalar 对布尔/整数/浮点/字符串做免装箱比较；其他类型返回 false 走 DeepEqual。
func equalScalar(v reflect.Value, old any) bool {
	ov := reflect.ValueOf(old)
	if !ov.IsValid() || ov.Kind() != v.Kind() {
		return false
	}
	switch v.Kind() {
	case reflect.Bool:
		return v.Bool() == ov.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == ov.Int()
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == ov.Uint()
	case reflect.Float32, reflect.Float64:
		return v.Float() == ov.Float()
	case reflect.String:
		return v.String() == ov.String()
	}
	return false
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// GetVar 实现 expr.Context。
func (b *Binding) GetVar(name string) (any, bool) {
	f, ok := b.Fields[name]
	if !ok {
		return nil, false
	}
	return f.Value.Interface(), true
}

// CallFunc 实现 expr.Context。
func (b *Binding) CallFunc(name string, args []any) (any, error) {
	// 先查函数
	if fn, ok := b.Functions[name]; ok {
		return callMethod(fn.Method, args)
	}
	// 再查动作（动作也可被调用）
	if act, ok := b.Actions[name]; ok {
		return callMethod(act.Method, args)
	}
	return nil, fmt.Errorf("未定义的函数 %q", name)
}

// CallAction 调用动作。
func (b *Binding) CallAction(name string, args []any) error {
	act, ok := b.Actions[name]
	if !ok {
		return fmt.Errorf("未定义的动作 %q", name)
	}
	_, err := callMethod(act.Method, args)
	return err
}

// SetField 设置字段值。
func (b *Binding) SetField(name string, val any) error {
	f, ok := b.Fields[name]
	if !ok {
		return fmt.Errorf("未定义的字段 %q", name)
	}
	if f.ReadOnly {
		return fmt.Errorf("字段 %q 是只读的", name)
	}
	f.Value.Set(reflect.ValueOf(val))
	return nil
}

// errorType 缓存 error 接口类型，避免每次调用反射构造。
var errorType = reflect.TypeOf((*error)(nil)).Elem()

func callMethod(method reflect.Value, args []any) (any, error) {
	var in []reflect.Value
	if len(args) > 0 {
		mt := method.Type()
		in = make([]reflect.Value, len(args))
		for i, a := range args {
			if a == nil {
				in[i] = reflect.Zero(mt.In(i))
				continue
			}
			av := reflect.ValueOf(a)
			// 表达式算术返回 float64，按参数类型做整数收窄，避免反射 Call panic
			if av.Type() != mt.In(i) && av.Kind() == reflect.Float64 {
				switch mt.In(i).Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					av = reflect.ValueOf(int64(a.(float64))).Convert(mt.In(i))
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					av = reflect.ValueOf(uint64(a.(float64))).Convert(mt.In(i))
				case reflect.Float32:
					av = reflect.ValueOf(float32(a.(float64)))
				}
			}
			in[i] = av
		}
	}
	out := method.Call(in)
	if len(out) == 0 {
		return nil, nil
	}
	// 检查最后一个返回值是否为 error
	last := out[len(out)-1]
	if last.Type().Implements(errorType) && !last.IsNil() {
		return nil, last.Interface().(error)
	}
	return out[0].Interface(), nil
}

func fieldName(f reflect.StructField, tag string) string {
	if tag != "" {
		parts := strings.SplitN(tag, ",", 2)
		if parts[0] != "" {
			return parts[0]
		}
	}
	return lowerFirst(f.Name)
}

func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	// 处理连续大写：URL -> url, HTTPServer -> httpServer
	runes := []rune(s)
	i := 0
	for i < len(runes) && unicode.IsUpper(runes[i]) {
		i++
	}
	if i == 0 {
		return s
	}
	if i == 1 {
		return string(unicode.ToLower(runes[0])) + string(runes[1:])
	}
	if i == len(runes) {
		return strings.ToLower(s)
	}
	// 回退一个：HTTPServer -> httpServer
	return strings.ToLower(string(runes[:i-1])) + string(runes[i-1:])
}

// MockResolver 为预览提供 mock 值。
type MockResolver struct{}

func NewMockResolver() *MockResolver { return &MockResolver{} }

func (m *MockResolver) GetVar(name string) (any, bool) {
	return &MockValue{name: name}, true
}

func (m *MockResolver) CallFunc(name string, args []any) (any, error) {
	if name == "t" && len(args) > 0 {
		return fmt.Sprintf("%v", args[0]), nil
	}
	return &MockValue{name: name + "(...)"}, nil
}

func (m *MockResolver) CallAction(name string, args []any) error {
	return nil
}

func (m *MockResolver) SetField(name string, val any) error {
	return nil
}

// MockValue 表示一个 mock 值。
type MockValue struct {
	name string
}

func (v *MockValue) String() string {
	return fmt.Sprintf("⟨%s⟩", v.name)
}

func (v *MockValue) GetMember(name string) (any, error) {
	return &MockValue{name: v.name + "." + name}, nil
}

func (v *MockValue) CallMethod(name string, args []any) (any, error) {
	return &MockValue{name: v.name + "." + name + "(...)"}, nil
}

// 确保 MockValue 实现 expr 接口
var _ expr.MemberAccessor = (*MockValue)(nil)
var _ expr.MethodCaller = (*MockValue)(nil)
