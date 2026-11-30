# Author

## Concept

An author is a person who writes the books of the library: its identity and how it is called. It exists so a use case
of one domain can read another one: lending a book reads the author of the book and checks it with `book.WrittenBy`.

It is not the books it wrote: an author holds no list of books, and a book refers to its author by `ID`, never the
other way round.

## Language

- **Author**: who wrote a book, with an `ID` and a `Name`.
- **Author ID**: the identity of an author, one word, not empty.
- **Name**: how the author is called.

## Invariants

- An author has an identity: it reads `ID`, never the zero `ID` (`ErrInvalidID`).
- An author has a name: it reads `Name`, not empty once trimmed (`ErrInvalidName`).
- The version is not negative: it reads `Version` (`ErrInvalidVersion`).

Every constructor ends in `validate`, so an `Author` is always valid. `NewAuthor` creates one never saved, trimming its
name; `RehydrateAuthor`, called only by the adapters, rebuilds a stored one at its version.

## Operations

- `NewID(s)`: parses an id of one word, without spaces nor control characters; `ErrInvalidID` otherwise.
- `ID.String()`: the id as the storage and the channels write it.

`Author` has no operation that changes it. The repository returns `ErrNotFound` for an author that does not exist.

## Policies

None: no rule of this domain reads a value of another domain.

## References

None: the author refers to no other domain. The domain `book` refers to it by `author.ID`.
