// Package manifest models the launcher manifest format (spec §9, §16, §17).
//
// The launcher never generates manifests; it only consumes them. The manifest
// is the source of truth for which files belong to an installed build and
// their expected SHA256 sums (§14).
package manifest

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// FileEntry is a single file in a manifest (spec §9).
type FileEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest describes one release channel build (spec §9, §17).
type Manifest struct {
	Version string      `json:"version"`
	Channel string      `json:"channel"`
	Files   []FileEntry `json:"files"`
}

// LoadJSON parses a manifest document from a reader.
func LoadJSON(r io.Reader) (Manifest, error) {
	var m Manifest
	if err := json.NewDecoder(r).Decode(&m); err != nil {
		return Manifest{}, fmt.Errorf("decode manifest: %w", err)
	}
	return m, nil
}

// LoadFile reads and parses a manifest from disk.
func LoadFile(path string) (Manifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return Manifest{}, fmt.Errorf("open manifest: %w", err)
	}
	defer f.Close()
	return LoadJSON(f)
}

// Validate checks the manifest is internally consistent.
func (m Manifest) Validate() error {
	if m.Version == "" {
		return fmt.Errorf("manifest missing version")
	}
	if m.Channel == "" {
		return fmt.Errorf("manifest missing channel")
	}
	seen := make(map[string]struct{}, len(m.Files))
	for _, f := range m.Files {
		if f.Path == "" {
			return fmt.Errorf("file entry missing path")
		}
		if f.SHA256 == "" {
			return fmt.Errorf("file %q missing sha256", f.Path)
		}
		if _, dup := seen[f.Path]; dup {
			return fmt.Errorf("duplicate file entry %q", f.Path)
		}
		seen[f.Path] = struct{}{}
	}
	return nil
}

// TotalSize returns the summed size of all files.
func (m Manifest) TotalSize() int64 {
	var total int64
	for _, f := range m.Files {
		total += f.Size
	}
	return total
}

// Entry returns the manifest entry for path, if present.
func (m Manifest) Entry(path string) (FileEntry, bool) {
	for _, f := range m.Files {
		if f.Path == path {
			return f, true
		}
	}
	return FileEntry{}, false
}
