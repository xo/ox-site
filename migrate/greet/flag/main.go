// Command greet is the greet program of the site, written with the package
// flag of the standard library.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	name := flag.String("name", "world", "the name to greet")
	flag.StringVar(name, "n", "world", "the name to greet (shorthand)")
	times := flag.Int("times", 1, "the number of greetings")
	flag.IntVar(times, "t", 1, "the number of greetings (shorthand)")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "greet takes no args")
		os.Exit(1)
	}
	for range *times {
		fmt.Println("hello", *name)
	}
}
