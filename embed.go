// Package aurora embeds the skill and the plugin version in the binary.
package aurora

import (
	"embed"
	"encoding/json"
	"sync"
)

// Skill is the plugin's SKILL.md, with the rules the hook injects into the session.
//
//go:embed plugin/skills/aurora/SKILL.md
var Skill string

// Agents are the plugin's agent files, in plugin/agents.
//
//go:embed plugin/agents/*.md
var Agents embed.FS

// Templates are the plan config templates, in templates.
//
//go:embed templates/*.jsonc
var Templates embed.FS

// ConfigSchema is the JSON Schema for config.json and config.jsonc.
//
//go:embed config.schema.json
var ConfigSchema string

//go:embed plugin/.claude-plugin/plugin.json
var manifest []byte

var cachedVersion = sync.OnceValue(parseVersion)

func parseVersion() string {
	var m struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		panic(err)
	}
	return m.Version
}

// Version returns the plugin version, written to plugin.json at release.
func Version() string {
	return cachedVersion()
}
