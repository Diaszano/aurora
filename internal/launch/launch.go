// Package launch monta a linha do claude a partir dos argumentos do orq e a executa.
package launch

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"

	"github.com/Diaszano/orq/internal/team"
)

type launch struct {
	preset string
	flags  team.Preset
	args   []string
}

var roleFlags = map[string]string{
	"--orquestrador": team.Orchestrator,
	"--explorer":     "explorer",
	"--oracle":       "oracle",
	"--reviewer":     "oracle",
	"--designer":     "designer",
	"--executor":     "executor",
}

func parse(args []string) (launch, error) {
	l := launch{flags: team.Preset{}}

	if len(args) > 0 && team.IsModel(args[0]) {
		l.flags[team.Orchestrator] = team.Choice{Model: args[0]}
		args = args[1:]
		if len(args) > 0 && team.IsModel(args[0]) {
			l.flags["executor"] = team.Choice{Model: args[0]}
			args = args[1:]
		}
	}

	for len(args) > 0 {
		arg := args[0]
		if arg == "--" {
			l.args = append(l.args, args...)
			break
		}
		args = args[1:]

		name, value, hasValue := strings.Cut(arg, "=")
		if name == "--agents" {
			return launch{}, errors.New(
				"o orq já define --agents com o time; para usar os teus agentes, abra o claude direto",
			)
		}
		if name != "--preset" && roleFlags[name] == "" {
			l.args = append(l.args, arg)
			continue
		}
		if !hasValue && len(args) > 0 {
			value, args = args[0], args[1:]
		}
		if name == "--preset" {
			if value == "" {
				return launch{}, errors.New("--preset precisa de um nome de preset")
			}
			l.preset = value
			continue
		}
		if !team.IsModel(value) {
			return launch{}, fmt.Errorf(
				"modelo inválido para %s: %q (use %s, ou um ID que comece com claude-)",
				name,
				value,
				strings.Join(team.Aliases, ", "),
			)
		}
		l.flags[roleFlags[name]] = team.Choice{Model: value}
	}
	return l, nil
}

func (l launch) command(p team.Preset) ([]string, []string, error) {
	agents, err := team.AgentsJSON(p)
	if err != nil {
		return nil, nil, err
	}
	args := []string{"--agents", agents}
	env := []string{"ORQ_TEAM=" + team.Format(p)}
	model := p[team.Orchestrator].Model
	if l.flags[team.Orchestrator].Model != "" {
		args = append(args, "--model", model)
	} else {
		env = append(env, "ANTHROPIC_MODEL="+model)
	}
	return append(args, l.args...), env, nil
}

// MergeEnv devolve base com as variáveis de extra no lugar das que tiverem a mesma chave.
func MergeEnv(base, extra []string) []string {
	merged := slices.DeleteFunc(slices.Clone(base), func(kv string) bool {
		key, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(
			extra,
			func(e string) bool { return strings.HasPrefix(e, key+"=") },
		)
	})
	return append(merged, extra...)
}

func envValue(environ []string, key string) string {
	for _, kv := range slices.Backward(environ) {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			return v
		}
	}
	return ""
}

// Run interpreta os argumentos do orq e troca o processo pelo claude, com o ambiente environ.
func Run(cliArgs, environ []string) error {
	l, err := parse(cliArgs)
	if err != nil {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	global, err := team.Load(
		team.GlobalConfig(envValue(environ, "XDG_CONFIG_HOME"), envValue(environ, "HOME")),
	)
	if err != nil {
		return err
	}
	project, err := team.Load(team.ProjectConfig(dir))
	if err != nil {
		return err
	}
	p, err := team.Resolve(l.preset, l.flags, project, global)
	if err != nil {
		return err
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		return errors.New("não encontrei o comando claude no PATH")
	}
	args, env, err := l.command(p)
	if err != nil {
		return err
	}
	return syscall.Exec(claude, append([]string{"claude"}, args...), MergeEnv(environ, env))
}
