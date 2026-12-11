package render

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/xuejike/mygo-dsl/internal/expr"
	"github.com/xuejike/mygo-dsl/internal/parser"
)

// ScopeActions 是 Scope(id) 返回的上下文可选实现的接口：
// 组件实例自己的动作。handled 为 false 表示该动作不属于组件，交给外层 resolver。
type ScopeActions interface {
	CallScopeAction(name string, args []any) (handled bool, err error)
}

// ScopeFields 是 Scope(id) 返回的上下文可选实现的接口：组件实例自己的可写字段（v-model 用）。
type ScopeFields interface {
	SetScopeField(name string, val any) (handled bool, err error)
}

// scopedInstance 记录一个 logic 组件实例的生命周期状态。
type scopedInstance struct {
	resolver ScopedResolver
	props    map[string]any
}

// scopedState 保存每个视图下 logic 组件实例的挂载状态。
type scopedState struct {
	instances map[string]map[string]*scopedInstance // 视图名 -> 实例 id -> 实例
	seen      map[string]bool                       // 本帧出现过的实例 id（当前视图）
	complete  bool                                  // 本帧是否完整渲染（中途 panic 时不卸载实例）
}

// scopedResolverView 把组件实例作用域叠加在外层 resolver 之上：
// 先查实例作用域，查不到再回退外层。
type scopedResolverView struct {
	outer Resolver
	scope expr.Context
}

func (s *scopedResolverView) GetVar(name string) (any, bool) {
	if v, ok := s.scope.GetVar(name); ok {
		return v, true
	}
	return s.outer.GetVar(name)
}

func (s *scopedResolverView) CallFunc(name string, args []any) (any, error) {
	// 实例作用域没有该函数时 CallFunc 返回 error，此时回退外层
	if v, err := s.scope.CallFunc(name, args); err == nil {
		return v, nil
	}
	return s.outer.CallFunc(name, args)
}

func (s *scopedResolverView) CallAction(name string, args []any) error {
	if sa, ok := s.scope.(ScopeActions); ok {
		if handled, err := sa.CallScopeAction(name, args); handled {
			return err
		}
	}
	return s.outer.CallAction(name, args)
}

func (s *scopedResolverView) SetField(name string, val any) error {
	if sf, ok := s.scope.(ScopeFields); ok {
		if handled, err := sf.SetScopeField(name, val); handled {
			return err
		}
	}
	return s.outer.SetField(name, val)
}

// instanceID 生成 logic 组件实例 id：视图名 + 源码位置 + v-for 下标路径。
func (r *Renderer) instanceID(n *Node) string {
	var b strings.Builder
	b.WriteString(r.currentView)
	b.WriteByte('@')
	b.WriteString(n.Pos.String())
	for _, i := range r.forPath {
		b.WriteByte('/')
		b.WriteString(strconv.Itoa(i))
	}
	return b.String()
}

// beginScopedFrame 在每帧开始时重置"本帧出现"集合。
func (r *Renderer) beginScopedFrame() {
	r.scoped.seen = make(map[string]bool)
	r.scoped.complete = false
}

// endScopedFrame 在每帧结束时卸载本帧未出现的实例。
func (r *Renderer) endScopedFrame() {
	if !r.scoped.complete {
		return
	}
	insts := r.scoped.instances[r.currentView]
	for id, inst := range insts {
		if !r.scoped.seen[id] {
			r.callScoped("Unmount", func() { inst.resolver.Unmount(id) })
			delete(insts, id)
		}
	}
}

// callScoped 调用宿主的生命周期钩子，panic 不应拖垮渲染。
func (r *Renderer) callScoped(what string, fn func()) {
	defer func() {
		if rv := recover(); rv != nil {
			r.logError(parser.Pos{}, fmt.Errorf("ScopedResolver.%s panic: %v", what, rv))
		}
	}()
	fn()
}

// renderLogicComponent 渲染声明了 logic 的模板内组件：
// 首次出现 Mount，props 变化 Props，不再出现 Unmount；
// 组件内的变量、函数、动作、字段优先走实例作用域。
func (r *Renderer) renderLogicComponent(n *Node, props map[string]any, render func()) {
	sr, ok := r.resolver.(ScopedResolver)
	if !ok {
		r.logError(n.Pos, fmt.Errorf("组件 %q 声明了 logic，但当前视图的 Resolver 未实现 ScopedResolver", n.Tag))
		render()
		return
	}
	id := r.instanceID(n)
	if r.scoped.instances == nil {
		r.scoped.instances = make(map[string]map[string]*scopedInstance)
	}
	insts := r.scoped.instances[r.currentView]
	if insts == nil {
		insts = make(map[string]*scopedInstance)
		r.scoped.instances[r.currentView] = insts
	}
	r.scoped.seen[id] = true

	inst := insts[id]
	if inst == nil {
		inst = &scopedInstance{resolver: sr}
		insts[id] = inst
		r.callScoped("Mount", func() { sr.Mount(id) })
	}
	if inst.props == nil || !reflect.DeepEqual(inst.props, props) {
		inst.props = props
		r.callScoped("Props", func() { sr.Props(id, props) })
	}

	var scope expr.Context
	r.callScoped("Scope", func() { scope = sr.Scope(id) })
	if scope == nil {
		render()
		return
	}
	outer := r.resolver
	r.resolver = &scopedResolverView{outer: outer, scope: scope}
	defer func() { r.resolver = outer }()
	render()
}
