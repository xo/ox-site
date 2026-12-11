---
title: For coding agents
description: The Markdown of each page, llms.txt and llms-full.txt, and the rules that help a coding agent write a correct program with ox.
sidebar:
  order: 2
---

The site gives every page as Markdown, for coding agents and other programs
that read it.

| Address | What it holds |
| --- | --- |
| [/llms.txt](/llms.txt) | a list of every page, with a link to its Markdown |
| [/llms-full.txt](/llms-full.txt) | every page as Markdown, in one file |
| the address of a page with `.md`, such as [/start/install.md](/start/install.md) | the Markdown of that page |

Each page links to its Markdown in its head, with
`<link rel="alternate" type="text/markdown">`. The Markdown of a page names
the release of ox that it covers.

## The programs are tested

Each program on this site is a folder of
[examples](https://github.com/xo/ox-site/tree/main/examples) or
[migrate](https://github.com/xo/ox-site/tree/main/migrate) in the repository
of the site. A test builds it with the release of ox in the
[go.mod](https://github.com/xo/ox-site/blob/main/go.mod) of the site, runs
each command line, and compares the output with the output on the page. So
the code and the output on a page are correct for that release.

The repository of ox has more examples, each one a test:
[docs/EXAMPLES.md](https://github.com/xo/ox/blob/main/docs/EXAMPLES.md),
sorted by task. The API reference is on
[pkg.go.dev](https://pkg.go.dev/github.com/xo/ox).

## Rules that help

- Import `github.com/xo/ox` and `github.com/xo/ox/otx`. A config format other
  than JSON needs its module and a blank import, such as
  `_ "github.com/xo/ox/yaml"`.
- Use `ox.Run` in `main`, and `ox.RunError` with `ox.Args(...)` in a test.
- Add `ox.Defaults()` for help, a version and completion. `ox.AppFrom` adds
  it for you.
- Read a value with `otx.String(ctx, "name")` and the other functions of
  `otx`, or `otx.Get[T]`. The name is the long name of the flag.
- Set the count of positional arguments with `ox.ValidArgs(min, max)`, and
  `-1` for no maximum.
- `ox.Defaults()` gives `-v` to `--version` and `-h` to `--help`. Pick other
  short names for your flags.
- ox is before version 1. Check a name with `go doc github.com/xo/ox NAME`
  before you use it.
