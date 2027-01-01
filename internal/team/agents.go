package team

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Diaszano/aurora"
)

type agent struct {
	Description     string   `json:"description"`
	Prompt          string   `json:"prompt"`
	Model           string   `json:"model"`
	Effort          string   `json:"effort,omitempty"`
	DisallowedTools []string `json:"disallowedTools,omitempty"`
}

// AgentsJSON builds the value of --agents: one aurora:<role> agent per role in Roles, with the model and effort from p and the text from plugin/agents.
func AgentsJSON(p Preset) (string, error) {
	out := make(map[string]agent, len(Roles))
	for _, role := range Roles {
		src, err := aurora.Agents.ReadFile("plugin/agents/" + role + ".md")
		if err != nil {
			return "", err
		}
		front, body, err := parseAgent(string(src))
		if err != nil {
			return "", fmt.Errorf("agent %s: %w", role, err)
		}
		choice := p[role]
		if choice.Model == "" {
			return "", fmt.Errorf("preset without a model for %s", role)
		}
		a := agent{
			Description: front["description"],
			Prompt:      body,
			Model:       choice.Model,
			Effort:      choice.Effort,
		}
		if v := front["disallowedTools"]; v != "" {
			for _, tool := range strings.Split(v, ",") {
				a.DisallowedTools = append(a.DisallowedTools, strings.TrimSpace(tool))
			}
		}
		out["aurora:"+role] = a
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func parseAgent(src string) (map[string]string, string, error) {
	rest, ok := strings.CutPrefix(src, "---\n")
	if !ok {
		return nil, "", errors.New("no frontmatter")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, "", errors.New("frontmatter has no closing line")
	}
	front := map[string]string{}
	for line := range strings.SplitSeq(head, "\n") {
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ": ")
		if !ok {
			return nil, "", fmt.Errorf("line %q without \"key: value\"", line)
		}
		front[k] = v
	}
	return front, strings.TrimSpace(body), nil
}
