package core

import (
	"archive/zip"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/shockyrow/mcm/internal/domain"
)

const (
	maxZipEntries       = 10000
	maxZipFileBytes     = int64(512 << 20) // 512 MiB per entry
	maxZipTotalBytes    = uint64(2 << 30)  // 2 GiB total uncompressed
	maxZipPathByteCount = 4096
)

type stagedZipEntry struct {
	rel       string
	staged    string
	kind      string
	mode      os.FileMode
	changed   bool
	protected bool
}

type stagedZip struct {
	tempDir string
	entries []stagedZipEntry
}

func validateZipName(name string) (string, error) {
	if name == "" || len(name) > maxZipPathByteCount || strings.ContainsRune(name, '\\') || strings.ContainsRune(name, '\x00') || strings.HasPrefix(name, "/") {
		return "", fmt.Errorf("unsafe ZIP entry path %q", name)
	}
	clean := path.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
		return "", fmt.Errorf("unsafe ZIP entry path %q", name)
	}
	if clean != name && clean+"/" != name {
		return "", fmt.Errorf("non-canonical ZIP entry path %q", name)
	}
	if len(clean) >= 2 && clean[1] == ':' {
		return "", fmt.Errorf("drive-qualified ZIP entry path %q is not allowed", name)
	}
	return clean, nil
}

func stripProjectWrapper(files []*zip.File, projectName string) (string, error) {
	if len(files) == 0 {
		return "", fmt.Errorf("ZIP archive contains no files")
	}
	common := ""
	for _, file := range files {
		name := strings.TrimSuffix(file.Name, "/")
		if name == "" {
			continue
		}
		first, rest, found := strings.Cut(name, "/")
		if !found || rest == "" {
			return "", nil
		}
		if common == "" {
			common = first
		} else if common != first {
			return "", nil
		}
	}
	// Only auto-strip a wrapper that exactly matches the current project folder
	// name. A single top-level source folder such as src/ must not be stripped.
	if common != "" && common == projectName {
		return common, nil
	}
	return "", nil
}

func classifyApplyPath(rel string, mode domain.WorkspaceMode) (kind string, protected bool, err error) {
	switch {
	case rel == ".mcm/project-map.md":
		return "project map", true, nil
	case rel == ".mcm/system-prompt.md":
		return "system prompt", true, nil
	case strings.HasPrefix(rel, ".mcm/files/") && strings.HasSuffix(rel, ".ctx.md"):
		return "file context", false, nil
	case strings.HasPrefix(rel, ".mcm/"):
		return "unsupported MCM metadata", false, fmt.Errorf("ZIP entry %q is not an allowed MCM output", rel)
	default:
		if mode == domain.ModeContextify || mode == domain.ModeRecontext {
			return "source file (context-only task)", true, nil
		}
		return "source file", false, nil
	}
}

func hashFile(path string) ([32]byte, error) {
	var zero [32]byte
	f, err := os.Open(path)
	if err != nil {
		return zero, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return zero, err
	}
	copy(zero[:], h.Sum(nil))
	return zero, nil
}

