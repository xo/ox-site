---
title: Move from viper to ox for config files and the environment
description: Replace spf13/viper with ox in a Go program. ox reads each flag from the command line, the environment, a YAML, TOML, HCL, INI or JSON file, or its default, with no binding code.
sidebar:
  order: 3
  label: From viper
---

viper reads config files and the environment, and a program binds each flag
of cobra to a key of viper. ox does the same work in the flag itself, so the
program needs neither viper nor the code that binds them.

The program is `serve`. It reads its root folder, its port and its log level
from the command line, from variables that start with `SERVE_`, from a YAML
file, or from a default.

## The program, with cobra and viper, and with ox

::compare{app="serve" from="viper"}

## Each viper name and its ox option

| viper | ox |
| --- | --- |
| `v.SetConfigName("config")`, `v.AddConfigPath(dir)`, `v.SetConfigType("yaml")` | `ox.ConfigFiles("$APPCONFIG/config.yaml")` |
| `v.SetConfigFile(file)` from a flag | `ox.ConfigFlag()` on the flag |
| `v.ReadInConfig()`, and the check of `ConfigFileNotFoundError` | nothing. A file of `ox.ConfigFiles` that does not exist is skipped |
| `v.SetEnvPrefix("SERVE")`, `v.SetEnvKeyReplacer(...)`, `v.AutomaticEnv()` | `ox.EnvPrefix("SERVE")` |
| `v.BindEnv("token", "API_TOKEN")` | `ox.EnvVar("API_TOKEN")` |
| `v.BindPFlag("server.port", flags.Lookup("port"))` | `ox.Key("yaml", "server.port")`. Each other flag reads the key of its own name |
| `v.SetDefault("root", dir)` | `ox.Default("$HOME/www")` |
| `v.GetString("root")`, `v.GetInt("server.port")` | `otx.String(ctx, "root")`, `otx.Int(ctx, "port")` |
| `v.Unmarshal(&cfg)` | `ox.From(&cfg)` |
| the formats of viper | JSON, built in, and INI, YAML, TOML and HCL with a blank import |

## What the same command lines print

The order of the sources is the same: the command line, then the
environment, then the config file, then the default. These runs print the
same with both programs:

::run{app="serve" pkg="ox" line="2"}

::run{app="serve" pkg="ox" line="5"}

::run{app="serve" pkg="ox" line="6"}

ox checks the allowed values of a flag, which the program of viper checks
with its own code:

::run{app="serve" pkg="ox" line="7"}

## What ox does not do

- ox does not watch a config file and reload it, as `viper.WatchConfig` does.
- ox reads no remote store, such as etcd or Consul.
- ox does not write a config file, as `viper.WriteConfig` does.
- ox has no global registry of keys, such as `viper.GetString` from any
  package. A program passes the context, or a struct of `ox.From`.

If your program needs one of these, keep viper for that part. ox and viper
can read the same files.
