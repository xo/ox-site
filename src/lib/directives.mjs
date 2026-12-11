// The directives of the pages, and their text for the Markdown twins of the
// pages. A page is Markdown with these leaf directives, each on a line of its
// own (D4):
//
//   ::program{name="greet"}
//   ::run{name="greet" line="4"}
//   ::run{app="notes" pkg="cobra" line="1"}
//   ::compare{app="notes" from="cobra"}
//   ::counts
//
// ::program shows the files of the program examples/<name>/ and the
// transcript of its runs, from output.txt. ::run shows one run of a
// transcript: of examples/<name>/, or of the program migrate/<app>/<pkg>/.
// ::compare shows the program migrate/<app>/<from>/ and the same program in
// migrate/<app>/ox/, with the count of their lines of code. ::counts shows
// the table of those counts for each program of migrate/. The Go tests of
// examples/ and migrate/ write the transcripts. A wrong directive stops the
// build. The functions of this file give the HTML of the site and the
// Markdown of the twins (src/pages/[...slug].md.ts), so both show the same
// facts. See docs/CONTENT.md.

import { existsSync, readFileSync, readdirSync } from "node:fs";
import { codeHTML } from "./highlight.mjs";
import { pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there. Vite bundles
// this file for the endpoints of src/pages/, so a path relative to the file
// does not work.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;

/** The address of the repository on GitHub, for the links to the files. */
export const repoURL = "https://github.com/xo/ox-site";

/** The packages of the programs of migrate/, with their names for a reader. */
export const packages = {
  cobra: "cobra",
  urfave: "urfave/cli",
  kong: "kong",
  viper: "cobra and viper",
  flag: "the package flag",
  ox: "ox",
  oxapp: "ox.AppFrom",
};

/**
 * The guides of the packages that a program moves from: the page, and the
 * program of ox that the guide compares with. ::counts shows a row for each
 * one that migrate/ has.
 */
export const guides = {
  cobra: { page: "/migrate/cobra/", to: "ox" },
  viper: { page: "/migrate/viper/", to: "ox" },
  urfave: { page: "/migrate/urfave-cli/", to: "ox" },
  kong: { page: "/migrate/kong/", to: "oxapp" },
  flag: { page: "/migrate/flag/", to: "ox" },
};

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** checkName throws when value is not the name of a folder. */
function checkName(directive, attr, value, where) {
  if (!nameRE.test(value ?? "")) {
    throw new Error(`${where}: ::${directive} needs ${attr}="<name>", with a-z, 0-9 and -`);
  }
}

/** read returns the text of a file of the repository, or throws. */
function read(path, where, hint = "") {
  const file = new URL(path, root);
  if (!existsSync(file)) {
    throw new Error(`${where}: ${path} does not exist${hint}`);
  }
  return readFileSync(file, "utf8");
}

/** fence returns a code block of Markdown. A block of Go gets the colors of transit on the site. */
function fence(lang, title, text) {
  const meta = title === "" ? "" : ` title="${title}"`;
  return "````" + lang + meta + "\n" + text.replace(/\n+$/, "") + "\n````";
}

/**
 * runs splits a transcript into its runs, by the command lines of runs.txt.
 * Each run is the command line and its output. A command line that starts
 * with "~ " in runs.txt can print what a package prints, and the transcript
 * does not hold the prefix.
 */
export function runs(runsFile, outputFile, where) {
  const lines = read(runsFile, where)
    .split("\n")
    .filter((l) => l.trim() !== "")
    .map((l) => l.replace(/^~ /, ""));
  const text = read(outputFile, where, ". Run the Go test that writes it, with -update");
  const out = [];
  let rest = text;
  for (const [i, line] of lines.entries()) {
    const head = `$ ${line}\n`;
    if (!rest.startsWith(head)) {
      throw new Error(`${where}: ${outputFile} does not match ${runsFile} at run ${i + 1}`);
    }
    rest = rest.slice(head.length);
    const next = i + 1 < lines.length ? rest.indexOf(`$ ${lines[i + 1]}\n`) : rest.length;
    if (next < 0) {
      throw new Error(`${where}: ${outputFile} does not match ${runsFile} at run ${i + 2}`);
    }
    out.push({ line, output: rest.slice(0, next) });
    rest = rest.slice(next);
  }
  return out;
}

/** transcript returns runs as the text of one terminal. */
function transcript(list) {
  return list.map((r) => `$ ${r.line}\n${r.output}`).join("");
}

/** extraFiles returns the config files of a program, which ::program shows after main.go. */
function extraFiles(dir) {
  return readdirSync(new URL(dir, root))
    .filter((f) => /\.(ya?ml|toml|json|ini|hcl)$/.test(f))
    .sort();
}

/** programMarkdown returns the files of examples/<name>/ and its transcript. */
export function programMarkdown(name, where = "a page") {
  checkName("program", "name", name, where);
  const dir = `examples/${name}/`;
  const out = [fence("go", "main.go", read(dir + "main.go", where))];
  for (const f of extraFiles(dir)) {
    out.push(fence(f.replace(/^.*\./, "").replace("yml", "yaml"), f, read(dir + f, where)));
  }
  const list = runs(dir + "runs.txt", dir + "output.txt", where);
  out.push(
    `The program is [examples/${name}](${repoURL}/tree/main/examples/${name}). ` +
      "The tests of the site build it and run each command line below. The output is real:"
  );
  out.push(fence("console", "Terminal", transcript(list)));
  return out.join("\n\n");
}

/** runMarkdown returns one run of a transcript. line counts from 1. */
export function runMarkdown(attrs, where = "a page") {
  let list, from;
  if (attrs.name !== undefined) {
    checkName("run", "name", attrs.name, where);
    const dir = `examples/${attrs.name}/`;
    list = runs(dir + "runs.txt", dir + "output.txt", where);
    from = `examples/${attrs.name}`;
  } else {
    checkName("run", "app", attrs.app, where);
    checkName("run", "pkg", attrs.pkg, where);
    const dir = `migrate/${attrs.app}/`;
    list = runs(dir + "runs.txt", `${dir}output-${attrs.pkg}.txt`, where);
    from = `migrate/${attrs.app}/${attrs.pkg}`;
  }
  const line = Number(attrs.line ?? "");
  if (!Number.isInteger(line) || line < 1 || line > list.length) {
    throw new Error(`${where}: ::run needs line="N", from 1 to ${list.length}, for ${from}`);
  }
  // a run of migrate/ names its package, so that a reader can tell two runs apart
  const title =
    attrs.name !== undefined
      ? "Terminal"
      : `${attrs.app}, with ${packages[attrs.pkg] ?? attrs.pkg}`;
  return fence("console", title, transcript([list[line - 1]]));
}

/** codeLines returns the number of lines of a Go file that are not blank and not a comment. */
export function codeLines(text) {
  return text.split("\n").filter((l) => {
    const t = l.trim();
    return t !== "" && !t.startsWith("//");
  }).length;
}

/**
 * compare returns the program migrate/<app>/<from>/ and the same program in
 * migrate/<app>/<to>/, with their counts of lines. to is ox by default.
 */
export function compare(attrs, where = "a page") {
  const { app, from } = attrs;
  const to = attrs.to ?? "ox";
  checkName("compare", "app", app, where);
  checkName("compare", "from", from, where);
  checkName("compare", "to", to, where);
  const a = read(`migrate/${app}/${from}/main.go`, where);
  const b = read(`migrate/${app}/${to}/main.go`, where);
  return { app, from, to, a, b, aLines: codeLines(a), bLines: codeLines(b) };
}

/** compareMarkdown returns the two programs of a comparison, one after the other. */
export function compareMarkdown(attrs, where = "a page") {
  const c = compare(attrs, where);
  const name = (p) => packages[p] ?? p;
  return [
    `The program \`${c.app}\` has ${c.aLines} lines of code with ${name(c.from)}, ` +
      `and ${c.bLines} with ${name(c.to)}. A line of code is a line that is not blank and not a comment. ` +
      "The tests of the site run both programs with the same command lines, and check that they print the same.",
    fence("go", `${c.from}/main.go`, c.a),
    fence("go", `${c.to}/main.go`, c.b),
  ].join("\n\n");
}

/** countsMarkdown returns the table of the lines of code of each program of migrate/. */
export function countsMarkdown(where = "a page") {
  const rows = [];
  for (const app of readdirSync(new URL("migrate/", root)).sort()) {
    if (!existsSync(new URL(`migrate/${app}/runs.txt`, root))) continue;
    for (const [from, g] of Object.entries(guides)) {
      if (!existsSync(new URL(`migrate/${app}/${from}/main.go`, root))) continue;
      const c = compare({ app, from, to: g.to }, where);
      rows.push(
        `| [${packages[from]}](${g.page}) | \`${app}\` | ${c.aLines} | ${c.bLines} (${packages[g.to]}) |`
      );
    }
  }
  if (rows.length === 0) throw new Error(`${where}: ::counts found no program in migrate/`);
  return [
    "| Move from | Program | Lines of code before | Lines of code with ox |",
    "| --- | --- | --- | --- |",
    ...rows,
  ].join("\n");
}

/** goHTML replaces each code block of Go in markdown with its colored HTML. */
function goHTML(markdown) {
  return markdown.replace(/^````go title="([^"]+)"\n([\s\S]*?)\n````$/gm, (block, title, text) => {
    const html = codeHTML(text, title);
    return html ? `\n${html}\n` : block;
  });
}

