package dsl

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/assets"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/render"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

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
	animMu         sync.Mutex // 保护下面两个动画状态 map（Cancel 可能来自其他线程）
	animatingViews map[string]bool
	// L2 修复：动画取消标记
	animCancelFlags map[string]*atomic.Bool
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

	// 多根模板：解析器会把多个根元素包进无标签容器，渲染器不绘制它，整页会变空白
	for _, t := range allTemplates {
		if t.Root != nil && t.Root.Tag == "" && len(t.Root.Children) > 1 {
			cfg.warnings = append(cfg.warnings, fmt.Sprintf("%s: 视图 %q 有 %d 个根元素，多根模板不会被渲染（页面空白）；请用 <column>/<row> 包裹为单一根元素，modal、alert-dialog 等放进根元素内部", t.Pos, t.Name, len(t.Root.Children)))
		}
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

	// 先登记全部组件，再逐个编译：组件之间可任意顺序互相引用（与声明顺序、文件顺序无关）
	for _, c := range allComponents {
		parsedComps[c.Name] = &parsedComponent{
			Pos:   c.Pos,
			Name:  c.Name,
			Props: c.Props,
			Emits: c.Emits,
			Logic: c.Logic,
			Root:  c.Root,
		}
	}

	for _, c := range allComponents {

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
		cfg.warnings = append(cfg.warnings, builtinShadowWarnings(viewName, b)...)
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

	// 模板组件独立 ViewModel（WithComponentViewModel）
	compResolvers := make(map[string]render.OwnerResolver)
	for name, ptr := range cfg.componentVMs {
		if _, ok := renderComps[name]; !ok {
			errs = append(errs, fmt.Errorf("WithComponentViewModel: 模板组件 %q 不存在", name))
			continue
		}
		b, berrs := viewmodel.Bind(ptr, "component:"+name)
		if len(berrs) > 0 {
			errs = append(errs, berrs...)
			continue
		}
		vmBindings = append(vmBindings, b)
		var inner render.Resolver = b
		if cfg.host != nil {
			inner = &compositeResolver{vm: b, host: cfg.host, runOnMain: cfg.runOnMain}
		}
		compResolvers[name] = &componentVMResolver{Resolver: inner, vm: b}
	}
	// 按需创建的组件 ViewModel：首次渲染时由 lazyComponentVM 创建并绑定
	var lazyVMs []*lazyComponentVM
	for name, factory := range cfg.componentVMFactories {
		if _, ok := renderComps[name]; !ok {
			errs = append(errs, fmt.Errorf("WithComponentViewModelFactory: 模板组件 %q 不存在", name))
			continue
		}
		if _, dup := compResolvers[name]; dup {
			errs = append(errs, fmt.Errorf("模板组件 %q 同时使用了 WithComponentViewModel 和 WithComponentViewModelFactory", name))
			continue
		}
		if factory == nil {
			errs = append(errs, fmt.Errorf("WithComponentViewModelFactory: 组件 %q 的 factory 为 nil", name))
			continue
		}
		lz := &lazyComponentVM{name: name, factory: factory, host: cfg.host, runOnMain: cfg.runOnMain}
		lazyVMs = append(lazyVMs, lz)
		compResolvers[name] = lz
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
				resolvers[name] = viewmodel.NewMockResolverRepeat(cfg.mockRepeat)
			}
		}
	}

	// 非宽松模式下检查全部视图都有 resolver
	// P1-6 修复：无论是否有 VM，只要非宽松模式，未绑定的视图都报错
	if !cfg.lenient {
		for name := range views {
			if _, ok := resolvers[name]; !ok {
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

	// P0-2 修复：传递全部 resolver 表给渲染器，按视图名切换
	// defaultResolution 仍作为回退（logic 组件检查等）
	var defaultResolution render.Resolver
	if len(resolvers) > 0 {
		// 按视图名排序选择，确保确定性
		viewNames := make([]string, 0, len(resolvers))
		for name := range resolvers {
			viewNames = append(viewNames, name)
		}
		sort.Strings(viewNames)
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
		// P1-8 修复：图标也使用实时查找（与 Bitmap 一致），支持渲染期懒注册
		h := cfg.host
		hostAccess.IconLookup = func(name string) *ui.SVG {
			h.mu.RLock()
			defer h.mu.RUnlock()
			if v, ok := h.icons[name]; ok {
				if s, ok := v.(*ui.SVG); ok {
					return s
				}
			}
			return nil
		}
		// 位图 handle 实时查找：闭包直读宿主注册表，
		// 支持宿主在渲染期懒注册（如启动器按需提取应用图标）。
		// 使用读锁保证与并发注册的线程安全。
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
	hostAccess.SVGs = assetMgr.ReferencedSVGs()
	hostAccess.SVGLoader = assetMgr.OpenSVG
	// 宿主依赖注入对象
	hostAccess.Provide = cfg.provide
	// 主题：全局注册（扩展库）+ 宿主 Host.Theme
	hostAccess.Themes = themeSnapshot(cfg.host)
	// 消息目录
	if catalog != nil {
		hostAccess.Catalog = catalog
	}
	hostAccess.RunOnMain = cfg.runOnMain
	hostAccess.Refresh = cfg.refresh

	// 获取自定义组件原型
	customComps := getCustomComponentPrototypes()

	// 检查 logic 组件的 ScopedResolver 支持：按视图检查，只要求使用了 logic 组件的视图
	for _, name := range sortedViewNames(views) {
		for _, tag := range logicComponentsUsed(views[name].Root) {
			res := resolvers[name]
			if res == nil {
				res = defaultResolution
			}
			if _, ok := res.(render.ScopedResolver); !ok {
				return nil, fmt.Errorf("视图 %q 使用了声明 logic 的组件 %q，但其 Resolver 未实现 ScopedResolver 接口", name, tag)
			}
		}
	}

	renderer := render.New(views, shortcuts, compRegistry, defaultResolution, hostAccess, customComps)
	// P0-2 修复：设置按视图名索引的 resolver 表
	renderer.SetResolvers(resolvers)
	if cfg.placeholders {
		renderer.EnablePlaceholders()
	}
	// 设置模板内组件
	renderer.SetTemplateComponents(renderComps)
	renderer.SetComponentResolvers(compResolvers)
	if err := renderer.PrepareShortcuts(); err != nil {
		return nil, fmt.Errorf("快捷键解析: %w", err)
	}

	// 输出加载过程中的警告（如未声明属性）
	for _, w := range cfg.warnings {
		log.Printf("[mygo-dsl] 警告：%s", w)
	}

	doc := &Document{
		views:           views,
		shortcuts:       shortcuts,
		renderer:        renderer,
		vmBindings:      vmBindings,
		components:      parsedComps,
		catalog:         catalog,
		Warnings:        cfg.warnings,
		animatingViews:  make(map[string]bool),
		animCancelFlags: make(map[string]*atomic.Bool),
	}
	// 按需创建的组件 ViewModel 绑定后要登记到文档，才能触发 On<字段>Changed 回调
	for _, lz := range lazyVMs {
		lz.doc = doc
	}
	return doc, nil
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

// checkChanges 对比所有 ViewModel 绑定的快照，触发变更回调。
// P0-10 修复：添加 recover 防止回调 panic 导致整个应用崩溃。
func (d *Document) checkChanges() {
	for _, b := range d.vmBindings {
		func() {
			defer func() {
				if rv := recover(); rv != nil {
					log.Printf("[mygo-dsl] 视图 %q 变更回调 panic: %v", b.ViewName, rv)
				}
			}()
			fields := b.FieldNames()
			// 如果快照未初始化，先拍摄快照
			if b.Snapshot() == nil {
				b.TakeSnapshot(fields)
			} else {
				// CheckChanges 内部已把快照更新为当前值，无需重复拍摄
				b.CheckChanges(fields)
			}
		}()
	}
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
