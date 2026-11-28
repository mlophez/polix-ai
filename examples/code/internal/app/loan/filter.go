package loan

// Filter is the specification of which loans a list of books shows: the closed ones, the books in the library, and
// the open ones too when All. Its zero value shows only the books in the library. A query of books composes it with
// book.Filter: each domain owns the filter of what it holds.
type Filter struct {
	All bool // the lent books too; without it only the books in the library
}

// Match reports whether a book whose loan has the status given meets the filter.
func (f Filter) Match(s Status) bool {
	return f.All || s != Open
}
