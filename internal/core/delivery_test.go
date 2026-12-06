package core

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shockyrow/mcm/internal/domain"
)

func TestFlatDeliveryFlattensFilesAndMapsOriginalPaths(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "src", "main.go"), "package main\n")
	writeTestFile(t, filepath.Join(root, "scripts", "main.go"), "console.log('old')\n")
	meta, err := s.CreateTask(root, "flat-delivery", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"src/main.go", "scripts/main.go"}); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, ".mcm", "files", "src", "main.go.ctx.md"), "Entry point context.\n")

	flatDir, err := s.BuildDelivery(root, meta.Name, domain.BundleFormatFlat)
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(flatDir)
	if err != nil {
		t.Fatal(err)
	}
	var flatNames []string
	for _, entry := range entries {
		if entry.IsDir() {
			t.Fatalf("flat delivery unexpectedly contains directory %q", entry.Name())
		}
		flatNames = append(flatNames, entry.Name())
	}
	if len(flatNames) < 7 {
		t.Fatalf("expected handoff instructions, task, context and two source files; got %v", flatNames)
	}
	data, err := os.ReadFile(filepath.Join(flatDir, FlatManifestName))
	if err != nil {
		t.Fatal(err)
	}
	var delivery deliveryManifest
	if err := json.Unmarshal(data, &delivery); err != nil {
		t.Fatal(err)
	}
	if delivery.Workspace != meta.Name || delivery.ProjectID == "" {
		t.Fatalf("unexpected manifest identity: %#v", delivery)
	}
	var sourceName, promptName string
	for _, item := range delivery.Files {
		if item.ProjectPath == "src/main.go" {
			sourceName = item.Name
			break
		}
		if item.Role == "instructions" {
			promptName = item.Name
		}
	}
	if sourceName == "" {
		t.Fatalf("flat manifest has no mapping for src/main.go: %#v", delivery.Files)
	}

	response := filepath.Join(t.TempDir(), "response.zip")
	makeTestZip(t, response, map[string]string{
		sourceName:       "package main\nfunc main() {}\n",
		promptName:       "maliciously changed instructions",
		FlatManifestName: "not a project file",
	})
	if _, err := s.ApplyZip(root, response, true, false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "src", "main.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "func main()") {
		t.Fatalf("flat filename was not mapped back to the original path: %q", got)
	}
}

func TestPromptDeliveryContainsTaskAndAllSelectedContext(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "src", "main.go"), "package main\nfunc main() { println(42) }\n")
	meta, err := s.CreateTask(root, "prompt-delivery", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"src/main.go"}); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, ".mcm", "files", "src", "main.go.ctx.md"), "Main entry point. Prints the answer.\n")
	writeTestFile(t, filepath.Join(s.workspaceDirForTest(root, meta.Name), "Task.md"), "Add a greeting to the output.\n")

	promptPath, err := s.BuildDelivery(root, meta.Name, domain.BundleFormatPrompt)
	if err != nil {
		t.Fatal(err)
	}
	prompt, err := os.ReadFile(promptPath)
	if err != nil {
		t.Fatal(err)
	}
	content := string(prompt)
	if strings.Index(content, "# MCM task handoff") > strings.Index(content, "Add a greeting to the output.") {
		t.Fatal("handoff instructions should precede the task description")
	}
	if strings.Index(content, "# Project Map") > strings.Index(content, "package main") {
		t.Fatal("project map should be included before the source files")
	}
	for _, expected := range []string{
		"MCM COPY-AND-PASTE HANDOFF",
		"# MCM task handoff",
		"Add a greeting to the output.",
		"# Project Map",
		"# Project Working Instructions",
		"package main",
		"Main entry point. Prints the answer.",
		"END OF MCM HANDOFF",
	} {
		if !strings.Contains(content, expected) {
			t.Errorf("copy-and-paste prompt is missing %q", expected)
		}
	}
}

func TestZipDeliveryIsFlatAndResponseMapsBack(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "src", "handler.go"), "package src\n")
	meta, err := s.CreateTask(root, "zip-delivery", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"src/handler.go"}); err != nil {
		t.Fatal(err)
	}
	zipPath, err := s.BuildDelivery(root, meta.Name, domain.BundleFormatZip)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	var sourceName string
	for _, file := range reader.File {
		if strings.Contains(file.Name, "/") {
			t.Errorf("ZIP delivery entry is not flat: %q", file.Name)
		}
		if file.Name != FlatManifestName {
			manifest, _, readErr := readDeliveryManifest(s.workspaceDirForTest(root, meta.Name))
			if readErr != nil {
				t.Fatal(readErr)
			}
			for _, item := range manifest.Files {
				if item.Name == file.Name && item.ProjectPath == "src/handler.go" {
					sourceName = item.Name
				}
			}
		}
	}
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	if sourceName == "" {
		t.Fatal("ZIP did not include flattened source file")
	}

	response := filepath.Join(t.TempDir(), "changed.zip")
	makeTestZip(t, response, map[string]string{sourceName: "package src\nfunc Handle() {}\n"})
	if _, err := s.ApplyZip(root, response, true, false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "src", "handler.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), "func Handle()") {
		t.Fatalf("ZIP flattened response was not applied: %q", got)
	}
}

