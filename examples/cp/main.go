// Command cp reads its flags and its positional argument into a struct with
// ox.From. It prints what it reads, and copies nothing.
package main

import (
	"fmt"
	"time"

	"github.com/xo/ox"
)

func main() {
	var args struct {
		Verbose bool          `ox:"write more,short:V"`
		Timeout time.Duration `ox:"the time to wait,default:30s"`
		Tags    []string      `ox:"a tag of the copy,short:t"`
		Src     string        `ox:"the file to copy,arg"`
	}
	ox.Run(
		ox.Usage("cp", "copy a file"),
		ox.Defaults(),
		ox.From(&args),
		ox.Exec(func() {
			fmt.Println("verbose:", args.Verbose)
			fmt.Println("timeout:", args.Timeout)
			fmt.Println("tags:", args.Tags)
			fmt.Println("src:", args.Src)
		}),
	)
}
