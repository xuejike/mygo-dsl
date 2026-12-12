package dsl

import (
	"bytes"
	"fmt"
	"log"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
)

// ========================================================================
// 全管线性能测试（基于 dsl.Load）
//
// 覆盖场景：
// 1. 静态页面（基线）
// 2. 表达式求值（动态属性）
// 3. v-for 列表（动态数据）
// 4. v-model 绑定（双向绑定）
// 5. 事件处理（@click）
// 6. 数据变化帧（ViewModel 变更）
// 7. 覆盖层（Handle.SetProp）
// ========================================================================

// BenchmarkFullPipeline_StaticPage 全管线：静态页面（无表达式/指令）
func BenchmarkFullPipeline_StaticPage(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text bold font-size="24">欢迎使用</text>
    <text>这是一个简单的示例页面</text>
    <text>当前版本: v1.0.0</text>
    <row gap="8">
      <button variant="primary">确定</button>
      <button variant="outline">取消</button>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithLenient())
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_Expressions 全管线：表达式求值（动态属性）
func BenchmarkFullPipeline_Expressions(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="8">
    <text bold font-size="18">表达式测试</text>
    <text>标题: {{ title }}</text>
    <text>计数: {{ count }}</text>
    <text>价格: ¥{{ price }}</text>
    <text :color="isActive ? 'green' : 'gray'">状态: {{ isActive ? '激活' : '未激活' }}</text>
    <text>计算: {{ count + 10 }}</text>
    <text>条件: {{ count > 50 ? '大' : '小' }}</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Title    string  `mgv:"title"`
		Count    int     `mgv:"count"`
		Price    float64 `mgv:"price"`
		IsActive bool    `mgv:"isActive"`
	}

	vm := &VM{
		Title:    "测试标题",
		Count:    42,
		Price:    99.99,
		IsActive: true,
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_VForStatic 全管线：v-for 静态列表
func BenchmarkFullPipeline_VForStatic(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="4">
    <text bold font-size="16">列表 (50 项)</text>
    <row v-for="item in items" padding="8" gap="8" align="center">
      <text grow="1">{{ item }}</text>
      <badge>{{ item }}</badge>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Items []string `mgv:"items"`
	}

	items := make([]string, 50)
	for i := range items {
		items[i] = fmt.Sprintf("项目 %d", i)
	}

	vm := &VM{Items: items}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_VForDynamic 全管线：v-for 动态数据变化
func BenchmarkFullPipeline_VForDynamic(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="4">
    <text bold font-size="16">列表 ({{ len(items) }} 项)</text>
    <row v-for="item in items" padding="8" gap="8" align="center">
      <text grow="1">{{ item.name }}</text>
      <badge>{{ item.count }}</badge>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type Item struct {
		Name  string
		Count int
	}

	type VM struct {
		Items []Item `mgv:"items"`
	}

	items := make([]Item, 100)
	for i := range items {
		items[i] = Item{Name: fmt.Sprintf("项目 %d", i), Count: i}
	}

	vm := &VM{Items: items}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
		// 模拟数据变化：每帧修改一个元素
		if i%10 == 0 {
			vm.Items[i%len(vm.Items)].Count++
		}
	}
}

// BenchmarkFullPipeline_VModel 全管线：v-model 双向绑定
func BenchmarkFullPipeline_VModel(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text bold font-size="16">表单测试</text>
    <column gap="8">
      <text>用户名</text>
      <text-input v-model="username" placeholder="请输入用户名" />
    </column>
    <column gap="8">
      <text>邮箱</text>
      <text-input v-model="email" placeholder="请输入邮箱" />
    </column>
    <column gap="8">
      <text>年龄</text>
      <number-input v-model="age" :min="0" :max="120" />
    </column>
    <column gap="8">
      <text>同意条款</text>
      <checkbox v-model="agree" label="我已阅读并同意" />
    </column>
    <text>当前值: {{ username }}, {{ email }}, {{ age }}, {{ agree }}</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Username string  `mgv:"username"`
		Email    string  `mgv:"email"`
		Age      float64 `mgv:"age"`
		Agree    bool    `mgv:"agree"`
	}

	vm := &VM{
		Username: "demo",
		Email:    "demo@example.com",
		Age:      25,
		Agree:    false,
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 400)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_Events 全管线：事件处理
func BenchmarkFullPipeline_Events(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text bold font-size="16">事件测试</text>
    <text>计数: {{ count }}</text>
    <row gap="8">
      <button variant="primary" @click="increment">增加</button>
      <button variant="outline" @click="decrement">减少</button>
      <button variant="ghost" @click="reset">重置</button>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Count int `mgv:"count"`
	}

	vm := &VM{Count: 0}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_DataChange 全管线：数据变化帧（ViewModel 变更）
