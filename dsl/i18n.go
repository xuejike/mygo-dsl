package dsl

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Catalog 是消息目录，存储多语言翻译。
type Catalog struct {
	mu       sync.RWMutex
	source   string                         // 源语言，默认 "en"
	locales  map[string]map[string]*Message // locale -> key -> message
	fallback map[string]string              // 缺失键的回退（Host.Translate）
}

// Message 是一条翻译消息。
type Message struct {
	Key          string            // 消息键
	Value        string            // 消息文本（ICU MessageFormat）
	Placeholders []Placeholder     // 占位符声明
	Metadata     map[string]string // 额外元数据
}

// Placeholder 是消息的占位符。
type Placeholder struct {
	Name string // 占位符名字
	Type string // 类型：string, number, date, time, plural, select
}

// NewCatalog 创建空的消息目录。
func NewCatalog(source string) *Catalog {
	if source == "" {
		source = "en"
	}
	return &Catalog{
		source:  source,
		locales: make(map[string]map[string]*Message),
	}
}

// Source 返回源语言。
func (c *Catalog) Source() string {
	if c == nil {
		return "en"
	}
	return c.source
}

// SetMessage 设置一条消息。
func (c *Catalog) SetMessage(locale, key, value string, placeholders []Placeholder) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.locales[locale] == nil {
		c.locales[locale] = make(map[string]*Message)
	}
	c.locales[locale][key] = &Message{
		Key:          key,
		Value:        value,
		Placeholders: placeholders,
	}
}

// GetMessage 获取指定语言的消息。
func (c *Catalog) GetMessage(locale, key string) *Message {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if msgs, ok := c.locales[locale]; ok {
		if msg, ok := msgs[key]; ok {
			return msg
		}
	}
	return nil
}

// GetLocales 返回所有支持的语言。
func (c *Catalog) GetLocales() []string {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	locales := make([]string, 0, len(c.locales))
	for locale := range c.locales {
		locales = append(locales, locale)
	}
	sort.Strings(locales)
	return locales
}

