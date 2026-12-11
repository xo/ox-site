---
title: Flags and their types
description: The types of the flags of ox, such as durations, sizes, rates, URLs, slices, maps and counts, and how a Go program reads their values.
sidebar:
  order: 2
  label: Flags and types
---

Each flag of ox has a type. ox converts the text of the command line to that
type, and the program reads the value as its Go type. A value that does not
convert is an error, and the program does not run.

::program{name="types"}

## The types

`ox.Flags()` has a method for each type. These are the ones that programs use
most:

| Method | Go type | A value on the command line |
| --- | --- | --- |
| `String` | `string` | `--name ox` |
| `Int`, `Int64`, `Uint` and the other sizes | `int`, `int64`, `uint` and the others | `--port 8080` |
| `Float64` | `float64` | `--ratio 0.5` |
| `Bool` | `bool` | `--all`, or `--all=false` |
| `Duration` | `time.Duration` | `--timeout 1m30s` |
| `Size` | `ox.Size` | `--max-size 10MiB` |
| `Rate` | `ox.Rate` | `--limit 1MB/s` |
| `URL` | `*url.URL` | `--url https://example.com` |
| `Addr`, `AddrPort`, `CIDR` | `*netip.Addr`, `*netip.AddrPort`, `*netip.Prefix` | `--listen 127.0.0.1:80` |
| `Date`, `DateTime`, `Timestamp` | `ox.FormattedTime`, or `time.Time` with `otx.TimeTime` | `--since 2026-12-01` |
| `Slice` | `[]string`, or `[]T` with `ox.Elem` | `-t a -t b`, or `--tag=a,b` |
| `Map` | `map[string]string`, or another map | `-H Accept=text/plain` |
| `Count` | `int` | `-ddd` |
| `File`, `Dir`, `Path` | `string`, with `otx.Path` | `--config app.yaml` |

The [API reference](https://pkg.go.dev/github.com/xo/ox#FlagSet) lists each
method. A field of a struct can also have a type that reads its own text,
such as `slog.Level` or another type with an `UnmarshalText` method, with no
more code (see [the three styles](/concepts/styles/)).

## Read a value

The exec func reads a value from its `context.Context` with the package
`otx`:

- `otx.String(ctx, "name")`, `otx.Int`, `otx.Bool`, `otx.Duration`,
  `otx.URL`, `otx.Count` and a function for each other type return the value
  of a flag of that type.
- `otx.Slice[string](ctx, "tag")` and `otx.Map[string, string](ctx, "header")`
  return a slice and a map.
- `otx.Get[T](ctx, "name")` returns the value of any type, such as
  `otx.Get[ox.Size](ctx, "max-size")`.

A program that prefers variables binds each flag to one with
`ox.Bind(&v)`, and then reads `v`.

## The options of a flag

Each method takes options after the usage:

- `ox.Short("n")` gives the flag a short name, such as `-n`.
- `ox.Default(v)` gives it a default. A default can hold variables, such as
  `$HOME/www`. See [Where a value comes from](/concepts/sources/).
- `ox.Required()` makes the flag required.
- `ox.Valid("json", "yaml")` allows only the values that it names.
- `ox.Spec("NUM")` names the value in help, such as `--lines NUM`.
- `ox.Hidden(true)` keeps the flag out of help and completion.
- `ox.EnvVar("API_TOKEN")` reads the flag from an environment variable.

## Next

- [The three styles of ox](/concepts/styles/)
- [Where a value comes from](/concepts/sources/)
