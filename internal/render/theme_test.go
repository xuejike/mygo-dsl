package render

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// --- themeAccessor ---

func TestThemeAccessorGetMember(t *testing.T) {
	theme := &ui.Theme{
		Dark:           true,
		Background:     ui.RGB(10, 10, 10),
		Surface:        ui.RGB(20, 20, 20),
		SurfaceHover:   ui.RGB(30, 30, 30),
		SurfacePressed: ui.RGB(40, 40, 40),
		Border:         ui.RGB(50, 50, 50),
		Text:           ui.RGB(200, 200, 200),
		TextMuted:      ui.RGB(150, 150, 150),
		Accent:         ui.RGB(0, 120, 215),
		AccentHover:    ui.RGB(0, 140, 235),
		AccentPressed:  ui.RGB(0, 100, 195),
		AccentText:     ui.RGB(255, 255, 255),
		InactiveAccent: ui.RGB(100, 100, 100),
		Danger:         ui.RGB(220, 50, 50),
		Warning:        ui.RGB(255, 165, 0),
		Success:        ui.RGB(50, 200, 50),
		Selection:      ui.RGB(0, 120, 215),
		Focus:          ui.RGB(0, 120, 215),
		Inverse:        ui.RGB(255, 255, 255),
		InverseText:    ui.RGB(0, 0, 0),
		Scrollbar:      ui.RGB(80, 80, 80),
		Radius:         4,
		Spacing:        8,
		FontSize:       14,
		Font:           "Arial",
	}

	a := themeAccessor{t: theme}

	tests := []struct {
		name    string
		member  string
		wantErr bool
	}{
		{"dark", "dark", false},
		{"background", "background", false},
		{"surface", "surface", false},
		{"surfaceHover", "surfaceHover", false},
		{"surfacePressed", "surfacePressed", false},
		{"border", "border", false},
		{"text", "text", false},
		{"textMuted", "textMuted", false},
		{"accent", "accent", false},
		{"accentHover", "accentHover", false},
		{"accentPressed", "accentPressed", false},
		{"accentText", "accentText", false},
		{"inactiveAccent", "inactiveAccent", false},
		{"danger", "danger", false},
		{"warning", "warning", false},
		{"success", "success", false},
		{"selection", "selection", false},
		{"focus", "focus", false},
		{"inverse", "inverse", false},
		{"inverseText", "inverseText", false},
		{"scrollbar", "scrollbar", false},
		{"radius", "radius", false},
		{"spacing", "spacing", false},
		{"fontSize", "fontSize", false},
		{"font", "font", false},
		{"未知成员", "unknown", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := a.GetMember(tt.member)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetMember(%q) 错误 = %v, 期望错误 %v", tt.member, err, tt.wantErr)
			}
		})
	}
}

func TestThemeAccessorCallMethod(t *testing.T) {
	theme := &ui.Theme{
		Spacing: 8,
	}
	a := themeAccessor{t: theme}

	// space 方法
	result, err := a.CallMethod("space", []any{float64(2)})
	if err != nil {
		t.Fatalf("CallMethod(space, [2]) 错误: %v", err)
	}
	if result != float64(16) { // 2 * 8
		t.Errorf("CallMethod(space, [2]) = %v, 期望 16", result)
	}

	// 整数参数
	result, err = a.CallMethod("space", []any{3})
	if err != nil {
		t.Fatalf("CallMethod(space, [3]) 错误: %v", err)
	}
	if result != float64(24) { // 3 * 8
		t.Errorf("CallMethod(space, [3]) = %v, 期望 24", result)
	}

	// 错误参数类型
	_, err = a.CallMethod("space", []any{"not a number"})
	if err == nil {
		t.Error("CallMethod(space, [string]) 应返回错误")
	}

	// 未知方法
	_, err = a.CallMethod("unknown", nil)
	if err == nil {
		t.Error("CallMethod(unknown) 应返回错误")
	}
}

// --- colorAccessor ---

