package infra

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

type Launcher interface {
	Edit(command, file string) error
	Open(command, target string) error
}

type OSLauncher struct{}

func NewOSLauncher() OSLauncher { return OSLauncher{} }

func (OSLauncher) Edit(command, file string) error {
	if strings.TrimSpace(command) == "" {
		command = os.Getenv("EDITOR")
	}
	if strings.TrimSpace(command) == "" {
		if runtime.GOOS == "windows" {
			command = "notepad"
		} else {
			command = "vi"
		}
	}
	args, err := splitCommand(command)
	if err != nil || len(args) == 0 {
		return fmt.Errorf("invalid editor command %q", command)
	}
	args = append(args, file)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

func (OSLauncher) Open(command, target string) error {
	var args []string
	custom := strings.TrimSpace(command) != ""
	if custom {
		parsed, err := splitCommand(command)
		if err != nil || len(parsed) == 0 {
			return fmt.Errorf("invalid file manager command %q", command)
		}
		args = append(parsed, target)
	} else {
		switch runtime.GOOS {
		case "windows":
			args = []string{"explorer", target}
		case "darwin":
			args = []string{"open", target}
		default:
			args = []string{"xdg-open", target}
		}
	}
	process := exec.Command(args[0], args[1:]...)
	if custom {
		// A custom manager may be a terminal file browser (for example, ranger).
		process.Stdin, process.Stdout, process.Stderr = os.Stdin, os.Stdout, os.Stderr
		return process.Run()
	}
	return process.Start()
}

// splitCommand supports simple quoted arguments without evaluating a shell.
// This deliberately avoids shell expansion and command injection.
func splitCommand(input string) ([]string, error) {
	var args []string
	var current strings.Builder
	var quote rune
	escaped := false
	inToken := false
	runes := []rune(input)
	for i, r := range runes {
		if escaped {
			current.WriteRune(r)
			escaped = false
			inToken = true
			continue
		}
		if r == '\\' && quote != '\'' && i+1 < len(runes) {
			next := runes[i+1]
			if next == ' ' || next == '\t' || next == '\n' || next == '\'' || next == '"' || next == '\\' {
				escaped = true
				inToken = true
				continue
			}
			// Preserve ordinary backslashes in quoted Windows executable paths.
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				current.WriteRune(r)
			}
			inToken = true
			continue
		}
		if r == '\'' || r == '"' {
			quote = r
			inToken = true
			continue
		}
		if r == ' ' || r == '\t' || r == '\n' {
			if inToken {
				args = append(args, current.String())
				current.Reset()
				inToken = false
			}
			continue
		}
		current.WriteRune(r)
		inToken = true
	}
	if escaped || quote != 0 {
		return nil, fmt.Errorf("unterminated escape or quote")
	}
	if inToken {
		args = append(args, current.String())
	}
	return args, nil
}
