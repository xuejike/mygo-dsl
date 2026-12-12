// Package expr 实现 DSL 表达式的词法、语法分析与求值。
package expr

import (
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Expr 是编译后的表达式。
type Expr interface {
	Eval(ctx Context) (any, error)
	String() string
}

// ConstExpr 标记纯常量表达式（可在编译期完全求值）。
// P1-3 优化：编译期常量折叠后，DSL 层可将此类"动态"属性转为静态。
type ConstExpr interface {
	Expr
	// ConstValue 返回预计算结果；仅当表达式为纯常量时有效。
	ConstValue() any
}

// Context 提供表达式求值所需的外部值。
type Context interface {
	GetVar(name string) (any, bool)
	CallFunc(name string, args []any) (any, error)
}

// Compile 编译表达式字符串。
// E3 修复：添加 recover 防止解析器 panic 导致整个进程崩溃。
func Compile(src string) (expr Expr, err error) {
	defer func() {
		if r := recover(); r != nil {
			expr = nil
			err = fmt.Errorf("表达式解析 panic: %v", r)
		}
	}()

	l := &lexer{src: src}
	tokens, err := l.tokenize()
	if err != nil {
		return nil, err
	}
	p := &exprParser{tokens: tokens, src: src}
	expr, err = p.parseExpr()
	if err != nil {
		return nil, err
	}
	if p.pos < len(p.tokens) && p.tokens[p.pos].kind != tokEOF {
		return nil, fmt.Errorf("位置 %d: 多余的输入", p.tokens[p.pos].pos)
	}
	// P1-3 优化：常量折叠，将纯常量子表达式预求值为 literalExpr
	expr = foldConstants(expr)
	return expr, nil
}

// 词法分析

type tokenKind int

const (
	tokEOF tokenKind = iota
	tokNumber
	tokString
	tokBool
	tokIdent
	tokPlus
	tokMinus
	tokStar
	tokSlash
	tokPercent
	tokEq       // ==
	tokNeq      // !=
	tokLt       // <
	tokLte      // <=
	tokGt       // >
	tokGte      // >=
	tokAnd      // &&
	tokOr       // ||
	tokNot      // !
	tokQuestion // ?
	tokColon    // :
	tokDot      // .
	tokComma    // ,
	tokLParen   // (
	tokRParen   // )
	tokLBracket // [
	tokRBracket // ]
)

type token struct {
	kind tokenKind
	val  string
	pos  int // 表达式内偏移
}

type lexer struct {
	src  string
	pos  int
	line int
	col  int
}

func (l *lexer) tokenize() ([]token, error) {
	var tokens []token
	for l.pos < len(l.src) {
		l.skipSpace()
		if l.pos >= len(l.src) {
			break
		}
		start := l.pos
		ch := l.src[l.pos]

		switch {
		case ch == '+':
			tokens = append(tokens, token{tokPlus, "+", start})
			l.pos++
		case ch == '-':
			tokens = append(tokens, token{tokMinus, "-", start})
			l.pos++
		case ch == '*':
			tokens = append(tokens, token{tokStar, "*", start})
			l.pos++
		case ch == '/':
			tokens = append(tokens, token{tokSlash, "/", start})
			l.pos++
		case ch == '%':
			tokens = append(tokens, token{tokPercent, "%", start})
			l.pos++
		case ch == '(':
			tokens = append(tokens, token{tokLParen, "(", start})
			l.pos++
		case ch == ')':
			tokens = append(tokens, token{tokRParen, ")", start})
			l.pos++
		case ch == '[':
			tokens = append(tokens, token{tokLBracket, "[", start})
			l.pos++
		case ch == ']':
			tokens = append(tokens, token{tokRBracket, "]", start})
			l.pos++
		case ch == ',':
			tokens = append(tokens, token{tokComma, ",", start})
			l.pos++
		case ch == '.':
			tokens = append(tokens, token{tokDot, ".", start})
			l.pos++
		case ch == '?':
			tokens = append(tokens, token{tokQuestion, "?", start})
			l.pos++
		case ch == ':':
			tokens = append(tokens, token{tokColon, ":", start})
			l.pos++
		case ch == '=' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '=':
			tokens = append(tokens, token{tokEq, "==", start})
			l.pos += 2
		case ch == '!' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '=':
			tokens = append(tokens, token{tokNeq, "!=", start})
			l.pos += 2
		case ch == '!':
			tokens = append(tokens, token{tokNot, "!", start})
			l.pos++
		case ch == '<' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '=':
			tokens = append(tokens, token{tokLte, "<=", start})
			l.pos += 2
		case ch == '<':
			tokens = append(tokens, token{tokLt, "<", start})
			l.pos++
		case ch == '>' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '=':
			tokens = append(tokens, token{tokGte, ">=", start})
			l.pos += 2
		case ch == '>':
			tokens = append(tokens, token{tokGt, ">", start})
			l.pos++
		case ch == '&' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '&':
			tokens = append(tokens, token{tokAnd, "&&", start})
			l.pos += 2
		case ch == '|' && l.pos+1 < len(l.src) && l.src[l.pos+1] == '|':
			tokens = append(tokens, token{tokOr, "||", start})
			l.pos += 2
		case ch == '"' || ch == '\'':
			s, err := l.readString()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, token{tokString, s, start})
		case isDigit(ch):
			num := l.readNumber()
			tokens = append(tokens, token{tokNumber, num, start})
		case isIdentStart(ch):
			ident := l.readIdent()
			if ident == "true" || ident == "false" {
				tokens = append(tokens, token{tokBool, ident, start})
			} else {
				tokens = append(tokens, token{tokIdent, ident, start})
			}
		default:
			return nil, fmt.Errorf("位置 %d: 意外字符 %q", l.pos, string(ch))
		}
	}
	tokens = append(tokens, token{tokEOF, "", l.pos})
	return tokens, nil
}

