package diff

import (
	"slices"
	"testing"
)

func sample() Diff {
	return Diff{Changes: []Change{
		{Path: "internal/hook/a.go", Added: 10, Deleted: 5},
		{Path: "internal/hook/a_test.go", Added: 7},
		{Path: "docs/polix.md", Added: 3, Deleted: 0},
		{Path: "gone.go", Deleted: 4},
		{Path: "logo.png", Binary: true},
	}}
}

func paths(d Diff) []string {
	var out []string
	for _, c := range d.Changes {
		out = append(out, c.Path)
	}
	return out
}

// Narrow keeps the changes matching a glob; no globs keep everything.
func TestDiffNarrow(t *testing.T) {
	d := sample()
	if got := paths(d.Narrow(nil)); !slices.Equal(got, paths(d)) {
		t.Fatalf("Narrow(nil) = %q", got)
	}
	if got := paths(d.Narrow([]string{"*.go"})); !slices.Equal(got, []string{"internal/hook/a.go", "internal/hook/a_test.go", "gone.go"}) {
		t.Fatalf("Narrow(*.go) = %q", got)
	}
	if got := paths(d.Narrow([]string{"/gone.go", "docs/**"})); !slices.Equal(got, []string{"docs/polix.md", "gone.go"}) {
		t.Fatalf("Narrow(anchored) = %q", got)
	}
}

// Lines sums added and deleted lines; Count counts deleted and binary files too.
func TestDiffLinesCount(t *testing.T) {
	d := sample()
	if d.Lines() != 29 || d.Count() != 5 {
		t.Fatalf("Lines, Count = %d, %d", d.Lines(), d.Count())
	}
	if (Diff{}).Lines() != 0 || (Diff{}).Count() != 0 {
		t.Fatal("an empty diff measures zero")
	}
}

func TestDiffValid(t *testing.T) {
	if err := sample().Valid(); err != nil {
		t.Fatal(err)
	}
	if err := (Diff{Changes: []Change{{Path: "a"}, {Path: "a"}}}).Valid(); err == nil {
		t.Fatal("a repeated path is not valid")
	}
	if err := (Diff{Changes: []Change{{}}}).Valid(); err == nil {
		t.Fatal("an invalid change makes the diff invalid")
	}
}

func TestChangeValid(t *testing.T) {
	for _, c := range []Change{{}, {Path: "a", Added: -1}, {Path: "a", Deleted: -1}, {Path: "a", Binary: true, Added: 1}} {
		if c.Valid() == nil {
			t.Errorf("%+v is valid", c)
		}
	}
	if err := (Change{Path: "a", Binary: true}).Valid(); err != nil {
		t.Fatal(err)
	}
}
