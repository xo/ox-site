<div align="center">
  <img src="src/assets/logo.svg" alt="ox logo" height="120">
</div>

<div align="center">
  <a href="https://ox.xoxo.sh" title="ox.xoxo.sh">ox.xoxo.sh</a> |
  <a href="#run-it" title="Run it">Run it</a> |
  <a href="#for-agents" title="For agents">For agents</a> |
  <a href="#contributing" title="Contributing">Contributing</a> |
  <a href="#license" title="License">License</a>
</div>

<br/>

The site of [ox](https://github.com/xo/ox), a Go package that parses the
command line of Go and TinyGo programs, at [ox.xoxo.sh](https://ox.xoxo.sh).
It shows ox with programs that a test runs: each program is in `examples/`
or `migrate/`, and each page shows its code and the output that it prints.
The section "Move to ox" shows one program with cobra, viper, urfave/cli,
kong or the package `flag`, and the same program with ox.

[![Site Build][site-ci-status]][site-ci]
[![Discord Discussion][discord-status]][discord]

The site is static. Astro and Starlight build it, its pages are Markdown
files in `src/content/docs/`, and Sveltia CMS at `/admin/` edits them.

## Run it

You need Node.js 22.23.4 or later, pnpm 12.26.0, and Go 1.27.1 or later.

```sh
pnpm install
pnpm run dev
```

Run a program with `go run ./examples/greet --help`.

## For agents

The site gives every page as Markdown for coding agents: `/llms.txt`,
`/llms-full.txt`, and the address of a page with `.md`. An agent that works on
this repository reads [AGENTS.md](AGENTS.md) first.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Report a fault of ox in the
[issues of ox](https://github.com/xo/ox/issues).

## License

MIT. See [LICENSE](LICENSE).

[site-ci]: https://github.com/xo/ox-site/actions/workflows/site.yml "Site Build"
[site-ci-status]: https://github.com/xo/ox-site/actions/workflows/site.yml/badge.svg "Site Build"
[discord]: https://discord.gg/WDWAgXwJqN "Discord Discussion"
[discord-status]: https://img.shields.io/discord/829150509658013727.svg?label=Discord&logo=Discord&colorB=7289da&style=flat-square "Discord Discussion"
