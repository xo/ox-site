// Command serve is the serve program of the site, written with cobra and
// viper.
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func main() {
	home, _ := os.UserHomeDir()
	v := viper.New()
	cmd := &cobra.Command{
		Use:          "serve",
		Short:        "serve a folder over HTTP",
		Version:      "0.0.0-dev",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if file := v.GetString("config"); file != "" {
				v.SetConfigFile(file)
			} else {
				dir, err := os.UserConfigDir()
				if err != nil {
					return err
				}
				v.AddConfigPath(filepath.Join(dir, "serve"))
				v.SetConfigName("config")
				v.SetConfigType("yaml")
			}
			if err := v.ReadInConfig(); err != nil {
				var notFound viper.ConfigFileNotFoundError
				if !errors.As(err, &notFound) {
					return err
				}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			level := v.GetString("log-level")
			if !slices.Contains([]string{"debug", "info", "warn", "error"}, level) {
				return fmt.Errorf("--log-level: invalid value: %q", level)
			}
			fmt.Println("root:", v.GetString("root"))
			fmt.Println("port:", v.GetInt("server.port"))
			fmt.Println("log-level:", level)
			return nil
		},
	}
	flags := cmd.Flags()
	flags.StringP("config", "c", "", "the config file")
	flags.String("root", filepath.Join(home, "www"), "the folder to serve")
	flags.IntP("port", "p", 8080, "the port to listen on")
	flags.String("log-level", "info", "the log level")
	for key, name := range map[string]string{
		"config":      "config",
		"root":        "root",
		"server.port": "port",
		"log-level":   "log-level",
	} {
		if err := v.BindPFlag(key, flags.Lookup(name)); err != nil {
			panic(err)
		}
	}
	v.SetEnvPrefix("SERVE")
	v.SetEnvKeyReplacer(strings.NewReplacer("-", "_", ".", "_"))
	v.AutomaticEnv()
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
