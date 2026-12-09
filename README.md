<p align="center">
  <img src="logo.png" alt="Gadfly logo" width="160"><br>
  <em>Question everything. Change nothing.</em>
</p>

# Gadfly

Pin notes to lines of code without editing source files.

## Quick start

From the directory containing the files you want to annotate:

```console
$ gadfly add src/cache.go:42-44 'This early return skips cleanup.'
6c9b703f566e47e198c00bafb6ce1be2

$ gadfly list
src/cache.go:42-44  [current]  6c9b703f566e47e198c00bafb6ce1be2
  This early return skips cleanup.

$ gadfly show 6c9b703f566e47e198c00bafb6ce1be2
src/cache.go:42-44  [current]  6c9b703f566e47e198c00bafb6ce1be2
  This early return skips cleanup.

Saved snapshot
  40       lockCache()
  41
  42 >     if cached {
  43 >         return value
  44 >     }
  45
  46       unlockCache()
```

If the saved lines or their surrounding context change, `list` marks the note `[stale]`. `show` still displays the saved snapshot, even if the source file is gone.

Run `gadfly --help` for all commands and options.

## Installation

With Go 1.22 or later, install or update Gadfly with:

```sh
go install github.com/muchzill4/gadfly@latest
```
