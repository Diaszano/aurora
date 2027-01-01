package hook

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/Diaszano/gocore/envx"

	"github.com/Diaszano/aurora/internal/team"
)

const (
	maxSymlinks     = 40
	caseInsensitive = runtime.GOOS == "darwin"
)

// ErrBlocked is returned by Run when the edit guard blocks an edit.
var ErrBlocked error = blockedError{}

type blockedError struct{}

func (blockedError) Error() string {
	return "orchestrator mode is on, so this session does not edit project files. Delegate this change to aurora:executor, or to aurora:designer for interface work. Only .aurora/ and Markdown files in docs/ are yours to edit. Do not make the change through Bash or another tool. The user can turn the mode off with /aurora off."
}

func guard(in event) error {
	if in.AgentID != "" {
		return nil
	}
	if in.ToolName != "" &&
		in.ToolName != "Edit" &&
		in.ToolName != "Write" &&
		in.ToolName != "NotebookEdit" {
		return nil
	}
	s, found, err := loadState(in.SessionID)
	if err != nil {
		return err
	}
	if !found || !s.On {
		return nil
	}
	path := in.ToolInput.FilePath
	if path == "" {
		path = in.ToolInput.NotebookPath
	}
	if path == "" {
		return errors.New("tool input has no file path")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(in.CWD, path)
	}
	projectDir, err := envx.GetOr("CLAUDE_PROJECT_DIR", "")
	if err != nil {
		return err
	}
	if projectDir == "" {
		projectDir = in.CWD
	}
	resolved, err := resolve(projectDir)
	if err != nil {
		return err
	}
	root := team.Root(resolved)
	file, err := resolve(path)
	if err != nil {
		return err
	}
	if !within(root, file) || exempt(file, root) || exemptClaude(file) {
		return nil
	}
	return ErrBlocked
}

func exemptClaude(file string) bool {
	dir, _ := envx.GetOr("CLAUDE_CONFIG_DIR", "")
	if dir == "" {
		home, _ := envx.GetOr("HOME", "")
		if home != "" {
			dir = filepath.Join(home, ".claude")
		}
	}
	if dir == "" {
		return false
	}
	resolved, err := resolve(dir)
	if err != nil {
		return false
	}
	return within(filepath.Join(resolved, "projects"), file) ||
		within(filepath.Join(resolved, "plans"), file)
}

func pathEqual(a, b string, fold bool) bool {
	if fold {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func splitPath(p string) []string {
	cleaned := filepath.Clean(p)
	trimmed := strings.TrimLeft(cleaned, string(filepath.Separator))
	if trimmed == "" || trimmed == "." {
		return nil
	}
	return strings.Split(trimmed, string(filepath.Separator))
}

func relWithin(base, target string, fold bool) (string, bool) {
	baseParts := splitPath(base)
	targetParts := splitPath(target)
	if len(targetParts) < len(baseParts) {
		return "", false
	}
	for i, part := range baseParts {
		if !pathEqual(part, targetParts[i], fold) {
			return "", false
		}
	}
	return filepath.Join(targetParts[len(baseParts):]...), true
}

func exempt(file, root string) bool {
	return exemptCase(file, root, caseInsensitive)
}

func exemptCase(file, root string, fold bool) bool {
	for _, base := range []string{team.Root(filepath.Dir(file)), root} {
		rel, ok := relWithin(base, file, fold)
		if !ok {
			continue
		}
		top, _, nested := strings.Cut(rel, string(filepath.Separator))
		if nested &&
			(pathEqual(top, ".aurora", fold) ||
				(pathEqual(top, "docs", fold) && strings.EqualFold(filepath.Ext(file), ".md"))) {
			return true
		}
	}
	return false
}

func within(root, path string) bool {
	return withinCase(root, path, caseInsensitive)
}

func withinCase(root, path string, fold bool) bool {
	_, ok := relWithin(root, path, fold)
	return ok
}

func resolve(path string) (string, error) {
	return resolveDepth(path, 0)
}

func resolveDepth(path string, depth int) (string, error) {
	if depth > maxSymlinks {
		return "", syscall.ELOOP
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	existing, rest := path, ""
	for {
		resolved, err := filepath.EvalSymlinks(existing)
		if err == nil {
			return filepath.Join(resolved, rest), nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if target, linkErr := os.Readlink(existing); linkErr == nil {
			if !filepath.IsAbs(target) {
				target = filepath.Join(filepath.Dir(existing), target)
			}
			return resolveDepth(filepath.Join(target, rest), depth+1)
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			return "", err
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = parent
	}
}