func (l *lexer) skipSpace() {
	for l.pos < len(l.src) {
		r, size := utf8.DecodeRuneInString(l.src[l.pos:])
		if !unicode.IsSpace(r) {
			break
		}
		l.pos += size
	}
}

func (l *lexer) readString() (string, error) {
	quote := l.src[l.pos]
	l.pos++
	var buf strings.Builder
	for l.pos < len(l.src) {
		ch := l.src[l.pos]
		if ch == '\\' {
			l.pos++
			if l.pos >= len(l.src) {
				return "", fmt.Errorf("位置 %d: 字符串未终止", l.pos)
			}
			switch l.src[l.pos] {
			case 'n':
				buf.WriteByte('\n')
			case 't':
				buf.WriteByte('\t')
			case '\\':
				buf.WriteByte('\\')
			case '\'':
				buf.WriteByte('\'')
			case '"':
				buf.WriteByte('"')
			default:
				buf.WriteByte(l.src[l.pos])
			}
			l.pos++
			continue
		}
		if ch == quote {
			l.pos++
			return buf.String(), nil
		}
		buf.WriteByte(ch)
		l.pos++
	}
	return "", fmt.Errorf("位置 %d: 字符串未终止", l.pos)
}

func (l *lexer) readNumber() string {
	start := l.pos
	for l.pos < len(l.src) && (isDigit(l.src[l.pos]) || l.src[l.pos] == '.') {
		l.pos++
	}
	return l.src[start:l.pos]
}

func (l *lexer) readIdent() string {
	start := l.pos
	for l.pos < len(l.src) && isIdentPart(l.src[l.pos]) {
		l.pos++
	}
	return l.src[start:l.pos]
}

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isIdentStart(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_' || ch == '$'
}

func isIdentPart(ch byte) bool {
	return isIdentStart(ch) || isDigit(ch)
}

