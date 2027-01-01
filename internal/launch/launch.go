// Package launch builds the claude command line from the aurora arguments and runs it.
package launch

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Diaszano/aurora/internal/team"
)

type launch struct {
	preset string
	flags  team.Preset
	args   []string
}

var roleFlags = map[string]string{
	"--orchestrator": team.Orchestrator,
	"--explorer":     "explorer",
	"--oracle":       "oracle",
	"--reviewer":     "oracle",
	"--designer":     "designer",
	"--executor":     "executor",
}

func parse(args []string) (launch, error) {
	l := launch{flags: team.Preset{}}
	hasModelFlag := false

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
				"aurora already sets --agents with the team; " +
					"to use your own agents, open claude directly",
			)
		}
		if name == "--model" {
			hasModelFlag = true
		}
		if name != "--preset" && roleFlags[name] == "" {
			l.args = append(l.args, arg)
			continue
		}
		if !hasValue && len(args) > 0 && (name != "--preset" || !strings.HasPrefix(args[0], "-")) {
			value, args = args[0], args[1:]
		}
		if name == "--preset" {
			if value == "" {
				return launch{}, errors.New("--preset needs a preset name")
			}
			l.preset = value
			continue
		}
		if !team.IsModel(value) {
			return launch{}, fmt.Errorf(
				"invalid model for %s: %q (use %s, or an ID starting with claude-)",
				name,
				value,
				strings.Join(team.Aliases, ", "),
			)
		}
		l.flags[roleFlags[name]] = team.Choice{Model: value}
	}
	if hasModelFlag && l.flags[team.Orchestrator].Model != "" {
		return launch{}, errors.New(
			"cannot combine --model with an orchestrator model; use one or the other",
		)
	}
	return l, nil
}

func (l launch) command(p team.Preset, hasAnthropicModel bool) ([]string, []string, error) {
	agents, err := team.AgentsJSON(p)
	if err != nil {
		return nil, nil, err
	}
	args := []string{"--agents", agents}
	env := []string{"AURORA_TEAM=" + team.Format(p)}
	model := p[team.Orchestrator].Model
	if l.flags[team.Orchestrator].Model != "" {
		args = append(args, "--model", model)
	} else {
		env = append(env, "ANTHROPIC_MODEL="+model)
		if !hasAnthropicModel {
			env = append(env, "AURORA_UNSET_MODEL=1")
		}
	}
	return append(args, l.args...), env, nil
}

// MergeEnv returns base with the variables in extra replacing those with the same key.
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

func isExecutable(path string) (found, ok bool) {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false, false
	}
	return true, info.Mode()&0o111 != 0
}

func lookPath(file, pathEnv string) (string, error) {
	if strings.Contains(file, "/") {
		found, ok := isExecutable(file)
		if ok {
			return file, nil
		}
		if found {
			return "", fmt.Errorf("%s found at %s, but it is not executable", file, file)
		}
		return "", fmt.Errorf("%s command not found", file)
	}
	nonExec := ""
	for _, dir := range filepath.SplitList(pathEnv) {
		isDot := dir == "" || dir == "."
		searchDir := dir
		if searchDir == "" {
			searchDir = "."
		}
		candidate := filepath.Join(searchDir, file)
		found, ok := isExecutable(candidate)
		if ok {
			if isDot {
				return "", exec.ErrDot
			}
			return candidate, nil
		}
		if found && nonExec == "" {
			nonExec = candidate
		}
	}
	if nonExec != "" {
		return "", fmt.Errorf("%s found at %s, but it is not executable", file, nonExec)
	}
	return "", fmt.Errorf("%s command not found in PATH", file)
}

// Run interprets the aurora arguments and replaces the process with claude, using the environ environment.
func Run(cliArgs, environ []string) error {
	l, err := parse(cliArgs)
	if err != nil {
		return err
	}
	dir, err := os.Getwd()
	if err != nil {
		return err
	}
	globalPath, err := team.ConfigFile(
		team.GlobalConfigDir(envValue(environ, "XDG_CONFIG_HOME"), envValue(environ, "HOME")),
	)
	if err != nil {
		return err
	}
	global, err := team.Load(globalPath)
	if err != nil {
		return err
	}
	projectPath, err := team.ConfigFile(team.ProjectConfigDir(dir))
	if err != nil {
		return err
	}
	project, err := team.Load(projectPath)
	if err != nil {
		return err
	}
	p, err := team.Resolve(l.preset, l.flags, project, global)
	if err != nil {
		return err
	}
	claude, err := lookPath("claude", envValue(environ, "PATH"))
	if err != nil {
		return err
	}
	args, env, err := l.command(p, envValue(environ, "ANTHROPIC_MODEL") != "")
	if err != nil {
		return err
	}
	return execClaude(claude, append([]string{"claude"}, args...), MergeEnv(environ, env))
}
