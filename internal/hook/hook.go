// Package hook keeps the orchestrator mode of each session and injects its rules at the start.
package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Diaszano/aurora"
	"github.com/Diaszano/aurora/internal/team"
)

// Env holds the environment variables read by aurora hook.
type Env struct {
	Team            string `env:"AURORA_TEAM"`
	UnsetModel      string `env:"AURORA_UNSET_MODEL"`
	EnvFile         string `env:"CLAUDE_ENV_FILE"`
	ProjectDir      string `env:"CLAUDE_PROJECT_DIR"`
	PluginRoot      string `env:"CLAUDE_PLUGIN_ROOT"`
	ClaudeConfigDir string `env:"CLAUDE_CONFIG_DIR"`
	Home            string `env:"HOME"`
}

type toolInput struct {
	FilePath     string `json:"file_path"`
	NotebookPath string `json:"notebook_path"`
}

type event struct {
	HookEventName string    `json:"hook_event_name"`
	SessionID     string    `json:"session_id"`
	CWD           string    `json:"cwd"`
	Source        string    `json:"source"`
	AgentID       string    `json:"agent_id"`
	CommandName   string    `json:"command_name"`
	CommandArgs   string    `json:"command_args"`
	ToolName      string    `json:"tool_name"`
	ToolInput     toolInput `json:"tool_input"`
}

const (
	startOpening   = "The user opened this session with `aurora`. Orchestrator mode is on with this team: %s. This replaces any earlier `/aurora` choice."
	compactOpening = "Orchestrator mode is still on in this session, opened with `aurora`, with this team: %s."
	plainOpening   = "Orchestrator mode is still on in this session, with the models defined in the plugin agents."
	offOpening     = "The edit guard is off in this session, because `aurora` could not save its state: %v"
)

// Run reads the hook event from stdin and writes the rules to stdout when the session is in orchestrator mode.
func Run(stdin io.Reader, stdout io.Writer, env Env, now time.Time) error {
	var in event
	if err := json.NewDecoder(stdin).Decode(&in); err != nil {
		return err
	}
	switch in.HookEventName {
	case "SessionStart":
		return start(in, stdout, env, now)
	case "UserPromptExpansion":
		return command(in)
	case "PreToolUse":
		return guard(in, env)
	}
	return nil
}

func start(in event, stdout io.Writer, env Env, now time.Time) error {
	if in.Source == "startup" {
		defer func() { _ = pruneStates(now) }()
	}
	value := env.Team
	if !team.IsFormatted(value) {
		if in.Source == "clear" {
			return removeState(in.SessionID)
		}
		if in.Source != "compact" {
			return nil
		}
		s, found, err := loadState(in.SessionID)
		if err != nil {
			return err
		}
		if !found || !s.On {
			return nil
		}
		return inject(stdout, withVersionWarning(plainOpening, env.PluginRoot), s.Args)
	}

	unsetList := []string{"AURORA_TEAM"}
	if env.UnsetModel == "1" {
		unsetList = append(unsetList, "ANTHROPIC_MODEL", "AURORA_UNSET_MODEL")
	}
	unsetVars(env.EnvFile, unsetList...)

	s := state{On: true}
	opening := fmt.Sprintf(startOpening, value)
	if in.Source == "compact" {
		opening = fmt.Sprintf(compactOpening, value)
		prev, found, err := loadState(in.SessionID)
		if err != nil {
			return inject(stdout, withVersionWarning(withWarning(opening, err), env.PluginRoot), "")
		}
		if found && !prev.On {
			return nil
		}
		if found {
			s = prev
		}
	}
	opening = withVersionWarning(opening, env.PluginRoot)
	if err := saveState(in.SessionID, s); err != nil {
		return inject(stdout, withWarning(opening, err), s.Args)
	}
	return inject(stdout, opening, s.Args)
}

func command(in event) error {
	if in.CommandName != "aurora:aurora" {
		return nil
	}
	args := strings.Fields(strings.ToLower(in.CommandArgs))
	switch {
	case len(args) == 1 && args[0] == "off":
		return saveState(in.SessionID, state{})
	case len(args) == 0:
		return saveState(in.SessionID, state{On: true})
	case len(args) <= 2 && allAliases(args):
		return saveState(in.SessionID, state{On: true, Args: strings.Join(args, " ")})
	}
	return nil
}

func versionWarning(pluginRoot string) string {
	if pluginRoot == "" {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(pluginRoot, ".claude-plugin", "plugin.json"))
	if err != nil {
		return ""
	}
	var m struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &m); err != nil || m.Version == "" {
		return ""
	}
	binVersion := aurora.Version()
	if m.Version == binVersion {
		return ""
	}
	return fmt.Sprintf(
		"Warning: aurora binary (%s) and plugin (%s) versions differ; "+
			"update both the plugin and the binary (brew, mise, or go build).",
		binVersion,
		m.Version,
	)
}

func withVersionWarning(opening, pluginRoot string) string {
	if w := versionWarning(pluginRoot); w != "" {
		return opening + "\n" + w
	}
	return opening
}

func withWarning(opening string, err error) string {
	return opening + "\n" + fmt.Sprintf(offOpening, err)
}

func allAliases(args []string) bool {
	for _, a := range args {
		if !team.IsAlias(a) {
			return false
		}
	}
	return true
}

func unsetVars(path string, names ...string) {
	if path == "" || len(names) == 0 {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return
	}
	existing := map[string]bool{}
	for line := range strings.SplitSeq(string(raw), "\n") {
		existing[strings.TrimSpace(line)] = true
	}
	var buf strings.Builder
	for _, name := range names {
		line := "unset " + name
		if !existing[line] {
			buf.WriteString(line)
			buf.WriteByte('\n')
		}
	}
	if buf.Len() == 0 {
		return
	}
	prefix := ""
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		prefix = "\n"
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return
	}
	_, _ = f.WriteString(prefix + buf.String())
	_ = f.Close()
}

func inject(stdout io.Writer, opening, args string) error {
	_, rest, _ := strings.Cut(aurora.Skill, "\n---\n")
	_, err := io.WriteString(stdout, opening+"\n"+strings.ReplaceAll(rest, "$ARGUMENTS", args))
	return err
}
