# D2. The site is static, and its pages are in this repository

Status: Decided.

The maintainer decided on 2026-12-11 that the site follows chromedp-site (D1),
which decided this. The site is a folder of plain files, `dist/`, that any
static host serves. Its pages are Markdown files in `src/content/docs/`, and
its programs are Go programs in `examples/` and `migrate/`. A change to a
page is a commit to this repository.

Sveltia CMS at `/admin/` edits the pages in the browser. A save is a commit to
`main`.
