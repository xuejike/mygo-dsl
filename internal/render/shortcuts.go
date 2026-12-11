package render

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/xuejike/mygo-dsl/internal/parser"
)

// applyShortcuts 按声明顺序注册本帧生效的快捷键。
// :when 为假的声明跳过；global 用 OnWindowShortcut，其余用 OnShortcut。
// 修饰键/键名与动作闭包均在加载期预解析（见 PrepareShortcuts），此处仅求值 :when。
func (r *Renderer) applyShortcuts(c *ui.Context) {
	for _, s := range r.shortcuts {
		if s.WhenExpr != nil {
			val, err := r.evalExpr(s.WhenExpr)
			if err != nil {
				r.logError(parser.Pos{}, err)
				continue
			}
			if !toBool(val) {
				continue
			}
		}
		if s.Global {
			c.OnWindowShortcut(s.Mods, s.KeyCode, s.fn)
		} else {
			c.OnShortcut(s.Mods, s.KeyCode, s.fn)
		}
	}
}

// PrepareShortcuts 在加载期预解析修饰键/键名并预建动作闭包，避免每帧重复开销。
// 动作参数已在 compileShortcut 期预编译，闭包只对预编译表达式求值后分发。
func (r *Renderer) PrepareShortcuts() error {
	for _, s := range r.shortcuts {
		mods, err := ParseMods(s.Mod)
		if err != nil {
			return err
		}
		key, err := ParseKeyName(s.Key)
		if err != nil {
			return err
		}
		s.Mods, s.KeyCode = mods, key
		// 使用预编译字段，触发路径零解析零编译
		actionName := s.ActionName
		argExprs := s.ActionArgExprs
		s.fn = func() { r.callAction(actionName, argExprs, parser.Pos{}) }
	}
	return nil
}

// ParseMods 解析修饰键串："Cmd"、"Shift"、"Cmd+Shift" 等，空串为无修饰键。
func ParseMods(s string) (ui.Modifiers, error) {
	var m ui.Modifiers
	if strings.TrimSpace(s) == "" {
		return 0, nil
	}
	for _, part := range strings.Split(s, "+") {
		switch strings.TrimSpace(part) {
		case "Cmd", "Command":
			m |= ui.Cmd
		case "Ctrl", "Control":
			m |= ui.Ctrl
		case "Alt", "Option":
			m |= ui.Alt
		case "Shift":
			m |= ui.Shift
		case "Super", "Win", "Meta":
			m |= ui.Super
		case "":
			// 忽略空段
		default:
			return 0, fmt.Errorf("未知修饰键 %q", part)
		}
	}
	return m, nil
}

// ParseKeyName 解析键名：字母、数字、F1–F12 与命名键。
func ParseKeyName(s string) (ui.Key, error) {
	s = strings.TrimSpace(s)
	if len(s) == 1 {
		ch := s[0]
		switch {
		case ch >= 'A' && ch <= 'Z':
			return ui.KeyA + ui.Key(ch-'A'), nil
		case ch >= 'a' && ch <= 'z':
			return ui.KeyA + ui.Key(ch-'a'), nil
		case ch >= '0' && ch <= '9':
			return ui.Key0 + ui.Key(ch-'0'), nil
		}
	}
	if strings.HasPrefix(s, "F") || strings.HasPrefix(s, "f") {
		var n int
		if _, err := fmt.Sscanf(s[1:], "%d", &n); err == nil && n >= 1 && n <= 12 {
			return ui.KeyF1 + ui.Key(n-1), nil
		}
	}
	switch s {
	case "Enter", "Return":
		return ui.KeyEnter, nil
	case "Escape", "Esc":
		return ui.KeyEscape, nil
	case "Delete", "Del":
		return ui.KeyDelete, nil
	case "Backspace":
		return ui.KeyBackspace, nil
	case "Tab":
		return ui.KeyTab, nil
	case "Space":
		return ui.KeySpace, nil
	case "Up":
		return ui.KeyUp, nil
	case "Down":
		return ui.KeyDown, nil
	case "Left":
		return ui.KeyLeft, nil
	case "Right":
		return ui.KeyRight, nil
	case "Home":
		return ui.KeyHome, nil
	case "End":
		return ui.KeyEnd, nil
	case "PageUp":
		return ui.KeyPageUp, nil
	case "PageDown":
		return ui.KeyPageDown, nil
	case "Insert":
		return ui.KeyInsert, nil
	}
	return 0, fmt.Errorf("未知键名 %q", s)
}
