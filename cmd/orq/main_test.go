package main

import (
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	const opus = "ANTHROPIC_MODEL=opus"
	tests := []struct {
		name string
		in   []string
		args []string
		env  []string
	}{
		{"padrões", nil, nil, []string{"ORQ_EXECUTOR=sonnet", "ORQ_REVIEWER=opus", opus}},
		{
			"opções nomeadas",
			[]string{"--orquestrador", "sonnet", "--executor", "haiku", "--reviewer", "sonnet", "--resume", "abc"},
			[]string{"--model", "sonnet", "--resume", "abc"},
			[]string{"ORQ_EXECUTOR=haiku", "ORQ_REVIEWER=sonnet"},
		},
		{
			"opção com = depois das do claude",
			[]string{"--resume", "abc", "--reviewer=haiku"},
			[]string{"--resume", "abc"},
			[]string{"ORQ_EXECUTOR=sonnet", "ORQ_REVIEWER=haiku", opus},
		},
		{
			"atalho com argumentos vazios e com espaço",
			[]string{"fable", "haiku", "faz isso", ""},
			[]string{"--model", "fable", "faz isso", ""},
			[]string{"ORQ_EXECUTOR=haiku", "ORQ_REVIEWER=opus"},
		},
		{
			"prompt que começa com nome de modelo",
			[]string{"opus faz isso"},
			[]string{"opus faz isso"},
			[]string{"ORQ_EXECUTOR=sonnet", "ORQ_REVIEWER=opus", opus},
		},
		{
			"ID completo no orquestrador",
			[]string{"--orquestrador", "claude-opus-5-6", "-c"},
			[]string{"--model", "claude-opus-5-6", "-c"},
			[]string{"ORQ_EXECUTOR=sonnet", "ORQ_REVIEWER=opus"},
		},
		{
			"opção do claude com = passa intacta",
			[]string{"--model=haiku", "-p", "oi"},
			[]string{"--model=haiku", "-p", "oi"},
			[]string{"ORQ_EXECUTOR=sonnet", "ORQ_REVIEWER=opus", opus},
		},
		{
			"nada depois de -- é interpretado",
			[]string{"mcp", "add", "x", "--", "cmd", "--executor", "y"},
			[]string{"mcp", "add", "x", "--", "cmd", "--executor", "y"},
			[]string{"ORQ_EXECUTOR=sonnet", "ORQ_REVIEWER=opus", opus},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l, err := parse(tt.in)
			if err != nil {
				t.Fatal(err)
			}
			args, env := l.command()
			if !slices.Equal(args, tt.args) {
				t.Errorf("args = %q, esperado %q", args, tt.args)
			}
			if !slices.Equal(env, tt.env) {
				t.Errorf("env = %q, esperado %q", env, tt.env)
			}
		})
	}
}

func TestParseInvalidModel(t *testing.T) {
	for _, in := range [][]string{
		{"--executor", "gpt"},
		{"--reviewer"},
		{"--reviewer="},
		{"--executor", "claude-opus-5-6"},
	} {
		if _, err := parse(in); err == nil {
			t.Errorf("parse(%q) deveria falhar", in)
		}
	}
}

func TestMergeEnv(t *testing.T) {
	got := mergeEnv([]string{"PATH=/bin", "ORQ_EXECUTOR=opus"}, []string{"ORQ_EXECUTOR=haiku"})
	if want := []string{"PATH=/bin", "ORQ_EXECUTOR=haiku"}; !slices.Equal(got, want) {
		t.Errorf("mergeEnv = %q, esperado %q", got, want)
	}
}

func TestSessionStartHook(t *testing.T) {
	hook := func(stdin string, env ...string) string {
		t.Helper()
		cmd := exec.Command("sh", "../../hooks/session-start.sh")
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Env = mergeEnv(os.Environ(), append([]string{"ORQ_EXECUTOR=", "ORQ_REVIEWER="}, env...))
		out, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}

	if out := hook(`{"source":"startup"}`); out != "" {
		t.Errorf("sem orq deveria ficar calado, veio %q", out)
	}
	if out := hook(`{"source":"startup"}`, "ORQ_EXECUTOR=gpt"); out != "" {
		t.Errorf("com modelo inválido deveria ficar calado, veio %q", out)
	}

	out := hook(`{"source":"startup"}`, "ORQ_EXECUTOR=haiku", "ORQ_REVIEWER=sonnet")
	if !strings.Contains(out, `Requested arguments: "haiku sonnet"`) {
		t.Errorf("modelos não preenchidos: %q", out)
	}
	if strings.Contains(out, "argument-hint") {
		t.Error("o frontmatter vazou")
	}
	if strings.Contains(out, "later choice wins") {
		t.Error("ao abrir, a escolha do orq deveria valer")
	}

	if out := hook(`{"source": "compact"}`, "ORQ_EXECUTOR=haiku"); !strings.Contains(out, "later choice wins") {
		t.Error("após compactar, um /orq posterior deveria vencer")
	}
}
