// Package main 合并所有示例为一个统一入口，通过命令行参数选择示例
package main

import (
	"embed"
	"flag"
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl"
)

//go:embed views/*.mgv
var viewsFS embed.FS

// ========== Settings ViewModel ==========

type SettingsVM struct {
	AppName   string `mgv:"appName"`
	AutoStart bool   `mgv:"autoStart"`
	Theme     string `mgv:"theme"`

	NotifyEmail bool `mgv:"notifyEmail"`
	NotifySMS   bool `mgv:"notifySMS"`
	NotifyPush  bool `mgv:"notifyPush"`

	ShareData bool `mgv:"shareData"`
	Analytics bool `mgv:"analytics"`

	Saved bool `mgv:"saved"`
}

func (vm *SettingsVM) IsLight() bool    { return vm.Theme == "light" }
func (vm *SettingsVM) IsDark() bool     { return vm.Theme == "dark" }
func (vm *SettingsVM) IsAuto() bool     { return vm.Theme == "auto" }
func (vm *SettingsVM) SetThemeLight()   { vm.Theme = "light" }
func (vm *SettingsVM) SetThemeDark()    { vm.Theme = "dark" }
func (vm *SettingsVM) SetThemeAuto()    { vm.Theme = "auto" }
func (vm *SettingsVM) Save()            { vm.Saved = true; log.Printf("设置已保存: %+v", vm) }
func (vm *SettingsVM) Reset() {
	vm.AppName = "My App"
	vm.AutoStart = false
	vm.Theme = "light"
	vm.NotifyEmail = true
	vm.NotifySMS = false
	vm.NotifyPush = true
	vm.ShareData = false
	vm.Analytics = true
	vm.Saved = false
	log.Println("设置已重置")
}
func (vm *SettingsVM) Cancel() { log.Println("取消保存"); vm.Saved = false }

// ========== Showcase ViewModel ==========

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
	Age         float64 `mgv:"age"`
	Score       float64 `mgv:"score"`
	Agree       bool   `mgv:"agree"`
	Gender      string `mgv:"gender"`
	City        string `mgv:"city"`
	Tags        string `mgv:"tags"`
	AutoStart   bool   `mgv:"autoStart"`
	NotifyEmail bool   `mgv:"notifyEmail"`
	NotifySMS   bool   `mgv:"notifySMS"`
	ThemeIndex  int    `mgv:"themeIndex"`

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
	CurrentTab      int     `mgv:"currentTab"`
	ShowModal       bool    `mgv:"showModal"`
	ShowDialog      bool    `mgv:"showDialog"`
	ShowPopover     bool    `mgv:"showPopover"`
	SidebarOpen     bool    `mgv:"sidebarOpen"`
	AccordionIdx    int     `mgv:"accordionIdx"`
	SplitSize       float64 `mgv:"splitSize"`
	CollapsibleOpen bool    `mgv:"collapsibleOpen"`

	// 手风琴各节展开状态
	Acc1Open bool `mgv:"acc1Open"`
	Acc2Open bool `mgv:"acc2Open"`
	Acc3Open bool `mgv:"acc3Open"`

	// 导航与树
	TreeDocOpen bool   `mgv:"treeDocOpen"`
	TreeSrcOpen bool   `mgv:"treeSrcOpen"`
	NavKey      string `mgv:"navKey"`
	CrumbIdx    int    `mgv:"crumbIdx"`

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
func (vm *ShowcaseVM) TogglePopover()      { vm.ShowPopover = !vm.ShowPopover }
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

// UserCell 返回用户表格第 row 行第 col 列的显示文本
func (vm *ShowcaseVM) UserCell(row, col int) string {
	if row < 0 || row >= len(vm.Users) {
		return ""
	}
	u := vm.Users[row]
	switch col {
	case 0:
		return u.Name
	case 1:
		return fmt.Sprint(u.Age)
	case 2:
		return u.Email
	case 3:
		return vm.GetStatus(u.Active)
	}
	return ""
}
func (vm *ShowcaseVM) IsEven(n int) bool {
	return n % 2 == 0
}

func (vm *ShowcaseVM) GetStatus(active bool) string {
	if active {
		return "活跃"
	}
	return "未激活"
}

// ========== Todo ViewModel ==========

type TodoItem struct {
	Text     string
	Done     bool
	Priority string
}

type TodoVM struct {
	Items   []TodoItem `mgv:"items"`
	NewTodo string     `mgv:"newTodo"`
	Filter  string     `mgv:"filter"`
}

func (vm *TodoVM) IsFilterAll() bool       { return vm.Filter == "all" || vm.Filter == "" }
func (vm *TodoVM) IsFilterActive() bool    { return vm.Filter == "active" }
func (vm *TodoVM) IsFilterCompleted() bool { return vm.Filter == "completed" }
func (vm *TodoVM) SetFilterAll()           { vm.Filter = "all" }
func (vm *TodoVM) SetFilterActive()        { vm.Filter = "active" }
func (vm *TodoVM) SetFilterCompleted()     { vm.Filter = "completed" }

func (vm *TodoVM) AddTodo() {
	if vm.NewTodo == "" {
		return
	}
	vm.Items = append(vm.Items, TodoItem{Text: vm.NewTodo, Done: false, Priority: "medium"})
	vm.NewTodo = ""
	log.Printf("添加待办: %s", vm.Items[len(vm.Items)-1].Text)
}

func (vm *TodoVM) RemoveItem(index int) {
	if index >= 0 && index < len(vm.Items) {
		vm.Items = append(vm.Items[:index], vm.Items[index+1:]...)
	}
}

