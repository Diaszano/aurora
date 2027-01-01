// Package team defines the aurora team: roles, models, presets and config.
package team

import (
	"regexp"
	"slices"
)

// Aliases are the model shortcuts, in the order they appear in the help.
var Aliases = []string{"fable", "opus", "sonnet", "haiku"}

// IsAlias reports whether s is one of the Aliases shortcuts.
func IsAlias(s string) bool { return slices.Contains(Aliases, s) }

// Orchestrator is the role of the main session, which is not an agent.
const Orchestrator = "orchestrator"

// Roles are the agent roles, in the order they appear in presets and in the format.
var Roles = []string{"explorer", "oracle", "designer", "executor"}

var modelID = regexp.MustCompile(`\Aclaude-[A-Za-z0-9._:@\[\]-]+\z`)

// IsModel reports whether s is an Aliases shortcut or a model ID starting with claude-.
func IsModel(s string) bool { return IsAlias(s) || modelID.MatchString(s) }
