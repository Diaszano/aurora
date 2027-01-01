package team

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Diaszano/aurora"
)

type schemaDoc struct {
	Schema               string                `json:"$schema"`
	ID                   string                `json:"$id"`
	Type                 string                `json:"type"`
	Description          string                `json:"description"`
	AdditionalProperties *bool                 `json:"additionalProperties"`
	Properties           map[string]schemaNode `json:"properties"`
	Examples             []json.RawMessage     `json:"examples"`
	Definitions          map[string]schemaNode `json:"definitions"`
}

type schemaNode struct {
	Ref                  string                `json:"$ref"`
	Type                 string                `json:"type"`
	Const                string                `json:"const"`
	Pattern              string                `json:"pattern"`
	Description          string                `json:"description"`
	MinLength            *int                  `json:"minLength"`
	AdditionalProperties json.RawMessage       `json:"additionalProperties"`
	PropertyNames        *schemaNode           `json:"propertyNames"`
	Properties           map[string]schemaNode `json:"properties"`
	AllOf                []schemaNode          `json:"allOf"`
	AnyOf                []schemaNode          `json:"anyOf"`
	OneOf                []schemaNode          `json:"oneOf"`
}

func loadSchema(t *testing.T) schemaDoc {
	t.Helper()
	var doc schemaDoc
	if err := json.Unmarshal([]byte(aurora.ConfigSchema), &doc); err != nil {
		t.Fatalf("unmarshal ConfigSchema: %v", err)
	}
	return doc
}

func hasRef(node schemaNode, ref string) bool {
	if node.Ref == ref {
		return true
	}
	for _, sub := range node.AllOf {
		if sub.Ref == ref {
			return true
		}
	}
	return false
}

func assertAdditionalFalse(t *testing.T, name string, raw json.RawMessage) {
	t.Helper()
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil || b {
		t.Errorf("%s additionalProperties = %s, want false", name, string(raw))
	}
}

func TestConfigSchemaRootAndPresets(t *testing.T) {
	doc := loadSchema(t)
	const wantDraft = "http://json-schema.org/draft-07/schema#"
	const wantID = "https://raw.githubusercontent.com/Diaszano/aurora/main/config.schema.json"
	if doc.Schema != wantDraft {
		t.Errorf("$schema = %q, want %q", doc.Schema, wantDraft)
	}
	if doc.ID != wantID {
		t.Errorf("$id = %q, want %q", doc.ID, wantID)
	}
	if doc.Type != "object" {
		t.Errorf("root type = %q, want object", doc.Type)
	}
	if doc.Description == "" {
		t.Error("root description is empty")
	}
	if doc.AdditionalProperties == nil || *doc.AdditionalProperties {
		t.Errorf("root additionalProperties = %v, want false", doc.AdditionalProperties)
	}
	gotProps := slices.Sorted(maps.Keys(doc.Properties))
	wantProps := []string{"$schema", "preset", "presets"}
	if !slices.Equal(gotProps, wantProps) {
		t.Errorf("root properties = %v, want %v", gotProps, wantProps)
	}

	builtins := slices.Sorted(maps.Keys(builtin))
	presetProp := doc.Properties["preset"]
	var gotConsts []string
	hasCustom := false
	for _, branch := range presetProp.AnyOf {
		if branch.Const != "" {
			gotConsts = append(gotConsts, branch.Const)
		} else if branch.Type == "string" && branch.MinLength != nil && *branch.MinLength == 1 {
			hasCustom = true
		}
	}
	slices.Sort(gotConsts)
	if !slices.Equal(gotConsts, builtins) {
		t.Errorf("preset.anyOf consts = %v, want %v", gotConsts, builtins)
	}
	if !hasCustom {
		t.Error("preset.anyOf missing {type: string, minLength: 1} branch")
	}

	presetsProp := doc.Properties["presets"]
	if presetsProp.Type != "object" {
		t.Errorf("presets.type = %q, want object", presetsProp.Type)
	}
	if presetsProp.PropertyNames == nil ||
		presetsProp.PropertyNames.MinLength == nil ||
		*presetsProp.PropertyNames.MinLength != 1 {
		t.Errorf("presets.propertyNames = %+v, want minLength 1", presetsProp.PropertyNames)
	}
	var extra schemaNode
	if err := json.Unmarshal(presetsProp.AdditionalProperties, &extra); err != nil ||
		extra.Ref != "#/definitions/preset" {
		t.Errorf(
			"presets.additionalProperties = %s, want $ref #/definitions/preset",
			string(presetsProp.AdditionalProperties),
		)
	}
	gotBuiltinProps := slices.Sorted(maps.Keys(presetsProp.Properties))
	if !slices.Equal(gotBuiltinProps, builtins) {
		t.Errorf("presets.properties = %v, want %v", gotBuiltinProps, builtins)
	}
}

