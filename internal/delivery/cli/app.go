package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/shockyrow/mcm/internal/core"
	"github.com/shockyrow/mcm/internal/domain"
	urfave "github.com/urfave/cli/v3"
)

type App struct {
	service *core.Service
}

func New(service *core.Service) *App { return &App{service: service} }

func (a *App) Run(ctx context.Context, args []string) error {
	root := &urfave.Command{
		Name:    "mcm",
		Usage:   "My Context Manager — prepare selective context for any LLM and safely apply its output",
		Version: "0.1.0",
		Commands: []*urfave.Command{
			a.setupCommand(),
			a.configCommand(),
			a.initCommand(),
			a.templateCommand(),
			a.taskCommand(),
			a.addCommand(),
			a.removeCommand(),
			a.contextifyCommand(),
			a.statusCommand(),
			a.tokensCommand(),
			a.openCommand(),
			a.applyCommand(),
		},
	}
	return root.Run(ctx, args)
}

func (a *App) currentRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	return core.FindProjectRoot(cwd)
}

func (a *App) setupCommand() *urfave.Command {
	return &urfave.Command{
		Name:  "setup",
		Usage: "create MCM's global config, data, and cache directories",
		Flags: []urfave.Flag{
			&urfave.StringFlag{Name: "editor", Usage: "preferred editor command"},
			&urfave.StringFlag{Name: "file-manager", Usage: "preferred file manager command"},
			&urfave.IntFlag{Name: "budget", Usage: "default estimated token budget (defaults to 32000)"},
		},
		Action: func(_ context.Context, cmd *urfave.Command) error {
			cfg := domain.Config{TokenBudget: cmd.Int("budget")}
			if cfg.TokenBudget < 0 {
				return fmt.Errorf("--budget cannot be negative")
			}
			if err := a.service.Setup(cfg); err != nil {
				return err
			}
			if cfg.TokenBudget > 0 {
				if _, err := a.service.SetConfig("token_budget", fmt.Sprint(cfg.TokenBudget)); err != nil {
					return err
				}
			}
			if cmd.String("editor") != "" {
				if _, err := a.service.SetConfig("editor", cmd.String("editor")); err != nil {
					return err
				}
			}
			if cmd.String("file-manager") != "" {
				if _, err := a.service.SetConfig("file_manager", cmd.String("file-manager")); err != nil {
					return err
				}
			}
			fmt.Println("MCM global directories are ready.")
			return nil
		},
	}
}

func (a *App) configCommand() *urfave.Command {
	return &urfave.Command{
		Name:  "config",
		Usage: "view or update a global preference",
		Action: func(_ context.Context, cmd *urfave.Command) error {
			if cmd.Args().Len() < 1 || cmd.Args().Len() > 2 {
				return fmt.Errorf("usage: mcm config <editor|file_manager|token_budget> [value]")
			}
			key := cmd.Args().Get(0)
			if cmd.Args().Len() == 2 {
				cfg, err := a.service.SetConfig(key, cmd.Args().Get(1))
				if err != nil {
					return err
				}
				printConfigValue(key, cfg)
				return nil
			}
			cfg, err := a.service.Config()
			if err != nil {
				return err
			}
			if !printConfigValue(key, cfg) {
				return fmt.Errorf("unknown config key %q (valid: editor, file_manager, token_budget)", key)
			}
			return nil
		},
	}
}

func printConfigValue(key string, cfg domain.Config) bool {
	switch key {
	case "editor":
		fmt.Printf("editor = %q\n", cfg.Editor)
	case "file_manager":
		fmt.Printf("file_manager = %q\n", cfg.FileManager)
	case "token_budget":
		fmt.Printf("token_budget = %d\n", cfg.TokenBudget)
	default:
		return false
	}
	return true
}

