// Package strutil 提供字符串处理工具函数。
// A6 修复：收敛重复实现的工具函数。
package strutil

import (
	"strings"
	"unicode"
)

// ToKebabCase 将 PascalCase/camelCase 转换为 kebab-case。
// P2 修复：正确处理缩写词（如 URL → url，而非 u-r-l）。
// 例如："FontSize" -> "font-size"，"backgroundColor" -> "background-color"，
// "URLParser" -> "url-parser"，"XMLHttpRequest" -> "xml-http-request"
func ToKebabCase(s string) string {
	var result strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsUpper(r) {
			// 判断是否需要插入分隔符
			needSep := false
			if i > 0 {
				prev := runes[i-1]
				if unicode.IsLower(prev) {
					// 小写→大写：插入分隔符（如 fontSize → font-size）
					needSep = true
				} else if unicode.IsDigit(prev) {
					// 数字→大写：插入分隔符（如 Item2Value → item2-value）
					needSep = true
				} else if unicode.IsUpper(prev) && i+1 < len(runes) && unicode.IsLower(runes[i+1]) {
					// 大写→大写→小写：在第二个大写前插入分隔符（如 URLParser → url-parser）
					needSep = true
				}
			}
			if needSep {
				result.WriteByte('-')
			}
			result.WriteRune(unicode.ToLower(r))
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// KebabToPascal 将 kebab-case 转换为 PascalCase。
// 例如："font-size" -> "FontSize"
func KebabToPascal(s string) string {
	var result strings.Builder
	upper := true
	for _, r := range s {
		if r == '-' {
			upper = true
			continue
		}
		if upper {
			result.WriteRune(unicode.ToUpper(r))
			upper = false
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// UpperFirst 把首个字符转为大写（按 rune 处理，空串原样返回）。
func UpperFirst(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
