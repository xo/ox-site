---
title: Move from urfave/cli to ox
description: Move a Go program from urfave/cli v3 to ox. A table of each urfave/cli name and its ox option, and a tested program with both.
sidebar:
  order: 4
  label: From urfave/cli
---

This guide moves a program from urfave/cli v3 to ox. The program is `notes`,
the same program as in [Move from cobra](/migrate/cobra/).

## The program, with urfave/cli and with ox

::compare{app="notes" from="urfave"}

The program of urfave/cli checks the count of positional arguments in each
action, because urfave/cli has no option for it. ox checks the count with
`ox.ValidArgs`, before the exec func runs.

## Each urfave/cli name and its ox option

| urfave/cli | ox |
| --- | --- |
| `&cli.Command{Name: "notes", Usage: "..."}` | `ox.Usage("notes", "...")` |
| `Commands: []*cli.Command{...}` | `ox.Sub(...)` for each one |
| `Aliases: []string{"new"}` on a command | `ox.Aliases("new")` |
| `Action: func(ctx context.Context, cmd *cli.Command) error` | `ox.Exec(func(ctx context.Context, args []string) error)` |
| `&cli.StringFlag{Name: "file", Aliases: []string{"f"}, Value: "x"}` | `Flags().String("file", "usage", ox.Short("f"), ox.Default("x"))` |
| `&cli.StringSliceFlag{...}`, `&cli.StringMapFlag{...}` | `Flags().Slice(...)`, `Flags().Map(...)` |
| `cmd.String("file")`, `cmd.Int("limit")` | `otx.String(ctx, "file")`, `otx.Int(ctx, "limit")` |
| `cmd.Args().Slice()`, and a check of `cmd.NArg()` | the `args` of the exec func, and `ox.ValidArgs` |
| `Sources: cli.EnvVars("APP_TOKEN")` | `ox.EnvVar("APP_TOKEN")`, or `ox.EnvPrefix` for each flag |
| `Before`, `After` | `ox.Before(f)`, `ox.After(f)` |
| `Required: true` | `ox.Required()` |
| `Hidden: true` | `ox.Hidden(true)` |
| `Version: "1.2.3"` | `ox.VersionString("1.2.3")`, or the version of the build info |

## What the same command lines print

These print the same with urfave/cli and with ox:

::run{app="notes" pkg="ox" line="4"}

::run{app="notes" pkg="ox" line="6"}

The help of urfave/cli has its own layout. The help of ox has the layout of
cobra:

::run{app="notes" pkg="urfave" line="1"}

::run{app="notes" pkg="ox" line="1"}

urfave/cli reads a wrong command name as a help topic. ox suggests the
command:

::run{app="notes" pkg="urfave" line="9"}

::run{app="notes" pkg="ox" line="9"}
