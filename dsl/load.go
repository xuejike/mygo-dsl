package dsl

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/assets"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/render"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// LoadOption 是 Load 的选项。
type LoadOption func(*loadConfig)

type loadConfig struct {
	host          *Host
	viewModels    map[string]any
	resolvers     map[string]Resolver
	provide       []any
	lenient       bool
	noGlobals     bool
	placeholders  bool
	namespace     string // 当前文档命名空间（模板内组件用，WithNamespace）
	imageHandles  map[string]bool // 已声明的图像 handle 名字
	// 模板内组件限制
	maxDepth      int // 最大嵌套深度，默认 16
	maxNodes      int // 最大展开节点数，默认 5000
	maxComponents int // 最大组件数，默认 64
	// 多语言
	localesDir    string   // 消息目录子目录
	localesSource string   // 源语言
	catalog       *Catalog // 自定义消息目录
	// 警告收集
	warnings      []string // 加载过程中的警告（如未知属性）
	// 主线程钩子（D1）
	runOnMain     func(fn func()) // 同步提交到 UI 线程；nil 时原地执行
	refresh       func()          // 线程安全请求重绘；nil 时忽略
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

// Document 是已加载的 DSL 文档。
type Document struct {
	views      map[string]*render.View
	shortcuts  []*render.Shortcut
	renderer   *render.Renderer
	vmBindings []*viewmodel.Binding
	components map[string]*parsedComponent // 模板内组件
	catalog    *Catalog                    // 消息目录
	Warnings   []string                    // 加载过程中的警告（如未知属性）

	// 动画状态：防止动画期间重复触发测量和调整
	animatingViews map[string]bool
	// L2 修复：动画取消标记
	animCancelFlags map[string]*bool
}

// parsedComponent 是已解析的模板内组件。
type parsedComponent struct {
	Pos   parser.Pos
	Name  string
	Props []parser.ComponentProp
	Emits []string
	Logic bool
	Root  *parser.Node
}

// Load 解析并校验 .mgv 文件，返回可渲染的文档。
func Load(fsys fs.FS, files []string, opts ...LoadOption) (*Document, error) {
	cfg := &loadConfig{
		maxDepth:          16,
		maxNodes:          5000,
		maxComponents:     64,
		templateCompCache: make(map[string]*render.Node), // L7: 初始化缓存
	}
	for _, o := range opts {
		o(cfg)
	}

	// 文档命名空间校验（模板内组件的前缀归属）
	if cfg.namespace != "" {
		if !ext.ValidNamespace(cfg.namespace) {
			return nil, fmt.Errorf("WithNamespace: 非法命名空间 %q（须匹配 ^[a-z][a-z0-9]{1,15}$）", cfg.namespace)
		}
		if ext.Reserved(cfg.namespace) {
			return nil, fmt.Errorf("WithNamespace: 命名空间 %q 被保留（核心保留字或已被扩展库声明）", cfg.namespace)
		}
	}

	var allTemplates []*parser.Template
	var allComponents []*parser.Component
	var allShortcuts []*parser.Shortcut
	var errs []error
	assetMgr := assets.New(fsys)

	for _, f := range files {
		src, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, fmt.Errorf("读取 %s: %w", f, err)
		}
		tpls, comps, scs, perrs := parser.Parse(f, src)
		for _, e := range perrs {
			errs = append(errs, e)
		}
		allTemplates = append(allTemplates, tpls...)
		allComponents = append(allComponents, comps...)
		allShortcuts = append(allShortcuts, scs...)
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 检查组件重名
	compNames := map[string]*parser.Component{}
	for _, c := range allComponents {
		if prev, ok := compNames[c.Name]; ok {
			errs = append(errs, fmt.Errorf("%s: 组件 %q 重名（首次定义在 %s）",
				c.Pos, c.Name, prev.Pos))
		} else {
			compNames[c.Name] = c
		}
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 检查组件数量上限
	if len(allComponents) > cfg.maxComponents {
		errs = append(errs, fmt.Errorf("组件数量 %d 超过上限 %d", len(allComponents), cfg.maxComponents))
		return nil, joinErrors(errs)
	}

	// 检查组件递归引用
	if err := checkComponentRecursion(allComponents, cfg.namespace); err != nil {
		errs = append(errs, err)
		return nil, joinErrors(errs)
	}

	// 检查视图重名
	viewNames := map[string]*parser.Template{}
	for _, t := range allTemplates {
		if prev, ok := viewNames[t.Name]; ok {
			errs = append(errs, fmt.Errorf("%s: 视图 %q 重名（首次定义在 %s）",
				t.Pos, t.Name, prev.Pos))
		}
		viewNames[t.Name] = t
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 获取组件 schema：核心与扩展库的 Spec 生成属性表；
	// WithoutGlobals 只用基础层（忽略 compat 覆盖与宿主 Go 组件）。
	compRegistry := extRegistrySnapshot(cfg.noGlobals)
	if !cfg.noGlobals && cfg.host != nil {
		for _, c := range cfg.host.components {
			if err := compRegistry.AddHostComponent(c); err != nil {
				errs = append(errs, err)
			}
		}
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 构建模板内组件表
	parsedComps := make(map[string]*parsedComponent)
	renderComps := make(map[string]*render.TemplateComponent)
	usedComps := make(map[string]bool) // 记录已使用的组件（用于未使用警告）

	for _, c := range allComponents {
		pc := &parsedComponent{
			Pos:   c.Pos,
			Name:  c.Name,
			Props: c.Props,
			Emits: c.Emits,
			Logic: c.Logic,
			Root:  c.Root,
		}
		parsedComps[c.Name] = pc

		// 编译组件模板（使用 compileTemplateCompRoot 来标识在组件模板内部）
		var compRoot *render.Node
		if c.Root != nil {
			var cerrs []error
			compRoot, cerrs = compileTemplateCompRoot(c.Root, compRegistry, assetMgr, cfg, parsedComps, usedComps)
			if len(cerrs) > 0 {
				errs = append(errs, cerrs...)
				continue
			}
		}

		// 提取 prop 名字列表
		propNames := make([]string, len(c.Props))
		for i, p := range c.Props {
			propNames[i] = p.Name
		}

		renderComps[c.Name] = &render.TemplateComponent{
			Name:  c.Name,
			Props: propNames,
			Emits: c.Emits,
			Logic: c.Logic,
			Root:  compRoot,
		}
	}

	// 校验并编译模板
	views := make(map[string]*render.View)
	for name, tpl := range viewNames {
		v, verrs := compileTemplate(tpl, compRegistry, assetMgr, cfg, parsedComps, usedComps)
		if len(verrs) > 0 {
			errs = append(errs, verrs...)
			continue
		}
		views[name] = v
	}

	// L5 修复：未使用组件计为错误（与注释对齐）
	for name, comp := range parsedComps {
		if !usedComps[name] {
			errs = append(errs, fmt.Errorf("%s: 组件 %q 已声明但未使用", comp.Pos, name))
		}
	}

	// 检查静态 id 唯一性
	for viewName, view := range views {
		if idErrs := checkStaticIDs(view.Root, viewName); len(idErrs) > 0 {
			errs = append(errs, idErrs...)
		}
	}

	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 构建 ViewModel 绑定
	var vmBindings []*viewmodel.Binding
	vmByView := make(map[string]*viewmodel.Binding)
	resolvers := make(map[string]render.Resolver)
	
	// 检测 WithResolver 与 WithViewModel 互斥
	for viewName := range cfg.resolvers {
		if _, ok := cfg.viewModels[viewName]; ok {
			errs = append(errs, fmt.Errorf("视图 %q 同时使用了 WithViewModel 和 WithResolver，二者互斥", viewName))
		}
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}
	
	// 先处理自定义 Resolver
	for viewName, r := range cfg.resolvers {
		resolvers[viewName] = r
	}
	
	for viewName, ptr := range cfg.viewModels {
		b, berrs := viewmodel.Bind(ptr, viewName)
		if len(berrs) > 0 {
			errs = append(errs, berrs...)
			continue
		}
		vmBindings = append(vmBindings, b)
		vmByView[viewName] = b
		// 创建组合 resolver：先查 ViewModel，再查 Host
		if cfg.host != nil {
			resolvers[viewName] = &compositeResolver{vm: b, host: cfg.host, runOnMain: cfg.runOnMain}
		} else {
			resolvers[viewName] = b
		}
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// ViewModel 模式下加载期校验 v-model 字段存在且类型与组件声明一致
	for name, v := range views {
		if b := vmByView[name]; b != nil {
			errs = append(errs, checkVModelTypes(v.Root, compRegistry, b)...)
		}
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 宽松模式下为未绑定 ViewModel 的视图提供 mock resolver
	if cfg.lenient {
		for name := range views {
			if _, ok := resolvers[name]; !ok {
				resolvers[name] = viewmodel.NewMockResolver()
			}
		}
	}

	// 非宽松模式下检查全部视图都有 resolver
	if !cfg.lenient {
		for name := range views {
			if _, ok := resolvers[name]; !ok && len(cfg.viewModels) > 0 {
				errs = append(errs, fmt.Errorf("视图 %q 未绑定 ViewModel", name))
			}
		}
		if len(errs) > 0 {
			return nil, joinErrors(errs)
		}
	}

	// 编译快捷键
	var shortcuts []*render.Shortcut
	for _, s := range allShortcuts {
		rs, serrs := compileShortcut(s)
		if len(serrs) > 0 {
			errs = append(errs, serrs...)
			continue
		}
		shortcuts = append(shortcuts, rs...)
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 选择默认 resolver
	// L3 修复：按视图名排序选择，确保确定性
	var defaultResolution render.Resolver
	if len(resolvers) > 0 {
		// 按视图名排序
		viewNames := make([]string, 0, len(resolvers))
		for name := range resolvers {
			viewNames = append(viewNames, name)
		}
		sort.Strings(viewNames)
		// 选择第一个（按字母顺序）
		defaultResolution = resolvers[viewNames[0]]
	} else {
		defaultResolution = viewmodel.NewMockResolver()
	}

	// 加载消息目录
	var catalog *Catalog
	if cfg.catalog != nil {
		// 使用自定义目录
		catalog = cfg.catalog
	} else if cfg.localesDir != "" {
		// 从文件系统加载
		var err error
		catalog, err = LoadLocales(fsys, cfg.localesDir, cfg.localesSource)
		if err != nil {
			return nil, fmt.Errorf("加载消息目录: %w", err)
		}
	}

	// 构建宿主访问
	hostAccess := render.HostAccess{
		Icons:  make(map[string]*ui.SVG),
		SVGs:   make(map[string][]byte),
		Images: make(map[string]func(int) *ui.Bitmap),
	}
	if cfg.host != nil {
		cfg.host.mu.RLock()
		for name, svg := range cfg.host.icons {
			if s, ok := svg.(*ui.SVG); ok {
				hostAccess.Icons[name] = s
			}
		}
		cfg.host.mu.RUnlock()
		// 位图 handle 实时查找：闭包直读宿主注册表，
		// 支持宿主在渲染期懒注册（如启动器按需提取应用图标）。
		// 使用读锁保证与并发注册的线程安全。
		h := cfg.host
		hostAccess.Bitmap = func(name string) *ui.Bitmap {
			h.mu.RLock()
			defer h.mu.RUnlock()
			if v, ok := h.icons[name]; ok {
				if b, ok := v.(*ui.Bitmap); ok {
					return b
				}
			}
			if v, ok := h.images[name]; ok {
				switch f := v.(type) {
				case *ui.Bitmap:
					return f
				case func() *ui.Bitmap:
					return f()
				case func(int) *ui.Bitmap:
					return f(0)
				}
			}
			return nil
		}
		// 宿主翻译函数
		if cfg.host.translate != nil {
			hostAccess.Translate = cfg.host.translate
		}
	}
	// 从文件系统加载 SVG 资源
	hostAccess.SVGs = assetMgr.AllSVGs()
	// 宿主依赖注入对象
	hostAccess.Provide = cfg.provide
	// 主题：全局注册（扩展库）+ 宿主 Host.Theme
	hostAccess.Themes = themeSnapshot(cfg.host)
	// 消息目录
	if catalog != nil {
		hostAccess.Catalog = catalog
	}
	// 主线程钩子（D1）：透传 LoadOption 配置到渲染器
	hostAccess.RunOnMain = cfg.runOnMain
	hostAccess.Refresh = cfg.refresh

	// 获取自定义组件原型
	customComps := getCustomComponentPrototypes()

	// 检查 logic 组件的 ScopedResolver 支持
	for _, comp := range renderComps {
		if comp.Logic {
			if _, ok := defaultResolution.(render.ScopedResolver); !ok {
				return nil, fmt.Errorf("组件 %q 声明了 logic，但 Resolver 未实现 ScopedResolver 接口", comp.Name)
			}
		}
	}

	renderer := render.New(views, shortcuts, compRegistry, defaultResolution, hostAccess, customComps)
	if cfg.placeholders {
		renderer.EnablePlaceholders()
	}
	// 设置模板内组件
	renderer.SetTemplateComponents(renderComps)
	if err := renderer.PrepareShortcuts(); err != nil {
		return nil, fmt.Errorf("快捷键解析: %w", err)
	}

	// 输出加载过程中的警告（如未声明属性）
	for _, w := range cfg.warnings {
		log.Printf("[mygo-dsl] 警告：%s", w)
	}

	return &Document{
		views:          views,
		shortcuts:       shortcuts,
		renderer:        renderer,
		vmBindings:      vmBindings,
		components:      parsedComps,
		catalog:         catalog,
		Warnings:        cfg.warnings,
		animatingViews:  make(map[string]bool),
		animCancelFlags: make(map[string]*bool),
	}, nil
}

// Render 渲染指定视图到当前帧。
func (d *Document) Render(c *ui.Context, view string) {
	d.renderer.Render(c, view)
	// 渲染后检查 ViewModel 字段变化并触发回调
	d.checkChanges()
}

// Views 返回全部视图名（按字典序排序）。
func (d *Document) Views() []string {
	names := make([]string, 0, len(d.views))
	for name := range d.views {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Catalog 返回消息目录。
func (d *Document) Catalog() *Catalog {
	if d == nil {
		return nil
	}
	return d.catalog
}

// Handle 是渲染后通过 id 查找到的组件句柄。
type Handle = render.Handle

// Find 在指定视图中查找 id 对应的组件句柄。
func (d *Document) Find(view, id string) (*Handle, bool) {
	return d.renderer.Find(view, id)
}

// ContentSize 返回视图内容测量尺寸（上一帧布局结果）。
// 仅当视图声明了 auto-height 时有意义。
func (d *Document) ContentSize(view string) (width, height float32, ok bool) {
	return d.renderer.ContentSize(view)
}

// NeedsAutoHeight 返回视图是否声明了 auto-height。
func (d *Document) NeedsAutoHeight(view string) bool {
	return d.renderer.ViewAutoHeight(view)
}

// FitWindow 根据内容测量值自动调整窗口高度。
// 在窗口 Content 回调中、doc.Render() 之后调用。
// 窗口处于最大化/全屏状态时跳过调整。
func (d *Document) FitWindow(w *mygo.Window, view string) {
	if !d.NeedsAutoHeight(view) {
		return
	}
	_, h, ok := d.ContentSize(view)
	if !ok || h <= 0 {
		return
	}
	if w.IsMaximized() || w.IsFullScreen() {
		return
	}
	cw, ch := w.ContentSize()
	newH := int(h)
	if abs(newH-ch) > 1 { // 阈值 1px，避免浮点抖动
		w.SetContentSize(cw, newH)
	}
}

// FitWindowAnimated 带动画过渡的窗口高度自适应。
// duration 为动画时长，ease 为缓动函数（nil 时使用默认 ease-out）。
// 在窗口 Content 回调中、doc.Render() 之后调用。
// 动画期间会跳过测量和调整，避免反复触发。
func (d *Document) FitWindowAnimated(w *mygo.Window, view string, duration time.Duration) {
	if !d.NeedsAutoHeight(view) {
		return
	}
	// 动画进行中，跳过本次测量和调整
	if d.animatingViews[view] {
		return
	}
	_, h, ok := d.ContentSize(view)
	if !ok || h <= 0 {
		return
	}
	if w.IsMaximized() || w.IsFullScreen() {
		return
	}
	cw, ch := w.ContentSize()
	newH := int(h)
	if abs(newH-ch) <= 1 { // 阈值 1px，避免浮点抖动
		return
	}
	// 标记动画进行中
	d.animatingViews[view] = true
	// L2 修复：创建取消标记
	cancelled := new(bool)
	d.animCancelFlags[view] = cancelled
	// 使用 mygo 的动画系统进行平滑过渡
	animateWindowSize(w, cw, ch, cw, newH, duration, cancelled, func() {
		// 动画完成后清除标记
		delete(d.animatingViews, view)
		delete(d.animCancelFlags, view)
	})
}

// CancelAnimations 取消指定视图的所有动画。
// L2 修复：窗口销毁时调用，防止动画协程永久卡住。
func (d *Document) CancelAnimations(view string) {
	if flag, ok := d.animCancelFlags[view]; ok {
		*flag = true
	}
	delete(d.animatingViews, view)
	delete(d.animCancelFlags, view)
}

// animateWindowSize 使用动画过渡窗口尺寸变化。
// 通过逐帧调用 SetContentSize 实现平滑过渡。
// L2 修复：添加取消机制，窗口销毁时停止动画。
func animateWindowSize(w *mygo.Window, fromW, fromH, toW, toH int, duration time.Duration, cancelled *bool, onComplete func()) {
	if duration <= 0 {
		w.SetContentSize(toW, toH)
		if onComplete != nil {
			onComplete()
		}
		return
	}

	const fps = 60
	frameDuration := time.Second / fps
	totalFrames := int(duration / frameDuration)
	if totalFrames <= 0 {
		totalFrames = 1
	}

	frame := 0
	var tick func()
	tick = func() {
		// L2 修复：检查取消标记
		if cancelled != nil && *cancelled {
			return
		}
		frame++
		if frame >= totalFrames {
			w.SetContentSize(toW, toH)
			if onComplete != nil {
				onComplete()
			}
			return
		}
		// ease-out quad: t * (2 - t)（修正注释：非 cubic）
		t := float64(frame) / float64(totalFrames)
		ease := t * (2 - t)
		curW := int(float64(fromW) + (float64(toW)-float64(fromW))*ease)
		curH := int(float64(fromH) + (float64(toH)-float64(fromH))*ease)
		w.SetContentSize(curW, curH)
		// 异步调度下一帧
		go func() {
			time.Sleep(frameDuration)
			w.Update(tick)
		}()
	}
	w.Update(tick)
}

// abs 返回整数的绝对值。
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// checkChanges 对比所有 ViewModel 绑定的快照，触发变更回调。
func (d *Document) checkChanges() {
	for _, b := range d.vmBindings {
		fields := b.FieldNames()
		// 如果快照未初始化，先拍摄快照
		if b.Snapshot() == nil {
			b.TakeSnapshot(fields)
		} else {
			// CheckChanges 内部已把快照更新为当前值，无需重复拍摄
			b.CheckChanges(fields)
		}
	}
}

func compileTemplate(tpl *parser.Template, reg *schema.Registry, am *assets.Manager, cfg *loadConfig, comps map[string]*parsedComponent, usedComps map[string]bool) (*render.View, []error) {
	var errs []error
	view := &render.View{
		Name:       tpl.Name,
		Theme:      tpl.Theme,
		AutoHeight: tpl.AutoHeight,
	}
	if tpl.Root != nil {
		root, rerrs := compileNode(tpl.Root, reg, am, cfg, nil, comps, usedComps)
		if len(rerrs) > 0 {
			errs = append(errs, rerrs...)
		}
		view.Root = root
	}
	return view, errs
}

// isDirectiveAttr 报告属性名是否为指令（v-if/v-for/v-model 等），
// 指令已编译到节点字段，不进入属性表。
func isDirectiveAttr(name string) bool {
	return name == "v-if" || name == "v-else-if" || name == "v-else" ||
		name == "v-for" || name == "v-model" || strings.HasPrefix(name, "v-model:")
}

// compileNode 编译节点。parentSlots 是父组件声明的具名子槽标签集合：
// 槽标签（如 split 的 <first>/<second>）即使未单独注册也视为已知。
// templateComps 是模板内组件表，usedComps 记录已使用的组件名（用于未使用警告）。
func compileNode(n *parser.Node, reg *schema.Registry, am *assets.Manager, cfg *loadConfig, parentSlots map[string]bool, templateComps map[string]*parsedComponent, usedComps map[string]bool) (*render.Node, []error) {
	return compileNodeWithDepth(n, reg, am, cfg, parentSlots, templateComps, usedComps, 0, false)
}

// compileNodeWithDepth 带深度检查的 compileNode。
// inComponentTemplate 表示当前是否在组件模板内部编译。
func compileNodeWithDepth(n *parser.Node, reg *schema.Registry, am *assets.Manager, cfg *loadConfig, parentSlots map[string]bool, templateComps map[string]*parsedComponent, usedComps map[string]bool, depth int, inComponentTemplate bool) (*render.Node, []error) {
	if n == nil {
		return nil, nil
	}

	// 检查深度上限
	if depth > cfg.maxDepth {
		return nil, []error{fmt.Errorf("%s: 组件嵌套深度 %d 超过上限 %d", n.Pos, depth, cfg.maxDepth)}
	}

	var errs []error
	rn := &render.Node{
		Pos:   n.Pos,
		Tag:   n.Tag,
		Attrs: make(map[string]*render.Attr),
	}

	// 检查是否是模板内组件（ns:name 格式，ns 是当前文档命名空间）
	var templateComp *parsedComponent
	if cfg.namespace != "" {
		ns, name := ext.SplitTag(n.Tag)
		if ns == cfg.namespace {
			templateComp = templateComps[name]
			if templateComp != nil && usedComps != nil {
				usedComps[name] = true
			}
		}
	}

	comp := reg.Lookup(n.Tag)
	if comp == nil && templateComp == nil && n.Tag != "" && !parentSlots[n.Tag] && !n.IsSlot {
		if !(cfg.lenient && cfg.placeholders) {
			errs = append(errs, unknownComponentError(n.Pos, n.Tag, reg, cfg))
		}
	}

	// 如果是模板内组件，设置模板信息
	if templateComp != nil {
		rn.IsTemplateComp = true
		// L7: 使用缓存避免重复编译
		var tRoot *render.Node
		var terrs []error
		if cached, ok := cfg.templateCompCache[templateComp.Name]; ok {
			tRoot = cached
		} else {
			tRoot, terrs = compileTemplateCompRoot(templateComp.Root, reg, am, cfg, templateComps, usedComps)
			cfg.templateCompCache[templateComp.Name] = tRoot
		}
		if len(terrs) > 0 {
			errs = append(errs, terrs...)
		}
		rn.TemplateRoot = tRoot
		rn.TemplateProps = make(map[string]expr.Expr)
		rn.TemplateEmits = make(map[string]string)
	}

	seen := map[string]bool{}
	for _, a := range n.Attrs {
		if isDirectiveAttr(a.Name) {
			continue
		}
		// id 属性所有组件都支持，跳过 Spec 校验，但需要添加到 rn.Attrs
		if a.Name == "id" {
			ra, aerrs := compileAttr(a, comp, am, n.Pos)
			if len(aerrs) > 0 {
				errs = append(errs, aerrs...)
				continue
			}
			rn.Attrs[ra.Name] = ra
			seen[ra.Name] = true
			continue
		}
		// 模板内组件校验
		if templateComp != nil {
			if a.IsEvent {
				if !hasString(templateComp.Emits, a.Name) {
					errs = append(errs, fmt.Errorf("%s: 组件 %q 没有事件 @%s（声明的 emits: %v）", n.Pos, n.Tag, a.Name, templateComp.Emits))
					continue
				}
			} else if !isPropDeclared(templateComp.Props, a.Name) {
				errs = append(errs, fmt.Errorf("%s: 组件 %q 没有属性 %q（声明的 props: %v）", n.Pos, n.Tag, a.Name, propNames(templateComp.Props)))
				continue
			} else {
				// 字面量类型校验
				if !a.IsDynamic {
					prop := findProp(templateComp.Props, a.Name)
					if prop != nil && !checkLiteralType(a.Value, prop.Type) {
						errs = append(errs, fmt.Errorf("%s: 属性 %s 的值 %q 与声明类型 %s 不符", n.Pos, a.Name, a.Value, prop.Type))
					}
				}
			}
		}
		// Spec 驱动校验：属性与事件必须声明。
		// 槽子节点（如 settings 的 <item>、floating-button-group 的 <button>）
		// 是父组件的数据描述符，标签名与注册组件同名时不按该组件的 Spec 校验。
		if comp != nil && !parentSlots[n.Tag] {
			if a.IsEvent {
				if !hasEvent(comp.Events, a.Name) {
					errs = append(errs, fmt.Errorf("%s: 组件 %q 没有事件 @%s", n.Pos, n.Tag, a.Name))
					continue
				}
			} else if _, ok := comp.Props[a.Name]; !ok {
				// 未知属性降级为警告（支持反射回退透传）
				cfg.warnings = append(cfg.warnings, fmt.Sprintf("%s: 组件 %q 未声明属性 %q（将通过反射回退透传）", n.Pos, n.Tag, a.Name))
				// 继续编译，不中断
			}
		}
		ra, aerrs := compileAttr(a, comp, am, n.Pos)
		if len(aerrs) > 0 {
			errs = append(errs, aerrs...)
			continue
		}
		rn.Attrs[ra.Name] = ra
		seen[ra.Name] = true

		// 收集模板内组件的 props 表达式
		if templateComp != nil && !ra.IsEvent {
			if ra.IsDynamic && ra.Expr != nil {
				rn.TemplateProps[ra.Name] = ra.Expr
			} else if ra.Value != "" {
				// 静态值包装为常量表达式
				rn.TemplateProps[ra.Name] = &constExpr{value: ra.Value}
			}
		}
		// 收集模板内组件的 emits
		if templateComp != nil && ra.IsEvent {
			rn.TemplateEmits[ra.Name] = ra.EventAction
		}
	}

	// 提取 id 属性（所有组件都支持）
	if idAttr, ok := rn.Attrs["id"]; ok {
		if idAttr.IsDynamic {
			rn.IDExpr = idAttr.Expr
		} else {
			rn.ID = idAttr.Value
		}
		delete(rn.Attrs, "id") // id 不进入普通属性
	}

	// 必填属性检查
	if templateComp != nil {
		for _, p := range templateComp.Props {
			if p.Required && !seen[p.Name] {
				errs = append(errs, fmt.Errorf("%s: 组件 %q 缺少必填属性 %q", n.Pos, n.Tag, p.Name))
			}
		}
	}
	if comp != nil {
		for name, p := range comp.Props {
			if p.Required && !seen[name] {
				errs = append(errs, fmt.Errorf("%s: 组件 %q 缺少必填属性 %q", n.Pos, n.Tag, name))
			}
		}
	}

	// image/avatar 的 :handle 与 src 互斥校验
	if (n.Tag == "image" || n.Tag == "avatar") && seen["handle"] && seen["src"] {
		errs = append(errs, fmt.Errorf("%s: 组件 %q 的 :handle 与 src 互斥，不能同时指定", n.Pos, n.Tag))
	}
	// 校验 handle 名字在 WithImageHandles 声明的集合中
	if seen["handle"] {
		if ha, ok := rn.Attrs["handle"]; ok && ha.Value != "" {
			if cfg.imageHandles != nil && !cfg.imageHandles[ha.Value] {
				errs = append(errs, fmt.Errorf("%s: 组件 %q 的 handle %q 未在 WithImageHandles 中声明", n.Pos, n.Tag, ha.Value))
			}
		}
	}

	if n.VIf != nil {
		e, err := expr.Compile(n.VIf.Expr)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: v-if 表达式: %w", n.Pos, err))
		} else {
			rn.VIf = e
		}
	}
	if n.VElseIf != nil {
		e, err := expr.Compile(n.VElseIf.Expr)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: v-else-if 表达式: %w", n.Pos, err))
		} else {
			rn.VElseIf = e
		}
	}
	rn.IsElse = n.VElse

	if n.VFor != nil {
		rn.VFor = &render.VFor{
			Var:   n.VFor.Var,
			Index: n.VFor.Index,
			Item:  n.VFor.Item,
		}
		e, err := expr.Compile(n.VFor.Expr)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: v-for 表达式: %w", n.Pos, err))
		} else {
			rn.VFor.Expr = e
		}
		// v-for 缺 :key 警告（仅 log，不阻塞加载）
		if !seen["key"] {
			log.Printf("%s: 警告：v-for 缺少 :key 属性", n.Pos)
		}
	}
	// v-model：编译为绑定列表（无参 Name 为空；命名如 v-model:low），
	// 渲染期按组件 Spec.Models 声明匹配取用。
	vmNames := map[string]bool{}
	for _, m := range n.VModels {
		if vmNames[m.Name] {
			errs = append(errs, fmt.Errorf("%s: v-model 参数 %q 重复", m.Pos, m.Name))
			continue
		}
		vmNames[m.Name] = true
		if comp != nil && comp.Spec != nil && !specHasModel(comp.Spec, m.Name) {
			if m.Name == "" {
				errs = append(errs, fmt.Errorf("%s: 组件 %q 不支持 v-model", m.Pos, n.Tag))
			} else {
				errs = append(errs, fmt.Errorf("%s: 组件 %q 不支持 v-model:%s", m.Pos, n.Tag, m.Name))
			}
			continue
		}
		rn.VModels = append(rn.VModels, &render.VModelBinding{
			Pos:   m.Pos,
			Name:  m.Name,
			Field: m.Expr,
		})
	}

	// 子节点编译：把本组件声明的具名子槽标签传下去
	var childSlots map[string]bool
	if comp != nil && comp.Spec != nil && len(comp.Spec.Slots) > 0 {
		childSlots = make(map[string]bool, len(comp.Spec.Slots))
		for _, s := range comp.Spec.Slots {
			childSlots[s] = true
		}
	}
	// 模板内组件默认允许 <slot />
	if templateComp != nil {
		if childSlots == nil {
			childSlots = make(map[string]bool)
		}
		childSlots["slot"] = true
	}
	for _, child := range n.Children {
		// slot 用法校验：只允许在模板内组件内部
		if child.IsSlot && !inComponentTemplate && templateComp == nil {
			errs = append(errs, fmt.Errorf("%s: <slot /> 只允许在模板内组件内部", child.Pos))
		}
		rc, cerrs := compileNodeWithDepth(child, reg, am, cfg, childSlots, templateComps, usedComps, depth+1, inComponentTemplate)
		if len(cerrs) > 0 {
			errs = append(errs, cerrs...)
			continue
		}
		rn.Children = append(rn.Children, rc)
	}

	if n.Text != "" {
		rn.Text = n.Text
		for _, interp := range n.Interpolations {
			e, err := expr.Compile(interp.Expr)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: 插值表达式: %w", n.Pos, err))
				continue
			}
			// Raw 使用原始未去空格的表达式（优先用 Raw 字段，回退到 Expr）
			raw := interp.Raw
			if raw == "" {
				raw = interp.Expr
			}
			rn.Interpolations = append(rn.Interpolations, &render.Interpolation{
				Expr:        e,
				Raw:         raw,
				Placeholder: "{{" + raw + "}}",
			})
		}
	}

	return rn, errs
}

func compileAttr(a *parser.Attr, comp *schema.Component, am *assets.Manager, pos parser.Pos) (*render.Attr, []error) {
	var errs []error
	ra := &render.Attr{
		Pos:  a.Pos,
		Name: a.Name,
	}

	switch {
	case a.IsDynamic:
		ra.IsDynamic = true
		e, err := expr.Compile(a.Value)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: 属性 %s 表达式: %w", pos, a.Name, err))
		} else {
			ra.Expr = e
		}
	case a.IsEvent:
		ra.IsEvent = true
		ra.EventAction = a.Value
		// 预编译动作名与参数表达式（D5）：加载期一次性解析编译，触发路径零解析零编译
		name, argStrs := render.ParseActionCall(a.Value)
		ra.EventName = name
		for _, argStr := range argStrs {
			e, err := expr.Compile(argStr)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: 事件 %s 参数表达式 %q: %w", a.Pos, a.Name, argStr, err))
			} else {
				ra.EventArgExprs = append(ra.EventArgExprs, e)
			}
		}
	default:
		ra.Value = a.Value
		if comp != nil {
			if prop, ok := comp.Props[a.Name]; ok {
				converted, cerr := schema.ConvertStaticValue(a.Value, prop.Type)
				if cerr != nil {
					errs = append(errs, fmt.Errorf("%s: 属性 %s: %w", pos, a.Name, cerr))
				} else {
					ra.Converted = converted
				}
			}
		}
		if a.Name == "src" && !a.IsDynamic {
			resolved, rerr := am.Resolve(a.Value, pos.File)
			if rerr != nil {
				errs = append(errs, fmt.Errorf("%s: %w", pos, rerr))
			} else {
				ra.ResolvedSrc = resolved
			}
		}
	}

	return ra, errs
}

func hasEvent(events []string, name string) bool {
	for _, e := range events {
		if e == name {
			return true
		}
	}
	return false
}

// compileTemplateCompRoot 编译模板内组件的模板根节点。
// L1 修复：返回错误而不是吞掉。
func compileTemplateCompRoot(n *parser.Node, reg *schema.Registry, am *assets.Manager, cfg *loadConfig, templateComps map[string]*parsedComponent, usedComps map[string]bool) (*render.Node, []error) {
	if n == nil {
		return nil, nil
	}
	rn, errs := compileNodeWithDepth(n, reg, am, cfg, nil, templateComps, usedComps, 0, true)
	return rn, errs
}

// constExpr 是常量表达式。
type constExpr struct {
	value string
}

func (e *constExpr) Eval(ctx expr.Context) (any, error) {
	return e.value, nil
}

func (e *constExpr) String() string {
	return e.value
}

// checkComponentRecursion 检查组件是否存在递归引用。
func checkComponentRecursion(comps []*parser.Component, namespace string) error {
	// 构建组件依赖图
	deps := make(map[string]map[string]bool)
	for _, c := range comps {
		deps[c.Name] = make(map[string]bool)
		collectComponentRefs(c.Root, namespace, deps[c.Name])
	}

	// DFS 检测环
	visited := make(map[string]bool)
	inStack := make(map[string]bool)
	var path []string

	var dfs func(name string) error
	dfs = func(name string) error {
		if inStack[name] {
			// 找到环
			cycleStart := -1
			for i, n := range path {
				if n == name {
					cycleStart = i
					break
				}
			}
			if cycleStart >= 0 {
				cycle := append(path[cycleStart:], name)
				return fmt.Errorf("组件环：%s", formatCycle(cycle, namespace))
			}
		}
		if visited[name] {
			return nil
		}
		visited[name] = true
		inStack[name] = true
		path = append(path, name)

		for dep := range deps[name] {
			if err := dfs(dep); err != nil {
				return err
			}
		}

		path = path[:len(path)-1]
		inStack[name] = false
		return nil
	}

	for _, c := range comps {
		if !visited[c.Name] {
			if err := dfs(c.Name); err != nil {
				return err
			}
		}
	}
	return nil
}

// collectComponentRefs 收集节点树中引用的组件名字。
func collectComponentRefs(n *parser.Node, namespace string, refs map[string]bool) {
	if n == nil {
		return
	}
	// 检查是否是模板内组件引用
	if namespace != "" {
		ns, name := splitTag(n.Tag)
		if ns == namespace {
			refs[name] = true
		}
	}
	for _, child := range n.Children {
		collectComponentRefs(child, namespace, refs)
	}
}

// splitTag 分割标签为命名空间和名字。
func splitTag(tag string) (string, string) {
	idx := strings.Index(tag, ":")
	if idx < 0 {
		return "", tag
	}
	return tag[:idx], tag[idx+1:]
}

// formatCycle 格式化组件环路径。
func formatCycle(cycle []string, namespace string) string {
	parts := make([]string, len(cycle))
	for i, name := range cycle {
		if namespace != "" {
			parts[i] = namespace + ":" + name
		} else {
			parts[i] = name
		}
	}
	return strings.Join(parts, " → ")
}

// checkStaticIDs 检查视图内静态 id 的唯一性。
func checkStaticIDs(n *render.Node, viewName string) []error {
	ids := make(map[string]render.Pos)
	var errs []error
	collectStaticIDs(n, ids, &errs)
	return errs
}

// collectStaticIDs 递归收集静态 id 并检查重复。
func collectStaticIDs(n *render.Node, ids map[string]render.Pos, errs *[]error) {
	if n == nil {
		return
	}
	if n.ID != "" {
		if prevPos, ok := ids[n.ID]; ok {
			*errs = append(*errs, fmt.Errorf("%s: id %q 重复（首次定义在 %s）", n.Pos, n.ID, prevPos))
		} else {
			ids[n.ID] = n.Pos
		}
	}
	for _, child := range n.Children {
		collectStaticIDs(child, ids, errs)
	}
	// 模板内组件的模板也需要检查
	if n.IsTemplateComp && n.TemplateRoot != nil {
		collectStaticIDs(n.TemplateRoot, ids, errs)
	}
}

func hasString(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

func isPropDeclared(props []parser.ComponentProp, name string) bool {
	for _, p := range props {
		if p.Name == name {
			return true
		}
	}
	return false
}

func findProp(props []parser.ComponentProp, name string) *parser.ComponentProp {
	for i := range props {
		if props[i].Name == name {
			return &props[i]
		}
	}
	return nil
}

func propNames(props []parser.ComponentProp) []string {
	names := make([]string, len(props))
	for i, p := range props {
		names[i] = p.Name
	}
	return names
}

// checkLiteralType 检查字面量值是否与声明类型匹配。
func checkLiteralType(value, propType string) bool {
	switch propType {
	case "string":
		return true // 任何值都可以是字符串
	case "int":
		// 尝试解析为整数
		_, err := strconv.Atoi(value)
		return err == nil
	case "float":
		// 尝试解析为浮点数
		_, err := strconv.ParseFloat(value, 64)
		return err == nil
	case "bool":
		return value == "true" || value == "false"
	case "color":
		// 简单检查：#RRGGBB 或已知颜色名
		return strings.HasPrefix(value, "#") || len(value) > 0
	case "list":
		// 字面量列表应该是 JSON 数组格式，这里简化处理
		return strings.HasPrefix(value, "[")
	case "any":
		return true
	}
	return true
}

// knownLibs 是保留命名空间对应的扩展库导入路径（错误提示用）。
var knownLibs = map[string]string{
	"onevra": "github.com/xuejike/mygo-dsl-onevra",
}

// excludedComponents 是核心库明确不提供的组件（mygo 有但不适合 DSL 声明式）
var excludedComponents = map[string]string{
	"native-view":        "需要 Go 平台对象，不由 DSL 提供",
	"web-view":           "需要 Go 平台对象，不由 DSL 提供",
	"video":              "需要 Go 平台对象，不由 DSL 提供",
	"themed":             "主题相关组件由扩展库提供",
	"overlay":            "浮层组件请使用 popover 或 modal",
}

// excludedMygoMissing 是 mygo 本身没有的组件
var excludedMygoMissing = []string{
	"stack", "key-capture", "pointer-area", "canvas",
}

// unknownComponentError 按命名空间解析规则给出针对性错误。
func unknownComponentError(pos parser.Pos, tag string, reg *schema.Registry, cfg *loadConfig) error {
	ns, name := ext.SplitTag(tag)
	
	// 检查排除清单
	if ns == "" {
		if msg, ok := excludedComponents[name]; ok {
			return fmt.Errorf("%s: 未知组件 %q：%s，可用 dsl.Register 自行提供", pos, name, msg)
		}
		for _, excluded := range excludedMygoMissing {
			if name == excluded {
				return fmt.Errorf("%s: 未知组件 %q：mygo 无对应控件，可用 dsl.Register 自行提供", pos, name)
			}
		}
		// 检查 *Base 后缀
		if strings.HasSuffix(name, "-base") {
			return fmt.Errorf("%s: 未知组件 %q：*Base 构造不由 DSL 提供，请使用对应的主题化版本，或用 dsl.Register 自行提供", pos, name)
		}
	}
	
	switch {
	case ns == "ui":
		return fmt.Errorf("%s: 无前缀即 mygo 基础组件，请去掉 ui:（写 <%s>）", pos, name)
	case ns != "" && ext.HasNamespace(ns):
		// 已声明命名空间下组件不存在：列出可用组件，近似名给提示
		var avail []string
		for _, s := range ext.Specs(ns) {
			avail = append(avail, s.Tag)
		}
		msg := fmt.Sprintf("%s: 命名空间 %s 下没有组件 %q，可用组件: %s", pos, ns, name, strings.Join(avail, ", "))
		if hint := closestName(name, avail); hint != "" {
			msg += fmt.Sprintf("（是否想用 %s:%s？）", ns, hint)
		}
		return fmt.Errorf("%s", msg)
	case ns != "" && ext.Reserved(ns):
		if lib, ok := knownLibs[ns]; ok {
			return fmt.Errorf("%s: 命名空间 %s 未声明，请导入 %s", pos, ns, lib)
		}
		return fmt.Errorf("%s: 命名空间 %s 未声明，请导入对应扩展库", pos, ns)
	case ns != "" && ns != cfg.namespace:
		return fmt.Errorf("%s: 命名空间 %s 不属于当前文档", pos, ns)
	default:
		// 无前缀（或当前文档命名空间）：核心表与全局 Go 组件都没有
		var avail []string
		for _, c := range reg.All() {
			if !strings.Contains(c.Tag, ":") {
				avail = append(avail, c.Tag)
			}
		}
		msg := fmt.Sprintf("%s: 未知组件 %q", pos, tag)
		if hint := closestName(name, avail); hint != "" {
			msg += fmt.Sprintf("（是否想用 %s？）", hint)
		}
		return fmt.Errorf("%s", msg)
	}
}

// closestName 在候选中找编辑距离 ≤2 的近似名（取最近者）；无则返回空。
func closestName(name string, candidates []string) string {
	best, bestDist := "", 3
	for _, c := range candidates {
		d := editDistance(name, c)
		if d < bestDist {
			best, bestDist = c, d
		}
	}
	return best
}

// editDistance 是 Levenshtein 距离（小写比较，滚动数组）。
func editDistance(a, b string) int {
	a, b = strings.ToLower(a), strings.ToLower(b)
	la, lb := len(a), len(b)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev := make([]int, lb+1)
	cur := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		cur[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, min(cur[j-1]+1, prev[j-1]+cost))
		}
		prev, cur = cur, prev
	}
	return prev[lb]
}

func specHasModel(s *ext.Spec, name string) bool {
	for _, m := range s.Models {
		if m.Name == name {
			return true
		}
	}
	return false
}

// unknownPropError 当属性在组件中不存在时，检查同名标签在其他命名空间
// 是否有该属性，并给出提示。例如 onevra:tabs 不支持 mygo tabs 的专有属性。
func unknownPropError(pos parser.Pos, fullTag, propName string, comp *schema.Component, reg *schema.Registry) error {
	ns, tag := ext.SplitTag(fullTag)

	// 构建基础错误消息
	baseMsg := fmt.Sprintf("%s: 组件 %q 没有属性 %q", pos, fullTag, propName)

	// 查找同名组件在其他命名空间的声明
	var otherNsProps map[string]*schema.Prop
	var otherNsTag string

	// 检查核心命名空间（无前缀）
	if ns != "" {
		coreComp := reg.Lookup(tag)
		if coreComp != nil {
			otherNsProps = coreComp.Props
			otherNsTag = tag
		}
	}

	// 检查其他扩展命名空间
	if otherNsProps == nil {
		for _, otherNs := range ext.Namespaces() {
			if otherNs == ns {
				continue
			}
			otherFullTag := otherNs + ":" + tag
			otherComp := reg.Lookup(otherFullTag)
			if otherComp != nil {
				otherNsProps = otherComp.Props
				otherNsTag = otherFullTag
				break
			}
		}
	}

	// 如果在其他命名空间找到该属性，给出提示
	if otherNsProps != nil {
		if _, ok := otherNsProps[propName]; ok {
			return fmt.Errorf("%s（%s 的 %q 有此属性，是否想用 <%s>？）",
				baseMsg, otherNsTag, propName, otherNsTag)
		}
	}

	// 没有在其他命名空间找到，列出当前组件的可用属性
	var availProps []string
	for name := range comp.Props {
		availProps = append(availProps, name)
	}
	sort.Strings(availProps)
	if len(availProps) > 0 {
		return fmt.Errorf("%s，可用属性: %s", baseMsg, strings.Join(availProps, ", "))
	}
	return fmt.Errorf("%s", baseMsg)
}

// checkVModelTypes 递归校验节点 v-model 绑定字段的存在性与类型。
func checkVModelTypes(n *render.Node, reg *schema.Registry, b *viewmodel.Binding) []error {
	if n == nil {
		return nil
	}
	var errs []error
	comp := reg.Lookup(n.Tag)
	if comp != nil && comp.Spec != nil {
		for _, vm := range n.VModels {
			var model *ext.Model
			for i := range comp.Spec.Models {
				if comp.Spec.Models[i].Name == vm.Name {
					model = &comp.Spec.Models[i]
					break
				}
			}
			if model == nil {
				continue // 编译期已报“不支持 v-model”
			}
			field, ok := b.Fields[vm.Field]
			if !ok {
				errs = append(errs, fmt.Errorf("%s: v-model 字段 %q 在 ViewModel 中不存在", vm.Pos, vm.Field))
				continue
			}
			if !modelTypeMatches(field.Type, model.Type) {
				errs = append(errs, fmt.Errorf("%s: v-model 字段 %q 类型为 %s，组件 %q 期望 %s",
					vm.Pos, vm.Field, field.Type, n.Tag, model.Type))
			}
		}
	}
	for _, child := range n.Children {
		errs = append(errs, checkVModelTypes(child, reg, b)...)
	}
	return errs
}

// modelTypeMatches 检查 ViewModel 字段类型与 v-model 声明类型是否一致。
// 指针字段（如 Query *string 直连宿主状态）按指向类型判断。
func modelTypeMatches(t reflect.Type, m ext.ModelType) bool {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	switch m {
	case ext.ModelString:
		return t.Kind() == reflect.String
	case ext.ModelInt:
		return t.Kind() == reflect.Int
	case ext.ModelFloat:
		return t.Kind() == reflect.Float64
	case ext.ModelBool:
		return t.Kind() == reflect.Bool
	case ext.ModelStrings:
		return t == reflect.TypeOf([]string(nil))
	case ext.ModelTime:
		return t == reflect.TypeOf(time.Time{})
	case ext.ModelColor:
		return t == reflect.TypeOf(ui.Color{})
	}
	return false
}

func compileShortcut(s *parser.Shortcut) ([]*render.Shortcut, []error) {
	rs := &render.Shortcut{
		Mod:    s.Mod,
		Key:    s.Key,
		Global: s.Global,
		Action: s.Action,
	}
	if s.WhenExpr != "" {
		e, err := expr.Compile(s.WhenExpr)
		if err != nil {
			return nil, []error{fmt.Errorf("%s: shortcuts :when 表达式: %w", s.Pos, err)}
		}
		rs.WhenExpr = e
	}
	// 预编译动作名与参数表达式（D5）
	name, argStrs := render.ParseActionCall(s.Action)
	rs.ActionName = name
	for _, argStr := range argStrs {
		e, err := expr.Compile(argStr)
		if err != nil {
			return nil, []error{fmt.Errorf("%s: shortcuts 动作参数表达式 %q: %w", s.Pos, argStr, err)}
		}
		rs.ActionArgExprs = append(rs.ActionArgExprs, e)
	}
	return []*render.Shortcut{rs}, nil
}

// extRegistrySnapshot 由 ext 注册表生成组件 schema 快照。
// baseOnly 为真时只用基础层（WithoutGlobals）：忽略 compat 覆盖层与宿主 Go 组件。
func extRegistrySnapshot(baseOnly bool) *schema.Registry {
	snap := schema.NewRegistry()
	nsList := append([]string{""}, ext.Namespaces()...)
	for _, ns := range nsList {
		specs := ext.Specs(ns)
		if baseOnly {
			specs = ext.SpecsBase(ns)
		}
		for _, s := range specs {
			c := schema.FromSpec(s)
			c.Tag = fullTag(ns, s.Tag)
			snap.Register(c)
		}
	}
	if !baseOnly {
		// 宿主全局 Go 组件（dsl.Register）；ext 层已注册的标签优先
		//（内置占位与 compat 覆盖不能被 globalRegistry 的基础层盖掉）
		globalMu.RLock()
		for _, c := range globalRegistry.All() {
			if snap.Lookup(c.Tag) == nil {
				snap.Register(c)
			}
		}
		globalMu.RUnlock()
	}
	return snap
}

// fullTag 拼接命名空间与标签。
func fullTag(ns, tag string) string {
	if ns == "" {
		return tag
	}
	return ns + ":" + tag
}

// L8 修复：使用 errors.Join 保留错误链，支持 errors.Is/As
func joinErrors(errs []error) error {
	if len(errs) == 0 {
		return nil
	}
	if len(errs) == 1 {
		return errs[0]
	}
	// 使用标准库 errors.Join 保留错误链
	return errors.Join(errs...)
}

// compositeResolver 组合 ViewModel 和 Host 的 resolver。
type compositeResolver struct {
	vm        *viewmodel.Binding
	host      *Host
	runOnMain func(func()) // 主线程钩子，Load 期注入；nil 时原地执行（D3）
}

func (c *compositeResolver) GetVar(name string) (any, bool) {
	// 先查 ViewModel
	if val, ok := c.vm.GetVar(name); ok {
		return val, true
	}
	// 再查 Host 变量
	c.host.mu.RLock()
	val, ok := c.host.vars[name]
	c.host.mu.RUnlock()
	if ok {
		return val, true
	}
	return nil, false
}

func (c *compositeResolver) GetField(name string) any {
	if field, ok := c.vm.Fields[name]; ok {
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
	return nil
}

func (c *compositeResolver) CallFunc(name string, args []any) (any, error) {
	// 先查 ViewModel
	if fn, ok := c.vm.Functions[name]; ok {
		return callMethod(fn.Method, args)
	}
	// 再查 Host 函数
	c.host.mu.RLock()
	fn, ok := c.host.functions[name]
	c.host.mu.RUnlock()
	if ok {
		return fn(args)
	}
	return c.vm.CallFunc(name, args)
}

func (c *compositeResolver) CallAction(name string, args []any) error {
	// 特殊处理 toggle 动作：读改写整体经 RunOnMain 提交到 UI 线程（D3）
	if name == "toggle" && len(args) == 1 {
		fieldName, ok := args[0].(string)
		if !ok {
			return fmt.Errorf("toggle() 参数必须是字符串")
		}
		field, ok := c.vm.Fields[fieldName]
		if !ok || field.Type.Kind() != reflect.Bool {
			return fmt.Errorf("toggle() 目标字段 %q 不存在或不是布尔类型", fieldName)
		}
		// 读改写整体提交到 UI 线程；钩子为 nil 时原地执行（无头/测试退化）
		doToggle := func() {
			current := field.Value.Bool()
			field.Value.SetBool(!current)
		}
		if c.runOnMain != nil {
			c.runOnMain(doToggle)
		} else {
			doToggle()
		}
		return nil
	}
	
	// 先查 ViewModel
	if act, ok := c.vm.Actions[name]; ok {
		_, err := callMethod(act.Method, args)
		return err
	}
	// 再查 Host 动作
	c.host.mu.RLock()
	fn, ok := c.host.actions[name]
	c.host.mu.RUnlock()
	if ok {
		return fn(args)
	}
	return c.vm.CallAction(name, args)
}

func (c *compositeResolver) SetField(name string, val any) error {
	return c.vm.SetField(name, val)
}

// errorType 缓存 error 接口类型，避免每次调用反射构造。
var errorType = reflect.TypeOf((*error)(nil)).Elem()

func callMethod(method reflect.Value, args []any) (any, error) {
	mt := method.Type()
	
	// L6 修复：参数个数校验
	numIn := mt.NumIn()
	isVariadic := mt.IsVariadic()
	if !isVariadic && len(args) != numIn {
		return nil, fmt.Errorf("参数个数不匹配：期望 %d 个，得到 %d 个", numIn, len(args))
	}
	if isVariadic && len(args) < numIn-1 {
		return nil, fmt.Errorf("参数个数不足：至少需要 %d 个", numIn-1)
	}
	
	// 构造参数列表（即使为空也需要非 nil 切片）
	in := make([]reflect.Value, len(args))
	if len(args) > 0 {
		for i, a := range args {
			// 确定参数类型
			var paramType reflect.Type
			if isVariadic && i >= numIn-1 {
				// 变参部分：取最后一个参数的元素类型
				paramType = mt.In(numIn - 1).Elem()
			} else if i < numIn {
				paramType = mt.In(i)
			} else {
				return nil, fmt.Errorf("参数过多：期望最多 %d 个", numIn)
			}
			
			if a == nil {
				in[i] = reflect.Zero(paramType)
				continue
			}
			av := reflect.ValueOf(a)
			// 表达式算术返回 float64，按参数类型做整数收窄，避免反射 Call panic
			if av.Type() != paramType && av.Kind() == reflect.Float64 {
				switch paramType.Kind() {
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					av = reflect.ValueOf(int64(a.(float64))).Convert(paramType)
				case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
					av = reflect.ValueOf(uint64(a.(float64))).Convert(paramType)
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
	// L6 修复：使用类型断言而不是 IsNil()，避免对非指针类型 panic
	if last.Type().Implements(errorType) {
		if err, ok := last.Interface().(error); ok && err != nil {
			return nil, err
		}
	}
	if len(out) > 1 {
		return out[0].Interface(), nil
	}
	return out[0].Interface(), nil
}
