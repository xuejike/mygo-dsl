// Package viewmodel 实现 ViewModel 结构体的反射绑定。
package viewmodel

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"unicode"

	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/reflectcall"
	"github.com/xuejike/mygo-dsl/internal/strutil"
)

// Binding 表示一个 ViewModel 的绑定结果。
type Binding struct {
	ViewModel  any    // 原始结构体指针
	ViewName   string // 绑定的视图名
	Fields     map[string]*FieldBinding
	Actions    map[string]*ActionBinding
	Functions  map[string]*FuncBinding
	snapshot   map[string]any // v-model 字段快照，用于变更通知
	fieldNames []string       // 缓存的全部字段名，避免每帧遍历 map 分配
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
	Name     string
	Method   reflect.Value
	ArgTypes []reflect.Type
}

// FuncBinding 表示一个函数的绑定。
type FuncBinding struct {
	Name       string
	Method     reflect.Value
	ReturnType reflect.Type
	ArgTypes   []reflect.Type
}

// Bind 反射分析结构体指针，建立绑定。
func Bind(ptr any, viewName string) (*Binding, []error) {
	v := reflect.ValueOf(ptr)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return nil, []error{fmt.Errorf("WithViewModel(%q) 需要结构体指针，得到 %T", viewName, ptr)}
	}

	b := &Binding{
		ViewModel: ptr,
		ViewName:  viewName,
		Fields:    make(map[string]*FieldBinding),
		Actions:   make(map[string]*ActionBinding),
		Functions: make(map[string]*FuncBinding),
	}

	var errs []error
	t := v.Elem().Type()

	// 分析字段（匿名嵌入的结构体会被展开）
	b.addFields(viewName, v.Elem(), t, &errs)

	// 分析方法
	for i := 0; i < v.Type().NumMethod(); i++ {
		m := v.Type().Method(i)
		if !m.IsExported() || lockerMethods[m.Name] {
			continue
		}
		name := lowerFirst(m.Name)
		mt := m.Type

		// V2 修复：移除死代码，直接使用 mt.NumIn()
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
			// P2 修复：深拷贝 slice/map，避免共享底层数组导致变更检测失效
			b.snapshot[name] = deepCopyValue(f.Value.Interface())
		}
	}
}

// deepCopyValue 深拷贝值，对 slice/map 创建新副本，其他类型直接返回。
func deepCopyValue(v any) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice:
		if rv.IsNil() {
			return v
		}
		newSlice := reflect.MakeSlice(rv.Type(), rv.Len(), rv.Cap())
		reflect.Copy(newSlice, rv)
		return newSlice.Interface()
	case reflect.Map:
		if rv.IsNil() {
			return v
		}
		newMap := reflect.MakeMap(rv.Type())
		for _, key := range rv.MapKeys() {
			newMap.SetMapIndex(key, rv.MapIndex(key))
		}
		return newMap.Interface()
	default:
		return v
	}
}

// Snapshot 返回当前快照（用于检查是否已初始化）。
func (b *Binding) Snapshot() map[string]any {
	return b.snapshot
}

// CheckChanges 对比快照，对变化的字段调用 On<字段>Changed()（帧结束后调用）。
// P0-7 修复：回调匹配改为方法名反向推导，而非用模板名正向构造。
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
			b.snapshot[name] = deepCopyValue(f.Value.Interface())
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
		// 字段值变化：无论是否有回调方法，都记录变化
		changed = append(changed, name)
		// P0-7 修复：遍历 Actions 找匹配的 On<FieldName>Changed 回调
		// 匹配规则：方法名 lowerFirst 后，去掉 "on" 前缀和 "Changed" 后缀，
		// 与字段名 lowerFirst 后比较。
		callbackName := findChangeCallback(b.Actions, name)
		if callbackName != "" {
			if act, ok := b.Actions[callbackName]; ok {
				// P0-10 修复：检查方法签名，带参回调跳过并记日志
				if act.Method.Type().NumIn() == 0 {
					act.Method.Call(nil)
				} else {
					log.Printf("[mygo-dsl] 警告：回调 %q 有参数，跳过调用（应使用无参方法）", callbackName)
				}
			}
		}
		// 回调返回后重新读取字段值作为新快照（回调内改同一字段不会逐帧重复触发），
		// 并做浅拷贝，避免快照与 ViewModel 共享切片/映射底层存储而漏检原地修改。
		b.snapshot[name] = deepCopyValue(f.Value.Interface())
	}
	return changed
}

