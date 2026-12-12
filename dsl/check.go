package dsl

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/render"
)

// Schema 定义模板中可用的变量与动作集合。
type Schema struct {
	Vars    []string // 可用变量名
	Actions []string // 可用动作名
}

// CheckOption 是 Check 的选项。
type CheckOption func(*checkConfig)

type checkConfig struct {
	schema      *Schema
	lenient     bool
	strictNs    bool
	strictProps bool
	locales     string
	source      string
	namespace   string
}

// WithCheckNamespace 以指定命名空间加载模板（与运行时 WithNamespace 一致），
// 用于校验带 <ns:组件> 的插件模板。
func WithCheckNamespace(ns string) CheckOption {
	return func(c *checkConfig) {
		c.namespace = ns
	}
}

// WithSchema 设置校验用的 Schema。
func WithSchema(s Schema) CheckOption {
	return func(c *checkConfig) {
		c.schema = &s
	}
}

// WithCheckLenient 保留以兼容旧代码。
//
// Deprecated: Check 始终以宽松模式加载（不要求绑定 ViewModel），此选项无效果。
func WithCheckLenient() CheckOption {
	return func(c *checkConfig) {
		c.lenient = true
	}
}

// WithStrictNs 保留以兼容旧代码。
//
// Deprecated: 命名空间校验在 Load 阶段始终严格执行（未声明的命名空间、
// 越权前缀都会报错），此选项无效果。
func WithStrictNs() CheckOption {
	return func(c *checkConfig) {
		c.strictNs = true
	}
}

// WithCheckStrictProps 让 Check 把"组件未声明的属性"当作错误（默认只是警告）。
func WithCheckStrictProps() CheckOption {
	return func(c *checkConfig) {
		c.strictProps = true
	}
}

// WithCheckLocales 设置多语言目录，Check 时会加载并校验消息文件。
// dir 是 fsys 中的子目录，source 是源语言（空则为 "en"）。
func WithCheckLocales(dir, source string) CheckOption {
	return func(c *checkConfig) {
		c.locales = dir
		c.source = source
	}
}

// CheckResult 是 Check 的结果。
type CheckResult struct {
	Errors   []error  // 错误列表
	Warnings []string // 警告列表
}

// Check 校验 .mgv 文件的语法、组件、属性、资源路径，以及可选的变量与动作校验。
func Check(fsys fs.FS, files []string, opts ...CheckOption) *CheckResult {
	cfg := &checkConfig{}
	for _, o := range opts {
		o(cfg)
	}

	result := &CheckResult{}

	// 构建 Load 选项
	// Check 默认使用宽松模式，因为它是验证工具，不要求绑定 ViewModel
	var loadOpts []LoadOption
	loadOpts = append(loadOpts, WithLenient())
	if cfg.strictProps {
		loadOpts = append(loadOpts, WithStrictProps())
	}
	if cfg.locales != "" {
		loadOpts = append(loadOpts, WithLocales(cfg.locales, cfg.source))
	}
	if cfg.namespace != "" {
		loadOpts = append(loadOpts, WithNamespace(cfg.namespace))
	}

	// 尝试加载
	doc, err := Load(fsys, files, loadOpts...)
	if err != nil {
		// K3 修复：直接保留原始错误，避免丢失错误链
		result.Errors = append(result.Errors, err)
		return result
	}

	// 收集加载过程中的警告（如未声明属性）
	if doc != nil && len(doc.Warnings) > 0 {
		result.Warnings = append(result.Warnings, doc.Warnings...)
	}

	// 如果有 Schema，校验变量和动作引用
	if cfg.schema != nil && doc != nil {
		schemaErrors := checkSchemaRefsFromDoc(doc, cfg.schema)
		result.Errors = append(result.Errors, schemaErrors...)
	}

	return result
}

// 校验时隐式可用的变量、函数与动作（渲染器内置或由组件作用域提供）。
var (
	implicitVars    = map[string]bool{"theme": true, "i": true, "item": true, "row": true, "col": true, "index": true}
	implicitFuncs   = map[string]bool{"t": true, "len": true, "range": true, "icon": true}
	implicitActions = map[string]bool{"toggle": true}
)

