// Package render 实现 DSL 节点树到 mygo ui 调用的翻译。
package render

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	"github.com/oneo-me/onevra/source/theme"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// Resolver 提供渲染时的标识符解析。
type Resolver interface {
	expr.Context
	CallAction(name string, args []any) error
	SetField(name string, val any) error
}

// View 表示一个已编译的视图。
type View struct {
	Name  string
	Theme string
	Root  *Node
}

// Node 表示一个已编译的渲染节点。
type Node struct {
	Pos            parser.Pos
	Tag            string
	Attrs          map[string]*Attr
	Children       []*Node
	Text           string
	Interpolations []*Interpolation
	VIf            expr.Expr
	VElseIf        expr.Expr
	IsElse         bool
	VFor           *VFor
	VModel         string
}

// Attr 表示一个已编译的属性。
type Attr struct {
	Pos         parser.Pos
	Name        string
	Value       string      // 静态值
	Converted   any         // 类型转换后的静态值
	IsDynamic   bool
	Expr        expr.Expr
	IsEvent     bool
	EventAction string
	IsVModel    bool
	VModelName  string
	ResolvedSrc string // 静态资源解析后的路径
}

// Interpolation 表示一个文本插值。
type Interpolation struct {
	Expr        expr.Expr
	Raw         string
	Placeholder string // 编译期预计算的 "{{...}}" 占位串，避免每帧拼接
}

// VFor 表示 v-for 指令。
type VFor struct {
	Var   string
	Index string
	Item  string
	Expr  expr.Expr
}

// Shortcut 表示一个已编译的快捷键。
type Shortcut struct {
	Mod      string
	Key      string
	Global   bool
	Action   string
	WhenExpr expr.Expr
	// 加载期预解析结果，避免每帧重复字符串解析与闭包分配
	Mods    ui.Modifiers
	KeyCode ui.Key
	fn      func()
}

// Renderer 管理渲染过程。
type Renderer struct {
	views     map[string]*View
	shortcuts []*Shortcut
	registry  *schema.Registry
	resolver  Resolver
	scope     scopeStack
	errSeen   map[string]bool // 去重运行时错误
	svgCache  map[string]*ui.SVG // 缓存已加载的 SVG
	host      HostAccess         // 宿主提供的图标、翻译等
	customComps map[string]any   // 自定义组件原型
	theme     *ui.Theme          // 当前帧主题，供 theme 变量与静态色名解析
}

// HostAccess 提供渲染期宿主能力。
type HostAccess struct {
	Icons  map[string]*ui.SVG // 命名图标
	Images map[string]func(int) *ui.Bitmap
	SVGs   map[string][]byte // 嵌入的 SVG 文件内容
	Provide []any            // 宿主依赖注入对象（WithProvide）
}

// colorType 缓存 ui.Color 类型，用于自定义组件颜色字段识别。
var colorType = reflect.TypeOf(ui.Color{})

// scope 是渲染作用域中的一个变量绑定。
type scope struct {
	name  string
	value any
}

// scopeStack 是渲染期的作用域栈，避免每节点分配 map。
type scopeStack struct {
	data  []scope
	spans []int // 每层 push 的起始位置
}

func (s *scopeStack) push() {
	s.spans = append(s.spans, len(s.data))
}

func (s *scopeStack) pop() {
	if len(s.spans) == 0 {
		return
	}
	top := s.spans[len(s.spans)-1]
	s.data = s.data[:top]
	s.spans = s.spans[:len(s.spans)-1]
}

func (s *scopeStack) set(name string, value any) {
	s.data = append(s.data, scope{name: name, value: value})
}

func (s *scopeStack) get(name string) (any, bool) {
	for i := len(s.data) - 1; i >= 0; i-- {
		if s.data[i].name == name {
			return s.data[i].value, true
		}
	}
	return nil, false
}

// New 创建渲染器。
func New(views map[string]*View, shortcuts []*Shortcut, reg *schema.Registry, resolver Resolver, host HostAccess, customComps map[string]any) *Renderer {
	return &Renderer{
		views:       views,
		shortcuts:   shortcuts,
		registry:    reg,
		resolver:    resolver,
		errSeen:     make(map[string]bool),
		svgCache:    make(map[string]*ui.SVG),
		host:        host,
		customComps: customComps,
	}
}

// Render 渲染指定视图。
func (r *Renderer) Render(c interface{}, viewName string) {
	ctx, ok := c.(*ui.Context)
	if !ok {
		return
	}
	v, ok := r.views[viewName]
	if !ok {
		return
	}

	// 应用主题
	if v.Theme != "" {
		theme.Apply(ctx)
	}
	r.theme = ctx.Theme()

	// 注册本帧生效的快捷键
	r.applyShortcuts(ctx)

	if v.Root != nil {
		r.renderNode(ctx, v.Root)
	}
}

