// Package orq embute no binário a skill e a versão do plugin.
package orq

import (
	"embed"
	"encoding/json"
)

// Skill é o SKILL.md do plugin, com as regras que o hook injeta na sessão.
//
//go:embed plugin/skills/orq/SKILL.md
var Skill string

// Agents são os arquivos de agente do plugin, em plugin/agents.
//
//go:embed plugin/agents/*.md
var Agents embed.FS

//go:embed plugin/.claude-plugin/plugin.json
var manifest []byte

// Version devolve a versão do plugin, gravada no release em plugin.json.
func Version() string {
	var m struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		panic(err)
	}
	return m.Version
}
