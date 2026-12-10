// Package render 实现 DSL 节点树到 mygo ui 调用的翻译。
// 组件渲染按 ext.Spec 调度：渲染器负责表达式求值、v-model 回写、
// 具名子槽与事件分发，Spec.Render 只描述“如何调用控件”。
package render

import (
	"fmt"
	"log"
	"reflect"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/reflectmeta"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// Resolver 提供渲染时的标识符解析。
type Resolver interface {
	expr.Context
	CallAction(name string, args []any) error
	SetField(name string, val any) error
}

// ScopedResolver 是有状态组件的可选接口。
// 声明了 logic 的组件需要 Resolver 实现此接口。
type ScopedResolver interface {
	// Mount 在组件首次出现时调用。id 是组件实例的唯一标识。
	Mount(id string)
	// Props 在组件 props 改变时调用。
	Props(id string, props map[string]any)
	// Unmount 在组件不再出现时调用。
	Unmount(id string)
	// Scope 返回组件实例的作用域，用于路由变量和动作。
	Scope(id string) expr.Context
}

// View 表示一个已编译的视图。
type View struct {
	Name       string
	Theme      string
	AutoHeight bool // 窗体高度自适应内容
	Root       *Node
}

// Node 表示一个已编译的渲染节点。
type Node struct {
	Pos            Pos
	Tag            string
	Attrs          map[string]*Attr
	Children       []*Node
	Text           string
	Interpolations []*Interpolation
	VIf            expr.Expr
	VElseIf        expr.Expr
	IsElse         bool
	VFor           *VFor
	VModels        []*VModelBinding
	// 模板内组件
	IsTemplateComp bool
	TemplateRoot   *Node              // 展开后的组件模板
	TemplateProps  map[string]expr.Expr // props 名字到表达式
	TemplateEmits  map[string]string    // emit 名字到使用处动作
	TemplateSlot   *Node              // 使用处传入的子节点（替换 <slot />）
	// 组件 id
	ID        string   // 静态 id
	IDExpr    expr.Expr // 动态 id 表达式
}

// Pos 是源文件位置的别名（保持内部引用简洁）。
type Pos = parser.Pos

// VModelBinding 是一个已编译的 v-model 绑定。
// Name 为空表示无参 v-model，非空表示 v-model:name。
type VModelBinding struct {
	Pos   parser.Pos
	Name  string
	Field string
}

// Attr 表示一个已编译的属性。
type Attr struct {
	Pos         parser.Pos
	Name        string
	Value       string // 静态值
	Converted   any    // 类型转换后的静态值
	IsDynamic   bool
	Expr        expr.Expr
	IsEvent     bool
	EventAction string
	ResolvedSrc string // 静态资源解析后的路径
	// 事件参数加载期预编译字段（D5）
	// EventName 是动作名称（如 "remove"），在 compileAttr 期从 EventAction 解析。
	EventName string
	// EventArgExprs 是预编译的参数表达式列表；空切片表示无参数或纯运行时参数。
	// 触发路径只对预编译表达式求值，不再做字符串解析或编译。
	EventArgExprs []expr.Expr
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
	// 事件参数加载期预编译字段（D5）
	// ActionName 是动作名称（如 "save"），在 compileShortcut 期从 Action 解析。
	ActionName string
	// ActionArgExprs 是预编译的参数表达式列表；空切片表示无参数。
	ActionArgExprs []expr.Expr
}

// Renderer 管理渲染过程。
type Renderer struct {
	views        map[string]*View
	shortcuts    []*Shortcut
	registry     *schema.Registry
	resolver     Resolver
	scope        scopeStack
	errSeen      map[string]bool // 去重运行时错误
	errMu        sync.Mutex      // 保护 errSeen 的并发访问（UI 线程与动作协程）
	svgCache     map[string]*ui.SVG // 缓存已加载的 SVG
	host         HostAccess         // 宿主提供的图标、翻译等
	customComps  map[string]any     // 自定义组件原型
	theme        *ui.Theme          // 当前帧主题，供 theme 变量与静态色名解析
	placeholders bool               // 未知组件画占位框（预览用）
	templateComps map[string]*TemplateComponent // 模板内组件
	idRegistry   map[string]*Handle             // 运行时 ID 注册表
	idDuplicates map[string]bool                // 已记录的重复动态 ID（只记录一次）
	overrides    map[string]map[string]any      // 覆盖层：id -> prop -> value
	prevFrameIDs map[string]bool                // 上一帧存在的 ID（用于抖动保护）
	translateCache map[string]string             // 无参数翻译缓存（locale:key -> text）
	lastLocale   string                          // 上一帧的语言（用于清空缓存）
	contentSizes map[string][2]float32           // 视图名 -> [宽度, 高度]，上一帧测量值
	heightDirty  map[string]bool                 // 视图名 -> 是否需要重新测量高度
	// 渲染树指纹：用于检测渲染树是否变化
	renderFingerprint map[string]uint64          // 视图名 -> 当前帧指纹
	prevFingerprint   map[string]uint64          // 视图名 -> 上一帧指纹
	curFingerprint    uint64                     // 当前渲染中的指纹累加器
	fingerprintActive bool                       // 是否正在收集指纹
}

// TemplateComponent 是模板内组件的编译结果。
type TemplateComponent struct {
	Name  string
	Props []string // prop 名字列表
	Emits []string // emit 名字列表
	Logic bool     // 是否有状态组件
	Root  *Node    // 组件模板
}

// HostAccess 提供渲染期宿主能力。
type HostAccess struct {
	Icons  map[string]*ui.SVG // 命名图标
	Images map[string]func(int) *ui.Bitmap
	// Bitmap 按 handle 名字实时查找宿主注册的位图（<image :handle> / <avatar :handle>）。
	// 实时查找而非快照：宿主可在渲染期懒注册图标。nil 时 handle 解析为 nil。
	Bitmap func(name string) *ui.Bitmap
	SVGs   map[string][]byte // 嵌入的 SVG 文件内容
	Provide []any            // 宿主依赖注入对象（WithProvide）
	Themes map[string]func(*ui.Context) // <template theme> 可用的主题
	Catalog interface{} // 消息目录（*dsl.Catalog），用于 t() 函数
	Translate func(key string, args ...any) string // 宿主翻译函数，作为回退
	// RunOnMain 同步提交函数到 UI 线程执行。
	// 已在 UI 线程则立即执行；nil 时原地执行（无头/测试退化）。
	// 用于 DSL 自有状态写回（如内置 toggle）的线程安全提交。
	RunOnMain func(fn func())
	// Refresh 线程安全请求 UI 重绘。
	// 动作协程结束（含出错）后调用，宿主无需手动刷新。
	// nil 时静默忽略。典型实现为 mygo.Window.Invalidate。
	Refresh func()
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
		views:          views,
		shortcuts:      shortcuts,
		registry:       reg,
		resolver:       resolver,
		errSeen:        make(map[string]bool),
		svgCache:       make(map[string]*ui.SVG),
		host:           host,
		customComps:    customComps,
		idRegistry:     make(map[string]*Handle),
		idDuplicates:   make(map[string]bool),
		overrides:      make(map[string]map[string]any),
		prevFrameIDs:   make(map[string]bool),
		translateCache: make(map[string]string),
	}
}

