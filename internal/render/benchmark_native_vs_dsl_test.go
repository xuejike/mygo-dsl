package render

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// ========================================================================
// mygo 原生 vs DSL 性能对比基准测试
//
// 测试相同界面在两种渲染方式下的性能差异：
// - 原生 mygo：直接调用 ui.* API 构建界面
// - DSL 方式：通过 .mgv 模板解析 + 渲染管线构建相同界面
//
// 覆盖场景：
// 1. 简单页面（少量元素）
// 2. 复杂页面（多层嵌套、多种组件）
// 3. 列表渲染（大量重复元素）
// 4. 条件渲染（分支逻辑）
// 5. 压力测试（超大列表、深层嵌套）
// ========================================================================

// ------------------------------------------------------------------------
// 场景 1：简单页面（标题 + 几个文本 + 按钮）
// ------------------------------------------------------------------------

// BenchmarkNative_SimplePage 原生 mygo 渲染简单页面
func BenchmarkNative_SimplePage(b *testing.B) {
	view := func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			ui.Text(c, "欢迎使用").FontSize(24).Bold()
			ui.Text(c, "这是一个简单的示例页面")
			ui.Text(c, "当前版本: v1.0.0")
			ui.Row(c).Gap(8).Children(func() {
				ui.PrimaryButton(c, "确定")
				ui.Button(c, "取消")
			})
		})
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_SimplePage DSL 渲染相同简单页面
func BenchmarkDSL_SimplePage(b *testing.B) {
	input := `<template name="test">
  <column padding="16" gap="12">
    <text bold font-size="24">欢迎使用</text>
    <text>这是一个简单的示例页面</text>
    <text>当前版本: v1.0.0</text>
    <row gap="8">
      <button variant="primary">确定</button>
      <button variant="outline">取消</button>
    </row>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 2：复杂表单页面（多种组件、嵌套布局）
// ------------------------------------------------------------------------

// BenchmarkNative_ComplexForm 原生 mygo 渲染复杂表单
func BenchmarkNative_ComplexForm(b *testing.B) {
	username := ""
	email := ""
	password := ""

	view := func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() {
			ui.Column(c).Padding(24).Gap(20).Children(func() {
				// 基础信息卡片
				ui.Column(c).Background(ui.RGB(255, 255, 255)).Padding(20).Radius(8).
					Border(1, ui.RGB(224, 224, 224)).Gap(12).Children(func() {
					ui.Text(c, "基础信息").FontSize(16).Bold()
					ui.Row(c).Gap(16).Children(func() {
						ui.Column(c).Grow(1).Gap(8).Children(func() {
							ui.Text(c, "标题").TextColor(ui.RGB(102, 102, 102))
							ui.Text(c, "示例标题")
						})
						ui.Column(c).Grow(1).Gap(8).Children(func() {
							ui.Text(c, "计数").TextColor(ui.RGB(102, 102, 102))
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Button(c, "-")
								ui.Text(c, "42").FontSize(18).Bold()
								ui.Button(c, "+")
							})
						})
					})
				})

				// 表单区域
				ui.Column(c).Background(ui.RGB(255, 255, 255)).Padding(20).Radius(8).
					Border(1, ui.RGB(224, 224, 224)).Gap(12).Children(func() {
					ui.Text(c, "表单组件").FontSize(16).Bold()
					ui.Column(c).Gap(8).Children(func() {
						ui.Text(c, "用户名").TextColor(ui.RGB(102, 102, 102))
						ui.TextInput(c, &username).Placeholder("请输入用户名")
					})
					ui.Column(c).Gap(8).Children(func() {
						ui.Text(c, "邮箱").TextColor(ui.RGB(102, 102, 102))
						ui.TextInput(c, &email).Placeholder("请输入邮箱")
					})
					ui.Column(c).Gap(8).Children(func() {
						ui.Text(c, "密码").TextColor(ui.RGB(102, 102, 102))
						ui.TextInput(c, &password).Placeholder("请输入密码").Password()
					})
				})

				// 按钮组
				ui.Column(c).Background(ui.RGB(255, 255, 255)).Padding(20).Radius(8).
					Border(1, ui.RGB(224, 224, 224)).Gap(12).Children(func() {
					ui.Text(c, "按钮组件").FontSize(16).Bold()
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.PrimaryButton(c, "主要")
						ui.Button(c, "轮廓")
						ui.Button(c, "次要")
						ui.Button(c, "幽灵")
					})
				})
			})
		})
	}
	tt := ui.NewTester(view, 600, 500)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_ComplexForm DSL 渲染相同复杂表单
func BenchmarkDSL_ComplexForm(b *testing.B) {
	input := `<template name="test">
  <scroll fill>
    <column padding="24" gap="20">
      <!-- 基础信息卡片 -->
      <column background="white" padding="20" radius="8" border="1 #e0e0e0" gap="12">
        <text bold font-size="16">基础信息</text>
        <row gap="16">
          <column grow="1" gap="8">
            <text color="#666">标题</text>
            <text>示例标题</text>
          </column>
          <column grow="1" gap="8">
            <text color="#666">计数</text>
            <row gap="8" align="center">
              <button variant="outline">-</button>
              <text bold font-size="18">42</text>
              <button variant="outline">+</button>
            </row>
          </column>
        </row>
      </column>

      <!-- 表单区域 -->
      <column background="white" padding="20" radius="8" border="1 #e0e0e0" gap="12">
        <text bold font-size="16">表单组件</text>
        <column gap="8">
          <text color="#666">用户名</text>
          <text-input placeholder="请输入用户名" />
        </column>
        <column gap="8">
          <text color="#666">邮箱</text>
          <text-input placeholder="请输入邮箱" />
        </column>
        <column gap="8">
          <text color="#666">密码</text>
          <text-input placeholder="请输入密码" />
        </column>
      </column>

      <!-- 按钮组 -->
      <column background="white" padding="20" radius="8" border="1 #e0e0e0" gap="12">
        <text bold font-size="16">按钮组件</text>
        <row gap="8" align="center">
          <button variant="primary">主要</button>
          <button variant="outline">轮廓</button>
          <button variant="secondary">次要</button>
          <button variant="ghost">幽灵</button>
        </row>
      </column>
    </column>
  </scroll>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 600, 500)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 3：列表渲染 - 50 项
