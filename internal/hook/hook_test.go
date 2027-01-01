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
			name:  "abre",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "retoma",
			input: `{"hook_event_name":"SessionStart","source":"resume"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "limpa",
			input: `{"hook_event_name":"SessionStart","source":"clear"}`,
			value: teamValue,
			want:  []string{teamValue, `Requested arguments: ""`, "replaces any earlier"},
		},
		{
			name:  "compacta",
			input: `{"hook_event_name":"SessionStart","source":"compact"}`,
			value: teamValue,
			want:  []string{teamValue, "later choice wins"},
		},
		{
			name:  "ORQ_TEAM ausente",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
		},
		{
			name:  "oracle sozinho",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
			value: "oracle=opus",
		},
		{
			name:  "modelo inválido",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
			value: "explorer=gpt,oracle=opus,designer=sonnet,executor=haiku",
		},
		{
			name:  "outro evento",
			input: `{"hook_event_name":"PreToolUse"}`,
			value: teamValue,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ORQ_TEAM", tt.value)
			var stdout bytes.Buffer
			if err := Run(strings.NewReader(tt.input), &stdout); err != nil {
				t.Fatalf("erro = %v", err)
			}
			got := stdout.String()
			if len(tt.want) == 0 {
				if got != "" {
					t.Errorf("saída = %q, esperada vazia", got)
				}
				return
			}
			for _, s := range tt.want {
				if !strings.Contains(got, s) {
					t.Errorf("saída não contém %q:\n%s", s, got)
				}
			}
			for _, s := range []string{"argument-hint", "$ARGUMENTS"} {
				if strings.Contains(got, s) {
					t.Errorf("saída contém %q:\n%s", s, got)
				}
			}
		})
	}
}

func TestRunInvalidJSON(t *testing.T) {
	var stdout bytes.Buffer
	if err := Run(strings.NewReader("{"), &stdout); err == nil {
		t.Error("esperava erro para JSON inválido")
	}
}
