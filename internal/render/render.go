// Package render 实现 DSL 节点树到 mygo ui 调用的翻译。
// 组件渲染按 ext.Spec 调度：渲染器负责表达式求值、v-model 回写、
// 具名子槽与事件分发，Spec.Render 只描述“如何调用控件”。
package render

import (
	"fmt"
	"log"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/reflectmeta"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/strutil"
)

// Renderer 管理渲染过程。
type Renderer struct {
	views              map[string]*View
	shortcuts          []*Shortcut
	registry           *schema.Registry
	resolver           Resolver            // 当前帧活跃 resolver（Render 时按视图切换）
	resolvers          map[string]Resolver // 按视图名索引的 resolver 表（P0-2 修复）
	scope              scopeStack
	errSeen            map[string]bool               // 去重运行时错误
	errMu              sync.Mutex                    // 保护 errSeen 的并发访问（UI 线程与动作协程）
	svgCache           map[string]*ui.SVG            // 缓存已加载的 SVG
	host               HostAccess                    // 宿主提供的图标、翻译等
	customComps        map[string]any                // 自定义组件原型
	theme              *ui.Theme                     // 当前帧主题，供 theme 变量与静态色名解析
	placeholders       bool                          // 未知组件画占位框（预览用）
	templateComps      map[string]*TemplateComponent // 模板内组件
	slotStack          []slotFrame                   // 模板组件使用处子节点栈（供 <slot /> 渲染）
	componentResolvers map[string]OwnerResolver      // 模板组件独立 ViewModel（组件名 -> resolver）
	idRegistry         map[string]*Handle            // 运行时 ID 注册表
	idByView           map[string]map[string]bool    // 按视图索引的 ID 集合（P1-4 修复）
	idDuplicates       map[string]bool               // 已记录的重复动态 ID（只记录一次）
	overrides          map[string]map[string]any     // 覆盖层：id -> prop -> value
	prevFrameIDs       map[string]bool               // 上一帧存在的 ID（用于抖动保护）
	translateCache     map[string]string             // 无参数翻译缓存（locale:key -> text）
	lastLocale         string                        // 上一帧的语言（用于清空缓存）
	contentSizes       map[string][2]float32         // 视图名 -> [宽度, 高度]，上一帧测量值
	heightDirty        map[string]bool               // 视图名 -> 是否需要重新测量高度
	// 渲染树指纹：用于检测渲染树是否变化
	renderFingerprint map[string]uint64      // 视图名 -> 当前帧指纹
	prevFingerprint   map[string]uint64      // 视图名 -> 上一帧指纹
	curFingerprint    uint64                 // 当前渲染中的指纹累加器
	fingerprintActive bool                   // 是否正在收集指纹
	currentView       string                 // 当前渲染的视图名（P0-2 修复）
	scoped            scopedState            // logic 组件实例的生命周期状态
	forPath           []int                  // 当前 v-for 下标路径（生成 logic 组件实例 id）
	builtinFuncs      map[string]builtinFunc // 内置函数表（P0-4 修复）

	// P0-1/P0-3 优化：预计算的服务闭包和 spec 元数据缓存
	svcWithScope    func(map[string]any, func())        // 作用域管理服务（预建闭包，跨节点复用）
	svcSVG          func(string, string) *ui.SVG        // SVG 加载服务（预建闭包，跨节点复用）
	specPropSetCache map[*ext.Spec]map[string]bool      // spec -> 已声明属性名集合（注册期构建）
}

