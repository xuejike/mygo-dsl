package dsl

import (
	"testing"
	"testing/fstest"
)

func TestLoadLocales(t *testing.T) {
	// 创建测试文件系统
	fsys := fstest.MapFS{
		"locales/en.json": &fstest.MapFile{
			Data: []byte(`{
				"@@locale": "en",
				"greeting": "Hello",
				"farewell": "Goodbye",
				"welcome": "Welcome, {name}!",
				"@welcome": {
					"placeholders": {
						"name": {"type": "string"}
					}
				}
			}`),
		},
		"locales/zh-Hans.json": &fstest.MapFile{
			Data: []byte(`{
				"@@locale": "zh-Hans",
				"greeting": "你好",
				"farewell": "再见",
				"welcome": "欢迎，{name}！"
			}`),
		},
	}

	// 加载消息目录
	catalog, err := LoadLocales(fsys, "locales", "en")
	if err != nil {
		t.Fatalf("LoadLocales failed: %v", err)
	}

	// 验证源语言
	if catalog.Source() != "en" {
		t.Errorf("Source() = %q, want %q", catalog.Source(), "en")
	}

	// 验证支持的语言
	locales := catalog.GetLocales()
	if len(locales) != 2 {
		t.Errorf("GetLocales() returned %d locales, want 2", len(locales))
	}

	// 验证英语消息
	msg := catalog.GetMessage("en", "greeting")
	if msg == nil || msg.Value != "Hello" {
		t.Errorf("GetMessage(en, greeting) = %v, want 'Hello'", msg)
	}

	// 验证中文消息
	msg = catalog.GetMessage("zh-Hans", "greeting")
	if msg == nil || msg.Value != "你好" {
		t.Errorf("GetMessage(zh-Hans, greeting) = %v, want '你好'", msg)
	}

	// 验证占位符
	msg = catalog.GetMessage("en", "welcome")
	if msg == nil || len(msg.Placeholders) != 1 {
		t.Errorf("GetMessage(en, welcome) placeholders = %d, want 1", len(msg.Placeholders))
	} else if msg.Placeholders[0].Name != "name" {
		t.Errorf("Placeholder name = %q, want %q", msg.Placeholders[0].Name, "name")
	}
}

func TestCatalogFormat(t *testing.T) {
	catalog := NewCatalog("en")
	catalog.SetMessage("en", "greeting", "Hello", nil)
	catalog.SetMessage("en", "welcome", "Welcome, {0}!", nil)
	catalog.SetMessage("en", "items", "You have {0} items", nil)

	tests := []struct {
		locale string
		key    string
		args   []any
		want   string
	}{
		{"en", "greeting", nil, "Hello"},
		{"en", "welcome", []any{"Alice"}, "Welcome, Alice!"},
		{"en", "items", []any{5}, "You have 5 items"},
		{"zh-Hans", "greeting", nil, "Hello"},     // 不存在的语言回退到源语言
		{"en", "nonexistent", nil, "nonexistent"}, // 不存在的键返回键本身
	}

	for _, tt := range tests {
		got := catalog.Format(tt.locale, tt.key, tt.args...)
		if got != tt.want {
			t.Errorf("Format(%q, %q, %v) = %q, want %q",
				tt.locale, tt.key, tt.args, got, tt.want)
		}
	}
}

func TestWithLocales(t *testing.T) {
	fsys := fstest.MapFS{
		"test.mgv": &fstest.MapFile{
			Data: []byte(`<template name="main">
  <text>{{ t('greeting') }}</text>
</template>`),
		},
		"locales/en.json": &fstest.MapFile{
			Data: []byte(`{
				"greeting": "Hello"
			}`),
		},
	}

	doc, err := Load(fsys, []string{"test.mgv"}, WithLocales("locales", "en"), WithLenient())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	catalog := doc.Catalog()
	if catalog == nil {
		t.Fatal("Catalog() returned nil")
	}

	if catalog.Source() != "en" {
		t.Errorf("Catalog().Source() = %q, want %q", catalog.Source(), "en")
	}

	msg := catalog.GetMessage("en", "greeting")
	if msg == nil || msg.Value != "Hello" {
		t.Errorf("GetMessage(en, greeting) = %v, want 'Hello'", msg)
	}
}

func TestWithCatalog(t *testing.T) {
	fsys := fstest.MapFS{
		"test.mgv": &fstest.MapFile{
			Data: []byte(`<template name="main">
  <text>{{ t('greeting') }}</text>
</template>`),
		},
	}

	catalog := NewCatalog("en")
	catalog.SetMessage("en", "greeting", "Custom Hello", nil)

	doc, err := Load(fsys, []string{"test.mgv"}, WithCatalog(catalog), WithLenient())
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if doc.Catalog() != catalog {
		t.Error("Catalog() should return the custom catalog")
	}
}

