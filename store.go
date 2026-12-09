package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Keep the on-disk format identifier stable across CLI renames.
const storeFormat = "kib-v1"

var errStoreMissing = errors.New("notes file not found")

type store struct {
	Format string `json:"format"`
	Notes  []note `json:"notes"`
}

func loadStore(path string) (store, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return store{}, fmt.Errorf("%w: %s", errStoreMissing, path)
	}
	if err != nil {
		return store{}, err
	}
	if !info.Mode().IsRegular() {
		return store{}, fmt.Errorf("store must be a regular file, not a symlink: %s", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return store{}, err
	}
	var data store
	if err := json.Unmarshal(raw, &data); err != nil {
		return store{}, fmt.Errorf("invalid JSON store %s: %w", path, err)
	}
	if data.Format != storeFormat || data.Notes == nil {
		return store{}, fmt.Errorf("not a Gadfly store: %s", path)
	}
	ids := make(map[string]bool)
	for _, n := range data.Notes {
		if n.ID == "" || ids[n.ID] || n.File == "" || n.Start < 1 || n.End < n.Start ||
			len(n.Snapshot.Selected) != n.End-n.Start+1 ||
			n.Snapshot.Before == nil || n.Snapshot.After == nil {
			return store{}, fmt.Errorf("invalid note in store %s: %q", path, n.ID)
		}
		ids[n.ID] = true
	}
	return data, nil
}

func saveStore(path string, data store) error {
	// Stage the replacement in the same directory as the destination.
	temp, err := os.CreateTemp(filepath.Dir(path), ".gadfly-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	encoder := json.NewEncoder(temp)
	encoder.SetIndent("", "  ")
	writeErr := encoder.Encode(data)
	closeErr := temp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), path)
}
