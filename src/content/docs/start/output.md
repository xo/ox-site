---
title: The output of ox, from real programs
description: The help, errors, shell completion, man pages, Markdown docs and GNU getopt messages that ox writes, from programs that the tests of this site run.
sidebar:
  order: 3
  label: The output of ox
---

ox writes the text that a person reads: help, errors, completion and docs.
Each block on this page is the real output of a program of this site, from
the release of ox in its `go.mod`. The tests of the site run each program
again on each change, and fail when the output changes.

## Help

ox writes the help from the flags and the commands of the program. It lines
up the columns, names the type of each flag, and shows each default. A
default with a variable shows its value, so `$HOME/.notes` shows the home
folder of the person who runs it.

::run{name="notes" line="1"}

Each sub command has its own help, with its aliases:

::run{name="notes" line="2"}

Help names the type of each flag. A size, a rate, a duration and a map each
have their own type. A required flag says so, and so does a flag that is
repeatable, such as a slice or a map:

::run{name="types" line="1"}

## Values of each type

A flag converts its value to a Go type, so the program gets a
`time.Duration`, an `ox.Size` or a `*url.URL`, and not a string. A count flag
counts each `-d`:

::run{name="types" line="2"}

## Errors

ox checks the command line before the program runs. A wrong command name
gets "did you mean":

::run{name="notes" line="6"}

So does a wrong name of a long flag:

::run{name="greet" line="4"}

A wrong value names the flag and the value:

::run{name="types" line="4"}

A flag with allowed values names them:

::run{name="serve" line="6"}

A required flag that is not given is an error:

::run{name="types" line="3"}

## Shell completion

A program with sub commands gets the command `completion`, which writes the
script of bash, zsh, fish or PowerShell. The scripts are the scripts of
cobra, so a person who uses a program of cobra knows how to install them.

::run{name="notes" line="8"}

::run{name="notes" line="12"}

The script calls the hidden command `__complete` of the program, which
completes the names of commands and flags, with their help:

::run{name="notes" line="11"}

## Man pages and Markdown

The package `metadoc` adds the hidden command `__docs`, which writes a man
page or Markdown docs from the same description. See
[Write man pages and Markdown docs](/guides/docs/).

::run{name="docs" line="2"}

::run{name="docs" line="3"}

## The messages of GNU getopt

A program that must read its command line as the GNU tools do gets their
messages too. See [Read a command line as GNU programs do](/guides/gnu/).

::run{name="head" line="4"}

::run{name="head" line="5"}

::run{name="head" line="6"}
