---
title: Write man pages and Markdown docs
description: The package metadoc of ox writes a man page or Markdown docs of a Go program from its commands and flags.
sidebar:
  order: 2
  label: Man pages and Markdown
---

The package `github.com/xo/ox/metadoc` writes the docs of a program from its
commands and flags: a man page, or Markdown. It uses only the standard
library, and a program that does not import it does not link it.

`metadoc.Command` adds the hidden command `__docs`. Then `__docs man` writes
the man page, and `__docs markdown` writes the Markdown:

::program{name="docs"}

## Options

- With `--dir DIR`, `__docs` writes one file for each command into the
  folder, such as `archive.1` and `archive-sub.1`.
- `metadoc.Date(date)` sets the date of the man page. A fixed date keeps the
  page the same on each build.
- A program that keeps the writer out of its binary calls `metadoc.Write`,
  `metadoc.WriteCommand` or `metadoc.WriteDir` from a test or from
  `go generate`.

The docs leave out each hidden command and flag, and the command `__docs`.
Each default shows as the program wrote it, such as `$HOME/.apprc`, so the
docs are the same on each computer.
