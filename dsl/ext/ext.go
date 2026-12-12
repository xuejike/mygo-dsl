// Package ext 提供 mygo-dsl 的公开组件扩展 API。
//
// 核心库的 mygo 基础组件与第三方扩展库（如 mygo-dsl-onevra）都通过
// Define 注册声明式 Spec：标签、属性表、v-model 声明、事件、具名子槽
// 与渲染函数。渲染器负责表达式求值、v-model 回写与事件分发，扩展只
// 需描述“如何调用控件”。
//
// 命名空间：ns 为空表示核心无前缀标签；扩展库先调用 ClaimNamespace
// 声明命名空间，再在其下 Define 组件。
package ext

import (
	"fmt"
	"regexp"
	"sort"
	"sync"

	"github.com/egoist/mygo/ui"
)

// PropType 是属性值类型。
type PropType int

const (
	String    PropType = iota // 字符串
	Int                       // 整数
	Float                     // 浮点数
	Bool                      // 布尔
	Color                     // 颜色（字符串或 ui.Color）
	List                      // 数组（[]any / 对象数组）
	Any                       // 任意类型
	FloatList                 // 空格分隔的浮点列表，如 padding="16 18"
	Strings                   // 字符串数组
)

// String 返回类型的可读名字。
func (t PropType) String() string {
	switch t {
	case String:
		return "string"
	case Int:
		return "int"
	case Float:
		return "float"
	case Bool:
		return "bool"
	case Color:
		return "color"
	case List:
		return "list"
	case Any:
		return "any"
	case FloatList:
		return "float[]"
	case Strings:
		return "string[]"
	default:
		return "unknown"
	}
}

// Prop 声明组件的一个属性。
type Prop struct {
	Name     string
	Type     PropType
	Default  any  // 缺省值（静态）
	Required bool // 必填
}

// ModelType 是 v-model 绑定值的类型。
type ModelType int

const (
	ModelString  ModelType = iota // string
	ModelInt                      // int
	ModelFloat                    // float64
	ModelBool                     // bool
	ModelStrings                  // []string
	ModelTime                     // time.Time
	ModelColor                    // ui.Color
)

// String 返回模型类型的可读名字。
func (t ModelType) String() string {
	switch t {
	case ModelString:
		return "string"
	case ModelInt:
		return "int"
	case ModelFloat:
		return "float"
	case ModelBool:
		return "bool"
	case ModelStrings:
		return "[]string"
	case ModelTime:
		return "time"
	case ModelColor:
		return "color"
	default:
		return "unknown"
	}
}

// Model 声明一个 v-model 绑定。Name 为空表示无参 v-model，
// 非空（如 "low"）表示 v-model:low。
type Model struct {
	Name string
	Type ModelType
}

// Spec 是组件的声明式描述。
type Spec struct {
	Tag       string                       // 标签名（不含命名空间前缀）
	Props     []Prop                       // 属性表
	Models    []Model                      // v-model 声明，可为多个（如区间滑块 low/high）
	Events    []string                     // 事件名（click change submit select choose ...）
	Slots     []string                     // 具名子槽标签；为空表示普通子节点
	Container bool                         // 是否容器（可含普通子节点或具名子槽）
	Render    func(c *ui.Context, n *Node) // 渲染函数
	Inspect   func(n *Node) map[string]any // 可选：暴露内部状态给 Handle.Prop
	// Constructor 记录对应的上游构造函数名（用于清单对账），可选。
	Constructor string

	// P2-2 优化：预计算的 slot 集合，避免每次 renderSpec 都创建新 map
	SlotSet map[string]bool
	// P2-4 优化：预计算的属性类型映射，避免每次 specPropType 都线性扫描
	PropTypes map[string]PropType
}

// nsRe 校验命名空间名字。
var nsRe = regexp.MustCompile(`^[a-z][a-z0-9]{1,15}$`)

// reserved 是 Go 组件保留命名空间（仅对 dsl.TryRegister 生效）。
// A8 修复：明确注释保留语义，ClaimNamespace 也检查此表。
var reserved = map[string]bool{
	"ui": true, "onevra": true, "ot": true, "mgv": true,
	"host": true, "official": true, "plugin": true, "app": true,
}

