// Package main 展示 mygo-dsl 所有组件和功能的完整示例
package main

import (
	"embed"
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
)

//go:embed views/*.mgv
var viewsFS embed.FS

// ShowcaseVM 展示所有功能的 ViewModel
type ShowcaseVM struct {
	// 基础类型
	Title       string  `mgv:"title"`
	Count       int     `mgv:"count"`
	Price       float64 `mgv:"price"`
	IsActive    bool    `mgv:"isActive"`
	Description string  `mgv:"description"`

	// 表单相关
	Username    string `mgv:"username"`
	Password    string `mgv:"password"`
	Email       string `mgv:"email"`
	Age         int    `mgv:"age"`
	Score       int    `mgv:"score"`
	Agree       bool   `mgv:"agree"`
	Gender      string `mgv:"gender"`
	City        string `mgv:"city"`
	Tags        string `mgv:"tags"`
	AutoStart   bool   `mgv:"autoStart"`
	NotifyEmail bool   `mgv:"notifyEmail"`
	NotifySMS   bool   `mgv:"notifySMS"`
	Theme       string `mgv:"theme"`

	// 列表数据
	Items       []Item   `mgv:"items"`
	SelectedIdx int      `mgv:"selectedIdx"`
	Fruits      []string `mgv:"fruits"`
	Numbers     []int    `mgv:"numbers"`

	// 树形数据
	TreeData []TreeNode `mgv:"treeData"`

	// 表格数据
	Users []User `mgv:"users"`

	// 状态
	CurrentTab   int  `mgv:"currentTab"`
	ShowModal    bool `mgv:"showModal"`
	ShowDialog   bool `mgv:"showDialog"`
	ShowPopover  bool `mgv:"showPopover"`
	SidebarOpen  bool `mgv:"sidebarOpen"`
	AccordionIdx int  `mgv:"accordionIdx"`

	// 搜索
	SearchQuery string `mgv:"searchQuery"`

	// 进度
	Progress float64 `mgv:"progress"`
}

// Item 列表项
type Item struct {
	Name  string
	Price float64
}

// TreeNode 树节点
type TreeNode struct {
	Label    string
	Expanded bool
	Children []TreeNode
}

// User 用户数据
type User struct {
	Name   string
	Age    int
	Email  string
	Active bool
}

// 动作方法
func (vm *ShowcaseVM) Increment()          { vm.Count++ }
func (vm *ShowcaseVM) Decrement()          { vm.Count-- }
func (vm *ShowcaseVM) Reset()              { vm.Count = 0 }
func (vm *ShowcaseVM) ToggleActive()       { vm.IsActive = !vm.IsActive }
func (vm *ShowcaseVM) Save()               { log.Printf("保存: %s", vm.Username) }
func (vm *ShowcaseVM) Cancel()             { log.Println("取消") }
func (vm *ShowcaseVM) Submit()             { log.Printf("提交: %+v", vm) }
func (vm *ShowcaseVM) OpenModal()          { vm.ShowModal = true }
func (vm *ShowcaseVM) CloseModal()         { vm.ShowModal = false }
func (vm *ShowcaseVM) OpenDialog()         { vm.ShowDialog = true }
func (vm *ShowcaseVM) CloseDialog()        { vm.ShowDialog = false }
func (vm *ShowcaseVM) ToggleSidebar()      { vm.SidebarOpen = !vm.SidebarOpen }
func (vm *ShowcaseVM) Search()             { log.Printf("搜索: %s", vm.SearchQuery) }
func (vm *ShowcaseVM) ClearSearch()        { vm.SearchQuery = "" }
func (vm *ShowcaseVM) SelectFruit()        { log.Printf("选择水果: %s", vm.Tags) }
func (vm *ShowcaseVM) OnItemsChanged()     { log.Printf("列表变化: %d 项", len(vm.Items)) }
func (vm *ShowcaseVM) OnTabChanged()       { log.Printf("切换到标签: %d", vm.CurrentTab) }
func (vm *ShowcaseVM) OnUserSelected()     { log.Printf("选中用户: %d", vm.SelectedIdx) }
func (vm *ShowcaseVM) OnAccordionChanged() { log.Printf("手风琴: %d", vm.AccordionIdx) }

// 函数方法
func (vm *ShowcaseVM) FormatPrice(p float64) string {
	return fmt.Sprintf("¥%.2f", p)
}

func (vm *ShowcaseVM) IsEven(n int) bool {
	return n%2 == 0
}

func (vm *ShowcaseVM) GetStatus(active bool) string {
	if active {
		return "活跃"
	}
	return "未激活"
}

func main() {
	// 创建 ViewModel
	vm := &ShowcaseVM{
		Title:       "mygo-dsl 组件展示",
		Count:       42,
		Price:       99.99,
		IsActive:    true,
		Description: "这是一个展示所有组件和功能的完整示例",
		Username:    "demo",
		Password:    "",
		Email:       "demo@example.com",
		Age:         25,
		Score:       80,
		Agree:       false,
		Gender:      "male",
		City:        "beijing",
		Tags:        "",
		AutoStart:   true,
		NotifyEmail: true,
		NotifySMS:   false,
		Theme:       "dark",
		Items: []Item{
			{Name: "苹果", Price: 5.5},
			{Name: "香蕉", Price: 3.0},
			{Name: "橙子", Price: 4.2},
			{Name: "葡萄", Price: 8.9},
			{Name: "西瓜", Price: 12.0},
		},
		Fruits:  []string{"苹果", "香蕉", "橙子", "葡萄", "西瓜"},
		Numbers: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
		TreeData: []TreeNode{
			{
				Label: "文档", Expanded: true,
				Children: []TreeNode{
					{Label: "README.md"},
					{Label: "CHANGELOG.md"},
				},
			},
			{
				Label: "源码", Expanded: false,
				Children: []TreeNode{
					{Label: "main.go"},
					{Label: "utils.go"},
				},
			},
		},
		Users: []User{
			{Name: "张三", Age: 28, Email: "zhang@example.com", Active: true},
			{Name: "李四", Age: 32, Email: "li@example.com", Active: false},
			{Name: "王五", Age: 25, Email: "wang@example.com", Active: true},
		},
		CurrentTab:   0,
		ShowModal:    false,
		ShowDialog:   false,
		ShowPopover:  false,
		SidebarOpen:  true,
		AccordionIdx: 0,
		SearchQuery:  "",
		Progress:     0.65,
	}

	// 创建 Host
	host := dsl.NewHost()
	host.RegisterBuiltinFunctions()

	// 注册图标
	host.Icon("search", ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/></svg>`)))
	host.Icon("close", ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`)))
	host.Icon("menu", ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="18" y2="18"/></svg>`)))

	// 加载文档
	doc, err := dsl.Load(viewsFS, []string{"views/showcase.mgv"},
		dsl.WithHost(host),
		dsl.WithViewModel("showcase", vm),
	)
	if err != nil {
		log.Fatal(err)
	}

	// 创建窗口
	w := mygo.NewWindow(mygo.WindowOptions{
		Title:  "mygo-dsl 组件展示",
		Width:  1200,
		Height: 800,
		Content: ui.View(func(c *ui.Context) {
			doc.Render(c, "showcase")
		}),
	})

	w.Show()
	mygo.App.Run()
}
