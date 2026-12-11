package dsl

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/viewmodel"
)

// 记录生命周期调用的 ScopedResolver 实现。
type lifecycleResolver struct {
	*viewmodel.MockResolver
	show   bool
	events []string
	props  []map[string]any
}

func (r *lifecycleResolver) GetVar(name string) (any, bool) {
	if name == "show" {
		return r.show, true
	}
	return r.MockResolver.GetVar(name)
}
func (r *lifecycleResolver) Mount(id string)   { r.events = append(r.events, "mount") }
func (r *lifecycleResolver) Unmount(id string) { r.events = append(r.events, "unmount") }
func (r *lifecycleResolver) Props(id string, p map[string]any) {
	r.events = append(r.events, "props")
	r.props = append(r.props, p)
}
func (r *lifecycleResolver) Scope(id string) expr.Context { return scopeCtx{} }

type scopeCtx struct{}

func (scopeCtx) GetVar(name string) (any, bool) {
	if name == "count" {
		return 42, true
	}
	return nil, false
}
func (scopeCtx) CallFunc(name string, args []any) (any, error) { return nil, errNoFunc }

var errNoFunc = &scopeErr{"无此函数"}

type scopeErr struct{ s string }

func (e *scopeErr) Error() string { return e.s }

const logicSrc = `<template name="main">
  <column>
    <todo:counter v-if="show" :label="'hi'" />
  </column>
</template>
<component name="counter" props="label:string" logic>
  <text>{{ label }}-{{ count }}</text>
</component>`

// logic 组件：首次出现 Mount + Props，props 不变不重复回调，消失时 Unmount。
func TestLogicComponentLifecycle(t *testing.T) {
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(logicSrc)}}
	res := &lifecycleResolver{MockResolver: viewmodel.NewMockResolver(), show: true}
	doc, err := Load(fsys, []string{"t.mgv"}, WithNamespace("todo"), WithResolver("main", res))
	if err != nil {
		t.Fatalf("加载失败: %v", err)
	}
	tt := ui.NewTester(func(c *ui.Context) { doc.Render(c, "main") }, 300, 200)
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Access("hi-42"); !ok {
		t.Error("组件应渲染实例作用域变量 count：期望文本 hi-42")
	}
	if got := strings.Join(res.events, ","); got != "mount,props" {
		t.Fatalf("两帧后应只有 mount,props，实际 %s", got)
	}
	if res.props[0]["label"] != "hi" {
		t.Fatalf("props 应含 label=hi，实际 %v", res.props[0])
	}

	res.show = false
	tt.Frame()
	if got := strings.Join(res.events, ","); got != "mount,props,unmount" {
		t.Fatalf("消失后应 unmount，实际 %s", got)
	}

	res.show = true
	tt.Frame()
	if got := strings.Join(res.events, ","); got != "mount,props,unmount,mount,props" {
		t.Fatalf("再次出现应重新 mount，实际 %s", got)
	}
}

// 使用 logic 组件但视图 Resolver 未实现 ScopedResolver 时加载报错，未使用的视图不受影响。
func TestLogicComponentOnlyChecksUsingViews(t *testing.T) {
	src := logicSrc + `
<template name="other"><text>plain</text></template>`
	fsys := fstest.MapFS{"t.mgv": {Data: []byte(src)}}
	res := &lifecycleResolver{MockResolver: viewmodel.NewMockResolver(), show: true}
	_, err := Load(fsys, []string{"t.mgv"}, WithNamespace("todo"),
		WithResolver("main", res), WithResolver("other", viewmodel.NewMockResolver()))
	if err != nil {
		t.Fatalf("other 视图未使用 logic 组件，不应报错: %v", err)
	}
}
