// Package dsltest 提供 DSL 无头测试工具。
//
// dsltest 封装了 ui.NewTester 的常用操作，提供 DSL 友好的测试 API，
// 让编写 DSL 组件和视图的单元测试变得简单。
//
// # 基本用法
//
// 最简单的测试只需几行代码：
//
//	func TestMyView(t *testing.T) {
//	    type VM struct{ Greeting string }
//
//	    ts := dsltest.New(t, `
//	        <template name="main">
//	            <text>{{ greeting }}</text>
//	        </template>
//	    `).ViewModel(&VM{Greeting: "Hello"}).Build()
//
//	    ts.Frame().HasText("Hello")
//	}
//
// # 多视图测试
//
// 测试包含多个视图的文档：
//
//	func TestMultiView(t *testing.T) {
//	    files := map[string]string{
//	        "test.mgv": `
//	            <template name="viewA"><text>A</text></template>
//	            <template name="viewB"><text>B</text></template>
//	        `,
//	    }
//
//	    dsltest.NewMulti(t, files).
//	        View("viewA").
//	        Lenient().
//	        Build().
//	        Frame().
//	        HasText("A")
//	}
//
// # 组件查找
//
// 使用 Find 和 MustFind 查找带 id 的组件：
//
//	func TestComponentFind(t *testing.T) {
//	    ts := dsltest.New(t, `
//	        <template name="main">
//	            <text id="title">Hello</text>
//	            <button id="btn">Click</button>
//	        </template>
//	    `).Lenient().Build()
//
//	    ts.Frame()
//
//	    h, ok := ts.Find("title")
//	    if !ok {
//	        t.Fatal("未找到 title")
//	    }
//	    if h.Tag() != "text" {
//	        t.Errorf("Tag() = %q, 期望 text", h.Tag())
//	    }
//	}
//
// # 交互测试
//
// 测试用户交互：
//
//	func TestInteraction(t *testing.T) {
//	    ts := dsltest.New(t, `
//	        <template name="main">
//	            <button @click="onClick">Click Me</button>
//	        </template>
//	    `).ViewModel(&VM{...}).Build()
//
//	    ts.Frame().
//	        Click("Click Me").
//	        HasText("Clicked!")
//	}
//
// # 错误场景测试
//
// 测试加载错误：
//
//	func TestLoadError(t *testing.T) {
//	    err := dsltest.LoadError(t, `
//	        <template name="main"><text>A</text></template>
//	        <template name="main"><text>B</text></template>
//	    `)
//	    if err == nil {
//	        t.Error("期望重名视图错误")
//	    }
//	}
//
// # 链式调用
//
// 所有方法都支持链式调用，让测试代码更简洁：
//
//	ts.Frame().
//	    HasText("Hello").
//	    HasText("World").
//	    NotHasText("Foo").
//	    AdvanceDuration(100 * time.Millisecond).
//	    HasText("Updated")
//
// # 与 ui.Tester 的关系
//
// dsltest.Tester 封装了 ui.Tester，但提供了更高级的 API：
//   - ViewModel/ViewModelFor：直接绑定 ViewModel
//   - HasText/NotHasText：断言文本内容
//   - Find/MustFind：查找组件
//   - Build：自动解析和构建
//
// 如需访问底层 ui.Tester，使用 UITester() 方法。
package dsltest
