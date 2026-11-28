// Package read: a use case that reads other and lists it in its document (GOARCH-55).
package read

import (
	"example.com/app/examples/code/internal/app/other"
	"example.com/app/examples/code/internal/platform/store"
)

// Store reads other.
type Store struct {
	Others store.Getter[other.ID, other.Other]
}
