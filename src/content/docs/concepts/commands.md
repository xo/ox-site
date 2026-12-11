---
title: Commands and sub commands
description: Build a Go program with sub commands, aliases, positional arguments and flags that a sub command inherits, with ox.Sub.
sidebar:
  order: 1
---

A program of ox is a tree of commands. The root command is the program. Each
`ox.Sub` adds a sub command, with the same options as the root: a usage,
flags, aliases, a count of positional arguments, and a func to run.

::program{name="notes"}

## The parts of the tree

- `ox.Sub(...)` adds a sub command. A sub command can have its own sub
  commands, to any depth.
- `ox.Aliases("ls")` gives a command more names. Help lists them.
- `ox.ValidArgs(min, max)` sets the count of positional arguments. `-1` as
  the maximum allows any count, so `ox.ValidArgs(1, -1)` requires one or
  more.
- A flag of a command is a flag of each sub command below it. So
  `notes list -q` and `notes -q list` both set `--quiet`.
- The exec func of a command gets the positional arguments after its name.
  `notes add buy milk` gives `add` the arguments `buy` and `milk`.

With `ox.Defaults()`, a program with sub commands gets three more commands:
`help`, `version` and `completion`. `notes help add` writes the help of
`add`, as `notes add --help` does.

## Run code before and after a command

`ox.Before(f)` runs `f` before the exec func of the command and of each sub
command below it. `ox.After(f)` runs `f` after it, also when the exec func
returns an error. A program uses them to open and close a database, or to
set up logging from a flag. The funcs take the same forms as the func of
`ox.Exec`.

## The order of the help

Help lists the sub commands in the order of their names, and the flags in
the order that the program adds them. `ox.Sections` and `ox.Section` put
flags and commands under headings of their own. The
[examples of ox](https://github.com/xo/ox/blob/main/docs/EXAMPLES.md#build-commands-and-help)
show each option of help: sections, a banner, examples, a footer, hidden
flags and commands, and the width of the help.

## Next

- [Flags and types](/concepts/flags/)
- [The three styles of ox](/concepts/styles/), which build the same tree
  from a struct.
