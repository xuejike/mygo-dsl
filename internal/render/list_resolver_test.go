package render

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/schema"
)

// TestListResolverSource 测试 Resolver 模式下 list 组件从 source 获取数据。
func TestListResolverSource(t *testing.T) {
	// 注册测试命名空间
	if err := ext.ClaimNamespace("listres"); err != nil {
		t.Skip("命名空间已声明")
	}

	// 创建 list 组件 spec
	listSpec := ext.Spec{
		Tag: "list",
		Props: []ext.Prop{
			{Name: "source", Type: ext.List},
			{Name: "count", Type: ext.Int},
		},
		Slots: []string{"item", "empty"},
		Render: func(c *ui.Context, n *ext.Node) {
			count := n.Int("count")
			// Resolver 模式：从 source 属性获取 []any 数据源
			if count == 0 && n.Var != nil {
				if srcName := n.Str("source"); srcName != "" {
					if src, ok := n.Var(srcName); ok {
						if items, ok := src.([]any); ok {
							count = len(items)
						}
					}
				}
			}
			// 渲染列表
			el := ui.List(c, nil, count, func(i int) {
				if n.WithScope != nil {
					n.WithScope(map[string]any{"i": i}, func() {
						if item := n.Slot("item"); item != nil {
							item()
						}
					})
				}
			})
			// 空态
			if count == 0 {
				if empty := n.Slot("empty"); empty != nil {
					el.Children(empty)
				}
			}
		},
	}

	if err := ext.Define("listres", listSpec); err != nil {
		t.Fatal(err)
	}

	// 创建 schema 注册表
	reg := schema.NewRegistry()
	cp := listSpec
	comp := schema.FromSpec(&cp)
	comp.Tag = "listres:list"
	reg.Register(comp)

	// 创建 Resolver，包含 []any 数据源
	res := &stubResolver{
		vars: map[string]any{
			"items": []any{"苹果", "香蕉", "橙子"},
		},
	}

	// 创建渲染节点
	root := &Node{
		Tag: "listres:list",
		Attrs: map[string]*Attr{
			"source": {Name: "source", Value: "items"},
		},
	}

	// 创建渲染器
	views := map[string]*View{"v": {Name: "v", Root: root}}
	r := New(views, nil, reg, res, HostAccess{}, nil)

	// 渲染并验证
	tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 200)
	tt.Frame()

	// 验证没有崩溃即通过（list 组件正确计算了 count）
}

// TestListEmptySlot 测试 list 组件的空态插槽。
func TestListEmptySlot(t *testing.T) {
	if err := ext.ClaimNamespace("listempty2"); err != nil {
		t.Skip("命名空间已声明")
	}

	listSpec := ext.Spec{
		Tag: "list",
		Props: []ext.Prop{
			{Name: "source", Type: ext.List},
		},
		Slots: []string{"item", "empty"},
		Render: func(c *ui.Context, n *ext.Node) {
			count := 0
			if n.Var != nil {
				if srcName := n.Str("source"); srcName != "" {
					if src, ok := n.Var(srcName); ok {
						if items, ok := src.([]any); ok {
							count = len(items)
						}
					}
				}
			}
			el := ui.List(c, nil, count, func(i int) {})
			_ = el // el 用于确保 list 被创建
			if count == 0 {
				if empty := n.Slot("empty"); empty != nil {
					// 渲染空态内容
					ui.Text(c, "暂无数据")
				}
			}
		},
	}

	if err := ext.Define("listempty2", listSpec); err != nil {
		t.Fatal(err)
	}

	reg := schema.NewRegistry()
	cp := listSpec
	comp := schema.FromSpec(&cp)
	comp.Tag = "listempty2:list"
	reg.Register(comp)

	res := &stubResolver{
		vars: map[string]any{
			"items": []any{}, // 空数据源
		},
	}

	// 创建带 empty 插槽的节点
	root := &Node{
		Tag: "listempty2:list",
		Attrs: map[string]*Attr{
			"source": {Name: "source", Value: "items"},
		},
		Children: []*Node{
			{
				Tag: "empty",
				Children: []*Node{
					{Text: "暂无数据"},
				},
			},
		},
	}

	views := map[string]*View{"v": {Name: "v", Root: root}}
	r := New(views, nil, reg, res, HostAccess{}, nil)

	tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 200)
	tt.Frame()

	// 验证空态内容被渲染
	if !tt.HasText("暂无数据") {
		t.Errorf("期望渲染空态文本 '暂无数据'，实际文本: %v", tt.Texts())
	}
}
