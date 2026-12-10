package ext

import (
	"fmt"
	"reflect"
	"sort"
	"sync"

	"github.com/egoist/mygo/ui"
)

// ModelBinding 是一个 v-model 绑定。
// Ptr 为类型化指针（*string、*int、*float64、*bool、*[]string、
// *time.Time、*ui.Color）。ViewModel 模式下直接指向 ViewModel 字段；
// Resolver 模式下指向帧内临时变量，渲染结束后由渲染器对比回写。
type ModelBinding struct {
	Type ModelType
	Ptr  any
}

// Child 是一个具名子节点（槽实例），供组件读取属性、文本或渲染子树。
type Child struct {
	Tag    string         // 子节点标签（如 "first"、"menu-item"）
	ID     string         // 子节点 id（模板 id="..." 或 :id="..."），未设置时为空
	Props  map[string]any // 已求值的属性
	Text   string         // 收集的文本内容（含插值）
	Render func()         // 渲染该子节点的子树

	// HasChildren 报告该子节点是否含元素子节点（文本不算）。
	// Render 恒为非 nil，组件用它区分"自定义子树"与"仅属性/文本"两种用法。
	HasChildren bool
}

// Node 是传给 Spec.Render 的渲染上下文，由渲染器填充。
// 扩展只描述"如何调用控件"：读属性、取 v-model 指针、渲染子槽、触发事件；
// 表达式求值、v-model 回写与事件分发都由渲染器负责。
type Node struct {
	Tag      string                  // 完整标签（可能含 "ns:" 前缀）
	Props    map[string]any          // 已求值的属性（静态转换 / 动态求值）
	Models   map[string]*ModelBinding // v-model 绑定；键 "" 为无参 v-model
	Slots    map[string][]*Child     // 具名子槽（按声明顺序收集的同名子节点）
	Children func()                  // 普通子节点渲染（不含具名子槽）
	Text     string                  // 文本内容（含插值）
	Emit     func(event string, args ...any) // 触发使用处绑定的 @事件
	Events   map[string]bool         // 使用处实际绑定的事件名

	// OrderedChildren 按声明顺序保存全部子节点（含具名子槽），
	// 供需要保持顺序的组件使用（如 menu-button 的 menu-item/menu-separator）。
	OrderedChildren []*Child

	// 渲染器提供的服务，扩展按需使用。
	WithScope func(vars map[string]any, fn func()) // 在附加作用域变量中执行 fn（如列表行号）
	SVG       func(src, name string) *ui.SVG       // 按资源路径或命名图标加载 SVG
	Bitmap    func(name string) *ui.Bitmap         // 按 handle 名字取宿主注册的位图（实时查找，支持懒注册）
	Handle    func(name string) *ui.Handle         // 按变量名取 ui.Handle 指针
	ListState func(name string) *ui.ListState      // 按变量名取 ui.ListState 指针
	FieldPtr  func(name string) any                // 按变量名取类型化字段指针（ViewModel 模式）
	Var       func(name string) (any, bool)        // 变量查找（含作用域与 resolver）

	// specPropSet 记录 Spec 已声明的属性名集合，供 ApplyFallback 排除。
	specPropSet map[string]bool

	id string
}

// ID 返回节点的 id（模板 id="..." 或 :id="..."），未设置时为空。
func (n *Node) ID() string { return n.id }

// SetID 由渲染器写入节点 id。
func (n *Node) SetID(id string) { n.id = id }

// Has 报告使用处是否写了属性 name。
func (n *Node) Has(name string) bool {
	_, ok := n.Props[name]
	return ok
}

// Prop 返回已求值的属性值，未设置时返回 nil。
func (n *Node) Prop(name string) any { return n.Props[name] }

// Str 返回字符串属性，未设置时返回空串。
func (n *Node) Str(name string) string {
	v, ok := n.Props[name]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

// Float 返回数值属性（float64），未设置或类型不符时返回 0。
// N3 修复：支持所有数值类型。
func (n *Node) Float(name string) float64 {
	switch v := n.Props[name].(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	}
	return 0
}

// Int 返回整数属性，未设置或类型不符时返回 0。
// N3 修复：支持所有数值类型。
func (n *Node) Int(name string) int {
	switch v := n.Props[name].(type) {
	case int:
		return v
	case int8:
		return int(v)
	case int16:
		return int(v)
	case int32:
		return int(v)
	case int64:
		return int(v)
	case uint:
		return int(v)
	case uint8:
		return int(v)
	case uint16:
		return int(v)
	case uint32:
		return int(v)
	case uint64:
		return int(v)
	case float64:
		return int(v)
	case float32:
		return int(v)
	}
	return 0
}

// Bool 返回布尔属性，未设置时返回 false。
// N3 修复：支持所有数值类型零值判断。
func (n *Node) Bool(name string) bool {
	switch v := n.Props[name].(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case float32:
		return v != 0
	case int:
		return v != 0
	case int8:
		return v != 0
	case int16:
		return v != 0
	case int32:
		return v != 0
	case int64:
		return v != 0
	case uint:
		return v != 0
	case uint8:
		return v != 0
	case uint16:
		return v != 0
	case uint32:
		return v != 0
	case uint64:
		return v != 0
	case string:
		return v != ""
	case nil:
		return false
	default:
		// 使用反射检查零值
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
			return !rv.IsNil()
		case reflect.Struct:
			return true // 非空结构体为 true
		default:
			return true
		}
	}
}

