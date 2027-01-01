// Package hook injects the orchestrator mode rules at the start of the session.
package hook

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Diaszano/gocore/envx"

	"github.com/Diaszano/orq"
	"github.com/Diaszano/orq/internal/team"
)

type event struct {
	HookEventName string `json:"hook_event_name"`
	Source        string `json:"source"`
}

// Run reads the hook event from stdin and, in a session opened by orq, writes the rules to stdout.
func Run(stdin io.Reader, stdout io.Writer) error {
	var in event
	if err := json.NewDecoder(stdin).Decode(&in); err != nil {
		return err
	}
	if in.HookEventName != "SessionStart" {
		return nil
	}
	value, err := envx.GetOr("ORQ_TEAM", "")
	if err != nil {
		return err
	}
	if !team.IsFormatted(value) {
		return nil
	}

	opening := fmt.Sprintf(
		"The user opened this session with `orq`. Orchestrator mode is on with this team: %s. This replaces any earlier `/orq` choice.",
		value,
	)
	if in.Source == "compact" {
		opening = fmt.Sprintf(
			"The user opened this session with `orq`, with this team: %s. If they later ran `/orq` with other models or `off`, that later choice wins over the team below.",
			value,
		)
	}
	_, rest, _ := strings.Cut(orq.Skill, "\n---\n")
	_, err = io.WriteString(stdout, opening+"\n"+strings.ReplaceAll(rest, "$ARGUMENTS", ""))
	return err
}