// 语法分析（递归下降）

type exprParser struct {
	tokens []token
	pos    int
	src    string
	depth  int // E3 修复：递归深度
}

const maxExprDepth = 100 // 最大递归深度

func (p *exprParser) peek() token {
	if p.pos >= len(p.tokens) {
		return token{kind: tokEOF}
	}
	return p.tokens[p.pos]
}

func (p *exprParser) advance() token {
	t := p.peek()
	p.pos++
	return t
}

func (p *exprParser) expect(kind tokenKind) (token, error) {
	t := p.peek()
	if t.kind != kind {
		return t, fmt.Errorf("位置 %d: 期望 %v，得到 %q", t.pos, kindName(kind), t.val)
	}
	p.pos++
	return t, nil
}

// checkDepth 检查递归深度，防止栈溢出（E3 修复）。
func (p *exprParser) checkDepth() error {
	p.depth++
	if p.depth > maxExprDepth {
		return fmt.Errorf("表达式嵌套过深（超过 %d 层）", maxExprDepth)
	}
	return nil
}

func (p *exprParser) decDepth() {
	if p.depth > 0 {
		p.depth--
	}
}

func kindName(k tokenKind) string {
	switch k {
	case tokEOF:
		return "EOF"
	case tokNumber:
		return "数字"
	case tokString:
		return "字符串"
	case tokBool:
		return "布尔"
	case tokIdent:
		return "标识符"
	case tokRParen:
		return ")"
	case tokRBracket:
		return "]"
	default:
		return fmt.Sprintf("token(%d)", k)
	}
}

func (p *exprParser) parseExpr() (Expr, error) {
	return p.parseTernary()
}

func (p *exprParser) parseTernary() (Expr, error) {
	if err := p.checkDepth(); err != nil {
		return nil, err
	}
	defer p.decDepth()

	cond, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	if p.peek().kind == tokQuestion {
		p.advance()
		then, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokColon); err != nil {
			return nil, err
		}
		else_, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		return &ternaryExpr{cond: cond, then: then, else_: else_}, nil
	}
	return cond, nil
}

func (p *exprParser) parseOr() (Expr, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokOr {
		p.advance()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: "||", left: left, right: right}
	}
	return left, nil
}

func (p *exprParser) parseAnd() (Expr, error) {
	left, err := p.parseEquality()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokAnd {
		p.advance()
		right, err := p.parseEquality()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: "&&", left: left, right: right}
	}
	return left, nil
}

