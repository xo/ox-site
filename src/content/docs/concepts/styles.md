---
title: The three styles of ox
description: Build the command line of a Go program with calls, from a struct with ox.From, or as a whole program from structs and their doc comments with ox.AppFrom.
sidebar:
  order: 3
  label: Three styles
---

ox builds the same tree of commands and flags in three styles. A program can
use one, or mix them.

| Style | The program writes | Use it when |
| --- | --- | --- |
| Calls | `ox.Flags().String(...)`, `ox.Sub(...)` | you want each option in view, or the flags change at run time |
| A struct | `ox.From(&v)`, with a tag on each field | the values go into a struct anyway |
| A program from structs | `ox.AppFrom(&v)`, with doc comments | the whole program is a tree of structs, as with kong |

## Calls

[Your first program](/start/first-program/) and
[the program notes](/concepts/commands/) use calls. Each flag is a method of
`ox.Flags()`, and each sub command is an `ox.Sub`.

## A struct

`ox.From(&v)` adds a flag for each field of `v` that has an `ox` tag, and
sets the field from the command line. The tag holds the usage, then options
after commas:

::program{name="cp"}

The option `arg` makes a field a positional argument, and help lists it under
`Arguments`. The short name of `--verbose` is `-V` here, because
`ox.Defaults()` gives `-v` to `--version`. The
[examples of ox](https://github.com/xo/ox/blob/main/docs/EXAMPLES.md#write-struct-tags)
list each option of a tag, and how to escape a comma in a usage.

## A program from structs

`ox.AppFrom(&v)` runs a whole program from a struct. Each field is a flag, a
method `Exec` runs the command, and a method `Commands() []any` returns the
sub commands. `ox.AppFrom` adds `ox.Defaults()`, so the program has help, a
version and completion.

::program{name="paint"}

A field of a type that reads its own text, such as `slog.Level`, is a flag
with no more code, and help names its type in lower case.

The doc comment of a struct can give the help of the command, in sections
such as `Description:`, `Aliases:` and `Examples:`. Go keeps no doc comment in
a program, so the tool `oxdoc` writes them into the program from
`go generate`:

```go
//go:generate go run github.com/xo/ox/cmd/oxdoc
```

[Move from kong](/migrate/kong/) shows a program with sub commands in this
style.
