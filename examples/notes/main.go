// Command notes keeps short notes. It shows sub commands, aliases, the flags
// that a sub command inherits, and the help and completion that ox writes.
// It prints what it does, and writes no file.
package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/xo/ox"
	"github.com/xo/ox/otx"
)

func main() {
	ox.Run(
		ox.Usage("notes", "keep short notes"),
		ox.Defaults(),
		ox.Flags().
			String("file", "the file of the notes", ox.Short("f"), ox.Default("$HOME/.notes")).
			Bool("quiet", "write nothing", ox.Short("q")),
		ox.Sub(
			ox.Usage("add", "add a note"),
			ox.Aliases("new"),
			ox.Flags().
				Slice("tag", "a tag of the note", ox.Short("t")).
				Int("priority", "the priority, from 1 to 5", ox.Short("p"), ox.Default(3)),
			ox.ValidArgs(1, -1),
			ox.Exec(add),
		),
		ox.Sub(
			ox.Usage("list", "list the notes"),
			ox.Aliases("ls"),
			ox.Flags().
				Bool("all", "list the done notes too", ox.Short("a")).
				Int("limit", "the most notes to list", ox.Short("n"), ox.Default(10)),
			ox.ValidArgs(0, 0),
			ox.Exec(list),
		),
		ox.Sub(
			ox.Usage("done", "mark a note done"),
			ox.ValidArgs(1, 1),
			ox.Exec(done),
		),
	)
}

func add(ctx context.Context, args []string) {
	fmt.Printf("add %q, tags %v, priority %d\n",
		strings.Join(args, " "), otx.Slice[string](ctx, "tag"), otx.Int(ctx, "priority"))
}

func list(ctx context.Context) {
	fmt.Printf("list %d notes, all %t\n", otx.Int(ctx, "limit"), otx.Bool(ctx, "all"))
}

func done(args []string) {
	fmt.Printf("done %s\n", args[0])
}
