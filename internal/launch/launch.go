// Package launch monta a linha do claude a partir dos argumentos do orq e a executa.
package launch

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"syscall"

	"github.com/Diaszano/orq/internal/team"
)

type launch struct {
	orchestrator string
	executor     string
	reviewer     string
	args         []string
}

func isOrchestrator(s string) bool { return team.IsAlias(s) || strings.HasPrefix(s, "claude-") }

func parse(args []string) (launch, error) {
	l := launch{executor: "sonnet", reviewer: "opus"}

	if len(args) > 0 && isOrchestrator(args[0]) {
		l.orchestrator, args = args[0], args[1:]
		if len(args) > 0 && team.IsAlias(args[0]) {
			l.executor, args = args[0], args[1:]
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
		var target *string
		valid := team.IsAlias
		switch name {
		case "--orquestrador":
			target, valid = &l.orchestrator, isOrchestrator
		case "--executor":
			target = &l.executor
		case "--reviewer":
			target = &l.reviewer
		default:
			l.args = append(l.args, arg)
			continue
		}
		if !hasValue && len(args) > 0 {
			value, args = args[0], args[1:]
		}
		if !valid(value) {
			return launch{}, fmt.Errorf(
				"modelo inválido para %s: %q (use %s)",
				name,
				value,
				strings.Join(team.Aliases, ", "),
			)
		}
		*target = value
	}
	return l, nil
}

func (l launch) command() ([]string, []string) {
	env := []string{"ORQ_EXECUTOR=" + l.executor, "ORQ_REVIEWER=" + l.reviewer}
	if l.orchestrator != "" {
		return append([]string{"--model", l.orchestrator}, l.args...), env
	}
	return l.args, append(env, "ANTHROPIC_MODEL=opus")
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

// Run interpreta os argumentos do orq e troca o processo pelo claude, com o ambiente environ.
func Run(cliArgs, environ []string) error {
	l, err := parse(cliArgs)
	if err != nil {
		return err
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		return errors.New("não encontrei o comando claude no PATH")
	}
	args, env := l.command()
	return syscall.Exec(claude, append([]string{"claude"}, args...), MergeEnv(environ, env))
}
