package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	storePath := "gadfly.json"
	const fileHelp = "path to the review JSON file (relative to the working directory)"
	setFile := func(path string) error {
		if path == "" {
			return errors.New("review file path must not be empty")
		}
		storePath = path
		return nil
	}
	flag.Func("file", fileHelp, setFile)
	flag.Func("f", fileHelp, setFile)
	flag.Usage = func() {
		fmt.Fprint(flag.CommandLine.Output(), `Question everything. Change nothing.

Pin notes to lines of code without editing source files.

Usage:
  gadfly [--file PATH] add FILE:LINE[-END] COMMENT  Save a note and print its ID
  gadfly [--file PATH] list                       Show notes without changing the store
  gadfly [--file PATH] show ID                    Show a note and its saved snapshot
  gadfly [--file PATH] drop ID                    Remove a note by ID

Options:
  --file PATH, -f PATH  Use a different store (default: gadfly.json)
  --help, -h           Show this help

Source paths are relative to the current directory, even when the notes file
is elsewhere. Line numbers start at 1 and ranges are inclusive. Omit the end
for a single line.

Note status:
  [current]  The saved lines and up to two context lines on each side match.
  [stale]    The saved lines or context differ or can't be read at the
             original location. Gadfly does not move notes.

Example:
  gadfly -f review.json add 'src/cache.go:42-45' 'This early return skips cleanup.'
  gadfly -f review.json list
  gadfly -f review.json show ID  # Use the full ID from add or list
  gadfly -f review.json drop ID
`)
	}
	if len(os.Args) == 1 {
		flag.Usage()
		return
	}
	flag.Parse()
	if err := run(storePath, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "gadfly:", err)
		os.Exit(1)
	}
}

func run(storePath string, args []string) error {
	if len(args) == 0 {
		return errors.New("a command is required (see --help)")
	}
	command := args[0]
	switch command {
	case "add":
		if len(args) != 3 {
			return errors.New("add requires FILE:LINE[-END] and COMMENT")
		}
	case "list":
		if len(args) != 1 {
			return errors.New("list takes no arguments")
		}
	case "show", "drop":
		if len(args) != 2 {
			return fmt.Errorf("%s requires an ID", command)
		}
	default:
		return fmt.Errorf("unknown command %q (see --help)", command)
	}

	data, err := loadStore(storePath)
	if errors.Is(err, errStoreMissing) {
		switch command {
		case "add":
			data = store{Format: storeFormat, Notes: []note{}}
		case "show", "drop":
			return fmt.Errorf("unknown note ID: %s", args[1])
		default:
			return err
		}
	} else if err != nil {
		return err
	}
	if command == "drop" {
		for i, n := range data.Notes {
			if n.ID == args[1] {
				data.Notes = append(data.Notes[:i], data.Notes[i+1:]...)
				return saveStore(storePath, data)
			}
		}
		return fmt.Errorf("unknown note ID: %s", args[1])
	}

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return err
	}
	if command == "add" {
		n, err := newNote(root, storePath, args[1], args[2])
		if err != nil {
			return err
		}
		data.Notes = append(data.Notes, n)
		if err := saveStore(storePath, data); err != nil {
			return err
		}
		_, err = fmt.Println(n.ID)
		return err
	}
	if command == "show" {
		for _, n := range data.Notes {
			if n.ID != args[1] {
				continue
			}
			if err := printNote(root, n); err != nil {
				return err
			}
			return printSnapshot(n)
		}
		return fmt.Errorf("unknown note ID: %s", args[1])
	}
	for i, n := range data.Notes {
		if i > 0 {
			if _, err := fmt.Println(); err != nil {
				return err
			}
		}
		if err := printNote(root, n); err != nil {
			return err
		}
	}
	return nil
}

func printNote(root string, n note) error {
	status := "stale"
	if n.matches(root) {
		status = "current"
	}
	span := strconv.Itoa(n.Start)
	if n.Start != n.End {
		span += "-" + strconv.Itoa(n.End)
	}
	comment := strings.ReplaceAll(n.Comment, "\n", "\n  ")
	_, err := fmt.Printf("%s:%s  [%s]  %s\n  %s\n", n.File, span, status, n.ID, comment)
	return err
}

func printSnapshot(n note) error {
	if _, err := fmt.Print("\nSaved snapshot\n"); err != nil {
		return err
	}
	saved := n.Snapshot
	line := n.Start - len(saved.Before)
	width := len(strconv.Itoa(n.End + len(saved.After)))
	for _, section := range []struct {
		lines  []string
		marker rune
	}{
		{saved.Before, ' '},
		{saved.Selected, '>'},
		{saved.After, ' '},
	} {
		for _, text := range section.lines {
			if _, err := fmt.Printf("  %*d %c %s\n", width, line, section.marker, text); err != nil {
				return err
			}
			line++
		}
	}
	return nil
}
