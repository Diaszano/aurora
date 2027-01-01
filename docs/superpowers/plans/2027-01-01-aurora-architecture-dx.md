# Melhorias de arquitetura, robustez e DX: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** adicionar suporte a `config.jsonc`, templates de configuração para os planos Claude Pro, Max e Ultra, limpeza explícita de esforço (`"effort": "none"`) e todas as melhorias de arquitetura, robustez e experiência de uso levantadas na revisão.

**Architecture:** o suporte a JSONC é um sanitizador puro na stdlib (`internal/team/jsonc.go`) chamado por `team.Load`, mantendo zero dependências novas. Os templates ficam em `templates/*.jsonc`, são embutidos em `embed.go` e expostos via `aurora template [pro|max|ultra]`. As proteções adicionais do hook e do `launch` reaproveitam o `Env` tipado e os helpers existentes.

**Tech Stack:** Go 1.27, biblioteca padrão, plugin do Claude Code.

**Spec:** revisão técnica do repositório em `main` (`b457e3a`, v0.6.0) e `docs/superpowers/specs/2027-01-01-aurora-design.md`.

## Global Constraints

- Nenhuma dependência externa nova em `go.mod` (`go mod tidy -diff` vazio).
- Código, comentários, templates, mensagens, testes e `README.md` em inglês; `README.pt-BR.md` e `docs/` em português. Os dois READMEs mudam juntos.
- Regras do `vxc`: sem comentários dentro de funções ou em nomes não exportados; imports agrupados (stdlib, terceiros, módulo local); linhas Go com até 100 caracteres; literais octais (`0o600`, `0o700`, `0o755`).
- Nenhum acesso direto a `os.Getenv`, `os.LookupEnv` ou `os.Environ` em `internal/*`.
- `templates/pro.jsonc` não pode usar `fable` como modelo de nenhum papel (o plano Pro não inclui Fable na assinatura).
- `bash scripts/coverage.sh` com cobertura mínima de 80%.

## Review Focus

1. Strings JSON contendo `//`, `/*`, `\"` ou `\\` seguidos de comentário real: `stripJSONC` preserva o conteúdo da string intacto (`TestStripJSONC`, tarefa 1).
2. `config.json` e `config.jsonc` existindo na mesma pasta: `team.ConfigFile` retorna erro citando ambos os arquivos, evitando ambiguidade silenciosa (`TestConfigFile`, tarefa 1).
3. Templates Pro/Max/Ultra: todo template carrega sem erro via `team.Load`, resolve todos os seus presets e gera JSON válido em `team.AgentsJSON` (`TestTemplatesValid`, tarefa 2).
4. Repositório de dotfiles em `$HOME/.git`: editar `$HOME/.claude/plans/...` e `$HOME/.claude/projects/...` continua liberado, enquanto `$HOME/.bashrc` e `$HOME/.claude/settings.json` são bloqueados (`TestGuardClaudeDirExempt`, tarefa 3).
5. Plugin e binário em versões diferentes após `git pull`: `SessionStart` avisa ambas as versões sem impedir a sessão de abrir (`TestVersionWarning`, tarefa 3).

---

### Task 1: suporte a `config.jsonc` e `"effort": "none"`

**Files:**
- Create: `internal/team/jsonc.go`, `internal/team/jsonc_test.go`
- Modify: `internal/team/config.go`, `internal/team/config_test.go`, `internal/launch/launch.go`, `internal/launch/launch_test.go`

**Interfaces:**
- Produces, no pacote `team`:
  - `stripJSONC(src []byte) ([]byte, error)` removendo `//`, `/* ... */` e vírgulas finais antes de `}` ou `]`
  - `GlobalConfigDir(xdg, home string) string`
  - `ProjectConfigDir(dir string) string`
  - `ConfigFile(dir string) (string, error)` aceitando `config.jsonc` ou `config.json`, com erro se ambos existirem
  - suporte a `"effort": "none"` em `checkChoice` e `apply` (limpando esforço herdado sem trocar o modelo)

- [ ] **Passo 1: escrever testes em `internal/team/jsonc_test.go` e `internal/team/config_test.go`**

