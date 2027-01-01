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

// Choice é o modelo e o esforço de um papel; vazio significa não definido.
type Choice struct {
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
}

// Preset associa cada papel à sua escolha.
type Preset map[string]Choice

// Config é o conteúdo de um arquivo de config; Path é o arquivo de origem e não vem do JSON.
type Config struct {
	Preset  string            `json:"preset,omitempty"`
	Presets map[string]Preset `json:"presets,omitempty"`
	Path    string            `json:"-"`
}

const defaultPreset = "padrao"

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

var builtin = map[string]Preset{
	"padrao": {
		Orchestrator: {Model: "opus"},
		"explorer":   {Model: "haiku"},
		"oracle":     {Model: "opus", Effort: "high"},
		"designer":   {Model: "sonnet", Effort: "medium"},
		"executor":   {Model: "sonnet", Effort: "medium"},
	},
	"barato": {
		Orchestrator: {Model: "sonnet"},
		"explorer":   {Model: "haiku"},
		"oracle":     {Model: "opus", Effort: "medium"},
		"designer":   {Model: "haiku"},
		"executor":   {Model: "haiku"},
	},
}

// GlobalConfig devolve a config do usuário: em xdg, se for absoluto, ou em home/.config; vazio sem nenhum dos dois.
func GlobalConfig(xdg, home string) string {
	if filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "orq", "config.json")
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "orq", "config.json")
}

// ProjectConfig devolve .orq/config.json na raiz do repositório git que contém dir, ou em dir fora de um repositório.
func ProjectConfig(dir string) string {
	root := dir
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			root = d
			break
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return filepath.Join(root, ".orq", "config.json")
}

// Load lê e valida o arquivo de config; caminho vazio ou arquivo ausente devolve uma Config vazia, sem erro.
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
	var cfg Config
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("%s: JSON inválido: %w", path, err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Config{}, fmt.Errorf("%s: conteúdo depois do objeto JSON", path)
	}
	for name, p := range cfg.Presets {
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
			"papel desconhecido (aceitos: %s, %s)",
			Orchestrator,
			strings.Join(Roles, ", "),
		)
	}
	if choice.Model != "" && !IsModel(choice.Model) {
		return fmt.Errorf(
			"modelo %q inválido (aceitos: %s, ou um ID que comece com claude-)",
			choice.Model,
			strings.Join(Aliases, ", "),
		)
	}
	if choice.Effort == "" {
		return nil
	}
	if role == Orchestrator {
		return errors.New("orchestrator não aceita effort: use /effort na sessão")
	}
	if !slices.Contains(efforts, choice.Effort) {
		return fmt.Errorf(
			"esforço %q inválido (aceitos: %s)",
			choice.Effort,
			strings.Join(efforts, ", "),
		)
	}
	return nil
}

// Resolve monta o preset escolhido. O nome vem do argumento, do projeto, do global ou do padrao. A escolha parte do embutido de mesmo nome, ou do padrao, e recebe global, projeto e flags, nessa ordem. Não altera os embutidos nem os argumentos.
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
				"%s: preset %q não existe; use um embutido ou crie-o na config",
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
		if choice.Effort != "" {
			current.Effort = choice.Effort
		}
		dst[role] = current
	}
}

// Format escreve o modelo de cada papel de Roles, em ordem, no formato papel=modelo separado por vírgula.
func Format(p Preset) string {
	parts := make([]string, 0, len(Roles))
	for _, role := range Roles {
		parts = append(parts, role+"="+p[role].Model)
	}
	return strings.Join(parts, ",")
}

// IsFormatted diz se s tem exatamente um modelo válido para cada papel de Roles, nessa ordem.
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
