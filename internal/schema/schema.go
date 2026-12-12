// Package schema 定义组件的属性表与校验。
// 内置组件的属性表由 ext.Spec 生成（见 internal/mygoui），不再手写。
package schema

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/xuejike/mygo-dsl/dsl/ext"
	"github.com/xuejike/mygo-dsl/internal/mygoui"
)

// PropType 属性类型。
type PropType int

const (
	TypeString PropType = iota
	TypeFloat
	TypeInt
	TypeBool
	TypeColor
	TypeFloatList // 如 padding="16 18"
	TypeList      // 数组（对象数组），须动态绑定
	TypeStrings   // 字符串数组，须动态绑定
	TypeAny       // 任意类型
)

func (t PropType) String() string {
	switch t {
	case TypeString:
		return "string"
	case TypeFloat:
		return "float"
	case TypeInt:
		return "int"
	case TypeBool:
		return "bool"
	case TypeColor:
		return "color"
	case TypeFloatList:
		return "float[]"
	case TypeList:
		return "list"
	case TypeStrings:
		return "string[]"
	case TypeAny:
		return "any"
	default:
		return "unknown"
	}
}

// Prop 定义组件的一个属性。
type Prop struct {
	Name     string
	Type     PropType
	Required bool
	Default  any
}

// Component 定义一个组件的 schema。
type Component struct {
	Tag         string
	Props       map[string]*Prop
	Events      []string
	IsContainer bool
	// Spec 指向声明式组件描述（ext.Define 注册的组件）；
	// 宿主 Go 结构体组件为 nil。
	Spec *ext.Spec
}

// Registry 组件注册表。
type Registry struct {
	components map[string]*Component
}

// NewRegistry 创建空注册表。
func NewRegistry() *Registry {
	return &Registry{components: make(map[string]*Component)}
}

// Register 注册内置组件。
func (r *Registry) Register(c *Component) {
	r.components[c.Tag] = c
}

// Lookup 查找组件。
func (r *Registry) Lookup(tag string) *Component {
	return r.components[tag]
}

// All 返回按标签升序排列的全部组件。
func (r *Registry) All() []*Component {
	tags := make([]string, 0, len(r.components))
	for tag := range r.components {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	out := make([]*Component, 0, len(tags))
	for _, tag := range tags {
		out = append(out, r.components[tag])
	}
	return out
}

// AddHostComponent 添加宿主注册的组件。
func (r *Registry) AddHostComponent(c *Component) error {
	if _, exists := r.components[c.Tag]; exists {
		return fmt.Errorf("组件 %q 重复注册", c.Tag)
	}
	r.components[c.Tag] = c
	return nil
}

func (r *Registry) snapshot() *Registry {
	snap := NewRegistry()
	for k, v := range r.components {
		snap.components[k] = v
	}
	return snap
}

// ConvertStaticValue 将静态字符串值转换为指定类型。
func ConvertStaticValue(val string, typ PropType) (any, error) {
	switch typ {
	case TypeString:
		return val, nil
	case TypeFloat:
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return nil, fmt.Errorf("期望数字，得到 %q", val)
		}
		return f, nil
	case TypeInt:
		i, err := strconv.Atoi(val)
		if err != nil {
			return nil, fmt.Errorf("期望整数，得到 %q", val)
		}
		return i, nil
	case TypeBool:
		if val == "" || val == "true" {
			return true, nil
		}
		if val == "false" {
			return false, nil
		}
		return nil, fmt.Errorf("期望布尔值，得到 %q", val)
	case TypeColor:
		return val, nil // 颜色值保留字符串
	case TypeFloatList:
		parts := strings.Fields(val)
		var nums []float64
		for _, p := range parts {
			f, err := strconv.ParseFloat(p, 64)
			if err != nil {
				return nil, fmt.Errorf("期望数字列表，%q 无效", p)
			}
			nums = append(nums, f)
		}
		return nums, nil
	case TypeList, TypeStrings:
		return nil, fmt.Errorf("数组类型不支持静态值，请用 :属性 动态绑定")
	case TypeAny:
		return val, nil
	default:
		return val, nil
	}
}

// FromSpec 由 ext.Spec 生成组件 schema（属性表、事件、容器标记）。
func FromSpec(s *ext.Spec) *Component {
	c := &Component{
		Tag:         s.Tag,
		Props:       make(map[string]*Prop, len(s.Props)),
		Events:      s.Events,
		IsContainer: s.Container,
		Spec:        s,
	}
	for _, p := range s.Props {
		c.Props[p.Name] = &Prop{
			Name:     p.Name,
			Type:     FromExtPropType(p.Type),
			Required: p.Required,
			Default:  p.Default,
		}
	}
	// P2-2 优化：确保 SlotSet 已设置
	if len(s.Slots) > 0 && s.SlotSet == nil {
		s.SlotSet = make(map[string]bool, len(s.Slots))
		for _, slot := range s.Slots {
			s.SlotSet[slot] = true
		}
	}
	// P2-4 优化：确保 PropTypes 已设置
	if len(s.Props) > 0 && s.PropTypes == nil {
		s.PropTypes = make(map[string]ext.PropType, len(s.Props))
		for _, p := range s.Props {
			s.PropTypes[p.Name] = p.Type
		}
	}
	return c
}

// FromExtPropType 把 ext.PropType 映射为 schema.PropType。
func FromExtPropType(t ext.PropType) PropType {
	switch t {
	case ext.String:
		return TypeString
	case ext.Int:
		return TypeInt
	case ext.Float:
		return TypeFloat
	case ext.Bool:
		return TypeBool
	case ext.Color:
		return TypeColor
	case ext.FloatList:
		return TypeFloatList
	case ext.List:
		return TypeList
	case ext.Strings:
		return TypeStrings
	case ext.Any:
		return TypeAny
	default:
		return TypeString
	}
}

// InitBuiltinComponents 返回全部内置组件的注册表（由 mygoui 的 Spec 生成）。
// 包括手写 Spec 和自动生成的 Spec（通过 ext.Define 注册），
// 并合并生成器的补充属性（SupplementProps）。
func InitBuiltinComponents() *Registry {
	r := NewRegistry()
	// 使用 ext.Specs("") 获取所有核心组件（手写 + 生成）
	for _, s := range ext.Specs("") {
		r.Register(FromSpec(s))
	}
	// 合并生成器补充属性到已注册组件
	for tag, extraProps := range mygoui.SupplementProps {
		comp := r.Lookup(tag)
		if comp == nil {
			continue
		}
		for _, ep := range extraProps {
			if _, exists := comp.Props[ep.Name]; exists {
				continue // 手写已声明，跳过
			}
			comp.Props[ep.Name] = &Prop{
				Name: ep.Name,
				Type: FromExtPropType(ep.Type),
			}
		}
	}
	return r
}
