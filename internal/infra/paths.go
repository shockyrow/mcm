package infra

import (
	"os"
	"path/filepath"
	"runtime"
)

type Paths struct {
	ConfigDir string
	DataDir   string
	CacheDir  string
}

func DefaultPaths() (Paths, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return Paths{}, err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return Paths{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Paths{}, err
	}
	var data string
	switch runtime.GOOS {
	case "windows":
		data = os.Getenv("LOCALAPPDATA")
		if data == "" {
			data = filepath.Join(home, "AppData", "Local")
		}
	case "darwin":
		data = filepath.Join(home, "Library", "Application Support")
	default:
		data = filepath.Join(home, ".local", "share")
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			data = xdg
		}
	}
	return Paths{
		ConfigDir: filepath.Join(config, "mcm"),
		DataDir:   filepath.Join(data, "mcm"),
		CacheDir:  filepath.Join(cache, "mcm"),
	}, nil
}

func (p Paths) ConfigFile() string { return filepath.Join(p.ConfigDir, "config.json") }

func (p Paths) ProjectData(projectID string) string {
	return filepath.Join(p.DataDir, "projects", projectID)
}

func EnsurePaths(p Paths) error {
	for _, dir := range []string{p.ConfigDir, p.DataDir, p.CacheDir, filepath.Join(p.DataDir, "projects")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}
