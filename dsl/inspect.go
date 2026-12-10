// inspect.go 提供模板树的只读导出，供静态分析工具（如 UI 设计一致性验证）消费。
// 与 Load 不同，Inspect 只做语法解析，不校验 ViewModel/组件注册，无需渲染环境。
package dsl

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/xuejike/mygo-dsl/internal/parser"
)

// InspectSchemaVersion 是 InspectResult 的 JSON schema 版本。
// 消费方应校验该版本，不匹配时提示升级工具链。
const InspectSchemaVersion = 1

// InspectNode 描述模板树中的一个元素节点。
type InspectNode struct {
	Tag            string            `json:"tag"`
	ID             string            `json:"id,omitempty"`
	Props          map[string]string `json:"props,omitempty"`          // 静态属性原始值
	DynamicProps   map[string]string `json:"dynamicProps,omitempty"`   // :prop 表达式原文
	Events         map[string]string `json:"events,omitempty"`         // @event 动作原文
	Text           string            `json:"text,omitempty"`           // 文本字面量（含 {{ }} 原文，子文本已合并）
	Interpolations []string          `json:"interpolations,omitempty"` // {{ expr }} 表达式
	VIf            string            `json:"vIf,omitempty"`
	VFor           string            `json:"vFor,omitempty"`
	VModels        map[string]string `json:"vModels,omitempty"` // v-model[:name] 表达式
	Children       []*InspectNode    `json:"children,omitempty"`
	Pos            string            `json:"pos,omitempty"`
}

// InspectView 描述一个 <template name="..."> 视图。
type InspectView struct {
	Name       string       `json:"name"`
	Theme      string       `json:"theme,omitempty"`
	AutoHeight bool         `json:"autoHeight,omitempty"`
	Root       *InspectNode `json:"root"`
}

// InspectComponentProp 描述模板内组件的属性声明。
type InspectComponentProp struct {
	Name    string `json:"name"`
	Type    string `json:"type,omitempty"`
	Default string `json:"default,omitempty"`
}

// InspectComponent 描述一个 <component name="..."> 模板内组件。
type InspectComponent struct {
	Name  string                 `json:"name"`
	Props []InspectComponentProp `json:"props,omitempty"`
	Emits []string               `json:"emits,omitempty"`
	Root  *InspectNode             `json:"root,omitempty"`
}

// InspectResult 是 Inspect 的完整输出。
type InspectResult struct {
	Version    int                `json:"version"`
	Views      []InspectView      `json:"views"`
	Components []InspectComponent `json:"components,omitempty"`
}

// Inspect 解析 .mgv 文件并导出模板树。只做语法解析，失败时返回解析错误。
// 视图按名称字典序排列，保证输出确定。
func Inspect(fsys fs.FS, files []string) (*InspectResult, error) {
	var tpls []*parser.Template
	var comps []*parser.Component
	var errs []error
	for _, f := range files {
		src, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, fmt.Errorf("读取 %s: %w", f, err)
		}
		t, c, _, perrs := parser.Parse(f, src)
		tpls = append(tpls, t...)
		comps = append(comps, c...)
		errs = append(errs, perrs...)
	}
	if len(errs) > 0 {
		return nil, joinErrors(errs)
	}

	sort.Slice(tpls, func(i, j int) bool { return tpls[i].Name < tpls[j].Name })
	sort.Slice(comps, func(i, j int) bool { return comps[i].Name < comps[j].Name })

	res := &InspectResult{Version: InspectSchemaVersion}
	for _, t := range tpls {
		res.Views = append(res.Views, InspectView{
			Name:       t.Name,
			Theme:      t.Theme,
			AutoHeight: t.AutoHeight,
			Root:       inspectNode(t.Root),
		})
	}
	for _, c := range comps {
		ic := InspectComponent{Name: c.Name, Emits: c.Emits, Root: inspectNode(c.Root)}
		for _, p := range c.Props {
			ic.Props = append(ic.Props, InspectComponentProp{Name: p.Name, Type: p.Type, Default: p.Default})
		}
		res.Components = append(res.Components, ic)
	}
	return res, nil
}

// inspectNode 将 parser 节点转为只读描述。
// parser 把元素内的文本存为空 Tag 子节点，这里合并回父节点的 Text/Interpolations，
// 使 `<text>标题</text>` 导出为 {tag:"text", text:"标题"}，便于文本锚点匹配。
func inspectNode(n *parser.Node) *InspectNode {
	if n == nil {
		return nil
	}
	out := &InspectNode{
		Tag:  n.Tag,
		Text: strings.TrimSpace(n.Text),
		Pos:  n.Pos.String(),
	}
	if n.Tag == "" {
		// 顶层纯文本节点（模板根折叠产物），显式标记
		out.Tag = "#text"
	}
	for _, a := range n.Attrs {
		switch {
		case a.IsEvent:
			if out.Events == nil {
				out.Events = map[string]string{}
			}
			out.Events[a.Name] = a.Value
		case a.IsDynamic:
			if out.DynamicProps == nil {
				out.DynamicProps = map[string]string{}
			}
			out.DynamicProps[a.Name] = a.Value
		default:
			if a.Name == "id" {
				out.ID = a.Value
			}
			if out.Props == nil {
				out.Props = map[string]string{}
			}
			out.Props[a.Name] = a.Value
		}
	}
	for _, it := range n.Interpolations {
		out.Interpolations = append(out.Interpolations, it.Expr)
	}
	if n.VIf != nil {
		out.VIf = n.VIf.Expr
	}
	if n.VFor != nil {
		out.VFor = n.VFor.Expr
	}
	for _, m := range n.VModels {
		if out.VModels == nil {
			out.VModels = map[string]string{}
		}
		out.VModels[m.Name] = m.Expr
	}
	var textParts []string
	if out.Text != "" {
		textParts = append(textParts, out.Text)
	}
	for _, c := range n.Children {
		if c.Tag == "" && len(c.Attrs) == 0 && len(c.Children) == 0 {
			// 纯文本子节点：并入父节点文本与插值
			if t := strings.TrimSpace(c.Text); t != "" {
				textParts = append(textParts, t)
			}
			for _, it := range c.Interpolations {
				out.Interpolations = append(out.Interpolations, it.Expr)
			}
			continue
		}
		out.Children = append(out.Children, inspectNode(c))
	}
	out.Text = strings.Join(textParts, " ")
	return out
}