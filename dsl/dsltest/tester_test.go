package dsltest_test

import (
	"testing"
	"time"

	"github.com/xuejike/mygo-dsl/dsl"
	"github.com/xuejike/mygo-dsl/dsl/dsltest"
)

// TestTesterBasic 测试基础功能
func TestTesterBasic(t *testing.T) {
	type VM struct {
		Greeting string
	}

	ts := dsltest.New(t, `
		<template name="main">
			<text>{{ greeting }}</text>
		</template>
	`).ViewModel(&VM{Greeting: "Hello"}).Build()

	ts.Frame().HasText("Hello")
}

// TestTesterMultipleTexts 测试多个文本
func TestTesterMultipleTexts(t *testing.T) {
	type VM struct {
		Name string
		Age  int
	}

	ts := dsltest.New(t, `
		<template name="main">
			<column>
				<text>{{ name }}</text>
				<text>{{ age }}</text>
			</column>
		</template>
	`).ViewModel(&VM{Name: "Alice", Age: 30}).Build()

	ts.Frame().
		HasText("Alice").
		HasText("30")
}

// TestTesterFind 测试组件查找
func TestTesterFind(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text id="title">Hello</text>
			<button id="btn">Click</button>
		</template>
	`).Lenient().Build()

	ts.Frame()

	// 查找组件
	h, ok := ts.Find("title")
	if !ok {
		t.Fatal("未找到 title 组件")
	}
	if h.Tag() != "text" {
		t.Errorf("Tag() = %q, 期望 'text'", h.Tag())
	}

	// MustFind
	btn := ts.MustFind("btn")
	if btn.Tag() != "button" {
		t.Errorf("Tag() = %q, 期望 'button'", btn.Tag())
	}
}

// TestTesterNotHasText 测试文本不存在
func TestTesterNotHasText(t *testing.T) {
	type VM struct {
		Name string
	}

	ts := dsltest.New(t, `
		<template name="main">
			<text>{{ name }}</text>
		</template>
	`).ViewModel(&VM{Name: "Alice"}).Build()

	ts.Frame().
		HasText("Alice").
		NotHasText("Bob")
}

// TestTesterMultiView 测试多视图
func TestTesterMultiView(t *testing.T) {
	type VMA struct{ Name string }
	type VMB struct{ Name string }

	files := map[string]string{
		"test.mgv": `
			<template name="viewA">
				<text>{{ name }}</text>
			</template>
			<template name="viewB">
				<text>{{ name }}</text>
			</template>
		`,
	}

	// 测试 viewA
	tsA := dsltest.NewMulti(t, files).
		View("viewA").
		ViewModelFor("viewA", &VMA{Name: "FromA"}).
		ViewModelFor("viewB", &VMB{Name: "FromB"}).
		Build()

	tsA.Frame().HasText("FromA").NotHasText("FromB")

	// 测试 viewB
	tsB := dsltest.NewMulti(t, files).
		View("viewB").
		ViewModelFor("viewA", &VMA{Name: "FromA"}).
		ViewModelFor("viewB", &VMB{Name: "FromB"}).
		Build()

	tsB.Frame().HasText("FromB").NotHasText("FromA")
}

// TestTesterSize 测试窗口尺寸
func TestTesterSize(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Size(800, 600).Lenient().Build()

	ts.Frame().HasText("Hello")
}

// TestLoadError 测试加载错误
func TestLoadError(t *testing.T) {
	// 测试重名视图错误
	err := dsltest.LoadError(t, `
		<template name="main">
			<text>A</text>
		</template>
		<template name="main">
			<text>B</text>
		</template>
	`)

	if err == nil {
		t.Error("期望错误但没有")
	}
}

// TestTesterWithHost 测试带 Host
func TestTesterWithHost(t *testing.T) {
	type VM struct {
		Name string
	}

	host := dsl.NewHost()
	host.Bind("globalVar", "global-value")

	ts := dsltest.New(t, `
		<template name="main">
			<text>{{ name }}</text>
		</template>
	`).ViewModel(&VM{Name: "test"}).Host(host).Build()

	ts.Frame().HasText("test")
}

// TestTesterChained 测试链式调用
func TestTesterChained(t *testing.T) {
	type VM struct {
		Items []string
	}

	ts := dsltest.New(t, `
		<template name="main">
			<column>
				<text v-for="item in items">{{ item }}</text>
			</column>
		</template>
	`).ViewModel(&VM{Items: []string{"A", "B", "C"}}).Build()

	ts.Frame().
		HasText("A").
		HasText("B").
		HasText("C")
}

// TestTesterDoc 测试获取 Document
func TestTesterDoc(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	doc := ts.Doc()
	if doc == nil {
		t.Error("Doc() 返回 nil")
	}

	views := doc.Views()
	if len(views) != 1 || views[0] != "main" {
		t.Errorf("Views() = %v, 期望 [main]", views)
	}
}

// TestTesterAdvanceDuration 测试时间推进
func TestTesterAdvanceDuration(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	ts.Frame().AdvanceDuration(100 * time.Millisecond)
}

// TestTesterAlerts 测试弹窗
func TestTesterAlerts(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	ts.Frame()
	alerts := ts.Alerts()
	// 初始无弹窗
	if len(alerts) != 0 {
		t.Errorf("Alerts() = %v, 期望空", alerts)
	}
}

// TestTesterAnnouncements 测试公告
func TestTesterAnnouncements(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	ts.Frame()
	announcements := ts.Announcements()
	// 初始无公告
	if len(announcements) != 0 {
		t.Errorf("Announcements() = %v, 期望空", announcements)
	}
}

// TestTesterClickAt 测试坐标点击
func TestTesterClickAt(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	ts.Frame().ClickAt(100, 100)
}

// TestTesterCancelPress 测试取消按压
func TestTesterCancelPress(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	ts.Frame().CancelPress()
}

// TestExpectLoadError 测试期望加载错误
func TestExpectLoadError(t *testing.T) {
	err := dsltest.ExpectLoadError(t, `
		<template name="main">
			<text>A</text>
		</template>
		<template name="main">
			<text>B</text>
		</template>
	`)
	if err == nil {
		t.Error("期望错误但没有")
	}
}

// TestTesterUITester 测试获取底层 ui.Tester
func TestTesterUITester(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	uiTester := ts.UITester()
	if uiTester == nil {
		t.Error("UITester() 返回 nil")
	}
}

// TestTesterAccess 测试 Access 方法
func TestTesterAccess(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	ts.Frame()
	// Access 使用可访问名称（文本内容），不是 ID
	_, ok := ts.Access("Hello")
	if !ok {
		t.Error("Access(Hello) 应返回 true")
	}
}

// TestTesterMustAccess 测试 MustAccess 方法
func TestTesterMustAccess(t *testing.T) {
	ts := dsltest.New(t, `
		<template name="main">
			<text>Hello</text>
		</template>
	`).Lenient().Build()

	ts.Frame()
	info := ts.MustAccess("Hello")
	if info.Name != "Hello" {
		t.Errorf("MustAccess(Hello).Name = %q, 期望 Hello", info.Name)
	}
}
