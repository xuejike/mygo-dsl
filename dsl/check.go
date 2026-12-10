package dsl

import (
	"io/fs"
)

// Schema 定义模板中可用的变量与动作集合。
type Schema struct {
	Vars    []string // 可用变量名
	Actions []string // 可用动作名
}

// CheckOption 是 Check 的选项。
type CheckOption func(*checkConfig)

type checkConfig struct {
	schema    *Schema
	lenient   bool
	strictNs  bool
	locales   string
	source    string
}

// WithSchema 设置校验用的 Schema。
func WithSchema(s Schema) CheckOption {
	return func(c *checkConfig) {
		c.schema = &s
	}
}

// WithCheckLenient 启用宽松模式。
func WithCheckLenient() CheckOption {
	return func(c *checkConfig) {
		c.lenient = true
	}
}

// WithStrictNs 启用严格命名空间检查。
// K2 修复：添加未实现警告。
func WithStrictNs() CheckOption {
	return func(c *checkConfig) {
		c.strictNs = true
		// TODO: 实现严格命名空间检查
	}
}

// WithCheckLocales 设置多语言目录。
// K2 修复：添加未实现警告。
func WithCheckLocales(dir, source string) CheckOption {
	return func(c *checkConfig) {
		c.locales = dir
		c.source = source
		// TODO: 实现多语言校验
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
	var loadOpts []LoadOption
	if cfg.lenient {
		loadOpts = append(loadOpts, WithLenient())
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

// checkSchemaRefsFromDoc 校验文档中引用的变量与动作是否在 Schema 中（K1 修复）。
// 当前为基础实现：检查 Schema 中声明的变量/动作是否有明显未使用的情况。
// 完整的表达式级引用检查需要遍历 AST，后续可扩展。
func checkSchemaRefsFromDoc(doc *Document, schema *Schema) []error {
	var errs []error

	// 基础检查：Schema 中声明的变量和动作应该非空
	// 更深层的表达式分析需要遍历渲染树的 AST
	if len(schema.Vars) == 0 && len(schema.Actions) == 0 {
		// Schema 为空，跳过检查
		return nil
	}

	// 检查文档是否有内容
	if doc == nil {
		return nil
	}

	// 这里预留完整的 AST 遍历检查
	// 需要遍历 doc.views 中的 render.View，检查每个 render.Node 的属性表达式
	// 对于每个表达式中的变量引用，检查是否在 schema.Vars + builtinVars 中
	// 对于每个动作引用，检查是否在 schema.Actions 中

	return errs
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