func (p *exprParser) parseEquality() (Expr, error) {
	left, err := p.parseComparison()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokEq || p.peek().kind == tokNeq {
		op := p.advance().val
		right, err := p.parseComparison()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *exprParser) parseComparison() (Expr, error) {
	left, err := p.parseAdd()
	if err != nil {
		return nil, err
	}
	for {
		k := p.peek().kind
		if k == tokLt || k == tokLte || k == tokGt || k == tokGte {
			op := p.advance().val
			right, err := p.parseAdd()
			if err != nil {
				return nil, err
			}
			left = &binaryExpr{op: op, left: left, right: right}
		} else {
			break
		}
	}
	return left, nil
}

func (p *exprParser) parseAdd() (Expr, error) {
	left, err := p.parseMul()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokPlus || p.peek().kind == tokMinus {
		op := p.advance().val
		right, err := p.parseMul()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *exprParser) parseMul() (Expr, error) {
	left, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for p.peek().kind == tokStar || p.peek().kind == tokSlash || p.peek().kind == tokPercent {
		op := p.advance().val
		right, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &binaryExpr{op: op, left: left, right: right}
	}
	return left, nil
}

func (p *exprParser) parseUnary() (Expr, error) {
	if p.peek().kind == tokNot {
		p.advance()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &unaryExpr{op: "!", operand: operand}, nil
	}
	if p.peek().kind == tokMinus {
		p.advance()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &unaryExpr{op: "-", operand: operand}, nil
	}
	return p.parsePostfix()
}

func (p *exprParser) parsePostfix() (Expr, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	for {
		if p.peek().kind == tokDot {
			p.advance()
			name, err := p.expect(tokIdent)
			if err != nil {
				return nil, err
			}
			if p.peek().kind == tokLParen {
				// 方法调用
				p.advance()
				args, err := p.parseArgList()
				if err != nil {
					return nil, err
				}
				if _, err := p.expect(tokRParen); err != nil {
					return nil, err
				}
				expr = &methodCallExpr{obj: expr, method: name.val, args: args}
			} else {
				expr = &memberExpr{obj: expr, name: name.val}
			}
		} else if p.peek().kind == tokLParen {
			// 函数调用
			if ident, ok := expr.(*identExpr); ok {
				p.advance()
				args, err := p.parseArgList()
				if err != nil {
					return nil, err
				}
				if _, err := p.expect(tokRParen); err != nil {
					return nil, err
				}
				expr = &callExpr{name: ident.name, args: args}
			} else {
				break
			}
		} else {
			break
		}
	}
	return expr, nil
}

func (p *exprParser) parseArgList() ([]Expr, error) {
	var args []Expr
	if p.peek().kind == tokRParen {
		return args, nil
	}
	arg, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	args = append(args, arg)
	for p.peek().kind == tokComma {
		p.advance()
		arg, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
	}
	return args, nil
}

func (p *exprParser) parsePrimary() (Expr, error) {
	t := p.peek()
	switch t.kind {
	case tokNumber:
		p.advance()
		f, err := strconv.ParseFloat(t.val, 64)
		if err != nil {
			return nil, fmt.Errorf("位置 %d: 无效数字 %q", t.pos, t.val)
		}
		return &literalExpr{val: f}, nil
	case tokString:
		p.advance()
		return &literalExpr{val: t.val}, nil
	case tokBool:
		p.advance()
		return &literalExpr{val: t.val == "true"}, nil
	case tokIdent:
		p.advance()
		return &identExpr{name: t.val}, nil
	case tokLParen:
		p.advance()
		expr, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if _, err := p.expect(tokRParen); err != nil {
			return nil, err
		}
		return expr, nil
	case tokLBracket:
		p.advance()
		return p.parseArray()
	default:
		return nil, fmt.Errorf("位置 %d: 意外的 %q", t.pos, t.val)
	}
}

func (p *exprParser) parseArray() (Expr, error) {
	var elems []Expr
	if p.peek().kind == tokRBracket {
		p.advance()
		return &arrayExpr{elems: elems}, nil
	}
	elem, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	elems = append(elems, elem)
	for p.peek().kind == tokComma {
		p.advance()
		elem, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		elems = append(elems, elem)
	}
	if _, err := p.expect(tokRBracket); err != nil {
		return nil, err
	}
	return &arrayExpr{elems: elems}, nil
}

// 表达式节点类型

type literalExpr struct{ val any }

func (e *literalExpr) Eval(ctx Context) (any, error) { return e.val, nil }
func (e *literalExpr) String() string                { return fmt.Sprintf("%v", e.val) }
func (e *literalExpr) ConstValue() any               { return e.val }

type identExpr struct{ name string }

func (e *identExpr) Eval(ctx Context) (any, error) {
	v, ok := ctx.GetVar(e.name)
	if !ok {
		return nil, fmt.Errorf("未定义变量 %q", e.name)
	}
	return v, nil
}
func (e *identExpr) String() string { return e.name }

type binaryExpr struct {
	op    string
	left  Expr
	right Expr
}

func (e *binaryExpr) Eval(ctx Context) (any, error) {
	l, err := e.left.Eval(ctx)
	if err != nil {
		return nil, err
	}
	// P2 修复：|| 和 && 返回操作数值而非 bool（与 Vue/JS 语义一致）
	// 短路求值
	if e.op == "&&" {
		if !ToBool(l) {
			return l, nil // 返回左操作数（falsy 值）
		}
		r, err := e.right.Eval(ctx)
		if err != nil {
			return nil, err
		}
		return r, nil // 返回右操作数
	}
	if e.op == "||" {
		if ToBool(l) {
			return l, nil // 返回左操作数（truthy 值）
		}
		r, err := e.right.Eval(ctx)
		if err != nil {
			return nil, err
		}
		return r, nil // 返回右操作数
	}
	r, err := e.right.Eval(ctx)
	if err != nil {
		return nil, err
	}
	return evalBinary(e.op, l, r)
}
func (e *binaryExpr) String() string { return fmt.Sprintf("(%s %s %s)", e.left, e.op, e.right) }

type unaryExpr struct {
	op      string
	operand Expr
}

func (e *unaryExpr) Eval(ctx Context) (any, error) {
	v, err := e.operand.Eval(ctx)
	if err != nil {
		return nil, err
	}
	switch e.op {
	case "!":
		return !ToBool(v), nil
	case "-":
		f, ok := ToFloat(v)
		if !ok {
			return nil, fmt.Errorf("一元 - 需要数字")
		}
		return -f, nil
	}
	return nil, fmt.Errorf("未知一元运算符 %q", e.op)
}
func (e *unaryExpr) String() string { return fmt.Sprintf("(%s%s)", e.op, e.operand) }

type ternaryExpr struct {
	cond  Expr
	then  Expr
	else_ Expr
}

func (e *ternaryExpr) Eval(ctx Context) (any, error) {
	c, err := e.cond.Eval(ctx)
	if err != nil {
		return nil, err
	}
	if ToBool(c) {
		return e.then.Eval(ctx)
	}
	return e.else_.Eval(ctx)
}
func (e *ternaryExpr) String() string { return fmt.Sprintf("(%s ? %s : %s)", e.cond, e.then, e.else_) }

type memberExpr struct {
	obj  Expr
	name string
}

func (e *memberExpr) Eval(ctx Context) (any, error) {
	obj, err := e.obj.Eval(ctx)
	if err != nil {
		return nil, err
	}
	// 支持 theme.xxx 等成员访问
	if m, ok := obj.(MemberAccessor); ok {
		return m.GetMember(e.name)
	}
	// 回退：struct / *struct / map[string]T 通过反射取成员（如 v-for 的元素）
	if v, ok, err := reflectMember(obj, e.name); ok || err != nil {
		return v, err
	}
	return nil, fmt.Errorf("类型不支持成员访问 .%s", e.name)
}
func (e *memberExpr) String() string { return fmt.Sprintf("%s.%s", e.obj, e.name) }

type methodCallExpr struct {
	obj    Expr
	method string
	args   []Expr
}

func (e *methodCallExpr) Eval(ctx Context) (any, error) {
	obj, err := e.obj.Eval(ctx)
	if err != nil {
		return nil, err
	}
	var argVals []any
	for _, a := range e.args {
		v, err := a.Eval(ctx)
		if err != nil {
			return nil, err
		}
		argVals = append(argVals, v)
	}
	if m, ok := obj.(MethodCaller); ok {
		return m.CallMethod(e.method, argVals)
	}
	return nil, fmt.Errorf("类型不支持方法调用 .%s()", e.method)
}
func (e *methodCallExpr) String() string { return fmt.Sprintf("%s.%s(...)", e.obj, e.method) }

type callExpr struct {
	name string
	args []Expr
}

func (e *callExpr) Eval(ctx Context) (any, error) {
	var argVals []any
	for _, a := range e.args {
		v, err := a.Eval(ctx)
		if err != nil {
			return nil, err
		}
		argVals = append(argVals, v)
	}
	return ctx.CallFunc(e.name, argVals)
}
func (e *callExpr) String() string { return fmt.Sprintf("%s(...)", e.name) }

type arrayExpr struct{ elems []Expr }

func (e *arrayExpr) Eval(ctx Context) (any, error) {
	var result []any
	for _, el := range e.elems {
		v, err := el.Eval(ctx)
		if err != nil {
			return nil, err
		}
		result = append(result, v)
	}
	return result, nil
}
func (e *arrayExpr) String() string { return "[...]" }

// MemberAccessor 支持成员访问的接口。
type MemberAccessor interface {
	GetMember(name string) (any, error)
}

// MethodCaller 支持方法调用的接口。
type MethodCaller interface {
	CallMethod(name string, args []any) (any, error)
}

// 辅助函数

// ToBool 统一真值规则（P2 修复：与 render.toBool 保持一致，支持所有数值类型）。
func ToBool(v any) bool {
	switch val := v.(type) {
	case bool:
		return val
	case float64:
		return val != 0
	case float32:
		return val != 0
	case int:
		return val != 0
	case int8:
		return val != 0
	case int16:
		return val != 0
	case int32:
		return val != 0
	case int64:
		return val != 0
	case uint:
		return val != 0
	case uint8:
		return val != 0
	case uint16:
		return val != 0
	case uint32:
		return val != 0
	case uint64:
		return val != 0
	case string:
		return val != ""
	case nil:
		return false
	default:
		// 使用反射检查零值
		rv := reflect.ValueOf(v)
		switch rv.Kind() {
		case reflect.Ptr, reflect.Interface, reflect.Map, reflect.Chan, reflect.Func:
			return !rv.IsNil()
		case reflect.Slice:
			// 空切片为 false，非空切片为 true
			return rv.Len() > 0
		case reflect.Struct:
			return true // 非空结构体为 true
		default:
			return true
		}
	}
}

// ToFloat 将各种数值类型转换为 float64（E2 修复：支持所有数值类型）。
func ToFloat(v any) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int8:
		return float64(val), true
	case int16:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case uint:
		return float64(val), true
	case uint8:
		return float64(val), true
	case uint16:
		return float64(val), true
	case uint32:
		return float64(val), true
	case uint64:
		return float64(val), true
	default:
		return 0, false
	}
}