func (r *Renderer) renderNode(c *ui.Context, n *Node) {
	if n == nil {
		return
	}

	// v-if 条件渲染
	if n.VIf != nil {
		val, err := r.evalExpr(n.VIf)
		if err != nil {
			r.logError(n.Pos, err)
			return
		}
		if !toBool(val) {
			return
		}
	}

	// v-else-if
	if n.VElseIf != nil {
		val, err := r.evalExpr(n.VElseIf)
		if err != nil {
			r.logError(n.Pos, err)
			return
		}
		if !toBool(val) {
			return
		}
	}

	// v-for 循环
	if n.VFor != nil {
		r.renderVFor(c, n)
		return
	}

	// 按标签渲染
	r.renderByTag(c, n)
}

// renderByTag 根据节点标签分发渲染。
func (r *Renderer) renderByTag(c *ui.Context, n *Node) {
	switch n.Tag {
	case "column":
		r.renderColumn(c, n)
	case "row":
		r.renderRow(c, n)
	case "scroll":
		r.renderScroll(c, n)
	case "divider":
		r.renderDivider(c, n)
	case "text":
		r.renderText(c, n)
	case "icon":
		r.renderIcon(c, n)
	case "image":
		r.renderImage(c, n)
	case "button":
		r.renderButton(c, n)
	case "switch":
		r.renderSwitch(c, n)
	case "tabs":
		r.renderTabs(c, n)
	case "number-input":
		r.renderNumberInput(c, n)
	case "text-input":
		r.renderTextInput(c, n)
	case "list":
		r.renderList(c, n)
	case "item", "empty":
		// 列表行模板 / 空态包装节点：渲染其子内容
		r.renderChildren(c, n.Children)
	default:
		// 尝试自定义组件
		if proto, ok := r.customComps[n.Tag]; ok {
			r.renderCustomComponent(c, n, proto)
		} else {
			r.logError(n.Pos, fmt.Errorf("未知组件 %q", n.Tag))
		}
	}
}

func (r *Renderer) renderColumn(c *ui.Context, n *Node) {
	el := ui.Column(c)
	el = r.applyLayoutProps(el, n)
	r.applyEvents(el, n)
	if len(n.Children) > 0 {
		el.Children(func() {
			r.renderChildren(c, n.Children)
		})
	}
}

// renderChildren 渲染子节点列表，处理 v-if/v-else-if/v-else 条件链。
func (r *Renderer) renderChildren(c *ui.Context, children []*Node) {
	lastCondTrue := false // 上一个 v-if/v-else-if 是否为 true
	for _, child := range children {
		if child.VIf != nil {
			// v-if 节点：独立判断
			val, err := r.evalExpr(child.VIf)
			if err != nil {
				r.logError(child.Pos, err)
				lastCondTrue = false
				continue
			}
			lastCondTrue = toBool(val)
			if lastCondTrue {
				r.renderNodeSkipCond(c, child)
			}
		} else if child.VElseIf != nil {
			// v-else-if：仅当前面的条件为 false 时才判断
			if lastCondTrue {
				continue
			}
			val, err := r.evalExpr(child.VElseIf)
			if err != nil {
				r.logError(child.Pos, err)
				lastCondTrue = false
				continue
			}
			lastCondTrue = toBool(val)
			if lastCondTrue {
				r.renderNodeSkipCond(c, child)
			}
		} else if child.IsElse {
			// v-else：仅当前面的条件为 false 时渲染
			if !lastCondTrue {
				r.renderNodeSkipCond(c, child)
			}
			lastCondTrue = false // 重置，避免影响后续无关节点
		} else {
			// 普通节点：直接渲染，重置条件状态
			lastCondTrue = false
			r.renderNode(c, child)
		}
	}
}

// renderNodeSkipCond 渲染节点但跳过条件检查（条件已由 renderChildren 处理）。
func (r *Renderer) renderNodeSkipCond(c *ui.Context, n *Node) {
	if n == nil {
		return
	}
	// v-for 循环
	if n.VFor != nil {
		r.renderVFor(c, n)
		return
	}
	// 按标签渲染
	r.renderByTag(c, n)
}

func (r *Renderer) renderRow(c *ui.Context, n *Node) {
	el := ui.Row(c)
	// align-items 需要在 Row 类型上调用
	if a, ok := n.Attrs["align"]; ok {
		switch r.stringAttr(a) {
		case "center":
			el.AlignItems(ui.Center)
		case "start":
			el.AlignItems(ui.Start)
		case "end":
			el.AlignItems(ui.End)
		}
	}
	el = r.applyLayoutProps(el, n)
	r.applyEvents(el, n)
	if len(n.Children) > 0 {
		el.Children(func() {
			r.renderChildren(c, n.Children)
		})
	}
}

