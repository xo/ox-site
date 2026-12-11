// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org, src/lib/twins.ts and
// docs/DISCOVERY.md.
import type { APIRoute } from "astro";
import { groups, oxVersion, pages, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://ox.xoxo.sh");
  const all = await pages();
  const lines = [
    "# ox",
    "",
    "> ox is a Go package, github.com/xo/ox, that parses the command line of Go and TinyGo programs: commands, sub commands and typed flags, with help, version, shell completion, man pages, and values from config files and the environment. Its root module has no dependencies.",
    "",
    `These pages cover ox ${oxVersion()}. ox is before version 1, and a release can rename or remove an exported name. Each program on these pages is tested with that release, and its output is real. The API reference is https://pkg.go.dev/github.com/xo/ox. /llms-full.txt holds every page in one file.`,
    "",
    "Install it with: go get github.com/xo/ox@latest",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  lines.push(
    "",
    "## Optional",
    "",
    "- [API reference](https://pkg.go.dev/github.com/xo/ox): every exported name, with the examples of the package",
    "- [Examples for coding agents](https://github.com/xo/ox/blob/main/docs/EXAMPLES.md): tested examples, by task",
    "- [Source](https://github.com/xo/ox): the repository of ox"
  );
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