Cobrir: comentários `//` e `/* */` (simples e multilinha), URLs e `/*` dentro de strings, escapes `\"` e `\\`, vírgulas finais em objetos aninhados e após comentários, comentário de bloco não terminado, arquivo só com comentários, `ConfigFile` (vazio, só `.json`, só `.jsonc`, ambos), e `"effort": "none"` (limpa `oracle.Effort`, rejeitado em `orchestrator`).
Em `internal/launch/launch_test.go`, testar carregamento de `.aurora/config.jsonc`, `$XDG_CONFIG_HOME/aurora/config.jsonc` e erro de conflito quando ambos os arquivos existem.

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test ./internal/team ./internal/launch`
Expected: FAIL (`undefined: stripJSONC`, `undefined: ConfigFile`).

- [ ] **Passo 3: implementar `jsonc.go`, atualizar `config.go` e `launch.go`**

- Implementar `stripJSONC` em duas passagens (`stripComments` e `stripTrailingCommas`).
- Chamar `stripJSONC` em `team.Load` antes da checagem de `'{'` e do decode JSON.
- Adicionar `GlobalConfigDir`, `ProjectConfigDir` e `ConfigFile`; manter `GlobalConfig` e `ProjectConfig` delegando a eles.
- Usar `team.ConfigFile` em `launch.Run`.
- Permitir `effortNone = "none"` para papéis de agentes e zerar `current.Effort` em `apply`.

- [ ] **Passo 4: rodar os testes**

Run: `go test -race ./internal/team ./internal/launch`
Expected: PASS.

---

### Task 2: templates para planos Pro, Max e Ultra e comando `aurora template`

**Files:**
- Create: `templates/pro.jsonc`, `templates/max.jsonc`, `templates/ultra.jsonc`, `internal/team/templates.go`, `internal/team/templates_test.go`
- Modify: `embed.go`, `cmd/aurora/main.go`, `cmd/aurora/main_test.go`

**Interfaces:**
- Produces:
  - pacote `aurora`: `var Templates embed.FS` (`//go:embed templates/*.jsonc`)
  - pacote `team`:
    - `var PlanTemplates = []string{"pro", "max", "ultra"}`
    - `func Template(plan string) (string, error)`
    - `func TemplateSummary() string`
  - CLI: `aurora template` (resumo) e `aurora template <pro|max|ultra>` (imprime JSONC no stdout)

Base dos planos (Anthropic, dezembro de 2026):
- **Pro** ($20/mês): 1x limite de 5h e semanal; inclui `opus`, `sonnet`, `haiku` (`fable` apenas via créditos extras). Presets: `pro`, `pro-saver`, `pro-deep`.
- **Max** ($100/mês): 5x Pro em 5h e semanal; inclui `fable` (até 50% do limite semanal), `opus`, `sonnet`, `haiku` + $100/mês de créditos API. Presets: `max`, `max-fable`, `max-saver`.
- **Ultra** ($200/mês): 10x Pro semanal, sem limite de 5h para contas verificadas; inclui `fable` (até 50% do limite semanal), `opus`, `sonnet`, `haiku` + $200/mês de créditos API. Presets: `ultra`, `ultra-fable`, `ultra-fast`.

- [ ] **Passo 1: escrever testes em `internal/team/templates_test.go` e `cmd/aurora/main_test.go`**

- `TestTemplatesValid`: para cada item de `PlanTemplates`, grava em arquivo `.jsonc`, carrega via `team.Load`, resolve todo preset com `team.Resolve` e gera `team.AgentsJSON`; garante ausência de `fable` em `pro.jsonc`; testa plano inválido e `TemplateSummary()`.
- Em `cmd/aurora/main_test.go`: testar `aurora template`, `aurora template pro`, `aurora template max`, `aurora template ultra`, `aurora template free` (código 2) e argumentos extras (código 2).

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test ./internal/team ./cmd/aurora -run 'TestTemplates|TestRunTemplate'`
Expected: FAIL.

- [ ] **Passo 3: criar templates, embutir em `embed.go`, implementar `templates.go` e ligar no `main.go`**

Escrever os três arquivos `.jsonc` comentados em inglês, embutir com `//go:embed templates/*.jsonc`, implementar `Template` e `TemplateSummary`, e adicionar `case "template":` e ajuda atualizada em `cmd/aurora/main.go`.