func (r *Renderer) renderScroll(c *ui.Context, n *Node) {
	el := ui.Scroll(c)
	el = r.applyLayoutProps(el, n)
	if len(n.Children) > 0 {
		el.Children(func() {
			r.renderChildren(c, n.Children)
		})
	}
}

func (r *Renderer) renderDivider(c *ui.Context, n *Node) {
	ui.Divider(c)
}

func (r *Renderer) renderText(c *ui.Context, n *Node) {
	text := r.collectText(n)
	el := ui.Text(c, text)
	el = r.applyLayoutProps(el, n)
	r.applyEvents(el, n)

	// 文本样式
	if a, ok := n.Attrs["font-size"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el.FontSize(v)
		}
	}
	if a, ok := n.Attrs["color"]; ok {
		if col := r.colorAttr(a); col != (ui.Color{}) {
			el.TextColor(col)
		}
	}
	if a, ok := n.Attrs["single-line"]; ok {
		if r.boolAttr(a) {
			el.SingleLine()
		}
	}
	if a, ok := n.Attrs["cursor"]; ok {
		if v := r.stringAttr(a); v == "pointer" {
			el.Cursor(ui.CursorPointer)
		}
	}
	if a, ok := n.Attrs["bold"]; ok {
		if r.boolAttr(a) {
			el.Bold()
		}
	}
}

// collectText 递归收集节点及其子文本节点的文本内容（含插值解析）。
func (r *Renderer) collectText(n *Node) string {
	// 快路径：无子文本节点时直接返回自身解析结果，省去 Builder 分配
	hasChildText := false
	for _, child := range n.Children {
		if child.Tag == "" {
			hasChildText = true
			break
		}
	}
	if !hasChildText {
		if n.Text == "" {
			return ""
		}
		return r.resolveText(n)
	}
	var sb strings.Builder
	if n.Text != "" {
		sb.WriteString(r.resolveText(n))
	}
	for _, child := range n.Children {
		if child.Tag == "" {
			sb.WriteString(r.resolveText(child))
		}
	}
	return sb.String()
}

func (r *Renderer) renderIcon(c *ui.Context, n *Node) {
	var svg *ui.SVG
	// 从 ResolvedSrc 加载嵌入的 SVG 文件
	if a, ok := n.Attrs["src"]; ok {
		if a.ResolvedSrc != "" {
			svg = r.loadSVG(a.ResolvedSrc)
		}
	}
	// 从命名图标加载
	if svg == nil {
		if a, ok := n.Attrs["name"]; ok {
			name := r.stringAttr(a)
			svg = r.loadNamedIcon(name)
		}
	}
	if svg == nil {
		svg = &ui.SVG{}
	}
	el := ui.Icon(c, svg)
	if a, ok := n.Attrs["size"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el.FontSize(v)
		}
	}
	if a, ok := n.Attrs["color"]; ok {
		if col := r.colorAttr(a); col != (ui.Color{}) {
			el.TextColor(col)
		}
	}
}

func (r *Renderer) renderImage(c *ui.Context, n *Node) {
	// TODO: 从 ResolvedSrc 加载位图
	// 暂时用空 ImageSource
	el := ui.Image(c, nil)
	if a, ok := n.Attrs["width"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el.Width(v)
		}
	}
	if a, ok := n.Attrs["height"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el.Height(v)
		}
	}
}

func (r *Renderer) renderButton(c *ui.Context, n *Node) {
	label := r.collectText(n)
	variant := components.ButtonPrimary
	if a, ok := n.Attrs["variant"]; ok {
		switch r.stringAttr(a) {
		case "outline":
			variant = components.ButtonOutline
		case "secondary":
			variant = components.ButtonSecondary
		case "ghost":
			variant = components.ButtonGhost
		}
	}
	el := components.Button(c, label, variant)
	el = r.applyLayoutProps(el, n)

	// label 无障碍名
	if a, ok := n.Attrs["label"]; ok {
		el.Label(r.stringAttr(a))
	}

	// 点击事件
	if a, ok := n.Attrs["click"]; ok {
		if a.IsEvent {
			captured := r.captureScope()
			el.OnClick(func() {
				r.withScope(captured, func() { r.callAction(a.EventAction, n.Pos) })
			})
		}
	}
}

func (r *Renderer) renderSwitch(c *ui.Context, n *Node) {
	var ptr *bool
	if n.VModel != "" {
		ptr = r.boolPtr(n.VModel)
	}
	label := ""
	if a, ok := n.Attrs["label"]; ok {
		label = r.stringAttr(a)
	}
	var opts []components.SwitchOptions
	if a, ok := n.Attrs["hide-label"]; ok {
		if r.boolAttr(a) {
			opts = append(opts, components.SwitchOptions{HideLabel: true})
		}
	}
	components.Switch(c, ptr, label, opts...)
}