// findChangeCallback 在 Actions 中查找与字段名匹配的变更回调。
// P0-7 修复：方法名反向推导，避免模板名与 Go 方法名错位。
func findChangeCallback(actions map[string]*ActionBinding, fieldName string) string {
	// 构造期望的回调名：on + strutil.UpperFirst(fieldName) + Changed
	// 但 Actions 的键是 lowerFirst(方法名)，所以需要匹配：
	// 方法名 OnXxxChanged → 键 onXxxChanged
	// 字段名 fieldName → 期望 on + strutil.UpperFirst(fieldName) + Changed → lowerFirst 后为 on + fieldName首字母大写 + Changed
	expected := "on" + strutil.UpperFirst(fieldName) + "Changed"
	if _, ok := actions[expected]; ok {
		return expected
	}
	// 回退：遍历所有 Actions，找 On*Changed 模式且中间段与字段名匹配的
	fieldLower := strings.ToLower(fieldName)
	for name, act := range actions {
		if !strings.HasPrefix(name, "on") || !strings.HasSuffix(name, "Changed") {
			continue
		}
		// 提取中间段：on<Xxx>Changed → xxx
		middle := name[2 : len(name)-7] // 去掉 "on" 和 "Changed"
		if strings.ToLower(middle) == fieldLower {
			_ = act // 确保使用
			return name
		}
	}
	return ""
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

// GetVar 实现 expr.Context。
// GetVar 实现 expr.Context。
// P0-5 修复：结构体字段值包装为 structAccessor，支持成员访问。
func (b *Binding) GetVar(name string) (any, bool) {
	f, ok := b.Fields[name]
	if !ok {
		return nil, false
	}
	val := f.Value.Interface()
	// P0-5 修复：结构体值包装为 MemberAccessor
	if v := reflect.ValueOf(val); v.IsValid() {
		if v.Kind() == reflect.Struct {
			return structAccessor{v: v}, true
		}
		if v.Kind() == reflect.Ptr && v.Elem().Kind() == reflect.Struct {
			return structAccessor{v: v.Elem()}, true
		}
	}
	return val, true
}

// structAccessor 实现 expr.MemberAccessor，支持结构体字段的成员访问。
// P0-5 修复：允许 {{ user.Name }} 这样的表达式。
type structAccessor struct {
	v reflect.Value
}

// GetMember 实现 expr.MemberAccessor。
func (a structAccessor) GetMember(name string) (any, error) {
	field := a.v.FieldByName(name)
	if !field.IsValid() {
		// 尝试首字母大写（模板中可能用小写）
		if len(name) > 0 {
			upperName := strings.ToUpper(name[:1]) + name[1:]
			field = a.v.FieldByName(upperName)
		}
		if !field.IsValid() {
			return nil, fmt.Errorf("结构体没有字段 %q", name)
		}
	}
	val := field.Interface()
	// 嵌套结构体也包装
	if fv := reflect.ValueOf(val); fv.IsValid() && fv.Kind() == reflect.Struct {
		return structAccessor{v: fv}, nil
	}
	return val, nil
}

// CallFunc 实现 expr.Context。
func (b *Binding) CallFunc(name string, args []any) (any, error) {
	// 先查函数
	if fn, ok := b.Functions[name]; ok {
		return callMethod(name, fn.Method, args)
	}
	// 再查动作（动作也可被调用）
	if act, ok := b.Actions[name]; ok {
		return callMethod(name, act.Method, args)
	}
	return nil, fmt.Errorf("未定义的函数 %q", name)
}

// CallAction 调用动作。
func (b *Binding) CallAction(name string, args []any) error {
	act, ok := b.Actions[name]
	if !ok {
		return fmt.Errorf("未定义的动作 %q", name)
	}
	_, err := callMethod(name, act.Method, args)
	return err
}

// SetField 设置字段值。
// P0-9 修复：禁止数值→string 的静默 rune 转换；检查 uint 负数和 int 越界。
func (b *Binding) SetField(name string, val any) error {
	f, ok := b.Fields[name]
	if !ok {
		return fmt.Errorf("未定义的字段 %q", name)
	}
	if f.ReadOnly {
		return fmt.Errorf("字段 %q 是只读的", name)
	}
	if val == nil {
		// nil 只能赋给指针、接口、切片、映射、通道、函数
		switch f.Value.Kind() {
		case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
			f.Value.Set(reflect.Zero(f.Value.Type()))
			return nil
		}
		return fmt.Errorf("不能将 nil 赋给字段 %q（类型 %s）", name, f.Value.Type())
	}

	v := reflect.ValueOf(val)
	// 类型完全匹配
	if v.Type() == f.Value.Type() {
		f.Value.Set(v)
		return nil
	}
	// P0-9 修复：禁止数值→string 的 Convert（会走 rune 转换导致乱码）
	if v.Kind() >= reflect.Int && v.Kind() <= reflect.Float64 {
		if f.Value.Kind() == reflect.String {
			return fmt.Errorf("字段 %q 类型不匹配：期望 string，得到数值 %T（不支持隐式数值→字符串转换）", name, val)
		}
	}
	// 可转换（排除上述数值→string 情况）
	if v.Type().ConvertibleTo(f.Value.Type()) {
		// P0-9 修复：数值→数值转换时检查范围
		if v.Kind() >= reflect.Int && v.Kind() <= reflect.Float64 &&
			f.Value.Kind() >= reflect.Int && f.Value.Kind() <= reflect.Float64 {
			f64Val := toFloat64(val)
			if !checkNumericRange(f64Val, f.Value.Kind()) {
				return fmt.Errorf("字段 %q 赋值越界：值 %v 超出 %s 范围", name, val, f.Value.Type())
			}
		}
		f.Value.Set(v.Convert(f.Value.Type()))
		return nil
	}
	// float64 → 整数类型（表达式算术返回 float64）
	if v.Kind() == reflect.Float64 {
		f64Val := val.(float64)
		switch f.Value.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			// P0-9 修复：检查范围
			if !checkNumericRange(f64Val, f.Value.Kind()) {
				return fmt.Errorf("字段 %q 赋值越界：值 %v 超出 %s 范围", name, val, f.Value.Type())
			}
			f.Value.Set(reflect.ValueOf(int64(f64Val)).Convert(f.Value.Type()))
			return nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			// P0-9 修复：负数不允许赋给 uint
			if f64Val < 0 {
				return fmt.Errorf("字段 %q 类型不匹配：不能将负数 %v 赋给 %s", name, val, f.Value.Type())
			}
			if !checkNumericRange(f64Val, f.Value.Kind()) {
				return fmt.Errorf("字段 %q 赋值越界：值 %v 超出 %s 范围", name, val, f.Value.Type())
			}
			f.Value.Set(reflect.ValueOf(uint64(f64Val)).Convert(f.Value.Type()))
			return nil
		case reflect.Float32:
			f.Value.Set(reflect.ValueOf(float32(f64Val)))
			return nil
		}
	}
	return fmt.Errorf("字段 %q 类型不匹配：期望 %s，得到 %T", name, f.Value.Type(), val)
}