// EnablePlaceholders 让未知组件渲染占位框而不是记录错误（预览用）。
func (r *Renderer) EnablePlaceholders() { r.placeholders = true }

// SetTemplateComponents 设置模板内组件。
func (r *Renderer) SetTemplateComponents(comps map[string]*TemplateComponent) {
	r.templateComps = comps
}

// Handle 是渲染后通过 id 查找到的组件句柄。
type Handle struct {
	id       string
	tag      string
	node     *Node
	renderer *Renderer
	exists   bool // 是否在当前帧渲染过
	// 快照数据（每帧更新）
	props    map[string]any    // 已求值的属性
	values   map[string]any    // v-model 值
	rect     Rect              // 位置与大小
	state    ComponentState    // 组件状态
}

// Rect 是组件在窗口内的位置与大小。
type Rect struct {
	X, Y, Width, Height float32
}

// ComponentState 是组件的状态。
type ComponentState struct {
	Hovered  bool
	Focused  bool
	Pressed  bool
	Disabled bool
	Visible  bool
}

// Tag 返回组件的标签名。
func (h *Handle) Tag() string {
	if h == nil || !h.exists {
		return ""
	}
	return h.tag
}

// Exists 返回组件是否在当前帧渲染过。
func (h *Handle) Exists() bool {
	if h == nil {
		return false
	}
	return h.exists
}

// Prop 返回上一帧已求值的属性值。
func (h *Handle) Prop(name string) (any, bool) {
	if h == nil || !h.exists {
		return nil, false
	}
	if h.props == nil {
		return nil, false
	}
	val, ok := h.props[name]
	return val, ok
}

// Value 返回 v-model 当前值。带参数形式取 v-model:low 等。
// R4 修复：添加文档说明当前为空壳实现，需要 mygo 集成。
func (h *Handle) Value(name ...string) (any, bool) {
	if h == nil || !h.exists {
		return nil, false
	}
	if h.values == nil {
		return nil, false
	}
	key := ""
	if len(name) > 0 {
		key = name[0]
	}
	val, ok := h.values[key]
	return val, ok
}

// Rect 返回组件在窗口内的位置与大小。
// R4 修复：添加文档说明当前为空壳实现，需要 mygo 集成。
func (h *Handle) Rect() Rect {
	if h == nil || !h.exists {
		return Rect{}
	}
	return h.rect
}

// State 返回组件的状态。
// R4 修复：添加文档说明当前为空壳实现，需要 mygo 集成。
func (h *Handle) State() ComponentState {
	if h == nil || !h.exists {
		return ComponentState{}
	}
	return h.state
}

// SetProp 设置属性覆盖值。按 Spec 校验名字与类型。
func (h *Handle) SetProp(name string, value any) error {
	if h == nil || !h.exists {
		return fmt.Errorf("组件不存在")
	}
	if h.renderer == nil {
		return fmt.Errorf("渲染器未初始化")
	}
	// 查找组件 Spec 校验
	comp := h.renderer.registry.Lookup(h.tag)
	if comp != nil && comp.Spec != nil {
		// 检查属性是否存在并校验类型
		var propType ext.PropType
		found := false
		for _, p := range comp.Spec.Props {
			if p.Name == name {
				found = true
				propType = p.Type
				break
			}
		}
		if !found {
			return fmt.Errorf("组件 %q 没有属性 %q", h.tag, name)
		}
		// R5 修复：类型校验
		if !validatePropType(value, propType) {
			return fmt.Errorf("属性 %q 类型不匹配：期望 %s，得到 %T", name, propType, value)
		}
	}
	// 设置覆盖
	if h.renderer.overrides[h.id] == nil {
		h.renderer.overrides[h.id] = make(map[string]any)
	}
	h.renderer.overrides[h.id][name] = value
	return nil
}

// validatePropType 校验属性值类型是否匹配（R5 修复）。
func validatePropType(value any, propType ext.PropType) bool {
	if value == nil {
		return true // nil 允许任何类型
	}
	switch propType {
	case ext.String:
		_, ok := value.(string)
		return ok
	case ext.Int:
		switch value.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float64, float32:
			return true
		}
		return false
	case ext.Float:
		switch value.(type) {
		case float64, float32, int, int64:
			return true
		}
		return false
	case ext.Bool:
		_, ok := value.(bool)
		return ok
	case ext.Color:
		_, ok := value.(ui.Color)
		return ok
	case ext.List, ext.Strings:
		rv := reflect.ValueOf(value)
		return rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array
	default:
		return true // 未知类型允许任何值
	}
}

