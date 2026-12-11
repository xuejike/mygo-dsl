package dsl

import (
	"github.com/egoist/mygo"
	"github.com/xuejike/mygo-dsl/internal/render"
)

// LoadOption 是 Load 的选项。
type LoadOption func(*loadConfig)

type loadConfig struct {
	host         *Host
	viewModels   map[string]any
	componentVMs map[string]any // 模板组件独立 ViewModel（组件名 -> 结构体指针，WithComponentViewModel）
	// 模板组件按需创建的 ViewModel（组件名 -> 工厂，WithComponentViewModelFactory）
	componentVMFactories map[string]func() any
	resolvers            map[string]Resolver
	provide              []any
	lenient              bool
	noGlobals            bool
	placeholders         bool
	namespace            string          // 当前文档命名空间（模板内组件用，WithNamespace）
	imageHandles         map[string]bool // 已声明的图像 handle 名字
	// 模板内组件限制
	maxDepth      int // 最大嵌套深度，默认 16
	maxNodes      int // 最大展开节点数，默认 5000
	maxComponents int // 最大组件数，默认 64
	// 多语言
	localesDir    string   // 消息目录子目录
	localesSource string   // 源语言
	catalog       *Catalog // 自定义消息目录
	// 警告收集
	warnings    []string // 加载过程中的警告（如未知属性）
	strictProps bool     // 未声明属性按错误处理
	mockRepeat  int      // 宽松模式下 mock 列表展开的行数（预览用）
	// 主线程钩子（D1）
	runOnMain func(fn func()) // 同步提交到 UI 线程；nil 时原地执行
	refresh   func()          // 线程安全请求重绘；nil 时忽略
	// L7: 模板内组件编译缓存
	templateCompCache map[string]*render.Node // 组件名 -> 编译后的模板根节点
}

// WithHost 设置宿主注册表。
func WithHost(h *Host) LoadOption {
	return func(c *loadConfig) { c.host = h }
}

// WithViewModel 绑定一个 ViewModel 结构体指针到指定视图。
func WithViewModel(view string, ptr any) LoadOption {
	return func(c *loadConfig) {
		if c.viewModels == nil {
			c.viewModels = make(map[string]any)
		}
		c.viewModels[view] = ptr
	}
}

// WithComponentViewModel 为模板组件 <component name="..."> 绑定独立的 ViewModel。
//
// component 为组件名（不含命名空间前缀）。组件模板内（含其中未绑定 ViewModel 的嵌套组件）
// 的字段、函数、动作、v-model 先在该 ViewModel 中解析，找不到再回落到外层
// （外层组件的 ViewModel → 视图 ViewModel → Host）。<slot /> 传入的内容仍按使用处解析。
// 字段变化同样触发该 ViewModel 的 On<字段>Changed 回调。
func WithComponentViewModel(component string, ptr any) LoadOption {
	return func(c *loadConfig) {
		if c.componentVMs == nil {
			c.componentVMs = make(map[string]any)
		}
		c.componentVMs[component] = ptr
	}
}

// WithComponentViewModelFactory 为模板组件按需创建 ViewModel：组件首次渲染时才调用 factory
// 创建并绑定（之后复用同一实例），解析规则与 WithComponentViewModel 相同。
// 适合 tab 页等不一定会打开的组件，避免加载文档时就初始化（读库、联网等）。
// factory 返回结构体指针；返回值绑定失败时记录日志，组件内名字全部回落外层。
func WithComponentViewModelFactory(component string, factory func() any) LoadOption {
	return func(c *loadConfig) {
		if c.componentVMFactories == nil {
			c.componentVMFactories = make(map[string]func() any)
		}
		c.componentVMFactories[component] = factory
	}
}

// WithProvide 提供宿主依赖注入对象。
func WithProvide(objs ...any) LoadOption {
	return func(c *loadConfig) { c.provide = append(c.provide, objs...) }
}

// WithLenient 启用宽松模式。
func WithLenient() LoadOption {
	return func(c *loadConfig) { c.lenient = true }
}

// WithoutGlobals 让本次 Load 忽略全局注册表（宿主 Go 组件与 compat 覆盖层），
// 只保留核心库与扩展库的基础层组件。
func WithoutGlobals() LoadOption {
	return func(c *loadConfig) { c.noGlobals = true }
}

// WithStrictProps 把"组件未声明的属性"从警告升级为加载错误。
// 推荐用于 CI 校验：属性拼写错误会在加载期直接暴露，而不是静默不生效。
func WithStrictProps() LoadOption {
	return func(c *loadConfig) { c.strictProps = true }
}

