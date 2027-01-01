package team

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Choice is the model and effort of a role; empty means not set.
type Choice struct {
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
}

// Preset maps each role to its choice.
type Preset map[string]Choice

// Config is the content of a config file; Path is the source file and does not come from the JSON.
type Config struct {
	Schema  string            `json:"$schema,omitempty"`
	Preset  string            `json:"preset,omitempty"`
	Presets map[string]Preset `json:"presets,omitempty"`
	Path    string            `json:"-"`
}

const (
	defaultPreset = "default"
	effortNone    = "none"
)

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

var builtin = map[string]Preset{
	"default": {
		Orchestrator: {Model: "opus"},
		"explorer":   {Model: "haiku"},
		"oracle":     {Model: "opus", Effort: "high"},
		"designer":   {Model: "sonnet", Effort: "medium"},
		"executor":   {Model: "sonnet", Effort: "medium"},
	},
	"cheap": {
		Orchestrator: {Model: "sonnet"},
		"explorer":   {Model: "haiku"},
		"oracle":     {Model: "opus", Effort: "medium"},
		"designer":   {Model: "haiku"},
		"executor":   {Model: "haiku"},
	},
}

// GlobalConfigDir returns the user's aurora config directory, or empty without an absolute xdg or home.
func GlobalConfigDir(xdg, home string) string {
	if filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "aurora")
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "aurora")
}

// GlobalConfig returns the user's config: under xdg if it is absolute, or under home/.config; empty without either.
func GlobalConfig(xdg, home string) string {
	dir := GlobalConfigDir(xdg, home)
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, "config.json")
}

// Root returns the root of the git repository that contains dir, or dir outside a repository.
func Root(dir string) string {
	dir = filepath.Clean(dir)
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		parent := filepath.Dir(d)
		if parent == d {
			return dir
		}
		d = parent
	}
}

// ProjectConfigDir returns .aurora at the root of the git repository that contains dir, or in dir outside a repository.
func ProjectConfigDir(dir string) string {
	return filepath.Join(Root(dir), ".aurora")
}

// ProjectConfig returns .aurora/config.json at the root of the git repository that contains dir, or in dir outside a repository.
func ProjectConfig(dir string) string {
	return filepath.Join(ProjectConfigDir(dir), "config.json")
}

// ConfigFile returns config.jsonc or config.json inside dir, empty if neither exists, or an error if both exist.
func ConfigFile(dir string) (string, error) {
	if dir == "" {
		return "", nil
	}
	jsoncPath := filepath.Join(dir, "config.jsonc")
	jsonPath := filepath.Join(dir, "config.json")
	_, jsoncErr := os.Stat(jsoncPath)
	if jsoncErr != nil && !errors.Is(jsoncErr, fs.ErrNotExist) {
		return "", fmt.Errorf("%s: %w", jsoncPath, jsoncErr)
	}
	_, jsonErr := os.Stat(jsonPath)
	if jsonErr != nil && !errors.Is(jsonErr, fs.ErrNotExist) {
		return "", fmt.Errorf("%s: %w", jsonPath, jsonErr)
	}
	hasJSONC := jsoncErr == nil
	hasJSON := jsonErr == nil
	if hasJSONC && hasJSON {
		return "", fmt.Errorf("both %s and %s exist; keep only one", jsoncPath, jsonPath)
	}
	if hasJSONC {
		return jsoncPath, nil
	}
	if hasJSON {
		return jsonPath, nil
	}
	return "", nil
}

