// The editor components of the site, for the Markdown body of a page. Each
// one turns a directive of the Markdown into a form and back. Each directive
// is one that src/lib/directives.mjs reads. See docs/CONTENT.md.

/** escape returns s with the characters that HTML reads replaced. */
function escape(s) {
  return String(s ?? "")
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

const nameField = (name, label) => ({
  name,
  label,
  widget: "string",
  pattern: ["^[a-z0-9][a-z0-9-]*$", "Use a-z, 0-9 and -"],
});

const lineField = {
  name: "line",
  label: "Run (1 is the first line of runs.txt)",
  widget: "number",
  value_type: "int",
  min: 1,
};

// ::program{name="greet"}
CMS.registerEditorComponent({
  id: "program",
  label: "Program and its output",
  fields: [nameField("name", "Program (a folder of examples/)")],
  pattern: /^::program\{name="([a-z0-9-]+)"\}$/m,
  fromBlock: (match) => ({ name: match[1] }),
  toBlock: ({ name }) => `::program{name="${name ?? ""}"}`,
  toPreview: ({ name }) =>
    `<p><strong>The files of examples/${escape(name)}/ and its output</strong></p>`,
});

// ::run{name="greet" line="4"}
CMS.registerEditorComponent({
  id: "run",
  label: "One run of a program",
  fields: [nameField("name", "Program (a folder of examples/)"), lineField],
  pattern: /^::run\{name="([a-z0-9-]+)" line="(\d+)"\}$/m,
  fromBlock: (match) => ({ name: match[1], line: Number(match[2]) }),
  toBlock: ({ name, line }) => `::run{name="${name ?? ""}" line="${line ?? 1}"}`,
  toPreview: ({ name, line }) =>
    `<p><strong>Run ${escape(line)} of examples/${escape(name)}/</strong></p>`,
});

// ::run{app="notes" pkg="cobra" line="1"}
CMS.registerEditorComponent({
  id: "run-migrate",
  label: "One run of a program of migrate/",
  fields: [
    nameField("app", "Program (a folder of migrate/)"),
    nameField("pkg", "Package (a folder of the program, such as cobra or ox)"),
    lineField,
  ],
  pattern: /^::run\{app="([a-z0-9-]+)" pkg="([a-z0-9-]+)" line="(\d+)"\}$/m,
  fromBlock: (match) => ({ app: match[1], pkg: match[2], line: Number(match[3]) }),
  toBlock: ({ app, pkg, line }) =>
    `::run{app="${app ?? ""}" pkg="${pkg ?? ""}" line="${line ?? 1}"}`,
  toPreview: ({ app, pkg, line }) =>
    `<p><strong>Run ${escape(line)} of migrate/${escape(app)}/${escape(pkg)}/</strong></p>`,
});

// ::compare{app="notes" from="cobra"}
CMS.registerEditorComponent({
  id: "compare",
  label: "A program before and after the move to ox",
  fields: [
    nameField("app", "Program (a folder of migrate/)"),
    nameField("from", "Package to move from (a folder of the program, such as cobra)"),
  ],
  pattern: /^::compare\{app="([a-z0-9-]+)" from="([a-z0-9-]+)"\}$/m,
  fromBlock: (match) => ({ app: match[1], from: match[2] }),
  toBlock: ({ app, from }) => `::compare{app="${app ?? ""}" from="${from ?? ""}"}`,
  toPreview: ({ app, from }) =>
    `<p><strong>migrate/${escape(app)}/${escape(from)}/ beside migrate/${escape(app)}/ox/</strong></p>`,
});

// ::counts
CMS.registerEditorComponent({
  id: "counts",
  label: "Table of the lines of code of migrate/",
  fields: [],
  pattern: /^::counts$/m,
  fromBlock: () => ({}),
  toBlock: () => "::counts",
  toPreview: () =>
    "<p><strong>The table of the lines of code of each program of migrate/</strong></p>",
});
