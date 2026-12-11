// Command head reads its command line as GNU head does: GNU getopt_long, the
// old form -5, and the messages of GNU getopt. It prints what it reads.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/xo/ox"
	"github.com/xo/ox/otx"
)

func main() {
	err := ox.RunError(
		context.Background(),
		ox.Usage("head", "write the first lines of files"),
		ox.Getopt(),
		ox.Abbrev(),
		ox.NumberWords(func(i int, word string) ([]string, bool) {
			// take -5 only as the first word, as GNU head does
			if i != 0 || word[0] != '-' {
				return nil, false
			}
			return []string{"-n", word[1:]}, true
		}),
		ox.Flags().
			Int("lines", "write the first NUM lines", ox.Short("n"), ox.Spec("NUM"), ox.Default(10)).
			Bool("quiet", "write no headers", ox.Short("q")).
			Bool("zero-terminated", "end lines with NUL", ox.Short("z")),
		ox.Exec(func(ctx context.Context, args []string) {
			fmt.Println("lines:", otx.Int(ctx, "lines"), "quiet:", otx.Bool(ctx, "quiet"), "files:", args)
		}),
	)
	var fe *ox.FlagError
	if errors.As(err, &fe) {
		if s, ok := fe.Getopt(); ok {
			fmt.Fprintln(os.Stderr, "head:", s)
			os.Exit(1)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "head:", err)
		os.Exit(1)
	}
}
