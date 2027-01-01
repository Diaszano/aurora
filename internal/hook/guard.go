package hook

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/Diaszano/gocore/envx"

	"github.com/Diaszano/aurora/internal/team"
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
	if !within(root, file) || exempt(file, root) {
		return nil
	}
	return ErrBlocked
}

func exempt(file, root string) bool {
	for _, base := range []string{team.Root(filepath.Dir(file)), root} {
		rel, err := filepath.Rel(base, file)
		if err != nil {
			continue
		}
		top, _, nested := strings.Cut(rel, string(filepath.Separator))
		if nested &&
			(top == ".aurora" || (top == "docs" && strings.EqualFold(filepath.Ext(file), ".md"))) {
			return true
		}
	}
	return false
}

func within(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func resolve(path string) (string, error) {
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
			return resolve(filepath.Join(target, rest))
		}
		parent := filepath.Dir(existing)
		if parent == existing {
			return "", err
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = parent
	}
}
