package main

import (
	"bytes"
	"log"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
)

// TestSettingsExampleLoads 验证 settings 示例能成功加载
func TestSettingsExampleLoads(t *testing.T) {
	vm := &SettingsVM{
		AppName:     "Test App",
		AutoStart:   false,
		Theme:       "light",
		NotifyEmail: true,
		NotifySMS:   false,
		NotifyPush:  true,
		ShareData:   false,
		Analytics:   true,
		Saved:       false,
	}
	_, err := dsl.Load(viewsFS, []string{"views/settings.mgv"},
		dsl.WithViewModel("settings", vm),
	)
	if err != nil {
		t.Fatalf("settings 示例加载失败: %v", err)
	}
}

// TestSettingsRendersWithoutErrors 无头渲染 settings 页面
func TestSettingsRendersWithoutErrors(t *testing.T) {
	vm := &SettingsVM{Theme: "light"}
	doc, err := dsl.Load(viewsFS, []string{"views/settings.mgv"}, dsl.WithViewModel("settings", vm))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "settings") }, 900, 700)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	if buf.Len() > 0 {
		t.Errorf("渲染期不应有日志: %s", buf.String())
	}
}

// TestShowcaseExampleLoads 验证 showcase 示例能成功加载
func TestShowcaseExampleLoads(t *testing.T) {
	vm := &ShowcaseVM{
		Title:       "Test",
		Count:       0,
		IsActive:    true,
		Description: "test",
		Username:    "demo",
		Age:         25.0,
		Score:       80.0,
		Agree:       false,
		City:        "beijing",
		AutoStart:   true,
		NotifyEmail: true,
		ThemeIndex:  0,
		Numbers:     []int{1, 2, 3},
		CurrentTab:  0,
		ShowModal:   false,
		SidebarOpen: true,
		SearchQuery: "",
		Progress:    0.65,
	}
	_, err := dsl.Load(viewsFS, []string{"views/showcase.mgv"},
		dsl.WithViewModel("showcase", vm),
		dsl.WithStrictProps(),
	)
	if err != nil {
		t.Fatalf("showcase 示例加载失败: %v", err)
	}
}

// TestShowcaseRendersWithoutErrors 无头渲染 showcase 页面
func TestShowcaseRendersWithoutErrors(t *testing.T) {
	vm := &ShowcaseVM{Title: "T", Numbers: []int{1, 2, 3}, SidebarOpen: true, Progress: 0.65, Age: 25, Score: 80}
	doc, err := dsl.Load(viewsFS, []string{"views/showcase.mgv"}, dsl.WithViewModel("showcase", vm))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "showcase") }, 900, 700)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	if buf.Len() > 0 {
		t.Errorf("渲染期不应有日志: %s", buf.String())
	}
}

// TestTodoExampleLoads 验证 todo 示例能成功加载
func TestTodoExampleLoads(t *testing.T) {
	vm := &TodoVM{
		Items: []TodoItem{
			{Text: "测试任务", Done: false, Priority: "high"},
		},
		NewTodo: "",
		Filter:  "all",
	}
	_, err := dsl.Load(viewsFS, []string{"views/todo.mgv"},
		dsl.WithViewModel("todo", vm),
		dsl.WithStrictProps(),
	)
	if err != nil {
		t.Fatalf("todo 示例加载失败: %v", err)
	}
}

// TestTodoFilteredRowsKeepOriginalIndex 过滤后切换/删除必须作用在原始下标上
func TestTodoFilteredRowsKeepOriginalIndex(t *testing.T) {
	vm := &TodoVM{
		Items: []TodoItem{
			{Text: "a", Done: true},
			{Text: "b", Done: false},
			{Text: "c", Done: false},
		},
		Filter: "active",
	}
	rows := vm.GetFilteredItems()
	if len(rows) != 2 || rows[0].Index != 1 || rows[1].Index != 2 {
		t.Fatalf("active 过滤应保留原始下标 [1 2]，实际 %+v", rows)
	}
	vm.ToggleItem(rows[0].Index)
	if !vm.Items[1].Done || vm.Items[0].Text != "a" {
		t.Fatalf("应切换原始第 2 项，实际 %+v", vm.Items)
	}
	vm.RemoveItem(rows[1].Index)
	if len(vm.Items) != 2 || vm.Items[1].Text != "b" {
		t.Fatalf("应删除原始第 3 项，实际 %+v", vm.Items)
	}
}

// TestTodoRendersWithoutErrors 无头渲染 todo 页面
func TestTodoRendersWithoutErrors(t *testing.T) {
	vm := &TodoVM{Items: []TodoItem{{Text: "alpha"}, {Text: "beta", Done: true}}, Filter: "all"}
	doc, err := dsl.Load(viewsFS, []string{"views/todo.mgv"}, dsl.WithViewModel("todo", vm))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(old)
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "todo") }, 500, 600)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
	if buf.Len() > 0 {
		t.Errorf("渲染期不应有日志: %s", buf.String())
	}
	for _, name := range []string{"alpha", "beta"} {
		if _, ok := tt.Access(name); !ok {
			t.Errorf("应渲染待办 %s", name)
		}
	}
}
