---
title: Read a command line as GNU programs do
description: ox.Getopt reads flags as GNU getopt_long does, with the old numeric options such as head -5 and the error messages of GNU getopt, for Go programs that replace the GNU tools.
sidebar:
  order: 3
  label: GNU command lines
---

Most programs want the command line of ox. A program that replaces a GNU
tool, such as `head` or `ls`, must read the command line as the tool does,
and write the same errors. `ox.Getopt()` reads flags as GNU `getopt_long`
does, and a few more options cover the old forms of the GNU tools.

::program{name="head"}

## The options

- `ox.Getopt()` reads flags as GNU `getopt_long` does. A flag can come after
  a positional argument, as in `head a.txt --lines=2`.
- `ox.Abbrev()` takes a prefix of a long flag, such as `--qu` for `--quiet`,
  when no other flag has that prefix.
- `ox.NumberWords(f)` rewrites a word that starts with `-` or `+` and a digit,
  such as the `-5` of `head -5`. The func gets the place of the word, so it
  can take the word only as the first word, as GNU `head` does.
- `ox.ShortOnly()` takes a flag only by its short name, as `ls -1` takes it.
- `ox.SoleArg()` takes a flag only when it is the only word of the command
  line, as GNU `true` takes `--help`.
- `FlagError.Getopt()` returns the message of GNU getopt for an error, such as
  `invalid option -- 'x'`. The program writes it after its own name.

The [examples of ox](https://github.com/xo/ox/blob/main/docs/EXAMPLES.md#read-a-command-line-as-gnu-getopt_long-does)
also show the command line of bash, with `+o` options, for a shell.
