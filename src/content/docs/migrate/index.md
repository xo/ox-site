---
title: Move a Go program to ox from cobra, viper, urfave/cli, kong or flag
description: Why and how to move a Go command-line program to ox from spf13/cobra, spf13/viper, spf13/pflag, urfave/cli, alecthomas/kong or the package flag, with tested programs side by side.
sidebar:
  order: 1
  label: Overview
---

Each guide in this group takes one program and writes it twice: once with
the package that you use now, and once with ox. The tests of this site build
both programs, run them with the same command lines, and fail if they print
different results. So the ox program on each page does what the other one
does, not more and not less.

## What changes

- One call describes the program. With cobra, a program makes a
  `cobra.Command` for each command, adds its flags to a flag set, binds each
  flag to viper, and reads each value back with a getter that returns an
  error. With ox, `ox.Run` takes the commands and flags as options, and the
  exec func reads typed values from its context.
- Config files and the environment are part of the flag. A flag of ox reads
  its environment variable and its key in a config file, and its default can
  hold `$HOME` or `$APPCONFIG`. A program needs no second package for config,
  such as viper.
- The types are richer. A flag can be a duration, a size such as `10MiB`, a
  rate such as `1MB/s`, a URL, an IP address, a time, a slice, a map or a
  count. ox checks the value before the program runs.
- The root module of ox requires no other module. A format that needs one,
  such as YAML, is a module of its own that a program adds only when it reads
  that format.
- The output stays close. ox writes help in the layout of cobra, and its
  completion scripts are the scripts of cobra. A person who uses your program
  sees little change.

## The programs, in lines of code

A line of code is a line that is not blank and not a comment. The counts come
from the programs of the guides:

::counts

The package `flag` is the one case where ox takes more lines. The program of
`flag` has no short and long names for one flag, writes a plainer help, and
reads only the types of `flag`. See [Move from flag](/migrate/flag/).

## What ox does not do

These guides also say what ox does not do. In short:

- ox does not watch a config file for changes, as `viper.WatchConfig` does.
- ox reads no remote config store, such as etcd or Consul.
- ox is before version 1, so a release can rename an exported name. cobra,
  viper and kong are past version 1.

## The guides

- [Move from cobra](/migrate/cobra/), with pflag.
- [Move from viper](/migrate/viper/), for config files and the environment.
- [Move from urfave/cli](/migrate/urfave-cli/).
- [Move from kong](/migrate/kong/), which builds a program from structs.
- [Move from flag](/migrate/flag/), the package of the standard library.