func TestPromptDeliveryEncodesBinaryFilesAsBase64(t *testing.T) {
	s, root := newTestService(t)
	if err := os.WriteFile(filepath.Join(root, "asset.bin"), []byte{0x00, 0x01, 0x02, 0xfe, 0xff}, 0o644); err != nil {
		t.Fatal(err)
	}
	meta, err := s.CreateTask(root, "binary-prompt", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"asset.bin"}); err != nil {
		t.Fatal(err)
	}
	promptPath, err := s.BuildDelivery(root, meta.Name, domain.BundleFormatPrompt)
	if err != nil {
		t.Fatal(err)
	}
	prompt, err := os.ReadFile(promptPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(prompt), "Encoding: base64") || !strings.Contains(string(prompt), "AAEC/v8=") {
		t.Fatalf("binary content was not represented as base64 in prompt: %s", prompt)
	}
}

// workspaceDirForTest resolves a test task workspace without exposing storage
// implementation details in production APIs.
func (s *Service) workspaceDirForTest(root, name string) string {
	project, err := s.loadProject(root)
	if err != nil {
		return ""
	}
	workspace, _, err := s.resolveWorkspace(project, name)
	if err != nil {
		return ""
	}
	return workspace
}

func TestFlatDeliveryRejectsUnknownGeneratedAttachmentName(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "file.txt"), "content\n")
	meta, err := s.CreateTask(root, "unknown-flat-name", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"file.txt"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BuildDelivery(root, meta.Name, domain.BundleFormatFlat); err != nil {
		t.Fatal(err)
	}
	response := filepath.Join(t.TempDir(), "response.zip")
	makeTestZip(t, response, map[string]string{"9999__renamed-file.txt": "do not guess the destination\n"})
	if _, err := s.InspectZip(root, response); err == nil {
		t.Fatal("expected an unknown flattened attachment name to be rejected")
	}
}

func TestTokenEstimateAccountsForBase64PromptExpansion(t *testing.T) {
	s, root := newTestService(t)
	if err := os.WriteFile(filepath.Join(root, "asset.bin"), []byte{0x00, 0x01, 0x02, 0xfe, 0xff}, 0o644); err != nil {
		t.Fatal(err)
	}
	meta, err := s.CreateTask(root, "binary-token-estimate", true)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddFiles(root, []string{"asset.bin"}); err != nil {
		t.Fatal(err)
	}
	report, err := s.EstimateTokens(root, meta.Name, 1000)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range report.Items {
		if item.Path == "files/asset.bin" {
			if item.Chars != 8 || item.Tokens != 2 {
				t.Fatalf("expected the Base64 expansion to be estimated, got %#v", item)
			}
			return
		}
	}
	t.Fatal("binary source file was missing from token report")
}

func TestFlatContextifyDeliveryStillProtectsSourceChanges(t *testing.T) {
	s, root := newTestService(t)
	writeTestFile(t, filepath.Join(root, "src", "view.vue"), "export default {}\n")
	writeTestFile(t, filepath.Join(root, ".mcm", "files", "src", "view.vue.ctx.md"), "Existing Vue context.\n")
	if _, err := s.Contextify(root, []string{"src/view.vue"}, true, true); err != nil {
		t.Fatal(err)
	}
	if _, err := s.BuildDelivery(root, "", domain.BundleFormatFlat); err != nil {
		t.Fatal(err)
	}
	manifest, hasManifest, err := readDeliveryManifest(s.workspaceDirForTest(root, ""))
	if err != nil || !hasManifest {
		t.Fatalf("expected active flat delivery manifest, got %v, %v", hasManifest, err)
	}
	var sourceName, contextName string
	for _, item := range manifest.Files {
		switch item.ProjectPath {
		case "src/view.vue":
			sourceName = item.Name
		case ".mcm/files/src/view.vue.ctx.md":
			contextName = item.Name
		}
	}
	if sourceName == "" || contextName == "" {
		t.Fatalf("missing flat mappings: source=%q context=%q", sourceName, contextName)
	}
	response := filepath.Join(t.TempDir(), "contextify-response.zip")
	makeTestZip(t, response, map[string]string{
		sourceName:  "export default { changed: true }\n",
		contextName: "Vue component context updated.\n",
	})
	preview, err := s.InspectZip(root, response)
	if err != nil {
		t.Fatal(err)
	}
	if !preview.HasProtected || preview.ProtectedCount != 1 {
		t.Fatalf("expected mapped source to remain protected, got %#v", preview)
	}
	report, err := s.ApplyZip(root, response, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Applied) != 1 || len(report.Skipped) != 1 {
		t.Fatalf("unexpected context-only apply report: %#v", report)
	}
	source, err := os.ReadFile(filepath.Join(root, "src", "view.vue"))
	if err != nil {
		t.Fatal(err)
	}
	if string(source) != "export default {}\n" {
		t.Fatalf("flat contextify apply changed source: %q", source)
	}
	contextFile, err := os.ReadFile(filepath.Join(root, ".mcm", "files", "src", "view.vue.ctx.md"))
	if err != nil || string(contextFile) != "Vue component context updated.\n" {
		t.Fatalf("mapped context was not applied: %q, %v", contextFile, err)
	}
}