// A7 修复：全局状态文档说明
// specs/overrides 是进程级全局变量，Override 在加载期生效，影响所有文档实例。
// 并行测试共享覆盖层，宿主若运行期 Override 会影响所有文档。
// 建议：Override 是进程级、加载期使用，避免在运行期动态修改。
var (
	mu         sync.RWMutex
	namespaces = map[string]bool{}             // 已声明的扩展命名空间
	specs      = map[string]map[string]*Spec{} // ns -> tag -> spec（基础层）
	overrides  = map[string]map[string]*Spec{} // ns -> tag -> spec（compat 覆盖层）
)

// Reserved 报告名字是否为保留命名空间（含已声明的扩展命名空间）。
func Reserved(ns string) bool {
	mu.RLock()
	defer mu.RUnlock()
	return reserved[ns] || namespaces[ns]
}

// ValidNamespace 报告名字是否符合命名空间格式。
func ValidNamespace(ns string) bool { return nsRe.MatchString(ns) }

// ClaimNamespace 声明一个扩展命名空间。重复声明或非法名字返回错误。
// A8 修复：同时检查 reserved 表，保留语义一致。
func ClaimNamespace(ns string) error {
	if !ValidNamespace(ns) {
		return fmt.Errorf("ext: 非法命名空间 %q（须匹配 ^[a-z][a-z0-9]{1,15}$）", ns)
	}
	// A8 修复：检查 reserved 表
	if reserved[ns] {
		return fmt.Errorf("ext: 命名空间 %q 为保留字", ns)
	}
	mu.Lock()
	defer mu.Unlock()
	if namespaces[ns] {
		return fmt.Errorf("ext: 命名空间 %q 已被声明", ns)
	}
	namespaces[ns] = true
	if specs[ns] == nil {
		specs[ns] = map[string]*Spec{}
	}
	return nil
}

// ClaimReserved 声明一个保留命名空间（如 onevra）。
// 保留命名空间由核心库预定义，扩展库通过此函数激活使用权限。
// 重复声明或非法名字返回错误。
func ClaimReserved(ns string) error {
	if !ValidNamespace(ns) {
		return fmt.Errorf("ext: 非法命名空间 %q（须匹配 ^[a-z][a-z0-9]{1,15}$）", ns)
	}
	if !reserved[ns] {
		return fmt.Errorf("ext: 命名空间 %q 非保留字，请使用 ClaimNamespace", ns)
	}
	mu.Lock()
	defer mu.Unlock()
	if namespaces[ns] {
		return fmt.Errorf("ext: 命名空间 %q 已被声明", ns)
	}
	namespaces[ns] = true
	if specs[ns] == nil {
		specs[ns] = map[string]*Spec{}
	}
	return nil
}

// tagRe 校验标签名字（kebab-case，不含命名空间前缀）。
var tagRe = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// Define 在命名空间 ns 下注册组件。ns 为空表示核心无前缀标签。
// 未声明的命名空间、非法或重复标签返回错误。
func Define(ns string, s Spec) error {
	if !tagRe.MatchString(s.Tag) {
		return fmt.Errorf("ext: 非法标签 %q（须为 kebab-case，不含命名空间前缀）", s.Tag)
	}
	if s.Render == nil {
		return fmt.Errorf("ext: 组件 %q 缺少 Render 函数", s.Tag)
	}
	mu.Lock()
	defer mu.Unlock()
	if ns != "" && !namespaces[ns] {
		return fmt.Errorf("ext: 命名空间 %q 未声明，请先调用 ClaimNamespace", ns)
	}
	if specs[ns] == nil {
		specs[ns] = map[string]*Spec{}
	}
	if _, exists := specs[ns][s.Tag]; exists {
		return fmt.Errorf("ext: 组件 %q 在命名空间 %q 下重复注册", s.Tag, nsName(ns))
	}
	cp := s
	// P2-2 优化：预计算 slot 集合
	if len(cp.Slots) > 0 {
		cp.SlotSet = make(map[string]bool, len(cp.Slots))
		for _, slot := range cp.Slots {
			cp.SlotSet[slot] = true
		}
	}
	// P2-4 优化：预计算属性类型映射
	if len(cp.Props) > 0 {
		cp.PropTypes = make(map[string]PropType, len(cp.Props))
		for _, prop := range cp.Props {
			cp.PropTypes[prop.Name] = prop.Type
		}
	}
	specs[ns][s.Tag] = &cp
	return nil
}

