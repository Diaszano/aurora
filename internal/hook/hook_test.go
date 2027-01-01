package hook

import (
	"bytes"
	"strings"
	"testing"
)

const teamValue = "explorer=haiku,oracle=opus,designer=sonnet,executor=haiku"

func TestRun(t *testing.T) {
	tests := []struct {
		name  string
		input string
		value string
		want  []string
	}{
		{
			name:  "opens",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "resumes",
			input: `{"hook_event_name":"SessionStart","source":"resume"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "clears",
			input: `{"hook_event_name":"SessionStart","source":"clear"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "compacts",
			input: `{"hook_event_name":"SessionStart","source":"compact"}`,
			value: teamValue,
			want:  []string{teamValue, "later choice wins"},
		},
		{
			name:  "ORQ_TEAM missing",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
		},
		{
			name:  "oracle alone",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
			value: "oracle=opus",
		},
		{
			name:  "invalid model",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
			value: "explorer=gpt,oracle=opus,designer=sonnet,executor=haiku",
		},
		{
			name:  "other event",
			input: `{"hook_event_name":"PreToolUse"}`,
			value: teamValue,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ORQ_TEAM", tt.value)
			var stdout bytes.Buffer
			if err := Run(strings.NewReader(tt.input), &stdout); err != nil {
				t.Fatalf("error = %v", err)
			}
			got := stdout.String()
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
	if err := Run(strings.NewReader("{"), &stdout); err == nil {
		t.Error("expected an error for invalid JSON")
	}
}