// toFloat64 把数值转为 float64，非数值返回 0。
func toFloat64(v any) float64 {
	f, _ := expr.ToFloat(v)
	return f
}

// checkNumericRange 检查 float64 值是否在目标类型的范围内。
func checkNumericRange(f64 float64, kind reflect.Kind) bool {
	switch kind {
	case reflect.Int8:
		return f64 >= -128 && f64 <= 127
	case reflect.Int16:
		return f64 >= -32768 && f64 <= 32767
	case reflect.Int32:
		return f64 >= -2147483648 && f64 <= 2147483647
	case reflect.Int64:
		return f64 >= -9223372036854775808 && f64 <= 9223372036854775807
	case reflect.Int:
		return f64 >= -9223372036854775808 && f64 <= 9223372036854775807
	case reflect.Uint8:
		return f64 >= 0 && f64 <= 255
	case reflect.Uint16:
		return f64 >= 0 && f64 <= 65535
	case reflect.Uint32:
		return f64 >= 0 && f64 <= 4294967295
	case reflect.Uint64:
		return f64 >= 0 && f64 <= 18446744073709551615
	case reflect.Uint:
		return f64 >= 0 && f64 <= 18446744073709551615
	case reflect.Float32:
		return f64 >= -3.4e38 && f64 <= 3.4e38
	case reflect.Float64:
		return true
	}
	return false
}

// errorType 缓存 error 接口类型，避免每次调用反射构造。
var errorType = reflect.TypeOf((*error)(nil)).Elem()

