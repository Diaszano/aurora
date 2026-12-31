package team

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAgentsMatchDefaultPreset(t *testing.T) {
	disallowed := map[string]string{
		"explorer": "Edit, Write, NotebookEdit",
		"oracle":   "Edit, Write, NotebookEdit",
	}
	defaults := presetDefaults()
	for _, role := range Roles {
		src, err := os.ReadFile(filepath.Join("..", "..", "plugin", "agents", role+".md"))
		if err != nil {
			t.Fatal(err)
		}
		front, _, err := parseAgent(string(src))
		if err != nil {
			t.Fatalf("%s: %v", role, err)
		}
		if front["name"] != role {
			t.Errorf("%s: name = %q", role, front["name"])
		}
		if front["description"] == "" {
			t.Errorf("%s: empty description", role)
		}
		if front["model"] != defaults[role].Model || front["effort"] != defaults[role].Effort {
			t.Errorf("%s: frontmatter %q/%q, padrao %q/%q",
				role, front["model"], front["effort"], defaults[role].Model, defaults[role].Effort)
		}
		if front["disallowedTools"] != disallowed[role] {
			t.Errorf("%s: disallowedTools = %q", role, front["disallowedTools"])
		}
	}
}

func TestAgentsJSON(t *testing.T) {
	p := maps.Clone(presetDefaults())
	p["oracle"] = Choice{Model: "claude-opus-5-5", Effort: "low"}
	p["explorer"] = Choice{Model: "haiku"}

	src, err := AgentsJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	var agents map[string]map[string]any
	if err := json.Unmarshal([]byte(src), &agents); err != nil {
		t.Fatal(err)
	}

	keys := make([]string, 0, len(agents))
	for k := range agents {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	want := []string{"orq:designer", "orq:executor", "orq:explorer", "orq:oracle"}
	if !slices.Equal(keys, want) {
		t.Fatalf("keys = %v", keys)
	}

	oracle := agents["orq:oracle"]
	if oracle["model"] != "claude-opus-5-5" || oracle["effort"] != "low" {
		t.Errorf("oracle = %v", oracle)
	}
	tools, _ := oracle["disallowedTools"].([]any)
	if !slices.Equal(anyToStrings(tools), []string{"Edit", "Write", "NotebookEdit"}) {
		t.Errorf("oracle disallowedTools = %v", oracle["disallowedTools"])
	}
	if _, ok := agents["orq:explorer"]["effort"]; ok {
		t.Errorf("explorer has effort: %v", agents["orq:explorer"])
	}
	if _, ok := agents["orq:executor"]["disallowedTools"]; ok {
		t.Errorf("executor has disallowedTools")
	}

	for name, a := range agents {
		desc, _ := a["description"].(string)
		prompt, _ := a["prompt"].(string)
		if desc == "" || prompt == "" {
			t.Errorf("%s without description or prompt", name)
		}
		if strings.Contains(prompt, "---") || strings.Contains(prompt, "model:") {
			t.Errorf("%s: prompt leaks frontmatter", name)
		}
	}
}

func TestParseAgent(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"missing opening", "name: x\n---\nbody", "sem frontmatter"},
		{"missing closing", "---\nname: x\nbody", "sem fechamento"},
		{"line without separator", "---\nname x\n---\nbody", `"name x"`},
	}
	for _, c := range cases {
		_, _, err := parseAgent(c.src)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

func anyToStrings(xs []any) []string {
	out := make([]string, 0, len(xs))
	for _, x := range xs {
		s, _ := x.(string)
		out = append(out, s)
	}
	return out
}
