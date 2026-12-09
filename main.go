package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
  gadfly [--file PATH] add FILE:LINE[-END] COMMENT
  gadfly [--file PATH] list
  gadfly [--file PATH] drop ID

The default is gadfly.json in the current directory. Use --file PATH or
-f PATH to override it. Source paths are relative to the current directory,
even with --file. Line numbers are inclusive and start at 1.
`)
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
	case "drop":
		if len(args) != 2 {
			return errors.New("drop requires an ID")
		}
	default:
		return fmt.Errorf("unknown command %q (see --help)", command)
	}

	data, err := loadStore(storePath)
	if err != nil {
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
	for _, n := range data.Notes {
		status := "stale"
		if n.matches(root) {
			status = "current"
		}
		span := strconv.Itoa(n.Start)
		if n.Start != n.End {
			span += "-" + strconv.Itoa(n.End)
		}
		if _, err := fmt.Printf("%s [%s] %s:%s: %s\n", n.ID, status, n.File, span, n.Comment); err != nil {
			return err
		}
	}
	return nil
}
