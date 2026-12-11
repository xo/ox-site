# Deploy

The site is the folder `dist/` that `pnpm run build` makes. It is plain files,
and any static host serves it. GitHub Pages serves it at `https://ox.xoxo.sh`
(D8).

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

`pnpm run build` runs `scripts/prepare.mjs`, which makes `public/admin/`, the
image of a link preview `public/og.png`, and the colors of the Go code
(D11). Then it runs `astro build`. So the build needs Node.js 22.23.4 or
later, and Go 1.27.1 or later for the module `highlight/`. These variables
change it:

| Variable       | What it sets                                                                            | Default                                  |
| -------------- | --------------------------------------------------------------------------------------- | ---------------------------------------- |
| `SITE_URL`     | the address of the site, for the canonical links, the sitemap, the twins and `llms.txt` | `https://ox.xoxo.sh`                     |
| `CMS_AUTH_URL` | the service that signs an editor in to GitHub (W2)                                      | none, so an editor signs in with a token |

## GitHub Pages

`.github/workflows/site.yml` runs `scripts/precommit.sh` for every push and
pull request. On `main`, it then publishes `dist/` to GitHub Pages, when the
variable `PAGES_ENABLED` of the repository is `true`.

To turn it on, a maintainer does these steps in the settings of `xo/ox-site`:

1. Under Pages, set the source to "GitHub Actions". The source "Deploy from a
   branch" publishes the files of `main` as they are, and not the build.
2. Under Pages, keep the custom domain `ox.xoxo.sh`. `public/CNAME` holds the
   same name.
3. Point the DNS name `ox.xoxo.sh` at GitHub Pages, with a CNAME record to
   `xo.github.io`.
4. Under Secrets and variables, Actions, add the variable `PAGES_ENABLED` with
   the value `true`. Then run the workflow on `main`.
5. When the certificate is ready, turn on "Enforce HTTPS".

## What GitHub Pages does

GitHub Pages does these things with no setting:

1. It sends `http` to `https`, when "Enforce HTTPS" is on.
2. It sends an address without a slash at the end, such as
   `/start/install`, to the address with it.
3. It serves `404.html` with the status 404 for an address that has no file.
4. It serves each Markdown twin, a file that ends in `.md`, with
   `Content-Type: text/markdown; charset=utf-8`.
5. It serves `/llms.txt` and `/robots.txt` with
   `Content-Type: text/plain; charset=utf-8`.

GitHub Pages cannot send a header of the site's own. So it cannot send a
`Link` header that names the page of a twin as canonical, or
`X-Robots-Tag: noindex`, and each file has a cache of ten minutes. The twins
are not in the sitemap, and each twin names its page in its first lines
(D9). If a search engine shows a twin in place of its page, a host that can
send headers is the fix. For `/start/install.md`, the header is:

```text
Link: <https://ox.xoxo.sh/start/install/>; rel="canonical"
```

GitHub Pages keeps no access log that the project can read. So the tools of
the search engines are the measure of the site (docs/DISCOVERY.md).

## The editor

The editor is at `/admin/`. A save is a commit to `main`, which starts the
workflow, so the site shows the change a few minutes later.

An editor signs in with a GitHub token that can write to `xo/ox-site`: a
fine-grained token with "Contents: read and write" for that repository.
"Sign In with GitHub" needs the service of W2.
