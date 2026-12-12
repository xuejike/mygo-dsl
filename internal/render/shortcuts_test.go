package render

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// --- exprFloat ---

func TestExprFloat(t *testing.T) {
	tests := []struct {
		name   string
		input  any
		want   float64
		wantOk bool
	}{
		{"float64", float64(3.14), 3.14, true},
		{"int", int(42), 42, true},
		{"int 负数", int(-10), -10, true},
		{"string", "42", 0, false},
		{"nil", nil, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := exprFloat(tt.input)
			if ok != tt.wantOk {
				t.Errorf("exprFloat(%v) ok = %v, 期望 %v", tt.input, ok, tt.wantOk)
				return
			}
			if ok && got != tt.want {
				t.Errorf("exprFloat(%v) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- asColor ---

func TestAsColor(t *testing.T) {
	// ui.Color
	c := ui.RGB(100, 150, 200)
	got, ok := asColor(c)
	if !ok || got != c {
		t.Errorf("asColor(ui.Color) = %v, %v, 期望 %v, true", got, ok, c)
	}

	// colorAccessor
	ca := colorAccessor{c}
	got, ok = asColor(ca)
	if !ok || got != c {
		t.Errorf("asColor(colorAccessor) = %v, %v, 期望 %v, true", got, ok, c)
	}

	// 其他类型
	_, ok = asColor("not a color")
	if ok {
		t.Error("asColor(string) 应返回 false")
	}

	_, ok = asColor(42)
	if ok {
		t.Error("asColor(int) 应返回 false")
	}
}

// --- ParseMods ---

func TestParseMods(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    ui.Modifiers
		wantErr bool
	}{
		{"空字符串", "", 0, false},
		{"空白字符串", "   ", 0, false},
		{"Cmd", "Cmd", ui.Cmd, false},
		{"Command", "Command", ui.Cmd, false},
		{"Ctrl", "Ctrl", ui.Ctrl, false},
		{"Control", "Control", ui.Ctrl, false},
		{"Alt", "Alt", ui.Alt, false},
		{"Option", "Option", ui.Alt, false},
		{"Shift", "Shift", ui.Shift, false},
		{"Super", "Super", ui.Super, false},
		{"Win", "Win", ui.Super, false},
		{"Meta", "Meta", ui.Super, false},
		{"Cmd+Shift", "Cmd+Shift", ui.Cmd | ui.Shift, false},
		{"Ctrl+Alt+Del", "Ctrl+Alt", ui.Ctrl | ui.Alt, false},
		{"带空格", " Cmd + Shift ", ui.Cmd | ui.Shift, false},
		{"未知修饰键", "Unknown", 0, true},
		{"部分未知", "Cmd+Unknown", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseMods(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseMods(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseMods(%q) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- ParseKeyName ---

func TestParseKeyName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    ui.Key
		wantErr bool
	}{
		// 字母
		{"A", "A", ui.KeyA, false},
		{"Z", "Z", ui.KeyZ, false},
		{"a", "a", ui.KeyA, false},
		{"z", "z", ui.KeyZ, false},
		{"M", "M", ui.KeyM, false},

		// 数字
		{"0", "0", ui.Key0, false},
		{"9", "9", ui.Key9, false},
		{"5", "5", ui.Key5, false},

		// F 键
		{"F1", "F1", ui.KeyF1, false},
		{"F12", "F12", ui.KeyF12, false},
		{"f1", "f1", ui.KeyF1, false},
		{"f5", "f5", ui.KeyF5, false},

		// 命名键
		{"Enter", "Enter", ui.KeyEnter, false},
		{"Return", "Return", ui.KeyEnter, false},
		{"Escape", "Escape", ui.KeyEscape, false},
		{"Esc", "Esc", ui.KeyEscape, false},
		{"Delete", "Delete", ui.KeyDelete, false},
		{"Del", "Del", ui.KeyDelete, false},
		{"Backspace", "Backspace", ui.KeyBackspace, false},
		{"Tab", "Tab", ui.KeyTab, false},
		{"Space", "Space", ui.KeySpace, false},
		{"Up", "Up", ui.KeyUp, false},
		{"Down", "Down", ui.KeyDown, false},
		{"Left", "Left", ui.KeyLeft, false},
		{"Right", "Right", ui.KeyRight, false},
		{"Home", "Home", ui.KeyHome, false},
		{"End", "End", ui.KeyEnd, false},
		{"PageUp", "PageUp", ui.KeyPageUp, false},
		{"PageDown", "PageDown", ui.KeyPageDown, false},

		// 带空格
		{"  A  ", "  A  ", ui.KeyA, false},
		{" Enter ", " Enter ", ui.KeyEnter, false},

		// 错误情况
		{"未知键", "UnknownKey", 0, true},
		{"F0", "F0", 0, true},
		{"F13", "F13", 0, true},
		{"空字符串", "", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseKeyName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseKeyName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseKeyName(%q) = %v, 期望 %v", tt.input, got, tt.want)
			}
		})
	}
}

// --- PrepareShortcuts ---

func TestPrepareShortcuts(t *testing.T) {
	r := &Renderer{}

	// 空快捷键列表
	r.shortcuts = nil
	if err := r.PrepareShortcuts(); err != nil {
		t.Errorf("PrepareShortcuts() 空列表错误 = %v", err)
	}

	// 有效快捷键
	r.shortcuts = []*Shortcut{
		{Mod: "Cmd", Key: "S", ActionName: "save", ActionArgExprs: nil},
		{Mod: "Ctrl+Shift", Key: "N", ActionName: "new", ActionArgExprs: nil},
	}
	if err := r.PrepareShortcuts(); err != nil {
		t.Errorf("PrepareShortcuts() 有效快捷键错误 = %v", err)
	}
	if r.shortcuts[0].Mods != ui.Cmd {
		t.Errorf("PrepareShortcuts() Mods[0] = %v, 期望 Cmd", r.shortcuts[0].Mods)
	}
	if r.shortcuts[0].KeyCode != ui.KeyS {
		t.Errorf("PrepareShortcuts() KeyCode[0] = %v, 期望 KeyS", r.shortcuts[0].KeyCode)
	}
	if r.shortcuts[0].fn == nil {
		t.Error("PrepareShortcuts() fn[0] 未设置")
	}

	// 无效修饰键
	r.shortcuts = []*Shortcut{
		{Mod: "Invalid", Key: "A", ActionName: "test"},
	}
	if err := r.PrepareShortcuts(); err == nil {
		t.Error("PrepareShortcuts() 无效修饰键应返回错误")
	}

	// 无效键名
	r.shortcuts = []*Shortcut{
		{Mod: "Cmd", Key: "InvalidKey", ActionName: "test"},
	}
	if err := r.PrepareShortcuts(); err == nil {
		t.Error("PrepareShortcuts() 无效键名应返回错误")
	}
}
