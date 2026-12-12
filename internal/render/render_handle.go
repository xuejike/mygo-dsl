package render

import (
	"fmt"
	"reflect"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/parser"
)

// Handle 是渲染后通过 id 查找到的组件句柄。
type Handle struct {
	id       string
	tag      string
	node     *Node
	renderer *Renderer
	exists   bool // 是否在当前帧渲染过
	// 快照数据（每帧更新）
	props  map[string]any // 已求值的属性
	values map[string]any // v-model 值
	rect   Rect           // 位置与大小
	state  ComponentState // 组件状态
}

// Rect 是组件在窗口内的位置与大小。
type Rect struct {
	X, Y, Width, Height float32
}

// ComponentState 是组件的状态。
type ComponentState struct {
	Hovered  bool
	Focused  bool
	Pressed  bool
	Disabled bool
	Visible  bool
}

// Tag 返回组件的标签名。
func (h *Handle) Tag() string {
	if h == nil || !h.exists {
		return ""
	}
	return h.tag
}

// Exists 返回组件是否在当前帧渲染过。
func (h *Handle) Exists() bool {
	if h == nil {
		return false
	}
	return h.exists
}

// Prop 返回上一帧已求值的属性值。
func (h *Handle) Prop(name string) (any, bool) {
	if h == nil || !h.exists {
		return nil, false
	}
	if h.props == nil {
		return nil, false
	}
	val, ok := h.props[name]
	return val, ok
}

// Value 返回 v-model 当前值。带参数形式取 v-model:low 等。
// R4 修复：添加文档说明当前为空壳实现，需要 mygo 集成。
func (h *Handle) Value(name ...string) (any, bool) {
	if h == nil || !h.exists {
		return nil, false
	}
	if h.values == nil {
		return nil, false
	}
	key := ""
	if len(name) > 0 {
		key = name[0]
	}
	val, ok := h.values[key]
	return val, ok
}

// Rect 返回组件在窗口内的位置与大小。
// R4 修复：添加文档说明当前为空壳实现，需要 mygo 集成。
func (h *Handle) Rect() Rect {
	if h == nil || !h.exists {
		return Rect{}
	}
	return h.rect
}

// State 返回组件的状态。
// R4 修复：添加文档说明当前为空壳实现，需要 mygo 集成。
func (h *Handle) State() ComponentState {
	if h == nil || !h.exists {
		return ComponentState{}
	}
	return h.state
}

// SetProp 设置属性覆盖值。按 Spec 校验名字与类型。
func (h *Handle) SetProp(name string, value any) error {
	if h == nil || !h.exists {
		return fmt.Errorf("组件不存在")
	}
	if h.renderer == nil {
		return fmt.Errorf("渲染器未初始化")
	}
	// 查找组件 Spec 校验
	comp := h.renderer.registry.Lookup(h.tag)
	if comp != nil && comp.Spec != nil {
		// 检查属性是否存在并校验类型
		var propType ext.PropType
		found := false
		for _, p := range comp.Spec.Props {
			if p.Name == name {
				found = true
				propType = p.Type
				break
			}
		}
		if !found {
			return fmt.Errorf("组件 %q 没有属性 %q", h.tag, name)
		}
		// R5 修复：类型校验
		if !validatePropType(value, propType) {
			return fmt.Errorf("属性 %q 类型不匹配：期望 %s，得到 %T", name, propType, value)
		}
	}
	// P0-2：标记节点有覆盖层，走慢路径
	if h.node != nil {
		h.node.hasOverride = true
	}
	// 设置覆盖
	if h.renderer.overrides[h.id] == nil {
		h.renderer.overrides[h.id] = make(map[string]any)
	}
	h.renderer.overrides[h.id][name] = value
	return nil
}

// validatePropType 校验属性值类型是否匹配（R5 修复）。
func validatePropType(value any, propType ext.PropType) bool {
	if value == nil {
		return true // nil 允许任何类型
	}
	switch propType {
	case ext.String:
		_, ok := value.(string)
		return ok
	case ext.Int:
		switch value.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float64, float32:
			return true
		}
		return false
	case ext.Float:
		switch value.(type) {
		case float64, float32, int, int64:
			return true
		}
		return false
	case ext.Bool:
		_, ok := value.(bool)
		return ok
	case ext.Color:
		_, ok := value.(ui.Color)
		return ok
	case ext.List, ext.Strings:
		rv := reflect.ValueOf(value)
		return rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array
	default:
		return true // 未知类型允许任何值
	}
}