func (vm *TodoVM) ToggleItem(index int) {
	if index >= 0 && index < len(vm.Items) {
		vm.Items[index].Done = !vm.Items[index].Done
	}
}

func (vm *TodoVM) ClearCompleted() {
	var remaining []TodoItem
	for _, item := range vm.Items {
		if !item.Done {
			remaining = append(remaining, item)
		}
	}
	vm.Items = remaining
}

func (vm *TodoVM) GetRemainingCount() int {
	count := 0
	for _, item := range vm.Items {
		if !item.Done {
			count++
		}
	}
	return count
}

type TodoRow struct {
	Index    int
	Text     string
	Done     bool
	Priority string
}

func (vm *TodoVM) GetFilteredItems() []TodoRow {
	var rows []TodoRow
	for i, item := range vm.Items {
		keep := vm.Filter == "all" || vm.Filter == "" ||
			(vm.Filter == "active" && !item.Done) ||
			(vm.Filter == "completed" && item.Done)
		if keep {
			rows = append(rows, TodoRow{Index: i, Text: item.Text, Done: item.Done, Priority: item.Priority})
		}
	}
	return rows
}

// ========== 入口 ==========

func main() {
	// 命令行参数选择示例
	example := flag.String("example", "showcase", "要运行的示例：test, settings, showcase, todo")
	flag.Parse()

	// 创建 Host 并注册内置函数和图标
	host := dsl.NewHost()
	host.RegisterBuiltinFunctions()
	host.Icon("search", ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.35-4.35"/></svg>`)))
	host.Icon("close", ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>`)))
	host.Icon("menu", ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><line x1="4" x2="20" y1="12" y2="12"/><line x1="4" x2="20" y1="6" y2="6"/><line x1="4" x2="20" y1="18" y2="18"/></svg>`)))

	// 加载文档
	var doc *dsl.Document
	var err error

	switch *example {
	case "test":
		doc, err = dsl.Load(viewsFS, []string{"views/test.mgv"},
			dsl.WithHost(host),
			dsl.WithViewModel("test", &struct{}{}),
		)
	case "settings":
		vm := &SettingsVM{
			AppName:     "My App",
			AutoStart:   false,
			Theme:       "light",
			NotifyEmail: true,
			NotifySMS:   false,
			NotifyPush:  true,
			ShareData:   false,
			Analytics:   true,
		}
		doc, err = dsl.Load(viewsFS, []string{"views/settings.mgv"},
			dsl.WithHost(host),
			dsl.WithViewModel("settings", vm),
		)
	case "todo":
		vm := &TodoVM{
			Items: []TodoItem{
				{Text: "学习 mygo-dsl", Done: false, Priority: "high"},
				{Text: "编写示例代码", Done: false, Priority: "high"},
				{Text: "测试所有组件", Done: false, Priority: "medium"},
				{Text: "写文档", Done: true, Priority: "low"},
			},
			NewTodo: "",
			Filter:  "all",
		}
		doc, err = dsl.Load(viewsFS, []string{"views/todo.mgv"},
			dsl.WithHost(host),
			dsl.WithViewModel("todo", vm),
		)
	default: // showcase
		vm := &ShowcaseVM{
			Title:       "mygo-dsl 组件展示",
			Count:       42,
			Price:       99.99,
			IsActive:    true,
			Description: "这是一个展示所有组件和功能的完整示例",
			Username:    "demo",
			Password:    "",
			Email:       "demo@example.com",
			Age:         25.0,
			Score:       80.0,
			Agree:       false,
			Gender:      "male",
			City:        "beijing",
			Tags:        "",
			AutoStart:   true,
			NotifyEmail: true,
			NotifySMS:   false,
			ThemeIndex:  0,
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
			CurrentTab:      0,
			ShowModal:       false,
			ShowDialog:      false,
			ShowPopover:     false,
			SidebarOpen:     true,
			AccordionIdx:    0,
			SplitSize:       30,
			CollapsibleOpen: false,
			SearchQuery:  "",
			NavKey:       "intro",
			Acc1Open:     true,
			Progress:     0.65,
		}
		doc, err = dsl.Load(viewsFS, []string{"views/showcase.mgv"},
			dsl.WithHost(host),
			dsl.WithViewModel("showcase", vm),
		)
	}
	if err != nil {
		log.Fatal(err)
	}

	// 在 App.WhenReady 中创建窗口
	var w *mygo.Window
	mygo.App.WhenReady(func() {
		switch *example {
		case "test":
			w = mygo.NewWindow(mygo.WindowOptions{
				Title:  "测试渲染",
				Width:  400,
				Height: 300,
				Content: ui.View(func(c *ui.Context) {
					doc.Render(c, "test")
				}),
			})
		case "settings":
			w = mygo.NewWindow(mygo.WindowOptions{
				Title:  "设置",
				Width:  600,
				Height: 500,
				Content: ui.View(func(c *ui.Context) {
					doc.Render(c, "settings")
				}),
			})
		case "todo":
			w = mygo.NewWindow(mygo.WindowOptions{
				Title:  "待办事项",
				Width:  500,
				Height: 600,
				Content: ui.View(func(c *ui.Context) {
					doc.Render(c, "todo")
				}),
			})
		default: // showcase
			w = mygo.NewWindow(mygo.WindowOptions{
				Title:  "mygo-dsl 组件展示",
				Width:  1200,
				Height: 800,
				Content: ui.View(func(c *ui.Context) {
					doc.Render(c, "showcase")
				}),
			})
		}
		w.Show()
	})

	mygo.App.Run()
}
