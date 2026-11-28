package book

import "github.com/mlophez/polix-ai/examples/code/internal/platform/store"

// Repository loads and stores whole books: the generic contract of internal/platform/store, with only Get, Save and
// Delete. Get and Delete return ErrNotFound for a book that does not exist. Searches and lists are queries, in their
// own use case. Each technology implements it in its folder of adapters/ (adapters/yaml, adapters/sqlite).
// RULE: a domain names its repository as an alias of store.Repository: it never declares its own interface, so no one
// RULE: adds a Find to it.
// RULE: each technology implements it in adapters/<technology>/, and says in its doc what two runs that write at once
// RULE: do (the last wins, a lock, a version).
type Repository = store.Repository[ID, Book]
