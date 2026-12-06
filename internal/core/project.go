package core

import (
	"crypto/rand"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/shockyrow/mcm/internal/domain"
	"github.com/shockyrow/mcm/internal/templates"
)

func newProjectID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func (s *Service) InitProject(root string, noWorkspace bool) (domain.WorkspaceMeta, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	mcmDir := filepath.Join(abs, ".mcm")
	if _, err := os.Stat(mcmDir); err == nil {
		return domain.WorkspaceMeta{}, fmt.Errorf("%s already contains a .mcm directory", abs)
	} else if !os.IsNotExist(err) {
		return domain.WorkspaceMeta{}, err
	}
	if err := os.MkdirAll(filepath.Join(mcmDir, "files"), 0o755); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if err := os.MkdirAll(filepath.Join(mcmDir, "templates"), 0o755); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	id, err := newProjectID()
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if err := os.WriteFile(filepath.Join(mcmDir, ".project-id"), []byte(id+"\n"), 0o644); err != nil {
		return domain.WorkspaceMeta{}, err
	}

	names, err := templates.Names()
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	for _, name := range names {
		data, err := templates.Read(name)
		if err != nil {
			return domain.WorkspaceMeta{}, err
		}
		destination := filepath.Join(mcmDir, "templates", name)
		if name == "project-map.md" || name == "system-prompt.md" || name == "file-context.template.md" {
			destination = filepath.Join(mcmDir, name)
		}
		if err := writeFileAtomic(destination, data, 0o644); err != nil {
			return domain.WorkspaceMeta{}, err
		}
	}

	project := domain.Project{Root: abs, ID: id}
	if err := s.ensureProjectStorage(project); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if noWorkspace {
		return domain.WorkspaceMeta{}, nil
	}
	tree, err := BuildProjectTree(abs)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	taskTemplate, err := os.ReadFile(filepath.Join(mcmDir, "templates", "task-bootstrap.md"))
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	taskText := strings.ReplaceAll(string(taskTemplate), "{{PROJECT_TREE}}", tree)
	meta, err := s.createWorkspace(project, "bootstrap", domain.ModeBootstrap, taskText, nil)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	return meta, nil
}

func (s *Service) ensureProjectStorage(project domain.Project) error {
	for _, dir := range []string{s.workspacesDir(project), s.archiveDir(project)} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

var ignoredTreeDirs = map[string]bool{
	".git": true, ".mcm": true, ".hg": true, ".svn": true,
	"node_modules": true, "vendor": true, "dist": true, "build": true,
	"target": true, ".next": true, ".nuxt": true, ".cache": true,
	"coverage": true, "__pycache__": true, ".idea": true, ".vscode": true,
}

func BuildProjectTree(root string) (string, error) {
	var lines []string
	count := 0
	const maxEntries = 10000
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if entry.IsDir() && ignoredTreeDirs[entry.Name()] {
			return filepath.SkipDir
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		count++
		if count > maxEntries {
			return filepath.SkipAll
		}
		depth := strings.Count(filepath.ToSlash(rel), "/")
		prefix := strings.Repeat("  ", depth)
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		lines = append(lines, prefix+name)
		return nil
	})
	if err != nil {
		return "", err
	}
	if count > maxEntries {
		lines = append(lines, "... (tree truncated at 10,000 entries)")
	}
	return strings.Join(lines, "\n"), nil
}

func (s *Service) ResetTemplates(root string, names []string) ([]string, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return nil, err
	}
	all, err := templates.Names()
	if err != nil {
		return nil, err
	}
	if len(names) == 0 {
		names = all
	}
	valid := make(map[string]bool, len(all))
	for _, name := range all {
		valid[name] = true
	}
	reset := make([]string, 0, len(names))
	for _, name := range names {
		if !valid[name] {
			return nil, fmt.Errorf("unknown template %q", name)
		}
		data, err := templates.Read(name)
		if err != nil {
			return nil, err
		}
		destination := filepath.Join(project.Root, ".mcm", "templates", name)
		if name == "project-map.md" || name == "system-prompt.md" || name == "file-context.template.md" {
			destination = filepath.Join(project.Root, ".mcm", name)
		}
		if err := writeFileAtomic(destination, data, 0o644); err != nil {
			return nil, err
		}
		reset = append(reset, name)
	}
	sort.Strings(reset)
	return reset, nil
}

func (s *Service) ProjectInfo(root string) (domain.Project, error) {
	return s.loadProject(root)
}

func timestampName(prefix string) string {
	return prefix + "-" + time.Now().Format("20060102-150405")
}
