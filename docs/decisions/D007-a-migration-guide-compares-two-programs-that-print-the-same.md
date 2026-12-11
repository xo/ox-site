# D7. A migration guide compares two programs that print the same

Status: Proposed.

The maintainer asked on 2026-12-11 for a clear section on moving to ox from
cobra, viper and the other packages, that shows how much easier the API of
ox is. An agent proposed this design. No maintainer has confirmed it.

A guide shows one program written twice: with the package that a reader
moves from, and with ox. `migrate/` is a Go module of its own, so that cobra,
viper, urfave/cli and kong stay out of `go.mod`. A folder of it, such as
`migrate/notes/`, holds one program in a folder for each package, such as
`cobra/` and `ox/`, and the command lines of `runs.txt`.

`TestMigrate` builds each version and runs each command line. A command line
must print the same with each package, so the ox program does what the other
one does, not more and not less. A command line that starts with `~ ` can
print what the package prints, such as its help or its errors, and the guide
shows the two outputs.

The guides make no claim that a test does not hold. `::compare` and
`::counts` count the lines of code from the files, so a count cannot go
stale. A guide also says what ox does not do, such as `viper.WatchConfig`,
because a reader who moves needs to know.