/** attrsOf returns the attributes of a directive, such as name="x". */
function attrsOf(s) {
  return Object.fromEntries(
    [...(s ?? "").matchAll(/([a-z]+)="([^"]*)"/g)].map((m) => [m[1], m[2]])
  );
}

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages and for llms-full.txt.
 */
export function expand(markdown, where) {
  return markdown.replace(
    /^::(program|run|compare|counts)(?:\{([^}]*)\})?[ \t]*$/gm,
    (_, directive, attrs = "") => {
      const a = attrsOf(attrs);
      switch (directive) {
        case "program":
          return programMarkdown(a.name ?? "", where);
        case "run":
          return runMarkdown(a, where);
        case "counts":
          return countsMarkdown(where);
        default:
          return compareMarkdown(a, where);
      }
    }
  );
}

/**
 * The Satteri plugin of the directives.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "ox-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? decodeURIComponent(new URL(ctx.fileURL).pathname) : "a page";
      const a = node.attributes ?? {};
      switch (node.name) {
        case "program":
          return { raw: goHTML(programMarkdown(a.name ?? "", where)), mdxExpressions: false };
        case "run":
          return { raw: runMarkdown(a, where), mdxExpressions: false };
        case "compare":
          return { raw: goHTML(compareMarkdown(a, where)), mdxExpressions: false };
        case "counts":
          return { raw: countsMarkdown(where), mdxExpressions: false };
      }
    },
    // A code block of Go gets the colors of transit (D11). The other code
    // blocks, and a Go text that highlight.json does not hold, stay with
    // Expressive Code.
    code(node) {
      if (node.lang !== "go") return;
      const title = /title="([^"]*)"/.exec(node.meta ?? "")?.[1] ?? "";
      const html = codeHTML(node.value, title);
      if (html) return { raw: html, mdxExpressions: false };
    },
  };
}