// New 创建渲染器。
// resolvers 是按视图名索引的 resolver 表（P0-2 修复）；
// defaultResolver 是回退 resolver（用于无视图匹配时，如 logic 组件检查）。
func New(views map[string]*View, shortcuts []*Shortcut, reg *schema.Registry, defaultResolver Resolver, host HostAccess, customComps map[string]any) *Renderer {
	r := &Renderer{
		views:            views,
		shortcuts:        shortcuts,
		registry:         reg,
		resolver:         defaultResolver,
		resolvers:        make(map[string]Resolver),
		errSeen:          make(map[string]bool),
		svgCache:         make(map[string]*ui.SVG),
		host:             host,
		customComps:      customComps,
		idRegistry:       make(map[string]*Handle),
		idByView:         make(map[string]map[string]bool),
		idDuplicates:     make(map[string]bool),
		overrides:        make(map[string]map[string]any),
		prevFrameIDs:     make(map[string]bool),
		translateCache:   make(map[string]string),
		builtinFuncs:     make(map[string]builtinFunc),
		specPropSetCache: make(map[*ext.Spec]map[string]bool),
	}

	// P0-3 优化：预建服务闭包（跨节点复用，避免每节点分配）
	r.svcWithScope = func(vars map[string]any, fn func()) {
		r.scope.push()
		for k, v := range vars {
			r.scope.set(k, v)
		}
		fn()
		r.scope.pop()
	}
	r.svcSVG = func(src, name string) *ui.SVG {
		if src != "" {
			return r.loadSVG(src)
		}
		if name != "" {
			if svg := r.loadNamedIcon(name); svg != nil {
				return svg
			}
			// 找不到图标时返回默认的 puzzle 图标，避免 nil 导致绘制崩溃
			if svg := r.loadNamedIcon("puzzle"); svg != nil {
				return svg
			}
		}
		return nil
	}

	return r
}

// SetResolvers 设置按视图名索引的 resolver 表（P0-2 修复）。
// 必须在首次 Render 前调用。
func (r *Renderer) SetResolvers(resolvers map[string]Resolver) {
	r.resolvers = resolvers
}

// EnablePlaceholders 让未知组件渲染占位框而不是记录错误（预览用）。
func (r *Renderer) EnablePlaceholders() { r.placeholders = true }

// SetTemplateComponents 设置模板内组件。
func (r *Renderer) SetTemplateComponents(comps map[string]*TemplateComponent) {
	r.templateComps = comps
}