func (r *Renderer) renderTabs(c *ui.Context, n *Node) {
	var selected *int
	if n.VModel != "" {
		selected = r.intPtr(n.VModel)
	}
	// 收集标签：优先从 labels 属性获取，否则从 <tab> 子节点获取
	var labels []string
	if a, ok := n.Attrs["labels"]; ok {
		if a.IsDynamic {
			val, err := r.evalExpr(a.Expr)
			if err == nil {
				if ss, ok := toStrSlice(val); ok {
					labels = ss
				}
			}
		}
	}
	if len(labels) == 0 {
		for _, child := range n.Children {
			if child.Tag == "tab" {
				labels = append(labels, r.resolveText(child))
			}
		}
	}
	variant := components.TabsUnderline
	if a, ok := n.Attrs["segmented"]; ok {
		if r.boolAttr(a) {
			variant = components.TabsSegmented
		}
	}
	if a, ok := n.Attrs["variant"]; ok {
		switch r.stringAttr(a) {
		case "segmented":
			variant = components.TabsSegmented
		case "underline":
			variant = components.TabsUnderline
		}
	}
	parts := components.Tabs(c, selected, variant, labels...)
	_ = parts
}

func (r *Renderer) renderNumberInput(c *ui.Context, n *Node) {
	var ptr *float64
	if n.VModel != "" {
		ptr = r.floatPtr(n.VModel)
	}
	lo, hi, step := 0.0, 100.0, 1.0
	if a, ok := n.Attrs["min"]; ok {
		if v := r.floatAttr(a); v != 0 {
			lo = float64(v)
		}
	}
	if a, ok := n.Attrs["max"]; ok {
		if v := r.floatAttr(a); v != 0 {
			hi = float64(v)
		}
	}
	if a, ok := n.Attrs["step"]; ok {
		if v := r.floatAttr(a); v > 0 {
			step = float64(v)
		}
	}
	// 确保 ptr 不为 nil 且值有效
	if ptr == nil {
		tmp := 0.0
		ptr = &tmp
	}
	if *ptr < lo || *ptr > hi {
		*ptr = lo
	}
	el := components.NumberInput(c, ptr, lo, hi, step)
	if a, ok := n.Attrs["width"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el.Width(v)
		}
	}
}

func (r *Renderer) renderTextInput(c *ui.Context, n *Node) {
	var ptr *string
	if n.VModel != "" {
		ptr = r.stringPtr(n.VModel)
	}
	// bare：无内边距/背景/边框的裸输入框（ui.TextInputBase）
	var el ui.Element
	if a, ok := n.Attrs["bare"]; ok && r.boolAttr(a) {
		el = ui.TextInputBase(c, ptr)
	} else {
		el = ui.TextInput(c, ptr)
	}
	el = r.applyLayoutProps(el, n)

	if a, ok := n.Attrs["font-size"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el.FontSize(v)
		}
	}
	if a, ok := n.Attrs["placeholder"]; ok {
		el.Placeholder(r.stringAttr(a))
	}
	if a, ok := n.Attrs["label"]; ok {
		el.Label(r.stringAttr(a))
	}
	// bind 属性：从 resolver 获取 ui.Handle
	if a, ok := n.Attrs["bind"]; ok {
		handleName := r.stringAttr(a)
		if handle := r.handlePtr(handleName); handle != nil {
			el.Bind(handle)
		}
	}

	// 事件
	if a, ok := n.Attrs["change"]; ok && a.IsEvent {
		captured := r.captureScope()
		el.OnChange(func() {
			r.withScope(captured, func() { r.callAction(a.EventAction, n.Pos) })
		})
	}
	if a, ok := n.Attrs["submit"]; ok && a.IsEvent {
		captured := r.captureScope()
		el.OnSubmit(func() {
			r.withScope(captured, func() { r.callAction(a.EventAction, n.Pos) })
		})
	}
}

