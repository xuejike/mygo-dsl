package render

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/schema"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// stubResolver 是 Resolver 模式的测试替身：记录 SetField 回写。
type stubResolver struct {
	vars map[string]any
	set  map[string]any
}

func (s *stubResolver) GetVar(name string) (any, bool) {
	v, ok := s.vars[name]
	return v, ok
}

func (s *stubResolver) CallFunc(name string, args []any) (any, error) {
	return nil, fmt.Errorf("未定义的函数 %q", name)
}

func (s *stubResolver) CallAction(name string, args []any) error { return nil }

func (s *stubResolver) SetField(name string, val any) error {
	if s.set == nil {
		s.set = make(map[string]any)
	}
	s.set[name] = val
	return nil
}

// rangeSpec 声明双 v-model 组件；Render 模拟控件把 low 写为 2（幂等，多帧安全）。
func rangeSpec(tag string) ext.Spec {
	return ext.Spec{
		Tag: tag,
		Models: []ext.Model{
			{Name: "low", Type: ext.ModelFloat},
			{Name: "high", Type: ext.ModelFloat},
		},
		Render: func(c *ui.Context, n *ext.Node) {
			if p, ok := n.ModelPtr("low").(*float64); ok && p != nil {
				*p = 2
			}
		},
	}
}

func specTestRegistry(t *testing.T, ns string, specs ...ext.Spec) *schema.Registry {
	t.Helper()
	if err := ext.ClaimNamespace(ns); err != nil {
		t.Fatal(err)
	}
	reg := schema.NewRegistry()
	for _, s := range specs {
		if err := ext.Define(ns, s); err != nil {
			t.Fatal(err)
		}
		cp := s
		comp := schema.FromSpec(&cp)
		comp.Tag = ns + ":" + s.Tag
		reg.Register(comp)
	}
	return reg
}

func TestSpecResolverWriteback(t *testing.T) {
	reg := specTestRegistry(t, "rwtest", rangeSpec("range"))
	res := &stubResolver{vars: map[string]any{"lo": 1.0, "hi": 9.0}}
	root := &Node{
		Tag:   "rwtest:range",
		Attrs: map[string]*Attr{},
		VModels: []*VModelBinding{
			{Name: "low", Field: "lo"},
			{Name: "high", Field: "hi"},
		},
	}
	views := map[string]*View{"v": {Name: "v", Root: root}}
	r := New(views, nil, reg, res, HostAccess{}, nil)
	tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 100)
	tt.Frame()

	if got, ok := res.set["lo"]; !ok || got != 2.0 {
		t.Errorf("low 应回写 2.0，得到 %v (ok=%v)", got, ok)
	}
	if _, ok := res.set["hi"]; ok {
		t.Error("high 未变化，不应回写")
	}
}

// vmRange 是 ViewModel 模式测试结构体。
type vmRange struct {
	Low  float64
	High float64
}

func TestSpecViewModelDirectPtr(t *testing.T) {
	reg := specTestRegistry(t, "vmtest", rangeSpec("range"))
	vm := &vmRange{Low: 1, High: 9}
	b, errs := viewmodel.Bind(vm, "v")
	if len(errs) > 0 {
		t.Fatalf("绑定失败: %v", errs)
	}
	root := &Node{
		Tag:   "vmtest:range",
		Attrs: map[string]*Attr{},
		VModels: []*VModelBinding{
			{Name: "low", Field: "low"},
			{Name: "high", Field: "high"},
		},
	}
	views := map[string]*View{"v": {Name: "v", Root: root}}
	r := New(views, nil, reg, b, HostAccess{}, nil)
	tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 100)
	tt.Frame()

	// ViewModel 模式直接传字段指针：控件修改立即生效，无需回写
	if vm.Low != 2 {
		t.Errorf("Low = %v，期望 2（指针直连）", vm.Low)
	}
	if vm.High != 9 {
		t.Errorf("High = %v，期望保持 9", vm.High)
	}
}

func TestSpecTimeModelConversion(t *testing.T) {
	spec := ext.Spec{
		Tag:    "clock",
		Models: []ext.Model{{Type: ext.ModelTime}},
		Render: func(c *ui.Context, n *ext.Node) {
			if p, ok := n.ModelPtr().(*time.Time); ok && p != nil {
				*p = p.Add(time.Hour)
			}
		},
	}
	reg := specTestRegistry(t, "timetest", spec)
	res := &stubResolver{vars: map[string]any{"at": "2026-01-02T15:04:05Z"}}
	root := &Node{
		Tag:     "timetest:clock",
		Attrs:   map[string]*Attr{},
		VModels: []*VModelBinding{{Field: "at"}},
	}
	views := map[string]*View{"v": {Name: "v", Root: root}}
	r := New(views, nil, reg, res, HostAccess{}, nil)
	tt := ui.NewTester(func(c *ui.Context) { r.Render(c, "v") }, 200, 100)
	tt.Frame()

	got, ok := res.set["at"].(string)
	if !ok {
		t.Fatalf("时间应回写 RFC3339 字符串，得到 %T", res.set["at"])
	}
	want := "2026-01-02T16:04:05Z"
	if got != want {
		t.Errorf("回写 = %q，期望 %q", got, want)
	}
}