// Override 用新的 Spec 覆盖已注册组件的实现（供 compat 包使用）。
// 覆盖是进程级的；WithoutGlobals 加载时忽略覆盖层。
func Override(ns, tag string, s Spec) error {
	if s.Render == nil {
		return fmt.Errorf("ext: 覆盖组件 %q 缺少 Render 函数", tag)
	}
	mu.Lock()
	defer mu.Unlock()
	if specs[ns] == nil || specs[ns][tag] == nil {
		return fmt.Errorf("ext: 无法覆盖未注册的组件 %q", tag)
	}
	if overrides[ns] == nil {
		overrides[ns] = map[string]*Spec{}
	}
	cp := s
	// P2-2 优化：预计算 slot 集合
	if len(cp.Slots) > 0 {
		cp.SlotSet = make(map[string]bool, len(cp.Slots))
		for _, slot := range cp.Slots {
			cp.SlotSet[slot] = true
		}
	}
	// P2-4 优化：预计算属性类型映射
	if len(cp.Props) > 0 {
		cp.PropTypes = make(map[string]PropType, len(cp.Props))
		for _, prop := range cp.Props {
			cp.PropTypes[prop.Name] = prop.Type
		}
	}
	overrides[ns][tag] = &cp
	return nil
}

// Lookup 按命名空间与标签查找组件（应用覆盖层）。未找到返回 nil。
func Lookup(ns, tag string) *Spec {
	mu.RLock()
	defer mu.RUnlock()
	if o := overrides[ns]; o != nil {
		if s := o[tag]; s != nil {
			return s
		}
	}
	if m := specs[ns]; m != nil {
		return m[tag]
	}
	return nil
}

// LookupBase 查找基础层组件（忽略覆盖层），供 WithoutGlobals 使用。
func LookupBase(ns, tag string) *Spec {
	mu.RLock()
	defer mu.RUnlock()
	if m := specs[ns]; m != nil {
		return m[tag]
	}
	return nil
}

// LookupFull 按完整标签（可能含 "ns:" 前缀）查找组件。
func LookupFull(fulltag string) *Spec {
	ns, tag := SplitTag(fulltag)
	return Lookup(ns, tag)
}

// SplitTag 把 "ns:name" 拆为命名空间与标签；无前缀时 ns 为空。
func SplitTag(fulltag string) (ns, tag string) {
	for i := 0; i < len(fulltag); i++ {
		if fulltag[i] == ':' {
			return fulltag[:i], fulltag[i+1:]
		}
	}
	return "", fulltag
}

// Namespaces 返回已声明的扩展命名空间（排序）。
func Namespaces() []string {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]string, 0, len(namespaces))
	for ns := range namespaces {
		out = append(out, ns)
	}
	sort.Strings(out)
	return out
}

// Specs 返回命名空间下的全部组件（应用覆盖层，按标签排序）。
func Specs(ns string) []*Spec {
	mu.RLock()
	defer mu.RUnlock()
	merged := map[string]*Spec{}
	for tag, s := range specs[ns] {
		merged[tag] = s
	}
	for tag, s := range overrides[ns] {
		merged[tag] = s
	}
	out := make([]*Spec, 0, len(merged))
	for _, s := range merged {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Tag < out[j].Tag })
	return out
}

// SpecsBase 返回命名空间下的基础层组件（忽略覆盖层，按标签排序），
// 供 WithoutGlobals 加载使用。
func SpecsBase(ns string) []*Spec {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]*Spec, 0, len(specs[ns]))
	for _, s := range specs[ns] {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Tag < out[j].Tag })
	return out
}

// HasNamespace 报告命名空间是否已声明。
func HasNamespace(ns string) bool {
	mu.RLock()
	defer mu.RUnlock()
	return namespaces[ns]
}

func nsName(ns string) string {
	if ns == "" {
		return "(核心)"
	}
	return ns
}
