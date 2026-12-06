package core

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/shockyrow/mcm/internal/domain"
)

func safeRelativePath(root, input string, requireExisting bool) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("empty path")
	}
	candidate := input
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(root, candidate)
	}
	abs, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("path %q is outside the project root", input)
	}
	if filepath.Clean(rel) != rel {
		return "", fmt.Errorf("invalid path %q", input)
	}
	slash := filepath.ToSlash(rel)
	if slash == ".mcm" || strings.HasPrefix(slash, ".mcm/") {
		return "", fmt.Errorf("%q is managed by MCM and cannot be tracked as a project file", input)
	}
	if strings.ContainsRune(slash, '\\') {
		return "", fmt.Errorf("invalid path %q", input)
	}
	if requireExisting {
		if err := ensureNoSymlinkPath(root, rel, true); err != nil {
			return "", err
		}
	}
	return slash, nil
}

// ensureNoSymlinkPath rejects symlinks in every existing component. This keeps
// project-relative paths from escaping the project through a symlink.
func ensureNoSymlinkPath(root, rel string, requireExisting bool) error {
	clean := filepath.Clean(filepath.FromSlash(rel))
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
		return fmt.Errorf("unsafe project-relative path %q", rel)
	}
	parts := strings.Split(clean, string(filepath.Separator))
	current := root
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			if requireExisting {
				return fmt.Errorf("project path %q does not exist", rel)
			}
			return nil
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing symlink in project path %q", rel)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return fmt.Errorf("parent component of %q is not a directory", rel)
		}
		if i == len(parts)-1 {
			if requireExisting && info.IsDir() {
				continue
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("project path %q is not a regular file", rel)
			}
		}
	}
	return nil
}

func collectProjectFiles(root string, inputs []string) ([]string, error) {
	var result []string
	for _, input := range inputs {
		candidate := input
		if !filepath.IsAbs(candidate) {
			candidate = filepath.Join(root, candidate)
		}
		abs, err := filepath.Abs(candidate)
		if err != nil {
			return nil, err
		}
		abs = filepath.Clean(abs)
		var rel string
		if abs == root {
			rel = "." // Explicitly adding the project root means track its eligible files.
		} else {
			rel, err = safeRelativePath(root, input, true)
			if err != nil {
				return nil, err
			}
			abs = filepath.Join(root, filepath.FromSlash(rel))
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			err = filepath.WalkDir(abs, func(path string, entry fs.DirEntry, walkErr error) error {
				if walkErr != nil {
					return walkErr
				}
				if path == abs {
					return nil
				}
				if entry.Type()&os.ModeSymlink != 0 {
					return fmt.Errorf("refusing symlink %s", path)
				}
				if entry.IsDir() {
					if ignoredTreeDirs[entry.Name()] || entry.Name() == ".mcm" {
						return filepath.SkipDir
					}
					return nil
				}
				if !entry.Type().IsRegular() {
					return nil
				}
				relPath, err := filepath.Rel(root, path)
				if err != nil {
					return err
				}
				result = append(result, filepath.ToSlash(relPath))
				return nil
			})
			if err != nil {
				return nil, err
			}
		} else if info.Mode().IsRegular() {
			result = append(result, rel)
		} else {
			return nil, fmt.Errorf("%q is not a regular file or directory", input)
		}
	}
	return normalizeUnique(result), nil
}

