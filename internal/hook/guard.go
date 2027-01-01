package hook

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/Diaszano/gocore/envx"

	"github.com/Diaszano/orq/internal/team"
)

// ErrBlocked is returned by Run when the edit guard blocks an edit.
var ErrBlocked error = blockedError{}

type blockedError struct{}

func (blockedError) Error() string {
	return "orchestrator mode is on, so this session does not edit project files. Delegate this change to orq:executor, or to orq:designer for interface work. Only .orq/ and Markdown files in docs/ are yours to edit. Do not make the change through Bash or another tool. The user can turn the mode off with /orq off."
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
	project, err := resolve(projectDir)
	if err != nil {
		return err
	}
	file, err := resolve(path)
	if err != nil {
		return err
	}
	if !within(team.Root(project), file) || exempt(file) {
		return nil
	}
	return ErrBlocked
}

func exempt(file string) bool {
	rel, err := filepath.Rel(team.Root(filepath.Dir(file)), file)
	if err != nil {
		return false
	}
	top, _, nested := strings.Cut(rel, string(filepath.Separator))
	if !nested {
		return false
	}
	return top == ".orq" || (top == "docs" && strings.EqualFold(filepath.Ext(file), ".md"))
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
		parent := filepath.Dir(existing)
		if !errors.Is(err, fs.ErrNotExist) || parent == existing {
			return "", err
		}
		rest = filepath.Join(filepath.Base(existing), rest)
		existing = parent
	}
}
