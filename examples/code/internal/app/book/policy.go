package book

import "github.com/mlophez/polix-ai/examples/code/internal/app/author"

// WrittenBy is the policy that an author given for a book is its author: ErrOtherAuthor otherwise. It is a rule
// across two aggregates, so no operation of one holds it; it lives here, in the domain that owns the rule, as a pure
// function every use case composes, instead of in the logic of the one use case that needed it first.
// RULE: a rule across aggregates is a policy of the domain that owns it, a pure function: the use cases compose it,
// RULE: and never write it again in their logic.
func WrittenBy(b Book, a author.Author) error {
	if a.ID != b.Author {
		return ErrOtherAuthor
	}
	return nil
}
