---
title: "ox: command-line flags, commands and config for Go"
description: ox is a Go package that parses the command line of Go and TinyGo programs, and writes their help, shell completion and man pages. An alternative to cobra, viper, urfave/cli and kong, with no dependencies.
tableOfContents: false
prev: false
next:
  link: /start/install/
  label: Install
hero:
  title: ox
  tagline: Command-line flags, commands and config for Go. ox parses the command line of a Go program, and writes its help, its shell completion and its man page. Its root module has no dependencies, and it builds with TinyGo.
  image:
    html: '<figure class="ox-logo" role="img" aria-label="The logo of ox, the head of an ox"><img src="/favicon.svg" alt="" width="181" height="192"></figure>'
  actions:
    - text: Install
      link: /start/install/
      variant: secondary
    - text: Write your first program
      link: /start/first-program/
      icon: right-arrow
      variant: primary
    - text: Move from cobra
      link: /migrate/cobra/
      variant: minimal
---

ox is a Go package, `github.com/xo/ox`. A program describes its commands
and flags in one call, and ox reads the command line, converts each value to
its Go type, and runs the command. The same description gives the help, the
version, the completion of bash, zsh, fish and PowerShell, and the man page.

```go title="main.go"
ox.Run(
	ox.Usage("greet", "say hello"),
	ox.Defaults(),
	ox.Flags().
		String("name", "the name to greet", ox.Short("n"), ox.Default("world")).
		Int("times", "the number of greetings", ox.Short("t"), ox.Default(1)),
	ox.Exec(run),
)
```

That is the whole command line of the program. This is its help, as ox
writes it:

::run{name="greet" line="1"}

## What ox does

- Commands and sub commands, with aliases, help for each one, and "did you
  mean" for the name of a command or a long flag with a typo.
- Flags of more than 40 types: strings, numbers, durations, sizes such as
  `10MiB`, rates such as `1MB/s`, URLs, IP addresses, times, slices, maps and
  counts. A flag of a type that reads its own text, such as `slog.Level`,
  needs no extra code.
- A value from the command line, the environment, a config file of JSON,
  YAML, TOML, HCL or INI, or a default. A default can hold variables, such as
  `$HOME/.${APPNAME|lower}rc`.
- Three styles: build the flags with calls, read them from a struct, or build
  the whole program from a struct and its doc comments.
- Help, version, shell completion, man pages and Markdown docs, from the same
  description.
- The command lines of bash and of GNU `getopt_long`, for programs that must
  read them exactly, such as a shell or the GNU tools.

## Start here

1. [Install](/start/install/) ox.
2. [Write your first program](/start/first-program/), and see what it prints.
3. [See the output of ox](/start/output/): help, errors, completion and man
   pages from real programs.

If you have a program with cobra, viper, urfave/cli, kong or the package
`flag`, read [Move to ox](/migrate/). Each guide shows the same program with
both packages, and the tests of this site check that both print the same.

## For coding agents

Each page is also Markdown, at its address with `.md`, and
[/llms.txt](/llms.txt) lists them. Each program on this site is tested with
the release of ox that the site covers. See
[For coding agents](/project/agents/).