func TestColorAccessorCallMethod(t *testing.T) {
	c := ui.RGBA(100, 150, 200, 255)
	a := colorAccessor{c: c}

	// alpha 方法
	result, err := a.CallMethod("alpha", []any{float64(0.5)})
	if err != nil {
		t.Fatalf("CallMethod(alpha, [0.5]) 错误: %v", err)
	}
	resultColor, ok := result.(ui.Color)
	if !ok {
		t.Fatalf("CallMethod(alpha) 应返回 ui.Color")
	}
	// 验证 alpha 值大约是原来的一半
	if resultColor.A != 127 && resultColor.A != 128 { // 255 * 0.5
		t.Errorf("alpha 值 = %v, 期望约 127-128", resultColor.A)
	}

	// 整数参数
	result, err = a.CallMethod("alpha", []any{1})
	if err != nil {
		t.Fatalf("CallMethod(alpha, [1]) 错误: %v", err)
	}

	// 错误参数类型
	_, err = a.CallMethod("alpha", []any{"not a number"})
	if err == nil {
		t.Error("CallMethod(alpha, [string]) 应返回错误")
	}

	// 未知方法
	_, err = a.CallMethod("unknown", nil)
	if err == nil {
		t.Error("CallMethod(unknown) 应返回错误")
	}
}

// --- staticColor ---

func TestStaticColor(t *testing.T) {
	r := &Renderer{}

	// transparent
	c := r.staticColor("transparent")
	if c != ui.Transparent {
		t.Errorf("staticColor(transparent) = %v, 期望 transparent", c)
	}

	// 十六进制颜色
	tests := []struct {
		input string
		want  ui.Color
	}{
		{"#ff0000", ui.RGB(255, 0, 0)},
		{"#00ff00", ui.RGB(0, 255, 0)},
		{"#0000ff", ui.RGB(0, 0, 255)},
		{"#ffffff", ui.RGB(255, 255, 255)},
		{"#000000", ui.RGB(0, 0, 0)},
		// 短格式
		{"#f00", ui.RGB(255, 0, 0)},
		{"#0f0", ui.RGB(0, 255, 0)},
		{"#00f", ui.RGB(0, 0, 255)},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := r.staticColor(tt.input)
			if got != tt.want {
				t.Errorf("staticColor(%q) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}

	// 无效十六进制
	c = r.staticColor("#xyz")
	if c != (ui.Color{}) {
		t.Errorf("staticColor(#xyz) 应返回零值，得到 %v", c)
	}

	// 无主题时返回零值
	c = r.staticColor("accent")
	if c != (ui.Color{}) {
		t.Errorf("无主题时 staticColor(accent) 应返回零值，得到 %v", c)
	}
}

func TestStaticColorWithTheme(t *testing.T) {
	theme := &ui.Theme{
		Background: ui.RGB(10, 10, 10),
		Surface:    ui.RGB(20, 20, 20),
		Border:     ui.RGB(50, 50, 50),
		Text:       ui.RGB(200, 200, 200),
		TextMuted:  ui.RGB(150, 150, 150),
		Accent:     ui.RGB(0, 120, 215),
		Danger:     ui.RGB(220, 50, 50),
		Warning:    ui.RGB(255, 165, 0),
		Success:    ui.RGB(50, 200, 50),
	}
	r := &Renderer{theme: theme}

	tests := []struct {
		input string
		want  ui.Color
	}{
		{"background", theme.Background},
		{"surface", theme.Surface},
		{"surface-hover", theme.SurfaceHover},
		{"surfaceHover", theme.SurfaceHover},
		{"surface-pressed", theme.SurfacePressed},
		{"surfacePressed", theme.SurfacePressed},
		{"border", theme.Border},
		{"text", theme.Text},
		{"text-muted", theme.TextMuted},
		{"textMuted", theme.TextMuted},
		{"accent", theme.Accent},
		{"accent-hover", theme.AccentHover},
		{"accentHover", theme.AccentHover},
		{"accent-pressed", theme.AccentPressed},
		{"accentPressed", theme.AccentPressed},
		{"accent-text", theme.AccentText},
		{"accentText", theme.AccentText},
		{"inactive-accent", theme.InactiveAccent},
		{"inactiveAccent", theme.InactiveAccent},
		{"danger", theme.Danger},
		{"warning", theme.Warning},
		{"success", theme.Success},
		{"selection", theme.Selection},
		{"focus", theme.Focus},
		{"inverse", theme.Inverse},
		{"inverse-text", theme.InverseText},
		{"inverseText", theme.InverseText},
		{"scrollbar", theme.Scrollbar},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := r.staticColor(tt.input)
			if got != tt.want {
				t.Errorf("staticColor(%q) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}

	// 未知主题色名
	c := r.staticColor("unknown-color")
	if c != (ui.Color{}) {
		t.Errorf("staticColor(unknown-color) 应返回零值，得到 %v", c)
	}
}
