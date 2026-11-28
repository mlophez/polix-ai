// Package yaml is the adapter of the authors on a yaml file, authors.yaml of a folder. It holds Table, the file and
// the schema of its rows, which it exports once as the contract the queries read, and Repository, which implements
// author.Repository over Table. Repository translates both ways and decides nothing: it reads rows into authors with
// author.RehydrateAuthor, never NewAuthor, so the domain checks the invariants of what was stored.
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
	"github.com/mlophez/polix-ai/examples/code/internal/platform/store"
	"github.com/mlophez/polix-ai/internal/platform/file"
)

// Table is authors.yaml of the folder Dir, the table of the authors. A query reads it with Rows, from its out file
// (GOARCH-9); only Repository writes it.
// RULE: the adapter exports the schema of its storage once, as Table and Row: a query reads it, never copies it.
type Table struct {
	Dir string // the folder that holds authors.yaml
}

// Row is the schema of one author in authors.yaml: the contract of the storage of author. Changing a field breaks,
// at compile time, every query that reads it.
type Row struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	Version int    `yaml:"version"`
}

// document is the shape of the whole file.
type document struct {
	Authors []Row `yaml:"authors"`
}

// Repository implements author.Repository over the Table of the folder Dir. cmd/polix would build it once.
// Each Save and Delete reads, changes and writes the whole file. Save checks the version: a run that loaded an
// author someone saved since gets store.ErrConflict. Nothing locks the file between the read and the write, so two
// runs whose writes overlap may still lose one: the yaml files are for one writer at a time. The atomic write only
// keeps the file whole.
// RULE: one adapter per technology: it reads with RehydrateAuthor, never NewAuthor, and decides nothing.
type Repository struct {
	Dir string // the folder that holds authors.yaml
}

// fileName is the name of the file of the authors in a folder.
const fileName = "authors.yaml"

// Repository implements author.Repository: the compiler checks it here, next to the adapter.
var _ author.Repository = Repository{}

// Rows reads the rows of the file, in its order: none without it, an error that names it when it is not yaml.
func (t Table) Rows(_ context.Context) ([]Row, error) {
	doc, err := t.read()
	return doc.Authors, err
}

// Get returns the author id of the file, rehydrated, or author.ErrNotFound.
func (r Repository) Get(_ context.Context, id author.ID) (author.Author, error) {
	doc, err := r.table().read()
	if err != nil {
		return author.Author{}, err
	}
	i := slices.IndexFunc(doc.Authors, func(w Row) bool { return w.ID == id.String() })
	if i < 0 {
		return author.Author{}, author.ErrNotFound
	}
	return rehydrate(doc.Authors[i])
}

// Save writes the whole author to the file at its next version: it adds the row of an author of version 0 and
// replaces the row of one of version n while the stored row is still n, or returns store.ErrConflict.
func (r Repository) Save(_ context.Context, a author.Author) error {
	doc, err := r.table().read()
	if err != nil {
		return err
	}
	w := Row{ID: a.ID.String(), Name: a.Name, Version: a.Version + 1}
	i := slices.IndexFunc(doc.Authors, func(x Row) bool { return x.ID == w.ID })
	switch {
	case i < 0 && a.Version == 0:
		doc.Authors = append(doc.Authors, w)
	case i >= 0 && doc.Authors[i].Version == a.Version:
		doc.Authors[i] = w
	default:
		return store.ErrConflict
	}
	return r.table().write(doc)
}

// Delete removes the row of the author id from the file, or returns author.ErrNotFound.
func (r Repository) Delete(_ context.Context, id author.ID) error {
	doc, err := r.table().read()
	if err != nil {
		return err
	}
	n := len(doc.Authors)
	doc.Authors = slices.DeleteFunc(doc.Authors, func(w Row) bool { return w.ID == id.String() })
	if len(doc.Authors) == n {
		return author.ErrNotFound
	}
	return r.table().write(doc)
}

// table is the Table of the folder of the repository.
func (r Repository) table() Table {
	return Table(r)
}

// rehydrate turns a row into an author: always RehydrateAuthor, so an invalid row is the error of the domain.
func rehydrate(w Row) (author.Author, error) {
	id, err := author.NewID(w.ID)
	if err != nil {
		return author.Author{}, err
	}
	return author.RehydrateAuthor(id, w.Name, w.Version)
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
