package team

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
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
		a, err := buildAgent(role, front, body, p[role])
		if err != nil {
			return "", err
		}
		out["aurora:"+role] = a
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func buildAgent(role string, front map[string]string, body string, choice Choice) (agent, error) {
	if choice.Model == "" {
		return agent{}, fmt.Errorf("preset without a model for %s", role)
	}
	desc := front["description"]
	if desc == "" {
		return agent{}, fmt.Errorf("agent %s: empty description", role)
	}
	if body == "" {
		return agent{}, fmt.Errorf("agent %s: empty prompt", role)
	}
	a := agent{
		Description: desc,
		Prompt:      body,
		Model:       choice.Model,
		Effort:      choice.Effort,
	}
	if v := front["disallowedTools"]; v != "" {
		for tool := range strings.SplitSeq(v, ",") {
			if trimmed := strings.TrimSpace(tool); trimmed != "" {
				a.DisallowedTools = append(a.DisallowedTools, trimmed)
			}
		}
	}
	return a, nil
}

func unquoteFrontmatter(v string) (string, error) {
	if len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"' {
		return strconv.Unquote(v)
	}
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'"), nil
	}
	return v, nil
}

func parseAgent(src string) (map[string]string, string, error) {
	src = strings.ReplaceAll(src, "\r\n", "\n")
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
		unquoted, err := unquoteFrontmatter(v)
		if err != nil {
			return nil, "", fmt.Errorf("line %q: %w", line, err)
		}
		front[k] = unquoted
	}
	return front, strings.TrimSpace(body), nil
}
