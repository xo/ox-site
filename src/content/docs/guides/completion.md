---
title: Shell completion for bash, zsh, fish and PowerShell
description: ox writes the completion script of bash, zsh, fish and PowerShell for a Go program, from the same description as its help.
sidebar:
  order: 1
  label: Shell completion
---

`ox.Defaults()` gives a program the completion of bash, zsh, fish and
PowerShell. The program needs no other code. The scripts are the scripts of
cobra, so a person who uses a program of cobra installs them the same way.

## Write the script

A program with sub commands gets the command `completion`, with a sub
command for each shell:

::run{name="notes" line="8"}

A program with no sub commands gets a hidden flag for each shell instead,
such as `greet --completion-script-bash`.

## Install the script

A person installs the script for their shell. For a program named `notes`:

| Shell | Install the script |
| --- | --- |
| bash | `notes completion bash > /etc/bash_completion.d/notes` |
| zsh | `notes completion zsh > "${fpath[1]}/_notes"` |
| fish | `notes completion fish > ~/.config/fish/completions/notes.fish` |
| PowerShell | `notes completion powershell \| Out-String \| Invoke-Expression` |

The help of each command, such as `notes completion zsh --help`, says the
same for its shell.

## How it completes

The script calls the hidden command `__complete` of the program with the
words of the command line. The program prints each candidate and its help,
then a line that starts with `:`, which tells the script how to show them:

::run{name="notes" line="10"}

::run{name="notes" line="11"}

So the completion always matches the program. A new flag or command completes
as soon as the program has it.
