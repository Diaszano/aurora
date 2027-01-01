package hook

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func newRepo(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "repo")
	for _, dir := range []string{".git", "docs", "sub", ".worktrees/x/docs"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(
		filepath.Join(root, "main.go"),
		[]byte("package main\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(
		filepath.Join(root, ".worktrees", "x", ".git"),
		[]byte("gitdir: x\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../main.go", filepath.Join(root, "docs", "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../new.go", filepath.Join(root, "docs", "new.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("loop.md", filepath.Join(root, "docs", "loop.md")); err != nil {
		t.Fatal(err)
	}
	dangling := map[string]string{
		"dangling-loop.md": "nonexistent/../dangling-loop.md",
		"cycle-a.md":       "nonexistent/../cycle-b.md",
		"cycle-b.md":       "nonexistent/../cycle-a.md",
	}
	for name, target := range dangling {
		if err := os.Symlink(target, filepath.Join(root, "docs", name)); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestGuard(t *testing.T) {
	root := newRepo(t)
	sibling := root + "-other"
	if err := os.MkdirAll(sibling, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		input   toolInput
		cwd     string
		project string
		agentID string
		off     bool
		noState bool
		blocked bool
	}{
		{name: "source file", input: toolInput{FilePath: root + "/main.go"}, blocked: true},
		{name: "new folder", input: toolInput{FilePath: root + "/new/deep/file.go"}, blocked: true},
		{name: "markdown at root", input: toolInput{FilePath: root + "/README.md"}, blocked: true},
		{
			name:    "script in docs",
			input:   toolInput{FilePath: root + "/docs/script.sh"},
			blocked: true,
		},
		{
			name:    "markdown link to source",
			input:   toolInput{FilePath: root + "/docs/link.md"},
			blocked: true,
		},
		{
			name:    "dot-dot path",
			input:   toolInput{FilePath: root + "/docs/../main.go"},
			blocked: true,
		},
		{
			name:    "markdown dangling link to missing source",
			input:   toolInput{FilePath: root + "/docs/new.md"},
			blocked: true,
		},
		{name: "relative path", input: toolInput{FilePath: "main.go"}, cwd: root, blocked: true},
		{name: "notebook", input: toolInput{NotebookPath: root + "/a.ipynb"}, blocked: true},
		{
			name:    "project in subfolder",
			input:   toolInput{FilePath: root + "/main.go"},
			project: root + "/sub",
			blocked: true,
		},
		{
			name:    "root through a symlink",
			input:   toolInput{FilePath: root + "/main.go"},
			project: link,
			blocked: true,
		},
		{
			name:    "worktree source",
			input:   toolInput{FilePath: root + "/.worktrees/x/main.go"},
			blocked: true,
		},
		{name: "plan in docs", input: toolInput{FilePath: root + "/docs/plan.md"}},
		{name: "nested plan in docs", input: toolInput{FilePath: root + "/docs/a/b/plan.MD"}},
		{name: "aurora folder", input: toolInput{FilePath: root + "/.aurora/deepwork/x.md"}},
		{name: "worktree plan", input: toolInput{FilePath: root + "/.worktrees/x/docs/plan.md"}},
		{name: "other folder", input: toolInput{FilePath: outside + "/a.go"}},
		{name: "sibling with the same prefix", input: toolInput{FilePath: sibling + "/a.go"}},
		{name: "subagent", input: toolInput{FilePath: root + "/main.go"}, agentID: "agent-1"},
		{name: "mode off", input: toolInput{FilePath: root + "/main.go"}, off: true},
		{name: "no state", input: toolInput{FilePath: root + "/main.go"}, noState: true},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			isolate(t)
			cwd, project := c.cwd, c.project
			if cwd == "" {
				cwd = root
			}
			if project == "" {
				project = root
			}
			t.Setenv("CLAUDE_PROJECT_DIR", project)
			if !c.noState {
				if err := saveState("s1", state{On: !c.off}); err != nil {
					t.Fatal(err)
				}
			}
			err := guard(event{SessionID: "s1", CWD: cwd, AgentID: c.agentID, ToolInput: c.input})
			if !c.blocked {
				if err != nil {
					t.Errorf("error = %v, expected nil", err)
				}
				return
			}
			if !errors.Is(err, ErrBlocked) {
				t.Fatalf("error = %v, expected ErrBlocked", err)
			}
			for _, s := range []string{"aurora:executor", "aurora:designer", "/aurora off"} {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("message does not contain %q: %v", s, err)
				}
			}
		})
	}
}

func TestGuardOutsideGit(t *testing.T) {
	proj := t.TempDir()
	for _, name := range []string{"main.go", "docs/script.sh", "sub/docs/plan.md", "docs/plan.md", "docs/a/plan.md", ".aurora/x.md"} {
		path := filepath.Join(proj, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name    string
		file    string
		blocked bool
	}{
		{name: "plan in docs", file: "docs/plan.md"},
		{name: "nested plan in docs", file: "docs/a/plan.md"},
		{name: "aurora folder", file: ".aurora/x.md"},
		{name: "source file", file: "main.go", blocked: true},
		{name: "script in docs", file: "docs/script.sh", blocked: true},
		{name: "plan in a subfolder docs", file: "sub/docs/plan.md", blocked: true},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("CLAUDE_PROJECT_DIR", proj)
			if err := saveState("s1", state{On: true}); err != nil {
				t.Fatal(err)
			}
			err := guard(
				event{
					SessionID: "s1",
					CWD:       proj,
					ToolInput: toolInput{FilePath: filepath.Join(proj, c.file)},
				},
			)
			if c.blocked != errors.Is(err, ErrBlocked) || (!c.blocked && err != nil) {
				t.Errorf("error = %v, blocked expected %v", err, c.blocked)
			}
		})
	}
}

func TestGuardErrors(t *testing.T) {
	root := newRepo(t)
	tests := []struct {
		name    string
		session string
		input   toolInput
		corrupt bool
	}{
		{
			name:    "corrupted state",
			session: "s1",
			input:   toolInput{FilePath: root + "/main.go"},
			corrupt: true,
		},
		{
			name:    "session ID with a path",
			session: "../x",
			input:   toolInput{FilePath: root + "/main.go"},
		},
		{name: "no file path", session: "s1"},
		{
			name:    "link cycle in docs",
			session: "s1",
			input:   toolInput{FilePath: root + "/docs/loop.md"},
		},
		{
			name:    "dangling symlink loop",
			session: "s1",
			input:   toolInput{FilePath: root + "/docs/dangling-loop.md"},
		},
		{
			name:    "dangling symlink two-node cycle",
			session: "s1",
			input:   toolInput{FilePath: root + "/docs/cycle-a.md"},
		},
	}
	for _, c := range tests {
		t.Run(c.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("CLAUDE_PROJECT_DIR", root)
			if err := saveState("s1", state{On: true}); err != nil {
				t.Fatal(err)
			}
			if c.corrupt {
				path, err := statePath("s1")
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			err := guard(event{SessionID: c.session, CWD: root, ToolInput: c.input})
			if err == nil || errors.Is(err, ErrBlocked) {
				t.Errorf("error = %v, expected an error other than ErrBlocked", err)
			}
		})
	}
}

func TestGuardToolName(t *testing.T) {
	isolate(t)
	if err := saveState("s1", state{On: true}); err != nil {
		t.Fatal(err)
	}
	root := newRepo(t)
	t.Setenv("CLAUDE_PROJECT_DIR", root)
	if err := guard(event{SessionID: "s1", CWD: root, ToolName: "Read"}); err != nil {
		t.Errorf("non-edit tool returned error: %v", err)
	}
}

func TestGuardClaudeDirExempt(t *testing.T) {
	isolate(t)
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := saveState("s1", state{On: true}); err != nil {
		t.Fatal(err)
	}
	customDir := filepath.Join(t.TempDir(), "custom-claude")
	tests := []struct {
		name      string
		file      string
		home      string
		configDir string
		proj      string
		blocked   bool
	}{
		{
			name: "default claude plan",
			file: filepath.Join(home, ".claude", "plans", "p.md"),
			home: home,
			proj: home,
		},
		{
			name: "default claude project memory",
			file: filepath.Join(home, ".claude", "projects", "x", "MEMORY.md"),
			home: home,
			proj: home,
		},
		{
			name:    "default claude settings blocked",
			file:    filepath.Join(home, ".claude", "settings.json"),
			home:    home,
			proj:    home,
			blocked: true,
		},
		{
			name:    "dotfiles file blocked",
			file:    filepath.Join(home, ".bashrc"),
			home:    home,
			proj:    home,
			blocked: true,
		},
		{
			name:      "custom claude config dir",
			file:      filepath.Join(customDir, "plans", "p.md"),
			configDir: customDir,
			proj:      customDir,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HOME", tt.home)
			t.Setenv("CLAUDE_CONFIG_DIR", tt.configDir)
			t.Setenv("CLAUDE_PROJECT_DIR", tt.proj)
			err := guard(event{
				SessionID: "s1",
				CWD:       tt.proj,
				ToolName:  "Write",
				ToolInput: toolInput{FilePath: tt.file},
			})
			if tt.blocked != errors.Is(err, ErrBlocked) || (!tt.blocked && err != nil) {
				t.Errorf("error = %v, blocked expected %v", err, tt.blocked)
			}
		})
	}
}

func TestGuardCaseInsensitive(t *testing.T) {
	if !withinCase("/Users/Dev/App", "/users/dev/app/main.go", true) {
		t.Error("expected case-insensitive path inside root to match")
	}
	if withinCase("/Users/Dev/App", "/users/dev/app-other/main.go", true) {
		t.Error("expected sibling with same prefix not to match")
	}
	if !exemptCase("/users/dev/app/Docs/plan.MD", "/Users/Dev/App", true) {
		t.Error("expected Docs/plan.MD to be exempt on case-insensitive FS")
	}
	if !exemptCase("/users/dev/app/.Aurora/config.jsonc", "/Users/Dev/App", true) {
		t.Error("expected .Aurora/config.jsonc to be exempt on case-insensitive FS")
	}
	if exemptCase("/users/dev/app/main.go", "/Users/Dev/App", true) {
		t.Error("expected main.go not to be exempt")
	}
}
