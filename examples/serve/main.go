// Command serve shows where a flag gets its value: the command line, the
// environment, a config file, or its default. It prints the values, and
// serves nothing.
package main

import (
	"context"
	"fmt"

	"github.com/xo/ox"
	"github.com/xo/ox/otx"
	_ "github.com/xo/ox/yaml" // read YAML config files
)

func main() {
	ox.Run(
		ox.Usage("serve", "serve a folder over HTTP"),
		ox.Defaults(),
		ox.EnvPrefix("SERVE"),
		ox.ConfigFiles("$APPCONFIG/config.yaml"),
		ox.Flags().
			String("config", "the config file", ox.Short("c"), ox.ConfigFlag()).
			String("root", "the folder to serve", ox.Default("$HOME/www")).
			Int("port", "the port to listen on", ox.Short("p"), ox.Key("yaml", "server.port"), ox.Default(8080)).
			String("log-level", "the log level", ox.Valid("debug", "info", "warn", "error"), ox.Default("info")),
		ox.ValidArgs(0, 0),
		ox.Exec(run),
	)
}

func run(ctx context.Context) {
	fmt.Println("root:", otx.String(ctx, "root"))
	fmt.Println("port:", otx.Int(ctx, "port"))
	fmt.Println("log-level:", otx.String(ctx, "log-level"))
}
