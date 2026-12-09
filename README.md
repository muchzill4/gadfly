<p align="center">
  <img src="logo.png" alt="Gadfly logo" width="160"><br>
  <em>Question everything. Change nothing.</em>
</p>

# Gadfly

Pin notes to lines of code without editing source files.

## Example

From the directory containing the files you want to annotate:

```sh
id=$(gadfly add src/cache.go:42-45 'This early return skips cleanup.')
gadfly list
gadfly show "$id"
```

`list` marks notes `[stale]` when the saved lines or context no longer match at the original location. `show` displays the saved snapshot, even if the source file is gone.

## Installation

From a Gadfly checkout with Go 1.22 or later:

```sh
go install .
```

Make sure your Go bin directory is on your `PATH`.

## Help

```sh
gadfly --help
```

Notes are stored in `gadfly.json` by default. Use `-f review.json` before the command to select a different store, or `gadfly drop ID` to remove a note.
