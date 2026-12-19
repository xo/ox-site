# D13. The pages have the layout of every xo site

Status: Decided.

A maintainer decided on 2026-12-19 that every xo site has one layout.
usql.app and hail.xoxo.sh have it, and usql-site took it from chromedp-site
(D1).

## The layout

1. Each page has the sidebar, the home page too. On a phone, each page has
   the menu button. So the home page does not use `template: splash`.
2. The content starts at the same place and has the same width on each
   page. The column of the content is 50rem wide. At 1440 by 900, it starts
   at x=358 and is 800 pixels wide, as on usql.app and hail.xoxo.sh.
3. The table of contents at the right is 14rem wide, which is
   `--ox-toc-width`. Starlight gives it half of the free width, which is
   265 pixels at 1440.
4. If the project has a full logo, the full logo takes the place of the
   title at the top left. ox has only the head of an ox, so the site keeps
   the head and the title.
5. On the home page, a full logo, which holds the name, is above the
   tagline, at the same left edge. A logo that is only an icon is at the
   right of the title, and its top is at the top of the title, as on
   chromedp-site. The logo of ox is only an icon, so the site has the layout
   of chromedp-site. The title of the home page is "ox", and the tagline
   starts with what ox is. On a phone, the logo is small, so that the title
   and the buttons show without a scroll.
6. No page scrolls sideways on a phone.
7. A page has no link "Edit page". An editor changes a page with the editor
   at `/admin/`.

`src/styles/site.css` holds the rules for 2, 3 and 5. The rules for 2 and 3
are the rules of usql-site, and the rules for 5 are the rules of
chromedp-site, with the colors of ox.

## What changed

The column of the content was 52rem, so that a line of help, which ox wraps
at 80 columns, fit in a code block. A line of help still fits in 50rem. A Go
line that is longer than 80 columns, such as some lines of the cobra
programs of the migration guides, now scrolls in its code block. The page
does not scroll.
