package launch

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Diaszano/aurora/internal/team"
)

const defaultTeam = "explorer=haiku,oracle=opus,designer=sonnet,executor=sonnet"

func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	xdg := filepath.Join(home, ".config")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Chdir(t.TempDir())
	return xdg
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func fakeClaude(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRunErrors(t *testing.T) {
	isolate(t)
	t.Setenv("PATH", t.TempDir())
	if err := Run([]string{"--executor", "gpt"}, os.Environ()); err == nil ||
		!strings.Contains(err.Error(), "invalid model") {
		t.Errorf("invalid model: err = %v", err)
	}
	if err := Run(nil, os.Environ()); err == nil ||
		!strings.Contains(err.Error(), "claude command not found") {
		t.Errorf("no claude in PATH: err = %v", err)
	}
}

func TestRunConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		file func(xdg string) string
	}{
		{"project", func(string) string { return filepath.Join(".aurora", "config.json") }},
		{"global", func(xdg string) string { return filepath.Join(xdg, "aurora", "config.json") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			xdg := isolate(t)
			path := tt.file(xdg)
			writeFile(t, path, "{bad")
			t.Setenv("PATH", fakeClaude(t, "#!/bin/sh\nexit 9\n"))
			err := Run(nil, os.Environ())
			if err == nil || !strings.Contains(err.Error(), path) {
				t.Errorf("invalid config: err = %v, expected to contain %q", err, path)
			}
		})
	}
}

