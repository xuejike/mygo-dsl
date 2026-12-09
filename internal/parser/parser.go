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
	Pos   Pos
	Name  string
	Theme string
	Root  *Node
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
	VModel         string
	SelfClosing    bool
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

// Parse 解析 .mgv 文件内容，返回模板列表、快捷键列表和错误列表。
func Parse(filename string, src []byte) ([]*Template, []*Shortcut, []error) {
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

func (p *parser) parse() ([]*Template, []*Shortcut, []error) {
	var templates []*Template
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

		// 期望 <template> 或 <shortcuts>
		if !p.lookAhead("<") {
			errs = append(errs, p.errf("期望 <template> 或 <shortcuts>，得到 %q", p.peekChar()))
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
			errs = append(errs, p.errf("顶层只允许 <template> 和 <shortcuts>，得到 <%s>", tag))
			p.skipToNextTag()
		}
	}

	return templates, shortcuts, errs
}

func (p *parser) parseTemplate() (*Template, error) {
	pos := p.currentPos()
	// 消费 <template
	p.consumeTag()
	attrs := p.parseAttrs()

	name := ""
	theme := ""
	for _, a := range attrs {
		switch a.Name {
		case "name":
			name = a.Value
		case "theme":
			theme = a.Value
		}
	}
	if name == "" {
		return nil, p.errAt(pos, "<template> 缺少 name 属性")
	}

	// 自闭合？
	if p.lookAhead("/>") {
		p.advanceN(2)
		return &Template{Pos: pos, Name: name, Theme: theme}, nil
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

	return &Template{Pos: pos, Name: name, Theme: theme, Root: root}, nil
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
			node.VModel = a.Value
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