// Load reads and validates a JSON or JSONC config file; an empty path or a missing file returns an empty Config, without error.
func Load(path string) (Config, error) {
	if path == "" {
		return Config{}, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	stripped, err := stripJSONC(data)
	if err != nil {
		return Config{}, fmt.Errorf("%s: invalid JSONC: %w", path, err)
	}
	trimmed := bytes.TrimSpace(stripped)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Config{}, fmt.Errorf("%s: invalid JSON: expected an object", path)
	}
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("%s: invalid JSON: %w", path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Config{}, fmt.Errorf("%s: content after the JSON object", path)
	}
	for name, p := range cfg.Presets {
		if name == "" {
			return Config{}, fmt.Errorf("%s: preset name cannot be empty", path)
		}
		if p == nil {
			return Config{}, fmt.Errorf("%s: presets.%s: expected an object", path, name)
		}
		for role, choice := range p {
			if err := checkChoice(role, choice); err != nil {
				return Config{}, fmt.Errorf("%s: presets.%s.%s: %w", path, name, role, err)
			}
		}
	}
	cfg.Path = path
	return cfg, nil
}

func checkChoice(role string, choice Choice) error {
	if role != Orchestrator && !slices.Contains(Roles, role) {
		return fmt.Errorf(
			"unknown role (accepted: %s, %s)",
			Orchestrator,
			strings.Join(Roles, ", "),
		)
	}
	if choice.Model != "" && !IsModel(choice.Model) {
		return fmt.Errorf(
			"invalid model %q (accepted: %s, or an ID starting with claude-)",
			choice.Model,
			strings.Join(Aliases, ", "),
		)
	}
	if choice.Effort == "" {
		return nil
	}
	if role == Orchestrator {
		return errors.New("orchestrator does not accept effort: use /effort in the session")
	}
	if choice.Effort != effortNone && !slices.Contains(efforts, choice.Effort) {
		return fmt.Errorf(
			"invalid effort %q (accepted: %s, %s)",
			choice.Effort,
			strings.Join(efforts, ", "),
			effortNone,
		)
	}
	return nil
}

// Resolve builds the chosen preset. The name comes from the argument, the project, the global config, or default. The choice starts from the built-in of the same name, or from default, and takes the global, project and flag layers, in that order. It changes neither the built-ins nor the arguments.
func Resolve(preset string, flags Preset, project, global Config) (Preset, error) {
	name, origin := defaultPreset, ""
	switch {
	case preset != "":
		name, origin = preset, "--preset"
	case project.Preset != "":
		name, origin = project.Preset, project.Path
	case global.Preset != "":
		name, origin = global.Preset, global.Path
	}
	base, isBuiltin := builtin[name]
	if !isBuiltin {
		if !defined(name, project) && !defined(name, global) {
			return nil, fmt.Errorf(
				"%s: preset %q does not exist; use a built-in one or create it in the config",
				origin,
				name,
			)
		}
		base = builtin[defaultPreset]
	}
	out := maps.Clone(base)
	apply(out, global.Presets[name])
	apply(out, project.Presets[name])
	apply(out, flags)
	return out, nil
}

func defined(name string, cfg Config) bool {
	_, ok := cfg.Presets[name]
	return ok
}

func apply(dst, layer Preset) {
	for role, choice := range layer {
		current := dst[role]
		if choice.Model != "" && choice.Model != current.Model {
			current = Choice{Model: choice.Model}
		}
		switch choice.Effort {
		case "":
		case effortNone:
			current.Effort = ""
		default:
			current.Effort = choice.Effort
		}
		dst[role] = current
	}
}

// Format writes the model of each role in Roles, in order, as role=model separated by commas.
func Format(p Preset) string {
	parts := make([]string, 0, len(Roles))
	for _, role := range Roles {
		parts = append(parts, role+"="+p[role].Model)
	}
	return strings.Join(parts, ",")
}

// IsFormatted reports whether s has exactly one valid model for each role in Roles, in that order.
func IsFormatted(s string) bool {
	parts := strings.Split(s, ",")
	if len(parts) != len(Roles) {
		return false
	}
	for i, part := range parts {
		role, model, ok := strings.Cut(part, "=")
		if !ok || role != Roles[i] || !IsModel(model) {
			return false
		}
	}
	return true
}
