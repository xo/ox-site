// Command notes is the notes program of the site, written with urfave/cli.
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/urfave/cli/v3"
)

func main() {
	home, _ := os.UserHomeDir()
	cmd := &cli.Command{
		Name:    "notes",
		Usage:   "keep short notes",
		Version: "0.0.0-dev",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "file", Aliases: []string{"f"}, Value: filepath.Join(home, ".notes"), Usage: "the file of the notes"},
			&cli.BoolFlag{Name: "quiet", Aliases: []string{"q"}, Usage: "write nothing"},
		},
		Commands: []*cli.Command{
			{
				Name:    "add",
				Usage:   "add a note",
				Aliases: []string{"new"},
				Flags: []cli.Flag{
					&cli.StringSliceFlag{Name: "tag", Aliases: []string{"t"}, Usage: "a tag of the note"},
					&cli.IntFlag{Name: "priority", Aliases: []string{"p"}, Value: 3, Usage: "the priority, from 1 to 5"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.NArg() < 1 {
						return fmt.Errorf("add takes at least 1 arg")
					}
					fmt.Printf("add %q, tags %v, priority %d\n",
						strings.Join(cmd.Args().Slice(), " "), cmd.StringSlice("tag"), cmd.Int("priority"))
					return nil
				},
			},
			{
				Name:    "list",
				Usage:   "list the notes",
				Aliases: []string{"ls"},
				Flags: []cli.Flag{
					&cli.BoolFlag{Name: "all", Aliases: []string{"a"}, Usage: "list the done notes too"},
					&cli.IntFlag{Name: "limit", Aliases: []string{"n"}, Value: 10, Usage: "the most notes to list"},
				},
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.NArg() != 0 {
						return fmt.Errorf("list takes no args")
					}
					fmt.Printf("list %d notes, all %t\n", cmd.Int("limit"), cmd.Bool("all"))
					return nil
				},
			},
			{
				Name:  "done",
				Usage: "mark a note done",
				Action: func(ctx context.Context, cmd *cli.Command) error {
					if cmd.NArg() != 1 {
						return fmt.Errorf("done takes 1 arg")
					}
					fmt.Printf("done %s\n", cmd.Args().First())
					return nil
				},
			},
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
