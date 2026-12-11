---
title: Build a command-line program with TinyGo
description: ox builds with TinyGo 0.44.0 and 0.45.0, so a Go program with commands, flags and help can run on small devices and in WebAssembly.
sidebar:
  order: 4
  label: TinyGo
---

ox builds with TinyGo. The tests of ox run with TinyGo 0.44.0 and 0.45.0 on
each change, beside Go 1.25, 1.26 and 1.27. So a program of ox can be small:
a tool for a device, or a program for WebAssembly.

Build a program of ox as any program of TinyGo:

```sh
tinygo build -o greet ./greet
```

## What differs

- TinyGo does not know a Go release that is newer than the releases it
  supports. With Go 1.27, use TinyGo 0.44.0 or later.
- A feature that needs a newer Go release is left out of a build with an
  older one. For example, the type `UUID` needs the package `uuid` of Go
  1.27. Everything else works.
- The tests of ox run TinyGo on the root module, with its formats JSON and
  INI. The modules of YAML, TOML and HCL depend on other modules, and the
  tests of ox do not build them with TinyGo.