func BenchmarkFullPipeline_DataChange(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text bold font-size="16">数据变化测试</text>
    <text>标题: {{ title }}</text>
    <text>计数: {{ count }}</text>
    <text :color="isActive ? 'green' : 'gray'">状态: {{ isActive ? '激活' : '未激活' }}</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Title    string `mgv:"title"`
		Count    int    `mgv:"count"`
		IsActive bool   `mgv:"isActive"`
	}

	vm := &VM{
		Title:    "测试",
		Count:    0,
		IsActive: false,
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 每帧修改数据，模拟真实交互场景
		vm.Count = i
		vm.IsActive = i%2 == 0
		if i%10 == 0 {
			vm.Title = fmt.Sprintf("测试 %d", i)
		}
		tt.Frame()
	}
}

// BenchmarkFullPipeline_ComplexForm 全管线：复杂表单（多组件）
func BenchmarkFullPipeline_ComplexForm(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <scroll fill>
    <column padding="24" gap="20">
      <column background="white" padding="20" radius="8" border="1 #e0e0e0" gap="12">
        <text bold font-size="16">基础信息</text>
        <row gap="16">
          <column grow="1" gap="8">
            <text color="#666">标题</text>
            <text>{{ title }}</text>
          </column>
          <column grow="1" gap="8">
            <text color="#666">计数</text>
            <row gap="8" align="center">
              <button variant="outline" @click="decrement">-</button>
              <text bold font-size="18">{{ count }}</text>
              <button variant="outline" @click="increment">+</button>
            </row>
          </column>
        </row>
      </column>

      <column background="white" padding="20" radius="8" border="1 #e0e0e0" gap="12">
        <text bold font-size="16">表单组件</text>
        <column gap="8">
          <text color="#666">用户名</text>
          <text-input v-model="username" placeholder="请输入用户名" />
        </column>
        <column gap="8">
          <text color="#666">邮箱</text>
          <text-input v-model="email" placeholder="请输入邮箱" />
        </column>
        <column gap="8">
          <text color="#666">年龄</text>
          <number-input v-model="age" :min="0" :max="120" />
        </column>
      </column>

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
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Title    string  `mgv:"title"`
		Count    int     `mgv:"count"`
		Username string  `mgv:"username"`
		Email    string  `mgv:"email"`
		Age      float64 `mgv:"age"`
	}

	vm := &VM{
		Title:    "示例标题",
		Count:    42,
		Username: "demo",
		Email:    "demo@example.com",
		Age:      25,
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 600, 500)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_LargeList 全管线：大列表（200 项）
func BenchmarkFullPipeline_LargeList(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="4">
    <text bold font-size="16">列表 ({{ len(items) }} 项)</text>
    <row v-for="item in items" padding="8" gap="8" align="center">
      <text grow="1">{{ item }}</text>
      <badge>{{ item }}</badge>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Items []string `mgv:"items"`
	}

	items := make([]string, 200)
	for i := range items {
		items[i] = fmt.Sprintf("项目 %d", i)
	}

	vm := &VM{Items: items}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_ConditionalRender 全管线：条件渲染
func BenchmarkFullPipeline_ConditionalRender(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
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
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		ShowA bool `mgv:"showA"`
		Count int  `mgv:"count"`
	}

	vm := &VM{
		ShowA: true,
		Count: 42,
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_DeepNesting 全管线：深层嵌套（10 层）
func BenchmarkFullPipeline_DeepNesting(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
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
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithLenient())
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_LoadOnly 仅加载阶段（解析 + 编译，不含渲染）
func BenchmarkFullPipeline_LoadOnly(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text bold font-size="24">欢迎使用</text>
    <text>这是一个简单的示例页面</text>
    <text>当前版本: v1.0.0</text>
    <row gap="8">
      <button variant="primary">确定</button>
      <button variant="outline">取消</button>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	host := NewHost()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithLenient())
		if err != nil {
			b.Fatalf("加载失败: %v", err)
		}
	}
}

