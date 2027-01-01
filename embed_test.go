package orq_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/Diaszano/orq"
)

func TestEmbedded(t *testing.T) {
	if !strings.HasPrefix(orq.Skill, "---\nname: orq\n") {
		t.Errorf("unexpected SKILL.md: %.40q", orq.Skill)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(orq.Version()) {
		t.Errorf("version = %q", orq.Version())
	}
}