func evalBinary(op string, l, r any) (any, error) {
	// 字符串拼接
	if op == "+" {
		if ls, ok := l.(string); ok {
			if rs, ok := r.(string); ok {
				return ls + rs, nil
			}
		}
	}
	// 比较 - E1 修复：类型安全的相等比较
	switch op {
	case "==":
		eq, err := isEqual(l, r)
		if err != nil {
			return nil, err
		}
		return eq, nil
	case "!=":
		eq, err := isEqual(l, r)
		if err != nil {
			return nil, err
		}
		return !eq, nil
	}
	// 数字运算
	lf, lok := ToFloat(l)
	rf, rok := ToFloat(r)
	if !lok || !rok {
		return nil, fmt.Errorf("运算符 %s 需要数字操作数", op)
	}
	switch op {
	case "+":
		return lf + rf, nil
	case "-":
		return lf - rf, nil
	case "*":
		return lf * rf, nil
	case "/":
		if rf == 0 {
			return nil, fmt.Errorf("除以零")
		}
		return lf / rf, nil
	case "%":
		if rf == 0 {
			return nil, fmt.Errorf("除以零")
		}
		// 使用 math.Mod，避免 int(rf)==0（如 rf=0.5）时触发运行时 panic
		if math.IsNaN(lf) || math.IsNaN(rf) || math.IsInf(lf, 0) {
			return nil, fmt.Errorf("取模运算数无效")
		}
		return math.Mod(lf, rf), nil
	case "<":
		return lf < rf, nil
	case "<=":
		return lf <= rf, nil
	case ">":
		return lf > rf, nil
	case ">=":
		return lf >= rf, nil
	}
	return nil, fmt.Errorf("未知运算符 %q", op)
}

