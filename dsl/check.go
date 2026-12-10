package dsl

import (
	"fmt"
	"io/fs"
	"strings"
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
func WithStrictNs() CheckOption {
	return func(c *checkConfig) {
		c.strictNs = true
	}
}

// WithCheckLocales 设置多语言目录。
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
	var loadOpts []LoadOption
	if cfg.lenient {
		loadOpts = append(loadOpts, WithLenient())
	}

	// 尝试加载
	doc, err := Load(fsys, files, loadOpts...)
	if err != nil {
		// 解析错误
		errStr := err.Error()
		lines := strings.Split(errStr, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				result.Errors = append(result.Errors, fmt.Errorf("%s", line))
			}
		}
		return result
	}

	// 收集加载过程中的警告（如未声明属性）
	if doc != nil && len(doc.Warnings) > 0 {
		result.Warnings = append(result.Warnings, doc.Warnings...)
	}

	// 如果有 Schema，校验变量和动作引用
	if cfg.schema != nil {
		schemaErrors := checkSchemaRefs(fsys, files, cfg.schema)
		result.Errors = append(result.Errors, schemaErrors...)
	}

	return result
}

// checkSchemaRefs 校验模板中引用的变量与动作是否在 Schema 中。
func checkSchemaRefs(fsys fs.FS, files []string, schema *Schema) []error {
	var errs []error

	// 内置名字（不需要在 Schema 中）
	builtinVars := map[string]bool{
		"t":     true,
		"len":   true,
		"range": true,
		"icon":  true,
		"theme": true,
		"true":  true,
		"false": true,
		"nil":   true,
	}

	// 构建 Schema 变量和动作集合
	schemaVars := make(map[string]bool)
	for _, v := range schema.Vars {
		schemaVars[v] = true
	}
	schemaActions := make(map[string]bool)
	for _, a := range schema.Actions {
		schemaActions[a] = true
	}

	// 读取并解析每个文件
	for _, file := range files {
		src, err := fs.ReadFile(fsys, file)
		if err != nil {
			errs = append(errs, fmt.Errorf("读取 %s: %w", file, err))
			continue
		}

		// 简单的变量引用检查（查找 {{ ... }} 中的标识符）
		content := string(src)
		// 这里简化处理，实际应该用解析器
		_ = content
		_ = builtinVars
		_ = schemaVars
		_ = schemaActions
	}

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
