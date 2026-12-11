// Command notes is the notes program of the site, written with ox.AppFrom
// from structs and their doc comments, as kong builds a program from structs.
package main

//go:generate go run github.com/xo/ox/cmd/oxdoc

import (
	"fmt"
	"strings"

	"github.com/xo/ox"
)

// Notes keeps short notes.
//
// Description:
//
//	keep short notes
type Notes struct {
	// the file of the notes
	File string `ox:",short:f,default:$HOME/.notes"`
	// write nothing
	Quiet bool `ox:",short:q"`
}

// Commands returns the sub commands.
func (*Notes) Commands() []any {
	return []any{new(NotesAdd), new(NotesList), new(NotesDone)}
}

// NotesAdd adds a note.
//
// Description:
//
//	add a note
//
// Aliases:
//
//	new
type NotesAdd struct {
	// a tag of the note
	Tag []string `ox:",short:t"`
	// the priority, from 1 to 5
	Priority int `ox:",short:p,default:3"`
	// the text of the note
	Text []string `ox:",arg"`
}

// Exec runs the command.
func (cmd *NotesAdd) Exec() {
	fmt.Printf("add %q, tags %v, priority %d\n", strings.Join(cmd.Text, " "), cmd.Tag, cmd.Priority)
}

// NotesList lists the notes.
//
// Description:
//
//	list the notes
//
// Aliases:
//
//	ls
type NotesList struct {
	// list the done notes too
	All bool `ox:",short:a"`
	// the most notes to list
	Limit int `ox:",short:n,default:10"`
}

// Exec runs the command.
func (cmd *NotesList) Exec() {
	fmt.Printf("list %d notes, all %t\n", cmd.Limit, cmd.All)
}

// NotesDone marks a note done.
//
// Description:
//
//	mark a note done
type NotesDone struct {
	// the note
	ID string `ox:",arg"`
}

// Exec runs the command.
func (cmd *NotesDone) Exec() {
	fmt.Printf("done %s\n", cmd.ID)
}

func main() {
	ox.AppFrom(new(Notes), ox.Usage("notes", "keep short notes"))
}
