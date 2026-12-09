// Package schema 定义组件的属性表与校验。
package schema

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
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
	Tag      string
	Props    map[string]*Prop
	Events   []string
	IsContainer bool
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
	default:
		return val, nil
	}
}

// InitBuiltinComponents 注册全部内置组件。
func InitBuiltinComponents() *Registry {
	r := NewRegistry()

	// column
	r.Register(&Component{
		Tag: "column",
		Props: map[string]*Prop{
			"padding":    {Name: "padding", Type: TypeFloatList},
			"gap":        {Name: "gap", Type: TypeFloat},
			"grow":       {Name: "grow", Type: TypeFloat},
			"fill":       {Name: "fill", Type: TypeBool},
			"width":      {Name: "width", Type: TypeFloat},
			"align":      {Name: "align", Type: TypeString},
			"radius":     {Name: "radius", Type: TypeFloat},
			"background": {Name: "background", Type: TypeColor},
			"border":     {Name: "border", Type: TypeString},
		},
		IsContainer: true,
	})

	// row
	r.Register(&Component{
		Tag: "row",
		Props: map[string]*Prop{
			"padding":    {Name: "padding", Type: TypeFloatList},
			"gap":        {Name: "gap", Type: TypeFloat},
			"grow":       {Name: "grow", Type: TypeFloat},
			"fill":       {Name: "fill", Type: TypeBool},
			"width":      {Name: "width", Type: TypeFloat},
			"align":      {Name: "align", Type: TypeString},
			"radius":     {Name: "radius", Type: TypeFloat},
			"background": {Name: "background", Type: TypeColor},
			"border":     {Name: "border", Type: TypeString},
		},
		IsContainer: true,
	})

	// scroll
	r.Register(&Component{
		Tag: "scroll",
		Props: map[string]*Prop{
			"padding": {Name: "padding", Type: TypeFloatList},
			"grow":    {Name: "grow", Type: TypeFloat},
			"fill":    {Name: "fill", Type: TypeBool},
		},
		IsContainer: true,
	})

	// divider
	r.Register(&Component{
		Tag:     "divider",
		Props:   map[string]*Prop{},
	})

	// text
	r.Register(&Component{
		Tag: "text",
		Props: map[string]*Prop{
			"padding":     {Name: "padding", Type: TypeFloatList},
			"font-size":   {Name: "font-size", Type: TypeFloat},
			"color":       {Name: "color", Type: TypeColor},
			"single-line": {Name: "single-line", Type: TypeBool},
			"grow":        {Name: "grow", Type: TypeFloat},
			"width":       {Name: "width", Type: TypeFloat},
			"cursor":      {Name: "cursor", Type: TypeString},
		},
		IsContainer: true, // 文本节点可以有插值子节点
	})

	// icon
	r.Register(&Component{
		Tag: "icon",
		Props: map[string]*Prop{
			"src":   {Name: "src", Type: TypeString},
			"size":  {Name: "size", Type: TypeFloat},
			"color": {Name: "color", Type: TypeColor},
		},
	})

	// image
	r.Register(&Component{
		Tag: "image",
		Props: map[string]*Prop{
			"src":    {Name: "src", Type: TypeString},
			"width":  {Name: "width", Type: TypeFloat},
			"height": {Name: "height", Type: TypeFloat},
		},
	})

	// button
	r.Register(&Component{
		Tag: "button",
		Props: map[string]*Prop{
			"variant": {Name: "variant", Type: TypeString},
			"label":   {Name: "label", Type: TypeString},
			"grow":    {Name: "grow", Type: TypeFloat},
		},
		Events:      []string{"click"},
		IsContainer: true,
	})

	// switch
	r.Register(&Component{
		Tag: "switch",
		Props: map[string]*Prop{
			"hide-label": {Name: "hide-label", Type: TypeBool},
		},
		Events: []string{"change"},
	})

	// tabs
	r.Register(&Component{
		Tag: "tabs",
		Props: map[string]*Prop{
			"underline":  {Name: "underline", Type: TypeBool},
			"segmented":  {Name: "segmented", Type: TypeBool},
		},
		IsContainer: true,
	})

	// number-input
	r.Register(&Component{
		Tag: "number-input",
		Props: map[string]*Prop{
			"bind":        {Name: "bind", Type: TypeString},
			"grow":        {Name: "grow", Type: TypeFloat},
			"placeholder": {Name: "placeholder", Type: TypeString},
		},
		Events: []string{"change", "submit"},
	})

	// text-input
	r.Register(&Component{
		Tag: "text-input",
		Props: map[string]*Prop{
			"bind":        {Name: "bind", Type: TypeString},
			"grow":        {Name: "grow", Type: TypeFloat},
			"font-size":   {Name: "font-size", Type: TypeFloat},
			"placeholder": {Name: "placeholder", Type: TypeString},
			"label":       {Name: "label", Type: TypeString},
			"bare":        {Name: "bare", Type: TypeBool},
		},
		Events: []string{"change", "submit"},
	})

	// list
	r.Register(&Component{
		Tag: "list",
		Props: map[string]*Prop{
			"state":       {Name: "state", Type: TypeString},
			"count":       {Name: "count", Type: TypeInt},
			"selected":    {Name: "selected", Type: TypeString},
			"keep-accent": {Name: "keep-accent", Type: TypeBool},
			"key":         {Name: "key", Type: TypeString},
			"label":       {Name: "label", Type: TypeString},
			"source":      {Name: "source", Type: TypeString},
			"grow":        {Name: "grow", Type: TypeFloat},
			"padding":     {Name: "padding", Type: TypeFloatList},
		},
		Events:      []string{"submit", "change"},
		IsContainer: true,
	})

	// item：list 的行模板（作用域变量 i 为行号）
	r.Register(&Component{
		Tag:         "item",
		Props:       map[string]*Prop{},
		IsContainer: true,
	})

	// empty：list 的空态内容
	r.Register(&Component{
		Tag:         "empty",
		Props:       map[string]*Prop{},
		IsContainer: true,
	})

	return r
}
