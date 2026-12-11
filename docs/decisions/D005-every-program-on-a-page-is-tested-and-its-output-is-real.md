# D5. Every program on a page is tested, and its output is real

Status: Proposed.

An agent proposed this on 2026-12-11, for the request of the maintainer that
the site has clear examples of the API and shows the quality of the output
of ox. No maintainer has confirmed it.

A page never holds a copy of a program or of its output. A program is a
folder of `examples/`, with `main.go`, the command lines in `runs.txt`, and
the transcript of those runs in `output.txt`. `TestExamples` builds each
program with the release of ox in `go.mod`, runs each command line, and
compares the transcript with `output.txt`. The directives `::program` and
`::run` read the files, so the page and the twin show what the program
printed.

So a page cannot show an API that ox does not have, or output that ox does
not write. When a new release of ox changes the output, the test fails, and
a person writes the transcripts again with `go test ./examples -update` and
reads the change.

Each run uses the same environment: the home folder `/home/gopher`, which
does not exist, and 80 columns. So a transcript is the same on each computer,
and holds no real path.

A short snippet in a page is allowed when it is not a program, such as one
line of `go:generate`. A longer one becomes a program of `examples/`.
