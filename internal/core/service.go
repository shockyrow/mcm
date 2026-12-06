package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/shockyrow/mcm/internal/domain"
	"github.com/shockyrow/mcm/internal/infra"
)

var ErrNoActiveWorkspace = errors.New("there is no active workspace")

type Service struct {
	paths    infra.Paths
	launcher infra.Launcher
}

func NewService(paths infra.Paths, launcher infra.Launcher) *Service {
	if launcher == nil {
		launcher = infra.NewOSLauncher()
	}
	return &Service{paths: paths, launcher: launcher}
}

func (s *Service) Paths() infra.Paths { return s.paths }

func (s *Service) Setup(cfg domain.Config) error {
	if err := infra.EnsurePaths(s.paths); err != nil {
		return fmt.Errorf("create MCM directories: %w", err)
	}
	configPath := s.paths.ConfigFile()
	if _, err := os.Stat(configPath); errors.Is(err, os.ErrNotExist) {
		if cfg.TokenBudget == 0 {
			cfg.TokenBudget = 32000
		}
		return writeJSONAtomic(configPath, cfg, 0o600)
	} else if err != nil {
		return err
	}
	return nil
}

func (s *Service) Config() (domain.Config, error) {
	var cfg domain.Config
	b, err := os.ReadFile(s.paths.ConfigFile())
	if errors.Is(err, os.ErrNotExist) {
		cfg.TokenBudget = 32000
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, fmt.Errorf("decode config: %w", err)
	}
	if cfg.TokenBudget <= 0 {
		cfg.TokenBudget = 32000
	}
	return cfg, nil
}

func (s *Service) SetConfig(key, value string) (domain.Config, error) {
	cfg, err := s.Config()
	if err != nil {
		return cfg, err
	}
	switch key {
	case "editor":
		cfg.Editor = value
	case "file_manager":
		cfg.FileManager = value
	case "token_budget":
		n, err := strconv.Atoi(value)
		if err != nil || n <= 0 {
			return cfg, fmt.Errorf("token_budget must be a positive integer")
		}
		cfg.TokenBudget = n
	default:
		return cfg, fmt.Errorf("unknown config key %q (valid: editor, file_manager, token_budget)", key)
	}
	if err := infra.EnsurePaths(s.paths); err != nil {
		return cfg, err
	}
	return cfg, writeJSONAtomic(s.paths.ConfigFile(), cfg, 0o600)
}

func (s *Service) projectData(project domain.Project) string {
	return s.paths.ProjectData(project.ID)
}

func (s *Service) workspacesDir(project domain.Project) string {
	return filepath.Join(s.projectData(project), "workspaces")
}

func (s *Service) archiveDir(project domain.Project) string {
	return filepath.Join(s.projectData(project), "archive")
}

func (s *Service) workspaceDir(project domain.Project, name string) string {
	return filepath.Join(s.workspacesDir(project), name)
}

func validProjectID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i, r := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func (s *Service) loadProject(root string) (domain.Project, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return domain.Project{}, err
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(filepath.Join(abs, ".mcm"))
	if err != nil || !info.IsDir() {
		return domain.Project{}, fmt.Errorf("%s is not an initialized MCM project (run `mcm init` first)", abs)
	}
	idBytes, err := os.ReadFile(filepath.Join(abs, ".mcm", ".project-id"))
	if err != nil {
		return domain.Project{}, fmt.Errorf("read project ID: %w", err)
	}
	id := strings.TrimSpace(string(idBytes))
	if !validProjectID(id) {
		return domain.Project{}, fmt.Errorf("invalid .mcm/.project-id (expected a UUID)")
	}
	return domain.Project{Root: abs, ID: id}, nil
}

func FindProjectRoot(start string) (string, error) {
	current, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if info, err := os.Stat(filepath.Join(current, ".mcm", ".project-id")); err == nil && !info.IsDir() {
			return current, nil
		}
		parent := filepath.Dir(current)
		if parent == current {
			return "", fmt.Errorf("no MCM project found from %s (run `mcm init` in the project root)", start)
		}
		current = parent
	}
}

func (s *Service) projectFromCurrentDir() (domain.Project, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return domain.Project{}, err
	}
	root, err := FindProjectRoot(cwd)
	if err != nil {
		return domain.Project{}, err
	}
	return s.loadProject(root)
}

func writeJSONAtomic(path string, value any, mode os.FileMode) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'), mode)
}

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".mcm-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