// renderList 渲染虚拟化列表：state 绑定 ui.ListState，count 为项数，
// <item> 为行模板（作用域变量 i 为行号），<empty> 为空态内容。
func (r *Renderer) renderList(c *ui.Context, n *Node) {
	var state *ui.ListState
	if a, ok := n.Attrs["state"]; ok {
		state = r.listStatePtr(r.stringAttr(a))
	}
	count := 0
	if a, ok := n.Attrs["count"]; ok {
		count = int(r.floatAttr(a))
	}

	// 行模板与空态
	var itemNode, emptyNode *Node
	for _, child := range n.Children {
		switch child.Tag {
		case "item":
			itemNode = child
		case "empty":
			emptyNode = child
		}
	}

	// ListState 配置须在构建前写入
	if state != nil {
		if a, ok := n.Attrs["selected"]; ok {
			if ptr := r.intPtr(r.stringAttr(a)); ptr != nil {
				state.Selected = ptr
			}
		}
		if a, ok := n.Attrs["keep-accent"]; ok && r.boolAttr(a) {
			state.KeepAccent = true
		}
		if a, ok := n.Attrs["key"]; ok {
			if v, ok := r.resolver.GetVar(r.stringAttr(a)); ok {
				if fn, ok := v.(func(int) any); ok {
					state.Key = fn
				}
			}
		}
		if a, ok := n.Attrs["label"]; ok {
			if v, ok := r.resolver.GetVar(r.stringAttr(a)); ok {
				if fn, ok := v.(func(int) string); ok {
					state.Label = fn
				}
			}
		}
	}

	var el ui.Element
	if itemNode != nil {
		el = ui.List(c, state, count, func(i int) {
			r.scope.push()
			r.scope.set("i", i)
			r.renderNodeSkipCond(c, itemNode)
			r.scope.pop()
		})
	} else {
		el = ui.List(c, state, count, func(int) {})
	}
	el = r.applyLayoutProps(el, n)

	// 空态内容
	if count == 0 && emptyNode != nil {
		el.Children(func() {
			r.renderNode(c, emptyNode)
		})
	}

	// 事件
	if a, ok := n.Attrs["submit"]; ok && a.IsEvent {
		captured := r.captureScope()
		el.OnSubmit(func() {
			r.withScope(captured, func() { r.callAction(a.EventAction, n.Pos) })
		})
	}
	if a, ok := n.Attrs["change"]; ok && a.IsEvent {
		captured := r.captureScope()
		el.OnChange(func() {
			r.withScope(captured, func() { r.callAction(a.EventAction, n.Pos) })
		})
	}
}

// renderCustomComponent 渲染自定义组件。
func (r *Renderer) renderCustomComponent(c *ui.Context, n *Node, proto any) {
	// 查找 Render 方法
	t := reflect.TypeOf(proto)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	
	// 创建实例（浅拷贝原型）
	instance := reflect.New(t)
	instance.Elem().Set(reflect.ValueOf(proto).Elem())

	// 注入宿主依赖：把 provide 对象赋给可赋值的接口/指针字段（依赖），
	// 跳过值类型属性与函数字段；未提供时保持零值，由组件自行兜底。
	instVal := instance.Elem()
	if len(r.host.Provide) > 0 {
		for i := 0; i < instVal.NumField(); i++ {
			f := instVal.Field(i)
			ft := t.Field(i)
			if !ft.IsExported() || !f.CanSet() {
				continue
			}
			if f.Kind() != reflect.Interface && f.Kind() != reflect.Ptr {
				continue
			}
			if !f.IsNil() {
				continue
			}
			for _, p := range r.host.Provide {
				pv := reflect.ValueOf(p)
				if pv.IsValid() && pv.Type().AssignableTo(f.Type()) {
					f.Set(pv)
					break
				}
			}
		}
	}

	// 设置属性
	for name, attr := range n.Attrs {
		if attr.IsEvent {
			// 事件：@done → OnDone func() 字段，触发时执行动作
			field := instVal.FieldByName("On" + kebabToPascal(name))
			if !field.IsValid() || !field.CanSet() || field.Kind() != reflect.Func {
				continue
			}
			ft := field.Type()
			if ft.NumIn() != 0 || ft.NumOut() != 0 {
				continue
			}
			action, pos := attr.EventAction, n.Pos
			captured := r.captureScope()
			field.Set(reflect.MakeFunc(ft, func([]reflect.Value) []reflect.Value {
				r.withScope(captured, func() { r.callAction(action, pos) })
				return nil
			}))
			continue
		}
		field := instVal.FieldByName(kebabToPascal(name))
		if !field.IsValid() || !field.CanSet() {
			continue
		}
		val := r.resolveAttrValue(attr)
		if val == nil {
			continue
		}
		vv := reflect.ValueOf(val)
		switch {
		case vv.Type().AssignableTo(field.Type()):
			field.Set(vv)
		case field.Type() == colorType:
			// 颜色字段：解包 colorAccessor / ui.Color
			if col, ok := asColor(val); ok {
				field.Set(reflect.ValueOf(col))
			}
		case isNumericKind(vv.Kind()) && isNumericKind(field.Kind()) && vv.Type().ConvertibleTo(field.Type()):
			// 静态属性转换结果是 float64/int，按字段类型收窄（如 Size float32、Id int64）
			field.Set(vv.Convert(field.Type()))
		}
	}
	
	// 调用 Render 方法
	renderMethod := instance.MethodByName("Render")
	if renderMethod.IsValid() {
		renderMethod.Call([]reflect.Value{reflect.ValueOf(c)})
	}
}

// resolveAttrValue 解析属性值为 Go 值。
func (r *Renderer) resolveAttrValue(a *Attr) any {
	if a.IsDynamic {
		val, err := r.evalExpr(a.Expr)
		if err != nil {
			r.logError(a.Pos, err)
			return nil
		}
		return val
	}
	if a.Converted != nil {
		return a.Converted
	}
	return a.Value
}