// ------------------------------------------------------------------------

// generateListDSL 生成包含 N 个列表项的 DSL 模板
func generateListDSL(n int) string {
	items := ""
	for i := 0; i < n; i++ {
		items += fmt.Sprintf(`    <row padding="8" gap="8" align="center">
      <text grow="1">项目 %d</text>
      <badge>%d</badge>
    </row>
`, i, i)
	}
	return fmt.Sprintf(`<template name="test">
  <column padding="16" gap="4">
    <text bold font-size="16">列表 (%d 项)</text>
%s  </column>
</template>`, n, items)
}

// BenchmarkNative_List50 原生 mygo 渲染 50 项列表
func BenchmarkNative_List50(b *testing.B) {
	const n = 50
	view := func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(4).Children(func() {
			ui.Text(c, fmt.Sprintf("列表 (%d 项)", n)).FontSize(16).Bold()
			for i := 0; i < n; i++ {
				ui.Row(c).Padding(8).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("项目 %d", i)).Grow(1)
					ui.Badge(c, fmt.Sprintf("%d", i))
				})
			}
		})
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_List50 DSL 渲染 50 项列表（静态节点）
func BenchmarkDSL_List50(b *testing.B) {
	input := generateListDSL(50)

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 4：列表渲染 - 200 项（压力测试）
// ------------------------------------------------------------------------

// BenchmarkNative_List200 原生 mygo 渲染 200 项列表
func BenchmarkNative_List200(b *testing.B) {
	const n = 200
	view := func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(4).Children(func() {
			ui.Text(c, fmt.Sprintf("列表 (%d 项)", n)).FontSize(16).Bold()
			for i := 0; i < n; i++ {
				ui.Row(c).Padding(8).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("项目 %d", i)).Grow(1)
					ui.Badge(c, fmt.Sprintf("%d", i))
				})
			}
		})
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_List200 DSL 渲染 200 项列表（压力测试）
func BenchmarkDSL_List200(b *testing.B) {
	input := generateListDSL(200)

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 5：条件渲染（分支逻辑）
// ------------------------------------------------------------------------

// BenchmarkNative_ConditionalRender 原生 mygo 条件渲染
func BenchmarkNative_ConditionalRender(b *testing.B) {
	show := true
	count := 42
	view := func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(12).Children(func() {
			ui.Text(c, "条件渲染测试").FontSize(18).Bold()
			// 分支 1
			if show {
				ui.Column(c).Background(ui.RGB(232, 245, 233)).Padding(12).Radius(4).Children(func() {
					ui.Text(c, "这是分支 A 的内容").TextColor(ui.RGB(46, 125, 50))
					ui.Text(c, "包含多行文本信息")
				})
			} else {
				ui.Column(c).Background(ui.RGB(255, 235, 238)).Padding(12).Radius(4).Children(func() {
					ui.Text(c, "这是分支 B 的内容").TextColor(ui.RGB(198, 40, 40))
				})
			}
			// 多个条件分支
			if count > 100 {
				ui.Text(c, "大于100").TextColor(ui.RGB(211, 47, 47))
			} else if count > 50 {
				ui.Text(c, "大于50").TextColor(ui.RGB(245, 124, 0))
			} else if count > 0 {
				ui.Text(c, "大于0").TextColor(ui.RGB(56, 142, 60))
			} else {
				ui.Text(c, "为零").TextColor(ui.RGB(117, 117, 117))
			}
		})
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_ConditionalRender DSL 条件渲染
func BenchmarkDSL_ConditionalRender(b *testing.B) {
	input := `<template name="test">
  <column padding="16" gap="12">
    <text bold font-size="18">条件渲染测试</text>
    <column v-if="showA" background="#e8f5e9" padding="12" radius="4">
      <text color="#2e7d32">这是分支 A 的内容</text>
      <text>包含多行文本信息</text>
    </column>
    <column v-else background="#ffebee" padding="12" radius="4">
      <text color="#c62828">这是分支 B 的内容</text>
    </column>
    <text v-if="count > 100" color="red">大于100</text>
    <text v-else-if="count > 50" color="orange">大于50</text>
    <text v-else-if="count > 0" color="green">大于0</text>
    <text v-else color="gray">为零</text>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 6：深层嵌套布局（性能压力 - 递归深度）
// ------------------------------------------------------------------------

// BenchmarkNative_DeepNesting 原生 mygo 深层嵌套（10 层）
func BenchmarkNative_DeepNesting(b *testing.B) {
	view := func(c *ui.Context) {
		renderDeepNative(c, 10)
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// renderDeepNative 递归创建深层嵌套的原生 UI
func renderDeepNative(c *ui.Context, depth int) {
	if depth <= 0 {
		ui.Text(c, "最深层级").FontSize(12)
		return
	}
	ui.Column(c).Padding(4).Gap(2).Children(func() {
		ui.Text(c, fmt.Sprintf("层级 %d", depth)).FontSize(10)
		renderDeepNative(c, depth-1)
	})
}

// BenchmarkDSL_DeepNesting DSL 深层嵌套（10 层）
func BenchmarkDSL_DeepNesting(b *testing.B) {
	input := `<template name="test">
  <column padding="4" gap="2">
    <text font-size="10">层级 10</text>
    <column padding="4" gap="2">
      <text font-size="10">层级 9</text>
      <column padding="4" gap="2">
        <text font-size="10">层级 8</text>
        <column padding="4" gap="2">
          <text font-size="10">层级 7</text>
          <column padding="4" gap="2">
            <text font-size="10">层级 6</text>
            <column padding="4" gap="2">
              <text font-size="10">层级 5</text>
              <column padding="4" gap="2">
                <text font-size="10">层级 4</text>
                <column padding="4" gap="2">
                  <text font-size="10">层级 3</text>
                  <column padding="4" gap="2">
                    <text font-size="10">层级 2</text>
                    <column padding="4" gap="2">
                      <text font-size="10">层级 1</text>
                      <text font-size="12">最深层级</text>
                    </column>
                  </column>
                </column>
              </column>
            </column>
          </column>
        </column>
      </column>
    </column>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 7：表达式求值压力（大量动态属性）
// ------------------------------------------------------------------------

// BenchmarkNative_ExpressionHeavy 原生 mygo（无表达式开销，静态值）
func BenchmarkNative_ExpressionHeavy(b *testing.B) {
	const n = 50
	view := func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(8).Children(func() {
			for i := 0; i < n; i++ {
				ui.Row(c).Padding(8).Gap(8).Children(func() {
					ui.Text(c, fmt.Sprintf("项目 %d", i)).FontSize(14)
					ui.Text(c, fmt.Sprintf("¥%.2f", float64(i)*1.5)).
						TextColor(ui.RGB(211, 47, 47))
					status := "未激活"
					statusColor := ui.RGB(117, 117, 117)
					if i%3 == 0 {
						status = "活跃"
						statusColor = ui.RGB(56, 142, 60)
					}
					ui.Text(c, "状态: "+status).TextColor(statusColor)
				})
			}
		})
	}
	tt := ui.NewTester(view, 500, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_ExpressionHeavy DSL（大量属性 + 静态文本）
func BenchmarkDSL_ExpressionHeavy(b *testing.B) {
	// 生成带静态文本的 DSL（DSL 渲染器需要遍历节点树 + 解析属性）
	items := ""
	for i := 0; i < 50; i++ {
		items += fmt.Sprintf(`    <row padding="8" gap="8">
      <text font-size="14">项目 %d</text>
      <text color="red">¥%.2f</text>
      <text color="#388e3c">状态: 活跃</text>
    </row>
`, i, float64(i)*1.5)
	}
	input := fmt.Sprintf(`<template name="test">
  <column padding="16" gap="8">
%s  </column>
</template>`, items)

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 500, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 8：完整 DSL 管线（解析 + 编译 + 渲染）
// ------------------------------------------------------------------------

// BenchmarkDSL_FullPipeline_Simple 完整管线：简单页面（解析+编译+渲染）
func BenchmarkDSL_FullPipeline_Simple(b *testing.B) {
	input := []byte(`<template name="test">
  <column padding="16" gap="12">
    <text bold font-size="24">欢迎使用</text>
    <text>这是一个简单的示例页面</text>
    <text>当前版本: v1.0.0</text>
    <row gap="8">
      <button variant="primary">确定</button>
      <button variant="outline">取消</button>
    </row>
  </column>
</template>`)

	reg := schema.InitBuiltinComponents()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 完整管线：解析 → 编译 → 渲染
		tpls, _, _, errs := parser.Parse("test.mgv", input)
		if len(errs) > 0 {
			b.Fatalf("解析错误: %v", errs)
		}

		views := map[string]*View{
			"test": {
				Name: "test",
				Root: convertNode(tpls[0].Root),
			},
		}

		resolver := viewmodel.NewMockResolver()
		renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
		view := func(c *ui.Context) {
			renderer.Render(c, "test")
		}
		tt := ui.NewTester(view, 400, 300)
		tt.Frame()
	}
}

// BenchmarkDSL_ParseOnly 仅解析阶段（不含渲染）
func BenchmarkDSL_ParseOnly(b *testing.B) {
	input := []byte(`<template name="test">
  <column padding="16" gap="12">
    <text bold font-size="24">欢迎使用</text>
    <text>这是一个简单的示例页面</text>
    <row gap="8">
      <button variant="primary">确定</button>
      <button variant="outline">取消</button>
    </row>
  </column>
</template>`)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _, _, _ = parser.Parse("test.mgv", input)
	}
}

// BenchmarkDSL_CompileOnly 仅编译阶段（convertNode，不含解析和渲染）
func BenchmarkDSL_CompileOnly(b *testing.B) {
	input := `<template name="test">
  <column padding="16" gap="12">
    <text bold font-size="24">欢迎使用</text>
    <text>这是一个简单的示例页面</text>
    <row gap="8">
      <button variant="primary">确定</button>
      <button variant="outline">取消</button>
    </row>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = convertNode(tpls[0].Root)
	}
}

// ------------------------------------------------------------------------
// 场景 9：大规模压力测试 - 500 项列表
// ------------------------------------------------------------------------

// BenchmarkNative_List500 原生 mygo 渲染 500 项列表（压力测试）
func BenchmarkNative_List500(b *testing.B) {
	const n = 500
	view := func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(4).Children(func() {
			ui.Text(c, fmt.Sprintf("列表 (%d 项)", n)).FontSize(16).Bold()
			for i := 0; i < n; i++ {
				ui.Row(c).Padding(4).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("项目 %d", i)).Grow(1)
					ui.Badge(c, fmt.Sprintf("%d", i))
				})
			}
		})
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_List500 DSL 渲染 500 项列表（压力测试）
func BenchmarkDSL_List500(b *testing.B) {
	input := generateListDSL(500)

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 场景 10：Grid 布局压力测试（多列网格）
// ------------------------------------------------------------------------

// BenchmarkNative_Grid3x20 原生 mygo 3 列 20 行网格
func BenchmarkNative_Grid3x20(b *testing.B) {
	view := func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(8).Children(func() {
			ui.Text(c, "网格布局 (3x20)").FontSize(16).Bold()
			for row := 0; row < 20; row++ {
				ui.Row(c).Gap(8).Children(func() {
					for col := 0; col < 3; col++ {
						ui.Column(c).Grow(1).Padding(8).Radius(4).
							Background(ui.RGB(227, 242, 253)).Children(func() {
							ui.Text(c, fmt.Sprintf("R%dC%d", row, col))
						})
					}
				})
			}
		})
	}
	tt := ui.NewTester(view, 500, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkDSL_Grid3x20 DSL 3 列 20 行网格
func BenchmarkDSL_Grid3x20(b *testing.B) {
	cells := ""
	for row := 0; row < 20; row++ {
		cells += fmt.Sprintf(`    <row gap="8">
      <column grow="1" padding="8" radius="4" background="#e3f2fd"><text>R%dC0</text></column>
      <column grow="1" padding="8" radius="4" background="#e3f2fd"><text>R%dC1</text></column>
      <column grow="1" padding="8" radius="4" background="#e3f2fd"><text>R%dC2</text></column>
    </row>
`, row, row, row)
	}
	input := fmt.Sprintf(`<template name="test">
  <column padding="16" gap="8">
    <text bold font-size="16">网格布局 (3x20)</text>
%s  </column>
</template>`, cells)

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		b.Fatalf("解析错误: %v", errs)
	}

	reg := schema.InitBuiltinComponents()
	resolver := viewmodel.NewMockResolver()

	views := map[string]*View{
		"test": {
			Name: "test",
			Root: convertNode(tpls[0].Root),
		},
	}

	renderer := New(views, nil, reg, resolver, HostAccess{}, nil)
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 500, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// ------------------------------------------------------------------------
// 对比汇总表（通过 go test -bench 运行后手动对比）
// ------------------------------------------------------------------------
//
// 运行命令：
//   go test -bench="Benchmark(Native|DSL)_" -benchmem -count=3 ./internal/render/
//
// 预期对比维度：
// | 场景               | 原生 mygo     | DSL          | 比率 (DSL/原生) |
// |--------------------|---------------|--------------|------------------|
// | 简单页面           | 基线          | 含解析开销    | ~2-5x           |
// | 复杂表单           | 基线          | 含属性求值    | ~2-5x           |
// | 50 项列表          | 基线          | 含节点遍历    | ~2-4x           |
// | 200 项列表(压力)   | 基线          | 含节点遍历    | ~2-4x           |
// | 500 项列表(极限)   | 基线          | 含节点遍历    | ~2-4x           |
// | 条件渲染           | 基线          | 含表达式求值  | ~2-5x           |
// | 深层嵌套(10层)     | 基线          | 含递归遍历    | ~2-4x           |
// | 表达式密集(50项)   | 基线          | 含属性求值    | ~2-5x           |
// | 网格布局(3x20)     | 基线          | 含节点遍历    | ~2-4x           |
// | 完整管线(简单)     | N/A           | 解析+编译+渲染 | N/A            |
// | 仅解析             | N/A           | 纯解析开销    | N/A            |
// | 仅编译             | N/A           | 纯编译开销    | N/A            |
//
// 注：DSL 渲染帧率中，解析和编译是一次性开销（首帧），
// 后续帧只涉及渲染管线。使用 BenchmarkDSL_* 系列（预编译）
// 衡量稳态帧渲染性能。
