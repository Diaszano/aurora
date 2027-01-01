package hook

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Diaszano/aurora"
)

const teamValue = "explorer=haiku,oracle=opus,designer=sonnet,executor=haiku"

var testNow = time.Now()

const startup = `{"hook_event_name":"SessionStart","session_id":"s1","source":"startup"}`

const compact = `{"hook_event_name":"SessionStart","session_id":"s1","source":"compact"}`

func runInput(t *testing.T, input string) string {
	t.Helper()
	var stdout bytes.Buffer
	if err := Run(strings.NewReader(input), &stdout, testNow); err != nil {
		t.Fatalf("error = %v", err)
	}
	return stdout.String()
}

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
		want  []string
	}{
		{
			name:  "opens",
			input: startup,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "resumes",
			input: `{"hook_event_name":"SessionStart","session_id":"s1","source":"resume"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "clears",
			input: `{"hook_event_name":"SessionStart","session_id":"s1","source":"clear"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "compacts",
			input: compact,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`},
		},
		{
			name:  "AURORA_TEAM missing",
			input: startup,
		},
		{
			name:  "oracle alone",
			input: startup,
			value: "oracle=opus",
		},
		{
			name:  "invalid model",
			input: startup,
			value: "explorer=gpt,oracle=opus,designer=sonnet,executor=haiku",
		},
		{
			name:  "other event",
			input: `{"hook_event_name":"PreToolUse","session_id":"s1"}`,
			value: teamValue,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("AURORA_TEAM", tt.value)
			got := runInput(t, tt.input)
			if len(tt.want) == 0 {
				if got != "" {
					t.Errorf("output = %q, expected empty", got)
				}
				return
			}
			for _, s := range tt.want {
				if !strings.Contains(got, s) {
					t.Errorf("output does not contain %q:\n%s", s, got)
				}
			}
			for _, s := range []string{"argument-hint", "$ARGUMENTS"} {
				if strings.Contains(got, s) {
					t.Errorf("output contains %q:\n%s", s, got)
				}
			}
		})
	}
}

func TestRunInvalidJSON(t *testing.T) {
	var stdout bytes.Buffer
	if err := Run(strings.NewReader("{"), &stdout, testNow); err == nil {
		t.Error("expected an error for invalid JSON")
	}
}

func TestStart(t *testing.T) {
	priors := []state{{}, {On: true, Args: "haiku"}}
	for _, source := range []string{"startup", "resume", "clear"} {
		for _, prior := range priors {
			t.Run(source, func(t *testing.T) {
				isolate(t)
				t.Setenv("AURORA_TEAM", teamValue)
				if err := saveState("s1", prior); err != nil {
					t.Fatal(err)
				}
				input := `{"hook_event_name":"SessionStart","session_id":"s1","source":"` + source + `"}`
				if got := runInput(t, input); !strings.Contains(got, teamValue) {
					t.Errorf("output does not contain the team:\n%s", got)
				}
				got, found, err := loadState("s1")
				if err != nil || !found || got != (state{On: true}) {
					t.Errorf("state = %+v, %v, %v; want {On: true}", got, found, err)
				}
			})
		}
	}
}

func TestStartPlain(t *testing.T) {
	isolate(t)
	if err := saveState("s1", state{On: true, Args: "haiku"}); err != nil {
		t.Fatal(err)
	}
	if got := runInput(
		t,
		`{"hook_event_name":"SessionStart","session_id":"s1","source":"resume"}`,
	); got != "" {
		t.Errorf("output = %q, expected empty", got)
	}
	got, found, err := loadState("s1")
	if err != nil || !found || got != (state{On: true, Args: "haiku"}) {
		t.Errorf("state = %+v, %v, %v; want the previous state", got, found, err)
	}
}

func TestStartPlainClear(t *testing.T) {
	isolate(t)
	if err := saveState("s1", state{On: true, Args: "haiku"}); err != nil {
		t.Fatal(err)
	}
	if got := runInput(
		t,
		`{"hook_event_name":"SessionStart","session_id":"s1","source":"clear"}`,
	); got != "" {
		t.Errorf("output = %q, expected empty", got)
	}
	if _, found, err := loadState("s1"); err != nil || found {
		t.Errorf("found = %v, err = %v; want state removed", found, err)
	}
}

func TestStartWithoutCache(t *testing.T) {
	isolate(t)
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(cache, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cache, "aurora"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AURORA_TEAM", teamValue)
	assertOrder(t, runInput(t, startup), teamValue, "edit guard is off", `Requested arguments: ""`)
}

func TestStartEnvFile(t *testing.T) {
	tests := []struct {
		name       string
		initial    string
		team       string
		unsetModel string
		want       string
	}{
		{
			name:    "with team",
			initial: "export A=1\n",
			team:    teamValue,
			want:    "export A=1\nunset AURORA_TEAM\n",
		},
		{
			name:       "with team and unset model",
			initial:    "export A=1\n",
			team:       teamValue,
			unsetModel: "1",
			want: "export A=1\nunset AURORA_TEAM\n" +
				"unset ANTHROPIC_MODEL\nunset AURORA_UNSET_MODEL\n",
		},
		{
			name:    "without trailing newline",
			initial: "export A=1",
			team:    teamValue,
			want:    "export A=1\nunset AURORA_TEAM\n",
		},
		{
			name:    "already unset",
			initial: "export A=1\nunset AURORA_TEAM\n",
			team:    teamValue,
			want:    "export A=1\nunset AURORA_TEAM\n",
		},
		{name: "without team", initial: "export A=1\n", team: "", want: "export A=1\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			envFile := filepath.Join(t.TempDir(), "env")
			if err := os.WriteFile(envFile, []byte(tt.initial), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("CLAUDE_ENV_FILE", envFile)
			t.Setenv("AURORA_TEAM", tt.team)
			t.Setenv("AURORA_UNSET_MODEL", tt.unsetModel)
			runInput(t, startup)
			raw, err := os.ReadFile(envFile)
			if err != nil {
				t.Fatal(err)
			}
			if string(raw) != tt.want {
				t.Errorf("env file = %q, expected %q", raw, tt.want)
			}
		})
	}
}

func TestVersionWarning(t *testing.T) {
	writePluginJSON := func(t *testing.T, content string) string {
		t.Helper()
		root := t.TempDir()
		dir := filepath.Join(root, ".claude-plugin")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		pluginPath := filepath.Join(dir, "plugin.json")
		if err := os.WriteFile(pluginPath, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return root
	}

	isolate(t)
	t.Setenv("AURORA_TEAM", teamValue)
	t.Setenv("CLAUDE_PLUGIN_ROOT", writePluginJSON(t, `{"version":"`+aurora.Version()+`"}`))
	if got := runInput(t, startup); strings.Contains(got, "Warning:") {
		t.Errorf("matching version produced warning:\n%s", got)
	}

	t.Setenv("CLAUDE_PLUGIN_ROOT", writePluginJSON(t, `{"version":"9.9.9"}`))
	got := runInput(t, startup)
	if !strings.Contains(got, aurora.Version()) || !strings.Contains(got, "9.9.9") {
		t.Errorf("mismatched version missing warning:\n%s", got)
	}

	t.Setenv("CLAUDE_PLUGIN_ROOT", writePluginJSON(t, `{`))
	if got := runInput(t, startup); strings.Contains(got, "Warning:") {
		t.Errorf("invalid plugin.json produced warning:\n%s", got)
	}
}

func TestCompact(t *testing.T) {
	tests := []struct {
		name  string
		prior *state
		team  string
		want  []string
		empty bool
	}{
		{
			name:  "on with team",
			prior: &state{On: true, Args: "haiku opus"},
			team:  teamValue,
			want:  []string{teamValue, `Requested arguments: "haiku opus"`},
		},
		{
			name:  "on without team",
			prior: &state{On: true, Args: "haiku"},
			want: []string{
				"with the models defined in the plugin agents",
				`Requested arguments: "haiku"`,
			},
		},
		{
			name:  "off with team",
			prior: &state{},
			team:  teamValue,
			empty: true,
		},
		{
			name:  "missing without team",
			empty: true,
		},
		{
			name: "missing with team",
			team: teamValue,
			want: []string{teamValue, `Requested arguments: ""`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			t.Setenv("AURORA_TEAM", tt.team)
			if tt.prior != nil {
				if err := saveState("s1", *tt.prior); err != nil {
					t.Fatal(err)
				}
			}
			got := runInput(t, compact)
			if tt.empty {
				if got != "" {
					t.Errorf("output = %q, expected empty", got)
				}
				return
			}
			for _, want := range tt.want {
				if !strings.Contains(got, want) {
					t.Errorf("output does not contain %q:\n%s", want, got)
				}
			}
		})
	}
}

func TestCompactUnreadableState(t *testing.T) {
	isolate(t)
	path, err := statePath("s1")
	if err != nil {
		t.Fatal(err)
	}
	if err := saveState("s1", state{On: true}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AURORA_TEAM", teamValue)
	assertOrder(t, runInput(t, compact), teamValue, "edit guard is off", `Requested arguments: ""`)

	t.Setenv("AURORA_TEAM", "")
	var stdout bytes.Buffer
	if err := Run(strings.NewReader(compact), &stdout, testNow); err == nil {
		t.Error("expected an error without AURORA_TEAM")
	}
}

func assertOrder(t *testing.T, got string, parts ...string) {
	t.Helper()
	last := -1
	for _, part := range parts {
		i := strings.Index(got, part)
		if i <= last {
			t.Errorf("%q is missing or out of order in:\n%s", part, got)
			return
		}
		last = i
	}
}

func TestStartCreatesEnvFile(t *testing.T) {
	isolate(t)
	envFile := filepath.Join(t.TempDir(), "env")
	t.Setenv("CLAUDE_ENV_FILE", envFile)
	t.Setenv("AURORA_TEAM", teamValue)
	runInput(t, startup)
	raw, err := os.ReadFile(envFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "unset AURORA_TEAM\n" {
		t.Errorf("env file = %q, expected %q", raw, "unset AURORA_TEAM\n")
	}
}

func commandEvent(t *testing.T, name, args string) string {
	t.Helper()
	raw, err := json.Marshal(map[string]string{
		"hook_event_name": "UserPromptExpansion",
		"session_id":      "s1",
		"command_name":    name,
		"command_args":    args,
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestCommandInvalidKeepsState(t *testing.T) {
	for _, args := range []string{"gpt", "haiku opus sonnet", "haiku off", "claude-opus-5-6", "off off"} {
		t.Run(args, func(t *testing.T) {
			isolate(t)
			prior := state{On: true, Args: "haiku"}
			if err := saveState("s1", prior); err != nil {
				t.Fatal(err)
			}
			runInput(t, commandEvent(t, "aurora:aurora", args))
			got, found, err := loadState("s1")
			if err != nil || !found || got != prior {
				t.Errorf("state = %+v, %v, %v; want %+v unchanged", got, found, err, prior)
			}
		})
	}
}

func TestCommandInvalidWithoutState(t *testing.T) {
	isolate(t)
	runInput(t, commandEvent(t, "aurora:aurora", "gpt"))
	if _, found, err := loadState("s1"); found || err != nil {
		t.Errorf("found = %v, err = %v; want no state file", found, err)
	}
}

func TestCommand(t *testing.T) {
	tests := []struct {
		name    string
		prior   state
		command string
		args    string
		want    state
	}{
		{name: "empty arguments", command: "aurora:aurora", want: state{On: true}},
		{
			name:    "one model",
			command: "aurora:aurora",
			args:    "haiku",
			want:    state{On: true, Args: "haiku"},
		},
		{
			name:    "mixed case model",
			command: "aurora:aurora",
			args:    "Haiku",
			want:    state{On: true, Args: "haiku"},
		},
		{
			name:    "uppercase two models",
			command: "aurora:aurora",
			args:    "SONNET OPUS",
			want:    state{On: true, Args: "sonnet opus"},
		},
		{
			name:    "spaces",
			command: "aurora:aurora",
			args:    "  haiku   opus ",
			want:    state{On: true, Args: "haiku opus"},
		},
		{name: "unknown model", command: "aurora:aurora", args: "gpt"},
		{name: "three models", command: "aurora:aurora", args: "haiku opus sonnet"},
		{name: "model and off", command: "aurora:aurora", args: "haiku off"},
		{name: "full ID", command: "aurora:aurora", args: "claude-opus-5-6"},
		{name: "other command", command: "other:command", args: "haiku"},
		{name: "off", prior: state{On: true, Args: "haiku"}, command: "aurora:aurora", args: "off"},
		{
			name:    "uppercase off",
			prior:   state{On: true, Args: "haiku"},
			command: "aurora:aurora",
			args:    "OFF",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			if err := saveState("s1", tt.prior); err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(map[string]string{
				"hook_event_name": "UserPromptExpansion",
				"session_id":      "s1",
				"command_name":    tt.command,
				"command_args":    tt.args,
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := runInput(t, string(raw)); got != "" {
				t.Errorf("output = %q, expected empty", got)
			}
			got, _, err := loadState("s1")
			if err != nil || got != tt.want {
				t.Errorf("state = %+v, %v; want %+v", got, err, tt.want)
			}
		})
	}
}