func upperFirst(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// kebabToPascal 把属性名转为 PascalCase 字段名。
// 兼容 kebab-case（clip-id → ClipId）与 camelCase（clipId → ClipId）。
func kebabToPascal(s string) string {
	if !strings.Contains(s, "-") {
		return upperFirst(s)
	}
	var b strings.Builder
	for _, part := range strings.Split(s, "-") {
		b.WriteString(upperFirst(part))
	}
	return b.String()
}

// isNumericKind 判断反射类型是否为数值（整数/无符号/浮点）。
func isNumericKind(k reflect.Kind) bool {
	switch k {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func (r *Renderer) renderVFor(c *ui.Context, n *Node) {
	val, err := r.evalExpr(n.VFor.Expr)
	if err != nil {
		r.logError(n.Pos, err)
		return
	}

	// 遍历集合
	items := toSlice(val)
	for i, item := range items {
		r.scope.push()
		if n.VFor.Var != "" {
			r.scope.set(n.VFor.Var, item)
		}
		if n.VFor.Item != "" {
			r.scope.set(n.VFor.Item, item)
		}
		if n.VFor.Index != "" {
			r.scope.set(n.VFor.Index, i)
		}
		// 直接按标签渲染，避免再次触发 v-for
		r.renderByTag(c, n)
		r.scope.pop()
	}
}

// applyLayoutProps 应用通用布局属性。
func (r *Renderer) applyLayoutProps(el ui.Element, n *Node) ui.Element {
	if a, ok := n.Attrs["padding"]; ok {
		if vals := r.floatListAttr(a); len(vals) > 0 {
			el = el.Padding(vals...)
		}
	}
	if a, ok := n.Attrs["gap"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el = el.Gap(v)
		}
	}
	if a, ok := n.Attrs["grow"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el = el.Grow(v)
		}
	}
	if a, ok := n.Attrs["fill"]; ok {
		if r.boolAttr(a) {
			el = el.Fill()
		}
	}
	if a, ok := n.Attrs["width"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el = el.Width(v)
		}
	}
	if a, ok := n.Attrs["height"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el = el.Height(v)
		}
	}
	if a, ok := n.Attrs["radius"]; ok {
		if v := r.floatAttr(a); v > 0 {
			el = el.Radius(v)
		}
	}
	if a, ok := n.Attrs["background"]; ok {
		if col := r.colorAttr(a); col != (ui.Color{}) {
			el = el.Background(col)
		}
	}
	// border: "1 <color>" 或动态颜色
	if a, ok := n.Attrs["border"]; ok {
		if a.IsDynamic {
			if col := r.colorAttr(a); col != (ui.Color{}) {
				el = el.Border(1, col)
			}
		}
	}
	return el
}

// captureScope 快照当前作用域（v-for 变量）；为空时返回 nil 避免分配。
func (r *Renderer) captureScope() []scope {
	if len(r.scope.data) == 0 {
		return nil
	}
	return append([]scope(nil), r.scope.data...)
}

// withScope 在临时恢复捕获作用域的情况下执行 fn。
func (r *Renderer) withScope(s []scope, fn func()) {
	if s == nil {
		fn()
		return
	}
	saved := r.scope.data
	r.scope.data = s
	fn()
	r.scope.data = saved
}

// applyEvents 应用事件处理。
func (r *Renderer) applyEvents(el ui.Element, n *Node) {
	if a, ok := n.Attrs["click"]; ok && a.IsEvent {
		// 捕获当前作用域（v-for 变量），事件触发时恢复
		captured := r.captureScope()
		el.OnClick(func() {
			r.withScope(captured, func() { r.callAction(a.EventAction, n.Pos) })
		})
	}
}

// 辅助方法

func (r *Renderer) evalExpr(e expr.Expr) (any, error) {
	return e.Eval(r)
}

func (r *Renderer) GetVar(name string) (any, bool) {
	// 先查作用域
	if v, ok := r.scope.get(name); ok {
		return v, true
	}
	// theme 变量：暴露当前主题
	if name == "theme" && r.theme != nil {
		return themeAccessor{r.theme}, true
	}
	// 再查 resolver
	return r.resolver.GetVar(name)
}

func (r *Renderer) CallFunc(name string, args []any) (any, error) {
	return r.resolver.CallFunc(name, args)
}

func (r *Renderer) callAction(action string, pos parser.Pos) {
	// 解析动作调用：可能是 "doSomething" 或 "doSomething(arg1, arg2)"
	name, argExprs := parseActionCall(action)
	var args []any
	for _, exprStr := range argExprs {
		e, err := expr.Compile(exprStr)
		if err != nil {
			r.logError(pos, err)
			return
		}
		val, err := r.evalExpr(e)
		if err != nil {
			r.logError(pos, err)
			return
		}
		args = append(args, val)
	}
	if err := r.resolver.CallAction(name, args); err != nil {
		r.logError(pos, err)
	}
}

