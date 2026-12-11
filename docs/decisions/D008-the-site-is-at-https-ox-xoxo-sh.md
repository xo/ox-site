# D8. The site is at https://ox.xoxo.sh

Status: Decided.

The maintainer decided on 2026-12-11 that the site is at `https://ox.xoxo.sh`,
and that another project sets up its host, its DNS name and its certificate.
That project made GitHub Pages for `xo/ox-site`, with the custom domain
`ox.xoxo.sh`, as for the other sites of `xo`. The workflow of this
repository publishes `dist/` to it, as the workflows of the other sites do.
`docs/DEPLOY.md` lists the steps that turn it on.

`SITE_URL` sets the address of a build, and its default is
`https://ox.xoxo.sh`.
