// Package yaml is the adapter of the books on a yaml file, books.yaml of a folder. It holds the two parts of the
// storage of book: Table, the file and the schema of its rows, which it exports once as the contract the queries
// read; and Repository, which implements book.Repository over Table. It translates both ways and decides nothing: it
// reads rows into books with book.RehydrateBook, never NewBook, so the domain checks the invariants of what was
// stored.
package yaml

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	yamlv3 "gopkg.in/yaml.v3"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
	"github.com/mlophez/polix-ai/internal/platform/file"
)

// Table is books.yaml of the folder Dir, the table of the books. A query reads it with Rows, from its out file
// (GOARCH-9); only Repository writes it.
// RULE: the adapter exports the schema of its storage once, as Table and Row: a query reads it, never copies it.
// RULE: Table only reads for the others: the writes stay unexported, for Repository.
type Table struct {
	Dir string // the folder that holds books.yaml
}

// Row is the schema of one book in books.yaml: the contract of the storage of book. Changing a field breaks, at
// compile time, every query that reads it.
type Row struct {
	ID      string   `yaml:"id"`
	Author  string   `yaml:"author"`
	Tags    []string `yaml:"tags,omitempty"`
	Version int      `yaml:"version"`
}

// Repository implements book.Repository over the Table of the folder Dir. Each Save and Delete reads, changes and
// writes the whole file. Save checks the version: a run that loaded a book someone saved since gets store.ErrConflict.
// Nothing locks the file between the read and the write, so two runs whose writes overlap may still lose one: the yaml
// files are for one writer at a time. The atomic write only keeps the file whole.
// RULE: one adapter per technology, in adapters/<technology>/: it translates both ways and decides nothing.
// RULE: Save stores the whole aggregate in one write, and checks the version it was loaded at.
type Repository struct {
	Dir string // the folder that holds books.yaml
}

// document is the shape of the whole file: the books.
type document struct {
	Books []Row `yaml:"books"`
}

// fileName is the name of the file of the books in a folder.
const fileName = "books.yaml"

// The adapter implements its contract: the compiler checks it here, next to it.
// RULE: the adapter asserts the interface it implements, next to it.
var _ book.Repository = Repository{}

// Rows reads the rows of the file, in its order: none without it, an error that names it when it is not yaml.
func (t Table) Rows(_ context.Context) ([]Row, error) {
	doc, err := t.read()
	return doc.Books, err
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

// write encodes the document to the file through file.Write, a temporary file and a rename: a run that stops
// meanwhile leaves the old file or the new one, never half of it.
func (t Table) write(doc document) error {
	data, err := yamlv3.Marshal(doc)
	if err != nil {
		return err
	}
	return file.Write(filepath.Join(t.Dir, fileName), data)
}

// Get returns the book id of the file, rehydrated, or book.ErrNotFound.
func (r Repository) Get(_ context.Context, id book.ID) (book.Book, error) {
	doc, err := Table(r).read()
	if err != nil {
		return book.Book{}, err
	}
	i := slices.IndexFunc(doc.Books, func(w Row) bool { return w.ID == id.String() })
	if i < 0 {
		return book.Book{}, book.ErrNotFound
	}
	return rehydrate(doc.Books[i])
}

// Save writes the whole book at its next version, in one write: it adds the row of a book
// of version 0 and replaces the row of one of version n while the stored row is still n, or returns
// store.ErrConflict and writes nothing.
func (r Repository) Save(_ context.Context, b book.Book) error {
	doc, err := Table(r).read()
	if err != nil {
		return err
	}
	w := toRow(b)
	i := slices.IndexFunc(doc.Books, func(x Row) bool { return x.ID == w.ID })
	switch {
	case i < 0 && b.Version == 0:
		doc.Books = append(doc.Books, w)
	case i >= 0 && doc.Books[i].Version == b.Version:
		doc.Books[i] = w
	default:
		return store.ErrConflict
	}
	return Table(r).write(doc)
}

// Delete removes the row of the book id from the file, or returns book.ErrNotFound.
func (r Repository) Delete(_ context.Context, id book.ID) error {
	doc, err := Table(r).read()
	if err != nil {
		return err
	}
	n := len(doc.Books)
	doc.Books = slices.DeleteFunc(doc.Books, func(w Row) bool { return w.ID == id.String() })
	if len(doc.Books) == n {
		return book.ErrNotFound
	}
	return Table(r).write(doc)
}

// rehydrate turns a row into a book: its value objects through their New<Type>, then always RehydrateBook, so an
// invalid row is the error of the domain.
// RULE: the adapter reads with Rehydrate<Aggregate>, never New<Aggregate>: an invalid row is a domain error.
func rehydrate(w Row) (book.Book, error) {
	id, err := book.NewID(w.ID)
	if err != nil {
		return book.Book{}, err
	}
	by, err := author.NewID(w.Author)
	if err != nil {
		return book.Book{}, err
	}
	tags := make([]book.Tag, len(w.Tags))
	for i, s := range w.Tags {
		if tags[i], err = book.NewTag(s); err != nil {
			return book.Book{}, err
		}
	}
	return book.RehydrateBook(id, by, tags, w.Version)
}

// toRow reads the public fields of the book into a row, at its next version.
func toRow(b book.Book) Row {
	tags := make([]string, len(b.Tags))
	for i, t := range b.Tags {
		tags[i] = t.String()
	}
	return Row{ID: b.ID.String(), Author: b.Author.String(), Tags: tags, Version: b.Version + 1}
}
