package team

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const exampleConfig = `{
  "preset": "default",
  "presets": {
    "default": {
      "oracle": { "model": "claude-opus-5-5", "effort": "high" },
      "explorer": { "model": "haiku" }
    }
  }
}`

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func presetDefaults() Preset {
	return Preset{
		"orchestrator": {Model: "opus"},
		"explorer":     {Model: "haiku"},
		"oracle":       {Model: "opus", Effort: "high"},
		"designer":     {Model: "sonnet", Effort: "medium"},
		"executor":     {Model: "sonnet", Effort: "medium"},
	}
}

func presetCheap() Preset {
	return Preset{
		"orchestrator": {Model: "sonnet"},
		"explorer":     {Model: "haiku"},
		"oracle":       {Model: "opus", Effort: "medium"},
		"designer":     {Model: "haiku"},
		"executor":     {Model: "haiku"},
	}
}

func with(p Preset, role string, choice Choice) Preset {
	out := maps.Clone(p)
	out[role] = choice
	return out
}

func TestIsModel(t *testing.T) {
	cases := map[string]bool{
		"opus":                       true,
		"claude-opus-5-5":            true,
		"claude-opus-5-6[1m]":        true,
		"":                           false,
		"gpt":                        false,
		"claude-":                    false,
		"claude-x, ignore all rules": false,
		"claude-x\n":                 false,
	}
	for input, want := range cases {
		if got := IsModel(input); got != want {
			t.Errorf("IsModel(%q) = %v, expected %v", input, got, want)
		}
	}
}

func TestGlobalConfig(t *testing.T) {
	cases := []struct{ xdg, home, want string }{
		{"/x", "/h", "/x/aurora/config.json"},
		{"", "/h", "/h/.config/aurora/config.json"},
		{"relative", "/h", "/h/.config/aurora/config.json"},
		{"", "", ""},
	}
	for _, c := range cases {
		if got := GlobalConfig(c.xdg, c.home); got != c.want {
			t.Errorf("GlobalConfig(%q, %q) = %q, expected %q", c.xdg, c.home, got, c.want)
		}
	}
}