// WithMockRepeat 设置宽松模式下 mock 值作为列表（v-for）展开的行数，默认 0 不展开。
// 仅影响未绑定 ViewModel 的视图，供预览使用。
func WithMockRepeat(n int) LoadOption {
	return func(c *loadConfig) { c.mockRepeat = n }
}

// WithPlaceholders 让未知组件渲染占位框而不是加载报错（预览用，需配合 WithLenient）。
func WithPlaceholders() LoadOption {
	return func(c *loadConfig) { c.placeholders = true }
}

// WithNamespace 指定当前文档的命名空间（模板内组件的 ns: 前缀须与它一致）。
// 名字须匹配 ^[a-z][a-z0-9]{1,15}$，且不能是保留字或已声明的扩展命名空间。
func WithNamespace(ns string) LoadOption {
	return func(c *loadConfig) { c.namespace = ns }
}

// WithResolver 为指定视图设置自定义 Resolver。
// 与 WithViewModel 互斥，同一视图不能同时使用两者。
func WithResolver(view string, r Resolver) LoadOption {
	return func(c *loadConfig) {
		if c.resolvers == nil {
			c.resolvers = make(map[string]Resolver)
		}
		c.resolvers[view] = r
	}
}

// WithImageHandles 声明可用的图像 handle 名字集合。
// 加载期会校验 <image :handle="..."> 与 <avatar :handle="..."> 的 handle 名字在此集合中，
// 且与 src 属性互斥（同时指定会报错）。
func WithImageHandles(handles ...string) LoadOption {
	return func(c *loadConfig) {
		if c.imageHandles == nil {
			c.imageHandles = make(map[string]bool, len(handles))
		}
		for _, h := range handles {
			c.imageHandles[h] = true
		}
	}
}

// WithComponentLimits 设置模板内组件的限制。
// maxDepth: 最大嵌套深度（默认 16）
// maxNodes: 最大展开节点数（默认 5000）
// maxComponents: 最大组件数（默认 64）
func WithComponentLimits(maxDepth, maxNodes, maxComponents int) LoadOption {
	return func(c *loadConfig) {
		if maxDepth > 0 {
			c.maxDepth = maxDepth
		}
		if maxNodes > 0 {
			c.maxNodes = maxNodes
		}
		if maxComponents > 0 {
			c.maxComponents = maxComponents
		}
	}
}

// WithLocales 设置多语言消息目录。
// dir 是 fsys 中的子目录路径，source 是源语言（默认 "en"）。
// 从 dir 中读取 <BCP47>.json 格式的消息文件。
func WithLocales(dir, source string) LoadOption {
	return func(c *loadConfig) {
		c.localesDir = dir
		if source == "" {
			source = "en"
		}
		c.localesSource = source
	}
}

// WithCatalog 设置自定义消息目录。
// 如果同时设置了 WithLocales，WithCatalog 优先。
func WithCatalog(catalog *Catalog) LoadOption {
	return func(c *loadConfig) {
		c.catalog = catalog
	}
}

// WithRunOnMain 注入同步提交到 UI 线程执行的钩子函数。
// 用于 DSL 自有状态写回（如内置 toggle）的线程安全提交。
// nil 时原地执行（无头/测试退化）。后应用者覆盖先应用者。
func WithRunOnMain(fn func(func())) LoadOption {
	return func(c *loadConfig) {
		c.runOnMain = fn
	}
}

// WithRefresh 注入线程安全请求 UI 重绘的钩子函数。
// 动作协程结束（含出错）后调用，宿主无需手动刷新。
// nil 时静默忽略。典型实现为 mygo.Window.Invalidate。
// 后应用者覆盖先应用者。
func WithRefresh(fn func()) LoadOption {
	return func(c *loadConfig) {
		c.refresh = fn
	}
}

// WithWindow 一键接线主线程钩子：RunOnMain 接为 mygo.RunOnMain，
// Refresh 接为 w.Invalidate。生产环境推荐使用此选项。
// 等价于同时调用 WithRunOnMain(mygo.RunOnMain) 和 WithRefresh(w.Invalidate)。
// L8 修复：nil 窗口防御，避免 panic。
func WithWindow(w *mygo.Window) LoadOption {
	return func(c *loadConfig) {
		c.runOnMain = mygo.RunOnMain
		if w != nil {
			c.refresh = w.Invalidate
		}
	}
}
