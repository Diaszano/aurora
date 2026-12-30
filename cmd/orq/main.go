// Comando orq abre o Claude Code em modo orquestrador:
//
//	orq [modelos] [qualquer argumento do claude]
//
// Ele só define o modelo e as variáveis ORQ_*; quem liga o modo é o hook
// hooks/session-start.sh do plugin.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
)

// aliases são os únicos modelos que os subagentes aceitam.
var aliases = []string{"fable", "opus", "sonnet", "haiku"}

type launch struct {
	orchestrator string // vazio quando o usuário não escolheu
	executor     string
	reviewer     string
	args         []string // argumentos do claude, intactos
}

func isAlias(s string) bool { return slices.Contains(aliases, s) }

// O orquestrador é a sessão principal, então aceita também o ID completo.
func isOrchestrator(s string) bool { return isAlias(s) || strings.HasPrefix(s, "claude-") }

func parse(args []string) (launch, error) {
	l := launch{executor: "sonnet", reviewer: "opus"}

	if len(args) > 0 && isOrchestrator(args[0]) {
		l.orchestrator, args = args[0], args[1:]
		if len(args) > 0 && isAlias(args[0]) {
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
		valid := isAlias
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
			return launch{}, fmt.Errorf("modelo inválido para %s: %q (use %s)", name, value, strings.Join(aliases, ", "))
		}
		*target = value
	}
	return l, nil
}

// command devolve os argumentos do claude e as variáveis a acrescentar no ambiente.
func (l launch) command() (args, env []string) {
	env = []string{"ORQ_EXECUTOR=" + l.executor, "ORQ_REVIEWER=" + l.reviewer}
	if l.orchestrator != "" {
		return append([]string{"--model", l.orchestrator}, l.args...), env
	}
	// Sem escolha explícita vai por variável, para subcomandos e --model do claude funcionarem.
	return l.args, append(env, "ANTHROPIC_MODEL=opus")
}

// mergeEnv troca as variáveis repetidas em vez de duplicá-las.
func mergeEnv(base, extra []string) []string {
	merged := slices.DeleteFunc(slices.Clone(base), func(kv string) bool {
		key, _, _ := strings.Cut(kv, "=")
		return slices.ContainsFunc(extra, func(e string) bool { return strings.HasPrefix(e, key+"=") })
	})
	return append(merged, extra...)
}

func run() error {
	l, err := parse(os.Args[1:])
	if err != nil {
		return err
	}
	claude, err := exec.LookPath("claude")
	if err != nil {
		return errors.New("não encontrei o comando claude no PATH")
	}
	args, env := l.command()
	// Exec substitui o processo: terminal, sinais e código de saída ficam com o claude.
	return syscall.Exec(claude, append([]string{"claude"}, args...), mergeEnv(os.Environ(), env))
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "orq:", err)
		os.Exit(2)
	}
}
