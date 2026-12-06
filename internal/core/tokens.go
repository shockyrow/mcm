package core

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"unicode/utf8"

	"github.com/shockyrow/mcm/internal/domain"
)

func estimateString(text string) (int, int) {
	chars := utf8.RuneCountInString(text)
	return chars, (chars + 3) / 4
}

func addTokenFile(report *domain.TokenReport, label, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// Count Unicode code points as a stream so large text files are not
	// loaded entirely into memory just to estimate their token cost. Prompt
	// delivery Base64-encodes binary/non-UTF-8 files, so on the first invalid
	// UTF-8 byte we can use the file size to estimate that encoded content.
	info, err := file.Stat()
	if err != nil {
		return err
	}
	reader := bufio.NewReaderSize(file, 64*1024)
	chars := 0
	binary := false
	for {
		r, size, readErr := reader.ReadRune()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return readErr
		}
		if r == 0 || (r == utf8.RuneError && size == 1) {
			binary = true
			break
		}
		chars++
	}
	if binary {
		if info.Size() > int64(^uint(0)>>1) {
			return fmt.Errorf("file %s is too large to estimate", path)
		}
		chars = base64.StdEncoding.EncodedLen(int(info.Size()))
	}
	tokens := (chars + 3) / 4
	report.Items = append(report.Items, domain.TokenItem{Path: label, Chars: chars, Tokens: tokens})
	report.Chars += chars
	report.Tokens += tokens
	return nil
}

func (s *Service) EstimateTokens(root, name string, budget int) (domain.TokenReport, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return domain.TokenReport{}, err
	}
	workspace, meta, err := s.resolveWorkspace(project, name)
	if err != nil {
		return domain.TokenReport{}, err
	}
	manifest, err := readManifest(workspace)
	if err != nil {
		return domain.TokenReport{}, err
	}
	if budget <= 0 {
		cfg, cfgErr := s.Config()
		if cfgErr == nil {
			budget = cfg.TokenBudget
		}
	}
	report := domain.TokenReport{Workspace: meta.Name, Budget: budget}
	base := []struct{ label, path string }{
		{"00_PROMPT.md", filepath.Join(project.Root, ".mcm", "templates", "00_PROMPT.md")},
		{"Task.md", filepath.Join(workspace, "Task.md")},
		{"project-map.md", filepath.Join(project.Root, ".mcm", "project-map.md")},
		{"system-prompt.md", filepath.Join(project.Root, ".mcm", "system-prompt.md")},
	}
	for _, item := range base {
		if err := addTokenFile(&report, item.label, item.path); err != nil && !os.IsNotExist(err) {
			return report, err
		}
	}
	if meta.Mode == "contextify" || meta.Mode == "recontext" {
		if err := addTokenFile(&report, ".mcm/file-context.template.md", filepath.Join(project.Root, ".mcm", "file-context.template.md")); err != nil {
			return report, err
		}
	}
	for _, rel := range manifest.Files {
		if err := ensureNoSymlinkPath(project.Root, rel, true); err != nil {
			return report, err
		}
		if err := addTokenFile(&report, "files/"+rel, filepath.Join(project.Root, filepath.FromSlash(rel))); err != nil {
			return report, fmt.Errorf("read tracked file %q: %w", rel, err)
		}
		ctxPath := filepath.Join(project.Root, ".mcm", "files", filepath.FromSlash(rel)+".ctx.md")
		if err := addTokenFile(&report, ".mcm/files/"+rel+".ctx.md", ctxPath); err != nil && !os.IsNotExist(err) {
			return report, err
		}
	}
	if meta.Mode == "fix" {
		for _, rel := range manifest.Files {
			backup := filepath.Join(workspace, "backup", filepath.FromSlash(rel))
			if err := addTokenFile(&report, "previous_working/"+rel, backup); err != nil && !os.IsNotExist(err) {
				return report, err
			}
		}
	}
	sort.Slice(report.Items, func(i, j int) bool {
		if report.Items[i].Tokens == report.Items[j].Tokens {
			return report.Items[i].Path < report.Items[j].Path
		}
		return report.Items[i].Tokens > report.Items[j].Tokens
	})
	return report, nil
}
