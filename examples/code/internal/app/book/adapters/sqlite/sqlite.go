// Package sqlite is the adapter of the books on SQLite. It holds the two parts of the storage of book: Schema, the
// tables books and book_tags, created by its DDL, the contract the queries write their SQL against; and Repository,
// which implements book.Repository over those tables. It translates both ways and decides nothing:
// it reads rows into books with book.RehydrateBook, never NewBook, so the domain checks the invariants of what was
// stored. It takes a *sql.DB already open: the composition root opens the database once, with the driver
// modernc.org/sqlite (pure Go, no cgo) and a busy_timeout, and passes it to the Schema and the Repository of every
// module.
package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// Schema is the tables of book in the database DB. Its DDL is the schema of the storage of book, exported once:
// a query writes its SQL against these tables and columns, and its test, which writes them with Repository, fails
// when they change. The composition root runs Create once, before any use case.
// RULE: in SQL the adapter exports its schema as the DDL of Schema: the queries write SQL against it, and their test
// RULE: writes it with the Repository, since the compiler cannot check a column named in SQL.
type Schema struct {
	DB *sql.DB // the database that holds the tables
}

// Repository implements book.Repository over the tables of the database DB. Each Save and Delete is one transaction:
// the book and its tags are stored whole or not at all. Save writes only while the stored version is the
// one the book was loaded at: of two runs that loaded the same book, the second to save gets store.ErrConflict.
// RULE: one adapter per technology, in adapters/<technology>/: it translates both ways and decides nothing.
// RULE: an adapter of a database writes each aggregate in one transaction.
type Repository struct {
	DB *sql.DB // the database that holds the tables of Schema
}

// row is the shape of one book in the table books.
type row struct {
	id      string
	author  string
	version int
}

// ddl creates the tables of book: books and book_tags, its tags in their order. The author is a reference by id to the
// module author, with no foreign key: the modules keep their tables apart.
const ddl = `
CREATE TABLE IF NOT EXISTS books (
	id      TEXT PRIMARY KEY,
	author  TEXT NOT NULL,
	version INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS book_tags (
	book     TEXT NOT NULL,
	tag      TEXT NOT NULL,
	position INTEGER NOT NULL,
	PRIMARY KEY (book, tag)
);`

// The adapter implements its contract: the compiler checks it here, next to it.
// RULE: the adapter asserts the interface it implements, next to it.
var _ book.Repository = Repository{}

// Create creates the tables of book when they do not exist.
func (s Schema) Create(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, ddl)
	return err
}

// Get returns the book id with its tags, rehydrated, or book.ErrNotFound.
func (r Repository) Get(ctx context.Context, id book.ID) (book.Book, error) {
	var w row
	err := r.DB.QueryRowContext(ctx, `SELECT id, author, version FROM books WHERE id = ?`,
		id.String()).Scan(&w.id, &w.author, &w.version)
	if errors.Is(err, sql.ErrNoRows) {
		return book.Book{}, book.ErrNotFound
	}
	if err != nil {
		return book.Book{}, err
	}
	tags, err := r.tags(ctx, w.id)
	if err != nil {
		return book.Book{}, err
	}
	return rehydrate(w, tags)
}

// Save stores the whole book at its next version in one transaction: its row and its tags. It inserts
// the row of a book of version 0, and updates the row of one of version n only while the stored row is still n;
// otherwise (the id taken, the row changed or deleted since it was loaded) it rolls back and returns
// store.ErrConflict.
func (r Repository) Save(ctx context.Context, b book.Book) error {
	return inTx(ctx, r.DB, func(tx *sql.Tx) error {
		query := `UPDATE books SET author = ?, version = ? WHERE id = ? AND version = ?`
		args := []any{b.Author.String(), b.Version + 1, b.ID.String(), b.Version}
		if b.Version == 0 {
			query = `INSERT INTO books (author, version, id) VALUES (?, ?, ?) ON CONFLICT (id) DO NOTHING`
			args = args[:3]
		}
		res, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return store.ErrConflict
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM book_tags WHERE book = ?`, b.ID.String()); err != nil {
			return err
		}
		for i, t := range b.Tags {
			if _, err := tx.ExecContext(ctx, `INSERT INTO book_tags (book, tag, position) VALUES (?, ?, ?)`,
				b.ID.String(), t.String(), i); err != nil {
				return err
			}
		}
		return nil
	})
}

// Delete removes the book id and its tags in one transaction, or returns book.ErrNotFound and changes nothing.
func (r Repository) Delete(ctx context.Context, id book.ID) error {
	return inTx(ctx, r.DB, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM book_tags WHERE book = ?`, id.String()); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `DELETE FROM books WHERE id = ?`, id.String())
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			return book.ErrNotFound
		}
		return nil
	})
}

// tags returns the tags of the book id in their order.
func (r Repository) tags(ctx context.Context, id string) ([]string, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT tag FROM book_tags WHERE book = ? ORDER BY position`, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var tags []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// inTx runs fn in one transaction of db, committed when fn returns nil and rolled back otherwise.
func inTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return tx.Commit()
}

// rehydrate turns a row and its tags into a book: its value objects through their New<Type>, then always
// RehydrateBook, so an invalid row is the error of the domain.
// RULE: the adapter reads with Rehydrate<Aggregate>, never New<Aggregate>: an invalid row is a domain error.
func rehydrate(w row, tags []string) (book.Book, error) {
	id, err := book.NewID(w.id)
	if err != nil {
		return book.Book{}, err
	}
	by, err := author.NewID(w.author)
	if err != nil {
		return book.Book{}, err
	}
	ts := make([]book.Tag, len(tags))
	for i, s := range tags {
		if ts[i], err = book.NewTag(s); err != nil {
			return book.Book{}, err
		}
	}
	return book.RehydrateBook(id, by, ts, w.version)
}