// checkSchemaRefsFromDoc 遍历全部视图，校验表达式引用的变量、函数与动作是否在 Schema 中。
// v-for 变量与模板内组件的 prop 视为已声明。
func checkSchemaRefsFromDoc(doc *Document, schema *Schema) []error {
	if doc == nil || (len(schema.Vars) == 0 && len(schema.Actions) == 0) {
		return nil
	}
	vars := map[string]bool{}
	for _, v := range schema.Vars {
		vars[v] = true
	}
	actions := map[string]bool{}
	for _, a := range schema.Actions {
		actions[a] = true
	}
	c := &schemaChecker{vars: vars, actions: actions, seen: map[string]bool{}, doc: doc}
	for _, name := range doc.Views() {
		c.walk(doc.views[name].Root, map[string]bool{})
	}
	for _, s := range doc.shortcuts {
		c.expr(s.WhenExpr, s.Action, nil)
		c.action(s.ActionName, s.Action, nil)
		for _, e := range s.ActionArgExprs {
			c.expr(e, s.Action, nil)
		}
	}
	return c.errs
}

type schemaChecker struct {
	doc           *Document
	vars, actions map[string]bool
	seen          map[string]bool
	errs          []error
}

func (c *schemaChecker) report(pos any, format string, args ...any) {
	msg := fmt.Sprintf("%v: "+format, append([]any{pos}, args...)...)
	if c.seen[msg] {
		return
	}
	c.seen[msg] = true
	c.errs = append(c.errs, errors.New(msg))
}

func (c *schemaChecker) expr(e expr.Expr, pos any, local map[string]bool) {
	if e == nil {
		return
	}
	vs, fs := expr.Refs(e)
	for _, v := range vs {
		if !c.vars[v] && !implicitVars[v] && !local[v] {
			c.report(pos, "变量 %q 不在 Schema 中", v)
		}
	}
	for _, f := range fs {
		if !c.vars[f] && !implicitFuncs[f] {
			c.report(pos, "函数 %q 不在 Schema 中", f)
		}
	}
}

func (c *schemaChecker) action(name string, pos any, local map[string]bool) {
	if name == "" || implicitActions[name] || c.actions[name] {
		return
	}
	c.report(pos, "动作 %q 不在 Schema 中", name)
}

func (c *schemaChecker) walk(n *render.Node, local map[string]bool) {
	if n == nil {
		return
	}
	// 作用域：复制后追加 v-for 变量与模板内组件 prop
	scope := make(map[string]bool, len(local)+4)
	for k := range local {
		scope[k] = true
	}
	if n.VFor != nil {
		c.expr(n.VFor.Expr, n.Pos, local)
		for _, v := range []string{n.VFor.Var, n.VFor.Index, n.VFor.Item} {
			if v != "" {
				scope[v] = true
			}
		}
	}
	c.expr(n.VIf, n.Pos, local)
	c.expr(n.VElseIf, n.Pos, local)
	c.expr(n.IDExpr, n.Pos, scope)
	for _, vm := range n.VModels {
		if !c.vars[vm.Field] && !scope[vm.Field] {
			c.report(vm.Pos, "v-model 字段 %q 不在 Schema 中", vm.Field)
		}
	}
	for _, it := range n.Interpolations {
		c.expr(it.Expr, n.Pos, scope)
	}
	for _, a := range n.Attrs {
		if a.IsEvent {
			c.action(a.EventName, a.Pos, scope)
			for _, e := range a.EventArgExprs {
				c.expr(e, a.Pos, scope)
			}
			continue
		}
		c.expr(a.Expr, a.Pos, scope)
	}
	for _, ch := range n.Children {
		c.walk(ch, scope)
	}
	if n.IsTemplateComp && n.TemplateRoot != nil {
		inner := map[string]bool{}
		// 组件声明的全部 prop 与 emit（含使用处未传的可选项）
		if _, name := ext.SplitTag(n.Tag); c.doc != nil {
			if pc := c.doc.components[name]; pc != nil {
				for _, p := range pc.Props {
					inner[p.Name] = true
				}
				for _, em := range pc.Emits {
					inner[em] = true
				}
			}
		}
		for name := range n.TemplateProps {
			inner[name] = true
		}
		for name := range n.TemplateEmits {
			inner[name] = true
		}
		c.walk(n.TemplateRoot, inner)
	}
}

// closestString 在候选中找编辑距离 ≤2 的近似名。
func closestString(s string, candidates []string) string {
	best, bestDist := "", 3
	for _, c := range candidates {
		d := editDistance(s, c)
		if d < bestDist {
			best, bestDist = c, d
		}
	}
	return best
}
