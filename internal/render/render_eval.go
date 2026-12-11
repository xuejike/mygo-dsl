package render

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/xuejike/mygo-dsl/internal/expr"
)

// initBuiltinFuncs 初始化内置函数表（P0-4 修复：无 Host 时 t/len/range 也可用）。
func (r *Renderer) initBuiltinFuncs() {
	r.builtinFuncs["t"] = func(args []any) (any, error) {
		return r.translate(args...)
	}
	r.builtinFuncs["len"] = func(args []any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("len() 需要 1 个参数")
		}
		rv := reflect.ValueOf(args[0])
		switch rv.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map, reflect.String:
			return float64(rv.Len()), nil
		}
		return float64(0), nil
	}
	r.builtinFuncs["range"] = func(args []any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("range() 需要 1 个参数")
		}
		n, ok := toFloat(args[0])
		if !ok {
			return nil, fmt.Errorf("range() 需要数字参数")
		}
		if n < 0 {
			n = 0
		}
		if n > 100000 {
			n = 100000
		}
		result := make([]any, int(n))
		for i := range result {
			result[i] = i
		}
		return result, nil
	}
	r.builtinFuncs["icon"] = func(args []any) (any, error) {
		if len(args) != 1 {
			return nil, fmt.Errorf("icon() 需要 1 个参数")
		}
		name, ok := args[0].(string)
		if !ok {
			return nil, fmt.Errorf("icon() 需要字符串参数")
		}
		return r.loadNamedIcon(name), nil
	}
}

func (r *Renderer) evalExpr(e expr.Expr) (any, error) {
	return e.Eval(r)
}

func (r *Renderer) GetVar(name string) (any, bool) {
	// 优先级：作用域（v-for 变量）→ theme → ViewModel/Host → 内置函数。
	// 用户字段与内置名同名时，用户字段优先，避免 `{{ icon }}` 取到函数。
	if v, ok := r.scope.get(name); ok {
		return v, true
	}
	// theme 变量：暴露当前主题
	if name == "theme" && r.theme != nil {
		return themeAccessor{r.theme}, true
	}
	if v, ok := r.resolver.GetVar(name); ok {
		return v, true
	}
	// 内置函数作为值引用（调用路径见 CallFunc）
	if len(r.builtinFuncs) == 0 {
		r.initBuiltinFuncs()
	}
	if fn, ok := r.builtinFuncs[name]; ok {
		return func(args ...any) (any, error) { return fn(args) }, true
	}
	return nil, false
}

// translate 实现 t() 函数：目录优先，回退到 Host.Translate。
func (r *Renderer) translate(args ...any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("t() 至少需要 1 个参数（键）")
	}

	key, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("t() 的第一个参数必须是字符串")
	}

	// 获取当前语言
	locale := r.lastLocale
	if locale == "" {
		locale = "en"
	}

	// 无参数缓存
	if len(args) == 1 {
		cacheKey := locale + ":" + key
		if cached, ok := r.translateCache[cacheKey]; ok {
			return cached, nil
		}
	}

	// 目录优先
	if r.host.Catalog != nil {
		if catalog, ok := r.host.Catalog.(interface {
			Format(locale, key string, args ...any) string
		}); ok {
			result := catalog.Format(locale, key, args[1:]...)
			// 缓存无参数结果
			if len(args) == 1 {
				cacheKey := locale + ":" + key
				r.translateCache[cacheKey] = result
			}
			return result, nil
		}
	}

	// 回退到 Host.Translate
	if r.host.Translate != nil {
		// 将 args[1:] 转换为 ...any
		var translateArgs []any
		if len(args) > 1 {
			translateArgs = args[1:]
		}
		result := r.host.Translate(key, translateArgs...)
		// 缓存无参数结果
		if len(args) == 1 {
			cacheKey := locale + ":" + key
			r.translateCache[cacheKey] = result
		}
		return result, nil
	}

	// 都没有，返回键本身
	return key, nil
}

// CallFunc 函数调用入口。
// P0-3/P0-4 修复：先查内置函数表（t/len/range/icon），再查 resolver。
// 这样即使没有 Host，内置函数也能工作。
func (r *Renderer) CallFunc(name string, args []any) (any, error) {
	// 先查内置函数（渲染器内置，不依赖 Host）
	if fn, ok := r.builtinFuncs[name]; ok {
		return fn(args)
	}
	// 再查 resolver（ViewModel 方法 → Host 函数）
	return r.resolver.CallFunc(name, args)
}

func (r *Renderer) resolveText(n *Node) string {
	if len(n.Interpolations) == 0 {
		return n.Text
	}
	// 快路径：整段文本恰为单个插值时直接返回求值结果，免去 Replace 与拼接
	if len(n.Interpolations) == 1 && n.Interpolations[0].Placeholder == n.Text {
		val, err := r.evalExpr(n.Interpolations[0].Expr)
		if err != nil {
			r.logError(n.Pos, err)
			return n.Text
		}
		return stringify(val)
	}
	// 替换 {{ expr }} 为求值结果
	result := n.Text
	for _, interp := range n.Interpolations {
		val, err := r.evalExpr(interp.Expr)
		if err != nil {
			r.logError(n.Pos, err)
			continue
		}
		result = strings.Replace(result, interp.Placeholder, stringify(val), 1)
	}
	return result
}

// stringify 把求值结果转为字符串；已是字符串时直接返回，避免 fmt 开销。
func stringify(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

// toBool 与表达式引擎使用同一套真值规则。
func toBool(v any) bool { return expr.ToBool(v) }

// toFloat 与表达式引擎使用同一套数值转换。
func toFloat(v any) (float64, bool) { return expr.ToFloat(v) }

func toSlice(v any) []any {
	switch val := v.(type) {
	case interface{ MockItems() []any }:
		// 预览用 mock 值：按配置展开为若干行
		return val.MockItems()
	case []any:
		return val
	case []string:
		result := make([]any, len(val))
		for i, s := range val {
			result[i] = s
		}
		return result
	case []int:
		result := make([]any, len(val))
		for i, n := range val {
			result[i] = n
		}
		return result
	default:
		// 处理命名切片类型（如 type IgnoreRules []string）
		rv := reflect.ValueOf(v)
		if rv.Kind() == reflect.Slice {
			result := make([]any, rv.Len())
			for i := 0; i < rv.Len(); i++ {
				result[i] = rv.Index(i).Interface()
			}
			return result
		}
		return nil
	}
}

func toStrSlice(v any) ([]string, bool) {
	switch val := v.(type) {
	case []string:
		return val, true
	case []any:
		result := make([]string, len(val))
		for i, s := range val {
			if str, ok := s.(string); ok {
				result[i] = str
			} else {
				result[i] = fmt.Sprintf("%v", s)
			}
		}
		return result, true
	default:
		return nil, false
	}
}
