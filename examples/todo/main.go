// Package main 展示一个待事项应用
package main

import (
	"embed"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
)

//go:embed views/*.mgv
var viewsFS embed.FS

// TodoItem 待办事项
type TodoItem struct {
	Text    string
	Done    bool
	Priority string
}

// TodoVM 待办事项的 ViewModel
type TodoVM struct {
	Items      []TodoItem `mgv:"items"`
	NewTodo    string     `mgv:"newTodo"`
	Priority   string     `mgv:"priority"`
	Filter     string     `mgv:"filter"`
	EditIndex  int        `mgv:"editIndex"`
	EditText   string     `mgv:"editText"`
}

// AddTodo 添加待办
func (vm *TodoVM) AddTodo() {
	if vm.NewTodo == "" {
		return
	}
	vm.Items = append(vm.Items, TodoItem{
		Text:     vm.NewTodo,
		Done:     false,
		Priority: vm.Priority,
	})
	vm.NewTodo = ""
	log.Printf("添加待办: %s", vm.Items[len(vm.Items)-1].Text)
}

// RemoveTodo 删除待办
func (vm *TodoVM) RemoveTodo() {
	if vm.EditIndex >= 0 && vm.EditIndex < len(vm.Items) {
		vm.Items = append(vm.Items[:vm.EditIndex], vm.Items[vm.EditIndex+1:]...)
		vm.EditIndex = -1
	}
}

// ToggleTodo 切换完成状态
func (vm *TodoVM) ToggleTodo() {
	if vm.EditIndex >= 0 && vm.EditIndex < len(vm.Items) {
		vm.Items[vm.EditIndex].Done = !vm.Items[vm.EditIndex].Done
	}
}

// StartEdit 开始编辑
func (vm *TodoVM) StartEdit() {
	if vm.EditIndex >= 0 && vm.EditIndex < len(vm.Items) {
		vm.EditText = vm.Items[vm.EditIndex].Text
	}
}

// SaveEdit 保存编辑
func (vm *TodoVM) SaveEdit() {
	if vm.EditIndex >= 0 && vm.EditIndex < len(vm.Items) {
		vm.Items[vm.EditIndex].Text = vm.EditText
		vm.EditIndex = -1
	}
}

// CancelEdit 取消编辑
func (vm *TodoVM) CancelEdit() {
	vm.EditIndex = -1
}

// ClearCompleted 清除已完成
func (vm *TodoVM) ClearCompleted() {
	var remaining []TodoItem
	for _, item := range vm.Items {
		if !item.Done {
			remaining = append(remaining, item)
		}
	}
	vm.Items = remaining
}

// GetRemainingCount 获取剩余数量
func (vm *TodoVM) GetRemainingCount() int {
	count := 0
	for _, item := range vm.Items {
		if !item.Done {
			count++
		}
	}
	return count
}

// GetFilteredItems 获取过滤后的列表
func (vm *TodoVM) GetFilteredItems() []TodoItem {
	if vm.Filter == "all" || vm.Filter == "" {
		return vm.Items
	}
	var filtered []TodoItem
	for _, item := range vm.Items {
		if vm.Filter == "active" && !item.Done {
			filtered = append(filtered, item)
		} else if vm.Filter == "completed" && item.Done {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func main() {
	// 创建 ViewModel
	vm := &TodoVM{
		Items: []TodoItem{
			{Text: "学习 mygo-dsl", Done: false, Priority: "high"},
			{Text: "编写示例代码", Done: false, Priority: "high"},
			{Text: "测试所有组件", Done: false, Priority: "medium"},
			{Text: "写文档", Done: true, Priority: "low"},
		},
		NewTodo:   "",
		Priority:  "medium",
		Filter:    "all",
		EditIndex: -1,
	}

	// 加载文档
	doc, err := dsl.Load(viewsFS, []string{"views/todo.mgv"},
		dsl.WithViewModel("todo", vm),
	)
	if err != nil {
		log.Fatal(err)
	}

	// 创建窗口
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:  "待办事项",
		Width:  500,
		Height: 600,
		Content: ui.View(func(c *ui.Context) {
			doc.Render(c, "todo")
		}),
	})

	w.Show()
	mygo.App.Run()
}
