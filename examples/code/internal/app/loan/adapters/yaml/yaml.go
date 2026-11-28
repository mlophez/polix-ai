// Package yaml is the adapter of the loans on a yaml file, loans.yaml of a folder. It holds the two parts of the
// storage of loan: Table, the file and the schema of its rows, which it exports once as the contract the queries
// read; and Repository, which implements loan.Repository over Table. It translates both ways and decides nothing: it
// reads rows into loans with loan.RehydrateLoan, so the domain checks the invariants of what was stored.
package yaml

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	yamlv3 "gopkg.in/yaml.v3"

	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
	"github.com/mlophez/polix-ai/internal/platform/file"
)

// Table is loans.yaml of the folder Dir, the table of the loans. A query reads it with Rows, from its out file; only
// Repository writes it.
type Table struct {
	Dir string // the folder that holds loans.yaml
}

// Row is the schema of one loan in loans.yaml: the contract of the storage of loan. A book without a row was never
// lent.
type Row struct {
	Book     string    `yaml:"book"`
	Status   string    `yaml:"status"`
	OpenedAt time.Time `yaml:"opened_at,omitempty"`
	ClosedAt time.Time `yaml:"closed_at,omitempty"`
	Version  int       `yaml:"version"`
}

// Repository implements loan.Repository over the Table of the folder Dir. Each Save and Delete reads, changes and
// writes the whole file. Save checks the version: a run that loaded a loan someone saved since gets
// store.ErrConflict. Nothing locks the file between the read and the write: the yaml files are for one writer at a
// time.
type Repository struct {
	Dir string // the folder that holds loans.yaml
}

// document is the shape of the whole file: the loans.
type document struct {
	Loans []Row `yaml:"loans"`
}

// fileName is the name of the file of the loans in a folder.
const fileName = "loans.yaml"

// The adapter implements its contract: the compiler checks it here, next to it.
var _ loan.Repository = Repository{}

// Rows reads the rows of the file, in its order: none without it, an error that names it when it is not yaml.
func (t Table) Rows(_ context.Context) ([]Row, error) {
	doc, err := t.read()
	return doc.Loans, err
}

// read decodes the file: an empty document without it, an error that names it when it is not yaml.
func (t Table) read() (document, error) {
	p := filepath.Join(t.Dir, fileName)
	data, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return document{}, nil
	}
	if err != nil {
		return document{}, err
	}
	var doc document
	if err := yamlv3.Unmarshal(data, &doc); err != nil {
		return document{}, fmt.Errorf("%s: %w", p, err)
	}
	return doc, nil
}

// write encodes the document to the file through file.Write, a temporary file and a rename.
func (t Table) write(doc document) error {
	data, err := yamlv3.Marshal(doc)
	if err != nil {
		return err
	}
	return file.Write(filepath.Join(t.Dir, fileName), data)
}

// Get returns the loan of the book id, rehydrated: closed and at version 0 when the file has no row of it, since the
// book was never lent.
// RULE: the adapter of an aggregate that exists for every entity of another (one Loan per book) rehydrates its state
// RULE: before the first Save when nothing is stored, at version 0: absence is a state, never an error.
func (r Repository) Get(_ context.Context, id book.ID) (loan.Loan, error) {
	doc, err := Table(r).read()
	if err != nil {
		return loan.Loan{}, err
	}
	i := slices.IndexFunc(doc.Loans, func(w Row) bool { return w.Book == id.String() })
	if i < 0 {
		return loan.RehydrateLoan(id, loan.Closed, time.Time{}, time.Time{}, 0)
	}
	return rehydrate(doc.Loans[i])
}

// Save writes the whole loan at its next version, in one write: it adds the row of a loan of version 0 and replaces
// the row of one of version n while the stored row is still n, or returns store.ErrConflict and writes nothing.
func (r Repository) Save(_ context.Context, l loan.Loan) error {
	doc, err := Table(r).read()
	if err != nil {
		return err
	}
	w := toRow(l)
	i := slices.IndexFunc(doc.Loans, func(x Row) bool { return x.Book == w.Book })
	switch {
	case i < 0 && l.Version == 0:
		doc.Loans = append(doc.Loans, w)
	case i >= 0 && doc.Loans[i].Version == l.Version:
		doc.Loans[i] = w
	default:
		return store.ErrConflict
	}
	return Table(r).write(doc)
}

// Delete removes the row of the loan of the book id from the file, or returns loan.ErrNotFound.
func (r Repository) Delete(_ context.Context, id book.ID) error {
	doc, err := Table(r).read()
	if err != nil {
		return err
	}
	n := len(doc.Loans)
	doc.Loans = slices.DeleteFunc(doc.Loans, func(w Row) bool { return w.Book == id.String() })
	if len(doc.Loans) == n {
		return loan.ErrNotFound
	}
	return Table(r).write(doc)
}

// rehydrate turns a row into a loan through loan.RehydrateLoan, so an invalid row is the error of the domain.
func rehydrate(w Row) (loan.Loan, error) {
	id, err := book.NewID(w.Book)
	if err != nil {
		return loan.Loan{}, err
	}
	status, err := loan.ParseStatus(w.Status)
	if err != nil {
		return loan.Loan{}, err
	}
	return loan.RehydrateLoan(id, status, w.OpenedAt, w.ClosedAt, w.Version)
}

// toRow reads the public fields of the loan into a row, at its next version.
func toRow(l loan.Loan) Row {
	return Row{Book: l.Book.String(), Status: string(l.Status), OpenedAt: l.OpenedAt, ClosedAt: l.ClosedAt,
		Version: l.Version + 1}
}
