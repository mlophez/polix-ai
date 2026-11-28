package list

import "strings"

// View is the ReadModel of ListBook: a flat row with only what the list shows, joined from two aggregates, the
// book and its author. It is neither aggregate, and it carries no format: the PortAdapter fills it from its own
// rows.
// RULE: a query reads into its own ReadModel, a flat struct with only what it shows: never an aggregate. It may join
// RULE: several aggregates: their boundaries bind the writes, not the reads.
type View struct {
	ID     string   // the id of the book
	Author string   // the name of its author; empty when the author is not in the library
	Tags   []string // the tags of the book
	Lent   bool     // whether the book is lent
}

// Line is the logic of ListBook, a pure function: it renders the view as a line, [x] when lent and [ ] when
// available, its id, the name of its author when known, and its tags between parentheses when it has any. The
// filter and the order are not logic of the slice: they belong to the storage, through the Criteria.
// RULE: the logic of a query is what the storage cannot do (here, the rendering); it never filters what it read.
func (v View) Line() string {
	mark := "[ ]"
	if v.Lent {
		mark = "[x]"
	}
	s := mark + " " + v.ID
	if v.Author != "" {
		s += " by " + v.Author
	}
	if len(v.Tags) > 0 {
		s += " (" + strings.Join(v.Tags, ", ") + ")"
	}
	return s
}
