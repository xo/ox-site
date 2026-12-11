// The text of the Markdown twins of the pages, of llms.txt and of
// llms-full.txt, for agents. A twin is the Markdown file of a page, with each
// directive replaced by Markdown (src/lib/directives.mjs). The pages and the
// twins come from the same files, so they hold the same facts. See D9.
import { readFileSync } from "node:fs";
import { getCollection, type CollectionEntry } from "astro:content";
import { expand } from "./directives.mjs";

type Page = CollectionEntry<"docs">;

/** The groups of the sidebar, in its order, with their folders. */
export const groups: [string, string][] = [
  ["Get started", "start"],
  ["Concepts", "concepts"],
  ["Guides", "guides"],
  ["Move to ox", "migrate"],
  ["Project", "project"],
];

/** oxVersion returns the release of ox that the site documents: the one that go.mod requires. */
export function oxVersion(): string {
  const mod = readFileSync(new URL("go.mod", `file://${process.cwd()}/`), "utf8");
  const v = /^\s*github\.com\/xo\/ox (v\S+)/m.exec(mod)?.[1];
  if (!v) throw new Error("go.mod does not require github.com/xo/ox");
  return v;
}

/** pages returns the pages of the site, in the order of the sidebar. */
export async function pages(): Promise<Page[]> {
  const all = await getCollection("docs");
  const order = (p: Page) => p.data.sidebar?.order ?? 1000;
  const out: Page[] = all.filter((p) => p.id === "index");
  for (const [, dir] of groups) {
    out.push(
      ...all
        .filter((p) => p.id.startsWith(dir + "/"))
        .sort((a, b) => order(a) - order(b) || a.data.title.localeCompare(b.data.title))
    );
  }
  return out;
}

/** twinPath returns the address of the twin of a page, such as /start/install.md. */
export function twinPath(p: Page): string {
  return `/${p.id}.md`;
}

/** pagePath returns the address of a page, such as /start/install/. */
export function pagePath(p: Page): string {
  return p.id === "index" ? "/" : `/${p.id}/`;
}

/**
 * twin returns the Markdown twin of a page. Its head names ox, its module and
 * its release, so that a reader of one twin alone knows what it is about.
 */
export function twin(p: Page, site: URL): string {
  const head = [`# ${p.data.title}`, ""];
  if (p.data.description) head.push(`> ${p.data.description}`, "");
  head.push(
    `The page: ${new URL(pagePath(p), site)}`,
    `The library: ox, the Go package github.com/xo/ox, ${oxVersion()}.`,
    "",
    ""
  );
  return head.join("\n") + expand(p.body ?? "", `src/content/docs/${p.id}.md`).trim() + "\n";
}