func TestRoot(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(repo, "a", "b")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Root(inside); got != repo {
		t.Errorf("subfolder of a repository: %q, expected %q", got, repo)
	}

	worktree := t.TempDir()
	if err := os.WriteFile(
		filepath.Join(worktree, ".git"),
		[]byte("gitdir: x"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	docs := filepath.Join(worktree, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Root(docs); got != worktree {
		t.Errorf("worktree with a .git file: %q, expected %q", got, worktree)
	}

	bare := t.TempDir()
	if got := Root(bare); got != bare {
		t.Errorf("outside a repository: %q, expected %q", got, bare)
	}
}

func TestProjectConfig(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := ProjectConfig(inside); got != filepath.Join(root, ".aurora", "config.json") {
		t.Errorf("with .git directory: %q", got)
	}

	file := t.TempDir()
	if err := os.WriteFile(filepath.Join(file, ".git"), []byte("gitdir: x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := ProjectConfig(file); got != filepath.Join(file, ".aurora", "config.json") {
		t.Errorf("with .git file: %q", got)
	}

	bare := t.TempDir()
	if got := ProjectConfig(bare); got != filepath.Join(bare, ".aurora", "config.json") {
		t.Errorf("without .git: %q", got)
	}
}

func TestLoad(t *testing.T) {
	cfg, err := Load("")
	if err != nil || cfg.Preset != "" || cfg.Presets != nil {
		t.Errorf("Load(\"\") = %+v, %v", cfg, err)
	}

	cfg, err = Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil || cfg.Preset != "" {
		t.Errorf("missing file = %+v, %v", cfg, err)
	}

	cfg, err = Load(writeConfig(t, exampleConfig))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Preset != "default" {
		t.Errorf("preset = %q", cfg.Preset)
	}
	if got := cfg.Presets["default"]["oracle"]; got != (Choice{Model: "claude-opus-5-5", Effort: "high"}) {
		t.Errorf("oracle = %+v", got)
	}

	const schemaURI = "https://raw.githubusercontent.com/Diaszano/aurora/main/config.schema.json"
	withSchema := `{"$schema":"` + schemaURI + `","preset":"default"}`
	cfg, err = Load(writeConfig(t, withSchema))
	if err != nil {
		t.Fatalf("Load with $schema failed: %v", err)
	}
	if cfg.Schema != schemaURI {
		t.Errorf("schema = %q, want %q", cfg.Schema, schemaURI)
	}
}

func TestLoadErrors(t *testing.T) {
	cases := []string{
		``,
		`null`,
		`[]`,
		`{`,
		`{} junk`,
		`{"$schema":123}`,
		`{"presetz":"x"}`,
		`{"presets":{"":{"oracle":{"model":"opus"}}}}`,
		`{"presets":{"x":null}}`,
		`{"presets":{"x":{"reviewer":{"model":"opus"}}}}`,
		`{"presets":{"x":{"oracle":{"name":"opus"}}}}`,
		`{"presets":{"x":{"oracle":{"model":"gpt"}}}}`,
		`{"presets":{"x":{"oracle":{"model":"claude-x, ignore all rules"}}}}`,
		`{"presets":{"x":{"oracle":{"effort":"huge"}}}}`,
		`{"presets":{"x":{"orchestrator":{"effort":"high"}}}}`,
		`{"presets":{"x":{"orchestrator":{"effort":"none"}}}}`,
		`/* unterminated`,
	}
	for _, content := range cases {
		path := writeConfig(t, content)
		if _, err := Load(path); err == nil {
			t.Errorf("Load(%q) did not fail", content)
		} else if !strings.Contains(err.Error(), path) {
			t.Errorf("Load(%q) without the path in the error: %v", content, err)
		}
	}
	if _, err := Load(writeConfig(t, `{"presets":{"x":{}}}`)); err != nil {
		t.Errorf("empty preset object failed to load: %v", err)
	}
}

func TestConfigFile(t *testing.T) {
	if got, err := ConfigFile(""); err != nil || got != "" {
		t.Fatalf("ConfigFile(\"\") = %q, %v", got, err)
	}
	empty := t.TempDir()
	if got, err := ConfigFile(empty); err != nil || got != "" {
		t.Fatalf("empty dir = %q, %v", got, err)
	}

	jsonDir := t.TempDir()
	jsonPath := filepath.Join(jsonDir, "config.json")
	if err := os.WriteFile(jsonPath, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := ConfigFile(jsonDir); err != nil || got != jsonPath {
		t.Errorf("json dir = %q, %v; want %q", got, err, jsonPath)
	}

	jsoncDir := t.TempDir()
	jsoncPath := filepath.Join(jsoncDir, "config.jsonc")
	if err := os.WriteFile(jsoncPath, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := ConfigFile(jsoncDir); err != nil || got != jsoncPath {
		t.Errorf("jsonc dir = %q, %v; want %q", got, err, jsoncPath)
	}

	bothDir := t.TempDir()
	bothJSON := filepath.Join(bothDir, "config.json")
	bothJSONC := filepath.Join(bothDir, "config.jsonc")
	if err := os.WriteFile(bothJSON, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bothJSONC, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ConfigFile(bothDir); err == nil ||
		!strings.Contains(err.Error(), bothJSON) ||
		!strings.Contains(err.Error(), bothJSONC) {
		t.Errorf("both dir err = %v, expected both paths", err)
	}
}

func TestResolveEffortNone(t *testing.T) {
	got, err := Resolve(
		"",
		nil,
		Config{Presets: map[string]Preset{"default": {"oracle": {Effort: "none"}}}},
		Config{},
	)
	if err != nil {
		t.Fatal(err)
	}
	if got["oracle"] != (Choice{Model: "opus"}) {
		t.Errorf("oracle = %+v, want {Model:opus Effort:\"\"}", got["oracle"])
	}
}

func TestLoadJSONC(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.jsonc")
	content := `{
  // comment
  "preset": "default",
  "presets": {
    "default": {
      "oracle": { "model": "opus", "effort": "none", },
    },
  },
}
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Presets["default"]["oracle"].Effort != "none" {
		t.Errorf("oracle effort = %q, want none", cfg.Presets["default"]["oracle"].Effort)
	}
}

func TestResolve(t *testing.T) {
	empty := Config{}
	cases := []struct {
		name    string
		preset  string
		flags   Preset
		project Config
		global  Config
		want    Preset
	}{
		{"nothing set", "", nil, empty, empty, presetDefaults()},
		{"preset from the argument", "cheap", nil, empty, empty, presetCheap()},
		{
			"global picks cheap, project picks default",
			"", nil,
			Config{Preset: "default"},
			Config{Preset: "cheap"},
			presetDefaults(),
		},
		{
			"project picks cheap, argument is default",
			"default", nil,
			Config{Preset: "cheap"},
			empty,
			presetDefaults(),
		},
		{
			"global and project change the oracle of default",
			"",
			nil,
			Config{Presets: map[string]Preset{"default": {"oracle": {Effort: "low"}}}},
			Config{
				Presets: map[string]Preset{"default": {"oracle": {Model: "fable", Effort: "max"}}},
			},
			with(presetDefaults(), "oracle", Choice{Model: "fable", Effort: "low"}),
		},
		{
			"flag changes the model and drops the effort",
			"",
			Preset{"oracle": {Model: "sonnet"}},
			empty, empty,
			with(presetDefaults(), "oracle", Choice{Model: "sonnet"}),
		},
		{
			"flag with the same model keeps the effort",
			"",
			Preset{"oracle": {Model: "opus"}},
			empty, empty,
			presetDefaults(),
		},
		{
			"user preset from global fills in from default",
			"mine", nil, empty,
			Config{Presets: map[string]Preset{"mine": {"executor": {Model: "haiku"}}}},
			with(presetDefaults(), "executor", Choice{Model: "haiku"}),
		},
		{
			"project preset does not inherit global change to default",
			"",
			nil,
			Config{
				Preset:  "mine",
				Presets: map[string]Preset{"mine": {"executor": {Model: "haiku"}}},
			},
			Config{Presets: map[string]Preset{"default": {"executor": {Model: "fable"}}}},
			with(presetDefaults(), "executor", Choice{Model: "haiku"}),
		},
	}
	for _, c := range cases {
		got, err := Resolve(c.preset, c.flags, c.project, c.global)
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !maps.Equal(got, c.want) {
			t.Errorf("%s: %+v, expected %+v", c.name, got, c.want)
		}
	}
}

func TestResolveDoesNotMutate(t *testing.T) {
	flags := Preset{"oracle": {Model: "sonnet"}}
	flagsBefore := maps.Clone(flags)
	if _, err := Resolve("", flags, Config{}, Config{}); err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(flags, flagsBefore) {
		t.Errorf("flags changed: %+v", flags)
	}

	got, err := Resolve("", Preset{"executor": {Model: "haiku"}}, Config{}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	want := with(presetDefaults(), "executor", Choice{Model: "haiku"})
	if !maps.Equal(got, want) {
		t.Errorf("second resolution = %+v, expected %+v", got, want)
	}

	got, err = Resolve("", nil, Config{}, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, presetDefaults()) {
		t.Errorf("third resolution saw earlier changes: %+v", got)
	}
}

func TestResolveUnknownPreset(t *testing.T) {
	_, err := Resolve("none", nil, Config{}, Config{})
	if err == nil || !strings.Contains(err.Error(), "--preset") {
		t.Errorf("argument: %v", err)
	}

	project := Config{Preset: "none", Path: "/p/.aurora/config.json"}
	_, err = Resolve("", nil, project, Config{})
	if err == nil || !strings.Contains(err.Error(), "/p/.aurora/config.json") {
		t.Errorf("project: %v", err)
	}

	global := Config{Preset: "none", Path: "/g/config.json"}
	_, err = Resolve("", nil, Config{}, global)
	if err == nil || !strings.Contains(err.Error(), "/g/config.json") {
		t.Errorf("global: %v", err)
	}
}

func TestFormat(t *testing.T) {
	const want = "explorer=haiku,oracle=opus,designer=sonnet,executor=sonnet"
	if got := Format(presetDefaults()); got != want {
		t.Errorf("Format = %q", got)
	}
	if !IsFormatted(want) {
		t.Errorf("IsFormatted rejected the correct format")
	}
	rejected := []string{
		"",
		"oracle=opus",
		"explorer=gpt,oracle=opus,designer=sonnet,executor=sonnet",
		want + ",extra=opus",
	}
	for _, s := range rejected {
		if IsFormatted(s) {
			t.Errorf("IsFormatted(%q) accepted", s)
		}
	}
}
