package aurora_test

import (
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
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(aurora.Version()) {
		t.Errorf("version = %q", aurora.Version())
	}
	for _, name := range []string{"pro.jsonc", "max.jsonc", "ultra.jsonc"} {
		if _, err := aurora.Templates.ReadFile("templates/" + name); err != nil {
			t.Errorf("missing embedded template %s: %v", name, err)
		}
	}
}