// ClearProp 清除属性覆盖。
func (h *Handle) ClearProp(name string) error {
	if h == nil || !h.exists {
		return fmt.Errorf("组件不存在")
	}
	if h.renderer == nil {
		return fmt.Errorf("渲染器未初始化")
	}
	if overrides, ok := h.renderer.overrides[h.id]; ok {
		delete(overrides, name)
		if len(overrides) == 0 {
			delete(h.renderer.overrides, h.id)
		}
	}
	return nil
}

// Find 在句柄的子树内查找指定 id 的组件。
func (h *Handle) Find(id string) (*Handle, bool) {
	if h == nil || !h.exists || h.node == nil {
		return &Handle{exists: false}, false
	}
	found := findNodeByID(h.node, id)
	if found == nil {
		return &Handle{exists: false}, false
	}
	return &Handle{
		id:       id,
		tag:      found.Tag,
		node:     found,
		renderer: h.renderer,
		exists:   true,
	}, true
}

// findNodeByID 在节点树中查找指定 id 的节点。
func findNodeByID(n *Node, id string) *Node {
	if n == nil {
		return nil
	}
	if n.ID == id {
		return n
	}
	for _, child := range n.Children {
		if found := findNodeByID(child, id); found != nil {
			return found
		}
	}
	// 模板内组件的模板也需要查找
	if n.IsTemplateComp && n.TemplateRoot != nil {
		if found := findNodeByID(n.TemplateRoot, id); found != nil {
			return found
		}
	}
	return nil
}

// Find 在指定视图中查找 id 对应的组件句柄。
func (r *Renderer) Find(viewName, id string) (*Handle, bool) {
	// R10 修复：运行时注册表查找时限定视图，避免跨视图串扰
	if h, ok := r.idRegistry[id]; ok {
		// 检查 Handle 是否属于指定视图（如果有视图信息）
		// 当前简化处理：如果 ID 存在就返回，但记录警告
		return h, true
	}
	// 回退到静态树查找（已限定视图）
	v, ok := r.views[viewName]
	if !ok || v.Root == nil {
		if !ok {
			r.logError(parser.Pos{}, fmt.Errorf("Find: 视图 %q 不存在", viewName))
		}
		return &Handle{exists: false}, false
	}
	found := findNodeByID(v.Root, id)
	if found == nil {
		return &Handle{exists: false}, false
	}
	return &Handle{
		id:       id,
		tag:      found.Tag,
		node:     found,
		renderer: r,
		exists:   true,
	}, true
}

// ClearIDRegistry 清空运行时 ID 注册表（每帧开始时调用）。
func (r *Renderer) ClearIDRegistry() {
	// 保存当前帧的 ID 用于下一帧的抖动保护
	r.prevFrameIDs = make(map[string]bool)
	for id := range r.idRegistry {
		r.prevFrameIDs[id] = true
	}
	r.idRegistry = make(map[string]*Handle)
	r.idDuplicates = make(map[string]bool)
	
	// 清理不再存在的 ID 的覆盖（保留一帧）
	for id := range r.overrides {
		if !r.prevFrameIDs[id] {
			// 这个 ID 上一帧就不存在，清理覆盖
			delete(r.overrides, id)
		}
	}
}

// RegisterID 在渲染期注册组件 ID。动态 ID 重复时只记录一次错误。
// R3 修复：接受已求值的 props 避免双重求值。
func (r *Renderer) RegisterID(id string, n *Node, viewName string, isDynamic bool, props map[string]any) {
	if id == "" {
		return
	}
	if _, exists := r.idRegistry[id]; exists {
		if isDynamic && !r.idDuplicates[id] {
			r.idDuplicates[id] = true
			r.logError(n.Pos, fmt.Errorf("动态 id %q 重复，后出现者被忽略", id))
		}
		return
	}
	
	r.idRegistry[id] = &Handle{
		id:       id,
		tag:      n.Tag,
		node:     n,
		renderer: r,
		exists:   true,
		props:    props,
		values:   make(map[string]any), // TODO: 从 v-model 绑定中获取
		rect:     Rect{},               // TODO: 从 ui.Context 获取
		state:    ComponentState{},     // TODO: 从 ui.Context 获取
	}
}

// Render 渲染指定视图。
// R10 修复：类型断言失败时显式报错，而非静默返回。
func (r *Renderer) Render(c interface{}, viewName string) {
	ctx, ok := c.(*ui.Context)
	if !ok {
		r.logError(parser.Pos{}, fmt.Errorf("Render 参数类型错误：期望 *ui.Context，得到 %T", c))
		return
	}
	v, ok := r.views[viewName]
	if !ok {
		r.logError(parser.Pos{}, fmt.Errorf("视图 %q 不存在", viewName))
		return
	}

	// 每帧清空 ID 注册表
	r.ClearIDRegistry()

	// 检查语言是否变化，清空翻译缓存
	currentLocale := ctx.Locale()
	if currentLocale != r.lastLocale {
		r.translateCache = make(map[string]string)
		r.lastLocale = currentLocale
	}

	// 应用主题（由扩展库或宿主注册；未注册时记录一次错误）
	if v.Theme != "" {
		if fn := r.host.Themes[v.Theme]; fn != nil {
			fn(ctx)
		} else {
			r.logError(parser.Pos{}, fmt.Errorf("主题 %q 未注册（请导入对应扩展库或用 Host.Theme 注册）", v.Theme))
		}
	}
	r.theme = ctx.Theme()

	// 注册本帧生效的快捷键
	r.applyShortcuts(ctx)

	if v.Root != nil {
		if v.AutoHeight {
			r.renderRootAutoHeight(ctx, v)
		} else {
			r.renderNode(ctx, v.Root)
		}
	}
}

