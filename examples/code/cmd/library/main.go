// Command library is the composition root of the reference module: the only place that knows every piece and joins
// them. It picks the technology of the storage, builds each adapter once, wires each use case to its Store, the Kit
// and its Port, and chains the use cases that follow others. No use case imports another: they compose here.
// It is never part of polix (GOARCH-50).
//
// Usage: library lend <id> | library return <id> | library list [--tag <tag>] [--all], on the yaml files of the folder $LIBRARY_DIR (by
// default the current one), or on the SQLite database $LIBRARY_DB when it is set.
package main

import (
	"context"
	"io"
	"os"

	"github.com/mlophez/polix-ai/examples/code/internal/platform/kit"
)

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout, os.Getenv); err != nil {
		os.Exit(1)
	}
}

// run opens the library of the technology the environment asks for and runs the command of args on it.
func run(ctx context.Context, args []string, out io.Writer, env func(string) string) error {
	lib, closeLib, err := open(ctx, env("LIBRARY_DB"), env("LIBRARY_DIR"))
	if err != nil {
		return err
	}
	defer func() { _ = closeLib() }()
	c := root(lib, kit.System(), out)
	c.SetArgs(args)
	c.SetOut(out)
	return c.ExecuteContext(ctx)
}
