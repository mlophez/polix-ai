package loan

import (
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// Repository loads and stores whole loans by their book: the generic contract of internal/platform/store. Get never
// returns ErrNotFound: the loan of a book never lent is closed, at version 0, and its first Save adds it. Delete
// returns ErrNotFound for a loan that was never stored.
type Repository = store.Repository[book.ID, Loan]
