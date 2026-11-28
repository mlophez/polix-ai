package author

import "github.com/mlophez/polix-ai/internal/platform/store"

// Repository loads and stores whole authors: the generic contract of internal/platform/store, with only Get, Save
// and Delete. Get and Delete return ErrNotFound for an author that does not exist. Each technology implements it in
// its folder of adapters/ (adapters/yaml, adapters/sqlite).
// RULE: a command of another module reads this aggregate only through a store.Getter of it, in its Store: never its
// RULE: storage. A query may read its storage in its PortAdapter, to join it into its ReadModel, and says so in its .md.
type Repository = store.Repository[ID, Author]
