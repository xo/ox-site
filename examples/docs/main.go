// Command docs writes its own man page and Markdown docs with the package
// metadoc of ox, from the hidden command __docs.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/xo/ox"
	"github.com/xo/ox/metadoc"
	"github.com/xo/ox/otx"
)

func main() {
	// a fixed date keeps the man page the same on each build
	date := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	ox.Run(
		ox.Usage("archive", "pack files into an archive"),
		ox.Defaults(),
		metadoc.Command(metadoc.ManPage(metadoc.Date(date)), metadoc.Markdown()),
		ox.Flags().
			String("output", "the archive to write", ox.Short("o"), ox.Default("out.tar")).
			Int("level", "the compression level, from 0 to 9", ox.Short("l"), ox.Default(6)),
		ox.ValidArgs(1, -1),
		ox.Exec(func(ctx context.Context, args []string) {
			fmt.Println("pack", args, "into", otx.String(ctx, "output"))
		}),
	)
}