func (a *App) initCommand() *urfave.Command {
	return &urfave.Command{
		Name:  "init",
		Usage: "initialize .mcm/ in the current project directory",
		Flags: []urfave.Flag{&urfave.BoolFlag{Name: "no-workspace", Usage: "do not create the initial bootstrap workspace"}},
		Action: func(_ context.Context, cmd *urfave.Command) error {
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			meta, err := a.service.InitProject(cwd, cmd.Bool("no-workspace"))
			if err != nil {
				return err
			}
			fmt.Printf("Initialized MCM project in %s\n", filepath.Join(cwd, ".mcm"))
			if meta.Name != "" {
				fmt.Printf("Created and activated bootstrap workspace %q. Run `mcm open` to prepare its bundle.\n", meta.Name)
			}
			return nil
		},
	}
}

func (a *App) templateCommand() *urfave.Command {
	return &urfave.Command{
		Name:  "template",
		Usage: "manage project-specific copies of embedded templates",
		Commands: []*urfave.Command{{
			Name:  "reset",
			Usage: "restore one template or all templates to the embedded defaults",
			Action: func(_ context.Context, cmd *urfave.Command) error {
				root, err := a.currentRoot()
				if err != nil {
					return err
				}
				names := make([]string, cmd.Args().Len())
				for i := 0; i < cmd.Args().Len(); i++ {
					names[i] = cmd.Args().Get(i)
				}
				reset, err := a.service.ResetTemplates(root, names)
				if err != nil {
					return err
				}
				for _, name := range reset {
					fmt.Printf("reset %s\n", name)
				}
				return nil
			},
		}},
	}
}

func (a *App) taskCommand() *urfave.Command {
	return &urfave.Command{
		Name:    "task",
		Aliases: []string{"t"},
		Usage:   "create and manage task workspaces",
		Commands: []*urfave.Command{
			{
				Name:  "new",
				Usage: "create a standard task workspace",
				Flags: []urfave.Flag{&urfave.BoolFlag{Name: "no-edit", Aliases: []string{"n"}, Usage: "do not open Task.md in the editor"}},
				Action: func(_ context.Context, cmd *urfave.Command) error {
					root, err := a.currentRoot()
					if err != nil {
						return err
					}
					name := ""
					if cmd.Args().Len() > 0 {
						name = cmd.Args().Get(0)
					}
					meta, err := a.service.CreateTask(root, name, cmd.Bool("no-edit"))
					if err == nil {
						fmt.Printf("Created and activated task %q.\n", meta.Name)
					}
					return err
				},
			},
			{
				Name:    "list",
				Aliases: []string{"ls"},
				Usage:   "list task workspaces",
				Flags:   []urfave.Flag{&urfave.BoolFlag{Name: "archived", Aliases: []string{"a"}, Usage: "list archived workspaces"}},
				Action: func(_ context.Context, cmd *urfave.Command) error {
					root, err := a.currentRoot()
					if err != nil {
						return err
					}
					items, active, err := a.service.ListTasks(root, cmd.Bool("archived"))
					if err != nil {
						return err
					}
					if len(items) == 0 {
						fmt.Println("No workspaces found.")
						return nil
					}
					for _, item := range items {
						marker := " "
						if !cmd.Bool("archived") && item.Name == active {
							marker = "*"
						}
						fmt.Printf("%s %-28s %-12s %s\n", marker, item.Name, item.Mode, item.CreatedAt.Local().Format(time.DateTime))
					}
					return nil
				},
			},
			{
				Name:    "switch",
				Aliases: []string{"sw"},
				Usage:   "activate an existing workspace",
				Action: func(_ context.Context, cmd *urfave.Command) error {
					if cmd.Args().Len() != 1 {
						return fmt.Errorf("usage: mcm task switch <name>")
					}
					root, err := a.currentRoot()
					if err != nil {
						return err
					}
					if err := a.service.SwitchTask(root, cmd.Args().First()); err != nil {
						return err
					}
					fmt.Printf("Active workspace: %s\n", cmd.Args().First())
					return nil
				},
			},
			{
				Name:  "edit",
				Usage: "open a workspace's Task.md in the configured editor",
				Action: func(_ context.Context, cmd *urfave.Command) error {
					root, err := a.currentRoot()
					if err != nil {
						return err
					}
					name := ""
					if cmd.Args().Len() > 0 {
						name = cmd.Args().First()
					}
					return a.service.EditTask(root, name)
				},
			},
			{
				Name:    "done",
				Aliases: []string{"complete"},
				Usage:   "archive the active or named workspace",
				Action: func(_ context.Context, cmd *urfave.Command) error {
					root, err := a.currentRoot()
					if err != nil {
						return err
					}
					name := ""
					if cmd.Args().Len() > 0 {
						name = cmd.Args().First()
					}
					path, err := a.service.CompleteTask(root, name)
					if err == nil {
						fmt.Printf("Archived workspace: %s\n", path)
					}
					return err
				},
			},
			{
				Name:  "clean",
				Usage: "remove archived workspaces by age and/or retention count",
				Flags: []urfave.Flag{
					&urfave.IntFlag{Name: "keep", Usage: "retain the N most recent archived workspaces"},
					&urfave.StringFlag{Name: "older-than", Usage: "remove workspaces older than a duration (for example 7d or 24h)"},
				},
				Action: func(_ context.Context, cmd *urfave.Command) error {
					if cmd.Int("keep") == 0 && cmd.String("older-than") == "" {
						return fmt.Errorf("specify --keep and/or --older-than")
					}
					root, err := a.currentRoot()
					if err != nil {
						return err
					}
					removed, err := a.service.CleanArchive(root, cmd.Int("keep"), cmd.String("older-than"))
					if err != nil {
						return err
					}
					fmt.Printf("Removed %d archived workspace(s).\n", len(removed))
					for _, name := range removed {
						fmt.Printf("  %s\n", name)
					}
					return nil
				},
			},
			{
				Name:  "fix",
				Usage: "create a recovery workspace using pre-apply backups",
				Flags: []urfave.Flag{&urfave.BoolFlag{Name: "no-edit", Aliases: []string{"n"}, Usage: "do not open Task.md in the editor"}},
				Action: func(_ context.Context, cmd *urfave.Command) error {
					root, err := a.currentRoot()
					if err != nil {
						return err
					}
					source := ""
					if cmd.Args().Len() > 0 {
						source = cmd.Args().First()
					}
					meta, err := a.service.CreateFixTask(root, source, cmd.Bool("no-edit"))
					if err == nil {
						fmt.Printf("Created recovery workspace %q. Run `mcm open` to compare current files with previous_working/.\n", meta.Name)
					}
					return err
				},
			},
		},
	}
}

