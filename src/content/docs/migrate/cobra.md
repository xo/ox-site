---
title: Move from cobra and pflag to ox
description: Move a Go program from spf13/cobra and spf13/pflag to ox. A table of each cobra name and its ox option, and a tested program with both.
sidebar:
  order: 2
  label: From cobra and pflag
---

This guide moves a program from cobra, with its flags of pflag, to ox. The
program is `notes`, with three sub commands, aliases, a flag that each sub
command inherits, and a count of positional arguments for each command.

## The program, with cobra and with ox

::compare{app="notes" from="cobra"}

## Each cobra name and its ox option

| cobra and pflag | ox |
| --- | --- |
| `&cobra.Command{Use: "notes", Short: "..."}` | `ox.Usage("notes", "...")` |
| `root.AddCommand(add)` | `ox.Sub(...)`, with the options of `add` |
| `Aliases: []string{"new"}` | `ox.Aliases("new")` |
| `RunE: func(cmd *cobra.Command, args []string) error` | `ox.Exec(func(ctx context.Context, args []string) error)` |
| `cmd.Flags().StringP("file", "f", "x", "usage")` | `ox.Flags().String("file", "usage", ox.Short("f"), ox.Default("x"))` |
| `cmd.PersistentFlags()` | `ox.Flags()` of the parent command. A sub command inherits each flag of its parents |
| `cmd.Flags().GetInt("priority")`, and its error | `otx.Int(ctx, "priority")` |
| `StringSliceP`, `StringToStringP` | `Slice`, `Map` |
| `cobra.NoArgs`, `cobra.ExactArgs(1)`, `cobra.MinimumNArgs(1)` | `ox.ValidArgs(0, 0)`, `ox.ValidArgs(1, 1)`, `ox.ValidArgs(1, -1)` |
| `cmd.MarkFlagRequired("url")` | `ox.Required()` on the flag |
| `PersistentPreRunE`, `PersistentPostRunE` | `ox.Before(f)`, `ox.After(f)` |
| `Hidden: true`, `Deprecated: "..."` | `ox.Hidden(true)`, `ox.Deprecated(true)` |
| `Example: "..."` | `ox.Example("...")` |
| `Version: "1.2.3"` | `ox.VersionString("1.2.3")`, or the version of the build info |
| the command `completion`, which cobra adds | `ox.Defaults()` |
| `cobra/doc.GenManTree` | the package `metadoc` (see [man pages and Markdown](/guides/docs/)) |
| `SilenceUsage: true` | nothing. ox writes the error, and not the usage |

## What the same command lines print

The tests run both programs with each command line. These print the same with
cobra and with ox:

::run{app="notes" pkg="ox" line="3"}

::run{app="notes" pkg="ox" line="8"}

The help differs a little. cobra writes `[=true|false]` after a bool flag in
this release, and ox writes `(default: x)` where cobra writes `(default "x")`.

::run{app="notes" pkg="cobra" line="1"}

::run{app="notes" pkg="ox" line="1"}

Both suggest a command for a name with a typo:

::run{app="notes" pkg="ox" line="9"}

## Differences to know

- A program of ox with sub commands gets the command `version`, and not the
  flag `--version`. To keep `--version` too, add a flag with
  `ox.Special("hook:version")`. With no version set, ox takes the version
  from the build info, so `go install` of a tag prints that tag.
- ox writes `error: ...` and exits with status 1. cobra writes `Error: ...`.
  A script that reads the text of an error needs a change.
- The completion scripts of ox are the scripts of cobra, so a person installs
  them the same way. See [Shell completion](/guides/completion/).

The version, from a build with no version in its build info:

::run{app="notes" pkg="ox" line="12"}
