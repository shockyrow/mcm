package domain

import "time"

type BundleFormat string

const (
	BundleFormatFlat   BundleFormat = "flat"
	BundleFormatPrompt BundleFormat = "prompt"
	BundleFormatZip    BundleFormat = "zip"
	BundleFormatTree   BundleFormat = "tree"
)

type WorkspaceMode string

const (
	ModeStandard   WorkspaceMode = "standard"
	ModeBootstrap  WorkspaceMode = "bootstrap"
	ModeContextify WorkspaceMode = "contextify"
	ModeRecontext  WorkspaceMode = "recontext"
	ModeFix        WorkspaceMode = "fix"
)

type Config struct {
	Editor      string `json:"editor"`
	FileManager string `json:"file_manager"`
	TokenBudget int    `json:"token_budget"`
}

type Project struct {
	Root string
	ID   string
}

type WorkspaceMeta struct {
	Name       string        `json:"name"`
	Mode       WorkspaceMode `json:"mode"`
	CreatedAt  time.Time     `json:"created_at"`
	SourceTask string        `json:"source_task,omitempty"`
}

type Manifest struct {
	Version int      `json:"version"`
	Files   []string `json:"files"`
}

type TokenItem struct {
	Path   string
	Chars  int
	Tokens int
}

type TokenReport struct {
	Workspace string
	Budget    int
	Items     []TokenItem
	Chars     int
	Tokens    int
}

type ApplyEntry struct {
	Path      string
	Kind      string
	Changed   bool
	Protected bool
}

type ApplyReport struct {
	Entries        []ApplyEntry
	Applied        []string
	Skipped        []string
	Unchanged      []string
	HasProtected   bool
	ProtectedCount int
	AppliedCount   int
	RejectedDir    string
}