- [ ] **Passo 4: rodar os testes**

Run: `go test -race ./internal/team ./cmd/aurora .`
Expected: PASS.

---

### Task 3: robustez do hook e do `launch`

**Files:**
- Modify: `internal/hook/hook.go`, `internal/hook/guard.go`, `internal/hook/state.go`, `internal/hook/hook_test.go`, `internal/hook/guard_test.go`, `internal/hook/state_test.go`, `internal/launch/launch.go`, `internal/launch/launch_test.go`
- Create: `internal/launch/exec_unix.go`, `internal/launch/exec_other.go`

**Interfaces:**
- Produces:
  - aviso de versão divergente (`pluginRoot/.claude-plugin/plugin.json` vs `aurora.Version()`) no `SessionStart`
  - validação de `tool_name` em `guard` (`Edit`, `Write`, `NotebookEdit`)
  - `AURORA_UNSET_MODEL=1` no `launch` quando o `aurora` injeta `ANTHROPIC_MODEL`, fazendo o `SessionStart` executar `unset ANTHROPIC_MODEL` e `unset AURORA_UNSET_MODEL`
  - argumentos case-insensitive em `/aurora` (`OFF`, `Haiku`, `SONNET OPUS`)
  - exceção para `~/.claude/projects/` e `~/.claude/plans/` (ou `CLAUDE_CONFIG_DIR`)
  - suporte a `_` em `sessionID` (`\A[A-Za-z0-9_-]+\z`)
  - `execClaude` separado em `exec_unix.go` (`//go:build unix`) e `exec_other.go` (`//go:build !unix`)

- [ ] **Passo 1: escrever testes cobrindo cada comportamento**

- `TestVersionWarning`: versão igual (sem aviso), divergente (mostra ambas as versões), ausente/inválida (sem aviso e sem erro).
- `TestGuardToolName`: `PreToolUse` com `tool_name: "Read"` retorna `nil`.
- `TestLaunchUnsetModel` / `TestStartEnvFile`: `AURORA_UNSET_MODEL=1` só entra quando `aurora` define `ANTHROPIC_MODEL` e o shell não o tinha exportado; `CLAUDE_ENV_FILE` recebe `unset ANTHROPIC_MODEL` e `unset AURORA_UNSET_MODEL`.
- `TestCommand`: casos `OFF`, `Haiku` e `SONNET OPUS`.
- `TestGuardClaudeDirExempt`: repositório git em `HOME`, permitindo `.claude/plans/p.md` e `.claude/projects/x/MEMORY.md`, bloqueando `.bashrc` e `.claude/settings.json`, além de `CLAUDE_CONFIG_DIR` customizado.
- `TestStateSessionID`: aceitar `"sess_123"`.

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test -race ./internal/hook ./internal/launch`
Expected: FAIL nos novos casos.

- [ ] **Passo 3: implementar as melhorias**

Aplicar as mudanças nos arquivos listados acima, mantendo `exec_other.go` com mensagem explícita para sistemas não-UNIX.

- [ ] **Passo 4: rodar testes e builds multiplataforma**

Run: `go test -race -count=1 ./... && GOOS=windows GOARCH=amd64 go build -o /dev/null ./cmd/aurora`
Expected: PASS e exit 0.

---

### Task 4: atualizar `README.md` e `README.pt-BR.md`

**Files:**
- Modify: `README.md`, `README.pt-BR.md`

- [ ] **Passo 1: documentar `config.jsonc`, `"effort": "none"` e templates Pro/Max/Ultra**

Manter as duas versões sincronizadas: mencionar suporte a comentários e vírgulas finais em `config.jsonc`, erro se `.json` e `.jsonc` existirem juntos, limpeza de esforço com `"effort": "none"`, o comando `aurora template [pro|max|ultra]` e uma tabela resumindo limites e modelos dos três planos.

- [ ] **Passo 2: revisar consistência**

Conferir que todos os comandos e nomes de presets citados nos READMEs batem exatamente com `templates/*.jsonc` e `cmd/aurora/main.go`.