func (s *Service) AddFiles(root string, inputs []string) ([]string, int, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return nil, 0, err
	}
	workspace, _, err := s.resolveWorkspace(project, "")
	if err != nil {
		return nil, 0, err
	}
	paths, err := collectProjectFiles(project.Root, inputs)
	if err != nil {
		return nil, 0, err
	}
	manifest, err := readManifest(workspace)
	if err != nil {
		return nil, 0, err
	}
	before := make(map[string]bool, len(manifest.Files))
	for _, p := range manifest.Files {
		before[p] = true
	}
	manifest.Files = normalizeUnique(append(manifest.Files, paths...))
	if err := writeJSONAtomic(filepath.Join(workspace, "manifest.json"), manifest, 0o644); err != nil {
		return nil, 0, err
	}
	added := make([]string, 0, len(paths))
	for _, p := range paths {
		if !before[p] {
			added = append(added, p)
		}
	}
	report, err := s.EstimateTokens(root, "", 0)
	if err != nil {
		return added, 0, err
	}
	return added, report.Tokens, nil
}

func (s *Service) RemoveFiles(root string, inputs []string) ([]string, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return nil, err
	}
	workspace, _, err := s.resolveWorkspace(project, "")
	if err != nil {
		return nil, err
	}
	manifest, err := readManifest(workspace)
	if err != nil {
		return nil, err
	}
	remove := make(map[string]bool)
	for _, input := range inputs {
		// A path may already have been deleted, so validate its lexical scope only.
		candidate, err := safeRelativePath(project.Root, input, false)
		if err != nil {
			return nil, err
		}
		remove[candidate] = true
	}
	var kept, removed []string
	for _, p := range manifest.Files {
		match := remove[p]
		for prefix := range remove {
			if strings.HasPrefix(p, strings.TrimSuffix(prefix, "/")+"/") {
				match = true
			}
		}
		if match {
			removed = append(removed, p)
		} else {
			kept = append(kept, p)
		}
	}
	manifest.Files = kept
	if err := writeJSONAtomic(filepath.Join(workspace, "manifest.json"), manifest, 0o644); err != nil {
		return nil, err
	}
	sort.Strings(removed)
	return removed, nil
}

func (s *Service) Contextify(root string, inputs []string, update, noEdit bool) (domain.WorkspaceMeta, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	files, err := collectProjectFiles(project.Root, inputs)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if len(files) == 0 {
		return domain.WorkspaceMeta{}, fmt.Errorf("no regular project files were selected")
	}
	mode := domain.ModeContextify
	templateName := "task-contextify.md"
	name := "contextify"
	if update {
		mode = domain.ModeRecontext
		templateName = "task-recontext.md"
		name = "recontext"
	}
	content, err := os.ReadFile(filepath.Join(project.Root, ".mcm", "templates", templateName))
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	task := string(content) + "\n\n## Selected project files\n\n"
	for _, file := range files {
		task += "- `" + file + "`\n"
	}
	meta, err := s.createWorkspace(project, timestampName(name), mode, task, files)
	if err != nil {
		return meta, err
	}
	if !noEdit {
		if err := s.EditTask(root, meta.Name); err != nil {
			return meta, err
		}
	}
	return meta, nil
}

type FileStatus struct {
	Path       string
	HasContext bool
	Exists     bool
}

type Status struct {
	ProjectID string
	Workspace domain.WorkspaceMeta
	Files     []FileStatus
	Tokens    int
}

func (s *Service) GetStatus(root string) (Status, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return Status{}, err
	}
	workspace, meta, err := s.resolveWorkspace(project, "")
	if err != nil {
		return Status{ProjectID: project.ID}, err
	}
	manifest, err := readManifest(workspace)
	if err != nil {
		return Status{}, err
	}
	status := Status{ProjectID: project.ID, Workspace: meta}
	for _, path := range manifest.Files {
		_, err := os.Stat(filepath.Join(project.Root, filepath.FromSlash(path)))
		contextPath := filepath.Join(project.Root, ".mcm", "files", filepath.FromSlash(path)+".ctx.md")
		_, contextErr := os.Stat(contextPath)
		status.Files = append(status.Files, FileStatus{Path: path, Exists: err == nil, HasContext: contextErr == nil})
	}
	report, err := s.EstimateTokens(root, "", 0)
	if err == nil {
		status.Tokens = report.Tokens
	}
	return status, nil
}
