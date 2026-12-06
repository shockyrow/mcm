package templates

import (
	"embed"
	"io/fs"
	"path"
	"sort"
)

//go:embed defaults/*
var defaults embed.FS

func Read(name string) ([]byte, error) {
	return defaults.ReadFile(path.Join("defaults", name))
}

func Names() ([]string, error) {
	entries, err := fs.ReadDir(defaults, "defaults")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}
