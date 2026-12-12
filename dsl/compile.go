package dsl

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/assets"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/render"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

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
		Pos:    n.Pos,
		Tag:    n.Tag,
		Attrs:  make(map[string]*render.Attr),
		IsSlot: n.IsSlot,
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
		rn.TemplateName = templateComp.Name
		rn.TemplateLogic = templateComp.Logic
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
			} else if _, ok := comp.Props[a.Name]; !ok && a.Name != "key" {
				// key 是 v-for 的列表键，不属于组件属性，不告警
				if cfg.strictProps {
					errs = append(errs, fmt.Errorf("%s", undeclaredPropWarning(n.Pos, n.Tag, a.Name, comp)))
					continue
				}
				// 默认降级为警告（支持反射回退透传）
				cfg.warnings = append(cfg.warnings, undeclaredPropWarning(n.Pos, n.Tag, a.Name, comp))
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
		// id 默认不进入普通属性；但 Spec 显式声明了 id 属性的组件（如 sidebar-item 用 id 作选中键）需要保留
		declared := false
		if comp != nil {
			_, declared = comp.Props["id"]
		}
		if !declared {
			delete(rn.Attrs, "id")
		}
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
			cfg.warnings = append(cfg.warnings, fmt.Sprintf("%s: v-for 缺少 :key 属性", n.Pos))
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

	// P0-2 增量渲染优化：编译期分拣静态/动态属性
	// 静态属性在加载期预求值，跨帧复用；动态属性每帧求值
	rn.StaticProps = make(map[string]any, len(rn.Attrs))
	for name, a := range rn.Attrs {
		if a.IsEvent || strings.HasPrefix(name, "v-") {
			continue
		}
		if a.IsDynamic {
			// 动态属性：加入 DynamicAttrs 列表，每帧求值
			rn.DynamicAttrs = append(rn.DynamicAttrs, a)
		} else {
			// 静态属性：编译期预求值，存入 StaticProps
			if a.ResolvedSrc != "" {
				rn.StaticProps[name] = a.ResolvedSrc
			} else if comp != nil && isColorProp(comp, name) {
				// 静态颜色：编译期预解析
				rn.StaticProps[name] = parseStaticColor(a.Value)
			} else if a.Converted != nil {
				// 类型转换后的值（int/float/bool 等）
				rn.StaticProps[name] = a.Converted
			} else {
				rn.StaticProps[name] = a.Value
			}
		}
	}

	// P1-1 静态子树标记：编译期计算节点和子树的静态性
	// IsStatic：节点本身无动态内容（无表达式/指令/事件/动态ID/插值）
	rn.IsStatic = len(rn.DynamicAttrs) == 0 &&
		rn.VIf == nil && rn.VElseIf == nil && !rn.IsElse &&
		rn.VFor == nil && rn.IDExpr == nil &&
		len(rn.Interpolations) == 0 &&
		!rn.IsSlot && !rn.IsTemplateComp

	// 检查是否有事件属性
	if rn.IsStatic {
		for _, a := range rn.Attrs {
			if a.IsEvent {
				rn.IsStatic = false
				break
			}
		}
	}

	// IsSubtreeStatic：整棵子树都是静态的
	rn.IsSubtreeStatic = rn.IsStatic
	if rn.IsSubtreeStatic {
		for _, child := range rn.Children {
			if !child.IsSubtreeStatic {
				rn.IsSubtreeStatic = false
				break
			}
		}
	}

	return rn, errs
}

// isColorProp 判断组件的指定属性是否为颜色类型。
func isColorProp(comp *schema.Component, name string) bool {
	if comp == nil || comp.Props == nil {
		return false
	}
	if p, ok := comp.Props[name]; ok {
		return p.Type == schema.TypeColor
	}
	return false
}

// parseStaticColor 解析静态颜色字符串："#rrggbb"/"#rgb"、"transparent"。
// 主题色名依赖运行期主题，此处返回零值，由渲染期处理。
func parseStaticColor(s string) any {
	if s == "transparent" {
		return ui.Transparent
	}
	if strings.HasPrefix(s, "#") {
		hex := s[1:]
		switch len(hex) {
		case 3:
			v, err := strconv.ParseUint(hex, 16, 16)
			if err == nil {
				return ui.RGB(uint8(v>>8)*17, uint8(v>>4&0xf)*17, uint8(v&0xf)*17)
			}
		case 6:
			v, err := strconv.ParseUint(hex, 16, 32)
			if err == nil {
				return ui.RGB(uint8(v>>16), uint8(v>>8), uint8(v))
			}
		}
	}
	// 主题色名或无效值：返回字符串，由渲染期处理
	return s
}

