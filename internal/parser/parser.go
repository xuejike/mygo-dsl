// Package parser 实现 .mgv 文件的扫描与解析。
package parser

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Pos 表示源文件中的位置。
type Pos struct {
	File string
	Line int // 1-based
	Col  int // 1-based
}

func (p Pos) String() string {
	return fmt.Sprintf("%s:%d:%d", p.File, p.Line, p.Col)
}

// Template 表示一个 <template name="..."> 视图。
type Template struct {
	Pos        Pos
	Name       string
	Theme      string
	AutoHeight bool // 窗体高度自适应内容
	Root       *Node
}

// Component 表示一个 <component name props emits> 模板内组件声明。
type Component struct {
	Pos    Pos
	Name   string            // 短名（不含命名空间前缀）
	Props  []ComponentProp   // 属性声明
	Emits  []string          // 事件声明
	Logic  bool              // 是否声明 logic（有状态组件）
	Root   *Node             // 组件模板内容
}

// ComponentProp 表示组件的属性声明。
type ComponentProp struct {
	Name     string // 属性名
	Type     string // 类型：string int float bool color list any
	Default  string // 默认值（空表示必填）
	Required bool   // 是否必填（无默认值即必填）
}

// Shortcut 表示一个 <shortcut> 声明。
type Shortcut struct {
	Pos      Pos
	Mod      string
	Key      string
	Action   string
	WhenExpr string
	Global   bool
}

// Node 表示模板中的一个元素节点。
type Node struct {
	Pos            Pos
	Tag            string
	Attrs          []*Attr
	Children       []*Node
	Text           string
	Interpolations []*Interpolation
	VIf            *Directive
	VElseIf        *Directive
	VElse          bool
	VFor           *ForDirective
	VModels        []*VModel
	SelfClosing    bool
	IsSlot         bool // <slot /> 标签
}

// VModel 表示一个 v-model 指令。Name 为空表示无参 v-model，
// 非空（如 "low"）表示 v-model:low。
type VModel struct {
	Pos  Pos
	Name string
	Expr string
}

// Attr 表示一个属性。
type Attr struct {
	Pos       Pos
	Name      string
	Value     string
	IsDynamic bool // :prop="expr"
	IsEvent   bool // @event="action"
	IsNoValue bool // 无值属性如 fill
}

// Directive 表示 v-if / v-else-if 指令。
type Directive struct {
	Pos  Pos
	Expr string
}

// ForDirective 表示 v-for 指令。
type ForDirective struct {
	Pos   Pos
	Var   string // 单变量形式：i in range(10)
	Index string // 双变量形式：(item, i) in list -> Index = "i"
	Item  string // 双变量形式：(item, i) in list -> Item = "item"
	Expr  string // 右侧表达式
}

// Interpolation 表示 {{ expr }} 插值。
type Interpolation struct {
	Pos  Pos
	Expr string // 去除空格后的表达式
	Raw  string // 原始表达式文本（包含空格）
}

// Parse 解析 .mgv 文件内容，返回模板列表、组件列表、快捷键列表和错误列表。
func Parse(filename string, src []byte) ([]*Template, []*Component, []*Shortcut, []error) {
	p := &parser{
		file: filename,
		src:  src,
		pos:  0,
		line: 1,
		col:  1,
	}
	return p.parse()
}

type parser struct {
	file string
	src  []byte
	pos  int
	line int
	col  int
}