// isEqual 类型安全地比较两个值是否相等（E1 修复）。
// 数值类型归一化后比较，字符串只与字符串比较，不同类型返回 false。
func isEqual(l, r any) (bool, error) {
	// nil 比较
	if l == nil && r == nil {
		return true, nil
	}
	if l == nil || r == nil {
		return false, nil
	}

	// 字符串比较：只与字符串比较
	ls, lok := l.(string)
	rs, rok := r.(string)
	if lok && rok {
		return ls == rs, nil
	}
	if lok != rok {
		return false, nil // 字符串与非字符串不相等
	}

	// bool 比较
	lb, lbok := l.(bool)
	rb, rbok := r.(bool)
	if lbok && rbok {
		return lb == rb, nil
	}
	if lbok != rbok {
		return false, nil
	}

	// 数值比较：归一化为 float64
	lf, lfok := ToFloat(l)
	rf, rfok := ToFloat(r)
	if lfok && rfok {
		return lf == rf, nil
	}

	// 其他类型使用 reflect.DeepEqual
	return reflect.DeepEqual(l, r), nil
}

// reflectMember 对 struct、*struct、map[string]T 做成员访问。
// 字段查找顺序：精确名 → 首字母大写 → mgv tag 名 → 忽略大小写。
// 第二个返回值表示 obj 是否属于可处理的类型。
func reflectMember(obj any, name string) (any, bool, error) {
	rv := reflect.ValueOf(obj)
	for rv.IsValid() && (rv.Kind() == reflect.Ptr || rv.Kind() == reflect.Interface) {
		if rv.IsNil() {
			return nil, true, fmt.Errorf("空值不支持成员访问 .%s", name)
		}
		rv = rv.Elem()
	}
	if !rv.IsValid() {
		return nil, false, nil
	}
	switch rv.Kind() {
	case reflect.Map:
		if rv.Type().Key().Kind() != reflect.String {
			return nil, false, nil
		}
		mv := rv.MapIndex(reflect.ValueOf(name).Convert(rv.Type().Key()))
		if !mv.IsValid() {
			return nil, true, fmt.Errorf("map 中没有键 %q", name)
		}
		return mv.Interface(), true, nil
	case reflect.Struct:
		t := rv.Type()
		idx := -1
		for i := 0; i < t.NumField() && idx < 0; i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			if f.Name == name {
				idx = i
			}
		}
		for i := 0; i < t.NumField() && idx < 0; i++ {
			f := t.Field(i)
			if !f.IsExported() {
				continue
			}
			tag := strings.SplitN(f.Tag.Get("mgv"), ",", 2)[0]
			if (tag != "" && tag == name) || strings.EqualFold(f.Name, name) {
				idx = i
			}
		}
		if idx < 0 {
			return nil, true, fmt.Errorf("结构体 %s 没有字段 %q", t.Name(), name)
		}
		return rv.Field(idx).Interface(), true, nil
	}
	return nil, false, nil
}

