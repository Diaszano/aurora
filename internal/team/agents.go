package team

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/Diaszano/orq"
)

type agent struct {
	Description     string   `json:"description"`
	Prompt          string   `json:"prompt"`
	Model           string   `json:"model"`
	Effort          string   `json:"effort,omitempty"`
	DisallowedTools []string `json:"disallowedTools,omitempty"`
}

// AgentsJSON monta o valor de --agents: um agente orq:<papel> por papel de Roles, com o modelo e o esforço de p e o texto de plugin/agents.
func AgentsJSON(p Preset) (string, error) {
	out := make(map[string]agent, len(Roles))
	for _, role := range Roles {
		src, err := orq.Agents.ReadFile("plugin/agents/" + role + ".md")
		if err != nil {
			return "", err
		}
		front, body, err := parseAgent(string(src))
		if err != nil {
			return "", fmt.Errorf("agente %s: %w", role, err)
		}
		choice := p[role]
		if choice.Model == "" {
			return "", fmt.Errorf("preset sem modelo para %s", role)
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
		out["orq:"+role] = a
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
		return nil, "", errors.New("sem frontmatter")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, "", errors.New("frontmatter sem fechamento")
	}
	front := map[string]string{}
	for line := range strings.SplitSeq(head, "\n") {
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ": ")
		if !ok {
			return nil, "", fmt.Errorf("linha %q sem \"chave: valor\"", line)
		}
		front[k] = v
	}
	return front, strings.TrimSpace(body), nil
}