func (p *parser) parse() ([]*Template, []*Component, []*Shortcut, []error) {
	var templates []*Template
	var components []*Component
	var shortcuts []*Shortcut
	var errs []error

	for {
		p.skipWhitespace()
		if p.eof() {
			break
		}

		// 跳过注释
		if p.lookAhead("<!--") {
			p.skipComment()
			continue
		}

		// 期望 <template>、<component> 或 <shortcuts>
		if !p.lookAhead("<") {
			errs = append(errs, p.errf("期望 <template>、<component> 或 <shortcuts>，得到 %q", p.peekChar()))
			p.advance()
			continue
		}

		tag := p.peekTag()
		switch tag {
		case "template":
			tpl, err := p.parseTemplate()
			if err != nil {
				errs = append(errs, err)
				p.skipToNextTag()
				continue
			}
			templates = append(templates, tpl)
		case "component":
			comp, err := p.parseComponent()
			if err != nil {
				errs = append(errs, err)
				p.skipToNextTag()
				continue
			}
			components = append(components, comp)
		case "shortcuts":
			scs, err := p.parseShortcuts()
			if err != nil {
				errs = append(errs, err)
				p.skipToNextTag()
				continue
			}
			shortcuts = append(shortcuts, scs...)
		case "script":
			errs = append(errs, p.errf("不支持 <script> 块"))
			p.skipToNextTag()
		default:
			errs = append(errs, p.errf("顶层只允许 <template>、<component> 和 <shortcuts>，得到 <%s>", tag))
			p.skipToNextTag()
		}
	}

	return templates, components, shortcuts, errs
}

func (p *parser) parseTemplate() (*Template, error) {
	pos := p.currentPos()
	// 消费 <template
	p.consumeTag()
	attrs := p.parseAttrs()

	name := ""
	theme := ""
	autoHeight := false
	for _, a := range attrs {
		switch a.Name {
		case "name":
			name = a.Value
		case "theme":
			theme = a.Value
		case "auto-height":
			autoHeight = true
		}
	}
	if name == "" {
		return nil, p.errAt(pos, "<template> 缺少 name 属性")
	}

	// 自闭合？
	if p.lookAhead("/>") {
		p.advanceN(2)
		return &Template{Pos: pos, Name: name, Theme: theme, AutoHeight: autoHeight}, nil
	}

	// 消费 >
	if !p.lookAhead(">") {
		return nil, p.errf("期望 > 或 />")
	}
	p.advance()

	// 解析子节点（parseChildren 会消费 </template>）
	root, err := p.parseChildren("template")
	if err != nil {
		return nil, err
	}

	return &Template{Pos: pos, Name: name, Theme: theme, AutoHeight: autoHeight, Root: root}, nil
}

// parseComponent 解析 <component name props emits logic> 声明。
func (p *parser) parseComponent() (*Component, error) {
	pos := p.currentPos()
	p.consumeTag()
	attrs := p.parseAttrs()

	comp := &Component{Pos: pos}

	// 解析属性
	for _, a := range attrs {
		switch a.Name {
		case "name":
			comp.Name = a.Value
		case "props":
			props, err := parseComponentProps(a.Value, a.Pos)
			if err != nil {
				return nil, err
			}
			comp.Props = props
		case "emits":
			comp.Emits = parseEmits(a.Value)
		case "logic":
			comp.Logic = true
		}
	}

	// 校验 name
	if comp.Name == "" {
		return nil, p.errAt(pos, "<component> 缺少 name 属性")
	}
	if !isValidComponentName(comp.Name) {
		return nil, p.errAt(pos, "<component> name %q 格式错误，须匹配 ^[a-z][a-z0-9]*(-[a-z0-9]+)*$ 且 ≤32 字符", comp.Name)
	}

	// 校验 props 数量
	if len(comp.Props) > 16 {
		return nil, p.errAt(pos, "<component> props 数量 %d 超过上限 16", len(comp.Props))
	}

	// 校验 props 名字重复
	propNames := make(map[string]bool)
	for _, prop := range comp.Props {
		if propNames[prop.Name] {
			return nil, p.errAt(pos, "<component> prop %q 重复声明", prop.Name)
		}
		propNames[prop.Name] = true
	}

	// 校验 emits 数量
	if len(comp.Emits) > 8 {
		return nil, p.errAt(pos, "<component> emits 数量 %d 超过上限 8", len(comp.Emits))
	}

	// 自闭合？
	if p.lookAhead("/>") {
		p.advanceN(2)
		return comp, nil
	}

	// 消费 >
	if !p.lookAhead(">") {
		return nil, p.errf("期望 > 或 />")
	}
	p.advance()

	// 解析子节点（parseChildren 会消费 </component>）
	root, err := p.parseChildren("component")
	if err != nil {
		return nil, err
	}

	comp.Root = root
	return comp, nil
}