// Render 渲染指定视图。
// P0-2 修复：按视图名切换 resolver，避免多视图串数据。
// P0-10 修复：渲染期 panic 防护。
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

	// P0-2 修复：切换到该视图的 resolver
	if res, ok := r.resolvers[viewName]; ok {
		r.resolver = res
	}
	r.currentView = viewName
	// 复位作用域栈：上一帧若中途 panic，push/pop 可能失衡
	r.scope.data = r.scope.data[:0]
	r.scope.spans = r.scope.spans[:0]
	r.forPath = r.forPath[:0]
	r.slotStack = r.slotStack[:0]
	r.beginScopedFrame()
	defer r.endScopedFrame()

	// 初始化内置函数（首次渲染时）
	if len(r.builtinFuncs) == 0 {
		r.initBuiltinFuncs()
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

	// P0-10 修复：渲染期 panic 防护
	defer func() {
		if rv := recover(); rv != nil {
			r.logError(parser.Pos{}, fmt.Errorf("渲染视图 %q panic: %v", viewName, rv))
		}
	}()

	if v.Root != nil {
		if v.AutoHeight {
			r.renderRootAutoHeight(ctx, v)
		} else {
			r.renderNode(ctx, v.Root)
		}
	}
	// 走到这里说明整帧未 panic，允许卸载本帧未出现的 logic 组件实例
	r.scoped.complete = true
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

	// P1-1 静态子树快速路径：跳过所有动态检查
	if n.IsSubtreeStatic {
		// 静态 ID 注册（如果有）
		if n.ID != "" {
			r.RegisterID(n.ID, n, "", false, nil)
		}
		// 直接渲染，跳过 v-if/v-else-if/v-for/动态ID/指纹检查
		r.renderByTag(c, n)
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
	if n.IsSlot {
		r.renderSlot(c)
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

// slotFrame 一层模板组件调用的 <slot /> 上下文。
type slotFrame struct {
	children []*Node  // 使用处传入的子节点
	scopeLen int      // 进入组件前（使用处）的作用域长度
	resolver Resolver // 使用处的 resolver（组件可能切换到自己的 ViewModel）
}

// renderSlot 渲染 <slot />：在使用处的作用域中渲染最近一层模板组件使用处的子节点。
// 子节点看不到组件自身的 props；渲染期间弹出该层，使子节点中的 <slot /> 指向更外层组件。
func (r *Renderer) renderSlot(c *ui.Context) {
	if len(r.slotStack) == 0 {
		return
	}
	top := len(r.slotStack) - 1
	frame := r.slotStack[top]
	r.slotStack = r.slotStack[:top]

	savedData, savedSpans, savedRes := r.scope.data, r.scope.spans, r.resolver
	n := frame.scopeLen
	if n > len(savedData) {
		n = len(savedData)
	}
	r.scope.data = append([]scope(nil), savedData[:n]...)
	r.scope.spans = nil
	if frame.resolver != nil {
		r.resolver = frame.resolver
	}
	r.renderChildren(c, frame.children)
	r.scope.data, r.scope.spans, r.resolver = savedData, savedSpans, savedRes

	r.slotStack = append(r.slotStack, frame)
}

// renderTemplateComponent 渲染模板内组件：将 props 作为作用域变量，展开组件模板。
func (r *Renderer) renderTemplateComponent(c *ui.Context, n *Node) {
	// 记录使用处子节点，供组件模板中的 <slot /> 渲染
	r.slotStack = append(r.slotStack, slotFrame{children: n.Children, scopeLen: len(r.scope.data), resolver: r.resolver})
	defer func() { r.slotStack = r.slotStack[:len(r.slotStack)-1] }()

	// 组件绑定了独立 ViewModel 时，组件模板内的名字先在该 ViewModel 中解析（props 求值后切换）。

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

	// props 已在使用处求值；切换到组件独立 ViewModel（未绑定时无操作）
	defer r.enterComponentResolver(n)()

	// 渲染组件模板
	if n.TemplateLogic {
		props := make(map[string]any, len(n.TemplateProps))
		for name := range n.TemplateProps {
			if v, ok := r.scope.get(name); ok {
				props[name] = v
			}
		}
		r.renderLogicComponent(n, props, func() { r.renderNode(c, n.TemplateRoot) })
		return
	}
	r.renderNode(c, n.TemplateRoot)
}

// renderSpec 按 Spec 渲染组件：求值属性、准备 v-model 与子槽、
// 调用 Render，最后把 Resolver 模式的帧内临时值回写。
func (r *Renderer) renderSpec(c *ui.Context, n *Node, spec *ext.Spec) {
	// P0-1 优化：Spec 元数据预计算（注册期构建，跨帧复用）
	// 使用 spec 的 propTypes map（如果存在），否则回退到线性扫描
	specPropSet := r.getSpecPropSet(spec)

	// P0-3 优化：惰性分配 Models/Events（无 v-model/无事件时不分配）
	en := &ext.Node{
		Tag:   n.Tag,
		Props: r.evalProps(n, spec),
	}
	en.SetSpecProps(specPropSet)

	// 惰性分配 Events：仅当节点有事件属性时
	hasEvents := false
	for name, a := range n.Attrs {
		if a.IsEvent {
			if en.Events == nil {
				en.Events = make(map[string]bool)
			}
			en.Events[name] = true
			hasEvents = true
		}
	}

	// R3 修复：更新已注册 Handle 的 props（避免 RegisterID 中重复求值）
	if n.ID != "" {
		if h, ok := r.idRegistry[n.ID]; ok && h.props == nil {
			h.props = en.Props
		}
	} else if n.IDExpr != nil {
		// P1-4 修复：动态 ID 也需要更新 props
		val, err := r.evalExpr(n.IDExpr)
		if err == nil {
			if id, ok := val.(string); ok && id != "" {
				if h, ok2 := r.idRegistry[id]; ok2 && h.props == nil {
					h.props = en.Props
				}
			}
		}
	}

	// P0-3 优化：惰性分配 Models（无 v-model 时不分配）
	hasModels := len(spec.Models) > 0 && len(n.VModels) > 0
	var writebacks []modelWriteback
	if hasModels {
		en.Models = make(map[string]*ext.ModelBinding, len(spec.Models))
	}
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
			if en.Models == nil {
				en.Models = make(map[string]*ext.ModelBinding, len(spec.Models))
			}
			en.Models[m.Name] = &ext.ModelBinding{Type: m.Type, Ptr: ptr}
			continue
		}
		val := r.resolverModelValue(vb, m.Type)
		ptr := newModelPtr(m.Type, val)
		if en.Models == nil {
			en.Models = make(map[string]*ext.ModelBinding, len(spec.Models))
		}
		en.Models[m.Name] = &ext.ModelBinding{Type: m.Type, Ptr: ptr}
		writebacks = append(writebacks, modelWriteback{
			pos: vb.Pos, field: vb.Field, typ: m.Type, ptr: ptr, initial: modelDeref(ptr),
		})
	}

	// 具名子槽与普通子节点
	if len(spec.Slots) > 0 {
		en.Slots = make(map[string][]*ext.Child, len(spec.Slots))
		// P2-2 优化：使用 Spec 预计算的 slotSet
		slotSet := spec.SlotSet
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

	// P0-3 优化：惰性分配 Emit（无事件时不创建闭包）
	if hasEvents {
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
	}

	// P0-3 优化：服务闭包提升（使用 Renderer 预建的闭包，避免每节点分配）
	en.WithScope = r.svcWithScope
	en.SVG = r.svcSVG
	en.Bitmap = r.host.Bitmap
	en.Handle = r.handlePtr
	en.ListState = r.listStatePtr
	en.FieldPtr = r.fieldPtr
	en.Var = r.GetVar

	// 渲染：优先使用 Spec.Render；为 nil 时走反射回退路径
	if spec.Render != nil {
		spec.Render(c, en)
		// P1-2 TODO: Render 函数应调用 ApplyFallback 以应用补充属性
		// 当前补充属性仅通过校验，未在渲染期应用
		// 需要修改 Render 签名为 func(c, en) Element，或让每个 Render 函数自行调用 ApplyFallback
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
	// P0-2 增量渲染优化：静态属性缓存
	// 纯静态节点（无动态属性、无覆盖层）：直接返回缓存 map，零分配
	if len(n.DynamicAttrs) == 0 && !n.hasOverride {
		return n.StaticProps
	}

	// 含动态属性或覆盖层：复用 propsCache，只覆盖动态键
	if n.propsCache == nil {
		// 首次调用：初始化缓存 map，复制静态属性
		n.propsCache = make(map[string]any, len(n.StaticProps)+len(n.DynamicAttrs))
		for k, v := range n.StaticProps {
			n.propsCache[k] = v
		}
	} else {
		// 后续调用：重置为静态值（清除上帧的动态值）
		for k, v := range n.StaticProps {
			n.propsCache[k] = v
		}
	}

	// 求值动态属性
	for _, a := range n.DynamicAttrs {
		if a.ResolvedSrc != "" {
			n.propsCache[a.Name] = a.ResolvedSrc
			continue
		}
		if specPropType(spec, a.Name) == ext.Color {
			n.propsCache[a.Name] = r.colorAttr(a)
			continue
		}
		n.propsCache[a.Name] = r.resolveAttrValue(a)
	}

	// 应用覆盖层（在属性求值之后）
	if n.hasOverride && n.ID != "" {
		if overrides, ok := r.overrides[n.ID]; ok {
			for name, value := range overrides {
				n.propsCache[name] = value
			}
		}
	}

	return n.propsCache
}

// specPropType 查 Spec 声明的属性类型；未声明返回 ext.Any。
// P2-4 优化：使用预计算的 PropTypes 映射，O(1) 查找代替线性扫描。
func specPropType(spec *ext.Spec, name string) ext.PropType {
	if spec != nil && spec.PropTypes != nil {
		if t, ok := spec.PropTypes[name]; ok {
			return t
		}
	}
	return ext.Any
}

// P0-1 优化：getSpecPropSet 获取或构建 spec 的已声明属性名集合。
// 使用缓存避免每节点重复构建 map。
func (r *Renderer) getSpecPropSet(spec *ext.Spec) map[string]bool {
	if spec == nil {
		return nil
	}
	// 查缓存
	if cached, ok := r.specPropSetCache[spec]; ok {
		return cached
	}
	// 构建并缓存
	propSet := make(map[string]bool, len(spec.Props))
	for _, p := range spec.Props {
		propSet[p.Name] = true
	}
	r.specPropSetCache[spec] = propSet
	return propSet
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
// P1-4/P1-5 修复：条件节点也需要注册 ID 和累加指纹，否则 Find 和 auto-height 漏检。
func (r *Renderer) renderNodeSkipCond(c *ui.Context, n *Node) {
	if n == nil {
		return
	}
	// v-for 循环
	if n.VFor != nil {
		r.renderVFor(c, n)
		return
	}
	// P1-5 修复：累加标签指纹
	r.fingerprintAddString(n.Tag)
	// P1-4 修复：注册 ID（与 renderNode 保持一致）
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

// kebabToPascal 把属性名转为 PascalCase 字段名（kebab-case 与 camelCase 均可）。
func kebabToPascal(s string) string { return strutil.KebabToPascal(s) }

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

	// P1-2 优化：类型化迭代，避免 toSlice 的中间切片分配
	switch items := val.(type) {
	case interface{ MockItems() []any }:
		// 预览用 mock 值：按配置展开为若干行
		mockItems := items.MockItems()
		r.fingerprintAdd(uint64(len(mockItems)))
		for i, item := range mockItems {
			r.renderVForItem(c, n, item, i)
		}
	case []any:
		r.fingerprintAdd(uint64(len(items)))
		for i, item := range items {
			r.renderVForItem(c, n, item, i)
		}
	case []string:
		r.fingerprintAdd(uint64(len(items)))
		for i, item := range items {
			r.renderVForItem(c, n, item, i)
		}
	case []int:
		r.fingerprintAdd(uint64(len(items)))
		for i, item := range items {
			r.renderVForItem(c, n, item, i)
		}
	case []float64:
		r.fingerprintAdd(uint64(len(items)))
		for i, item := range items {
			r.renderVForItem(c, n, item, i)
		}
	case []bool:
		r.fingerprintAdd(uint64(len(items)))
		for i, item := range items {
			r.renderVForItem(c, n, item, i)
		}
	default:
		// 回退到反射路径（处理命名切片类型等）
		fallbackItems := toSlice(val)
		r.fingerprintAdd(uint64(len(fallbackItems)))
		for i, item := range fallbackItems {
			r.renderVForItem(c, n, item, i)
		}
	}
}

// renderVForItem 渲染 v-for 的单个迭代项。
func (r *Renderer) renderVForItem(c *ui.Context, n *Node, item any, i int) {
	r.scope.push()
	r.forPath = append(r.forPath, i)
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
		// P2-1 优化：用字符串拼接代替 fmt.Sprintf，减少分配
		r.RegisterID(n.ID+"["+strconv.Itoa(i)+"]", n, "", false, nil)
	} else if n.IDExpr != nil {
		// 动态 ID：求值后注册
		val, err := r.evalExpr(n.IDExpr)
		if err == nil {
			if id, ok := val.(string); ok && id != "" {
				r.RegisterID(id+"["+strconv.Itoa(i)+"]", n, "", true, nil)
			}
		}
	}
	// 直接按标签渲染，避免再次触发 v-for
	r.renderByTag(c, n)
	r.forPath = r.forPath[:len(r.forPath)-1]
	r.scope.pop()
}

// capturedScope 事件闭包捕获的渲染上下文：作用域变量（v-for / props）与当前 resolver
// （模板组件可绑定独立 ViewModel，事件需在其所在组件的 resolver 下求值与分发）。
type capturedScope struct {
	data     []scope
	resolver Resolver
}

// captureScope 快照当前作用域与 resolver。
func (r *Renderer) captureScope() capturedScope {
	cs := capturedScope{resolver: r.resolver}
	if len(r.scope.data) > 0 {
		cs.data = append([]scope(nil), r.scope.data...)
	}
	return cs
}

// withScope 在临时恢复捕获的作用域与 resolver 的情况下执行 fn。
func (r *Renderer) withScope(s capturedScope, fn func()) {
	savedRes := r.resolver
	if s.resolver != nil {
		r.resolver = s.resolver
	}
	defer func() { r.resolver = savedRes }()
	if s.data == nil {
		fn()
		return
	}
	saved := r.scope.data
	r.scope.data = s.data
	fn()
	r.scope.data = saved
}

// 辅助方法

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
	if !ok && r.host.SVGLoader != nil {
		data, ok = r.host.SVGLoader(path)
	}
	if !ok {
		// P2 修复：资源缺失时记日志，而非静默返回空 SVG
		r.logError(parser.Pos{}, fmt.Errorf("SVG 资源 %q 未注册（请检查 WithSVG 或 Host.SVG 注册）", path))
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
// P1-8 修复：优先使用 IconLookup 实时查找，回退到 Icons 快照。
// 找不到时返回 nil，由调用方处理（避免崩溃）。
func (r *Renderer) loadNamedIcon(name string) *ui.SVG {
	if r.host.IconLookup != nil {
		if svg := r.host.IconLookup(name); svg != nil {
			return svg
		}
	}
	// 回退到加载期快照（兼容旧代码）
	if svg, ok := r.host.Icons[name]; ok {
		return svg
	}
	// 找不到时返回 nil，调用方需要检查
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
	if f, ok := r.resolver.(interface {
		GetField(name string) *ui.ListState
	}); ok {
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
