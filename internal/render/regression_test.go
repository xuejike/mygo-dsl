package render

import (
	"reflect"
	"testing"
)

func TestParseActionCallArgs(t *testing.T) {
	cases := []struct {
		in   string
		name string
		args []string
	}{
		{"save", "save", nil},
		{"save()", "save", nil},
		{"remove(i)", "remove", []string{"i"}},
		{"say('a,b', 2)", "say", []string{"'a,b'", "2"}},
		{"pick([1,2], 3)", "pick", []string{"[1,2]", "3"}},
		{"f(g(1,2), 'x')", "f", []string{"g(1,2)", "'x'"}},
		{`q("a\",b")`, "q", []string{`"a\",b"`}},
	}
	for _, c := range cases {
		n, a := ParseActionCall(c.in)
		if n != c.name || !reflect.DeepEqual(a, c.args) {
			t.Errorf("%s → %q %q，期望 %q %q", c.in, n, a, c.name, c.args)
		}
	}
}
