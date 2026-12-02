package adapters

import (
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// requirementsOf decodes src, a polix.yaml, and returns the programs of its key requirements as decoded and the error
// of yaml.
func requirementsOf(t *testing.T, src string) ([]string, error) {
	t.Helper()
	y, err := requirementsYAMLOf(t, src)
	return y.programs, err
}

// requirementsYAMLOf decodes src, a polix.yaml, and returns its key requirements as decoded and the error of yaml.
func requirementsYAMLOf(t *testing.T, src string) (requirementsYAML, error) {
	t.Helper()
	var y workflowYAML
	err := yaml.Unmarshal([]byte(src), &y)
	return y.Requirements, err
}

// AC1: a list of program names is decoded in file order; a null item is an empty name, and left out, null or empty
// there is no requirement.
func TestRequirementsDecode(t *testing.T) {
	cases := map[string][]string{
		"version: 1\nrequirements: [go, golangci-lint]\n":    {"go", "golangci-lint"},
		"version: 1\nrequirements:\n  - just\n  - go\n":      {"just", "go"},
		"version: 1\nrequirements: [go, ~]\n":                {"go", ""},
		"version: 1\nrequirements: [\"golangci-lint\", 3]\n": {"golangci-lint", "3"},
		"version: 1\n":                   nil,
		"version: 1\nrequirements:\n":    nil,
		"version: 1\nrequirements: []\n": nil,
	}
	for src, want := range cases {
		got, err := requirementsOf(t, src)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%q: %q %v, want %q", src, got, err, want)
		}
	}
}

// AC1: a single name, a key of the map that is not a list and an item that is not a name are an error at the line of their node with the form the
// key takes, never an error of yaml.
func TestRequirementsForms(t *testing.T) {
	const form = "requirements takes a list of programs, as [go, golangci-lint], or a map with programs and variables, " +
		"as {programs: [go], variables: [GITHUB_TOKEN]}"
	cases := map[string]string{
		"version: 1\nrequirements:\n  programs: go\n":              "line 3: " + form,
		"version: 1\nrequirements:\n  variables: {a: b}\n":         "line 3: " + form,
		"version: 1\nrequirements:\n  variables:\n    - [A]\n":     "line 4: " + form,
		"version: 1\nrequirements: go\n":                           "line 2: " + form,
		"version: 1\nrequirements:\n  - go\n  - [golangci-lint]\n": "line 4: " + form,
		"version: 1\nrequirements:\n  - go\n  - { name: just }\n":  "line 4: " + form,
	}
	for src, want := range cases {
		if _, err := requirementsOf(t, src); err == nil || err.Error() != want {
			t.Errorf("%q:\ngot  %v\nwant %s", src, err, want)
		}
		if _, err := parse(t, src, "dev"); err == nil || err.Error() != "polix.yaml: "+want {
			t.Errorf("%q through the loader:\ngot  %v\nwant polix.yaml: %s", src, err, want)
		}
	}
}

// AC1: an empty name decodes, and the workflow reports it.
func TestRequirementsEmptyName(t *testing.T) {
	_, err := parse(t, "version: 1\nrequirements: [go, \"\"]\n", "dev")
	if err == nil || !strings.Contains(err.Error(), "polix.yaml: requirements: a program name cannot be empty") {
		t.Fatalf("an empty name: %v", err)
	}
}

// CUJ-01: the map form decodes its programs and its variables in file order, each key optional; a null key is no
// requirement of its kind.
func TestRequirementsDecodeMap(t *testing.T) {
	cases := map[string][2]string{
		"version: 1\nrequirements:\n  variables: [GITHUB_TOKEN]\n  programs: [go, golangci-lint]\n": {
			"go,golangci-lint", "GITHUB_TOKEN"},
		"version: 1\nrequirements: {programs: [go]}\n":          {"go", ""},
		"version: 1\nrequirements: {variables: [B, A]}\n":       {"", "B,A"},
		"version: 1\nrequirements: {programs: , variables: }\n": {"", ""},
		"version: 1\nrequirements: {}\n":                        {"", ""},
	}
	for src, want := range cases {
		got, err := requirementsYAMLOf(t, src)
		if err != nil || strings.Join(got.programs, ",") != want[0] || strings.Join(got.variables, ",") != want[1] {
			t.Errorf("%q: %+v %v, want %q", src, got, err, want)
		}
	}
	w, err := parse(t, "version: 1\nrequirements: {programs: [go], variables: [GITHUB_TOKEN]}\n", "dev")
	if err != nil || !slices.Equal(w.Requirements, []string{"go"}) || !slices.Equal(w.Variables, []string{"GITHUB_TOKEN"}) {
		t.Fatalf("through the loader: %q %q %v", w.Requirements, w.Variables, err)
	}
}

// CUJ-06: an unknown key of the map form is an error at its line that names the keys it takes.
func TestRequirementsMapKeys(t *testing.T) {
	const want = `line 3: requirements: unknown key "tools": use programs or variables`
	for _, src := range []string{
		"version: 1\nrequirements:\n  tools: [go]\n",
		"version: 1\nrequirements:\n  tools: go\n",
	} {
		if _, err := requirementsYAMLOf(t, src); err == nil || err.Error() != want {
			t.Errorf("%q:\ngot  %v\nwant %s", src, err, want)
		}
	}
	const repeated = `line 5: mapping key "programs" already defined at line 3`
	if _, err := requirementsYAMLOf(t, "version: 1\nrequirements:\n  programs: [go]\n  variables: [A]\n  programs: [just]\n"); err == nil || err.Error() != repeated {
		t.Errorf("a repeated key: %v", err)
	}
}
