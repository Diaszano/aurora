// Package hook injeta no início da sessão as regras do modo orquestrador.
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

// Run lê o evento do hook em stdin e, numa sessão aberta pelo orq, escreve as regras em stdout.
func Run(stdin io.Reader, stdout io.Writer) error {
	var in event
	if err := json.NewDecoder(stdin).Decode(&in); err != nil {
		return err
	}
	if in.HookEventName != "SessionStart" {
		return nil
	}
	executor, err := envx.GetOr("ORQ_EXECUTOR", "")
	if err != nil {
		return err
	}
	reviewer, err := envx.GetOr("ORQ_REVIEWER", "opus")
	if err != nil {
		return err
	}
	if !team.IsAlias(executor) || !team.IsAlias(reviewer) {
		return nil
	}

	args := executor + " " + reviewer
	opening := fmt.Sprintf(
		"The user opened this session with `orq`. This is equivalent to running `/orq %s` now, and it replaces any earlier `/orq` choice.",
		args,
	)
	if in.Source == "compact" {
		opening = fmt.Sprintf(
			"The user opened this session with `orq`, equivalent to `/orq %s`. If they later ran `/orq` with other models or `off`, that later choice wins over the arguments below.",
			args,
		)
	}
	_, rest, _ := strings.Cut(orq.Skill, "\n---\n")
	_, err = io.WriteString(stdout, opening+"\n\n"+strings.ReplaceAll(rest, "$ARGUMENTS", args))
	return err
}