// parseComponentProps 解析 props 属性值，格式为 "name:type[=default],..."
func parseComponentProps(value string, pos Pos) ([]ComponentProp, error) {
	if value == "" {
		return nil, nil
	}

	var props []ComponentProp
	parts := strings.Split(value, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// 解析 name:type[=default]
		colonIdx := strings.Index(part, ":")
		if colonIdx == -1 {
			return nil, fmt.Errorf("%s: props 格式错误，期望 'name:type'，得到 %q", pos, part)
		}

		name := strings.TrimSpace(part[:colonIdx])
		rest := part[colonIdx+1:]

		// 校验 prop 名字
		if name == "" {
			return nil, fmt.Errorf("%s: prop 名字不能为空", pos)
		}
		if !isValidPropName(name) {
			return nil, fmt.Errorf("%s: prop 名字 %q 格式错误，须匹配 ^[a-z][a-z0-9_]*$", pos, name)
		}

		// 检查默认值
		var propType, defaultVal string
		eqIdx := strings.Index(rest, "=")
		if eqIdx == -1 {
			propType = strings.TrimSpace(rest)
		} else {
			propType = strings.TrimSpace(rest[:eqIdx])
			defaultVal = strings.TrimSpace(rest[eqIdx+1:])
		}

		// 校验类型
		if !isValidPropType(propType) {
			return nil, fmt.Errorf("%s: props 类型 %q 无效，允许 string int float bool color list any", pos, propType)
		}

		props = append(props, ComponentProp{
			Name:     name,
			Type:     propType,
			Default:  defaultVal,
			Required: defaultVal == "",
		})
	}

	return props, nil
}

// isValidPropName 检查 prop 名字是否合法。
func isValidPropName(name string) bool {
	if len(name) == 0 {
		return false
	}
	// 匹配 ^[a-z][a-z0-9_]*$
	for i, r := range name {
		if i == 0 {
			if r < 'a' || r > 'z' {
				return false
			}
		} else if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '_' {
			return false
		}
	}
	return true
}

// parseEmits 解析 emits 属性值，格式为 "event1,event2,..."
func parseEmits(value string) []string {
	if value == "" {
		return nil
	}
	var emits []string
	parts := strings.Split(value, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			emits = append(emits, part)
		}
	}
	return emits
}