// Refs 返回表达式引用的变量名与函数名（去重，按首次出现顺序）。
// 成员访问 a.b 只记录根变量 a；方法调用 a.m() 记录根变量 a，不记录 m。
func Refs(e Expr) (vars, funcs []string) {
	seenV, seenF := map[string]bool{}, map[string]bool{}
	var walk func(Expr)
	walk = func(x Expr) {
		switch n := x.(type) {
		case *identExpr:
			if !seenV[n.name] {
				seenV[n.name] = true
				vars = append(vars, n.name)
			}
		case *binaryExpr:
			walk(n.left)
			walk(n.right)
		case *unaryExpr:
			walk(n.operand)
		case *ternaryExpr:
			walk(n.cond)
			walk(n.then)
			walk(n.else_)
		case *memberExpr:
			walk(n.obj)
		case *methodCallExpr:
			walk(n.obj)
			for _, a := range n.args {
				walk(a)
			}
		case *callExpr:
			if !seenF[n.name] {
				seenF[n.name] = true
				funcs = append(funcs, n.name)
			}
			for _, a := range n.args {
				walk(a)
			}
		case *arrayExpr:
			for _, el := range n.elems {
				walk(el)
			}
		}
	}
	if e != nil {
		walk(e)
	}
	return vars, funcs
}

