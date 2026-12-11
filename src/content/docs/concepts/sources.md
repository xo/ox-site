---
title: "Where a value comes from: flags, environment, config files and defaults"
description: How ox fills a flag from the command line, an environment variable, a YAML, TOML, HCL, INI or JSON config file, or a default with variables such as $HOME.
sidebar:
  order: 4
  label: Where a value comes from
---

A flag of ox gets its value from the first of these sources that has one:

1. the command line,
2. the environment,
3. the config files,
4. its default.

So one program reads all four, with no code to merge them. This program
serves a folder. It names its environment prefix and its config file, and
each run shows a value from a different source:

::program{name="serve"}

## The environment

`ox.EnvPrefix("SERVE")` fills the flag `--log-level` from the variable
`SERVE_LOG_LEVEL`. The name of the variable is the prefix, then the name of
the flag in upper case, with `_` in place of `-`.

- `ox.EnvVar("API_TOKEN")` names the variable of one flag, whatever the
  prefix.
- `ox.NoEnv()` keeps one flag out of the environment.

## Config files

`ox.ConfigFiles` names the config files, in order. A later file wins over an
earlier one, and a file that does not exist is skipped. The extension of a
file gives its format:

| Format | Package |
| --- | --- |
| JSON | `github.com/xo/ox`, built in |
| INI | `github.com/xo/ox/ini` |
| YAML | `github.com/xo/ox/yaml`, a module of its own |
| TOML | `github.com/xo/ox/toml`, a module of its own |
| HCL | `github.com/xo/ox/hcl`, a module of its own |

A program turns on a format with a blank import, such as
`_ "github.com/xo/ox/yaml"`. See [Install ox](/start/install/).

The key of a flag in a file is its name. `ox.Key("yaml", "server.port")`
reads a key inside a map instead. A YAML key that starts with `$` is a YAML
path, such as `$.store.book[0].author`.

`ox.ConfigFlag()` makes a flag name the config file, as `-c` does above. Its
file replaces the files of `ox.ConfigFiles`, and it must exist.

## Variables in a default

A default can hold variables. ox expands them when the program runs, and help
shows the result:

| Variable | Its value |
| --- | --- |
| `$HOME` | the home folder |
| `$APPNAME` | the name of the program |
| `$APPCONFIG` | the config folder of the program, such as `~/.config/serve` on Linux |
| `${env::NAME}` | the environment variable `NAME` |
| `${yaml::server.port}` | a key of a config file |

A filter after `|` changes a value, such as `${APPNAME|lower}`. A `\$` is a
`$` that starts no variable. The
[examples of ox](https://github.com/xo/ox/blob/main/docs/EXAMPLES.md#use-variables-in-a-default)
list each variable and filter.
