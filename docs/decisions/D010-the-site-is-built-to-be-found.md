# D10. The site is built to be found

Status: Proposed.

The maintainer asked on 2026-12-11 that the site be easy to find, and asked
an agent to discuss it with the flagship models. GPT-6 Astra and Gemini 3.1
Pro answered on 2026-12-11. DeepSeek V4 Pro and Kimi K3 gave no answer.
[DISCOVERY.md](../DISCOVERY.md) holds the checklist that came of it. No
maintainer has confirmed it.

The site does these things:

1. The name "ox" alone names many things. So each title and description of a
   page names what ox is, such as "Go CLI library", and the module
   `github.com/xo/ox`. The site title is "ox · Go CLI library".
2. The title of a page names the task that a reader searches for, such as
   "Move from cobra and pflag to ox". The sidebar shows a short label.
3. The head of each page has a canonical address, the image of a link
   preview, and structured data of schema.org: `SoftwareSourceCode` on the
   home page, and `TechArticle` on each other page.
4. `/robots.txt` lets each crawler read each page, and names the sitemap.
5. The twins and `/llms.txt` name the release of ox that they cover (D9).

The work outside this repository, such as the fields of the repository of
ox on GitHub and the tools of the search engines, is in DISCOVERY.md, with
who does it.