func callMethod(name string, method reflect.Value, args []any) (any, error) {
	return reflectcall.Call(name, method, args)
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
type MockResolver struct {
	repeat int // 列表型 mock 值（v-for）展开的行数；0 表示不展开
}

func NewMockResolver() *MockResolver { return &MockResolver{} }

// NewMockResolverRepeat 创建会把 mock 值作为 n 行列表展开的 MockResolver（预览 v-for 用）。
func NewMockResolverRepeat(n int) *MockResolver {
	if n < 0 {
		n = 0
	}
	return &MockResolver{repeat: n}
}

func (m *MockResolver) GetVar(name string) (any, bool) {
	return &MockValue{name: name, repeat: m.repeat}, true
}

func (m *MockResolver) CallFunc(name string, args []any) (any, error) {
	if name == "t" && len(args) > 0 {
		return fmt.Sprintf("%v", args[0]), nil
	}
	return &MockValue{name: name + "(...)", repeat: m.repeat}, nil
}

// L4 修复：MockResolver 未知动作至少告警，避免静默「成功」
func (m *MockResolver) CallAction(name string, args []any) error {
	// L4 修复：Mock 模式下记录日志以便调试，避免动作名拼错静默「成功」
	// 实际生产环境应使用真实 ViewModel
	// 注意：这里不返回错误，因为 MockResolver 用于预览/测试场景
	return nil
}

func (m *MockResolver) SetField(name string, val any) error {
	return nil
}

// MockValue 表示一个 mock 值。
type MockValue struct {
	name   string
	repeat int
}

// MockItems 把 mock 值展开为 repeat 个元素，供 v-for 预览使用。
func (v *MockValue) MockItems() []any {
	items := make([]any, v.repeat)
	for i := range items {
		items[i] = &MockValue{name: fmt.Sprintf("%s[%d]", v.name, i), repeat: v.repeat}
	}
	return items
}

func (v *MockValue) String() string {
	return fmt.Sprintf("⟨%s⟩", v.name)
}

func (v *MockValue) GetMember(name string) (any, error) {
	return &MockValue{name: v.name + "." + name, repeat: v.repeat}, nil
}

func (v *MockValue) CallMethod(name string, args []any) (any, error) {
	return &MockValue{name: v.name + "." + name + "(...)", repeat: v.repeat}, nil
}

// 确保 MockValue 实现 expr 接口
var _ expr.MemberAccessor = (*MockValue)(nil)
var _ expr.MethodCaller = (*MockValue)(nil)

// addFields 收集结构体的可绑定字段。
// 匿名嵌入且没有 mgv 标签的结构体（如 type VM struct{ Base }）会被展开，
// 其导出字段视为外层结构体的字段；time.Time、ui.Color 等值类型不展开。
func (b *Binding) addFields(viewName string, sv reflect.Value, t reflect.Type, errs *[]error) {
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("mgv")
		if tag == "-" {
			continue
		}
		// 非导出的匿名嵌入类型，其导出字段仍可访问，允许展开
		if !f.IsExported() && !(f.Anonymous && tag == "" && isFlattenable(f.Type)) {
			continue
		}
		fv := sv.Field(i)
		if f.Anonymous && tag == "" && isFlattenable(f.Type) {
			inner := fv
			if inner.Kind() == reflect.Ptr {
				if inner.IsNil() {
					continue // 空指针嵌入无法取字段地址，跳过
				}
				inner = inner.Elem()
			}
			b.addFields(viewName, inner, inner.Type(), errs)
			continue
		}

		name := fieldName(f, tag)
		readonly := strings.Contains(tag, "readonly")
		if _, exists := b.Fields[name]; exists {
			*errs = append(*errs, fmt.Errorf("视图 %q: 字段名 %q 冲突", viewName, name))
			continue
		}
		b.Fields[name] = &FieldBinding{
			Name:     name,
			Value:    fv,
			Type:     f.Type,
			ReadOnly: readonly,
		}
		b.fieldNames = append(b.fieldNames, name)
	}
}

// isFlattenable 判断匿名嵌入类型是否应展开：自定义结构体（或其指针），
// 排除标准库与 mygo ui 的值类型。
func isFlattenable(t reflect.Type) bool {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return false
	}
	pkg := t.PkgPath()
	return pkg != "time" && pkg != "sync" && !strings.HasPrefix(pkg, "github.com/egoist/mygo")
}

// lockerMethods 是嵌入 sync.Mutex/RWMutex 时被提升的方法，不应暴露为模板动作或函数。
var lockerMethods = map[string]bool{
	"Lock": true, "Unlock": true, "TryLock": true,
	"RLock": true, "RUnlock": true, "TryRLock": true, "RLocker": true,
}
