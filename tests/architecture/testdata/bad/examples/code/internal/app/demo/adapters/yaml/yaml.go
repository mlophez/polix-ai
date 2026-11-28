// Package yaml: an adapters package of the reference module, one per technology, that rebuilds the aggregate as only
// the adapters of its noun do (GOARCH-51) and writes in place (GOARCH-52).
package yaml

import (
	"os"

	"example.com/app/examples/code/internal/app/demo"
)

// Repository reads and writes the demos of a file.
type Repository struct{ Path string }

// Get rebuilds the demo of the file.
func (r Repository) Get() (demo.Demo, error) {
	return demo.RehydrateDemo(r.Path)
}

// Save writes the file in place.
func (r Repository) Save() error {
	return os.WriteFile(r.Path, nil, 0o644)
}
