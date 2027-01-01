package aurora_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/Diaszano/aurora"
)

func TestEmbedded(t *testing.T) {
	if !strings.HasPrefix(aurora.Skill, "---\nname: aurora\n") {
		t.Errorf("unexpected SKILL.md: %.40q", aurora.Skill)
	}
	if !strings.Contains(aurora.Skill, "\n---\n") {
		t.Error("SKILL.md missing closing frontmatter delimiter")
	}
	v1 := aurora.Version()
	v2 := aurora.Version()
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(v1) || v1 != v2 {
		t.Errorf("version = %q, second call = %q", v1, v2)
	}
	for _, name := range []string{"pro.jsonc", "max.jsonc", "ultra.jsonc"} {
		if _, err := aurora.Templates.ReadFile("templates/" + name); err != nil {
			t.Errorf("missing embedded template %s: %v", name, err)
		}
	}
	if !json.Valid([]byte(aurora.ConfigSchema)) {
		t.Error("ConfigSchema is not valid JSON")
	}
	for _, want := range []string{
		"http://json-schema.org/draft-07/schema#",
		"https://raw.githubusercontent.com/Diaszano/aurora/main/config.schema.json",
	} {
		if !strings.Contains(aurora.ConfigSchema, want) {
			t.Errorf("ConfigSchema missing %q", want)
		}
	}
}