func (a *App) addCommand() *urfave.Command {
	return &urfave.Command{
		Name:  "add",
		Usage: "track project file(s) in the active workspace without copying them",
		Action: func(_ context.Context, cmd *urfave.Command) error {
			if cmd.Args().Len() == 0 {
				return fmt.Errorf("usage: mcm add <paths...>")
			}
			root, err := a.currentRoot()
			if err != nil {
				return err
			}
			paths := make([]string, cmd.Args().Len())
			for i := range paths {
				paths[i] = cmd.Args().Get(i)
			}
			added, tokens, err := a.service.AddFiles(root, paths)
			if err != nil {
				return err
			}
			for _, path := range added {
				fmt.Printf("tracked %s\n", path)
			}
			fmt.Printf("Estimated workspace size: %d tokens\n", tokens)
			return nil
		},
	}
}

func (a *App) removeCommand() *urfave.Command {
	return &urfave.Command{
		Name:    "remove",
		Aliases: []string{"rm"},
		Usage:   "untrack file(s) from the active workspace",
		Action: func(_ context.Context, cmd *urfave.Command) error {
			if cmd.Args().Len() == 0 {
				return fmt.Errorf("usage: mcm remove <paths...>")
			}
			root, err := a.currentRoot()
			if err != nil {
				return err
			}
			paths := make([]string, cmd.Args().Len())
			for i := range paths {
				paths[i] = cmd.Args().Get(i)
			}
			removed, err := a.service.RemoveFiles(root, paths)
			if err != nil {
				return err
			}
			for _, path := range removed {
				fmt.Printf("untracked %s\n", path)
			}
			return nil
		},
	}
}

