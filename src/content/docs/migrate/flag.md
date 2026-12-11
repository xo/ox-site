---
title: Move from the package flag to ox
description: Move a Go program from the standard package flag to ox, for short and long names, help in columns, typed values and sub commands.
sidebar:
  order: 6
  label: From flag
---

The package `flag` of the standard library is enough for a small program.
This guide is for the day the program needs more: a short and a long name for
one flag, sub commands, help that a person reads with ease, or a type that
`flag` does not read.

## The program, with flag and with ox

::compare{app="greet" from="flag"}

The program of `flag` is shorter. It also does less:

- `flag` has no short name of a flag. The program defines `-n` and `-name` as
  two flags, and help lists both.
- `flag` writes a plain help, and no version.
- `flag` reads `-nox` as a flag named `nox`, and not as `-n ox`.

## What the same command lines print

These print the same with both:

::run{app="greet" pkg="ox" line="2"}

::run{app="greet" pkg="ox" line="3"}

The help differs:

::run{app="greet" pkg="flag" line="1"}

::run{app="greet" pkg="ox" line="1"}

`-nox` is a short flag and its value with ox, as with most Unix programs.
`flag` reads it as an unknown flag:

::run{app="greet" pkg="flag" line="4"}

::run{app="greet" pkg="ox" line="4"}

## Each flag name and its ox option

| flag | ox |
| --- | --- |
| `flag.String("name", "world", "usage")` | `ox.Flags().String("name", "usage", ox.Default("world"))` |
| `flag.StringVar(&name, "n", ...)` as a short name | `ox.Short("n")` |
| `flag.Parse()`, then `*name` | `ox.Run(...)`, then `otx.String(ctx, "name")`, or `ox.Bind(&name)` |
| `flag.Args()`, `flag.NArg()` | the `args` of the exec func, and `ox.ValidArgs` |
| `flag.Func("tag", ...)` that appends | `Flags().Slice("tag", ...)` |
| `flag.Duration`, `flag.Int64`, `flag.TextVar` | `Duration`, `Int64`, or a struct field of the type |
| `flag.NewFlagSet` for each sub command | `ox.Sub(...)` |

## pflag

spf13/pflag gives `flag` short names in the style of GNU. ox reads the same
command lines as pflag: `-n ox`, `-nox`, `--name ox` and `--name=ox`. The
names of pflag map to ox as in [Move from cobra](/migrate/cobra/), where the
flags of cobra are flags of pflag.