func TestRunExecsClaude(t *testing.T) {
	if os.Getenv("AURORA_TEST_EXEC") == "1" {
		t.Fatal(Run([]string{"fable", "haiku", "-p", "do this"}, os.Environ()))
	}
	xdg := isolate(t)
	writeFile(t, filepath.Join(xdg, "aurora", "config.json"),
		`{"presets":{"default":{"designer":{"model":"opus"}}}}`)
	dir := fakeClaude(t, "#!/bin/sh\nprintf '%s\\n' \"$AURORA_TEAM\" \"$@\"\nexit 7\n")

	p, err := team.Resolve(
		"",
		team.Preset{"executor": {Model: "haiku"}},
		team.Config{},
		team.Config{Presets: map[string]team.Preset{"default": {"designer": {Model: "opus"}}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	agents, err := team.AgentsJSON(p)
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestRunExecsClaude$")
	cmd.Env = mergeEnv(os.Environ(), []string{"AURORA_TEST_EXEC=1", "PATH=" + dir})
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("claude's exit code should pass through unchanged: %v", err)
	}
	want := "explorer=haiku,oracle=opus,designer=opus,executor=haiku\n" +
		"--agents\n" + agents + "\n--model\nfable\n-p\ndo this\n"
	if string(out) != want {
		t.Errorf("output = %q, expected %q", out, want)
	}
}

func TestRunConfigJSONCAndConflict(t *testing.T) {
	if os.Getenv("AURORA_TEST_JSONC") == "1" {
		t.Fatal(Run(nil, os.Environ()))
	}
	xdg := isolate(t)
	writeFile(
		t,
		filepath.Join(xdg, "aurora", "config.jsonc"),
		"{\n  // global jsonc\n"+
			"  \"presets\": { \"default\": { \"executor\": { \"model\": \"haiku\", }, }, },\n}\n",
	)
	writeFile(t, filepath.Join(".aurora", "config.json"), `{}`)
	writeFile(t, filepath.Join(".aurora", "config.jsonc"), `{}`)
	t.Setenv("PATH", fakeClaude(t, "#!/bin/sh\nexit 0\n"))
	if err := Run(nil, os.Environ()); err == nil ||
		!strings.Contains(err.Error(), "config.jsonc") ||
		!strings.Contains(err.Error(), "config.json") {
		t.Errorf("conflict err = %v, expected both paths", err)
	}
	if err := os.Remove(filepath.Join(".aurora", "config.json")); err != nil {
		t.Fatal(err)
	}
	dir := fakeClaude(t, "#!/bin/sh\nprintf '%s\\n' \"$AURORA_TEAM\"\nexit 7\n")
	cmd := exec.Command(os.Args[0], "-test.run=^TestRunConfigJSONCAndConflict$")
	cmd.Env = mergeEnv(os.Environ(), []string{"AURORA_TEST_JSONC=1", "PATH=" + dir})
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(out), "executor=haiku") {
		t.Errorf("output = %q, expected executor=haiku from config.jsonc", out)
	}
}

func TestCommand(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		args []string
		env  []string
	}{
		{
			"defaults",
			nil,
			nil,
			[]string{
				"AURORA_TEAM=" + defaultTeam,
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"named options",
			[]string{
				"--orchestrator",
				"sonnet",
				"--executor",
				"haiku",
				"--reviewer",
				"sonnet",
				"--resume",
				"abc",
			},
			[]string{"--model", "sonnet", "--resume", "abc"},
			[]string{"AURORA_TEAM=explorer=haiku,oracle=sonnet,designer=sonnet,executor=haiku"},
		},
		{
			"option with = after claude's own options",
			[]string{"--resume", "abc", "--reviewer=haiku"},
			[]string{"--resume", "abc"},
			[]string{
				"AURORA_TEAM=explorer=haiku,oracle=haiku,designer=sonnet,executor=sonnet",
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"last --reviewer and --oracle: the last one wins",
			[]string{"--reviewer", "haiku", "--oracle", "fable"},
			nil,
			[]string{
				"AURORA_TEAM=explorer=haiku,oracle=fable,designer=sonnet,executor=sonnet",
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"shortcut with empty and spaced arguments",
			[]string{"fable", "haiku", "do this", ""},
			[]string{"--model", "fable", "do this", ""},
			[]string{"AURORA_TEAM=explorer=haiku,oracle=opus,designer=sonnet,executor=haiku"},
		},
		{
			"prompt that starts with a model name",
			[]string{"opus do this"},
			[]string{"opus do this"},
			[]string{
				"AURORA_TEAM=" + defaultTeam,
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"full ID for the orchestrator",
			[]string{"--orchestrator", "claude-opus-5-6", "-c"},
			[]string{"--model", "claude-opus-5-6", "-c"},
			[]string{"AURORA_TEAM=" + defaultTeam},
		},
		{
			"claude option with = passes unchanged",
			[]string{"--model=haiku", "-p", "hi"},
			[]string{"--model=haiku", "-p", "hi"},
			[]string{
				"AURORA_TEAM=" + defaultTeam,
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"nothing after -- is interpreted",
			[]string{"mcp", "add", "x", "--", "cmd", "--executor", "y"},
			[]string{"mcp", "add", "x", "--", "cmd", "--executor", "y"},
			[]string{
				"AURORA_TEAM=" + defaultTeam,
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"--agents after -- passes unchanged",
			[]string{"--", "--agents", "{}", "--preset", "x"},
			[]string{"--", "--agents", "{}", "--preset", "x"},
			[]string{
				"AURORA_TEAM=" + defaultTeam,
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"cheap preset without orchestrator by flag",
			[]string{"--preset", "cheap"},
			nil,
			[]string{
				"AURORA_TEAM=explorer=haiku,oracle=opus,designer=haiku,executor=haiku",
				"ANTHROPIC_MODEL=sonnet",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"preset with = and orchestrator by flag",
			[]string{"--preset=cheap", "--orchestrator", "fable"},
			[]string{"--model", "fable"},
			[]string{"AURORA_TEAM=explorer=haiku,oracle=opus,designer=haiku,executor=haiku"},
		},
		{
			"roles swapped by flag",
			[]string{"--oracle", "fable", "--explorer", "sonnet", "--designer", "opus"},
			nil,
			[]string{
				"AURORA_TEAM=explorer=sonnet,oracle=fable,designer=opus,executor=sonnet",
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"executor with full ID",
			[]string{"--executor", "claude-sonnet-5-5"},
			nil,
			[]string{
				"AURORA_TEAM=explorer=haiku,oracle=opus,designer=sonnet,executor=claude-sonnet-5-5",
				"ANTHROPIC_MODEL=opus",
				"AURORA_UNSET_MODEL=1",
			},
		},
		{
			"positional shortcut with full ID and the rest",
			[]string{"fable", "claude-haiku-5-5", "-c"},
			[]string{"--model", "fable", "-c"},
			[]string{
				"AURORA_TEAM=explorer=haiku,oracle=opus,designer=sonnet,executor=claude-haiku-5-5",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, err := parse(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			p, err := team.Resolve(l.preset, l.flags, team.Config{}, team.Config{})
			if err != nil {
				t.Fatal(err)
			}
			args, env, err := l.command(p, false)
			if err != nil {
				t.Fatal(err)
			}
			agents, err := team.AgentsJSON(p)
			if err != nil {
				t.Fatal(err)
			}
			if want := append([]string{"--agents", agents}, tt.args...); !slices.Equal(args, want) {
				t.Errorf("args = %q, expected %q", args, want)
			}
			if !slices.Equal(env, tt.env) {
				t.Errorf("env = %q, expected %q", env, tt.env)
			}
		})
	}
}

func TestCommandExistingAnthropicModel(t *testing.T) {
	l, err := parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	p, err := team.Resolve("", l.flags, team.Config{}, team.Config{})
	if err != nil {
		t.Fatal(err)
	}
	_, env, err := l.command(p, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"AURORA_TEAM=" + defaultTeam, "ANTHROPIC_MODEL=opus"}
	if !slices.Equal(env, want) {
		t.Errorf("env = %q, expected %q", env, want)
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want string
	}{
		{"invalid executor", []string{"--executor", "gpt"}, "invalid model"},
		{"reviewer without value", []string{"--reviewer"}, "invalid model"},
		{"empty reviewer", []string{"--reviewer="}, "invalid model"},
		{"oracle with extra text", []string{"--oracle", "claude-x, y"}, "invalid model"},
		{"preset without value", []string{"--preset"}, "--preset"},
		{"empty preset", []string{"--preset="}, "--preset"},
		{"agents as separate argument", []string{"--agents", "{}"}, "--agents"},
		{"agents with =", []string{"--agents={}"}, "--agents"},
		{"preset before another flag", []string{"--preset", "--oracle", "fable"}, "--preset"},
		{
			"orchestrator flag with --model",
			[]string{"--orchestrator", "sonnet", "--model", "haiku"},
			"--model",
		},
		{"positional orchestrator with --model", []string{"opus", "--model=haiku"}, "--model"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse(tt.in)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("parse(%q) err = %v, expected to contain %q", tt.in, err, tt.want)
			}
		})
	}
}

func TestLookPath(t *testing.T) {
	t.Setenv("PATH", "")
	execDir := fakeClaude(t, "#!/bin/sh\nexit 0\n")
	got, err := lookPath("claude", execDir)
	if err != nil || got != filepath.Join(execDir, "claude") {
		t.Errorf("lookPath(execDir) = %q, %v", got, err)
	}

	noExecDir := t.TempDir()
	noExec := filepath.Join(noExecDir, "claude")
	if err := os.WriteFile(noExec, []byte("#!/bin/sh\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := lookPath("claude", noExecDir); err == nil ||
		!strings.Contains(err.Error(), "not executable") {
		t.Errorf("lookPath(noExecDir) err = %v, expected not executable", err)
	}

	if _, err := lookPath("claude", t.TempDir()); err == nil ||
		!strings.Contains(err.Error(), "claude command not found in PATH") {
		t.Errorf("lookPath(empty) err = %v", err)
	}

	t.Chdir(execDir)
	if _, err := lookPath("claude", "."); !errors.Is(err, exec.ErrDot) {
		t.Errorf("lookPath(.) err = %v, expected exec.ErrDot", err)
	}
}

func TestMergeEnv(t *testing.T) {
	got := mergeEnv(
		[]string{"PATH=/bin", "AURORA_TEAM=x", "AURORA_TEAM_EXTRA=keep"},
		[]string{"AURORA_TEAM=y"},
	)
	want := []string{"PATH=/bin", "AURORA_TEAM_EXTRA=keep", "AURORA_TEAM=y"}
	if !slices.Equal(got, want) {
		t.Errorf("mergeEnv = %q, expected %q", got, want)
	}
}
