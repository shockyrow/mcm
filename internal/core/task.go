package core

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/shockyrow/mcm/internal/domain"
)

func safeTaskName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return timestampName("task"), nil
	}
	name = strings.ToLower(name)
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		valid := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9')
		if valid {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	result := strings.Trim(b.String(), "-")
	if result == "" || result == "." || result == ".." {
		return "", fmt.Errorf("task name must contain letters or numbers")
	}
	return result, nil
}

func (s *Service) createWorkspace(project domain.Project, requestedName string, mode domain.WorkspaceMode, taskText string, files []string) (domain.WorkspaceMeta, error) {
	if err := s.ensureProjectStorage(project); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	name, err := safeTaskName(requestedName)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	base := name
	for n := 2; ; n++ {
		if _, err := os.Stat(s.workspaceDir(project, name)); os.IsNotExist(err) {
			break
		} else if err != nil {
			return domain.WorkspaceMeta{}, err
		}
		name = fmt.Sprintf("%s-%d", base, n)
	}
	meta := domain.WorkspaceMeta{Name: name, Mode: mode, CreatedAt: time.Now().UTC()}
	manifest := domain.Manifest{Version: 1, Files: normalizeUnique(files)}
	workspace := s.workspaceDir(project, name)
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if err := writeJSONAtomic(filepath.Join(workspace, "meta.json"), meta, 0o644); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if err := writeJSONAtomic(filepath.Join(workspace, "manifest.json"), manifest, 0o644); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if err := os.WriteFile(filepath.Join(workspace, "Task.md"), []byte(taskText), 0o644); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if err := s.setActive(project, name); err != nil {
		return domain.WorkspaceMeta{}, err
	}
	return meta, nil
}

func normalizeUnique(paths []string) []string {
	set := make(map[string]struct{}, len(paths))
	for _, p := range paths {
		set[filepath.ToSlash(filepath.Clean(filepath.FromSlash(p)))] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for p := range set {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func (s *Service) setActive(project domain.Project, name string) error {
	return writeFileAtomic(filepath.Join(s.projectData(project), "active"), []byte(name+"\n"), 0o644)
}

func (s *Service) ActiveName(project domain.Project) (string, error) {
	b, err := os.ReadFile(filepath.Join(s.projectData(project), "active"))
	if os.IsNotExist(err) {
		return "", ErrNoActiveWorkspace
	}
	if err != nil {
		return "", err
	}
	name := strings.TrimSpace(string(b))
	if name == "" {
		return "", ErrNoActiveWorkspace
	}
	return name, nil
}

func (s *Service) resolveWorkspace(project domain.Project, name string) (string, domain.WorkspaceMeta, error) {
	if strings.TrimSpace(name) == "" {
		active, err := s.ActiveName(project)
		if err != nil {
			return "", domain.WorkspaceMeta{}, err
		}
		name = active
	}
	clean, err := safeTaskName(name)
	if err != nil {
		return "", domain.WorkspaceMeta{}, err
	}
	dir := s.workspaceDir(project, clean)
	var meta domain.WorkspaceMeta
	b, err := os.ReadFile(filepath.Join(dir, "meta.json"))
	if err != nil {
		return "", meta, fmt.Errorf("workspace %q not found: %w", clean, err)
	}
	if err := json.Unmarshal(b, &meta); err != nil {
		return "", meta, fmt.Errorf("read workspace metadata: %w", err)
	}
	meta.Name = clean
	return dir, meta, nil
}

func readManifest(workspace string) (domain.Manifest, error) {
	var manifest domain.Manifest
	b, err := os.ReadFile(filepath.Join(workspace, "manifest.json"))
	if err != nil {
		return manifest, err
	}
	if err := json.Unmarshal(b, &manifest); err != nil {
		return manifest, err
	}
	if manifest.Version == 0 {
		manifest.Version = 1
	}
	manifest.Files = normalizeUnique(manifest.Files)
	return manifest, nil
}

func (s *Service) CreateTask(root, name string, noEdit bool) (domain.WorkspaceMeta, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	meta, err := s.createWorkspace(project, name, domain.ModeStandard, "", nil)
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

func (s *Service) ListTasks(root string, archived bool) ([]domain.WorkspaceMeta, string, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return nil, "", err
	}
	dir := s.workspacesDir(project)
	if archived {
		dir = s.archiveDir(project)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, "", err
	}
	active, _ := s.ActiveName(project)
	metas := make([]domain.WorkspaceMeta, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		var meta domain.WorkspaceMeta
		b, err := os.ReadFile(filepath.Join(dir, entry.Name(), "meta.json"))
		if err != nil {
			continue
		}
		if json.Unmarshal(b, &meta) == nil {
			meta.Name = entry.Name()
			metas = append(metas, meta)
		}
	}
	sort.Slice(metas, func(i, j int) bool { return metas[i].CreatedAt.After(metas[j].CreatedAt) })
	return metas, active, nil
}

func (s *Service) SwitchTask(root, name string) error {
	project, err := s.loadProject(root)
	if err != nil {
		return err
	}
	_, meta, err := s.resolveWorkspace(project, name)
	if err != nil {
		return err
	}
	return s.setActive(project, meta.Name)
}

func (s *Service) EditTask(root, name string) error {
	project, err := s.loadProject(root)
	if err != nil {
		return err
	}
	dir, _, err := s.resolveWorkspace(project, name)
	if err != nil {
		return err
	}
	cfg, err := s.Config()
	if err != nil {
		return err
	}
	return s.launcher.Edit(cfg.Editor, filepath.Join(dir, "Task.md"))
}

func (s *Service) CompleteTask(root, name string) (string, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return "", err
	}
	dir, meta, err := s.resolveWorkspace(project, name)
	if err != nil {
		return "", err
	}
	destination := filepath.Join(s.archiveDir(project), meta.Name)
	if _, err := os.Stat(destination); err == nil {
		return "", fmt.Errorf("archive already contains task %q", meta.Name)
	}
	if err := os.Rename(dir, destination); err != nil {
		return "", err
	}
	active, _ := s.ActiveName(project)
	if active == meta.Name {
		_ = os.Remove(filepath.Join(s.projectData(project), "active"))
	}
	return destination, nil
}

func parseRetentionDuration(value string) (time.Duration, error) {
	value = strings.TrimSpace(value)
	if strings.HasSuffix(value, "d") {
		days, err := time.ParseDuration(strings.TrimSuffix(value, "d") + "h")
		if err != nil || days <= 0 {
			return 0, fmt.Errorf("invalid duration %q", value)
		}
		return days * 24, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return 0, fmt.Errorf("invalid duration %q", value)
	}
	return d, nil
}

func (s *Service) CleanArchive(root string, keep int, olderThan string) ([]string, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return nil, err
	}
	if keep < 0 {
		return nil, fmt.Errorf("--keep cannot be negative")
	}
	var age time.Duration
	if olderThan != "" {
		age, err = parseRetentionDuration(olderThan)
		if err != nil {
			return nil, err
		}
	}
	entries, err := os.ReadDir(s.archiveDir(project))
	if err != nil {
		return nil, err
	}
	type archived struct {
		name string
		when time.Time
	}
	items := make([]archived, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		var meta domain.WorkspaceMeta
		b, err := os.ReadFile(filepath.Join(s.archiveDir(project), entry.Name(), "meta.json"))
		if err != nil || json.Unmarshal(b, &meta) != nil {
			info, statErr := entry.Info()
			if statErr != nil {
				continue
			}
			items = append(items, archived{entry.Name(), info.ModTime()})
		} else {
			items = append(items, archived{entry.Name(), meta.CreatedAt})
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].when.After(items[j].when) })
	cutoff := time.Now().Add(-age)
	var removed []string
	for i, item := range items {
		deleteByAge := age > 0 && item.when.Before(cutoff)
		deleteByCount := keep > 0 && i >= keep
		if deleteByAge || deleteByCount {
			path := filepath.Join(s.archiveDir(project), item.name)
			if err := os.RemoveAll(path); err != nil {
				return removed, err
			}
			removed = append(removed, item.name)
		}
	}
	return removed, nil
}

