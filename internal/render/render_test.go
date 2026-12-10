package render

import (
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/parser"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

func TestRenderColumn(t *testing.T) {
	input := `<template name="test">
  <column padding="16" gap="12">
    <text>hello</text>
    <text>world</text>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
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

	// 使用 ui.Tester 测试渲染
	view := func(c *ui.Context) {
		renderer.Render(c, "test")
	}
	tt := ui.NewTester(view, 400, 300)
	_ = tt
}

func TestRenderVIf(t *testing.T) {
	input := `<template name="test">
  <column>
    <text v-if="show">visible</text>
    <text v-else>hidden</text>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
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
	_ = tt
}

func TestRenderVFor(t *testing.T) {
	input := `<template name="test">
  <column>
    <row v-for="i in items">
      <text>item</text>
    </row>
  </column>
</template>`

	tpls, _, _, errs := parser.Parse("test.mgv", []byte(input))
	if len(errs) > 0 {
		t.Fatalf("解析错误: %v", errs)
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
	_ = tt
}

// convertNode 将 parser.Node 转换为 render.Node（简化版）
func convertNode(n *parser.Node) *Node {
	if n == nil {
		return nil
	}
	rn := &Node{
		Pos:  n.Pos,
		Tag:  n.Tag,
		Text: n.Text,
	}
	rn.Attrs = make(map[string]*Attr)
	for _, a := range n.Attrs {
		ra := &Attr{
			Pos:       a.Pos,
			Name:      a.Name,
			Value:     a.Value,
			IsDynamic: a.IsDynamic,
			IsEvent:   a.IsEvent,
		}
		if a.IsDynamic {
			// 编译表达式
			// 简化：这里不实际编译
		}
		rn.Attrs[a.Name] = ra
	}
	for _, child := range n.Children {
		rn.Children = append(rn.Children, convertNode(child))
	}
	return rn
}

// 确保 fstest 被使用
var _ = fstest.MapFS{}
