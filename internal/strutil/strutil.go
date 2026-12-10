// Package strutil 提供字符串处理工具函数。
// A6 修复：收敛重复实现的工具函数。
package strutil

import (
	"strings"
	"unicode"
)

// ToKebabCase 将 PascalCase/camelCase 转换为 kebab-case。
// 例如："FontSize" -> "font-size"，"backgroundColor" -> "background-color"
func ToKebabCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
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