func compileAttr(a *parser.Attr, comp *schema.Component, am *assets.Manager, pos parser.Pos) (*render.Attr, []error) {
	var errs []error
	ra := &render.Attr{
		Pos:  a.Pos,
		Name: a.Name,
	}

	switch {
	case a.IsDynamic:
		e, err := expr.Compile(a.Value)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: 属性 %s 表达式: %w", pos, a.Name, err))
		} else {
			// P1-3 优化：常量折叠后，"动态"属性可能变为纯常量
			if ce, ok := e.(expr.ConstExpr); ok {
				// 表达式已折叠为纯常量，当作静态属性处理
				ra.Value = fmt.Sprintf("%v", ce.ConstValue())
				ra.Expr = nil
				if comp != nil {
					if prop, ok := comp.Props[a.Name]; ok {
						converted, cerr := schema.ConvertStaticValue(ra.Value, prop.Type)
						if cerr == nil {
							ra.Converted = converted
						}
					}
				}
			} else {
				ra.IsDynamic = true
				ra.Expr = e
			}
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
		ns, name := ext.SplitTag(n.Tag)
		if ns == namespace {
			refs[name] = true
		}
	}
	for _, child := range n.Children {
		collectComponentRefs(child, namespace, refs)
	}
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

func specHasModel(s *ext.Spec, name string) bool {
	for _, m := range s.Models {
		if m.Name == name {
			return true
		}
	}
	return false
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

// undeclaredPropWarning 生成"未声明属性"警告。
// 带 Spec.Render 的组件不会对未声明属性做反射透传，属性不会生效，需明确提示并给出近似名。
func undeclaredPropWarning(pos parser.Pos, tag, attr string, comp *schema.Component) string {
	var names []string
	for n := range comp.Props {
		names = append(names, n)
	}
	sort.Strings(names)
	hint := ""
	if h := closestName(attr, names); h != "" {
		hint = fmt.Sprintf("（是否想用 %s？）", h)
	}
	if comp.Spec != nil && comp.Spec.Render != nil {
		return fmt.Sprintf("%s: 组件 %q 未声明属性 %q，该属性不会生效%s", pos, tag, attr, hint)
	}
	return fmt.Sprintf("%s: 组件 %q 未声明属性 %q（将通过反射回退透传）%s", pos, tag, attr, hint)
}

// reservedBuiltinNames 是渲染器内置函数名；ViewModel 的同名方法在调用路径上会被内置函数遮蔽。
var reservedBuiltinNames = []string{"t", "len", "range", "icon"}

// builtinShadowWarnings 检查 ViewModel 方法是否与内置函数同名。
func builtinShadowWarnings(view string, b *viewmodel.Binding) []string {
	var out []string
	for _, n := range reservedBuiltinNames {
		_, isFn := b.Functions[n]
		_, isAct := b.Actions[n]
		if isFn || isAct {
			out = append(out, fmt.Sprintf("视图 %q: ViewModel 方法 %q 与内置函数同名，表达式中的调用将使用内置函数", view, n))
		}
	}
	return out
}

// sortedViewNames 返回按字典序排序的视图名，保证报错顺序确定。
func sortedViewNames(views map[string]*render.View) []string {
	names := make([]string, 0, len(views))
	for n := range views {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// logicComponentsUsed 返回节点树中使用的、声明了 logic 的模板内组件标签（去重）。
func logicComponentsUsed(root *render.Node) []string {
	seen := map[string]bool{}
	var out []string
	var walk func(n *render.Node)
	walk = func(n *render.Node) {
		if n == nil {
			return
		}
		if n.IsTemplateComp && n.TemplateLogic && !seen[n.Tag] {
			seen[n.Tag] = true
			out = append(out, n.Tag)
		}
		for _, c := range n.Children {
			walk(c)
		}
		if n.IsTemplateComp {
			walk(n.TemplateRoot)
		}
	}
	walk(root)
	return out
}