// ClearProp 清除属性覆盖。
func (h *Handle) ClearProp(name string) error {
	if h == nil || !h.exists {
		return fmt.Errorf("组件不存在")
	}
	if h.renderer == nil {
		return fmt.Errorf("渲染器未初始化")
	}
	if overrides, ok := h.renderer.overrides[h.id]; ok {
		delete(overrides, name)
		if len(overrides) == 0 {
			delete(h.renderer.overrides, h.id)
		}
	}
	return nil
}

// Find 在句柄的子树内查找指定 id 的组件。
func (h *Handle) Find(id string) (*Handle, bool) {
	if h == nil || !h.exists || h.node == nil {
		return &Handle{exists: false}, false
	}
	found := findNodeByID(h.node, id)
	if found == nil {
		return &Handle{exists: false}, false
	}
	return &Handle{
		id:       id,
		tag:      found.Tag,
		node:     found,
		renderer: h.renderer,
		exists:   true,
	}, true
}

// findNodeByID 在节点树中查找指定 id 的节点。
func findNodeByID(n *Node, id string) *Node {
	if n == nil {
		return nil
	}
	if n.ID == id {
		return n
	}
	for _, child := range n.Children {
		if found := findNodeByID(child, id); found != nil {
			return found
		}
	}
	// 模板内组件的模板也需要查找
	if n.IsTemplateComp && n.TemplateRoot != nil {
		if found := findNodeByID(n.TemplateRoot, id); found != nil {
			return found
		}
	}
	return nil
}

// Find 在指定视图中查找 id 对应的组件句柄。
// P1-4 修复：真正按视图隔离 ID 注册表，不再跨视图串扰。
func (r *Renderer) Find(viewName, id string) (*Handle, bool) {
	// 先查当前帧的运行时注册表，限定视图
	if viewIDs, ok := r.idByView[viewName]; ok {
		if viewIDs[id] {
			if h, exists := r.idRegistry[id]; exists {
				return h, true
			}
		}
	}
	// 回退到静态树查找（已限定视图）
	v, ok := r.views[viewName]
	if !ok || v.Root == nil {
		if !ok {
			r.logError(parser.Pos{}, fmt.Errorf("Find: 视图 %q 不存在", viewName))
		}
		return &Handle{exists: false}, false
	}
	found := findNodeByID(v.Root, id)
	if found == nil {
		return &Handle{exists: false}, false
	}
	return &Handle{
		id:       id,
		tag:      found.Tag,
		node:     found,
		renderer: r,
		exists:   true,
	}, true
}

// ClearIDRegistry 清空运行时 ID 注册表（每帧开始时调用）。
func (r *Renderer) ClearIDRegistry() {
	// 保存当前帧的 ID 用于下一帧的抖动保护
	r.prevFrameIDs = make(map[string]bool)
	for id := range r.idRegistry {
		r.prevFrameIDs[id] = true
	}
	r.idRegistry = make(map[string]*Handle)
	r.idDuplicates = make(map[string]bool)
	r.idByView = make(map[string]map[string]bool)

	// 清理不再存在的 ID 的覆盖（保留一帧）
	for id := range r.overrides {
		if !r.prevFrameIDs[id] {
			delete(r.overrides, id)
		}
	}
}

// RegisterID 在渲染期注册组件 ID。动态 ID 重复时只记录一次错误。
// P1-4 修复：按当前视图索引 ID，支持 Find 的视图隔离。
func (r *Renderer) RegisterID(id string, n *Node, viewName string, isDynamic bool, props map[string]any) {
	if id == "" {
		return
	}
	if _, exists := r.idRegistry[id]; exists {
		if isDynamic && !r.idDuplicates[id] {
			r.idDuplicates[id] = true
			r.logError(n.Pos, fmt.Errorf("动态 id %q 重复，后出现者被忽略", id))
		}
		return
	}

	h := &Handle{
		id:       id,
		tag:      n.Tag,
		node:     n,
		renderer: r,
		exists:   true,
		props:    props,
		values:   make(map[string]any),
		rect:     Rect{},
		state:    ComponentState{},
	}
	r.idRegistry[id] = h

	// 按视图索引（P1-4 修复）
	vn := viewName
	if vn == "" {
		vn = r.currentView
	}
	if vn != "" {
		if r.idByView[vn] == nil {
			r.idByView[vn] = make(map[string]bool)
		}
		r.idByView[vn][id] = true
	}
}
