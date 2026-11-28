package main

import (
	"context"
	"database/sql"
	"io"

	"github.com/spf13/cobra"
	_ "modernc.org/sqlite"

	"github.com/mlophez/polix-ai/examples/code/internal/app/author"
	authorsqlite "github.com/mlophez/polix-ai/examples/code/internal/app/author/adapters/sqlite"
	authoryaml "github.com/mlophez/polix-ai/examples/code/internal/app/author/adapters/yaml"
	"github.com/mlophez/polix-ai/examples/code/internal/app/book"
	booksqlite "github.com/mlophez/polix-ai/examples/code/internal/app/book/adapters/sqlite"
	bookyaml "github.com/mlophez/polix-ai/examples/code/internal/app/book/adapters/yaml"
	booklist "github.com/mlophez/polix-ai/examples/code/internal/app/book/features/list"
	"github.com/mlophez/polix-ai/examples/code/internal/app/loan"
	loansqlite "github.com/mlophez/polix-ai/examples/code/internal/app/loan/adapters/sqlite"
	loanyaml "github.com/mlophez/polix-ai/examples/code/internal/app/loan/adapters/yaml"
	loanclose "github.com/mlophez/polix-ai/examples/code/internal/app/loan/features/close"
	loannotify "github.com/mlophez/polix-ai/examples/code/internal/app/loan/features/notify"
	loanopen "github.com/mlophez/polix-ai/examples/code/internal/app/loan/features/open"
	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
)

// library is the storage of one technology, every adapter built once: the repositories the commands save through
// and the outbound adapter of the query.
type library struct {
	books     book.Repository
	authors   author.Repository
	loans     loan.Repository
	loadBooks func(context.Context, booklist.Filter) ([]booklist.View, error)
}

// open builds the library on the SQLite database path when it is given, with its tables, or else on the yaml files of
// the folder dir. It returns the function that closes what it opened.
func open(ctx context.Context, path, dir string) (library, func() error, error) {
	if path == "" {
		if dir == "" {
			dir = "."
		}
		return library{
			books:     bookyaml.Repository{Dir: dir},
			authors:   authoryaml.Repository{Dir: dir},
			loans:     loanyaml.Repository{Dir: dir},
			loadBooks: booklist.LoadBooksYAML(dir),
		}, func() error { return nil }, nil
	}
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return library{}, nil, err
	}
	for _, create := range []func(context.Context) error{
		booksqlite.Schema{DB: db}.Create, authorsqlite.Schema{DB: db}.Create, loansqlite.Schema{DB: db}.Create,
	} {
		if err := create(ctx); err != nil {
			_ = db.Close()
			return library{}, nil, err
		}
	}
	return library{
		books:     booksqlite.Repository{DB: db},
		authors:   authorsqlite.Repository{DB: db},
		loans:     loansqlite.Repository{DB: db},
		loadBooks: booklist.LoadBooksSQLite(db),
	}, db.Close, nil
}

// root builds the command of the library on lib: every use case wired to its Store, the Kit and its Port. It is the
// process of the library, read in one place: which use case follows which. Today one: NotifyLoan follows OpenLoan,
// wired to the Port of OpenLoan, so neither imports the other.
// RULE: the composition root is the only place that chains use cases: it wires the Run of the one that follows into
// RULE: the Port of the one it follows.
func root(lib library, k kit.Kit, out io.Writer) *cobra.Command {
	notify := loannotify.In{Kit: k, Port: loannotify.Port{TellLoan: loannotify.TellLoan(out)}}
	open := loanopen.In{
		Store: loanopen.Store{Loans: lib.loans, Books: lib.books, Authors: lib.authors},
		Kit:   k,
		Port:  loanopen.Port{Opened: notify.Run},
	}
	c := &cobra.Command{Use: "library", Short: "A small library", SilenceUsage: true}
	c.AddCommand(
		loanopen.Command(open),
		loanclose.Command(loanclose.In{Store: loanclose.Store{Loans: lib.loans}, Kit: k}),
		booklist.Command(booklist.In{Kit: k, Port: booklist.Port{LoadBooks: lib.loadBooks}}),
	)
	return c
}
