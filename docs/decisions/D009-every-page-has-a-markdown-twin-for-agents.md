# D9. Every page has a Markdown twin for agents

Status: Proposed.

The maintainer asked on 2026-12-11 for a site that is friendly to human and
agent readers. chromedp-site has this design, and an agent proposed it here.
No maintainer has confirmed it for this site.

Each page has a twin at its address with `.md`, such as `/start/install.md`.
The twin is the Markdown of the page, with each directive replaced by its
Markdown, so it holds the full program and its output. Its head names the
page, ox, its module and the release of ox that it covers, so that a reader
of one twin alone knows what it is about. `/llms.txt` lists the twins, and
`/llms-full.txt` holds them all in one file. Each page links to its twin with
`<link rel="alternate" type="text/markdown">`.

`src/lib/twins.ts` writes them, from the same files as the pages. A twin is
not in the sitemap, and its first lines name its page, so that a search
engine shows the page and not the twin. GitHub Pages cannot send a header
that names the page as canonical. docs/DEPLOY.md says what to do if a twin
shows in a search.
