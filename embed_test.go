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
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(aurora.Version()) {
		t.Errorf("version = %q", aurora.Version())
	}
}
