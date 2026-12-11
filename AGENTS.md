# Rules for agents working on ox-site

This repository is the site of ox, the Go package `github.com/xo/ox`, at
`https://ox.xoxo.sh`. It is a static site built with Astro and Starlight.
Its pages are Markdown files in this repository, and people edit them on the
site with Sveltia CMS. Its programs are Go programs in `examples/` and
`migrate/`, and a test runs each one and keeps its output. This file holds
the rules that an agent can break without noticing. The reasons are in the
documents listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                                 | Document                                             |
| -------------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page, or adding a program or a migration guide | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Building the site, and what its host must do                         | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| Making the site easy to find                                         | [docs/DISCOVERY.md](docs/DISCOVERY.md)               |
| The plan of the pages, and the questions open for the maintainers    | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                     | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                       | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills                  | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                                 | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit generated files. Change the source, then make the file again:
   - `public/admin/` is made by `scripts/prepare.mjs` from `cms/`.
   - `public/og.png` is made by `scripts/og-image.mjs` from
     `src/assets/og.svg` and the logo.
   - `src/data/generated/highlight.json` is made by each build from the Go
     code of the site (D11).
   - `output.txt` of a program of `examples/` is made by
     `go test ./examples -update`.
   - `output-<pkg>.txt` of `migrate/` is made by
     `go -C migrate test ./... -update`.
   - `migrate/notes/oxapp/oxdoc_gen.go` is made by `go generate`.

   Only the outputs and `oxdoc_gen.go` are committed.

2. A page is a `.md` file, never `.mdx`, so that the web editor can open it.
   Anything that is more than Markdown is a directive: `::program`, `::run`,
   `::compare` or `::counts`. A directive is in `src/lib/directives.mjs` and
   has an editor form in `cms/editor.js`. Add or change both in the same
   change. D4 says why.

3. A page never holds a copy of a program or of its output. The directives
   read the files of `examples/` and `migrate/`, and the Markdown twin of the
   page shows the same files (D5, D9).

4. Every program that the site shows builds with the ox of `go.mod`, and
   `migrate/go.mod` requires the same release. Check a name with
   `go doc github.com/xo/ox <Name>` before you write it in a page, and
   compile a snippet before you show it.

5. The output of a program is the same on every computer. A run has the
   home folder `/home/gopher` and 80 columns, and prints no time and no
   temporary path. Never write a real home folder into a program, a test or
   an output.

6. A migration guide shows two programs that print the same for each command
   line of `runs.txt`, unless the line starts with `~ `. It makes no claim of
   ease that a reader cannot check, and it says what ox does not do (D7,
   D12).

7. A field of a page is in two places: the schema in `src/content.config.ts`
   and the editor fields in `cms/fields/page.yml` or `cms/collections/`.
   Change both in the same change. A new folder of pages also needs a group
   in the sidebar in `astro.config.mjs`, a file in `cms/collections/`, and a
   group in `src/lib/twins.ts`.

8. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/precommit.sh` checks the built pages.
   The web editor at `/admin/` is the one exception. D6 says why.

9. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
   `docs/`. See D1.

10. Backlog identifiers are append only. Never reuse a `W` number and never
    renumber one. See the rules at the top of `docs/BACKLOG.md`.

11. The site uses pnpm only. Never run npm or npx in it, and never commit
    `package-lock.json`. Versions are exact (`saveExact` in
    `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. Name ox with what it is, such as "ox, a Go CLI library", where a
reader can meet the name alone (D10). Use the words of ox: a "flag" has a
long name and a short name, a "command" can have "sub commands", and an
"option" is a func such as `ox.Usage` that a program passes to a call.

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet` and `go test` on each Go module, the tests of
`src/lib/`, prettier, `astro check`, the build, and a check of the built
pages, and prints one verdict on its last line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./examples/...` and `./internal/...`, and never `./...`.
`migrate/` and `highlight/` are modules of their own. Run `go` commands for
them with `go -C migrate` and `go -C highlight`.

## Sibling repositories

| Repository               | What it holds                                                                                 |
| ------------------------ | --------------------------------------------------------------------------------------------- |
| `xo/ox`                  | the package that the site documents. `go.mod` pins its release. Its `docs/ox.svg` is the logo |
| `chromedp/chromedp-site` | the site that this one follows (D1)                                                           |
| `xo/transit`             | the Go grammar and the style `onedark` that color the Go code (D11)                           |

Do not change a sibling repository from here. If ox must change for a page,
add an item to `docs/BACKLOG.md` here and tell a maintainer.
