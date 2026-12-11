package render

// OwnerResolver 组件独立 ViewModel 的 resolver：Owns 报告名字（字段/函数/动作）是否属于本组件，
// 不属于的名字回落到外层 resolver（外层组件或视图 ViewModel、Host）。
type OwnerResolver interface {
	Resolver
	Owns(name string) bool
}

// SetComponentResolvers 设置模板组件的独立 resolver（组件名 -> resolver，组件名不含命名空间前缀）。
func (r *Renderer) SetComponentResolvers(m map[string]OwnerResolver) {
	r.componentResolvers = m
}

// componentResolverView 组件内的名字解析：先查组件自己的 ViewModel，查不到再回落外层。
type componentResolverView struct {
	inner OwnerResolver
	outer Resolver
}

func (v *componentResolverView) GetVar(name string) (any, bool) {
	if v.inner.Owns(name) {
		if val, ok := v.inner.GetVar(name); ok {
			return val, true
		}
	}
	return v.outer.GetVar(name)
}

func (v *componentResolverView) CallFunc(name string, args []any) (any, error) {
	if v.inner.Owns(name) {
		return v.inner.CallFunc(name, args)
	}
	return v.outer.CallFunc(name, args)
}

func (v *componentResolverView) CallAction(name string, args []any) error {
	if v.inner.Owns(name) {
		return v.inner.CallAction(name, args)
	}
	return v.outer.CallAction(name, args)
}

func (v *componentResolverView) SetField(name string, val any) error {
	if v.inner.Owns(name) {
		return v.inner.SetField(name, val)
	}
	return v.outer.SetField(name, val)
}

// GetField 返回字段指针（v-model / ListState 等），按所属层取。
func (v *componentResolverView) GetField(name string) any {
	if v.inner.Owns(name) {
		return fieldPtrOf(v.inner, name)
	}
	return fieldPtrOf(v.outer, name)
}

// enterComponentResolver 进入绑定了独立 ViewModel 的模板组件时切换 resolver，返回恢复函数。
func (r *Renderer) enterComponentResolver(n *Node) func() {
	inner, ok := r.componentResolvers[n.TemplateName]
	if !ok || inner == nil {
		return func() {}
	}
	outer := r.resolver
	r.resolver = &componentResolverView{inner: inner, outer: outer}
	return func() { r.resolver = outer }
}
