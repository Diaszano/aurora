package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/Diaszano/orq"
	"github.com/Diaszano/orq/internal/launch"
)

func TestRunOwnCommands(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tests := []struct {
		arg  string
		want string
	}{
		{"--help", "claude --help"},
		{"-h", "claude --help"},
		{"--version", "orq " + orq.Version() + "\n"},
		{"-v", "orq " + orq.Version() + "\n"},
	}
	for _, tt := range tests {
		var stdout, stderr strings.Builder
		if code := run([]string{tt.arg}, &stdout, &stderr); code != 0 {
			t.Errorf("%s: código = %d, stderr = %q", tt.arg, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), tt.want) {
			t.Errorf("%s: stdout = %q, esperado conter %q", tt.arg, stdout.String(), tt.want)
		}
	}
}

func TestRunPassesThrough(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{nil, {"-p", "--version"}, {"-p", "--help"}, {"-p", "hook"}} {
		var stdout, stderr strings.Builder
		code := run(args, &stdout, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), "não encontrei o comando claude") {
			t.Errorf("%q: código = %d, stderr = %q", args, code, stderr.String())
		}
	}
}

func TestSessionStartHook(t *testing.T) {
	hook := func(stdin string, env ...string) string {
		t.Helper()
		cmd := exec.Command("sh", "../../plugin/hooks/session-start.sh")
		cmd.Stdin = strings.NewReader(stdin)
		cmd.Env = launch.MergeEnv(
			os.Environ(),
			append([]string{"ORQ_EXECUTOR=", "ORQ_REVIEWER="}, env...),
		)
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

	if out := hook(
		`{"source": "compact"}`,
		"ORQ_EXECUTOR=haiku",
	); !strings.Contains(
		out,
		"later choice wins",
	) {
		t.Error("após compactar, um /orq posterior deveria vencer")
	}
}
