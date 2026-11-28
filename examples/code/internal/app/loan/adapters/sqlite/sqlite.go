// Package sqlite is the adapter of the loans on SQLite. It holds the two parts of the storage of loan: Schema, the
// table loans, created by its DDL, the contract the queries write their SQL against; and Repository, which implements
// loan.Repository over it. It translates both ways and decides nothing: it reads rows into loans with
// loan.RehydrateLoan, so the domain checks the invariants of what was stored. It takes a *sql.DB already open.
package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
)

// Schema is the table of loan in the database DB. Its DDL is the schema of the storage of loan, exported once: a
// query writes its SQL against it. The composition root runs Create once, before any use case.
type Schema struct {
	DB *sql.DB // the database that holds the table
}

// Repository implements loan.Repository over the table loans of the database DB. Save writes only while the stored
// version is the one the loan was loaded at: of two runs that lent the same book, the second gets store.ErrConflict.
type Repository struct {
	DB *sql.DB // the database that holds the table of Schema
}

// ddl creates the table of loan: one row per book that was ever lent. The book is a reference by id to the module
// book, with no foreign key: the modules keep their tables apart.
const ddl = `
CREATE TABLE IF NOT EXISTS loans (
	book      TEXT PRIMARY KEY,
	status    TEXT NOT NULL,
	opened_at TEXT,
	closed_at TEXT,
	version   INTEGER NOT NULL
);`

// The adapter implements its contract: the compiler checks it here, next to it.
var _ loan.Repository = Repository{}

// Create creates the table of loan when it does not exist.
func (s Schema) Create(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, ddl)
	return err
}

// Get returns the loan of the book id, rehydrated: closed and at version 0 when the table has no row of it, since
// the book was never lent.
func (r Repository) Get(ctx context.Context, id book.ID) (loan.Loan, error) {
	var status string
	var openedAt, closedAt sql.NullString
	var version int
	err := r.DB.QueryRowContext(ctx, `SELECT status, opened_at, closed_at, version FROM loans WHERE book = ?`,
		id.String()).Scan(&status, &openedAt, &closedAt, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return loan.RehydrateLoan(id, loan.Closed, time.Time{}, time.Time{}, 0)
	}
	if err != nil {
		return loan.Loan{}, err
	}
	s, err := loan.ParseStatus(status)
	if err != nil {
		return loan.Loan{}, err
	}
	opened, err := parseTime(openedAt)
	if err != nil {
		return loan.Loan{}, fmt.Errorf("loan %s: opened_at: %w", id, err)
	}
	closed, err := parseTime(closedAt)
	if err != nil {
		return loan.Loan{}, fmt.Errorf("loan %s: closed_at: %w", id, err)
	}
	return loan.RehydrateLoan(id, s, opened, closed, version)
}

// Save stores the whole loan at its next version: it inserts the row of a loan of version 0, and updates the row of
// one of version n only while the stored row is still n; otherwise it returns store.ErrConflict.
func (r Repository) Save(ctx context.Context, l loan.Loan) error {
	query := `UPDATE loans SET status = ?, opened_at = ?, closed_at = ?, version = ? WHERE book = ? AND version = ?`
	args := []any{string(l.Status), formatTime(l.OpenedAt), formatTime(l.ClosedAt), l.Version + 1, l.Book.String(),
		l.Version}
	if l.Version == 0 {
		query = `INSERT INTO loans (status, opened_at, closed_at, version, book) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (book) DO NOTHING`
		args = args[:5]
	}
	res, err := r.DB.ExecContext(ctx, query, args...)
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
	return nil
}

// Delete removes the loan of the book id, or returns loan.ErrNotFound.
func (r Repository) Delete(ctx context.Context, id book.ID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM loans WHERE book = ?`, id.String())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return loan.ErrNotFound
	}
	return nil
}

// formatTime writes t in RFC 3339, or NULL when it is zero.
func formatTime(t time.Time) sql.NullString {
	return sql.NullString{String: t.Format(time.RFC3339Nano), Valid: !t.IsZero()}
}

// parseTime reads a time written by formatTime: zero for NULL.
func parseTime(s sql.NullString) (time.Time, error) {
	if !s.Valid {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339Nano, s.String)
}
