# Loan

## Concept

A loan is the circulation of one book: whether it is lent, since when, and when it came back. There is one `Loan`
per book, closed until it is first lent, opened by each loan and closed by each return.

It is not the catalog of the book (`book.Book`: title, author, tags), which changes for other reasons and at another
rate, so lending a book never conflicts with an edit of its tags. It is not the history of past loans either: it keeps
only the last one, and a history would be another concept.

## Language

- **Lend**: open the loan of a book that is in the library (`Open`).
- **Return**: close the loan of a book that is lent (`Close`).
- **Lent**: the loan is `Open`; the book is out of the library.
- **In the library**: the loan is `Closed`, whether the book was never lent or came back.

## Invariants

- A book has at most one open loan: it reads `Status`. An open loan is never opened again (`ErrAlreadyOpen`).
- A loan belongs to one book: it reads `Book`, never the zero `book.ID` (`book.ErrInvalidID`).
- The status is `Open` or `Closed`: it reads `Status` (`ErrUnknownStatus`).
- An open loan has its date of opening and none of closing; a closed loan has no dates (never lent) or closed at or
  after it opened: it reads `Status`, `OpenedAt` and `ClosedAt` (`ErrInvalidDates`).
- The version is not negative: it reads `Version` (`ErrInvalidVersion`).

Every constructor and operation ends in `validate`, so a `Loan` is always valid. `RehydrateLoan`, called only by the
adapters, rebuilds a stored loan; the repository gives the loan of a book never lent, closed and at version 0, so no
use case creates a `Loan` (MODEL-5).

## Operations

- `Open(at)`: lends the book at `at` and returns the open copy; `ErrAlreadyOpen` when it is lent.
- `Close(at)`: returns the book at `at` and returns the closed copy; `ErrNotOpen` when it is not lent,
  `ErrCloseBeforeOpen` when `at` is before it was lent.
- `ParseStatus(s)`: turns a stored text into a `Status`; `ErrUnknownStatus` otherwise.
- `Filter.Match(s)`: the specification of which loans a list of books shows: the closed ones, and the open ones too
  when `All`.

The time comes as a parameter: the domain never reads the clock.

## Policies

None of its own. Lending a book composes `book.WrittenBy`, a policy of the domain `book`, before `Open`.

## References

- `book.ID` in `Book`: the identity of the loan is the book it circulates; the loan never holds the `book.Book` nor
  any field of it (MODEL-7).
