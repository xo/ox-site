# Discovery

This file is the checklist that makes the site easy to find, for a person
who searches and for an AI tool that reads the web. D10 records what the
site itself does.

The maintainer asked an agent on 2026-12-11 to discuss this with the
flagship models. GPT-6 Astra and Gemini 3.1 Pro answered. DeepSeek V4 Pro and
Kimi K3 gave no answer. Each item below names who does it. An item that the
models disagreed on, or that only one of them claimed, says so.

## The name

"ox" alone names many things: an animal, other software, and the word in
many longer names. A search for "ox" does not find this site. A search for
"go cli library", "cobra alternative" or "golang flags config" can.

1. Each title and description of a page names what ox is, such as "Go CLI
   library", and the module `github.com/xo/ox`. Done in this repository.
2. The site title is "ox · Go CLI library". Done.
3. The README of `xo/ox` opens with one sentence that names ox, Go, and the
   command line. A maintainer of `xo/ox` does it.

## In this repository

1. An absolute canonical address on each page, from `SITE_URL`. Done.
2. A sitemap at `/sitemap-index.xml` that lists the pages and not the twins.
   Done.
3. `/robots.txt`, which lets each crawler read each page, keeps them out of
   `/admin/`, and names the sitemap. Done.
4. Structured data of schema.org: `SoftwareSourceCode` on the home page, with
   the repository, the release, the license and Go, and `TechArticle` on each
   other page. Done.
5. An image for link previews, `og.png`, 1200 by 630, with the logo. Done.
6. A Markdown twin of each page, `/llms.txt` and `/llms-full.txt` (D9). Done.
   The models agreed that this helps an AI tool that a person points at the
   site. Neither one showed that a search engine or a model reads
   `llms.txt` by itself.
7. A guide for each package that a reader moves from, with a title that
   names the package. These pages answer the searches that people make, such
   as "cobra alternative". Done for cobra, viper, urfave/cli, kong and flag.

## On the host

GitHub Pages serves the site. It sends the right content type for each twin,
but it cannot send the header that names the page of a twin as canonical,
and it keeps no access log that the project can read. `docs/DEPLOY.md` says
what to do if a twin shows in a search in place of its page.

## Outside this repository

A maintainer does each of these. Steps 2 and 3 are done. The others are not.

1. Add `ox.xoxo.sh` to Google Search Console and to Bing Webmaster Tools, as
   a property of its own, and send the sitemap. Bing also feeds the search of
   some AI tools.
2. On GitHub, set the website of `xo/ox` to `https://ox.xoxo.sh`, and give
   it a description that names Go and the command line, and topics such as
   `go`, `golang`, `cli`, `command-line`, `flags`, `argument-parser`,
   `configuration`, `shell-completion` and `tinygo`. Done on 2026-12-11.
3. Link to the site from the README of `xo/ox`, and from the doc comment of
   the package, which pkg.go.dev shows. Done on 2026-12-11. pkg.go.dev shows
   the link after the next release of ox.
4. Link to the site from the other sites of `xo`, such as `usql`, where the
   link fits the text.
5. Ask to add ox to awesome-go, under "Command Line", with a link to the
   site. awesome-go has rules for an entry, such as test coverage. Read them
   first.
6. Write a release note or a post about a release, with a link to a page of
   the site, where people who use Go read it.

## Open questions for the maintainers

1. Can the crawlers that train AI models, such as GPTBot, ClaudeBot and
   Google-Extended, read the site? `robots.txt` lets them now. The models
   said that this is a choice of policy, not of finding the site. A crawler
   that answers a search, such as OAI-SearchBot, is a different crawler.
2. Does the project add ox to Context7, or ship an agent skill for ox? Both
   models named them, and neither one showed that they help more than the
   twins. Gemini said that Context7 indexes a site in under a minute. GPT-6
   Astra did not support that.
3. Gemini said that Lighthouse checks `llms.txt`, and that each twin needs
   `noindex`. GPT-6 Astra said neither is true. The site does not depend on
   either claim.
4. Does the site measure its readers in more ways than the tools of the
   search engines? GitHub Pages keeps no access log for the project, and D6
   keeps scripts of another host out of the pages.

## Measure

After a month, read these:

1. Search Console and Bing: which searches show a page, and which pages they
   show.
2. The traffic of `xo/ox` on GitHub, under Insights: the sites that refer
   readers to it, such as ox.xoxo.sh and pkg.go.dev.