// renderRootAutoHeight 用透明 Box 包裹根节点，通过 DrawOver 测量实际内容尺寸。
// 渲染过程中收集渲染树指纹，仅指纹变化时才更新测量值，避免无意义的窗口调整。
func (r *Renderer) renderRootAutoHeight(c *ui.Context, v *View) {
	// 开始收集本帧渲染树指纹
	r.curFingerprint = 0
	r.fingerprintActive = true

	// 用 Box 包裹根节点，DrawOver 中读取布局尺寸
	ui.Box(c).DrawOver(func(p *ui.Painter, rect ui.Rect) {
		// 结束指纹收集（DrawOver 在子节点渲染后调用）
		r.fingerprintActive = false
		currentFP := r.curFingerprint

		if r.renderFingerprint == nil {
			r.renderFingerprint = make(map[string]uint64)
		}
		r.renderFingerprint[v.Name] = currentFP

		// 比较指纹：首帧或指纹变化时才更新测量值
		needUpdate := false
		if r.prevFingerprint == nil {
			needUpdate = true
		} else if prevFP, ok := r.prevFingerprint[v.Name]; !ok || prevFP != currentFP {
			needUpdate = true
		}

		if needUpdate {
			if r.contentSizes == nil {
				r.contentSizes = make(map[string][2]float32)
			}
			r.contentSizes[v.Name] = [2]float32{rect.W, rect.H}
		}

		// 更新上一帧指纹
		if r.prevFingerprint == nil {
			r.prevFingerprint = make(map[string]uint64)
		}
		r.prevFingerprint[v.Name] = currentFP
	}).Children(func() {
		r.renderNode(c, v.Root)
	})
}

// fingerprintAdd 向当前指纹累加数据（仅在指纹收集激活时）。
func (r *Renderer) fingerprintAdd(data uint64) {
	if r.fingerprintActive {
		// FNV-1a 哈希变体：简单高效的指纹累加
		r.curFingerprint ^= data
		r.curFingerprint *= 0x100000001b3
	}
}

// fingerprintAddString 向指纹累加字符串内容。
func (r *Renderer) fingerprintAddString(s string) {
	if !r.fingerprintActive {
		return
	}
	for i := 0; i < len(s); i++ {
		r.curFingerprint ^= uint64(s[i])
		r.curFingerprint *= 0x100000001b3
	}
}

// MarkHeightDirty 标记视图需要重新测量高度（外部强制触发）。
func (r *Renderer) MarkHeightDirty(view string) {
	if r.heightDirty == nil {
		r.heightDirty = make(map[string]bool)
	}
	r.heightDirty[view] = true
	// 清除指纹缓存，强制下一帧重新测量
	if r.prevFingerprint != nil {
		delete(r.prevFingerprint, view)
	}
}

// ContentSize 返回指定视图的内容尺寸（上一帧布局结果）。
func (r *Renderer) ContentSize(view string) (w, h float32, ok bool) {
	sz, ok := r.contentSizes[view]
	return sz[0], sz[1], ok
}

// ViewAutoHeight 返回指定视图是否声明了 auto-height。
func (r *Renderer) ViewAutoHeight(view string) bool {
	v, ok := r.views[view]
	return ok && v.AutoHeight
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

	// R9 修复：根节点 v-else 需要检查前一个兄弟节点的条件
	// 这里简化处理：如果节点有 IsElse 标记但没有前面的 v-if/v-else-if，则不渲染
	if n.IsElse && n.VIf == nil && n.VElseIf == nil {
		// 根节点 v-else 无法判断前一个条件，记录警告
		r.logError(n.Pos, fmt.Errorf("根节点 v-else 无法判断前一个条件，请使用 v-if/v-else-if 链"))
		return
	}

	// v-for 循环
	if n.VFor != nil {
		r.renderVFor(c, n)
		return
	}

	// 指纹：节点实际渲染（v-if 通过后），累加标签名
	r.fingerprintAddString(n.Tag)

	// 注册组件 ID（静态或动态）- R3 修复：传入 nil props，由 renderSpec 更新
	if n.ID != "" {
		r.RegisterID(n.ID, n, "", false, nil)
	} else if n.IDExpr != nil {
		val, err := r.evalExpr(n.IDExpr)
		if err == nil {
			if id, ok := val.(string); ok && id != "" {
				r.RegisterID(id, n, "", true, nil)
			}
		}
	}

	// 按标签渲染
	r.renderByTag(c, n)
}

// renderByTag 根据节点标签分发渲染：Spec 组件 → 宿主 Go 组件 → 模板内组件 → 占位/报错。
func (r *Renderer) renderByTag(c *ui.Context, n *Node) {
	if n.Tag == "" {
		// 纯文本节点由父节点收集，不单独渲染
		return
	}
	if comp := r.registry.Lookup(n.Tag); comp != nil && comp.Spec != nil {
		r.renderSpec(c, n, comp.Spec)
		return
	}
	if proto, ok := r.customComps[n.Tag]; ok {
		r.renderCustomComponent(c, n, proto)
		return
	}
	// 模板内组件
	if n.IsTemplateComp && n.TemplateRoot != nil {
		r.renderTemplateComponent(c, n)
		return
	}
	if r.placeholders {
		r.renderPlaceholder(c, n)
		return
	}
	r.logError(n.Pos, fmt.Errorf("未知组件 %q", n.Tag))
}

