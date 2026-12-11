# D12. The migration guides count lines of code

Status: Proposed.

The maintainer asked on 2026-12-11 that the migration guides show how much
easier the API of ox is. An agent proposed this measure. No maintainer has
confirmed it.

A guide states the lines of code of each program, and `::counts` shows a
table of them on the overview. A line of code is a line that is not blank and
not a comment. The import block counts. A file that a tool writes, such as
`oxdoc_gen.go`, does not count, and the guide says so.

The count is a fact that a reader can check, and the build reads it from the
files (D7). The pages make no other claim of ease, such as "simple" or
"powerful", that a reader cannot check. A guide shows the code, and the
reader judges it.
