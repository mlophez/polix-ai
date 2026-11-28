// Package twice: the entry of a command of the reference module whose Store holds two Repositories (GOARCH-53).
package twice

import (
	"example.com/app/examples/code/internal/app/demo"
	"example.com/app/examples/code/internal/platform/store"
)

// Store holds the Repository of its own noun twice: the command would change two aggregates.
type Store struct {
	Demos  store.Repository[string, demo.Demo]
	Copies store.Repository[string, demo.Demo]
}
