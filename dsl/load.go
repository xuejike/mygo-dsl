package dsl

import (
	"fmt"
	"io/fs"
	"reflect"
	"sort"

	"github.com/egoist/mygo/ui"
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
	host       *Host
	viewModels map[string]any
	provide    []any
	lenient    bool
	noGlobals  bool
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

// WithoutGlobals 让本次 Load 忽略全局注册表。
func WithoutGlobals() LoadOption {
	return func(c *loadConfig) { c.noGlobals = true }
}

// Document 是已加载的 DSL 文档。
type Document struct {
	views      map[string]*render.View
	shortcuts  []*render.Shortcut
	renderer   *render.Renderer
	vmBindings []*viewmodel.Binding
}

// Load 解析并校验 .mgv 文件，返回可渲染的文档。
func Load(fsys fs.FS, files []string, opts ...LoadOption) (*Document, error) {
	cfg := &loadConfig{}
	for _, o := range opts {
		o(cfg)
	}

	var allTemplates []*parser.Template
	var allShortcuts []*parser.Shortcut
	var errs []error
	assetMgr := assets.New(fsys)

	for _, f := range files {
		src, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, fmt.Errorf("读取 %s: %w", f, err)
		}
		tpls, scs, perrs := parser.Parse(f, src)
		for _, e := range perrs {
			errs = append(errs, e)
		}
		allTemplates = append(allTemplates, tpls...)
		allShortcuts = append(allShortcuts, scs...)
	}
	if len(errs) > 0 {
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

	// 获取组件 schema
	var compRegistry *schema.Registry
	if cfg.noGlobals {
		compRegistry = schema.NewRegistry()
	} else {
		compRegistry = globalRegistrySnapshot()
	}
	if cfg.host != nil {
		for _, c := range cfg.host.components {
			if err := compRegistry.AddHostComponent(c); err != nil {
				errs = append(errs, err)
			}
		}
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 校验并编译模板
	views := make(map[string]*render.View)
	for name, tpl := range viewNames {
		v, verrs := compileTemplate(tpl, compRegistry, assetMgr, cfg)
		if len(verrs) > 0 {
			errs = append(errs, verrs...)
			continue
		}
		views[name] = v
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	// 构建 ViewModel 绑定
	var vmBindings []*viewmodel.Binding
	resolvers := make(map[string]render.Resolver)
	for viewName, ptr := range cfg.viewModels {
		b, berrs := viewmodel.Bind(ptr, viewName)
		if len(berrs) > 0 {
			errs = append(errs, berrs...)
			continue
		}
		vmBindings = append(vmBindings, b)
		// 创建组合 resolver：先查 ViewModel，再查 Host
		if cfg.host != nil {
			resolvers[viewName] = &compositeResolver{vm: b, host: cfg.host}
		} else {
			resolvers[viewName] = b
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
	var defaultResolution render.Resolver
	if len(resolvers) > 0 {
		for _, r := range resolvers {
			defaultResolution = r
			break
		}
	} else {
		defaultResolution = viewmodel.NewMockResolver()
	}

	// 构建宿主访问
	hostAccess := render.HostAccess{
		Icons:  make(map[string]*ui.SVG),
		SVGs:   make(map[string][]byte),
		Images: make(map[string]func(int) *ui.Bitmap),
	}
	if cfg.host != nil {
		for name, svg := range cfg.host.icons {
			if s, ok := svg.(*ui.SVG); ok {
				hostAccess.Icons[name] = s
			}
		}
	}
	// 从文件系统加载 SVG 资源
	hostAccess.SVGs = assetMgr.AllSVGs()
	// 宿主依赖注入对象
	hostAccess.Provide = cfg.provide

	// 获取自定义组件原型
	customComps := getCustomComponentPrototypes()

	renderer := render.New(views, shortcuts, compRegistry, defaultResolution, hostAccess, customComps)
	if err := renderer.PrepareShortcuts(); err != nil {
		return nil, fmt.Errorf("快捷键解析: %w", err)
	}

	return &Document{
		views:      views,
		shortcuts:  shortcuts,
		renderer:   renderer,
		vmBindings: vmBindings,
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

func compileTemplate(tpl *parser.Template, reg *schema.Registry, am *assets.Manager, cfg *loadConfig) (*render.View, []error) {
	var errs []error
	view := &render.View{
		Name:  tpl.Name,
		Theme: tpl.Theme,
	}
	if tpl.Root != nil {
		root, rerrs := compileNode(tpl.Root, reg, am)
		if len(rerrs) > 0 {
			errs = append(errs, rerrs...)
		}
		view.Root = root
	}
	return view, errs
}

func compileNode(n *parser.Node, reg *schema.Registry, am *assets.Manager) (*render.Node, []error) {
	if n == nil {
		return nil, nil
	}
	var errs []error
	rn := &render.Node{
		Pos:   n.Pos,
		Tag:   n.Tag,
		Attrs: make(map[string]*render.Attr),
	}

	comp := reg.Lookup(n.Tag)
	if comp == nil && n.Tag != "" {
		errs = append(errs, fmt.Errorf("%s: 未知组件 %q", n.Pos, n.Tag))
	}

	for _, a := range n.Attrs {
		ra, aerrs := compileAttr(a, comp, am, n.Pos)
		if len(aerrs) > 0 {
			errs = append(errs, aerrs...)
			continue
		}
		rn.Attrs[ra.Name] = ra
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
	}
	if n.VModel != "" {
		rn.VModel = n.VModel
	}

	for _, child := range n.Children {
		rc, cerrs := compileNode(child, reg, am)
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
	case a.Name == "v-model":
		ra.IsVModel = true
		ra.VModelName = a.Value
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
	return []*render.Shortcut{rs}, nil
}

func globalRegistrySnapshot() *schema.Registry {
	globalMu.RLock()
	defer globalMu.RUnlock()
	snap := schema.NewRegistry()
	// 复制内置组件
	builtins := schema.InitBuiltinComponents()
	for _, tag := range []string{
		"column", "row", "scroll", "divider", "text", "icon", "image",
		"button", "switch", "tabs", "number-input", "text-input", "list",
		"item", "empty",
	} {
		if c := builtins.Lookup(tag); c != nil {
			snap.Register(c)
		}
	}
	// 复制自定义组件
	for tag := range globalPrototypes {
		if c := globalRegistry.Lookup(tag); c != nil {
			snap.Register(c)
		}
	}
	return snap
}

func joinErrors(errs []error) error {
	if len(errs) == 1 {
		return errs[0]
	}
	msg := "多个错误:\n"
	for _, e := range errs {
		msg += "  - " + e.Error() + "\n"
	}
	return fmt.Errorf("%s", msg)
}

// compositeResolver 组合 ViewModel 和 Host 的 resolver。
type compositeResolver struct {
	vm   *viewmodel.Binding
	host *Host
}

func (c *compositeResolver) GetVar(name string) (any, bool) {
	// 先查 ViewModel
	if val, ok := c.vm.GetVar(name); ok {
		return val, true
	}
	// 再查 Host 变量
	if val, ok := c.host.vars[name]; ok {
		return val, true
	}
	return nil, false
}

func (c *compositeResolver) GetField(name string) any {
	if field, ok := c.vm.Fields[name]; ok {
		if field.Value.CanAddr() {
			return field.Value.Addr().Interface()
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
	if fn, ok := c.host.functions[name]; ok {
		return fn(args)
	}
	return c.vm.CallFunc(name, args)
}

func (c *compositeResolver) CallAction(name string, args []any) error {
	// 特殊处理 toggle 动作
	if name == "toggle" && len(args) == 1 {
		fieldName, ok := args[0].(string)
		if !ok {
			return fmt.Errorf("toggle() 参数必须是字符串")
		}
		if field, ok := c.vm.Fields[fieldName]; ok {
			if field.Type.Kind() == reflect.Bool {
				current := field.Value.Bool()
				field.Value.SetBool(!current)
				return nil
			}
		}
		return fmt.Errorf("toggle() 目标字段 %q 不存在或不是布尔类型", fieldName)
	}
	
	// 先查 ViewModel
	if act, ok := c.vm.Actions[name]; ok {
		_, err := callMethod(act.Method, args)
		return err
	}
	// 再查 Host 动作
	if fn, ok := c.host.actions[name]; ok {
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