func isFlatDeliveryName(name string) bool {
	base := path.Base(name)
	separator := strings.Index(base, "__")
	if separator < 4 {
		return false
	}
	for _, r := range base[:separator] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (s *Service) stageZip(project domain.Project, workspace string, meta domain.WorkspaceMeta, zipPath string) (*stagedZip, error) {
	delivery, hasDelivery, err := readDeliveryManifest(workspace)
	if err != nil {
		return nil, err
	}
	flatNames := make(map[string]flatFileMapping)
	if hasDelivery {
		if delivery.ProjectID != project.ID || delivery.Workspace != meta.Name {
			return nil, fmt.Errorf("flat delivery manifest does not belong to the active project and workspace")
		}
		for _, mapping := range delivery.Files {
			if mapping.Name == "" {
				return nil, fmt.Errorf("flat delivery manifest contains an empty filename")
			}
			flatName, nameErr := validateZipName(mapping.Name)
			if nameErr != nil || flatName != mapping.Name || strings.ContainsRune(flatName, '/') || flatName == FlatManifestName {
				return nil, fmt.Errorf("invalid flattened filename %q in delivery manifest", mapping.Name)
			}
			if _, exists := flatNames[mapping.Name]; exists {
				return nil, fmt.Errorf("flat delivery manifest contains duplicate filename %q", mapping.Name)
			}
			if mapping.Writable {
				projectPath, pathErr := validateZipName(mapping.ProjectPath)
				if pathErr != nil || projectPath != mapping.ProjectPath || strings.HasSuffix(projectPath, "/") {
					return nil, fmt.Errorf("invalid destination %q in flat delivery manifest", mapping.ProjectPath)
				}
			}
			flatNames[mapping.Name] = mapping
		}
	}
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("open response ZIP: %w", err)
	}
	defer reader.Close()
	if len(reader.File) > maxZipEntries {
		return nil, fmt.Errorf("ZIP has too many entries (limit %d)", maxZipEntries)
	}
	files := make([]*zip.File, 0, len(reader.File))
	for _, file := range reader.File {
		if file.FileInfo().IsDir() || strings.HasSuffix(file.Name, "/") {
			continue
		}
		if !file.Mode().IsRegular() {
			return nil, fmt.Errorf("ZIP entry %q is not a regular file", file.Name)
		}
		files = append(files, file)
	}
	wrapper, err := stripProjectWrapper(files, filepath.Base(project.Root))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(s.paths.CacheDir, 0o755); err != nil {
		return nil, err
	}
	tempDir, err := os.MkdirTemp(s.paths.CacheDir, "apply-")
	if err != nil {
		return nil, err
	}
	staged := &stagedZip{tempDir: tempDir}
	cleanup := func(err error) (*stagedZip, error) {
		_ = os.RemoveAll(tempDir)
		return nil, err
	}
	seen := make(map[string]bool)
	var total uint64
	for index, file := range files {
		name, err := validateZipName(file.Name)
		if err != nil {
			return cleanup(err)
		}
		if wrapper != "" {
			prefix := wrapper + "/"
			if !strings.HasPrefix(name, prefix) {
				return cleanup(fmt.Errorf("inconsistent wrapper folder in ZIP entry %q", name))
			}
			name = strings.TrimPrefix(name, prefix)
			if name == "" {
				continue
			}
		}
		name, err = validateZipName(name)
		if err != nil {
			return cleanup(err)
		}
		// The manifest is handoff metadata, never a project file. Read-only
		// inputs (Task.md, 00_PROMPT.md, templates, and previous versions) are
		// likewise never candidates for applying.
		if name == FlatManifestName {
			continue
		}
		if mapping, ok := flatNames[name]; ok {
			if !mapping.Writable {
				continue
			}
			name = mapping.ProjectPath
		} else if hasDelivery && isFlatDeliveryName(name) {
			return cleanup(fmt.Errorf("ZIP contains unknown flattened filename %q; keep the exact filenames from the MCM bundle", name))
		}
		name, err = validateZipName(name)
		if err != nil {
			return cleanup(err)
		}
		if seen[name] {
			return cleanup(fmt.Errorf("ZIP contains duplicate path %q", name))
		}
		seen[name] = true
		if file.UncompressedSize64 > uint64(maxZipFileBytes) {
			return cleanup(fmt.Errorf("ZIP entry %q exceeds the %d MiB size limit", name, maxZipFileBytes>>20))
		}
		if total+file.UncompressedSize64 > maxZipTotalBytes {
			return cleanup(fmt.Errorf("ZIP exceeds the %d GiB total uncompressed size limit", maxZipTotalBytes>>30))
		}
		kind, protected, err := classifyApplyPath(name, meta.Mode)
		if err != nil {
			return cleanup(err)
		}
		target := filepath.Join(project.Root, filepath.FromSlash(name))
		if err := ensureNoSymlinkPath(project.Root, name, false); err != nil {
			return cleanup(err)
		}
		tmpPath := filepath.Join(tempDir, fmt.Sprintf("%06d", index))
		input, err := file.Open()
		if err != nil {
			return cleanup(err)
		}
		output, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err != nil {
			input.Close()
			return cleanup(err)
		}
		written, copyErr := io.Copy(output, io.LimitReader(input, maxZipFileBytes+1))
		closeInputErr := input.Close()
		closeOutputErr := output.Close()
		if copyErr != nil {
			return cleanup(copyErr)
		}
		if closeInputErr != nil {
			return cleanup(closeInputErr)
		}
		if closeOutputErr != nil {
			return cleanup(closeOutputErr)
		}
		if written > maxZipFileBytes {
			return cleanup(fmt.Errorf("ZIP entry %q exceeds the file size limit", name))
		}
		total += uint64(written)
		if total > maxZipTotalBytes {
			return cleanup(fmt.Errorf("ZIP exceeds the %d GiB total uncompressed size limit", maxZipTotalBytes>>30))
		}
		changed := true
		if _, err := os.Stat(target); err == nil {
			oldHash, hashErr := hashFile(target)
			if hashErr != nil {
				return cleanup(hashErr)
			}
			newHash, hashErr := hashFile(tmpPath)
			if hashErr != nil {
				return cleanup(hashErr)
			}
			changed = oldHash != newHash
		} else if !os.IsNotExist(err) {
			return cleanup(err)
		}
		mode := file.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		staged.entries = append(staged.entries, stagedZipEntry{rel: name, staged: tmpPath, kind: kind, mode: mode, changed: changed, protected: protected})
	}
	if len(staged.entries) == 0 {
		return cleanup(fmt.Errorf("ZIP archive contains no applicable files"))
	}
	paths := make([]string, 0, len(staged.entries))
	for _, entry := range staged.entries {
		paths = append(paths, entry.rel)
	}
	sort.Strings(paths)
	for i := 0; i+1 < len(paths); i++ {
		if strings.HasPrefix(paths[i+1], paths[i]+"/") {
			return cleanup(fmt.Errorf("ZIP contains conflicting file and directory paths %q and %q", paths[i], paths[i+1]))
		}
	}
	return staged, nil
}