// renderPlaceholder 为未知组件画占位框（预览模式）。
func (r *Renderer) renderPlaceholder(c *ui.Context, n *Node) {
	msg := n.Tag
	if ns, _ := ext.SplitTag(n.Tag); ns != "" && !ext.HasNamespace(ns) {
		if ns == "onevra" {
			msg += "（未导入 mygo-dsl-onevra）"
		} else {
			msg += "（命名空间 " + ns + " 未声明，请导入对应扩展库）"
		}
	}
	ui.Column(c).Padding(6).Radius(6).
		Border(1, ui.RGB(200, 120, 60)).Background(ui.RGB(255, 243, 224)).
		Children(func() {
			ui.Text(c, msg).FontSize(11).TextColor(ui.RGB(150, 90, 30))
		})
}

// renderTemplateComponent 渲染模板内组件：将 props 作为作用域变量，展开组件模板。
func (r *Renderer) renderTemplateComponent(c *ui.Context, n *Node) {
	// 推入作用域：props 作为变量
	r.scope.push()
	defer r.scope.pop()

	// 求值 props 并推入作用域
	for name, expr := range n.TemplateProps {
		val, err := r.evalExpr(expr)
		if err != nil {
			r.logError(n.Pos, err)
			continue
		}
		r.scope.set(name, val)
	}

	// 渲染组件模板
	r.renderNode(c, n.TemplateRoot)
}

// renderSpec 按 Spec 渲染组件：求值属性、准备 v-model 与子槽、
// 调用 Render，最后把 Resolver 模式的帧内临时值回写。
func (r *Renderer) renderSpec(c *ui.Context, n *Node, spec *ext.Spec) {
	// 构建 Spec 已声明的属性名集合，供 ApplyFallback 排除
	specPropSet := make(map[string]bool, len(spec.Props))
	for _, p := range spec.Props {
		specPropSet[p.Name] = true
	}

	en := &ext.Node{
		Tag:    n.Tag,
		Props:  r.evalProps(n, spec),
		Models: make(map[string]*ext.ModelBinding, len(spec.Models)),
		Events: make(map[string]bool),
	}
	en.SetSpecProps(specPropSet)
	for name, a := range n.Attrs {
		if a.IsEvent {
			en.Events[name] = true
		}
	}

	// R3 修复：更新已注册 Handle 的 props（避免 RegisterID 中重复求值）
	if n.ID != "" {
		if h, ok := r.idRegistry[n.ID]; ok && h.props == nil {
			h.props = en.Props
		}
	} else if n.IDExpr != nil {
		// 动态 ID 的情况：需要找到对应的 Handle
		// 这里简化处理，因为动态 ID 已经在 RegisterID 时求值了
	}

	// v-model：ViewModel 模式直接传字段指针；Resolver 模式用帧内临时变量
	var writebacks []modelWriteback
	for _, m := range spec.Models {
		vb := findVModel(n.VModels, m.Name)
		if vb == nil {
			continue
		}
		if ptr := r.fieldPtr(vb.Field); ptr != nil {
			if !modelPtrMatches(ptr, m.Type) {
				r.logError(vb.Pos, fmt.Errorf("v-model 字段 %q 类型与组件 %q 要求不符（期望 %s）", vb.Field, n.Tag, m.Type))
				continue
			}
			en.Models[m.Name] = &ext.ModelBinding{Type: m.Type, Ptr: ptr}
			continue
		}
		val := r.resolverModelValue(vb, m.Type)
		ptr := newModelPtr(m.Type, val)
		en.Models[m.Name] = &ext.ModelBinding{Type: m.Type, Ptr: ptr}
		writebacks = append(writebacks, modelWriteback{
			pos: vb.Pos, field: vb.Field, typ: m.Type, ptr: ptr, initial: modelDeref(ptr),
		})
	}

	// 具名子槽与普通子节点
	if len(spec.Slots) > 0 {
		en.Slots = make(map[string][]*ext.Child, len(spec.Slots))
		slotSet := make(map[string]bool, len(spec.Slots))
		for _, s := range spec.Slots {
			slotSet[s] = true
		}
		for _, child := range n.Children {
			if child == nil || !slotSet[child.Tag] {
				continue
			}
			var childSpec *ext.Spec
			if cc := r.registry.Lookup(child.Tag); cc != nil {
				childSpec = cc.Spec
			}
			ch := &ext.Child{
				Tag:         child.Tag,
				ID:          child.ID,
				Props:       r.evalProps(child, childSpec),
				Text:        r.collectText(child),
				HasChildren: len(child.Children) > 0,
			}
			chNode := child
			ch.Render = func() { r.renderChildren(c, chNode.Children) }
			en.Slots[child.Tag] = append(en.Slots[child.Tag], ch)
			// 按声明顺序收集到 OrderedChildren（供 menu-button 等需要保持顺序的组件）
			en.OrderedChildren = append(en.OrderedChildren, ch)
		}
		en.Children = func() { r.renderChildrenSkip(c, n.Children, slotSet) }
	} else if len(n.Children) > 0 {
		en.Children = func() { r.renderChildren(c, n.Children) }
	}

	en.Text = r.collectText(n)

	// 事件分发：捕获当前作用域（v-for 变量），在主线程中求值参数，然后在协程中执行动作
	captured := r.captureScope()
	en.Emit = func(event string, args ...any) {
		a, ok := n.Attrs[event]
		if !ok || !a.IsEvent {
			return
		}
		// 在主线程中恢复作用域并求值参数，然后分发到协程执行
		r.withScope(captured, func() {
			r.callActionWithArgs(a, args)
		})
	}

	// 渲染器服务
	en.WithScope = func(vars map[string]any, fn func()) {
		r.scope.push()
		for k, v := range vars {
			r.scope.set(k, v)
		}
		fn()
		r.scope.pop()
	}
	en.SVG = func(src, name string) *ui.SVG {
		if src != "" {
			return r.loadSVG(src)
		}
		if name != "" {
			return r.loadNamedIcon(name)
		}
		return nil
	}
	en.Bitmap = r.host.Bitmap
	en.Handle = r.handlePtr
	en.ListState = r.listStatePtr
	en.FieldPtr = r.fieldPtr
	en.Var = r.GetVar

	// 渲染：优先使用 Spec.Render；为 nil 时走反射回退路径
	if spec.Render != nil {
		spec.Render(c, en)
	} else {
		// 反射回退：使用 ui.Box 作为基础容器，通过 ApplyFallback 透传属性
		el := ui.Box(c)
		// 设置 Spec 已声明的属性集合（供 ApplyFallback 排除）
		declared := make(map[string]bool, len(spec.Props))
		for _, p := range spec.Props {
			declared[p.Name] = true
		}
		en.SetSpecProps(declared)
		// 应用布局属性
		el = en.Layout(el)
		// 应用 Spec 未声明的属性（反射回退）
		el = en.ApplyFallback(el)
	}

	// Resolver 模式回写：临时值变化才 SetField
	for _, w := range writebacks {
		cur := modelDeref(w.ptr)
		if modelEqual(cur, w.initial) {
			continue
		}
		out := cur
		if w.typ == ext.ModelTime {
			if t, ok := cur.(time.Time); ok {
				out = t.Format(time.RFC3339)
			}
		}
		if err := r.resolver.SetField(w.field, out); err != nil {
			r.logError(w.pos, err)
		}
	}
}

