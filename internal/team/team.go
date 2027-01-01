// Package team define o time do orq: papéis, modelos, presets e config.
package team

import (
	"regexp"
	"slices"
)

// Aliases são os atalhos de modelo, na ordem em que aparecem na ajuda.
var Aliases = []string{"fable", "opus", "sonnet", "haiku"}

// IsAlias diz se s é um dos atalhos de Aliases.
func IsAlias(s string) bool { return slices.Contains(Aliases, s) }

// Orchestrator é o papel da sessão principal, que não é um agente.
const Orchestrator = "orchestrator"

// Roles são os papéis de agente, na ordem em que aparecem nos presets e no formato.
var Roles = []string{"explorer", "oracle", "designer", "executor"}

var modelID = regexp.MustCompile(`^claude-[A-Za-z0-9._:@\[\]-]+$`)

// IsModel diz se s é um atalho de Aliases ou um ID de modelo que começa com claude-.
func IsModel(s string) bool { return IsAlias(s) || modelID.MatchString(s) }