func (s *Service) InspectZip(root, zipPath string) (domain.ApplyReport, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return domain.ApplyReport{}, err
	}
	workspace, meta, err := s.resolveWorkspace(project, "")
	if err != nil {
		return domain.ApplyReport{}, err
	}
	staged, err := s.stageZip(project, workspace, meta, zipPath)
	if err != nil {
		return domain.ApplyReport{}, err
	}
	defer os.RemoveAll(staged.tempDir)
	return summarizeStaged(staged), nil
}

func summarizeStaged(staged *stagedZip) domain.ApplyReport {
	report := domain.ApplyReport{}
	for _, entry := range staged.entries {
		report.Entries = append(report.Entries, domain.ApplyEntry{Path: entry.rel, Kind: entry.kind, Changed: entry.changed, Protected: entry.protected})
		if !entry.changed {
			report.Unchanged = append(report.Unchanged, entry.rel)
		}
		if entry.changed && entry.protected {
			report.HasProtected = true
			report.ProtectedCount++
		}
	}
	return report
}

func (s *Service) ApplyZip(root, zipPath string, includeProtected, dryRun bool) (domain.ApplyReport, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return domain.ApplyReport{}, err
	}
	workspace, meta, err := s.resolveWorkspace(project, "")
	if err != nil {
		return domain.ApplyReport{}, err
	}
	staged, err := s.stageZip(project, workspace, meta, zipPath)
	if err != nil {
		return domain.ApplyReport{}, err
	}
	defer os.RemoveAll(staged.tempDir)
	report := summarizeStaged(staged)
	if dryRun {
		return report, nil
	}
	for _, entry := range staged.entries {
		if !entry.changed {
			continue
		}
		if entry.protected && !includeProtected {
			rejected := filepath.Join(workspace, "rejected", filepath.FromSlash(entry.rel))
			if err := copyFile(entry.staged, rejected, 0o600); err != nil {
				return report, err
			}
			report.Skipped = append(report.Skipped, entry.rel)
			continue
		}
		destination := filepath.Join(project.Root, filepath.FromSlash(entry.rel))
		if err := ensureNoSymlinkPath(project.Root, entry.rel, false); err != nil {
			return report, err
		}
		if entry.kind == "source file" || entry.kind == "source file (context-only task)" {
			if _, err := os.Stat(destination); err == nil {
				backup := filepath.Join(workspace, "backup", filepath.FromSlash(entry.rel))
				if _, backupErr := os.Stat(backup); os.IsNotExist(backupErr) {
					if err := copyFile(destination, backup, 0o600); err != nil {
						return report, fmt.Errorf("back up %s before applying: %w", entry.rel, err)
					}
				} else if backupErr != nil {
					return report, backupErr
				}
			} else if !os.IsNotExist(err) {
				return report, err
			}
		}
		mode := entry.mode
		if info, statErr := os.Stat(destination); statErr == nil {
			if info.Mode().IsRegular() {
				mode = info.Mode().Perm()
			}
		} else if !os.IsNotExist(statErr) {
			return report, statErr
		}
		if err := copyFileAtomic(entry.staged, destination, mode); err != nil {
			return report, fmt.Errorf("apply %s: %w", entry.rel, err)
		}
		report.Applied = append(report.Applied, entry.rel)
		report.AppliedCount++
	}
	if len(report.Skipped) > 0 {
		report.RejectedDir = filepath.Join(workspace, "rejected")
	}
	return report, nil
}

func IsProtectedApplyConfirmation(report domain.ApplyReport) bool {
	return report.HasProtected && report.ProtectedCount > 0
}

func IsZipNotFound(err error) bool { return errors.Is(err, os.ErrNotExist) }
