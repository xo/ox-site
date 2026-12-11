// robots.txt: every crawler can read every page, and the sitemap is named.
// The twins and llms.txt are not in the sitemap, and a crawler that reads
// them gets the address of the page in each one. See docs/DISCOVERY.md.
import type { APIRoute } from "astro";

export const GET: APIRoute = ({ site }) => {
  const base = site ?? new URL("https://ox.xoxo.sh");
  const text = [
    "User-agent: *",
    "Allow: /",
    "Disallow: /admin/",
    "",
    `Sitemap: ${new URL("/sitemap-index.xml", base)}`,
    "",
  ].join("\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
