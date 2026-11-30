package risk

import (
	"math"
	"slices"
	"testing"

	"github.com/mlophez/polix-ai/internal/app/diff"
	"github.com/mlophez/polix-ai/internal/app/workflow"
)

// The first matching weight wins, a zero weight cancels a file, and an unmatched file weighs 1.
func TestScore(t *testing.T) {
	d := diff.Diff{Changes: []diff.Change{
		{Path: "internal/hook/a_test.go", Added: 3}, // 0.5 * 2 = 1
		{Path: "internal/hook/a.go", Added: 7},      // 3 * 3 = 9
		{Path: "docs/x.md", Added: 15},              // 0
		{Path: "other.go", Added: 1},                // 1 * 1 = 1
	}}
	weights := []workflow.Weight{
		{Glob: "*_test.go", Factor: 0.5},
		{Glob: "internal/hook/**", Factor: 3},
		{Glob: "docs/**", Factor: 0},
		{Glob: "", Factor: 9}, // invalid: skipped
	}
	if got := (Risk{Weights: weights}.Score(d)); got != 11 {
		t.Fatalf("Score = %d, want 11", got)
	}
	if got := (Risk{Weights: weights}.Score(diff.Diff{})); got != 0 {
		t.Fatalf("Score of an empty diff = %d", got)
	}
	half := diff.Diff{Changes: []diff.Change{{Path: "a", Added: 1}}} // 2.5 * log2(2) = 2.5
	if got := (Risk{Weights: []workflow.Weight{{Glob: "a", Factor: 2.5}}}.Score(half)); got != 3 {
		t.Fatalf("Score rounding at .5 = %d, want 3", got)
	}
}

// Contributions are sorted by score, highest first, then by path.
func TestContributions(t *testing.T) {
	d := diff.Diff{Changes: []diff.Change{
		{Path: "b.go", Added: 1},
		{Path: "a.go", Added: 1},
		{Path: "big.go", Added: 7},
		{Path: "bin", Binary: true},
	}}
	got := Risk{}.Contributions(d)
	var order []string
	for _, c := range got {
		order = append(order, c.Path)
	}
	if !slices.Equal(order, []string{"big.go", "a.go", "b.go", "bin"}) {
		t.Fatalf("order = %q", order)
	}
	if got[0].Lines != 7 || got[0].Factor != 1 || got[0].Score != 3 {
		t.Fatalf("contribution = %+v", got[0])
	}
}

func TestContributionValid(t *testing.T) {
	for _, c := range []Contribution{{}, {Path: "a", Lines: -1}, {Path: "a", Factor: -1}, {Path: "a", Score: math.NaN()}} {
		if c.Valid() == nil {
			t.Errorf("%+v is valid", c)
		}
	}
	if err := (Contribution{Path: "a", Lines: 1, Factor: 1, Score: 1}).Valid(); err != nil {
		t.Fatal(err)
	}
}

func TestRiskValid(t *testing.T) {
	if err := (Risk{Weights: []workflow.Weight{{Glob: "a", Factor: 1}}}).Valid(); err != nil {
		t.Fatal(err)
	}
	if err := (Risk{Weights: []workflow.Weight{{Glob: "", Factor: 1}}}).Valid(); err == nil {
		t.Fatal("a risk with an invalid weight is valid")
	}
}