// isValidComponentName 检查组件名是否合法。
func isValidComponentName(name string) bool {
	if len(name) == 0 || len(name) > 32 {
		return false
	}
	// 匹配 ^[a-z][a-z0-9]*(-[a-z0-9]+)*$
	for i, r := range name {
		if i == 0 {
			if r < 'a' || r > 'z' {
				return false
			}
		} else if r == '-' {
			// 连字符后必须跟小写字母或数字
			if i+1 >= len(name) {
				return false
			}
			next := name[i+1]
			if (next < 'a' || next > 'z') && (next < '0' || next > '9') {
				return false
			}
		} else if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

// isValidPropType 检查属性类型是否合法。
func isValidPropType(t string) bool {
	switch t {
	case "string", "int", "float", "bool", "color", "list", "any":
		return true
	}
	return false
}

func (p *parser) parseShortcuts() ([]*Shortcut, error) {
	pos := p.currentPos()
	p.consumeTag()
	_ = p.parseAttrs() // shortcuts 标签本身的属性（忽略）

	if p.lookAhead("/>") {
		p.advanceN(2)
		return nil, nil
	}

	if !p.lookAhead(">") {
		return nil, p.errf("期望 > 或 />")
	}
	p.advance()

	var shortcuts []*Shortcut
	for {
		p.skipWhitespace()
		if p.eof() {
			return nil, p.errAt(pos, "<shortcuts> 标签未闭合")
		}
		if p.lookAhead("</shortcuts>") {
			p.advanceN(len("</shortcuts>"))
			break
		}
		if p.lookAhead("<!--") {
			p.skipComment()
			continue
		}
		if !p.lookAhead("<shortcut") {
			return nil, p.errf("<shortcuts> 内只允许 <shortcut>，得到 %q", p.peekStr(10))
		}
		sc, err := p.parseShortcut()
		if err != nil {
			return nil, err
		}
		shortcuts = append(shortcuts, sc)
	}
	return shortcuts, nil
}

func (p *parser) parseShortcut() (*Shortcut, error) {
	pos := p.currentPos()
	p.consumeTag()
	attrs := p.parseAttrs()

	sc := &Shortcut{Pos: pos}
	for _, a := range attrs {
		switch {
		case a.Name == "mod":
			sc.Mod = a.Value
		case a.Name == "key":
			sc.Key = a.Value
		case a.Name == "global":
			sc.Global = true
		case a.Name == "press" && a.IsEvent:
			sc.Action = a.Value
		case a.Name == "when" && a.IsDynamic:
			sc.WhenExpr = a.Value
		}
	}

	if sc.Key == "" {
		return nil, p.errAt(pos, "<shortcut> 缺少 key 属性")
	}
	if sc.Action == "" {
		return nil, p.errAt(pos, "<shortcut> 缺少 @press 属性")
	}

	// 自闭合或关闭
	if p.lookAhead("/>") {
		p.advanceN(2)
	} else if p.lookAhead(">") {
		p.advance()
		// 期望 </shortcut>
		if !p.lookAhead("</shortcut>") {
			return nil, p.errAt(pos, "<shortcut> 标签未闭合")
		}
		p.advanceN(len("</shortcut>"))
	}

	return sc, nil
}

func (p *parser) parseChildren(parentTag string) (*Node, error) {
	root := &Node{}
	var children []*Node

	for {
		p.skipWhitespace()
		if p.eof() {
			return nil, p.errf("<%s> 标签未闭合", parentTag)
		}

		// 结束标签
		if p.lookAhead("</") {
			break
		}

		// 注释
		if p.lookAhead("<!--") {
			p.skipComment()
			continue
		}

		// 文本内容（含插值）
		if !p.lookAhead("<") {
			text, interps := p.parseText()
			if text != "" || len(interps) > 0 {
				textNode := &Node{
					Pos:            p.currentPos(),
					Text:           text,
					Interpolations: interps,
				}
				children = append(children, textNode)
			}
			continue
		}

		// 子元素
		child, err := p.parseNode()
		if err != nil {
			return nil, err
		}
		if child != nil {
			children = append(children, child)
		}
	}

	// 闭合标签
	expected := "</" + parentTag + ">"
	if !p.lookAhead(expected) {
		return nil, p.errf("期望 </%s>", parentTag)
	}
	p.advanceN(len(expected))

	if len(children) == 1 {
		return children[0], nil
	}
	root.Children = children
	return root, nil
}

func (p *parser) parseNode() (*Node, error) {
	pos := p.currentPos()
	p.consumeTag()
	tag := p.readTagName()

	node := &Node{
		Pos: pos,
		Tag: tag,
	}

	// 识别 <slot /> 标签
	if tag == "slot" {
		node.IsSlot = true
	}

	attrs := p.parseAttrs()
	node.Attrs = attrs

	// 处理指令属性
	for _, a := range attrs {
		switch {
		case a.Name == "v-if":
			node.VIf = &Directive{Pos: a.Pos, Expr: a.Value}
		case a.Name == "v-else-if":
			node.VElseIf = &Directive{Pos: a.Pos, Expr: a.Value}
		case a.Name == "v-else":
			node.VElse = true
		case a.Name == "v-for":
			fd, err := parseVFor(a.Value, a.Pos)
			if err != nil {
				return nil, err
			}
			node.VFor = fd
		case a.Name == "v-model":
			if a.Value == "" {
				return nil, p.errAt(a.Pos, "v-model 缺少绑定变量")
			}
			node.VModels = append(node.VModels, &VModel{Pos: a.Pos, Expr: a.Value})
		case strings.HasPrefix(a.Name, "v-model:"):
			name := a.Name[len("v-model:"):]
			if name == "" {
				return nil, p.errAt(a.Pos, "v-model: 缺少参数名")
			}
			if a.Value == "" {
				return nil, p.errAt(a.Pos, "v-model:%s 缺少绑定变量", name)
			}
			node.VModels = append(node.VModels, &VModel{Pos: a.Pos, Name: name, Expr: a.Value})
		}
	}

	// 自闭合
	if p.lookAhead("/>") {
		p.advanceN(2)
		node.SelfClosing = true
		return node, nil
	}

	if !p.lookAhead(">") {
		return nil, p.errAt(pos, "标签 <%s> 语法错误", tag)
	}
	p.advance()

	// 解析子节点和文本
	var children []*Node
	for {
		p.skipWhitespace()
		if p.eof() {
			return nil, p.errAt(pos, "<%s> 标签未闭合", tag)
		}
		if p.lookAhead("</") {
			break
		}
		if p.lookAhead("<!--") {
			p.skipComment()
			continue
		}
		if !p.lookAhead("<") {
			text, interps := p.parseText()
			if text != "" || len(interps) > 0 {
				textNode := &Node{
					Pos:            p.currentPos(),
					Text:           text,
					Interpolations: interps,
				}
				children = append(children, textNode)
			}
			continue
		}
		child, err := p.parseNode()
		if err != nil {
			return nil, err
		}
		if child != nil {
			children = append(children, child)
		}
	}

	// 闭合标签
	expected := "</" + tag + ">"
	if !p.lookAhead(expected) {
		return nil, p.errAt(pos, "<%s> 标签未闭合", tag)
	}
	p.advanceN(len(expected))

	node.Children = children
	return node, nil
}

func parseVFor(value string, pos Pos) (*ForDirective, error) {
	// v-for="i in range(10)" 或 v-for="(item, i) in list"
	parts := strings.SplitN(value, " in ", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("%s: v-for 格式错误，期望 'var in expr' 或 '(item, i) in expr'", pos)
	}
	left := strings.TrimSpace(parts[0])
	right := strings.TrimSpace(parts[1])

	fd := &ForDirective{
		Pos:  pos,
		Expr: right,
	}

	if strings.HasPrefix(left, "(") && strings.HasSuffix(left, ")") {
		// (item, i) 形式
		inner := left[1 : len(left)-1]
		parts := strings.SplitN(inner, ",", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("%s: v-for 双变量格式错误，期望 '(item, i)'", pos)
		}
		fd.Item = strings.TrimSpace(parts[0])
		fd.Index = strings.TrimSpace(parts[1])
	} else {
		fd.Var = left
	}

	return fd, nil
}

func (p *parser) parseAttrs() []*Attr {
	var attrs []*Attr
	for {
		p.skipWhitespace()
		if p.eof() || p.lookAhead(">") || p.lookAhead("/>") {
			break
		}
		a := p.parseAttr()
		if a != nil {
			attrs = append(attrs, a)
		}
	}
	return attrs
}

func (p *parser) parseAttr() *Attr {
	pos := p.currentPos()
	name := p.readAttrName()
	if name == "" {
		return nil
	}

	a := &Attr{Pos: pos, Name: name}

	// 处理前缀
	if strings.HasPrefix(name, ":") {
		a.IsDynamic = true
		a.Name = name[1:]
	} else if strings.HasPrefix(name, "@") {
		a.IsEvent = true
		a.Name = name[1:]
	}

	// 检查是否有 =
	if !p.lookAhead("=") {
		a.IsNoValue = true
		a.Value = "true"
		return a
	}
	p.advance() // 消费 =

	// 读取属性值
	if p.lookAhead("\"") {
		p.advance()
		val := p.readUntil('"')
		if p.lookAhead("\"") {
			p.advance()
		}
		a.Value = val
	} else if p.lookAhead("'") {
		p.advance()
		val := p.readUntil('\'')
		if p.lookAhead("'") {
			p.advance()
		}
		a.Value = val
	} else {
		a.Value = p.readUnquotedValue()
	}

	return a
}

func (p *parser) parseText() (string, []*Interpolation) {
	var text strings.Builder
	var interps []*Interpolation

	for !p.eof() && !p.lookAhead("<") {
		if p.lookAhead("{{") {
			pos := p.currentPos()
			p.advanceN(2)
			expr := p.readUntilStr("}}")
			if p.lookAhead("}}") {
				p.advanceN(2)
			}
			interps = append(interps, &Interpolation{
				Pos:  pos,
				Expr: strings.TrimSpace(expr),
				Raw:  expr, // 保存原始表达式文本（包含空格）
			})
			text.WriteString("{{")
			text.WriteString(expr)
			text.WriteString("}}")
			continue
		}
		r, size := utf8.DecodeRune(p.src[p.pos:])
		text.WriteRune(r)
		p.advanceN(size)
	}

	return text.String(), interps
}

// 辅助方法

func (p *parser) eof() bool {
	return p.pos >= len(p.src)
}

func (p *parser) currentPos() Pos {
	return Pos{File: p.file, Line: p.line, Col: p.col}
}

func (p *parser) peekChar() byte {
	if p.eof() {
		return 0
	}
	return p.src[p.pos]
}

func (p *parser) peekStr(n int) string {
	end := p.pos + n
	if end > len(p.src) {
		end = len(p.src)
	}
	return string(p.src[p.pos:end])
}

func (p *parser) lookAhead(s string) bool {
	return strings.HasPrefix(string(p.src[p.pos:]), s)
}

func (p *parser) advance() {
	if p.eof() {
		return
	}
	if p.src[p.pos] == '\n' {
		p.line++
		p.col = 1
	} else {
		p.col++
	}
	p.pos++
}

func (p *parser) advanceN(n int) {
	for i := 0; i < n && !p.eof(); i++ {
		p.advance()
	}
}

func (p *parser) skipWhitespace() {
	for !p.eof() {
		r, size := utf8.DecodeRune(p.src[p.pos:])
		if !unicode.IsSpace(r) {
			break
		}
		p.advanceN(size)
	}
}

func (p *parser) skipComment() {
	p.advanceN(4) // <!--
	for !p.eof() {
		if p.lookAhead("-->") {
			p.advanceN(3)
			return
		}
		p.advance()
	}
}

func (p *parser) consumeTag() {
	if p.lookAhead("<") {
		p.advance()
	}
}

func (p *parser) peekTag() string {
	saved := p.pos
	savedLine := p.line
	savedCol := p.col
	defer func() {
		p.pos = saved
		p.line = savedLine
		p.col = savedCol
	}()
	p.advance() // <
	return p.readTagName()
}

func (p *parser) readTagName() string {
	start := p.pos
	for !p.eof() {
		b := p.src[p.pos]
		if b == ' ' || b == '>' || b == '/' || b == '\t' || b == '\n' || b == '\r' {
			break
		}
		p.advance()
	}
	return string(p.src[start:p.pos])
}

func (p *parser) readAttrName() string {
	start := p.pos
	for !p.eof() {
		b := p.src[p.pos]
		if b == '=' || b == ' ' || b == '>' || b == '/' || b == '\t' || b == '\n' || b == '\r' {
			break
		}
		p.advance()
	}
	return string(p.src[start:p.pos])
}

func (p *parser) readUntil(stop byte) string {
	start := p.pos
	for !p.eof() && p.src[p.pos] != stop {
		p.advance()
	}
	return string(p.src[start:p.pos])
}

func (p *parser) readUntilStr(stop string) string {
	start := p.pos
	for !p.eof() && !p.lookAhead(stop) {
		p.advance()
	}
	return string(p.src[start:p.pos])
}

func (p *parser) readUnquotedValue() string {
	start := p.pos
	for !p.eof() {
		b := p.src[p.pos]
		if b == ' ' || b == '>' || b == '/' || b == '\t' || b == '\n' || b == '\r' {
			break
		}
		p.advance()
	}
	return string(p.src[start:p.pos])
}

func (p *parser) skipToNextTag() {
	depth := 0
	for !p.eof() {
		if p.lookAhead("<") {
			if p.lookAhead("</") {
				depth--
				if depth <= 0 {
					// 跳过整个闭合标签
					for !p.eof() && !p.lookAhead(">") {
						p.advance()
					}
					if p.lookAhead(">") {
						p.advance()
					}
					return
				}
			} else {
				depth++
			}
		}
		p.advance()
	}
}

func (p *parser) errf(format string, args ...any) error {
	pos := p.currentPos()
	return fmt.Errorf("%s: "+format, append([]any{pos}, args...)...)
}

func (p *parser) errAt(pos Pos, format string, args ...any) error {
	return fmt.Errorf("%s: "+format, append([]any{pos}, args...)...)
}
