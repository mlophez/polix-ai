# Book

## Concept

A book is one entry of the catalog of the library: its identity, who wrote it and the tags it is filed under. The
catalog seldom changes.

It is not the circulation of the book: whether it is lent is the aggregate `loan.Loan`, which changes often and on its
own. It is not its author either: it holds only the `author.ID`, never the `author.Author`.

## Language

- **Book**: one entry of the catalog, with an `ID`, an `Author` and its `Tags`.
- **Book ID**: the identity of a book, one word, not empty.
- **Tag**: a word a book is filed under, one word, not empty.
- **Written by**: the author given is the author of the book (`WrittenBy`).
- **Filter**: which books a list shows: those with its tag, or all of them.

## Invariants

- A book has an identity: it reads `ID`, never the zero `ID` (`ErrInvalidID`).
- A book has an author: it reads `Author`, never the zero `author.ID` (`author.ErrInvalidID`).
- Every tag was built by `NewTag`: it reads `Tags`, never a zero `Tag` (`ErrInvalidTag`).
- No tag appears twice: it reads `Tags` (`ErrRepeatedTag`).
- The version is not negative: it reads `Version` (`ErrInvalidVersion`).

Every constructor ends in `validate`, so a `Book` is always valid. `NewBook` creates one never saved; `RehydrateBook`,
called only by the adapters, rebuilds a stored one at its version. Both copy the tags given.

## Operations

- `NewID(s)`: parses an id of one word, without spaces nor control characters; `ErrInvalidID` otherwise.
- `NewTag(s)`: parses a tag of one word, without spaces nor control characters; `ErrInvalidTag` otherwise.
- `ID.String()` and `Tag.String()`: the value as the storage and the channels write it.
- `Filter.Match(tags)`: the specification of which books a list shows: every book when its `Tag` is the zero `Tag`,
  and otherwise the books whose tags contain it.

`Book` has no operation that changes it. The repository returns `ErrNotFound` for a book that does not exist.

## Policies

- `WrittenBy(b, a)`: the author given is the author of the book: it reads `author.Author.ID` and compares it with
  `Book.Author`; `ErrOtherAuthor` otherwise. Lending a book composes it before `loan.Loan.Open`.

## References

- `author.ID` in `Author`: who wrote the book, by its identity, never the `author.Author`.
- `author.Author` in `WrittenBy`: the policy reads its `ID`.
- `author.ErrInvalidID`: the error of the invariant on `Author`.