// HasLocale 检查是否支持指定语言。
func (c *Catalog) HasLocale(locale string) bool {
	if c == nil {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.locales[locale]
	return ok
}

// LoadLocales 从文件系统加载消息目录。
// dir 是子目录路径，source 是源语言。
// I2 修复：区分目录不存在和权限错误；放宽 BCP47 标签。
func LoadLocales(fsys fs.FS, dir, source string) (*Catalog, error) {
	catalog := NewCatalog(source)

	// 读取目录
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		// I2 修复：区分目录不存在和权限错误
		if errors.Is(err, fs.ErrNotExist) {
			// 目录不存在不报错，返回空目录
			return catalog, nil
		}
		// 其他错误（如权限错误）返回错误
		return nil, fmt.Errorf("读取目录 %q 失败: %w", dir, err)
	}

	// BCP 47 语言标签正则 - I2 修复：放宽限制，支持小写 region
	bcp47Re := regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z]{3})?(-[A-Za-z]{2})?(-[a-zA-Z0-9]+)*$`)

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".json") {
			continue
		}
		locale := strings.TrimSuffix(name, ".json")
		if !bcp47Re.MatchString(locale) {
			return nil, fmt.Errorf("文件名 %q 不是规范的 BCP 47 语言标签", name)
		}

		// 读取并解析 JSON - 使用正斜杠以兼容 fs.FS
		path := dir + "/" + name
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return nil, fmt.Errorf("读取 %s: %w", path, err)
		}

		var arb map[string]any
		if err := json.Unmarshal(data, &arb); err != nil {
			return nil, fmt.Errorf("解析 %s: %w", path, err)
		}

		// 解析 ARB 格式
		if err := parseARB(catalog, locale, arb); err != nil {
			return nil, fmt.Errorf("解析 %s: %w", path, err)
		}
	}

	return catalog, nil
}

// parseARB 解析 ARB (Application Resource Bundle) 格式。
func parseARB(catalog *Catalog, locale string, arb map[string]any) error {
	// 提取 @@locale 字段（可选）
	if loc, ok := arb["@@locale"]; ok {
		if locStr, ok := loc.(string); ok && locStr != locale {
			return fmt.Errorf("@@locale %q 与文件名 %q 不符", locStr, locale)
		}
	}

	// 提取消息
	for key, value := range arb {
		if strings.HasPrefix(key, "@@") {
			continue // 跳过元数据
		}
		if strings.HasPrefix(key, "@") {
			continue // 跳过消息元数据（稍后处理）
		}

		msgValue, ok := value.(string)
		if !ok {
			continue
		}

		// 查找对应的元数据
		var placeholders []Placeholder
		if meta, ok := arb["@"+key]; ok {
			if metaMap, ok := meta.(map[string]any); ok {
				if phs, ok := metaMap["placeholders"]; ok {
					if phsMap, ok := phs.(map[string]any); ok {
						for name, ph := range phsMap {
							phType := "string"
							if phMap, ok := ph.(map[string]any); ok {
								if t, ok := phMap["type"]; ok {
									if ts, ok := t.(string); ok {
										phType = ts
									}
								}
							}
							placeholders = append(placeholders, Placeholder{
								Name: name,
								Type: phType,
							})
						}
					}
				}
			}
		}

		catalog.SetMessage(locale, key, msgValue, placeholders)
	}

	return nil
}

// Format 格式化消息。
// 简单的 ICU MessageFormat 实现，支持占位符替换和复数。
func (c *Catalog) Format(locale, key string, args ...any) string {
	if c == nil {
		return key
	}

	msg := c.GetMessage(locale, key)
	if msg == nil {
		// 尝试源语言
		if locale != c.source {
			msg = c.GetMessage(c.source, key)
		}
		if msg == nil {
			// 键不存在，返回键本身
			return key
		}
	}

	return formatMessage(locale, msg.Value, args, msg.Placeholders)
}

// formatMessage 格式化消息文本。
// 支持：位置占位符 {0}、按 Placeholders 声明名引用 {name}、带格式说明 {0,number}，
// 以及 ICU 子集 {n, plural, =0 {..} one {..} other {..}}（# 代表数值）与 {k, select, a {..} other {..}}。
// 采用单次扫描，替换结果不会被再次解析。
func formatMessage(locale, text string, args []any, placeholders []Placeholder) string {
	names := make(map[string]int, len(placeholders))
	for i, ph := range placeholders {
		names[ph.Name] = i
	}
	lookup := func(key string) (any, bool) {
		key = strings.TrimSpace(key)
		if i, err := strconv.Atoi(key); err == nil {
			if i >= 0 && i < len(args) {
				return args[i], true
			}
			return nil, false
		}
		if i, ok := names[key]; ok && i < len(args) {
			return args[i], true
		}
		return nil, false
	}
	return formatSegment(locale, text, lookup, nil)
}

// formatSegment 扫描文本并展开占位符。hash 非 nil 时 # 被替换为该值（plural 分支内使用）。
func formatSegment(locale, text string, lookup func(string) (any, bool), hash *string) string {
	var buf strings.Builder
	buf.Grow(len(text))
	for i := 0; i < len(text); i++ {
		ch := text[i]
		if ch == '#' && hash != nil {
			buf.WriteString(*hash)
			continue
		}
		if ch != '{' {
			buf.WriteByte(ch)
			continue
		}
		end := matchBrace(text, i)
		if end < 0 {
			buf.WriteString(text[i:])
			break
		}
		buf.WriteString(expandPlaceholder(locale, text[i+1:end], text[i:end+1], lookup))
		i = end
	}
	return buf.String()
}

// matchBrace 返回与 text[open] 处 { 匹配的 } 位置，未闭合返回 -1。
func matchBrace(text string, open int) int {
	depth := 0
	for i := open; i < len(text); i++ {
		switch text[i] {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// expandPlaceholder 展开一个 {…} 占位符；无法识别时原样返回 raw。
func expandPlaceholder(locale, inner, raw string, lookup func(string) (any, bool)) string {
	parts := strings.SplitN(inner, ",", 3)
	val, ok := lookup(parts[0])
	if !ok {
		return raw
	}
	if len(parts) == 1 {
		return formatArg(val)
	}
	kind := strings.TrimSpace(parts[1])
	switch kind {
	case "plural", "select":
		if len(parts) < 3 {
			return raw
		}
		options := parseOptions(parts[2])
		if kind == "plural" {
			n, ok := toNumber(val)
			if !ok {
				return raw
			}
			hash := formatArg(val)
			branch, found := options["="+strconv.FormatFloat(n, 'f', -1, 64)]
			if !found {
				branch, found = options[pluralCategory(locale, n)]
			}
			if !found {
				branch, found = options["other"]
			}
			if !found {
				return raw
			}
			return formatSegment(locale, branch, lookup, &hash)
		}
		branch, found := options[formatArg(val)]
		if !found {
			branch, found = options["other"]
		}
		if !found {
			return raw
		}
		return formatSegment(locale, branch, lookup, nil)
	default:
		// number/date/time 等格式说明：按普通值输出
		return formatArg(val)
	}
}

// parseOptions 解析 "=0 {none} one {# file} other {# files}" 为 选择器 -> 分支文本。
func parseOptions(s string) map[string]string {
	opts := map[string]string{}
	i := 0
	for i < len(s) {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		start := i
		for i < len(s) && s[i] != '{' && s[i] != ' ' && s[i] != '\t' {
			i++
		}
		sel := s[start:i]
		for i < len(s) && s[i] != '{' {
			i++
		}
		if sel == "" || i >= len(s) {
			break
		}
		end := matchBrace(s, i)
		if end < 0 {
			break
		}
		opts[sel] = s[i+1 : end]
		i = end + 1
	}
	return opts
}

// pluralCategory 返回复数类别。无复数形态的语言（中日韩越泰印尼）恒为 other；
// 法语 0 与 1 都是 one；其余按英语规则（仅 1 为 one）。
func pluralCategory(locale string, n float64) string {
	lang := strings.ToLower(locale)
	if i := strings.IndexAny(lang, "-_"); i > 0 {
		lang = lang[:i]
	}
	switch lang {
	case "zh", "ja", "ko", "vi", "th", "id":
		return "other"
	case "fr":
		if n == 0 || n == 1 {
			return "one"
		}
		return "other"
	}
	if n == 1 {
		return "one"
	}
	return "other"
}

// toNumber 把常见数值类型转为 float64。
func toNumber(v any) (float64, bool) {
	switch x := v.(type) {
	case int:
		return float64(x), true
	case int8:
		return float64(x), true
	case int16:
		return float64(x), true
	case int32:
		return float64(x), true
	case int64:
		return float64(x), true
	case uint:
		return float64(x), true
	case uint8:
		return float64(x), true
	case uint16:
		return float64(x), true
	case uint32:
		return float64(x), true
	case uint64:
		return float64(x), true
	case float32:
		return float64(x), true
	case float64:
		return x, true
	}
	return 0, false
}

// formatArg 格式化参数值。
func formatArg(arg any) string {
	switch v := arg.(type) {
	case string:
		return v
	case int:
		return fmt.Sprintf("%d", v)
	case int64:
		return fmt.Sprintf("%d", v)
	case float64:
		return fmt.Sprintf("%g", v)
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}
