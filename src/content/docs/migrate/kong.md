---
title: Move from kong to ox
description: Move a Go program from alecthomas/kong to ox. Both build a program from structs. ox reads the help from doc comments, and needs no tag for the usage.
sidebar:
  order: 5
  label: From kong
---

kong builds a program from structs and their tags. `ox.AppFrom` does the same,
so the move keeps the shape of the program. The program is `notes`, the same
program as in [Move from cobra](/migrate/cobra/).

## The program, with kong and with ox.AppFrom

::compare{app="notes" from="kong" to="oxapp"}

The help of each command and flag of ox comes from its doc comment. Go keeps
no doc comment in a program, so the tool `oxdoc` writes them into the file
`oxdoc_gen.go`, from the line `//go:generate` of the program. Run it after a
change to a doc comment:

```sh
go generate ./...
```

## Each kong name and its ox option

| kong | ox |
| --- | --- |
| `kong.Parse(&cli, kong.Name("notes"), kong.Description("..."))`, then `ctx.Run()` | `ox.AppFrom(&cli)`, with a doc comment, or `ox.Usage("notes", "...")` |
| `cmd:""` on a field | a method `Commands() []any` that returns the sub commands |
| `aliases:"new"` | `Aliases:` in the doc comment of the struct |
| `help:"..."` | the doc comment of the field, or the first part of the tag `ox:"..."` |
| `short:"f"` | `ox:",short:f"` |
| `default:"3"` | `ox:",default:3"` |
| `default:"${home}/.notes"`, with `kong.Vars` | `ox:",default:$HOME/.notes"`. ox knows `$HOME`, `$APPNAME` and `$APPCONFIG` |
| `arg:""` | `ox:",arg"` |
| `env:"APP_TOKEN"` | `ox:",env:APP_TOKEN"` |
| `required:""` | `ox:",required"` |
| `hidden:""` | `ox:",hidden"` |
| `enum:"a,b"` | no tag option. Use `ox.Valid("a", "b")` on a flag of calls |
| a method `Run() error` | a method `Exec() error`, or with a context and the args |
| `kong.VersionFlag` | `ox.AppFrom` adds the version |

## What the same command lines print

These print the same with kong and with ox:

::run{app="notes" pkg="oxapp" line="3"}

::run{app="notes" pkg="oxapp" line="5"}

Each package names a missing positional argument:

::run{app="notes" pkg="kong" line="10"}

::run{app="notes" pkg="oxapp" line="10"}

kong exits with status 80 on an error of the command line. ox exits with
status 1.