func copyDirectory(source, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(destination, 0o755)
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to copy symlink %s", path)
		}
		target := filepath.Join(destination, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target, 0o644)
	})
}

func (s *Service) CreateFixTask(root, sourceTask string, noEdit bool) (domain.WorkspaceMeta, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	if strings.TrimSpace(sourceTask) == "" {
		sourceTask, err = s.ActiveName(project)
		if err != nil {
			return domain.WorkspaceMeta{}, err
		}
	}
	sourceTask, err = safeTaskName(sourceTask)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	sourceDir, sourceMeta, err := s.resolveWorkspace(project, sourceTask)
	if err != nil {
		// A completed task may already be archived.
		archivedDir := filepath.Join(s.archiveDir(project), sourceTask)
		b, readErr := os.ReadFile(filepath.Join(archivedDir, "meta.json"))
		if readErr != nil || json.Unmarshal(b, &sourceMeta) != nil {
			return domain.WorkspaceMeta{}, err
		}
		sourceMeta.Name = sourceTask
		sourceDir = archivedDir
	}
	backupDir := filepath.Join(sourceDir, "backup")
	if info, err := os.Stat(backupDir); err != nil || !info.IsDir() {
		return domain.WorkspaceMeta{}, fmt.Errorf("task %q has no pre-apply backups; nothing is available to compare", sourceMeta.Name)
	}
	manifest, err := readManifest(sourceDir)
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	originalTask, _ := os.ReadFile(filepath.Join(sourceDir, "Task.md"))
	template, err := os.ReadFile(filepath.Join(project.Root, ".mcm", "templates", "task-fix.md"))
	if err != nil {
		return domain.WorkspaceMeta{}, err
	}
	task := string(template) + "\n\n## Original task\n\n" + string(originalTask)
	meta, err := s.createWorkspace(project, sourceMeta.Name+"-fix", domain.ModeFix, task, manifest.Files)
	if err != nil {
		return meta, err
	}
	meta.SourceTask = sourceMeta.Name
	fixDir := s.workspaceDir(project, meta.Name)
	if err := writeJSONAtomic(filepath.Join(fixDir, "meta.json"), meta, 0o644); err != nil {
		return meta, err
	}
	if err := copyDirectory(backupDir, filepath.Join(fixDir, "backup")); err != nil {
		return meta, err
	}
	if !noEdit {
		if err := s.EditTask(root, meta.Name); err != nil {
			return meta, err
		}
	}
	return meta, nil
}
