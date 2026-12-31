package launch

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Diaszano/orq/internal/team"
)

const padrao = "explorer=haiku,oracle=opus,designer=sonnet,executor=sonnet"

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
		!strings.Contains(err.Error(), "modelo inválido") {
		t.Errorf("modelo inválido: err = %v", err)
	}
	if err := Run(nil, os.Environ()); err == nil ||
		!strings.Contains(err.Error(), "não encontrei o comando claude") {
		t.Errorf("sem claude no PATH: err = %v", err)
	}
}

func TestRunConfigErrors(t *testing.T) {
	tests := []struct {
		name string
		file func(xdg string) string
	}{
		{"projeto", func(string) string { return filepath.Join(".orq", "config.json") }},
		{"global", func(xdg string) string { return filepath.Join(xdg, "orq", "config.json") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			xdg := isolate(t)
			path := tt.file(xdg)
			writeFile(t, path, "{bad")
			t.Setenv("PATH", fakeClaude(t, "#!/bin/sh\nexit 9\n"))
			err := Run(nil, os.Environ())
			if err == nil || !strings.Contains(err.Error(), path) {
				t.Errorf("config inválida: err = %v, esperado conter %q", err, path)
			}
		})
	}
}

func TestRunExecsClaude(t *testing.T) {
	if os.Getenv("ORQ_TEST_EXEC") == "1" {
		t.Fatal(Run([]string{"fable", "haiku", "-p", "faz isso"}, os.Environ()))
	}
	xdg := isolate(t)
	writeFile(t, filepath.Join(xdg, "orq", "config.json"),
		`{"presets":{"padrao":{"designer":{"model":"opus"}}}}`)
	dir := fakeClaude(t, "#!/bin/sh\nprintf '%s\\n' \"$ORQ_TEAM\" \"$@\"\nexit 7\n")

	p, err := team.Resolve(
		"",
		team.Preset{"executor": {Model: "haiku"}},
		team.Config{},
		team.Config{Presets: map[string]team.Preset{"padrao": {"designer": {Model: "opus"}}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	agents, err := team.AgentsJSON(p)
	if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestRunExecsClaude$")
	cmd.Env = MergeEnv(os.Environ(), []string{"ORQ_TEST_EXEC=1", "PATH=" + dir})
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("o código de saída do claude deveria passar intacto: %v", err)
	}
	want := "explorer=haiku,oracle=opus,designer=opus,executor=haiku\n" +
		"--agents\n" + agents + "\n--model\nfable\n-p\nfaz isso\n"
	if string(out) != want {
		t.Errorf("saída = %q, esperado %q", out, want)
	}
}

func TestCommand(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		args []string
		env  []string
	}{
		{"padrões", nil, nil, []string{"ORQ_TEAM=" + padrao, "ANTHROPIC_MODEL=opus"}},
		{
			"opções nomeadas",
			[]string{
				"--orquestrador",
				"sonnet",
				"--executor",
				"haiku",
				"--reviewer",
				"sonnet",
				"--resume",
				"abc",
			},
			[]string{"--model", "sonnet", "--resume", "abc"},
			[]string{"ORQ_TEAM=explorer=haiku,oracle=sonnet,designer=sonnet,executor=haiku"},
		},
		{
			"opção com = depois das do claude",
			[]string{"--resume", "abc", "--reviewer=haiku"},
			[]string{"--resume", "abc"},
			[]string{
				"ORQ_TEAM=explorer=haiku,oracle=haiku,designer=sonnet,executor=sonnet",
				"ANTHROPIC_MODEL=opus",
			},
		},
		{
			"último --reviewer e --oracle vale o último",
			[]string{"--reviewer", "haiku", "--oracle", "fable"},
			nil,
			[]string{
				"ORQ_TEAM=explorer=haiku,oracle=fable,designer=sonnet,executor=sonnet",
				"ANTHROPIC_MODEL=opus",
			},
		},
		{
			"atalho com argumentos vazios e com espaço",
			[]string{"fable", "haiku", "faz isso", ""},
			[]string{"--model", "fable", "faz isso", ""},
			[]string{"ORQ_TEAM=explorer=haiku,oracle=opus,designer=sonnet,executor=haiku"},
		},
		{
			"prompt que começa com nome de modelo",
			[]string{"opus faz isso"},
			[]string{"opus faz isso"},
			[]string{"ORQ_TEAM=" + padrao, "ANTHROPIC_MODEL=opus"},
		},
		{
			"ID completo no orquestrador",
			[]string{"--orquestrador", "claude-opus-5-6", "-c"},
			[]string{"--model", "claude-opus-5-6", "-c"},
			[]string{"ORQ_TEAM=" + padrao},
		},
		{
			"opção do claude com = passa intacta",
			[]string{"--model=haiku", "-p", "oi"},
			[]string{"--model=haiku", "-p", "oi"},
			[]string{"ORQ_TEAM=" + padrao, "ANTHROPIC_MODEL=opus"},
		},
		{
			"nada depois de -- é interpretado",
			[]string{"mcp", "add", "x", "--", "cmd", "--executor", "y"},
			[]string{"mcp", "add", "x", "--", "cmd", "--executor", "y"},
			[]string{"ORQ_TEAM=" + padrao, "ANTHROPIC_MODEL=opus"},
		},
		{
			"--agents depois de -- passa intacto",
			[]string{"--", "--agents", "{}", "--preset", "x"},
			[]string{"--", "--agents", "{}", "--preset", "x"},
			[]string{"ORQ_TEAM=" + padrao, "ANTHROPIC_MODEL=opus"},
		},
		{
			"preset barato sem orquestrador por flag",
			[]string{"--preset", "barato"},
			nil,
			[]string{
				"ORQ_TEAM=explorer=haiku,oracle=opus,designer=haiku,executor=haiku",
				"ANTHROPIC_MODEL=sonnet",
			},
		},
		{
			"preset com = e orquestrador por flag",
			[]string{"--preset=barato", "--orquestrador", "fable"},
			[]string{"--model", "fable"},
			[]string{"ORQ_TEAM=explorer=haiku,oracle=opus,designer=haiku,executor=haiku"},
		},
		{
			"papéis trocados por flag",
			[]string{"--oracle", "fable", "--explorer", "sonnet", "--designer", "opus"},
			nil,
			[]string{
				"ORQ_TEAM=explorer=sonnet,oracle=fable,designer=opus,executor=sonnet",
				"ANTHROPIC_MODEL=opus",
			},
		},
		{
			"executor com ID completo",
			[]string{"--executor", "claude-sonnet-5-5"},
			nil,
			[]string{
				"ORQ_TEAM=explorer=haiku,oracle=opus,designer=sonnet,executor=claude-sonnet-5-5",
				"ANTHROPIC_MODEL=opus",
			},
		},
		{
			"atalho posicional com ID completo e resto",
			[]string{"fable", "claude-haiku-5-5", "-c"},
			[]string{"--model", "fable", "-c"},
			[]string{
				"ORQ_TEAM=explorer=haiku,oracle=opus,designer=sonnet,executor=claude-haiku-5-5",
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
			args, env, err := l.command(p)
			if err != nil {
				t.Fatal(err)
			}
			agents, err := team.AgentsJSON(p)
			if err != nil {
				t.Fatal(err)
			}
			if want := append([]string{"--agents", agents}, tt.args...); !slices.Equal(args, want) {
				t.Errorf("args = %q, esperado %q", args, want)
			}
			if !slices.Equal(env, tt.env) {
				t.Errorf("env = %q, esperado %q", env, tt.env)
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want string
	}{
		{"executor inválido", []string{"--executor", "gpt"}, "modelo inválido"},
		{"reviewer sem valor", []string{"--reviewer"}, "modelo inválido"},
		{"reviewer vazio", []string{"--reviewer="}, "modelo inválido"},
		{"oracle com texto extra", []string{"--oracle", "claude-x, y"}, "modelo inválido"},
		{"preset sem valor", []string{"--preset"}, "--preset"},
		{"preset vazio", []string{"--preset="}, "--preset"},
		{"agents separado", []string{"--agents", "{}"}, "--agents"},
		{"agents com =", []string{"--agents={}"}, "--agents"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse(tt.in)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("parse(%q) err = %v, esperado conter %q", tt.in, err, tt.want)
			}
		})
	}
}

func TestMergeEnv(t *testing.T) {
	got := MergeEnv([]string{"PATH=/bin", "ORQ_TEAM=x"}, []string{"ORQ_TEAM=y"})
	if want := []string{"PATH=/bin", "ORQ_TEAM=y"}; !slices.Equal(got, want) {
		t.Errorf("MergeEnv = %q, esperado %q", got, want)
	}
}