// Color 返回颜色属性（渲染器已把静态色名/十六进制与动态颜色求值为 ui.Color）。
func (n *Node) Color(name string) ui.Color {
	if c, ok := n.Props[name].(ui.Color); ok {
		return c
	}
	return ui.Color{}
}

// FloatList 返回浮点列表属性（如 padding="16 18"），转为 []float32。
func (n *Node) FloatList(name string) []float32 {
	switch v := n.Props[name].(type) {
	case []float64:
		out := make([]float32, len(v))
		for i, f := range v {
			out[i] = float32(f)
		}
		return out
	case []float32:
		return v
	}
	return nil
}

// Strings 返回字符串数组属性。
func (n *Node) Strings(name string) []string {
	switch v := n.Props[name].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, len(v))
		for i, e := range v {
			if s, ok := e.(string); ok {
				out[i] = s
			} else {
				out[i] = fmt.Sprintf("%v", e)
			}
		}
		return out
	}
	return nil
}

// Model 返回 v-model 当前值；无参形式用 Model()，带参形式用 Model("low")。
// 未绑定时返回 nil。
func (n *Node) Model(name ...string) any {
	b := n.modelBinding(name...)
	if b == nil {
		return nil
	}
	return derefModel(b.Ptr)
}

// ModelPtr 返回 v-model 的类型化指针，供直接传给控件。
// 未绑定时返回 nil；控件实现需自行处理 nil。
func (n *Node) ModelPtr(name ...string) any {
	b := n.modelBinding(name...)
	if b == nil {
		return nil
	}
	return b.Ptr
}

func (n *Node) modelBinding(name ...string) *ModelBinding {
	key := ""
	if len(name) > 0 {
		key = name[0]
	}
	return n.Models[key]
}

// derefModel 解引用类型化指针取当前值；nil 指针返回 nil。
func derefModel(ptr any) any {
	if ptr == nil {
		return nil
	}
	rv := reflect.ValueOf(ptr)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil
		}
		return rv.Elem().Interface()
	}
	return nil
}

// Slot 返回具名子槽的渲染函数（按顺序渲染全部同名子节点）；无该槽时返回 nil。
func (n *Node) Slot(name string) func() {
	children := n.Slots[name]
	if len(children) == 0 {
		return nil
	}
	return func() {
		for _, ch := range children {
			if ch.Render != nil {
				ch.Render()
			}
		}
	}
}

// SlotChildren 返回具名子槽的全部子节点，供组件逐个读取属性（如菜单项、列定义）。
func (n *Node) SlotChildren(name string) []*Child { return n.Slots[name] }

// HasEvent 报告使用处是否绑定了事件 name。
func (n *Node) HasEvent(name string) bool { return n.Events[name] }

// Layout 应用通用布局属性（padding gap grow fill width height radius
// background border tooltip disabled hidden），返回链式调用后的元素。
// N4 修复：使用 Has 检查属性是否存在，区分「未设置」与零值。
func (n *Node) Layout(el ui.Element) ui.Element {
	if vals := n.FloatList("padding"); len(vals) > 0 {
		el = el.Padding(vals...)
	}
	if n.Has("gap") {
		el = el.Gap(float32(n.Float("gap")))
	}
	if n.Has("grow") {
		el = el.Grow(float32(n.Float("grow")))
	}
	if n.Bool("fill") {
		el = el.Fill()
	}
	if n.Has("width") {
		el = el.Width(float32(n.Float("width")))
	}
	if n.Has("height") {
		el = el.Height(float32(n.Float("height")))
	}
	if n.Has("radius") {
		el = el.Radius(float32(n.Float("radius")))
	}
	if col := n.Color("background"); col != (ui.Color{}) {
		el = el.Background(col)
	}
	if n.Has("border") {
		if col := n.Color("border"); col != (ui.Color{}) {
			el = el.Border(1, col)
		}
	}
	if s := n.Str("tooltip"); s != "" {
		el = el.Tooltip(s)
	}
	if n.Bool("disabled") {
		el = el.Disabled(true)
	}
	if n.Bool("hidden") {
		el = el.Hidden(true)
	}
	return el
}

// ApplyClick 在使用处绑定了 @click 时注册点击回调。
func (n *Node) ApplyClick(el ui.Element) ui.Element {
	if n.HasEvent("click") {
		el = el.OnClick(func() { n.Emit("click") })
	}
	return el
}

