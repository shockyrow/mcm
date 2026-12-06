package core

import (
	"archive/zip"
	"bufio"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/shockyrow/mcm/internal/domain"
)

const (
	FlatManifestName = "MCM-MANIFEST.json"
	flatManifestFile = "delivery-manifest.json"
)

type flatFileMapping struct {
	Name        string `json:"name"`
	ProjectPath string `json:"project_path,omitempty"`
	Role        string `json:"role"`
	Writable    bool   `json:"writable"`
}

type deliveryManifest struct {
	Version   int               `json:"version"`
	Format    string            `json:"format"`
	ProjectID string            `json:"project_id"`
	Workspace string            `json:"workspace"`
	Files     []flatFileMapping `json:"files"`
}

func copyFile(source, destination string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	output, err := os.OpenFile(destination, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(output, input)
	closeErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

func copyFileAtomic(source, destination string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(destination), ".mcm-apply-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := io.Copy(tmp, input); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, destination)
}

// PackBundle creates the traditional nested-folder bundle. It remains available
// as the explicit "tree" delivery format.
func (s *Service) PackBundle(root, name string) (string, error) {
	project, err := s.loadProject(root)
	if err != nil {
		return "", err
	}
	workspace, meta, err := s.resolveWorkspace(project, name)
	if err != nil {
		return "", err
	}
	manifest, err := readManifest(workspace)
	if err != nil {
		return "", err
	}
	bundle := filepath.Join(workspace, "bundle")
	if err := os.RemoveAll(bundle); err != nil {
		return "", err
	}
	if err := os.MkdirAll(bundle, 0o755); err != nil {
		return "", err
	}
	copyRequired := []struct{ src, dst string }{
		{filepath.Join(project.Root, ".mcm", "templates", "00_PROMPT.md"), filepath.Join(bundle, "00_PROMPT.md")},
		{filepath.Join(workspace, "Task.md"), filepath.Join(bundle, "Task.md")},
		{filepath.Join(project.Root, ".mcm", "project-map.md"), filepath.Join(bundle, "project-map.md")},
		{filepath.Join(project.Root, ".mcm", "system-prompt.md"), filepath.Join(bundle, "system-prompt.md")},
	}
	for _, item := range copyRequired {
		if err := copyFile(item.src, item.dst, 0o644); err != nil {
			return "", fmt.Errorf("pack %s: %w", item.src, err)
		}
	}
	if meta.Mode == domain.ModeContextify || meta.Mode == domain.ModeRecontext {
		template := filepath.Join(project.Root, ".mcm", "file-context.template.md")
		if err := copyFile(template, filepath.Join(bundle, ".mcm", "file-context.template.md"), 0o644); err != nil {
			return "", err
		}
	}
	for _, rel := range manifest.Files {
		if err := ensureNoSymlinkPath(project.Root, rel, true); err != nil {
			return "", err
		}
		source := filepath.Join(project.Root, filepath.FromSlash(rel))
		if err := copyFile(source, filepath.Join(bundle, "files", filepath.FromSlash(rel)), 0o644); err != nil {
			return "", fmt.Errorf("pack tracked file %q: %w", rel, err)
		}
		contextRel := filepath.Join(".mcm", "files", filepath.FromSlash(rel)+".ctx.md")
		contextSource := filepath.Join(project.Root, contextRel)
		if _, err := os.Stat(contextSource); err == nil {
			if err := copyFile(contextSource, filepath.Join(bundle, contextRel), 0o644); err != nil {
				return "", err
			}
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	if meta.Mode == domain.ModeFix {
		for _, rel := range manifest.Files {
			previous := filepath.Join(workspace, "backup", filepath.FromSlash(rel))
			if _, err := os.Stat(previous); err == nil {
				if err := copyFile(previous, filepath.Join(bundle, "previous_working", filepath.FromSlash(rel)), 0o644); err != nil {
					return "", err
				}
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
		if meta.SourceTask != "" {
			if err := os.WriteFile(filepath.Join(bundle, "SOURCE_TASK.txt"), []byte(meta.SourceTask+"\n"), 0o644); err != nil {
				return "", err
			}
		}
	}
	return bundle, nil
}

// BuildDelivery materializes one of the supported LLM handoff formats:
// flat (individual files without directories), prompt (one copy/paste file),
// zip (a single archive containing flat files), or tree (nested folders).
func (s *Service) BuildDelivery(root, name string, format domain.BundleFormat) (string, error) {
	switch format {
	case domain.BundleFormatFlat, domain.BundleFormatPrompt, domain.BundleFormatZip, domain.BundleFormatTree:
	default:
		return "", fmt.Errorf("unknown delivery format %q (valid: flat, prompt, zip, tree)", format)
	}
	tree, err := s.PackBundle(root, name)
	if err != nil {
		return "", err
	}
	project, err := s.loadProject(root)
	if err != nil {
		return "", err
	}
	workspace, _, err := s.resolveWorkspace(project, name)
	if err != nil {
		return "", err
	}
	manifestPath := filepath.Join(workspace, flatManifestFile)
	_ = os.Remove(manifestPath)

	switch format {
	case domain.BundleFormatTree:
		return tree, nil
	case domain.BundleFormatFlat:
		return s.buildFlatDelivery(project, workspace, tree)
	case domain.BundleFormatPrompt:
		output := filepath.Join(workspace, "MCM-PROMPT.txt")
		if err := writeCopyPastePrompt(tree, output); err != nil {
			return "", err
		}
		return output, nil
	case domain.BundleFormatZip:
		flatDir, err := s.buildFlatDelivery(project, workspace, tree)
		if err != nil {
			return "", err
		}
		output := filepath.Join(workspace, "MCM-BUNDLE.zip")
		if err := writeFlatZip(flatDir, output); err != nil {
			return "", err
		}
		return output, nil
	default:
		return "", fmt.Errorf("unknown delivery format %q (valid: flat, prompt, zip, tree)", format)
	}
}

func (s *Service) buildFlatDelivery(project domain.Project, workspace, tree string) (string, error) {
	flatDir := filepath.Join(workspace, "bundle-flat")
	if err := os.RemoveAll(flatDir); err != nil {
		return "", err
	}
	if err := os.MkdirAll(flatDir, 0o755); err != nil {
		return "", err
	}
	paths, err := bundleFilePaths(tree)
	if err != nil {
		return "", err
	}
	manifest := deliveryManifest{Version: 1, Format: "mcm-flat-v1", ProjectID: project.ID, Workspace: filepath.Base(workspace), Files: make([]flatFileMapping, 0, len(paths))}
	for index, rel := range paths {
		role, projectPath, writable := classifyBundleInput(rel)
		name := fmt.Sprintf("%04d__%s", index+1, safeFlatBase(filepath.Base(filepath.FromSlash(rel))))
		if err := copyFile(filepath.Join(tree, filepath.FromSlash(rel)), filepath.Join(flatDir, name), 0o644); err != nil {
			return "", err
		}
		manifest.Files = append(manifest.Files, flatFileMapping{Name: name, ProjectPath: projectPath, Role: role, Writable: writable})
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	if err := os.WriteFile(filepath.Join(flatDir, FlatManifestName), data, 0o644); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(workspace, flatManifestFile), data, 0o600); err != nil {
		return "", err
	}
	return flatDir, nil
}

func bundleFilePaths(root string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	sort.Slice(paths, func(i, j int) bool {
		rankI, rankJ := bundlePathOrder(paths[i]), bundlePathOrder(paths[j])
		if rankI != rankJ {
			return rankI < rankJ
		}
		return paths[i] < paths[j]
	})
	return paths, err
}

func bundlePathOrder(rel string) int {
	switch rel {
	case "00_PROMPT.md":
		return 0
	case "Task.md":
		return 1
	case "project-map.md":
		return 2
	case "system-prompt.md":
		return 3
	case ".mcm/file-context.template.md":
		return 4
	case "SOURCE_TASK.txt":
		return 8
	}
	switch {
	case strings.HasPrefix(rel, ".mcm/files/"):
		return 5
	case strings.HasPrefix(rel, "files/"):
		return 6
	case strings.HasPrefix(rel, "previous_working/"):
		return 7
	default:
		return 9
	}
}

func safeFlatBase(base string) string {
	var out strings.Builder
	for _, r := range base {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '.' || r == '-' || r == '_' {
			out.WriteRune(r)
		} else {
			out.WriteByte('_')
		}
	}
	name := strings.Trim(out.String(), ".")
	if name == "" {
		name = "file"
	}
	runes := []rune(name)
	if len(runes) > 96 {
		name = string(runes[:96])
	}
	return name
}

func classifyBundleInput(rel string) (role, projectPath string, writable bool) {
	switch {
	case rel == "00_PROMPT.md":
		return "instructions", "", false
	case rel == "Task.md":
		return "task description", "", false
	case rel == "project-map.md":
		return "project map", ".mcm/project-map.md", true
	case rel == "system-prompt.md":
		return "system prompt", ".mcm/system-prompt.md", true
	case rel == ".mcm/file-context.template.md":
		return "file context template", "", false
	case strings.HasPrefix(rel, "files/"):
		return "source file", strings.TrimPrefix(rel, "files/"), true
	case strings.HasPrefix(rel, ".mcm/files/") && strings.HasSuffix(rel, ".ctx.md"):
		return "per-file context", rel, true
	case strings.HasPrefix(rel, "previous_working/"):
		return "previous version reference", "", false
	case rel == "SOURCE_TASK.txt":
		return "source task reference", "", false
	default:
		return "reference", "", false
	}
}

func writeFlatZip(flatDir, output string) error {
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	file, err := os.Create(output)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(file)
	paths, err := bundleFilePaths(flatDir)
	if err != nil {
		file.Close()
		return err
	}
	for _, rel := range paths {
		info, err := os.Stat(filepath.Join(flatDir, filepath.FromSlash(rel)))
		if err != nil {
			zw.Close()
			file.Close()
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			zw.Close()
			file.Close()
			return err
		}
		header.Name = rel // every entry is a root-level file
		header.Method = zip.Deflate
		writer, err := zw.CreateHeader(header)
		if err != nil {
			zw.Close()
			file.Close()
			return err
		}
		input, err := os.Open(filepath.Join(flatDir, filepath.FromSlash(rel)))
		if err != nil {
			zw.Close()
			file.Close()
			return err
		}
		_, copyErr := io.Copy(writer, input)
		closeErr := input.Close()
		if copyErr != nil || closeErr != nil {
			zw.Close()
			file.Close()
			if copyErr != nil {
				return copyErr
			}
			return closeErr
		}
	}
	zipErr := zw.Close()
	fileErr := file.Close()
	if zipErr != nil {
		return zipErr
	}
	return fileErr
}

func writeCopyPastePrompt(tree, output string) error {
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return err
	}
	file, err := os.Create(output)
	if err != nil {
		return err
	}
	writer := bufio.NewWriter(file)
	_, err = io.WriteString(writer, "MCM COPY-AND-PASTE HANDOFF\n")
	if err == nil {
		_, err = io.WriteString(writer, "Paste this entire document into an LLM conversation. It contains the handoff instructions, task, project context, selected source files, and their available per-file contexts. Read all sections before acting.\n\n")
	}
	if err == nil {
		_, err = io.WriteString(writer, "When finished, return a ZIP containing only changed or new files, using their original project-relative paths. If downloadable ZIP creation is unavailable, return each changed file with its exact project-relative path and complete contents in a separate fenced code block. Never invent omitted content or claim a file was changed without supplying it.\n\n")
	}
	paths, walkErr := bundleFilePaths(tree)
	if err == nil {
		err = walkErr
	}
	for _, rel := range paths {
		if err != nil {
			break
		}
		role, projectPath, _ := classifyBundleInput(rel)
		if projectPath == "" {
			projectPath = rel
		}
		full := filepath.Join(tree, filepath.FromSlash(rel))
		info, statErr := os.Stat(full)
		if statErr != nil {
			err = statErr
			break
		}
		_, err = fmt.Fprintf(writer, "\n================================================================================\nBEGIN MCM FILE\nProvided path: %q\nRole: %q\nSize: %d bytes\n", projectPath, role, info.Size())
		if err != nil {
			break
		}
		text, detectErr := isTextFile(full)
		if detectErr != nil {
			err = detectErr
			break
		}
		if text {
			fence, fenceErr := longestBacktickFence(full)
			if fenceErr != nil {
				err = fenceErr
				break
			}
			_, err = fmt.Fprintf(writer, "Encoding: UTF-8 text\nContent:\n%s\n", strings.Repeat("`", fence))
			if err == nil {
				input, openErr := os.Open(full)
				if openErr != nil {
					err = openErr
				} else {
					_, err = io.Copy(writer, input)
					closeErr := input.Close()
					if err == nil {
						err = closeErr
					}
				}
			}
			if err == nil {
				_, err = fmt.Fprintf(writer, "\n%s\n", strings.Repeat("`", fence))
			}
		} else {
			_, err = io.WriteString(writer, "Encoding: base64 (binary or non-UTF-8; treat as opaque data unless the task specifically requires otherwise)\nContent:\n```base64\n")
			if err == nil {
				input, openErr := os.Open(full)
				if openErr != nil {
					err = openErr
				} else {
					encoder := base64.NewEncoder(base64.StdEncoding, writer)
					_, err = io.Copy(encoder, input)
					closeEncodeErr := encoder.Close()
					closeInputErr := input.Close()
					if err == nil {
						err = closeEncodeErr
					}
					if err == nil {
						err = closeInputErr
					}
				}
			}
			if err == nil {
				_, err = io.WriteString(writer, "\n```\n")
			}
		}
		if err == nil {
			_, err = io.WriteString(writer, "END MCM FILE\n")
		}
	}
	if err == nil {
		_, err = io.WriteString(writer, "\nEND OF MCM HANDOFF\n")
	}
	flushErr := writer.Flush()
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if flushErr != nil {
		return flushErr
	}
	return closeErr
}

func isTextFile(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	buffer := make([]byte, 8192)
	pending := make([]byte, 0, utf8.UTFMax)
	for {
		n, readErr := reader.Read(buffer)
		chunk := append(pending[:0], pending...)
		chunk = append(chunk, buffer[:n]...)
		pending = pending[:0]
		for len(chunk) > 0 {
			if chunk[0] == 0 {
				return false, nil
			}
			if !utf8.FullRune(chunk) {
				pending = append(pending, chunk...)
				break
			}
			r, size := utf8.DecodeRune(chunk)
			if r == utf8.RuneError && size == 1 {
				return false, nil
			}
			chunk = chunk[size:]
		}
		if readErr == io.EOF {
			return len(pending) == 0, nil
		}
		if readErr != nil {
			return false, readErr
		}
	}
}

func longestBacktickFence(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	reader := bufio.NewReader(file)
	maxRun, run := 2, 0
	for {
		r, _, readErr := reader.ReadRune()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return 0, readErr
		}
		if r == '`' {
			run++
			if run > maxRun {
				maxRun = run
			}
		} else {
			run = 0
		}
	}
	return maxRun + 1, nil
}

func readDeliveryManifest(workspace string) (deliveryManifest, bool, error) {
	var manifest deliveryManifest
	data, err := os.ReadFile(filepath.Join(workspace, flatManifestFile))
	if os.IsNotExist(err) {
		return manifest, false, nil
	}
	if err != nil {
		return manifest, false, err
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return manifest, false, fmt.Errorf("decode flat delivery manifest: %w", err)
	}
	if manifest.Version != 1 || manifest.Format != "mcm-flat-v1" {
		return manifest, false, fmt.Errorf("unsupported flat delivery manifest version")
	}
	return manifest, true, nil
}

func (s *Service) OpenDelivery(root, name string, format domain.BundleFormat) (string, error) {
	output, err := s.BuildDelivery(root, name, format)
	if err != nil {
		return "", err
	}
	cfg, err := s.Config()
	if err != nil {
		return output, err
	}
	switch format {
	case domain.BundleFormatPrompt:
		if err := s.launcher.Edit(cfg.Editor, output); err != nil {
			return output, fmt.Errorf("copy-paste prompt created at %s, but could not open editor: %w", output, err)
		}
	case domain.BundleFormatZip:
		if err := s.launcher.Open(cfg.FileManager, filepath.Dir(output)); err != nil {
			return output, fmt.Errorf("ZIP bundle created at %s, but could not open file manager: %w", output, err)
		}
	default:
		if err := s.launcher.Open(cfg.FileManager, output); err != nil {
			return output, fmt.Errorf("bundle created at %s, but could not open file manager: %w", output, err)
		}
	}
	return output, nil
}

func (s *Service) OpenBundle(root, name string) (string, error) {
	return s.OpenDelivery(root, name, domain.BundleFormatTree)
}

func cleanDisplayPath(path string) string { return strings.TrimPrefix(filepath.ToSlash(path), "./") }
