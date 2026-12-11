package dsl

import "testing"

func TestFormatPluralAndSelect(t *testing.T) {
	c := NewCatalog("en")
	c.SetMessage("en", "files", "{0, plural, =0 {No files} one {# file} other {# files}}", nil)
	c.SetMessage("en", "greet", "Hi {name}, {n, plural, one {# msg} other {# msgs}}",
		[]Placeholder{{Name: "name"}, {Name: "n"}})
	c.SetMessage("en", "who", "{0, select, male {He} female {She} other {They}}", nil)
	c.SetMessage("zh", "files", "{0, plural, other {# 个文件}}", nil)
	c.SetMessage("en", "plain", "{0} and {1} {0}", nil)

	cases := []struct {
		locale, key string
		args        []any
		want        string
	}{
		{"en", "files", []any{0}, "No files"},
		{"en", "files", []any{1}, "1 file"},
		{"en", "files", []any{5}, "5 files"},
		{"en", "greet", []any{"Ann", 2}, "Hi Ann, 2 msgs"},
		{"en", "who", []any{"female"}, "She"},
		{"en", "who", []any{"x"}, "They"},
		{"zh", "files", []any{1}, "1 个文件"},
		{"en", "plain", []any{"a", "b"}, "a and b a"},
		{"en", "plain", []any{"{1}"}, "{1} and {1} {1}"}, // 替换结果不会被再次解析
	}
	for _, tc := range cases {
		if got := c.Format(tc.locale, tc.key, tc.args...); got != tc.want {
			t.Errorf("%s/%s%v = %q，期望 %q", tc.locale, tc.key, tc.args, got, tc.want)
		}
	}
}
