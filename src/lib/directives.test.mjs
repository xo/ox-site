// Tests of src/lib/directives.mjs, which read the files of the repository:
// the programs of examples/ and migrate/, and their transcripts. Run them
// with node --test "src/lib/*.test.mjs".
import assert from "node:assert/strict";
import { test } from "node:test";
import {
  codeLines,
  compare,
  countsMarkdown,
  expand,
  programMarkdown,
  runMarkdown,
  runs,
} from "./directives.mjs";

test("expand replaces each directive with Markdown", () => {
  const md = expand(
    'Intro.\n\n::program{name="greet"}\n\n::run{name="greet" line="2"}\n\n' +
      '::run{app="notes" pkg="cobra" line="1"}\n\n::compare{app="notes" from="cobra"}\n',
    "test"
  );
  assert.doesNotMatch(md, /^::/m);
  assert.match(md, /````go title="main.go"/);
  assert.match(md, /````console title="Terminal"\n\$ greet -n ox -t 2\nhello ox\n/);
  assert.match(md, /````go title="cobra\/main.go"/);
  assert.match(md, /````go title="ox\/main.go"/);
});

test("the runs of a transcript follow runs.txt", () => {
  const list = runs("examples/greet/runs.txt", "examples/greet/output.txt", "test");
  assert.equal(list[0].line, "greet --help");
  assert.match(list[0].output, /^greet say hello\n/);
  for (const r of list) assert.doesNotMatch(r.output, /^\$ /m);
});

test("a run of migrate/ has no ~ before its command line", () => {
  const md = runMarkdown({ app: "notes", pkg: "ox", line: "1" }, "test");
  assert.match(md, /^````console title="notes, with ox"\n\$ notes --help\n/);
});

test("a program shows its config files", () => {
  assert.match(programMarkdown("serve", "test"), /````yaml title="serve.yaml"/);
});

test("codeLines counts no blank line and no comment", () => {
  assert.equal(codeLines("// a\npackage main\n\n\t// b\nfunc main() {}\n"), 2);
  const c = compare({ app: "notes", from: "cobra" }, "test");
  assert.ok(c.aLines > c.bLines, "the ox program is shorter than the cobra program");
});

test("a wrong directive stops the build", () => {
  assert.throws(() => programMarkdown("no-such-program", "test"), /does not exist/);
  assert.throws(() => programMarkdown("Bad Name", "test"), /name=/);
  assert.throws(() => runMarkdown({ name: "greet", line: "99" }, "test"), /line="N"/);
  assert.throws(() => expand('::compare{app="notes" from="nope"}', "test"), /does not exist/);
});

test("the table of counts has a row for each guide", () => {
  const md = countsMarkdown("test");
  for (const page of ["cobra", "viper", "urfave-cli", "kong", "flag"]) {
    assert.match(md, new RegExp(`\\(/migrate/${page}/\\)`));
  }
});
