package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// themeAccessor 把 *ui.Theme 暴露为表达式中的 theme 变量，
// 支持 theme.textMuted、theme.accent.alpha(0.85)、theme.space(2) 等写法。
type themeAccessor struct{ t *ui.Theme }

// GetMember 实现 expr.MemberAccessor：颜色成员返回 colorAccessor，度量返回 float64。
func (a themeAccessor) GetMember(name string) (any, error) {
	t := a.t
	switch name {
	case "dark":
		return t.Dark, nil
	case "background":
		return colorAccessor{t.Background}, nil
	case "surface":
		return colorAccessor{t.Surface}, nil
	case "surfaceHover":
		return colorAccessor{t.SurfaceHover}, nil
	case "surfacePressed":
		return colorAccessor{t.SurfacePressed}, nil
	case "border":
		return colorAccessor{t.Border}, nil
	case "text":
		return colorAccessor{t.Text}, nil
	case "textMuted":
		return colorAccessor{t.TextMuted}, nil
	case "accent":
		return colorAccessor{t.Accent}, nil
	case "accentHover":
		return colorAccessor{t.AccentHover}, nil
	case "accentPressed":
		return colorAccessor{t.AccentPressed}, nil
	case "accentText":
		return colorAccessor{t.AccentText}, nil
	case "inactiveAccent":
		return colorAccessor{t.InactiveAccent}, nil
	case "danger":
		return colorAccessor{t.Danger}, nil
	case "warning":
		return colorAccessor{t.Warning}, nil
	case "success":
		return colorAccessor{t.Success}, nil
	case "selection":
		return colorAccessor{t.Selection}, nil
	case "focus":
		return colorAccessor{t.Focus}, nil
	case "inverse":
		return colorAccessor{t.Inverse}, nil
	case "inverseText":
		return colorAccessor{t.InverseText}, nil
	case "scrollbar":
		return colorAccessor{t.Scrollbar}, nil
	case "radius":
		return float64(t.Radius), nil
	case "spacing":
		return float64(t.Spacing), nil
	case "fontSize":
		return float64(t.FontSize), nil
	case "font":
		return t.Font, nil
	}
	return nil, fmt.Errorf("theme 没有成员 %q", name)
}

// CallMethod 实现 expr.MethodCaller：space(n) 返回 n 个间距单位。
func (a themeAccessor) CallMethod(name string, args []any) (any, error) {
	if name == "space" && len(args) == 1 {
		if f, ok := exprFloat(args[0]); ok {
			return float64(a.t.Space(float32(f))), nil
		}
		return nil, fmt.Errorf("theme.space() 需要数字参数")
	}
	return nil, fmt.Errorf("theme 没有方法 %q", name)
}

// colorAccessor 包装 ui.Color，支持 .alpha() 方法；颜色属性取值时解包。
type colorAccessor struct{ c ui.Color }

// CallMethod 实现 expr.MethodCaller。
func (a colorAccessor) CallMethod(name string, args []any) (any, error) {
	if name == "alpha" && len(args) == 1 {
		if f, ok := exprFloat(args[0]); ok {
			return a.c.Alpha(float32(f)), nil
		}
		return nil, fmt.Errorf("color.alpha() 需要数字参数")
	}
	return nil, fmt.Errorf("颜色没有方法 %q", name)
}

// exprFloat 把表达式数值（float64/int）统一为 float64。
func exprFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	}
	return 0, false
}

// asColor 把求值结果解包为 ui.Color（兼容 colorAccessor）。
func asColor(v any) (ui.Color, bool) {
	switch c := v.(type) {
	case ui.Color:
		return c, true
	case colorAccessor:
		return c.c, true
	}
	return ui.Color{}, false
}

// staticColor 解析静态颜色字符串："#rrggbb"/"#rgb"、主题色名（kebab 或 camel）、"transparent"。
// 主题色名依赖渲染期当前主题；未应用主题时仅支持十六进制与 transparent。
func (r *Renderer) staticColor(s string) ui.Color {
	if s == "transparent" {
		return ui.Transparent
	}
	if strings.HasPrefix(s, "#") {
		hex := s[1:]
		switch len(hex) {
		case 3:
			v, err := strconv.ParseUint(hex, 16, 16)
			if err == nil {
				return ui.RGB(uint8(v>>8)*17, uint8(v>>4&0xf)*17, uint8(v&0xf)*17)
			}
		case 6:
			v, err := strconv.ParseUint(hex, 16, 32)
			if err == nil {
				return ui.RGB(uint8(v>>16), uint8(v>>8), uint8(v))
			}
		}
		return ui.Color{}
	}
	if r.theme == nil {
		return ui.Color{}
	}
	t := r.theme
	switch s {
	case "background":
		return t.Background
	case "surface":
		return t.Surface
	case "surface-hover", "surfaceHover":
		return t.SurfaceHover
	case "surface-pressed", "surfacePressed":
		return t.SurfacePressed
	case "border":
		return t.Border
	case "text":
		return t.Text
	case "text-muted", "textMuted":
		return t.TextMuted
	case "accent":
		return t.Accent
	case "accent-hover", "accentHover":
		return t.AccentHover
	case "accent-pressed", "accentPressed":
		return t.AccentPressed
	case "accent-text", "accentText":
		return t.AccentText
	case "inactive-accent", "inactiveAccent":
		return t.InactiveAccent
	case "danger":
		return t.Danger
	case "warning":
		return t.Warning
	case "success":
		return t.Success
	case "selection":
		return t.Selection
	case "focus":
		return t.Focus
	case "inverse":
		return t.Inverse
	case "inverse-text", "inverseText":
		return t.InverseText
	case "scrollbar":
		return t.Scrollbar
	}
	return ui.Color{}
}