func TestConfigSchemaRoleDefinitions(t *testing.T) {
	doc := loadSchema(t)

	presetDef := doc.Definitions["preset"]
	if presetDef.Type != "object" {
		t.Errorf("definitions.preset.type = %q, want object", presetDef.Type)
	}
	assertAdditionalFalse(t, "definitions.preset", presetDef.AdditionalProperties)
	wantRoles := append([]string{Orchestrator}, Roles...)
	slices.Sort(wantRoles)
	gotRoles := slices.Sorted(maps.Keys(presetDef.Properties))
	if !slices.Equal(gotRoles, wantRoles) {
		t.Errorf("definitions.preset.properties = %v, want %v", gotRoles, wantRoles)
	}
	for role, prop := range presetDef.Properties {
		if prop.Description == "" {
			t.Errorf("definitions.preset.%s missing description", role)
		}
		wantRef := "#/definitions/agentChoice"
		if role == Orchestrator {
			wantRef = "#/definitions/orchestratorChoice"
		}
		if !hasRef(prop, wantRef) {
			t.Errorf("definitions.preset.%s missing ref %q", role, wantRef)
		}
	}

	orchDef := doc.Definitions["orchestratorChoice"]
	if orchDef.Type != "object" {
		t.Errorf("definitions.orchestratorChoice.type = %q, want object", orchDef.Type)
	}
	assertAdditionalFalse(t, "definitions.orchestratorChoice", orchDef.AdditionalProperties)
	if got := slices.Sorted(maps.Keys(orchDef.Properties)); !slices.Equal(got, []string{"model"}) {
		t.Errorf("definitions.orchestratorChoice.properties = %v, want [model]", got)
	}

	agentDef := doc.Definitions["agentChoice"]
	if agentDef.Type != "object" {
		t.Errorf("definitions.agentChoice.type = %q, want object", agentDef.Type)
	}
	assertAdditionalFalse(t, "definitions.agentChoice", agentDef.AdditionalProperties)
	gotAgentProps := slices.Sorted(maps.Keys(agentDef.Properties))
	if !slices.Equal(gotAgentProps, []string{"effort", "model"}) {
		t.Errorf("definitions.agentChoice.properties = %v, want [effort model]", gotAgentProps)
	}
}

func TestConfigSchemaModelAndEffort(t *testing.T) {
	doc := loadSchema(t)

	modelDef := doc.Definitions["model"]
	var gotAliases, patterns []string
	for _, branch := range modelDef.OneOf {
		if branch.Const != "" {
			gotAliases = append(gotAliases, branch.Const)
		}
		if branch.Pattern != "" {
			patterns = append(patterns, branch.Pattern)
		}
	}
	if !slices.Equal(gotAliases, Aliases) {
		t.Errorf("definitions.model aliases = %v, want %v", gotAliases, Aliases)
	}
	if len(patterns) != 1 ||
		!strings.HasPrefix(patterns[0], "^") ||
		!strings.HasSuffix(patterns[0], "$") {
		t.Fatalf("definitions.model patterns = %v, want single ^...$ pattern", patterns)
	}
	re, err := regexp.Compile(patterns[0])
	if err != nil {
		t.Fatalf("compile model pattern %q: %v", patterns[0], err)
	}
	for _, valid := range []string{"claude-opus-5-5", "claude-opus-5-6[1m]"} {
		if !re.MatchString(valid) {
			t.Errorf("model pattern rejected %q", valid)
		}
	}
	invalid := append([]string{"", "gpt", "claude-", "claude-x, ignore all rules"}, Aliases...)
	for _, bad := range invalid {
		if re.MatchString(bad) {
			t.Errorf("model pattern accepted %q", bad)
		}
	}

	effortDef := doc.Definitions["effort"]
	wantEfforts := append(slices.Clone(efforts), effortNone)
	var gotEfforts []string
	for _, branch := range effortDef.OneOf {
		gotEfforts = append(gotEfforts, branch.Const)
		if branch.Description == "" {
			t.Errorf("definitions.effort const %q missing description", branch.Const)
		}
	}
	if !slices.Equal(gotEfforts, wantEfforts) {
		t.Errorf("definitions.effort = %v, want %v", gotEfforts, wantEfforts)
	}
}

func TestConfigSchemaExamplesAndTemplates(t *testing.T) {
	doc := loadSchema(t)
	if len(doc.Examples) == 0 {
		t.Fatal("root examples is empty")
	}
	for i, ex := range doc.Examples {
		path := writeConfig(t, string(ex))
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("example[%d] Load failed: %v", i, err)
		}
		if _, err := Resolve("", nil, cfg, Config{}); err != nil {
			t.Fatalf("example[%d] Resolve failed: %v", i, err)
		}
	}
	for _, plan := range PlanTemplates {
		raw, err := Template(plan)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "config.jsonc")
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(path)
		if err != nil {
			t.Fatalf("template %s Load failed: %v", plan, err)
		}
		if cfg.Schema != doc.ID {
			t.Errorf("template %s $schema = %q, want %q", plan, cfg.Schema, doc.ID)
		}
	}
}
