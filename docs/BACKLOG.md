# ox-site backlog

This file records the planned work for the site. Each item names the files
it touches and where it came from, so that the work can start without
finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three
rules govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status
in that heading, as in `## W1. Title: Done`, with a line that says what
happened.

## W1. Publish the site at ox.xoxo.sh: Done

Done on 2026-12-11. GitHub Pages serves the site from the workflow
`.github/workflows/site.yml`, with the custom domain `ox.xoxo.sh`, and the
variable `PAGES_ENABLED` is `true`. "Enforce HTTPS" is on, so `http` goes to
`https`. The DNS name is a CNAME to `xo.github.io`. See
[DEPLOY.md](DEPLOY.md). W6 holds the steps that remain outside this
repository.

## W2. A service to sign editors in with GitHub

From chromedp-site. Sveltia CMS signs an editor in with a token. "Sign In
with GitHub" needs an OAuth service, such as Sveltia CMS Authenticator on
Cloudflare Workers. Its address goes in `CMS_AUTH_URL`. Files:
`docs/DEPLOY.md`.

## W3. Faults of ox that the transcripts show

From the transcripts of the site on 2026-12-11, with ox v0.9.1. Each one is
a change to `xo/ox`, not to this site. A maintainer of ox decides each one.
When a release of ox has the fix, update `go.mod` and `migrate/go.mod`, write
the transcripts again, and read the change on each page.

1. An unknown flag gets no "did you mean". An unknown command gets one. See
   `--nmae ox` in `examples/greet/output.txt`.
2. `ox.ValidArgs(1, 1)` writes "takes 1-1 args". It can write "takes 1 arg".
   See `done` in `examples/notes/output.txt`.
3. The error of a flag of type int holds the text of `strconv`, such as
   `strconv.ParseInt: parsing "many": invalid syntax`. See `-t many` in
   `examples/greet/output.txt`.
4. The column of the flags in the help of `completion bash` and the other
   shells is wider than its flags need.
5. A slice flag shows `string` in the help, and nothing says that it
   repeats, such as `-t, --tag string`. See `add --help` in
   `examples/notes/output.txt`.

## W4. A browser test of the pages

From chromedp-site W4. A test that builds the site, serves `dist/`, and
opens each page in a browser. It checks that each page loads nothing from
another host, logs no error, and that the copy button copies the code.
Files: `test/`, a module of its own, and `.github/workflows/site.yml`.

## W5. More migration guides

From the request of 2026-12-11, which named "Cobra/Viper/...". Candidates,
each with a program in `migrate/` and a page:

1. `alexflint/go-arg`.
2. `jessevdk/go-flags`.
3. `peterbourgon/ff`, for flags from the environment and config files.
4. `knadh/koanf` beside cobra, as a second guide for config files.

## W6. Make the site easy to find, outside this repository

From W1 and D10. A maintainer does the steps of "Outside this repository" in
[DISCOVERY.md](DISCOVERY.md): Search Console and Bing, and awesome-go. The
repositories `xo/ox` and `xo/ox-site` have their website, description and
topics since 2026-12-11. The README and the doc comment of ox link to the
site since 2026-12-11.
