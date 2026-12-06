package core

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shockyrow/mcm/internal/domain"
	"github.com/shockyrow/mcm/internal/infra"
)

type testLauncher struct{}

func (testLauncher) Edit(_, _ string) error { return nil }
func (testLauncher) Open(_, _ string) error { return nil }

func newTestService(t *testing.T) (*Service, string) {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, "sample-project")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	paths := infra.Paths{
		ConfigDir: filepath.Join(base, "config"),
		DataDir:   filepath.Join(base, "data"),
		CacheDir:  filepath.Join(base, "cache"),
	}
	s := NewService(paths, testLauncher{})
	if _, err := s.InitProject(root, true); err != nil {
		t.Fatal(err)
	}
	return s, root
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func makeTestZip(t *testing.T, destination string, files map[string]string) {
	t.Helper()
	f, err := os.Create(destination)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for name, content := range files {
		entry, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestInitProjectCreatesMetadataAndTemplates(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "project")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	s := NewService(infra.Paths{
		ConfigDir: filepath.Join(base, "config"),
		DataDir:   filepath.Join(base, "data"),
		CacheDir:  filepath.Join(base, "cache"),
	}, testLauncher{})
	meta, err := s.InitProject(root, false)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Mode != "bootstrap" || meta.Name == "" {
		t.Fatalf("expected bootstrap workspace, got %#v", meta)
	}
	for _, path := range []string{
		".mcm/.project-id",
		".mcm/project-map.md",
		".mcm/system-prompt.md",
		".mcm/file-context.template.md",
		".mcm/templates/00_PROMPT.md",
		".mcm/templates/task-fix.md",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(path))); err != nil {
			t.Errorf("expected %s: %v", path, err)
		}
	}
}

func TestAddTracksPathsAndPackUsesLatestContents(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "src", "main.go"), "package main\n")
	meta, err := s.CreateTask(root, "feature-one", true)
	if err != nil {
		t.Fatal(err)
	}
	added, _, err := s.AddFiles(root, []string{"src/main.go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(added) != 1 || added[0] != "src/main.go" {
		t.Fatalf("unexpected added paths: %#v", added)
	}
	// Change the source after tracking it. Packing must use this live version.
	writeTestFile(t, filepath.Join(root, "src", "main.go"), "package main\nfunc main() {}\n")
	writeTestFile(t, filepath.Join(root, ".mcm", "files", "src", "main.go.ctx.md"), "Main entry point.\n")
	bundle, err := s.PackBundle(root, meta.Name)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(bundle, "files", "src", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "func main()") {
		t.Fatalf("bundle did not contain latest source: %q", got)
	}
	if _, err := os.Stat(filepath.Join(bundle, ".mcm", "files", "src", "main.go.ctx.md")); err != nil {
		t.Fatalf("file context was not bundled: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "src", "main.go")); err != nil {
		t.Fatal(err)
	}
}

func TestTokenEstimateUsesRuneCountDividedByFour(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "unicode.txt"), "éééé")
	meta, err := s.CreateTask(root, "tokens", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"unicode.txt"}); err != nil {
		t.Fatal(err)
	}
	report, err := s.EstimateTokens(root, meta.Name, 1000)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range report.Items {
		if item.Path == "files/unicode.txt" {
			found = true
			if item.Chars != 4 || item.Tokens != 1 {
				t.Fatalf("unexpected Unicode estimate: %#v", item)
			}
		}
	}
	if !found {
		t.Fatal("tracked source was missing from token report")
	}
}

func TestInspectZipRejectsZipSlip(t *testing.T) {
	s, root := newTestService(t)
	if _, err := s.CreateTask(root, "security-test", true); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "malicious.zip")
	makeTestZip(t, zipPath, map[string]string{"../outside.txt": "not allowed"})
	if _, err := s.InspectZip(root, zipPath); err == nil {
		t.Fatal("expected Zip Slip path to be rejected")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "outside.txt")); !os.IsNotExist(err) {
		t.Fatalf("unexpected file outside project: %v", err)
	}
}

func TestApplyRequiresConfirmationForProjectMapAndStoresRejectedFiles(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "app.txt"), "before\n")
	writeTestFile(t, filepath.Join(root, ".mcm", "project-map.md"), "old map\n")
	if _, err := s.CreateTask(root, "apply-test", true); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "response.zip")
	makeTestZip(t, zipPath, map[string]string{
		"app.txt":             "after\n",
		".mcm/project-map.md": "new map\n",
	})
	preview, err := s.InspectZip(root, zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.HasProtected || preview.ProtectedCount != 1 {
		t.Fatalf("expected one protected change, got %#v", preview)
	}
	report, err := s.ApplyZip(root, zipPath, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Applied) != 1 || len(report.Skipped) != 1 {
		t.Fatalf("unexpected apply report: %#v", report)
	}
	app, _ := os.ReadFile(filepath.Join(root, "app.txt"))
	if string(app) != "after\n" {
		t.Fatalf("source file was not applied: %q", app)
	}
	global, _ := os.ReadFile(filepath.Join(root, ".mcm", "project-map.md"))
	if string(global) != "old map\n" {
		t.Fatalf("protected project map should remain unchanged: %q", global)
	}
	if report.RejectedDir == "" {
		t.Fatal("expected rejected files to be saved for review")
	}
	rejected, err := os.ReadFile(filepath.Join(report.RejectedDir, ".mcm", "project-map.md"))
	if err != nil || string(rejected) != "new map\n" {
		t.Fatalf("rejected map was not preserved: %q, %v", rejected, err)
	}
}

