package dsl

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Catalog 是消息目录，存储多语言翻译。
type Catalog struct {
	mu       sync.RWMutex
	source   string                          // 源语言，默认 "en"
	locales  map[string]map[string]*Message  // locale -> key -> message
	fallback map[string]string               // 缺失键的回退（Host.Translate）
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
	
	return formatMessage(msg.Value, args)
}

// formatMessage 格式化消息文本（I1 修复：单次扫描替换避免二次替换）。
func formatMessage(text string, args []any) string {
	// 简单的占位符替换：{0}, {1}, ... 或 {name}
	result := text
	
	// 处理复数：{count, plural, =0 {No files} one {# file} other {# files}}
	// 这里简化实现，只处理基本的复数
	if strings.Contains(result, ", plural,") {
		// TODO: 完整的复数处理
	}
	
	// I1 修复：使用单次扫描替换，避免二次替换问题
	// 构建参数映射
	paramMap := make(map[string]string)
	for i, arg := range args {
		// 位置参数
		paramMap[fmt.Sprintf("%d", i)] = formatArg(arg)
	}
	
	// 单次扫描替换所有占位符
	var buf strings.Builder
	buf.Grow(len(text))
	i := 0
	for i < len(text) {
		if text[i] == '{' {
			// 查找匹配的 }
			j := strings.Index(text[i:], "}")
			if j > 0 {
				key := text[i+1 : i+j]
				// 检查是否有格式说明（如 {0,number}）
				if commaIdx := strings.Index(key, ","); commaIdx > 0 {
					key = key[:commaIdx]
				}
				if val, ok := paramMap[key]; ok {
					buf.WriteString(val)
					i += j + 1
					continue
				}
			}
		}
		buf.WriteByte(text[i])
		i++
	}
	
	return buf.String()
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
