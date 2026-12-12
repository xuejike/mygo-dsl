package render

import (
	"reflect"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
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
	TemplateRoot   *Node                // 展开后的组件模板
	TemplateProps  map[string]expr.Expr // props 名字到表达式
	TemplateEmits  map[string]string    // emit 名字到使用处动作
	TemplateLogic  bool                 // 组件声明了 logic（有状态）
	TemplateSlot   *Node                // 使用处传入的子节点（替换 <slot />）
	IsSlot         bool                 // <slot /> 占位：渲染最近一层模板组件使用处的子节点
	TemplateName   string               // 模板组件名（不含命名空间），用于查找组件独立 ViewModel
	// 组件 id
	ID     string    // 静态 id
	IDExpr expr.Expr // 动态 id 表达式

	// P0-2 增量渲染优化：静态属性缓存
	// StaticProps 是编译期预计算的静态属性（含颜色预解析），跨帧复用
	StaticProps map[string]any
	// DynamicAttrs 是仅包含动态属性的列表（含 :绑定、表达式），编译期分拣
	DynamicAttrs []*Attr
	// propsCache 是帧间复用的 props map，惰性创建
	propsCache map[string]any
	// hasOverride 标记节点是否有覆盖层（Handle.SetProp），有则走慢路径
	hasOverride bool

	// P1-1 静态子树标记
	// IsStatic 标记节点本身无动态内容（无表达式/指令/事件/动态ID）
	IsStatic bool
	// IsSubtreeStatic 标记整棵子树都是静态的（可走快速渲染路径）
	IsSubtreeStatic bool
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

// builtinFunc 是内置函数的签名。
type builtinFunc func(args []any) (any, error)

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
	Icons map[string]*ui.SVG // 命名图标（加载期快照，已废弃）
	// P1-8 修复：图标实时查找函数，支持渲染期懒注册。nil 时回退到 Icons map。
	IconLookup func(name string) *ui.SVG
	Images     map[string]func(int) *ui.Bitmap
	// Bitmap 按 handle 名字实时查找宿主注册的位图（<image :handle> / <avatar :handle>）。
	// 实时查找而非快照：宿主可在渲染期懒注册图标。nil 时 handle 解析为 nil。
	Bitmap func(name string) *ui.Bitmap
	SVGs   map[string][]byte // 嵌入的 SVG 文件内容
	// SVGLoader 在 SVGs 未命中时按需读取 SVG（动态 :src 路径），nil 表示不支持
	SVGLoader func(path string) ([]byte, bool)
	Provide   []any                                // 宿主依赖注入对象（WithProvide）
	Themes    map[string]func(*ui.Context)         // <template theme> 可用的主题
	Catalog   interface{}                          // 消息目录（*dsl.Catalog），用于 t() 函数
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
