package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const contextLines = 2

type note struct {
	ID       string   `json:"id"`
	File     string   `json:"file"`
	Start    int      `json:"start"`
	End      int      `json:"end"`
	Comment  string   `json:"comment"`
	Snapshot snapshot `json:"snapshot"`
}

type snapshot struct {
	Before   []string `json:"before"`
	Selected []string `json:"selected"`
	After    []string `json:"after"`
}

func newNote(root, storePath, location, comment string) (note, error) {
	var n note
	colon := strings.LastIndexByte(location, ':')
	if colon <= 0 {
		return n, fmt.Errorf("expected FILE:LINE or FILE:LINE-END, got %q", location)
	}
	first, last, hasEnd := strings.Cut(location[colon+1:], "-")
	if !hasEnd {
		last = first
	}
	start, startErr := strconv.Atoi(first)
	end, endErr := strconv.Atoi(last)
	if startErr != nil || endErr != nil || start < 1 || end < start {
		return n, fmt.Errorf("invalid inclusive line range in %q", location)
	}

	file, err := resolveFile(root, location[:colon])
	if err != nil {
		return n, err
	}
	if storeInfo, err := os.Stat(storePath); err == nil {
		if fileInfo, err := os.Stat(filepath.Join(root, file)); err == nil && os.SameFile(storeInfo, fileInfo) {
			return n, fmt.Errorf("the source file cannot also be the store")
		}
	}
	saved, err := readSnapshot(filepath.Join(root, file), start, end)
	if err != nil {
		return n, err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return n, fmt.Errorf("generate ID: %w", err)
	}
	return note{
		ID:       hex.EncodeToString(id[:]),
		File:     filepath.ToSlash(file),
		Start:    start,
		End:      end,
		Comment:  comment,
		Snapshot: saved,
	}, nil
}

func resolveFile(root, name string) (string, error) {
	if filepath.IsAbs(name) || filepath.VolumeName(name) != "" {
		return "", fmt.Errorf("FILE must be relative to the current directory: %q", name)
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, name))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	if !filepath.IsLocal(relative) {
		return "", fmt.Errorf("file is outside the current directory: %q", name)
	}
	return relative, nil
}

func readSnapshot(path string, start, end int) (snapshot, error) {
	info, err := os.Stat(path)
	if err != nil {
		return snapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return snapshot{}, fmt.Errorf("not a regular source file: %s", path)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return snapshot{}, err
	}
	if !utf8.Valid(content) {
		return snapshot{}, fmt.Errorf("source file is not UTF-8: %s", path)
	}
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") || text == "" {
		lines = lines[:len(lines)-1]
	}
	if end > len(lines) {
		return snapshot{}, fmt.Errorf("range %d-%d is outside %s (%d lines)", start, end, path, len(lines))
	}
	return snapshot{
		Before:   lines[max(0, start-1-contextLines) : start-1],
		Selected: lines[start-1 : end],
		After:    lines[end:min(len(lines), end+contextLines)],
	}, nil
}

func (n note) matches(root string) bool {
	file, err := resolveFile(root, filepath.FromSlash(n.File))
	if err != nil {
		return false
	}
	current, err := readSnapshot(filepath.Join(root, file), n.Start, n.End)
	return err == nil &&
		slices.Equal(current.Selected, n.Snapshot.Selected) &&
		slices.Equal(current.Before, n.Snapshot.Before) &&
		slices.Equal(current.After, n.Snapshot.After)
}
