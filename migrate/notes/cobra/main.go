// Command notes is the notes program of the site, written with cobra.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func main() {
	home, _ := os.UserHomeDir()
	root := &cobra.Command{
		Use:          "notes",
		Short:        "keep short notes",
		Version:      "0.0.0-dev",
		SilenceUsage: true,
	}
	root.PersistentFlags().StringP("file", "f", filepath.Join(home, ".notes"), "the file of the notes")
	root.PersistentFlags().BoolP("quiet", "q", false, "write nothing")

	add := &cobra.Command{
		Use:     "add",
		Short:   "add a note",
		Aliases: []string{"new"},
		Args:    cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			tags, err := cmd.Flags().GetStringSlice("tag")
			if err != nil {
				return err
			}
			priority, err := cmd.Flags().GetInt("priority")
			if err != nil {
				return err
			}
			fmt.Printf("add %q, tags %v, priority %d\n", strings.Join(args, " "), tags, priority)
			return nil
		},
	}
	add.Flags().StringSliceP("tag", "t", nil, "a tag of the note")
	add.Flags().IntP("priority", "p", 3, "the priority, from 1 to 5")

	list := &cobra.Command{
		Use:     "list",
		Short:   "list the notes",
		Aliases: []string{"ls"},
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			all, err := cmd.Flags().GetBool("all")
			if err != nil {
				return err
			}
			limit, err := cmd.Flags().GetInt("limit")
			if err != nil {
				return err
			}
			fmt.Printf("list %d notes, all %t\n", limit, all)
			return nil
		},
	}
	list.Flags().BoolP("all", "a", false, "list the done notes too")
	list.Flags().IntP("limit", "n", 10, "the most notes to list")

	done := &cobra.Command{
		Use:   "done",
		Short: "mark a note done",
		Args:  cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("done %s\n", args[0])
		},
	}

	root.AddCommand(add, list, done)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
