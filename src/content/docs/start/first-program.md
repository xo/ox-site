---
title: Write your first program with ox
description: A complete Go program with two flags, its help, and the errors that ox writes for a wrong command line.
sidebar:
  order: 2
  label: Your first program
---

This program says hello. It has two flags: `--name`, a string, and
`--times`, a number. The program below is complete, and the output after it
is what it prints:

::program{name="greet"}

## What each part does

1. `ox.Run` builds the command from its options, reads `os.Args`, and runs
   the command. On an error, it writes the error and exits with status 1.
2. `ox.Usage("greet", "say hello")` names the command and says what it does.
3. `ox.Defaults()` adds `--help`, `--version`, and a hidden flag for the
   completion script of each shell. In a program with sub commands, it adds
   the commands `help`, `version` and `completion` in place of the flags of
   the version and the completion.
4. `ox.Flags()` starts a set of flags. Each method adds a flag of a type, such
   as `String` and `Int`. `ox.Short("n")` gives a flag a short name, and
   `ox.Default` gives it a default.
5. `ox.ValidArgs(0, 0)` allows no positional argument. So `greet extra` is an
   error.
6. `ox.Exec(run)` sets the func that runs the command. The func can take a
   `context.Context`, the positional arguments, or both, and can return an
   error.
7. `otx.String(ctx, "name")` reads the value of a flag from the context, as
   its Go type.

## What ox checks for you

The last runs above are errors. ox writes each one and exits with status 1:

- `--nmae` is a flag that the program does not have.
- `-t many` is not a number, so the flag `--times` does not take it.
- `extra` is a positional argument, and the command takes none.

The program has no code for these errors.

## Next

- [Commands and sub commands](/concepts/commands/) builds a program with
  more than one command.
- [Flags and types](/concepts/flags/) lists the types that a flag can have.
- [The output of ox](/start/output/) shows the help, the errors and the
  completion of bigger programs.
