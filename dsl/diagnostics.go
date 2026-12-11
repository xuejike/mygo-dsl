package dsl

import (
	"fmt"
	"strings"

	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/schema"
)

// knownLibs 是保留命名空间对应的扩展库导入路径（错误提示用）。
var knownLibs = map[string]string{
	"onevra": "github.com/xuejike/mygo-dsl-onevra",
}

// excludedComponents 是核心库明确不提供的组件（mygo 有但不适合 DSL 声明式）
var excludedComponents = map[string]string{
	"native-view": "需要 Go 平台对象，不由 DSL 提供",
	"web-view":    "需要 Go 平台对象，不由 DSL 提供",
	"video":       "需要 Go 平台对象，不由 DSL 提供",
	"themed":      "主题相关组件由扩展库提供",
	"overlay":     "浮层组件请使用 popover 或 modal",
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
