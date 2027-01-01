package team

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTemplatesValid(t *testing.T) {
	for _, plan := range PlanTemplates {
		t.Run(plan, func(t *testing.T) {
			raw, err := Template(strings.ToUpper(plan))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "config.jsonc")
			if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg, err := Load(path)
			if err != nil {
				t.Fatalf("Load(%s) failed: %v", plan, err)
			}
			if cfg.Preset == "" {
				t.Fatalf("template %s has empty default preset", plan)
			}
			if _, ok := cfg.Presets[cfg.Preset]; !ok {
				t.Fatalf("template %s default preset %q is missing from presets", plan, cfg.Preset)
			}
			for name, preset := range cfg.Presets {
				if plan == "pro" {
					for role, choice := range preset {
						if strings.Contains(strings.ToLower(choice.Model), "fable") {
							t.Errorf(
								"pro preset %q role %q uses fable (%q)",
								name,
								role,
								choice.Model,
							)
						}
					}
				}
				resolved, err := Resolve(name, nil, cfg, Config{})
				if err != nil {
					t.Errorf("Resolve(%s/%s): %v", plan, name, err)
					continue
				}
				if _, err := AgentsJSON(resolved); err != nil {
					t.Errorf("AgentsJSON(%s/%s): %v", plan, name, err)
				}
			}
		})
	}
}

func TestTemplateErrorsAndSummary(t *testing.T) {
	if _, err := Template("free"); err == nil || !strings.Contains(err.Error(), "pro, max, ultra") {
		t.Errorf("Template(free) err = %v", err)
	}
	summary := TemplateSummary()
	for _, want := range []string{"pro", "max", "ultra", "config.jsonc"} {
		if !strings.Contains(summary, want) {
			t.Errorf("TemplateSummary missing %q:\n%s", want, summary)
		}
	}
}