func parseActionCall(action string) (string, []string) {
	idx := strings.Index(action, "(")
	if idx < 0 {
		return action, nil
	}
	name := action[:idx]
	rest := action[idx+1:]
	if len(rest) > 0 && rest[len(rest)-1] == ')' {
		rest = rest[:len(rest)-1]
	}
	if rest == "" {
		return name, nil
	}
	// 简单分割参数（不处理嵌套括号）
	parts := strings.Split(rest, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return name, parts
}

func (r *Renderer) resolveText(n *Node) string {
	if len(n.Interpolations) == 0 {
		return n.Text
	}
	// 快路径：整段文本恰为单个插值时直接返回求值结果，免去 Replace 与拼接
	if len(n.Interpolations) == 1 && n.Interpolations[0].Placeholder == n.Text {
		val, err := r.evalExpr(n.Interpolations[0].Expr)
		if err != nil {
			r.logError(n.Pos, err)
			return n.Text
		}
		return stringify(val)
	}
	// 替换 {{ expr }} 为求值结果
	result := n.Text
	for _, interp := range n.Interpolations {
		val, err := r.evalExpr(interp.Expr)
		if err != nil {
			r.logError(n.Pos, err)
			continue
		}
		result = strings.Replace(result, interp.Placeholder, stringify(val), 1)
	}
	return result
}

// stringify 把求值结果转为字符串；已是字符串时直接返回，避免 fmt 开销。
func stringify(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func (r *Renderer) floatAttr(a *Attr) float32 {
	if a.IsDynamic {
		val, err := r.evalExpr(a.Expr)
		if err != nil {
			r.logError(a.Pos, err)
			return 0
		}
		if f, ok := toFloat(val); ok {
			return float32(f)
		}
		return 0
	}
	if a.Converted != nil {
		if f, ok := toFloat(a.Converted); ok {
			return float32(f)
		}
	}
	return 0
}

func (r *Renderer) boolAttr(a *Attr) bool {
	if a.IsDynamic {
		val, err := r.evalExpr(a.Expr)
		if err != nil {
			r.logError(a.Pos, err)
			return false
		}
		return toBool(val)
	}
	if a.Value == "true" || a.Value == "" {
		return true
	}
	return false
}

func (r *Renderer) stringAttr(a *Attr) string {
	if a.IsDynamic {
		val, err := r.evalExpr(a.Expr)
		if err != nil {
			r.logError(a.Pos, err)
			return ""
		}
		return stringify(val)
	}
	return a.Value
}

func (r *Renderer) colorAttr(a *Attr) ui.Color {
	if a.IsDynamic {
		val, err := r.evalExpr(a.Expr)
		if err != nil {
			r.logError(a.Pos, err)
			return ui.Color{}
		}
		if col, ok := asColor(val); ok {
			return col
		}
		return ui.Color{}
	}
	return r.staticColor(a.Value)
}

func (r *Renderer) floatListAttr(a *Attr) []float32 {
	if a.IsDynamic {
		return nil
	}
	if vals, ok := a.Converted.([]float64); ok {
		result := make([]float32, len(vals))
		for i, v := range vals {
			result[i] = float32(v)
		}
		return result
	}
	return nil
}

func (r *Renderer) stringPtr(name string) *string {
	if f, ok := r.resolver.(interface{ GetField(name string) any }); ok {
		if ptr := f.GetField(name); ptr != nil {
			if sp, ok := ptr.(*string); ok {
				return sp
			}
		}
	}
	val, ok := r.resolver.GetVar(name)
	if !ok {
		return nil
	}
	if s, ok := val.(*string); ok {
		return s
	}
	if b, ok := r.resolver.(*viewmodel.Binding); ok {
		if field, ok := b.Fields[name]; ok {
			if field.Value.CanAddr() {
				ptr := field.Value.Addr().Interface()
				if sp, ok := ptr.(*string); ok {
					return sp
				}
			}
		}
	}
	return nil
}

func (r *Renderer) boolPtr(name string) *bool {
	if f, ok := r.resolver.(interface{ GetField(name string) any }); ok {
		if ptr := f.GetField(name); ptr != nil {
			if bp, ok := ptr.(*bool); ok {
				return bp
			}
		}
	}
	val, ok := r.resolver.GetVar(name)
	if !ok {
		return nil
	}
	if b, ok := val.(*bool); ok {
		return b
	}
	return nil
}

func (r *Renderer) intPtr(name string) *int {
	// 先尝试 GetField 接口
	if f, ok := r.resolver.(interface{ GetField(name string) any }); ok {
		if ptr := f.GetField(name); ptr != nil {
			if ip, ok := ptr.(*int); ok {
				return ip
			}
		}
	}
	val, ok := r.resolver.GetVar(name)
	if !ok {
		return nil
	}
	if i, ok := val.(*int); ok {
		return i
	}
	// 尝试从 Binding 获取字段指针
	if b, ok := r.resolver.(*viewmodel.Binding); ok {
		if field, ok := b.Fields[name]; ok {
			if field.Value.CanAddr() {
				ptr := field.Value.Addr().Interface()
				if ip, ok := ptr.(*int); ok {
					return ip
				}
			}
		}
	}
	return nil
}

func (r *Renderer) floatPtr(name string) *float64 {
	if f, ok := r.resolver.(interface{ GetField(name string) any }); ok {
		if ptr := f.GetField(name); ptr != nil {
			if fp, ok := ptr.(*float64); ok {
				return fp
			}
		}
	}
	val, ok := r.resolver.GetVar(name)
	if !ok {
		return nil
	}
	if f, ok := val.(*float64); ok {
		return f
	}
	if b, ok := r.resolver.(*viewmodel.Binding); ok {
		if field, ok := b.Fields[name]; ok {
			if field.Value.CanAddr() {
				ptr := field.Value.Addr().Interface()
				if fp, ok := ptr.(*float64); ok {
					return fp
				}
			}
		}
	}
	return nil
}

func (r *Renderer) logError(pos parser.Pos, err error) {
	key := fmt.Sprintf("%s:%s", pos, err)
	if r.errSeen[key] {
		return
	}
	r.errSeen[key] = true
	log.Printf("[mygo-dsl] %s: %v", pos, err)
}

// loadSVG 从嵌入内容加载 SVG 并缓存。
func (r *Renderer) loadSVG(path string) *ui.SVG {
	if svg, ok := r.svgCache[path]; ok {
		return svg
	}
	data, ok := r.host.SVGs[path]
	if !ok {
		return &ui.SVG{}
	}
	svg := ui.MustParseSVG(data)
	r.svgCache[path] = svg
	return svg
}

// loadNamedIcon 从宿主注册的命名图标中查找。
func (r *Renderer) loadNamedIcon(name string) *ui.SVG {
	if svg, ok := r.host.Icons[name]; ok {
		return svg
	}
	return nil
}

// handlePtr 从 resolver 获取 ui.Handle 指针。
func (r *Renderer) handlePtr(name string) *ui.Handle {
	if f, ok := r.resolver.(interface{ GetField(name string) *ui.Handle }); ok {
		return f.GetField(name)
	}
	val, ok := r.resolver.GetVar(name)
	if !ok {
		return nil
	}
	if h, ok := val.(*ui.Handle); ok {
		return h
	}
	return nil
}

// listStatePtr 从 resolver 获取 ui.ListState 指针。
func (r *Renderer) listStatePtr(name string) *ui.ListState {
	if f, ok := r.resolver.(interface{ GetField(name string) *ui.ListState }); ok {
		if p := f.GetField(name); p != nil {
			return p
		}
	}
	// 通用 GetField(any)：compositeResolver 返回字段地址
	if f, ok := r.resolver.(interface{ GetField(name string) any }); ok {
		if p, ok := f.GetField(name).(*ui.ListState); ok {
			return p
		}
	}
	val, ok := r.resolver.GetVar(name)
	if !ok {
		return nil
	}
	if ls, ok := val.(*ui.ListState); ok {
		return ls
	}
	return nil
}

// themeColor 获取主题颜色 token。
func (r *Renderer) themeColor(token string) ui.Color {
	// 从当前上下文获取主题
	// 这里简化处理，实际应从 c.Theme() 获取
	return ui.Color{}
}

// 辅助函数

func toBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case float64:
		return val != 0
	case int:
		return val != 0
	case string:
		return val != ""
	case nil:
		return false
	default:
		return true
	}
}

func toFloat(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	default:
		return 0, false
	}
}

func toSlice(v any) []any {
	switch val := v.(type) {
	case []any:
		return val
	case []string:
		result := make([]any, len(val))
		for i, s := range val {
			result[i] = s
		}
		return result
	case []int:
		result := make([]any, len(val))
		for i, n := range val {
			result[i] = n
		}
		return result
	default:
		// 处理命名切片类型（如 type IgnoreRules []string）
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Slice {
			result := make([]any, rv.Len())
			for i := 0; i < rv.Len(); i++ {
				result[i] = rv.Index(i).Interface()
			}
			return result
		}
		return nil
	}
}

func toStrSlice(v any) ([]string, bool) {
	switch val := v.(type) {
	case []string:
		return val, true
	case []any:
		result := make([]string, len(val))
		for i, s := range val {
			if str, ok := s.(string); ok {
				result[i] = str
			} else {
				result[i] = fmt.Sprintf("%v", s)
			}
		}
		return result, true
	default:
		return nil, false
	}
}