// ========================================================================
// 功能验证测试
// ========================================================================

// TestFullPipeline_StaticPageRenders 验证静态页面能正常渲染
func TestFullPipeline_StaticPageRenders(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text>欢迎使用</text>
    <text>这是一个简单的示例页面</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithLenient())
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)

	tt := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "main")
	}, 400, 300)

	for i := 0; i < 3; i++ {
		tt.Frame()
	}

	if buf.Len() > 0 {
		t.Errorf("渲染期不应有日志: %s", buf.String())
	}
}

// TestFullPipeline_ExpressionsEvaluate 验证表达式能正常求值
func TestFullPipeline_ExpressionsEvaluate(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column>
    <text>标题: {{ title }}</text>
    <text>计数: {{ count }}</text>
    <text>计算: {{ count + 10 }}</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Title string `mgv:"title"`
		Count int    `mgv:"count"`
	}

	vm := &VM{Title: "测试", Count: 42}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)

	tt := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "main")
	}, 400, 300)

	for i := 0; i < 3; i++ {
		tt.Frame()
	}

	if buf.Len() > 0 {
		t.Errorf("渲染期不应有日志: %s", buf.String())
	}

	// 验证文本内容（Access 匹配完整文本）
	if _, ok := tt.Access("标题: 测试"); !ok {
		t.Error("应渲染标题 '标题: 测试'")
	}
	if _, ok := tt.Access("计数: 42"); !ok {
		t.Error("应渲染计数 '计数: 42'")
	}
	if _, ok := tt.Access("计算: 52"); !ok {
		t.Error("应渲染计算结果 '计算: 52'")
	}
}

// TestFullPipeline_VForRenders 验证 v-for 能正常渲染
func TestFullPipeline_VForRenders(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column>
    <row v-for="item in items">
      <text>{{ item }}</text>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Items []string `mgv:"items"`
	}

	vm := &VM{Items: []string{"苹果", "香蕉", "橙子"}}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)

	tt := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "main")
	}, 400, 300)

	for i := 0; i < 3; i++ {
		tt.Frame()
	}

	if buf.Len() > 0 {
		t.Errorf("渲染期不应有日志: %s", buf.String())
	}

	for _, item := range vm.Items {
		if _, ok := tt.Access(item); !ok {
			t.Errorf("应渲染列表项 '%s'", item)
		}
	}
}

// ========================================================================
// 覆盖层基准测试（Handle.SetProp 慢路径）
// ========================================================================

// BenchmarkFullPipeline_OverrideLayer 覆盖层：SetProp 后节点走慢路径
func BenchmarkFullPipeline_OverrideLayer(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text id="title" bold font-size="18">标题</text>
    <text id="desc">描述文本</text>
    <button id="btn" variant="primary">按钮</button>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithLenient())
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	// 先渲染一帧，让 ID 注册
	tt.Frame()

	// 设置覆盖层
	handle, ok := doc.Find("main", "title")
	if !ok {
		b.Fatal("未找到 id='title' 的组件")
	}
	_ = handle.SetProp("color", "red")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_OverrideMany 覆盖层：多个节点同时 SetProp
func BenchmarkFullPipeline_OverrideMany(b *testing.B) {
	// 生成 50 个带 ID 的节点
	template := `<template name="main">
  <column padding="16" gap="4">`
	for i := 0; i < 50; i++ {
		template += fmt.Sprintf(`
    <text id="item%d">项目 %d</text>`, i, i)
	}
	template += `
  </column>
</template>`

	files := map[string]string{
		"test.mgv": template,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithLenient())
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 600)

	// 先渲染一帧
	tt.Frame()

	// 对所有节点设置覆盖层
	for i := 0; i < 50; i++ {
		handle, ok := doc.Find("main", fmt.Sprintf("item%d", i))
		if !ok {
			b.Fatalf("未找到 id='item%d' 的组件", i)
		}
		_ = handle.SetProp("color", "blue")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}

