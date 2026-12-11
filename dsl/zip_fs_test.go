package dsl

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"
)

// TestZipFSLoad 测试使用 zip.Reader 作为 fs.FS 加载模板。
func TestZipFSLoad(t *testing.T) {
	// 创建 zip 文件
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	// 添加模板文件
	fw, err := zw.Create("views/main.mgv")
	if err != nil {
		t.Fatal(err)
	}
	_, err = fw.Write([]byte(`<template name="main">
  <text>从 zip 加载</text>
</template>`))
	if err != nil {
		t.Fatal(err)
	}

	// 添加资源文件
	fw, err = zw.Create("assets/icon.svg")
	if err != nil {
		t.Fatal(err)
	}
	_, err = fw.Write([]byte(`<svg></svg>`))
	if err != nil {
		t.Fatal(err)
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	// 创建 zip.Reader
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}

	// 使用 zip.Reader 作为 fs.FS 加载
	doc, err := Load(zr, []string{"views/main.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 验证视图存在
	views := doc.Views()
	if len(views) != 1 || views[0] != "main" {
		t.Errorf("期望视图 'main'，得到: %v", views)
	}
}

// TestZipFSPathTraversal 测试 zip 加载时的路径越界攻击防护。
func TestZipFSPathTraversal(t *testing.T) {
	// 创建包含路径越界文件的 zip
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	// 尝试添加路径越界文件（zip 格式允许这种文件名）
	fw, err := zw.Create("../../../etc/passwd")
	if err != nil {
		// 某些系统可能不允许这种文件名
		t.Skip("无法创建路径越界文件")
	}
	_, err = fw.Write([]byte(`fake passwd`))
	if err != nil {
		t.Fatal(err)
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	// 创建 zip.Reader
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}

	// 1) zip.Reader 的 Open 方法应该拒绝路径越界
	_, err = zr.Open("../../../etc/passwd")
	if err == nil {
		t.Error("期望 zip.Reader 拒绝路径越界访问")
	}
	if err != nil && !strings.Contains(err.Error(), "invalid") && !strings.Contains(err.Error(), "traversal") {
		// 错误信息可能因实现而异，只要拒绝了就行
		t.Logf("拒绝访问的错误: %v", err)
	}

	// 2) Load 的 files 参数含路径越界时应报错
	_, err = Load(zr, []string{"../../../etc/passwd"}, WithLenient())
	if err == nil {
		t.Error("期望 Load 拒绝 files 参数中的路径越界")
	}
}

// TestZipFSWithAssets 测试 zip 内模板引用的 SVG/PNG 资源能正常加载。
func TestZipFSWithAssets(t *testing.T) {
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	// 添加模板文件，引用同目录下的 SVG 资源
	fw, err := zw.Create("views/main.mgv")
	if err != nil {
		t.Fatal(err)
	}
	_, err = fw.Write([]byte(`<template name="main">
  <icon src="./search.svg"></icon>
  <image src="../images/logo.png"></image>
</template>`))
	if err != nil {
		t.Fatal(err)
	}

	// 添加 SVG 资源
	fw, err = zw.Create("views/search.svg")
	if err != nil {
		t.Fatal(err)
	}
	_, err = fw.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="11" cy="11" r="8"/></svg>`))
	if err != nil {
		t.Fatal(err)
	}

	// 添加 PNG 资源
	fw, err = zw.Create("images/logo.png")
	if err != nil {
		t.Fatal(err)
	}
	_, err = fw.Write([]byte{0x89, 0x50, 0x4E, 0x47}) // PNG 文件头
	if err != nil {
		t.Fatal(err)
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}

	// 加载应该成功，模板引用的 SVG 与 PNG 都能从 zip 中找到
	doc, err := Load(zr, []string{"views/main.mgv"}, WithLenient())
	if err != nil {
		t.Fatalf("加载含静态资源引用的模板失败: %v", err)
	}

	views := doc.Views()
	if len(views) != 1 || views[0] != "main" {
		t.Errorf("期望视图 'main'，得到: %v", views)
	}
}

// TestZipFSAssetPathTraversal 测试 zip 内模板的资源路径越界防护。
func TestZipFSAssetPathTraversal(t *testing.T) {
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	// 模板引用越界资源路径
	fw, err := zw.Create("views/main.mgv")
	if err != nil {
		t.Fatal(err)
	}
	_, err = fw.Write([]byte(`<template name="main">
  <icon src="../../etc/passwd.svg"></icon>
</template>`))
	if err != nil {
		t.Fatal(err)
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}

	// 资源路径越界应该报错
	_, err = Load(zr, []string{"views/main.mgv"}, WithLenient())
	if err == nil {
		t.Error("期望 Load 拒绝资源路径越界")
	}
}

// TestZipFSMultipleViews 测试从 zip 加载多个视图。
func TestZipFSMultipleViews(t *testing.T) {
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	// 添加多个模板文件
	views := map[string]string{
		"views/home.mgv":    `<template name="home"><text>首页</text></template>`,
		"views/about.mgv":   `<template name="about"><text>关于</text></template>`,
		"views/contact.mgv": `<template name="contact"><text>联系</text></template>`,
	}

	for path, content := range views {
		fw, err := zw.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}

	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}

	// 加载所有视图
	files := []string{"views/home.mgv", "views/about.mgv", "views/contact.mgv"}
	doc, err := Load(zr, files, WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	// 验证所有视图都存在
	docViews := doc.Views()
	if len(docViews) != 3 {
		t.Errorf("期望 3 个视图，得到 %d: %v", len(docViews), docViews)
	}

	expectedViews := map[string]bool{"home": true, "about": true, "contact": true}
	for _, v := range docViews {
		if !expectedViews[v] {
			t.Errorf("意外的视图: %s", v)
		}
	}
}