// SetSpecProps 设置 Spec 已声明的属性名集合（由渲染器调用）。
func (n *Node) SetSpecProps(names map[string]bool) {
	n.specPropSet = names
}

// ApplyFallback 将 Spec 未声明的属性透传给 Element 的链式方法。
//
// 对于 n.Props 中不在 Spec 声明集合内的属性，按 kebab→PascalCase 转换
// 为方法名，在 Element 类型的方法缓存中查找。若方法存在且签名为
// "接收 1 个参数、返回 Element"，则尝试类型转换后调用。
// 方法不存在或类型不匹配时静默跳过，不报错、不 panic。
// C4 修复：文档化适用模式 - 仅宽松模式可达，严格模式下未声明属性应报错。
// 建议：在严格模式下禁用 ApplyFallback，或显式声明所有属性。
func (n *Node) ApplyFallback(el ui.Element) ui.Element {
	if len(n.Props) == 0 {
		return el
	}

	elType := reflect.TypeOf(el)
	methods := getElementMethods(elType)

	// N1 修复：按属性名排序，确保确定性
	names := make([]string, 0, len(n.Props))
	for name := range n.Props {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		val := n.Props[name]
		// 跳过 Spec 已声明的属性（由 Spec.Render 自行处理）。
		if n.specPropSet[name] {
			continue
		}

		// kebab-case → PascalCase（如 "font-size" → "FontSize"）。
		methodName := kebabToPascal(name)
		if methodName == "" {
			continue
		}

		m, ok := methods[methodName]
		if !ok {
			continue
		}

		// 检查签名：接收 1 个参数，返回 1 个 Element。
		mt := m.Type
		if mt.NumIn() != 2 || mt.NumOut() != 1 { // 第 0 个参数是 receiver
			continue
		}
		if mt.Out(0) != elType {
			continue
		}

		// 尝试将值转换为方法参数类型。
		paramType := mt.In(1)
		arg, ok := convertForMethod(val, paramType)
		if !ok {
			continue
		}

		// 调用方法，返回新的 Element。
		results := m.Func.Call([]reflect.Value{reflect.ValueOf(el), arg})
		if newEl, ok := results[0].Interface().(ui.Element); ok {
			el = newEl
		}
	}

	return el
}

// getElementMethods 获取 Element 类型的方法缓存（按方法名索引）。
// 为避免循环依赖，直接使用 reflect 包内部缓存。
var (
	elementMethodLocalCache = make(map[reflect.Type]map[string]reflect.Method)
	elementMethodLocalMu    sync.RWMutex
)

func getElementMethods(t reflect.Type) map[string]reflect.Method {
	elementMethodLocalMu.RLock()
	if m, ok := elementMethodLocalCache[t]; ok {
		elementMethodLocalMu.RUnlock()
		return m
	}
	elementMethodLocalMu.RUnlock()

	methods := make(map[string]reflect.Method)
	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)
		methods[m.Name] = m
	}

	elementMethodLocalMu.Lock()
	if existing, ok := elementMethodLocalCache[t]; ok {
		elementMethodLocalMu.Unlock()
		return existing
	}
	elementMethodLocalCache[t] = methods
	elementMethodLocalMu.Unlock()

	return methods
}

// kebabToPascal 将 kebab-case 转为 PascalCase。
// 如 "font-size" → "FontSize"，"align-items" → "AlignItems"。
func kebabToPascal(s string) string {
	var b []byte
	upper := true
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '-' {
			upper = true
			continue
		}
		if upper {
			if c >= 'a' && c <= 'z' {
				c -= 32 // 转大写
			}
			upper = false
		}
		b = append(b, c)
	}
	return string(b)
}

// convertForMethod 尝试将值转换为方法参数类型。
// 支持：直接赋值、数值转换（float64→float32/int 等）、string→string。
// N2 修复：禁止 int→string 隐式转换（会产生乱码字符）。
func convertForMethod(val any, target reflect.Type) (reflect.Value, bool) {
	if val == nil {
		return reflect.Zero(target), target.Kind() == reflect.Ptr || target.Kind() == reflect.Interface ||
			target.Kind() == reflect.Slice || target.Kind() == reflect.Map ||
			target.Kind() == reflect.Chan || target.Kind() == reflect.Func
	}

	v := reflect.ValueOf(val)
	if v.Type().AssignableTo(target) {
		return v, true
	}
	
	// N2 修复：禁止 int→string 隐式转换
	if target.Kind() == reflect.String && isNumericKind(v.Kind()) {
		return reflect.Zero(target), false
	}
	
	if v.Type().ConvertibleTo(target) {
		// 数值转换（float64→float32、int→float32 等）。
		switch target.Kind() {
		case reflect.Float32, reflect.Float64,
			reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return v.Convert(target), true
		case reflect.String:
			// 只允许 string→string（已在 AssignableTo 处理）
			return reflect.Zero(target), false
		}
		return v.Convert(target), true
	}

	return reflect.Zero(target), false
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
