package assets

import (
	"testing"
	"testing/fstest"
)

// TestNew 测试 New 函数
func TestNew(t *testing.T) {
	fsys := fstest.MapFS{}
	m := New(fsys)
	if m == nil {
		t.Fatal("New 返回 nil")
	}
	if m.cache == nil {
		t.Error("cache 未初始化")
	}
	if m.svgs == nil {
		t.Error("svgs 未初始化")
	}
}

// TestLoadImage 测试 LoadImage 函数
func TestLoadImage(t *testing.T) {
	fsys := fstest.MapFS{
		"test.png": &fstest.MapFile{Data: []byte("png data")},
	}
	m := New(fsys)

	data, err := m.LoadImage("test.png")
	if err != nil {
		t.Errorf("LoadImage 返回错误: %v", err)
	}
	if string(data) != "png data" {
		t.Errorf("LoadImage = %q, 期望 'png data'", string(data))
	}

	// 测试缓存
	data2, err := m.LoadImage("test.png")
	if err != nil {
		t.Errorf("第二次 LoadImage 返回错误: %v", err)
	}
	if string(data2) != "png data" {
		t.Errorf("缓存的 LoadImage = %q, 期望 'png data'", string(data2))
	}
}

// TestAllSVGs 测试 AllSVGs 函数
func TestAllSVGs(t *testing.T) {
	fsys := fstest.MapFS{
		"icons/a.svg": &fstest.MapFile{Data: []byte("<svg>a</svg>")},
		"icons/b.svg": &fstest.MapFile{Data: []byte("<svg>b</svg>")},
		"other.txt":   &fstest.MapFile{Data: []byte("not svg")},
	}
	m := New(fsys)

	svgs := m.AllSVGs()
	if len(svgs) != 2 {
		t.Errorf("AllSVGs 返回 %d 个文件, 期望 2", len(svgs))
	}
	if string(svgs["icons/a.svg"]) != "<svg>a</svg>" {
		t.Errorf("a.svg 内容错误")
	}
	if string(svgs["icons/b.svg"]) != "<svg>b</svg>" {
		t.Errorf("b.svg 内容错误")
	}
}

// TestReferencedSVGs 测试 ReferencedSVGs 函数
func TestReferencedSVGs(t *testing.T) {
	fsys := fstest.MapFS{
		"icons/a.svg": &fstest.MapFile{Data: []byte("<svg>a</svg>")},
		"icons/b.svg": &fstest.MapFile{Data: []byte("<svg>b</svg>")},
		"icons/c.svg": &fstest.MapFile{Data: []byte("<svg>c</svg>")},
	}
	m := New(fsys)

	// Resolve 一些 SVG
	_, err := m.Resolve("./icons/a.svg", "test.mgv")
	if err != nil {
		t.Errorf("Resolve a.svg 返回错误: %v", err)
	}
	_, err = m.Resolve("./icons/b.svg", "test.mgv")
	if err != nil {
		t.Errorf("Resolve b.svg 返回错误: %v", err)
	}

	// ReferencedSVGs 应只返回 Resolve 过的
	svgs := m.ReferencedSVGs()
	if len(svgs) != 2 {
		t.Errorf("ReferencedSVGs 返回 %d 个文件, 期望 2", len(svgs))
	}
	if _, ok := svgs["icons/a.svg"]; !ok {
		t.Error("ReferencedSVGs 缺少 a.svg")
	}
	if _, ok := svgs["icons/b.svg"]; !ok {
		t.Error("ReferencedSVGs 缺少 b.svg")
	}
	if _, ok := svgs["icons/c.svg"]; ok {
		t.Error("ReferencedSVGs 不应包含 c.svg（未 Resolve）")
	}
}
