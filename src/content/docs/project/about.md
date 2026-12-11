---
title: About ox
description: Who makes ox, its license, its status before version 1, the programs that use it, and where to ask a question or report a fault.
sidebar:
  order: 1
---

ox is a Go package of the [xo](https://github.com/xo) organization, which
also makes [usql](https://github.com/xo/usql). Its license is MIT.

## Status

ox is before version 1. A release can rename or remove an exported name,
and its release notes say which. Each release of ox builds with the newest
Go release and the two before it, and with TinyGo.

## Programs that use ox

- [usql](https://github.com/xo/usql), a command-line client for SQL
  databases.
- [dbtpl](https://github.com/xo/dbtpl), which writes Go code from a database
  schema.

## Ask a question or report a fault

Open an [issue](https://github.com/xo/ox/issues) in the repository of ox.
For a fault of this site, open an issue in
[xo/ox-site](https://github.com/xo/ox-site/issues).

## This site

The site is static, and it loads nothing from another host. Its pages are
Markdown files in [xo/ox-site](https://github.com/xo/ox-site), and its
programs are tested with the release of ox that it covers.
