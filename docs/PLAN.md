# Plan

This file is the plan of the pages of the site, and the questions that are
open for the maintainers. Each decision is a file of
[decisions/](decisions/README.md).

## The aim

The maintainer asked on 2026-12-11 for a site that shows ox. It is friendly
to a person and to a coding agent, it has clear examples of the API, it shows
the output that ox writes, and it has a clear section on moving to ox from
cobra, viper and the other packages.

## The pages

| Group       | Pages                                                                                        |
| ----------- | -------------------------------------------------------------------------------------------- |
| Get started | Install, Your first program, The output of ox                                                |
| Concepts    | Commands and sub commands, Flags and their types, The three styles, Where a value comes from |
| Guides      | Shell completion, Man pages and Markdown, GNU command lines, TinyGo                          |
| Move to ox  | Overview, From cobra and pflag, From viper, From urfave/cli, From kong, From flag            |
| Project     | About ox, For coding agents                                                                  |

The site does not copy the API reference. It links to pkg.go.dev, and to
`docs/EXAMPLES.md` of `xo/ox` for more examples.

## Open questions

1. Which decisions that are "Proposed" does a maintainer confirm? See the
   index of [decisions/](decisions/README.md).
2. The open questions of [DISCOVERY.md](DISCOVERY.md), such as the policy for
   the crawlers that train AI models.
3. Does the site show each release of ox, with a page that a tool writes
   from `go.mod`, as the release notes of `xo/usql-site` do? Now the site
   covers one release, named on each twin.
4. Does the accent color of the site follow the logo of ox? The accent is
   amber now, from the theme onedark, and the logo has orange and blue.
