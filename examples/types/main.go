// Command fetch shows some of the types of ox. Each flag converts its value
// to a Go type, and help names the type.
package main

import (
	"context"
	"fmt"

	"github.com/xo/ox"
	"github.com/xo/ox/otx"
)

func main() {
	ox.Run(
		ox.Usage("fetch", "fetch a URL"),
		ox.Defaults(),
		ox.Flags().
			URL("url", "the URL to fetch", ox.Short("u"), ox.Required()).
			Duration("timeout", "the time to wait", ox.Default("30s")).
			Size("max-size", "the largest body to read", ox.Default("10MiB")).
			Rate("limit", "the most bytes to read in a second", ox.Default("1MB/s")).
			Map("header", "a header to send, as NAME=VALUE", ox.Short("H")).
			Count("debug", "write more, once for each -d", ox.Short("d")),
		ox.ValidArgs(0, 0),
		ox.Exec(run),
	)
}

func run(ctx context.Context) {
	fmt.Println("url:", otx.URL(ctx, "url"))
	fmt.Println("timeout:", otx.Duration(ctx, "timeout"))
	fmt.Println("max-size:", otx.Get[ox.Size](ctx, "max-size"))
	fmt.Println("limit:", otx.Get[ox.Rate](ctx, "limit"))
	fmt.Println("header:", otx.Map[string, string](ctx, "header"))
	fmt.Println("debug:", otx.Count(ctx, "debug"))
}
