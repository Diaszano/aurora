package team

import (
	"fmt"
	"slices"
	"strings"

	"github.com/Diaszano/aurora"
)

// PlanTemplates lists the built-in plan configuration templates, from lowest to highest tier.
var PlanTemplates = []string{"pro", "max", "ultra"}

// Template returns the JSONC configuration template for the named Claude plan.
func Template(plan string) (string, error) {
	p := strings.ToLower(strings.TrimSpace(plan))
	if !slices.Contains(PlanTemplates, p) {
		return "", fmt.Errorf(
			"unknown template %q (accepted: %s)",
			plan,
			strings.Join(PlanTemplates, ", "),
		)
	}
	raw, err := aurora.Templates.ReadFile("templates/" + p + ".jsonc")
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// TemplateSummary returns a concise description of each built-in plan template.
func TemplateSummary() string {
	return `Available configuration templates:
  pro    Claude Pro ($20/mo): 1x 5-hour & weekly limits; opus, sonnet, haiku (no fable)
  max    Claude Max ($100/mo): 5x Pro 5-hour & weekly limits; includes fable (50% weekly cap)
  ultra  Claude Ultra ($200/mo): 10x Pro weekly, no 5-hour limit; includes fable (50% weekly cap)

Print a template:
  aurora template max > ~/.config/aurora/config.jsonc
`
}
