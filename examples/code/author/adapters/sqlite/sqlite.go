// Package sqlite is the adapter of the authors on SQLite. It holds Schema, the table authors created by its DDL, the
// contract the queries write their SQL against, and Repository, which implements author.Repository over it.
// Repository translates both ways and decides nothing: it reads rows into authors with author.RehydrateAuthor, never
// NewAuthor, so the domain checks the invariants of what was stored. It takes a *sql.DB already open, the one
// cmd/polix opens once for every module.
package sqlite

import (
	"context"
	"database/sql"
	"errors"

	"github.com/mlophez/polix-ai/examples/code/author"
)

// Schema is the table of author in the database DB. Its DDL is the schema of the storage of author, exported once:
// a query writes its SQL against it, and its test, which writes it with Repository, fails when it changes. cmd/polix
// runs Create once, before any use case.
type Schema struct {
	DB *sql.DB // the database that holds the table
}

// Repository implements author.Repository over the table of the database DB. cmd/polix would build it once.
// Each Save and Delete is one statement, atomic in SQLite: of two runs that save the same author at once, the last
// one wins, and the other waits as long as the busy_timeout of the connection.
// RULE: one adapter per technology: it reads with RehydrateAuthor, never NewAuthor, and decides nothing.
type Repository struct {
	DB *sql.DB // the database that holds the table of Schema
}

// ddl creates the table of author.
const ddl = `
CREATE TABLE IF NOT EXISTS authors (
	id   TEXT PRIMARY KEY,
	name TEXT NOT NULL
);`

// Repository implements author.Repository: the compiler checks it here, next to the adapter.
var _ author.Repository = Repository{}

// Create creates the table of author when it does not exist.
func (s Schema) Create(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, ddl)
	return err
}

// Get returns the author id, rehydrated, or author.ErrNotFound.
func (r Repository) Get(ctx context.Context, id author.ID) (author.Author, error) {
	var gotID, name string
	err := r.DB.QueryRowContext(ctx, `SELECT id, name FROM authors WHERE id = ?`, string(id)).Scan(&gotID, &name)
	if errors.Is(err, sql.ErrNoRows) {
		return author.Author{}, author.ErrNotFound
	}
	if err != nil {
		return author.Author{}, err
	}
	return author.RehydrateAuthor(author.ID(gotID), name)
}

// Save stores the whole author, adding its row or replacing the one with its id.
func (r Repository) Save(ctx context.Context, a author.Author) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO authors (id, name) VALUES (?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name`, string(a.ID), a.Name)
	return err
}

// Delete removes the author id, or returns author.ErrNotFound.
func (r Repository) Delete(ctx context.Context, id author.ID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM authors WHERE id = ?`, string(id))
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return author.ErrNotFound
	}
	return nil
}
