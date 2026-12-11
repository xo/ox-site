# D6. The pages load nothing from another host

Status: Proposed.

An agent proposed this for chromedp-site, and this site follows it (D1). No
maintainer has confirmed it for this site.

A page loads no font, script, style, image or analytics from another host.
`scripts/check-dist.mjs` checks the built pages, and the local check runs it.
The web editor at `/admin/` is the one exception, for what Sveltia CMS loads
that is not copied here.

A page with no load from another host is fast, works behind a firewall, and
tells nobody who reads it. The site measures its readers from the tools of
the search engines (docs/DISCOVERY.md), and not from a script in the page.