func TestFixTaskBundlesPreApplyBackupAsPreviousWorking(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "app.js"), "createApp(App).mount('#app')\n")
	meta, err := s.CreateTask(root, "vue-regression", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"app.js"}); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "broken.zip")
	makeTestZip(t, zipPath, map[string]string{"app.js": "// app bootstrap removed\n"})
	if _, err := s.ApplyZip(root, zipPath, true, false); err != nil {
		t.Fatal(err)
	}
	fix, err := s.CreateFixTask(root, meta.Name, true)
	if err != nil {
		t.Fatal(err)
	}
	bundle, err := s.PackBundle(root, fix.Name)
	if err != nil {
		t.Fatal(err)
	}
	current, err := os.ReadFile(filepath.Join(bundle, "files", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	previous, err := os.ReadFile(filepath.Join(bundle, "previous_working", "app.js"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(current), "removed") {
		t.Fatalf("expected broken current file in bundle, got %q", current)
	}
	if !strings.Contains(string(previous), "createApp(App)") {
		t.Fatalf("expected original file in previous_working, got %q", previous)
	}
}

func TestContextifyApplyProtectsSourceButAppliesContext(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "src", "view.vue"), "export default {}\n")
	if _, err := s.Contextify(root, []string{"src/view.vue"}, false, true); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "contextify.zip")
	makeTestZip(t, zipPath, map[string]string{
		"src/view.vue":                   "export default { broken: true }\n",
		".mcm/files/src/view.vue.ctx.md": "Vue component context.\n",
	})
	preview, err := s.InspectZip(root, zipPath)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.HasProtected || preview.ProtectedCount != 1 {
		t.Fatalf("expected source file to be protected in contextify mode: %#v", preview)
	}
	report, err := s.ApplyZip(root, zipPath, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Applied) != 1 || len(report.Skipped) != 1 {
		t.Fatalf("unexpected contextify apply report: %#v", report)
	}
	source, err := os.ReadFile(filepath.Join(root, "src", "view.vue"))
	if err != nil {
		t.Fatal(err)
	}
	if string(source) != "export default {}\n" {
		t.Fatalf("context-only apply changed source file: %q", source)
	}
	contextFile, err := os.ReadFile(filepath.Join(root, ".mcm", "files", "src", "view.vue.ctx.md"))
	if err != nil || string(contextFile) != "Vue component context.\n" {
		t.Fatalf("context file was not applied: %q, %v", contextFile, err)
	}
}

func TestApplyPreservesExistingExecutableMode(t *testing.T) {
	s, root := newTestService(t)
	program := filepath.Join(root, "scripts", "run.sh")
	writeTestFile(t, program, "#!/bin/sh\necho before\n")
	if err := os.Chmod(program, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateTask(root, "mode-test", true); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "mode.zip")
	makeTestZip(t, zipPath, map[string]string{"scripts/run.sh": "#!/bin/sh\necho after\n"})
	if _, err := s.ApplyZip(root, zipPath, true, false); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(program)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Fatalf("expected executable permissions to be preserved, got %o", info.Mode().Perm())
	}
}

func TestAddProjectRootTracksEligibleFilesWithoutMCM(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "README.md"), "project docs\n")
	writeTestFile(t, filepath.Join(root, "node_modules", "pkg", "index.js"), "generated\n")
	meta, err := s.CreateTask(root, "root-add", true)
	if err != nil {
		t.Fatal(err)
	}
	added, _, err := s.AddFiles(root, []string{"."})
	if err != nil {
		t.Fatal(err)
	}
	contains := func(paths []string, wanted string) bool {
		for _, p := range paths {
			if p == wanted {
				return true
			}
		}
		return false
	}
	if !contains(added, "README.md") {
		t.Fatalf("project root add missed README.md: %#v", added)
	}
	if contains(added, "node_modules/pkg/index.js") || contains(added, ".mcm/project-map.md") {
		t.Fatalf("project root add included ignored/generated metadata: %#v", added)
	}
	manifest, err := readManifest(s.workspaceDir(domain.Project{Root: root, ID: readProjectIDForTest(t, root)}, meta.Name))
	if err != nil {
		t.Fatal(err)
	}
	if !contains(manifest.Files, "README.md") {
		t.Fatalf("manifest did not retain root-selected file: %#v", manifest.Files)
	}
}

func readProjectIDForTest(t *testing.T, root string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, ".mcm", ".project-id"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func TestInspectZipRejectsFileDirectoryConflicts(t *testing.T) {
	s, root := newTestService(t)
	if _, err := s.CreateTask(root, "zip-conflict", true); err != nil {
		t.Fatal(err)
	}
	zipPath := filepath.Join(t.TempDir(), "conflict.zip")
	makeTestZip(t, zipPath, map[string]string{
		"src":         "this is a file",
		"src/main.go": "package main\n",
	})
	if _, err := s.InspectZip(root, zipPath); err == nil {
		t.Fatal("expected ZIP file/directory conflict to be rejected")
	}
}
