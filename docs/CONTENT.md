# Content

Every page of the site is a Markdown file in `src/content/docs/`. The folder
of a page is its group in the sidebar, and its file name is its address:
`src/content/docs/migrate/cobra.md` is `https://ox.xoxo.sh/migrate/cobra/`.

## The groups

| Folder                      | Group of the sidebar | Editor collection                 |
| --------------------------- | -------------------- | --------------------------------- |
| `src/content/docs/index.md` | the home page        | `cms/collections/00-home.yml`     |
| `start/`                    | Get started          | `cms/collections/10-start.yml`    |
| `concepts/`                 | Concepts             | `cms/collections/20-concepts.yml` |
| `guides/`                   | Guides               | `cms/collections/30-guides.yml`   |
| `migrate/`                  | Move to ox           | `cms/collections/40-migrate.yml`  |
| `project/`                  | Project              | `cms/collections/90-project.yml`  |

To add a group, add four things in one change: the folder, a group in the
`sidebar` of `astro.config.mjs`, a file in `cms/collections/`, and the group
in `groups` of `src/lib/twins.ts`, which orders `llms.txt`.

## The frontmatter

```md
---
title: Move from cobra and pflag to ox
description: Move a Go program from spf13/cobra and spf13/pflag to ox.
sidebar:
  order: 2
  label: From cobra and pflag
---
```

`title` is required. It names the task that a reader searches for, and it
names ox with what it is, such as "Go" or "command line" (D10). `description`
is the text that search engines, link previews and `llms.txt` show.
`sidebar.order` sets the place of the page in its group, from 1.
`sidebar.label` is a short name for the sidebar, when the title is long. Quote
a title that holds a colon.

## Write a page

- Follow the `simple-english` skill. One task or one topic for each page.
- Start with what the reader gets, then the steps.
- A program comes from `examples/` or `migrate/`, never from a copy in the
  page (D5).
- Show a command in a code block with its language, such as `sh` or `go`.
  Leave out the `$` prompt, so that the copy button copies a command that
  runs.
- Name only identifiers that the release of ox in `go.mod` has. Check a name
  with `go doc github.com/xo/ox <Name>`. A short snippet of Go in a page is
  not compiled, so compile it in a scratch file first.
- Make no claim of ease that a reader cannot check. Show the code and the
  count of lines (D12).
- Link to another page by its address, such as `/concepts/flags/`. The build
  stops on a link to a page or a heading that does not exist.

## Directives

A page holds Markdown, Starlight's asides, and these directives, each on a
line of its own and never inside a list (D4):

| Directive                                      | What it shows                                                                                                                   |
| ---------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| `::program{name="greet"}`                      | `main.go` of `examples/greet/`, its config files, and the transcript of each run                                                |
| `::run{name="greet" line="2"}`                 | the run of line 2 of `examples/greet/runs.txt`                                                                                  |
| `::run{app="notes" pkg="cobra" line="1"}`      | a run of `migrate/notes/runs.txt`, with the program of cobra                                                                    |
| `::compare{app="notes" from="cobra"}`          | `main.go` of `migrate/notes/cobra/` and of `migrate/notes/ox/`, with their lines of code. `to="oxapp"` picks another ox program |
| `::counts`                                     | the table of the lines of code of each guide (D12)                                                                              |
| `:::note`, `:::tip`, `:::caution`, `:::danger` | Starlight's asides, ended by `:::`                                                                                              |

The build stops on a directive that is wrong, such as a program or a line
that does not exist. The editor has a form for each directive, under its
Insert menu.

## Add a program

1. Make `examples/<name>/main.go`.
2. Write `examples/<name>/runs.txt`, one command line on each line. The first
   word is the name of the program. A line can start with variables, such as
   `APP_PORT=80 serve`, and end with `| head -8`.
3. Run `go test ./examples -update`, and read `output.txt`.
4. Show it on a page with `::program` or `::run`.
   `TestEveryProgramIsOnAPage` fails on a program that no page shows.

## Add a migration guide

1. Make `migrate/<app>/<pkg>/main.go` for the package, and
   `migrate/<app>/ox/main.go`, if the app is new.
2. Write `migrate/<app>/runs.txt`. Put `~ ` before a command line whose
   output can differ by package, such as `--help`. Every other line must
   print the same with each package (D7).
3. Run `go -C migrate test ./... -update`, and read each `output-<pkg>.txt`.
4. Add the package to `packages` and `guides` of `src/lib/directives.mjs`.
5. Write `src/content/docs/migrate/<pkg>.md` with `::compare`, a table of
   each name of the package and its ox option, the runs that differ, and
   what ox does not do.

## The logo

`src/assets/logo.svg` and `public/favicon.svg` are copies of `docs/ox.svg`
of `xo/ox`. When that file changes, copy it to both again.
`scripts/og-image.mjs` puts the logo on the image of a link preview.

## The twins

Each page has a Markdown twin at its address with `.md`, and `/llms.txt`
lists them (D9). The twin replaces each directive with Markdown, so write the
text around a directive so that it reads well as plain Markdown.