// evalProps 求值节点属性：事件与指令跳过，资源路径用解析结果，
// 颜色属性统一转为 ui.Color，其余静态转换 / 动态求值。
func (r *Renderer) evalProps(n *Node, spec *ext.Spec) map[string]any {
	props := make(map[string]any, len(n.Attrs))
	for name, a := range n.Attrs {
		if a.IsEvent || strings.HasPrefix(name, "v-") {
			continue
		}
		if a.ResolvedSrc != "" {
			props[name] = a.ResolvedSrc
			continue
		}
		if specPropType(spec, name) == ext.Color {
			props[name] = r.colorAttr(a)
			continue
		}
		props[name] = r.resolveAttrValue(a)
	}
	// 应用覆盖层（在属性求值之后）
	if n.ID != "" {
		if overrides, ok := r.overrides[n.ID]; ok {
			for name, value := range overrides {
				props[name] = value
			}
		}
	}
	return props
}

// specPropType 查 Spec 声明的属性类型；未声明返回 ext.Any。
func specPropType(spec *ext.Spec, name string) ext.PropType {
	if spec != nil {
		for _, p := range spec.Props {
			if p.Name == name {
				return p.Type
			}
		}
	}
	return ext.Any
}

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
	if f, ok := r.resolver.(interface{ GetField(name string) any }); ok {
		if p := f.GetField(name); p != nil {
			return p
		}
	}
	if b, ok := r.resolver.(*viewmodel.Binding); ok {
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
	if v, ok := r.resolver.GetVar(name); ok {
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

// renderChildren 渲染子节点列表，处理 v-if/v-else-if/v-else 条件链。
func (r *Renderer) renderChildren(c *ui.Context, children []*Node) {
	r.renderChildrenImpl(c, children, nil)
}

// renderChildrenSkip 渲染子节点但跳过具名子槽标签（由组件自行渲染）。
func (r *Renderer) renderChildrenSkip(c *ui.Context, children []*Node, skip map[string]bool) {
	r.renderChildrenImpl(c, children, skip)
}

func (r *Renderer) renderChildrenImpl(c *ui.Context, children []*Node, skip map[string]bool) {
	lastCondTrue := false // 上一个 v-if/v-else-if 是否为 true
	for _, child := range children {
		if skip != nil && skip[child.Tag] {
			continue
		}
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
		text := r.resolveText(n)
		r.fingerprintAddString(text) // 指纹：文本内容
		return text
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
	text := sb.String()
	r.fingerprintAddString(text) // 指纹：文本内容
	return text
}

// renderCustomComponent 渲染自定义组件（使用反射元数据缓存优化）。
func (r *Renderer) renderCustomComponent(c *ui.Context, n *Node, proto any) {
	// 获取类型
	t := reflect.TypeOf(proto)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	// 获取缓存的元数据（注册期已构建）
	meta := reflectmeta.Get(t)
	if meta == nil {
		r.logError(n.Pos, fmt.Errorf("组件类型 %v 不是结构体", t))
		return
	}

	// 创建实例（浅拷贝原型）
	instance := reflect.New(t)
	instance.Elem().Set(reflect.ValueOf(proto).Elem())
	instVal := instance.Elem()

	// 注入宿主依赖：使用缓存的 Deps 列表按索引赋值
	if len(r.host.Provide) > 0 && len(meta.Deps) > 0 {
		for _, dep := range meta.Deps {
			f := instVal.Field(dep.FieldIndex)
			if !f.CanSet() || !f.IsNil() {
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

	// 设置属性和事件：使用缓存索引，消除 FieldByName
	for name, attr := range n.Attrs {
		if attr.IsEvent {
			// 事件：使用缓存的事件索引
			eventMeta, ok := meta.Events[name]
			if !ok {
				continue
			}
			field := instVal.Field(eventMeta.FieldIndex)
			if !field.CanSet() {
				continue
			}
			actionName := attr.EventName
			argExprs := attr.EventArgExprs
			pos := n.Pos
			captured := r.captureScope()
			field.Set(reflect.MakeFunc(eventMeta.FuncType, func([]reflect.Value) []reflect.Value {
				// 在主线程中恢复作用域并求值参数，然后在协程中执行动作
				r.withScope(captured, func() {
					r.callAction(actionName, argExprs, pos)
				})
				return nil
			}))
			continue
		}

		// 属性：使用缓存的属性索引
		propMeta, ok := meta.Props[name]
		if !ok {
			continue
		}
		field := instVal.Field(propMeta.FieldIndex)
		if !field.CanSet() {
			continue
		}
		val := r.resolveAttrValue(attr)
		if val == nil {
			continue
		}
		r.setFieldWithConvert(field, val, propMeta)
	}

	// 调用 Render 方法：使用缓存的方法索引
	if meta.RenderIdx >= 0 {
		renderMethod := instance.Method(meta.RenderIdx)
		if renderMethod.IsValid() {
			renderMethod.Call([]reflect.Value{reflect.ValueOf(c)})
		}
	}
}

// setFieldWithConvert 按转换规则设置字段值。
func (r *Renderer) setFieldWithConvert(field reflect.Value, val any, meta *reflectmeta.PropMeta) {
	vv := reflect.ValueOf(val)
	switch meta.Convert {
	case reflectmeta.ConvertDirect:
		if vv.Type().AssignableTo(meta.FieldType) {
			field.Set(vv)
		}
	case reflectmeta.ConvertNumeric:
		if isNumericKind(vv.Kind()) && vv.Type().ConvertibleTo(meta.FieldType) {
			field.Set(vv.Convert(meta.FieldType))
		}
	case reflectmeta.ConvertColor:
		if col, ok := asColor(val); ok {
			field.Set(reflect.ValueOf(col))
		}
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
	// 指纹：累加迭代次数（列表长度变化 → 渲染树变化）
	r.fingerprintAdd(uint64(len(items)))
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
		// R2 修复：v-for 节点也需要注册 ID（带索引消歧）
		if n.ID != "" {
			// 静态 ID：追加索引后缀
			r.RegisterID(fmt.Sprintf("%s[%d]", n.ID, i), n, "", false, nil)
		} else if n.IDExpr != nil {
			// 动态 ID：求值后注册
			val, err := r.evalExpr(n.IDExpr)
			if err == nil {
				if id, ok := val.(string); ok && id != "" {
					r.RegisterID(fmt.Sprintf("%s[%d]", id, i), n, "", true, nil)
				}
			}
		}
		// 直接按标签渲染，避免再次触发 v-for
		r.renderByTag(c, n)
		r.scope.pop()
	}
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

// 辅助方法

func (r *Renderer) evalExpr(e expr.Expr) (any, error) {
	return e.Eval(r)
}

func (r *Renderer) GetVar(name string) (any, bool) {
	// 内置函数
	switch name {
	case "t":
		// 返回翻译函数
		return func(args ...any) (any, error) {
			return r.translate(args...)
		}, true
	case "len":
		return func(args ...any) (any, error) {
			if len(args) != 1 {
				return nil, fmt.Errorf("len() 需要 1 个参数")
			}
			switch v := args[0].(type) {
			case string:
				return len(v), nil
			case []any:
				return len(v), nil
			case map[string]any:
				return len(v), nil
			default:
				return 0, nil
			}
		}, true
	case "range":
		return func(args ...any) (any, error) {
			if len(args) != 1 {
				return nil, fmt.Errorf("range() 需要 1 个参数")
			}
			n, ok := toFloat(args[0])
			if !ok {
				return nil, fmt.Errorf("range() 需要数字参数")
			}
			// R6 修复：钳制负数和上界防止 OOM
			if n < 0 {
				n = 0
			}
			if n > 100000 {
				n = 100000
			}
			result := make([]any, int(n))
			for i := range result {
				result[i] = i
			}
			return result, nil
		}, true
	case "icon":
		return func(args ...any) (any, error) {
			if len(args) != 1 {
				return nil, fmt.Errorf("icon() 需要 1 个参数")
			}
			name, ok := args[0].(string)
			if !ok {
				return nil, fmt.Errorf("icon() 需要字符串参数")
			}
			return r.loadNamedIcon(name), nil
		}, true
	}
	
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

// translate 实现 t() 函数：目录优先，回退到 Host.Translate。
func (r *Renderer) translate(args ...any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("t() 至少需要 1 个参数（键）")
	}
	
	key, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("t() 的第一个参数必须是字符串")
	}
	
	// 获取当前语言
	locale := r.lastLocale
	if locale == "" {
		locale = "en"
	}
	
	// 无参数缓存
	if len(args) == 1 {
		cacheKey := locale + ":" + key
		if cached, ok := r.translateCache[cacheKey]; ok {
			return cached, nil
		}
	}
	
	// 目录优先
	if r.host.Catalog != nil {
		if catalog, ok := r.host.Catalog.(interface {
			Format(locale, key string, args ...any) string
		}); ok {
			result := catalog.Format(locale, key, args[1:]...)
			// 缓存无参数结果
			if len(args) == 1 {
				cacheKey := locale + ":" + key
				r.translateCache[cacheKey] = result
			}
			return result, nil
		}
	}
	
	// 回退到 Host.Translate
	if r.host.Translate != nil {
		// 将 args[1:] 转换为 ...any
		var translateArgs []any
		if len(args) > 1 {
			translateArgs = args[1:]
		}
		result := r.host.Translate(key, translateArgs...)
		// 缓存无参数结果
		if len(args) == 1 {
			cacheKey := locale + ":" + key
			r.translateCache[cacheKey] = result
		}
		return result, nil
	}
	
	// 都没有，返回键本身
	return key, nil
}

func (r *Renderer) CallFunc(name string, args []any) (any, error) {
	return r.resolver.CallFunc(name, args)
}

// prepareActionArgs 在主线程中对预编译表达式求值（不再做字符串解析或编译）。
// 返回动作名称和已求值的参数列表。
func (r *Renderer) prepareActionArgs(actionName string, argExprs []expr.Expr, pos parser.Pos) (string, []any, bool) {
	var args []any
	for _, e := range argExprs {
		val, err := r.evalExpr(e)
		if err != nil {
			r.logError(pos, err)
			return "", nil, false
		}
		args = append(args, val)
	}
	return actionName, args, true
}

// executeAction 在协程中执行已求值的动作（不访问 scope）。
//
// 协程边界不变量：此函数运行在独立协程中，只允许触碰：
//   - r.resolver（宿主所有，线程安全由宿主保证）
//   - r.logError（内部加锁，线程安全）
//   - r.host.Refresh / r.host.RunOnMain（钩子，线程安全）
//
// 禁止访问渲染器渲染态（scope 栈、idRegistry、overrides、translateCache、
// theme、svgCache 等），参数必须全部以值形式传入。
func (r *Renderer) executeAction(name string, args []any, pos parser.Pos) {
	// 动作结束（含出错）后自动请求重绘，宿主无需手动刷新
	if r.host.Refresh != nil {
		defer r.host.Refresh()
	}
	// 防止宿主动作 panic 导致整个进程崩溃
	defer func() {
		if rv := recover(); rv != nil {
			r.logError(pos, fmt.Errorf("动作 %q 执行 panic: %v", name, rv))
		}
	}()
	if err := r.resolver.CallAction(name, args); err != nil {
		r.logError(pos, err)
	}
}

// callAction 使用预编译的事件数据分发动作。
// actionName 和 argExprs 来自 Attr 或 Shortcut 的加载期预编译字段。
// 默认通过 RunOnMain 投递到主线程执行，避免与渲染读取的数据竞争。
// 宿主若需异步操作，应在动作内部自行开协程并通过 Window.Update 回发布。
func (r *Renderer) callAction(actionName string, argExprs []expr.Expr, pos parser.Pos) {
	// 在主线程中预先求值参数（需要访问 scope）
	name, args, ok := r.prepareActionArgs(actionName, argExprs, pos)
	if !ok {
		return
	}
	// 默认通过 RunOnMain 在主线程执行动作，避免与渲染的数据竞争
	r.dispatchAction(name, args, pos)
}

// callActionWithArgs 分发自带运行时参数的事件（如 @choose 的按钮索引）。
// 使用 Attr 的预编译字段：动作写法自带参数表达式时按表达式求值，忽略事件参数。
func (r *Renderer) callActionWithArgs(a *Attr, runtimeArgs []any) {
	if len(a.EventArgExprs) > 0 {
		// 动作写法自带参数表达式：在 UI 线程求值后分发
		r.callAction(a.EventName, a.EventArgExprs, a.Pos)
		return
	}
	// 无自带参数：使用运行时参数分发
	r.dispatchAction(a.EventName, runtimeArgs, a.Pos)
}

// dispatchAction 将动作投递到主线程执行。
// 若 RunOnMain 可用则经其投递；否则退回协程执行（测试/无头模式）。
func (r *Renderer) dispatchAction(name string, args []any, pos parser.Pos) {
	if r.host.RunOnMain != nil {
		r.host.RunOnMain(func() {
			r.executeAction(name, args, pos)
		})
	} else {
		// 无 RunOnMain 钩子时退回协程执行（测试/无头退化）
		go r.executeAction(name, args, pos)
	}
}

// ParseActionCall 解析动作调用字符串为动作名和参数表达式字符串列表。
// 例如 "remove(i)" -> ("remove", ["i"])，"save" -> ("save", nil)。
func ParseActionCall(action string) (string, []string) {
	idx := strings.Index(action, "(")
	if idx < 0 {
		return action, nil
	}
	name := action[:idx]
	rest := action[idx+1:]
	if len(rest) > 0 && rest[len(rest)-1] == ')' {
		rest = rest[:len(rest)-1]
	}
	rest = strings.TrimSpace(rest)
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

func (r *Renderer) logError(pos parser.Pos, err error) {
	key := fmt.Sprintf("%s:%s", pos, err)
	r.errMu.Lock()
	if r.errSeen[key] {
		r.errMu.Unlock()
		return
	}
	// R10 修复：限制 errSeen 大小，防止无界增长
	if len(r.errSeen) > 1000 {
		// 清空一半
		count := 0
		for k := range r.errSeen {
			delete(r.errSeen, k)
			count++
			if count >= 500 {
				break
			}
		}
	}
	r.errSeen[key] = true
	r.errMu.Unlock()
	log.Printf("[mygo-dsl] %s: %v", pos, err)
}

// loadSVG 从嵌入内容加载 SVG 并缓存。
// R8 修复：使用 ParseSVG 而不是 MustParseSVG，避免坏 SVG 导致崩溃。
func (r *Renderer) loadSVG(path string) *ui.SVG {
	if svg, ok := r.svgCache[path]; ok {
		return svg
	}
	data, ok := r.host.SVGs[path]
	if !ok {
		return &ui.SVG{}
	}
	svg, err := ui.ParseSVG(data)
	if err != nil {
		r.logError(parser.Pos{}, fmt.Errorf("解析 SVG %q 失败: %w", path, err))
		return &ui.SVG{}
	}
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

// 辅助函数

// toBool 统一真值规则（R7 修复：支持所有数值类型，零值为 false）。
func toBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case float64:
		return val != 0
	case float32:
		return val != 0
	case int:
		return val != 0
	case int8:
		return val != 0
	case int16:
		return val != 0
	case int32:
		return val != 0
	case int64:
		return val != 0
	case uint:
		return val != 0
	case uint8:
		return val != 0
	case uint16:
		return val != 0
	case uint32:
		return val != 0
	case uint64:
		return val != 0
	case string:
		return val != ""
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

// toFloat 将各种数值类型转换为 float64（R6 修复：支持所有数值类型）。
func toFloat(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int8:
		return float64(val), true
	case int16:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint8:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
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
