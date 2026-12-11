---
title: Install ox
description: Add the Go package github.com/xo/ox to a Go module, and the modules that read YAML, TOML and HCL config files.
sidebar:
  order: 1
  label: Install
---

ox is a Go package. Add it to the module of your program:

```sh
go get github.com/xo/ox@latest
```

ox builds with the newest Go release and the two releases before it. Today
these are Go 1.25, 1.26 and 1.27. It also builds with TinyGo 0.44.0 and
0.45.0. See [Build with TinyGo](/guides/tinygo/).

## The modules of ox

The root module, `github.com/xo/ox`, requires no other module. It holds what
most programs need, and the formats that need only the standard library:

| Package | What it holds |
| --- | --- |
| `github.com/xo/ox` | commands, flags, help, version, completion, and config files of JSON |
| `github.com/xo/ox/otx` | the functions that read a value from a `context.Context`, such as `otx.String` |
| `github.com/xo/ox/ini` | config files of INI |
| `github.com/xo/ox/metadoc` | man pages and Markdown docs |

A format that needs another module is a module of its own. Add the one that
your program reads, and import it with a blank import:

| Module | Format | Import |
| --- | --- | --- |
| `github.com/xo/ox/yaml` | YAML | `_ "github.com/xo/ox/yaml"` |
| `github.com/xo/ox/toml` | TOML | `_ "github.com/xo/ox/toml"` |
| `github.com/xo/ox/hcl` | HCL | `_ "github.com/xo/ox/hcl"` |

```sh
go get github.com/xo/ox/yaml@latest
```

A program that does not import a package does not link it. So `metadoc` and
`ini` add nothing to a program that does not use them.

## The version of ox

ox is before version 1. A release can rename or remove an exported name, and
its release notes say which. Pin the release in `go.mod`, as `go get` does,
and read the [releases](https://github.com/xo/ox/releases) before you move to
a new one.

Next, [write your first program](/start/first-program/).
