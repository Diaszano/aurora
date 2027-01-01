package main

import (
	"encoding/json"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Diaszano/aurora"
)

func TestRunOwnCommands(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tests := []struct {
		arg  string
		want string
	}{
		{"--help", "claude --help"},
		{"--help", "--preset"},
		{"-h", "claude --help"},
		{"--version", "aurora " + aurora.Version() + "\n"},
		{"-v", "aurora " + aurora.Version() + "\n"},
	}
	for _, tt := range tests {
		var stdout, stderr strings.Builder
		if code := run([]string{tt.arg}, strings.NewReader(""), &stdout, &stderr); code != 0 {
			t.Errorf("%s: code = %d, stderr = %q", tt.arg, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), tt.want) {
			t.Errorf("%s: stdout = %q, expected to contain %q", tt.arg, stdout.String(), tt.want)
		}
	}
}

func TestRunPassesThrough(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Chdir(t.TempDir())
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{nil, {"-p", "--version"}, {"-p", "--help"}, {"-p", "hook"}} {
		var stdout, stderr strings.Builder
		code := run(args, strings.NewReader(""), &stdout, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), "claude command not found") {
			t.Errorf("%q: code = %d, stderr = %q", args, code, stderr.String())
		}
	}
}

func TestRunHookError(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{"hook"}, strings.NewReader("{"), &stdout, &stderr)
	if code != 1 || stdout.String() != "" || !strings.HasPrefix(stderr.String(), "aurora: ") {
		t.Errorf("code = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}

func TestRunHookBlocked(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("CLAUDE_ENV_FILE", "")
	t.Setenv("AURORA_TEAM", "explorer=haiku,oracle=opus,designer=sonnet,executor=haiku")
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_PROJECT_DIR", root)

	start := `{"hook_event_name":"SessionStart","session_id":"s1","source":"startup"}`
	var stdout, stderr strings.Builder
	if code := run([]string{"hook"}, strings.NewReader(start), &stdout, &stderr); code != 0 {
		t.Fatalf("SessionStart: code = %d, stderr = %q", code, stderr.String())
	}

	edit, err := json.Marshal(map[string]any{
		"hook_event_name": "PreToolUse",
		"session_id":      "s1",
		"cwd":             root,
		"tool_name":       "Write",
		"tool_input":      map[string]string{"file_path": filepath.Join(root, "main.go")},
	})
	if err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"hook"}, strings.NewReader(string(edit)), &stdout, &stderr); code != 2 {
		t.Errorf("PreToolUse: code = %d, expected 2", code)
	}
	if stdout.String() != "" || !strings.Contains(stderr.String(), "aurora:executor") {
		t.Errorf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
	}
}

func TestRunTemplate(t *testing.T) {
	var stdout, stderr strings.Builder
	if code := run([]string{"template"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("template summary: code = %d, stderr = %q", code, stderr.String())
	}
	for _, want := range []string{"pro", "max", "ultra"} {
		if !strings.Contains(stdout.String(), want) {
			t.Errorf("summary missing %q: %q", want, stdout.String())
		}
	}

	for _, plan := range []string{"pro", "max", "ultra"} {
		stdout.Reset()
		stderr.Reset()
		if code := run(
			[]string{"template", plan},
			strings.NewReader(""),
			&stdout,
			&stderr,
		); code != 0 {
			t.Errorf("template %s: code = %d, stderr = %q", plan, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), `"preset": "`+plan+`"`) {
			t.Errorf("template %s missing preset header", plan)
		}
	}

	for _, args := range [][]string{{"template", "free"}, {"template", "pro", "extra"}} {
		stdout.Reset()
		stderr.Reset()
		if code := run(args, strings.NewReader(""), &stdout, &stderr); code != 2 {
			t.Errorf("%v: code = %d, want 2", args, code)
		}
	}
}

func TestHookCommand(t *testing.T) {
	raw, err := os.ReadFile("../../plugin/hooks/hooks.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Hooks map[string][]struct {
			Matcher string `json:"matcher"`
			Hooks   []struct {
				Command string `json:"command"`
			} `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatal(err)
	}
	events := slices.Sorted(maps.Keys(cfg.Hooks))
	want := []string{"PreToolUse", "SessionStart", "UserPromptExpansion"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %v, expected %v", events, want)
	}
	if got := cfg.Hooks["PreToolUse"][0].Matcher; got != "Edit|Write|NotebookEdit" {
		t.Errorf("PreToolUse matcher = %q, expected Edit|Write|NotebookEdit", got)
	}
	command := cfg.Hooks["SessionStart"][0].Hooks[0].Command
	if !strings.Contains(command, "exec aurora hook") {
		t.Errorf("command = %q, expected exec aurora hook", command)
	}
	for _, event := range events {
		if got := cfg.Hooks[event][0].Hooks[0].Command; got != command {
			t.Errorf("%s command = %q, expected %q", event, got, command)
		}
	}

	fake := t.TempDir()
	script := "#!/bin/sh\necho \"$AURORA_HOOK $*\"\n"
	if err := os.WriteFile(filepath.Join(fake, "aurora"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	empty := t.TempDir()

	const team = "AURORA_TEAM=explorer=haiku,oracle=opus,designer=sonnet,executor=haiku"
	tests := []struct {
		name string
		path string
		env  []string
		want string
	}{
		{"aurora session", fake, []string{team}, "1 hook\n"},
		{"plain claude", fake, nil, "1 hook\n"},
		{"no aurora in PATH", empty, []string{team}, ""},
		{"already inside the hook", fake, []string{team, "AURORA_HOOK=1"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := append([]string{"PATH=" + tt.path}, tt.env...)
			cmd := exec.Command("/bin/sh", "-c", command)
			cmd.Env = env
			out, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			if string(out) != tt.want {
				t.Errorf("output = %q, expected %q", out, tt.want)
			}
		})
	}
}
