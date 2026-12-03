package plugins

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// The reference of the workflow skill is the annotated example of the repository.
func TestWorkflowReference(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("..", "examples", "polix.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := FS.ReadFile("polix/skills/workflow/reference.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatal("plugins/polix/skills/workflow/reference.yaml differs from examples/polix.yaml: copy it again")
	}
}

// Both manifests name the plugin polix and carry a version, which install replaces with the one of the binary.
func TestManifests(t *testing.T) {
	for _, p := range []string{"polix/.claude-plugin/plugin.json", "polix/.codex-plugin/plugin.json"} {
		data, err := FS.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		var m struct{ Name, Version, Description string }
		if err := json.Unmarshal(data, &m); err != nil || m.Name != "polix" || m.Version == "" || m.Description == "" {
			t.Fatalf("%s: %+v %v", p, m, err)
		}
	}
}

func TestFiles(t *testing.T) {
	files, err := Files()
	if err != nil || len(files["polix/.claude-plugin/plugin.json"]) == 0 {
		t.Fatal(len(files), err)
	}
}
