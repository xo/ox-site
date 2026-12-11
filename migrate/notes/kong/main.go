// Command notes is the notes program of the site, written with kong.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/alecthomas/kong"
)

// CLI is the command line of notes.
type CLI struct {
	File    string           `help:"the file of the notes" short:"f" default:"${home}/.notes"`
	Quiet   bool             `help:"write nothing" short:"q"`
	Version kong.VersionFlag `help:"show version, then exit" short:"v"`

	Add  AddCmd  `cmd:"" help:"add a note" aliases:"new"`
	List ListCmd `cmd:"" help:"list the notes" aliases:"ls"`
	Done DoneCmd `cmd:"" help:"mark a note done"`
}

// AddCmd adds a note.
type AddCmd struct {
	Tag      []string `help:"a tag of the note" short:"t"`
	Priority int      `help:"the priority, from 1 to 5" short:"p" default:"3"`
	Text     []string `arg:"" help:"the text of the note"`
}

// Run runs the command.
func (cmd *AddCmd) Run() error {
	fmt.Printf("add %q, tags %v, priority %d\n", strings.Join(cmd.Text, " "), cmd.Tag, cmd.Priority)
	return nil
}

// ListCmd lists the notes.
type ListCmd struct {
	All   bool `help:"list the done notes too" short:"a"`
	Limit int  `help:"the most notes to list" short:"n" default:"10"`
}

// Run runs the command.
func (cmd *ListCmd) Run() error {
	fmt.Printf("list %d notes, all %t\n", cmd.Limit, cmd.All)
	return nil
}

// DoneCmd marks a note done.
type DoneCmd struct {
	ID string `arg:"" help:"the note"`
}

// Run runs the command.
func (cmd *DoneCmd) Run() error {
	fmt.Printf("done %s\n", cmd.ID)
	return nil
}

func main() {
	home, _ := os.UserHomeDir()
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Name("notes"),
		kong.Description("keep short notes"),
		kong.Vars{"version": "0.0.0-dev", "home": home},
	)
	ctx.FatalIfErrorf(ctx.Run())
}
