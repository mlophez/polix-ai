package list

import (
	"strings"
	"testing"
)

// RULE: the logic is tested with values, without files nor doubles.

var views = []View{
	{ID: "b", Author: "Ana", Tags: []string{"novel"}},
	{ID: "a", Lent: true},
	{ID: "c", Tags: []string{"novel", "poetry"}},
}

func ids(vs []View) string {
	var b strings.Builder
	for _, v := range vs {
		b.WriteString(v.ID)
	}
	return b.String()
}

func TestLineMarksTheStatusTheAuthorAndTheTags(t *testing.T) {
	for i, want := range []string{"[ ] b by Ana (novel)", "[x] a", "[ ] c (novel, poetry)"} {
		if got := views[i].Line(); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