func (a *App) contextifyCommand() *urfave.Command {
	return &urfave.Command{
		Name:    "contextify",
		Aliases: []string{"ctx"},
		Usage:   "create or refresh per-file context in a dedicated workspace",
		Flags: []urfave.Flag{
			&urfave.BoolFlag{Name: "update", Aliases: []string{"u"}, Usage: "refresh existing context instead of creating it"},
			&urfave.BoolFlag{Name: "no-edit", Aliases: []string{"n"}, Usage: "do not open Task.md in the editor"},
		},
		Action: func(_ context.Context, cmd *urfave.Command) error {
			if cmd.Args().Len() == 0 {
				return fmt.Errorf("usage: mcm contextify <paths...> [--update]")
			}
			root, err := a.currentRoot()
			if err != nil {
				return err
			}
			paths := make([]string, cmd.Args().Len())
			for i := range paths {
				paths[i] = cmd.Args().Get(i)
			}
			meta, err := a.service.Contextify(root, paths, cmd.Bool("update"), cmd.Bool("no-edit"))
			if err == nil {
				fmt.Printf("Created and activated %s workspace %q.\n", meta.Mode, meta.Name)
			}
			return err
		},
	}
}

func (a *App) statusCommand() *urfave.Command {
	return &urfave.Command{
		Name:    "status",
		Aliases: []string{"st"},
		Usage:   "show active workspace, tracked files, context coverage, and token estimate",
		Action: func(_ context.Context, _ *urfave.Command) error {
			root, err := a.currentRoot()
			if err != nil {
				return err
			}
			status, err := a.service.GetStatus(root)
			if err != nil {
				return err
			}
			fmt.Printf("Project: %s\n", status.ProjectID)
			fmt.Printf("Workspace: %s (%s)\n", status.Workspace.Name, status.Workspace.Mode)
			for _, file := range status.Files {
				source := "ok"
				if !file.Exists {
					source = "missing source"
				}
				contextState := "context missing"
				if file.HasContext {
					contextState = "context available"
				}
				fmt.Printf("  %-44s %-15s %s\n", file.Path, source, contextState)
			}
			fmt.Printf("Estimated tokens: %d\n", status.Tokens)
			return nil
		},
	}
}

func (a *App) tokensCommand() *urfave.Command {
	return &urfave.Command{
		Name:    "tokens",
		Aliases: []string{"tok"},
		Usage:   "estimate the context size for an active or named workspace",
		Flags:   []urfave.Flag{&urfave.IntFlag{Name: "budget", Usage: "override the configured token budget"}},
		Action: func(_ context.Context, cmd *urfave.Command) error {
			root, err := a.currentRoot()
			if err != nil {
				return err
			}
			name := ""
			if cmd.Args().Len() > 0 {
				name = cmd.Args().First()
			}
			report, err := a.service.EstimateTokens(root, name, cmd.Int("budget"))
			if err != nil {
				return err
			}
			fmt.Printf("Workspace: %s\n", report.Workspace)
			fmt.Printf("%-56s %12s %12s\n", "FILE", "CHARS", "EST. TOKENS")
			fmt.Println(strings.Repeat("-", 84))
			for _, item := range report.Items {
				fmt.Printf("%-56s %12d %12d\n", item.Path, item.Chars, item.Tokens)
			}
			fmt.Println(strings.Repeat("-", 84))
			fmt.Printf("%-56s %12d %12d\n", "TOTAL", report.Chars, report.Tokens)
			if report.Budget > 0 {
				percent := float64(report.Tokens) / float64(report.Budget) * 100
				fmt.Printf("Budget: %d tokens (%.1f%% used)\n", report.Budget, percent)
				if report.Tokens > report.Budget {
					fmt.Println("Warning: estimate exceeds the configured budget.")
				}
			}
			fmt.Println("Estimate uses Unicode characters / 4; actual model tokenization varies.")
			return nil
		},
	}
}

