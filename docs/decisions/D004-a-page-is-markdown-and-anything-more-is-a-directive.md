# D4. A page is Markdown, and anything more is a directive

Status: Decided.

The maintainer decided on 2026-12-11 that the site follows chromedp-site (D1),
which decided this. A page is a `.md` file, never `.mdx`, so that the web
editor can open it. A page imports no component. Anything that is more than
Markdown is a leaf directive on a line of its own, such as
`::program{name="greet"}`.

Each directive is in `src/lib/directives.mjs`, which gives its HTML for the
site and its Markdown for the twin of the page (D9). Each directive has an
editor form in `cms/editor.js`. A change adds or changes both. The
directives are `::program`, `::run`, `::compare` and `::counts`, and
`docs/CONTENT.md` describes them.
