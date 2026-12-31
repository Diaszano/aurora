package hook

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		executor string
		reviewer string
		want     string
		golden   string
	}{
		{
			name:     "abre",
			input:    `{"hook_event_name":"SessionStart","source":"startup"}`,
			executor: "haiku",
			reviewer: "sonnet",
			golden:   "testdata/startup.txt",
		},
		{
			name:     "retoma",
			input:    `{"hook_event_name":"SessionStart","source":"resume"}`,
			executor: "haiku",
			reviewer: "sonnet",
			golden:   "testdata/startup.txt",
		},
		{
			name:     "compacta",
			input:    `{"hook_event_name":"SessionStart","source":"compact"}`,
			executor: "haiku",
			reviewer: "sonnet",
			golden:   "testdata/compact.txt",
		},
		{
			name:     "reviewer ausente",
			input:    `{"hook_event_name":"SessionStart","source":"startup"}`,
			executor: "haiku",
			want:     `Requested arguments: "haiku opus"`,
		},
		{
			name:  "sem orq",
			input: `{"hook_event_name":"SessionStart","source":"startup"}`,
		},
		{
			name:     "modelo inválido",
			input:    `{"hook_event_name":"SessionStart","source":"startup"}`,
			executor: "gpt",
			reviewer: "sonnet",
		},
		{
			name:     "outro evento",
			input:    `{"hook_event_name":"PreToolUse"}`,
			executor: "haiku",
			reviewer: "sonnet",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("ORQ_EXECUTOR", tt.executor)
			t.Setenv("ORQ_REVIEWER", tt.reviewer)
			var stdout bytes.Buffer
			if err := Run(strings.NewReader(tt.input), &stdout); err != nil {
				t.Fatalf("erro = %v", err)
			}
			got := stdout.String()
			if tt.golden != "" {
				want, err := os.ReadFile(tt.golden)
				if err != nil {
					t.Fatal(err)
				}
				if got != string(want) {
					t.Errorf("saída difere de %s:\n%s", tt.golden, got)
				}
				return
			}
			if tt.want == "" {
				if got != "" {
					t.Errorf("saída = %q, esperada vazia", got)
				}
				return
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("saída não contém %q:\n%s", tt.want, got)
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