// HasMemberAccess 判断表达式是否包含成员访问（如 a.b）。
// P2-3 优化：用于决定是否启用依赖追踪（复杂表达式才值得追踪）。
func HasMemberAccess(e Expr) bool {
	if e == nil {
		return false
	}
	switch n := e.(type) {
	case *memberExpr:
		return true
	case *binaryExpr:
		return HasMemberAccess(n.left) || HasMemberAccess(n.right)
	case *unaryExpr:
		return HasMemberAccess(n.operand)
	case *ternaryExpr:
		return HasMemberAccess(n.cond) || HasMemberAccess(n.then) || HasMemberAccess(n.else_)
	case *methodCallExpr:
		return true // 方法调用也包含成员访问
	case *callExpr:
		for _, a := range n.args {
			if HasMemberAccess(a) {
				return true
			}
		}
	case *arrayExpr:
		for _, el := range n.elems {
			if HasMemberAccess(el) {
				return true
			}
		}
	}
	return false
}

// P1-3 优化：常量折叠
// foldConstants 递归折叠纯常量子表达式为 literalExpr。
// 安全求值：只折叠不会 panic 且无副作用的表达式。
func foldConstants(e Expr) Expr {
	if e == nil {
		return nil
	}
	switch n := e.(type) {
	case *literalExpr:
		return n
	case *binaryExpr:
		n.left = foldConstants(n.left)
		n.right = foldConstants(n.right)
		// 两边都是常量 → 折叠（排除除零等运行时错误）
		if ll, ok := n.left.(*literalExpr); ok {
			if rr, ok2 := n.right.(*literalExpr); ok2 {
				if val, err := evalBinary(n.op, ll.val, rr.val); err == nil {
					return &literalExpr{val: val}
				}
			}
		}
		// && 和 || 短路：左操作数为常量时可简化
		if ll, ok := n.left.(*literalExpr); ok {
			if n.op == "&&" && !ToBool(ll.val) {
				return ll // 短路返回左操作数
			}
			if n.op == "||" && ToBool(ll.val) {
				return ll // 短路返回左操作数
			}
		}
		return n
	case *unaryExpr:
		n.operand = foldConstants(n.operand)
		if ll, ok := n.operand.(*literalExpr); ok {
			switch n.op {
			case "!":
				return &literalExpr{val: !ToBool(ll.val)}
			case "-":
				if f, ok := ToFloat(ll.val); ok {
					return &literalExpr{val: -f}
				}
			}
		}
		return n
	case *ternaryExpr:
		n.cond = foldConstants(n.cond)
		n.then = foldConstants(n.then)
		n.else_ = foldConstants(n.else_)
		if ll, ok := n.cond.(*literalExpr); ok {
			if ToBool(ll.val) {
				return n.then
			}
			return n.else_
		}
		return n
	case *arrayExpr:
		allConst := true
		for i, el := range n.elems {
			n.elems[i] = foldConstants(el)
			if _, ok := n.elems[i].(*literalExpr); !ok {
				allConst = false
			}
		}
		if allConst {
			// 整个数组是常量 → 预计算
			vals := make([]any, len(n.elems))
			for i, el := range n.elems {
				vals[i] = el.(*literalExpr).val
			}
			return &literalExpr{val: vals}
		}
		return n
	default:
		// identExpr, memberExpr, callExpr, methodCallExpr 等含变量引用，不折叠
		return n
	}
}
