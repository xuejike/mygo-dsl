package render

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// BenchmarkResolverVsViewModel 比较 Resolver 模式和 ViewModel 模式的帧耗时。
func BenchmarkResolverVsViewModel(b *testing.B) {
	// 注册测试命名空间
	if err := ext.ClaimNamespace("bench"); err != nil {
		b.Skip("命名空间已声明")
	}

	// 创建简单的文本组件
	textSpec := ext.Spec{
		Tag: "text",
		Props: []ext.Prop{
			{Name: "content", Type: ext.String},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			ui.Text(c, n.Str("content"))
		},
	}

	if err := ext.Define("bench", textSpec); err != nil {
		b.Fatal(err)
	}

	reg := schema.NewRegistry()
	cp := textSpec
	comp := schema.FromSpec(&cp)
	comp.Tag = "bench:text"
	reg.Register(comp)

	b.Run("Resolver", func(b *testing.B) {
		res := &stubResolver{
			vars: map[string]any{
				"msg": "Hello, World!",
			},
		}

		root := &Node{
			Tag: "bench:text",
			Attrs: map[string]*Attr{
				"content": {Name: "content", Value: "Hello, World!"},
			},
		}

		views := map[string]*View{"v": {Name: "v", Root: root}}
		r := New(views, nil, reg, res, HostAccess{}, nil)
		tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 100)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tt.Frame()
		}
	})

	b.Run("ViewModel", func(b *testing.B) {
		type VM struct {
			Msg string
		}
		vm := &VM{Msg: "Hello, World!"}

		binding, errs := viewmodel.Bind(vm, "v")
		if len(errs) > 0 {
			b.Fatal(errs)
		}

		root := &Node{
			Tag: "bench:text",
			Attrs: map[string]*Attr{
				"content": {Name: "content", Value: "Hello, World!"},
			},
		}

		views := map[string]*View{"v": {Name: "v", Root: root}}
		r := New(views, nil, reg, binding, HostAccess{}, nil)
		tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 100)

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			tt.Frame()
		}
	})
}

// BenchmarkResolverWriteback 测试 Resolver 模式 v-model 回写的性能。
func BenchmarkResolverWriteback(b *testing.B) {
	if err := ext.ClaimNamespace("benchwb"); err != nil {
		b.Skip("命名空间已声明")
	}

	inputSpec := ext.Spec{
		Tag: "input",
		Models: []ext.Model{
			{Name: "", Type: ext.ModelString},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			if p, ok := n.ModelPtr().(*string); ok && p != nil {
				*p = "updated"
			}
		},
	}

	if err := ext.Define("benchwb", inputSpec); err != nil {
		b.Fatal(err)
	}

	reg := schema.NewRegistry()
	cp := inputSpec
	comp := schema.FromSpec(&cp)
	comp.Tag = "benchwb:input"
	reg.Register(comp)

	res := &stubResolver{
		vars: map[string]any{
			"value": "initial",
		},
	}

	root := &Node{
		Tag:     "benchwb:input",
		Attrs:   map[string]*Attr{},
		VModels: []*VModelBinding{{Field: "value"}},
	}

	views := map[string]*View{"v": {Name: "v", Root: root}}
	r := New(views, nil, reg, res, HostAccess{}, nil)
	tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 100)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tt.Frame()
	}
}
