package book

import "slices"

// Filter is the specification of which books of the catalog a list shows: the books with its Tag, when it has one,
// and every book otherwise. It is a brick of the domain, not of a use case: every query of books filters with it, and
// Match is its one definition, which a storage that filters itself (a WHERE) is tested against.
// RULE: a filter of a query is a specification of the domain that owns what it filters, with its Match: the use case
// RULE: composes it, never writes it.
type Filter struct {
	Tag Tag // only the books with this tag; the zero Tag for any
}

// Match reports whether a book with the tags given meets the filter.
func (f Filter) Match(tags []Tag) bool {
	return f.Tag == (Tag{}) || slices.Contains(tags, f.Tag)
}