func TestLoadLocalesInvalidFilename(t *testing.T) {
	fsys := fstest.MapFS{
		"locales/invalid.json": &fstest.MapFile{
			Data: []byte(`{"greeting": "Hello"}`),
		},
	}

	_, err := LoadLocales(fsys, "locales", "en")
	if err == nil {
		t.Error("LoadLocales should fail for invalid BCP 47 tag")
	}
}

func TestLoadLocalesLocaleMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"locales/en.json": &fstest.MapFile{
			Data: []byte(`{
				"@@locale": "zh-Hans",
				"greeting": "Hello"
			}`),
		},
	}

	_, err := LoadLocales(fsys, "locales", "en")
	if err == nil {
		t.Error("LoadLocales should fail when @@locale mismatches filename")
	}
}

func TestCatalogFallback(t *testing.T) {
	catalog := NewCatalog("en")
	catalog.SetMessage("en", "greeting", "Hello", nil)
	catalog.SetMessage("en", "only-en", "Only in English", nil)
	catalog.SetMessage("zh-Hans", "greeting", "你好", nil)

	// 中文有 greeting
	msg := catalog.GetMessage("zh-Hans", "greeting")
	if msg == nil || msg.Value != "你好" {
		t.Errorf("GetMessage(zh-Hans, greeting) = %v, want '你好'", msg)
	}

	// 中文没有 only-en，应该回退到英语
	msg = catalog.GetMessage("zh-Hans", "only-en")
	if msg != nil {
		t.Errorf("GetMessage(zh-Hans, only-en) should be nil, got %v", msg)
	}

	// Format 应该回退到源语言
	result := catalog.Format("zh-Hans", "only-en")
	if result != "Only in English" {
		t.Errorf("Format(zh-Hans, only-en) = %q, want 'Only in English'", result)
	}
}

// --- HasLocale ---

func TestHasLocale(t *testing.T) {
	catalog := NewCatalog("en")
	catalog.SetMessage("en", "hello", "Hello", nil)
	catalog.SetMessage("zh-Hans", "hello", "你好", nil)

	tests := []struct {
		locale string
		want   bool
	}{
		{"en", true},
		{"zh-Hans", true},
		{"fr", false},
		{"", false},
	}

	for _, tt := range tests {
		got := catalog.HasLocale(tt.locale)
		if got != tt.want {
			t.Errorf("HasLocale(%q) = %v, 期望 %v", tt.locale, got, tt.want)
		}
	}
}

func TestHasLocaleNilCatalog(t *testing.T) {
	var catalog *Catalog
	if catalog.HasLocale("en") {
		t.Error("nil Catalog.HasLocale 应返回 false")
	}
}

// --- toNumber ---

func TestToNumber(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		want   float64
		wantOk bool
	}{
		// int 系列
		{"int", int(42), 42, true},
		{"int 负数", int(-10), -10, true},
		{"int8", int8(8), 8, true},
		{"int16", int16(16), 16, true},
		{"int32", int32(32), 32, true},
		{"int64", int64(64), 64, true},

		// uint 系列
		{"uint", uint(5), 5, true},
		{"uint8", uint8(8), 8, true},
		{"uint16", uint16(16), 16, true},
		{"uint32", uint32(32), 32, true},
		{"uint64", uint64(64), 64, true},

		// 浮点
		{"float32", float32(3.14), float64(float32(3.14)), true},
		{"float64", float64(3.14), 3.14, true},

		// 不支持的类型
		{"string", "42", 0, false},
		{"nil", nil, 0, false},
		{"bool", true, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := toNumber(tt.input)
			if ok != tt.wantOk {
				t.Errorf("toNumber(%v) ok = %v, 期望 %v", tt.input, ok, tt.wantOk)
				return
			}
			if ok && got != tt.want {
				t.Errorf("toNumber(%v) = %f, 期望 %f", tt.input, got, tt.want)
			}
		})
	}
}

// --- formatArg ---

func TestFormatArg(t *testing.T) {
	tests := []struct {
		name  string
		input any
		want  string
	}{
		{"string", "hello", "hello"},
		{"int", 42, "42"},
		{"float64", 3.14, "3.14"},
		{"bool true", true, "true"},
		{"bool false", false, "false"},
		{"nil", nil, "<nil>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatArg(tt.input)
			if got != tt.want {
				t.Errorf("formatArg(%v) = %q, 期望 %q", tt.input, got, tt.want)
			}
		})
	}
}