func (a *App) openCommand() *urfave.Command {
	return &urfave.Command{
		Name:  "open",
		Usage: "prepare a fresh LLM handoff in the selected delivery format",
		Flags: []urfave.Flag{
			&urfave.StringFlag{Name: "format", Aliases: []string{"f"}, Value: string(domain.BundleFormatFlat), Usage: "delivery format: flat, prompt, zip, or tree"},
		},
		Action: func(_ context.Context, cmd *urfave.Command) error {
			root, err := a.currentRoot()
			if err != nil {
				return err
			}
			name := ""
			if cmd.Args().Len() > 0 {
				name = cmd.Args().First()
			}
			format := domain.BundleFormat(strings.ToLower(strings.TrimSpace(cmd.String("format"))))
			switch format {
			case domain.BundleFormatFlat, domain.BundleFormatPrompt, domain.BundleFormatZip, domain.BundleFormatTree:
			default:
				return fmt.Errorf("unknown --format %q (valid: flat, prompt, zip, tree)", format)
			}
			bundle, err := a.service.OpenDelivery(root, name, format)
			if err == nil {
				switch format {
				case domain.BundleFormatPrompt:
					fmt.Printf("Copy-and-paste prompt: %s\n", bundle)
				case domain.BundleFormatZip:
					fmt.Printf("Flat ZIP bundle: %s\n", bundle)
				default:
					fmt.Printf("Fresh %s bundle: %s\n", format, bundle)
				}
			}
			return err
		},
	}
}

func (a *App) applyCommand() *urfave.Command {
	return &urfave.Command{
		Name:  "apply",
		Usage: "inspect and safely apply an LLM response ZIP",
		Flags: []urfave.Flag{&urfave.BoolFlag{Name: "dry-run", Usage: "inspect the ZIP without changing project files"}},
		Action: func(_ context.Context, cmd *urfave.Command) error {
			if cmd.Args().Len() != 1 {
				return fmt.Errorf("usage: mcm apply <zip-path> [--dry-run]")
			}
			root, err := a.currentRoot()
			if err != nil {
				return err
			}
			zipPath, err := filepath.Abs(cmd.Args().First())
			if err != nil {
				return err
			}
			preview, err := a.service.InspectZip(root, zipPath)
			if err != nil {
				return err
			}
			printApplyPreview(preview)
			if cmd.Bool("dry-run") {
				fmt.Println("Dry run: no files were changed.")
				return nil
			}
			includeProtected := true
			if core.IsProtectedApplyConfirmation(preview) {
				includeProtected = confirmProtectedChanges(preview)
			}
			report, err := a.service.ApplyZip(root, zipPath, includeProtected, false)
			if err != nil {
				return err
			}
			fmt.Printf("Applied %d file(s); skipped %d protected file(s); unchanged %d file(s).\n", len(report.Applied), len(report.Skipped), len(report.Unchanged))
			if len(report.Skipped) > 0 {
				fmt.Printf("Skipped files were saved for review under: %s\n", report.RejectedDir)
			}
			if len(report.Applied) > 0 {
				fmt.Println("Pre-apply source backups were saved in this workspace for `mcm task fix`.")
			}
			return nil
		},
	}
}

func printApplyPreview(report domain.ApplyReport) {
	fmt.Println("ZIP contents:")
	for _, entry := range report.Entries {
		state := "unchanged"
		if entry.Changed {
			state = "will update"
		}
		if entry.Protected && entry.Changed {
			state += " [protected]"
		}
		fmt.Printf("  %-42s %-32s %s\n", entry.Path, entry.Kind, state)
	}
}

func confirmProtectedChanges(report domain.ApplyReport) bool {
	fmt.Println("\nThe ZIP contains protected changes:")
	for _, entry := range report.Entries {
		if entry.Changed && entry.Protected {
			fmt.Printf("  - %s (%s)\n", entry.Path, entry.Kind)
		}
	}
	fmt.Print("Apply these protected changes as well? [y/N]: ")
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil && answer == "" {
		return false
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}