// BenchmarkFullPipeline_OverrideVsStatic 对比：有覆盖 vs 无覆盖的渲染开销
func BenchmarkFullPipeline_OverrideVsStatic(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text id="title" bold font-size="18">标题</text>
    <text id="desc">描述文本</text>
    <button id="btn" variant="primary">按钮</button>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithLenient())
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.Run("Static", func(b *testing.B) {
		// 无覆盖层：静态属性快路径
		for i := 0; i < b.N; i++ {
			tt.Frame()
		}
	})

	b.Run("WithOverride", func(b *testing.B) {
		// 先渲染一帧
		tt.Frame()

		// 设置覆盖层
		handle, ok := doc.Find("main", "title")
		if !ok {
			b.Fatal("未找到 id='title' 的组件")
		}
		_ = handle.SetProp("color", "red")

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tt.Frame()
		}
	})
}

// ========================================================================
// 数据变化帧基准测试
// ========================================================================

// BenchmarkFullPipeline_DataChangeVsStatic 对比：数据变化帧 vs 静止帧
func BenchmarkFullPipeline_DataChangeVsStatic(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="12">
    <text bold font-size="18">数据变化测试</text>
    <text>标题: {{ title }}</text>
    <text>计数: {{ count }}</text>
    <text :color="isActive ? 'green' : 'gray'">状态: {{ isActive ? '激活' : '未激活' }}</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Title    string `mgv:"title"`
		Count    int    `mgv:"count"`
		IsActive bool   `mgv:"isActive"`
	}

	vm := &VM{
		Title:    "测试",
		Count:    0,
		IsActive: false,
	}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 300)

	b.Run("StaticFrame", func(b *testing.B) {
		// 数据不变：静止帧
		for i := 0; i < b.N; i++ {
			tt.Frame()
		}
	})

	b.Run("DataChangeFrame", func(b *testing.B) {
		// 每帧修改数据：数据变化帧
		for i := 0; i < b.N; i++ {
			vm.Count = i
			vm.IsActive = i%2 == 0
			if i%10 == 0 {
				vm.Title = fmt.Sprintf("测试 %d", i)
			}
			tt.Frame()
		}
	})
}

// BenchmarkFullPipeline_ListGrowShrink 列表增长/收缩场景
func BenchmarkFullPipeline_ListGrowShrink(b *testing.B) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column padding="16" gap="4">
    <text bold font-size="16">列表 ({{ len(items) }} 项)</text>
    <row v-for="item in items" padding="8" gap="8" align="center">
      <text grow="1">{{ item }}</text>
      <badge>{{ item }}</badge>
    </row>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Items []string `mgv:"items"`
	}

	vm := &VM{Items: []string{}}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		b.Fatalf("加载失败: %v", err)
	}

	view := func(c *ui.Context) {
		doc.Render(c, "main")
	}
	tt := ui.NewTester(view, 400, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// 模拟列表增长：每帧添加一个元素
		if len(vm.Items) < 100 {
			vm.Items = append(vm.Items, fmt.Sprintf("项目 %d", len(vm.Items)))
		} else {
			// 达到上限后收缩
			vm.Items = vm.Items[:len(vm.Items)-1]
		}
		tt.Frame()
	}
}

// TestFullPipeline_DataChangeUpdates 验证数据变化后视图更新
func TestFullPipeline_DataChangeUpdates(t *testing.T) {
	files := map[string]string{
		"test.mgv": `<template name="main">
  <column>
    <text>计数: {{ count }}</text>
  </column>
</template>`,
	}

	fsys := make(fstest.MapFS)
	for path, content := range files {
		fsys[path] = &fstest.MapFile{Data: []byte(content)}
	}

	type VM struct {
		Count int `mgv:"count"`
	}

	vm := &VM{Count: 0}

	host := NewHost()
	doc, err := Load(fsys, []string{"test.mgv"}, WithHost(host), WithViewModel("main", vm))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}

	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)

	tt := ui.NewTester(func(c *ui.Context) {
		doc.Render(c, "main")
	}, 400, 300)

	// 第一帧
	tt.Frame()
	if _, ok := tt.Access("计数: 0"); !ok {
		t.Error("第一帧应渲染计数 '计数: 0'")
	}

	// 修改数据
	vm.Count = 42
	tt.Frame()
	if _, ok := tt.Access("计数: 42"); !ok {
		t.Error("第二帧应渲染更新后的计数 '计数: 42'")
	}

	if buf.Len() > 0 {
		t.Errorf("渲染期不应有日志: %s", buf.String())
	}
}
