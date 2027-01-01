# Otimizações de runtime, CI e pequenos ajustes: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** reduzir overhead de execução nos hooks e no lançador, eliminar reflexão e ramos inalcançáveis com `hook.Env`, remover duplicações no CI/tooling e aplicar os ajustes finais de código, testes e ajuda CLI.

**Architecture:** `cmd/aurora/main.go` lê o ambiente do hook uma única vez com `envx.Parse[hook.Env]()` e repassa a struct para `internal/hook`. Os hooks usam `exec` no shell para eliminar um processo pai por evento. `embed.go` cacheia a versão com `sync.OnceValue`, `mergeEnv` evita alocações extras e `mise.toml`/`scripts/coverage.sh` param de repetir trabalho ou deixar arquivos temporários.

**Tech Stack:** Go 1.27, `gocore/envx` v1.1.0, bash, mise, hk.

**Spec:** revisão técnica do repositório em `main` (`b457e3a`, v0.6.0).

## Global Constraints

- Nenhuma dependência externa nova em `go.mod` (`go mod tidy -diff` vazio).
- Código, comentários, mensagens e testes em inglês; `docs/` e `README.pt-BR.md` em português.
- Regras do `vxc`: sem comentários dentro de funções ou em nomes não exportados; imports agrupados (stdlib, terceiros, módulo local); linhas Go com até 100 caracteres.
- Nenhum acesso direto a `os.Getenv`, `os.LookupEnv` ou `os.Environ` em `internal/*`.
- `hooks.json` continua saindo com código 0 e silencioso quando `aurora` não está no `PATH` ou `AURORA_HOOK` está definido.
- `bash scripts/coverage.sh` com cobertura mínima de 80% e sem sujar o diretório de trabalho com `coverage.out`/`coverage.html`.

## Review Focus

1. `plugin/hooks/hooks.json` usando `exec aurora hook`: mantém saída vazia sem `aurora` no `PATH` e com `AURORA_HOOK=1`, além do `matcher` exato `Edit|Write|NotebookEdit` (`TestHookCommand`, tarefa 1).
2. `pruneStates` rodando apenas em `source: "startup"`: `compact`, `resume` e `clear` não percorrem a pasta de sessões a cada evento (`TestPruneOnlyOnStartup`, tarefa 2).
3. `mergeEnv` sem alocações de `key + "="`: não confunde chaves com prefixo comum (ex.: `FOO` vs `FOO_BAR`) e mantém substituição exata (`TestMergeEnv`, tarefa 3).
4. `scripts/coverage.sh`: usa arquivo temporário via `mktemp` removido no `trap EXIT`, e só gera `coverage.html` quando `COVERAGE_HTML=1` (tarefa 4).
5. `mise.toml`: não repete `actionlint` nem `shellcheck` em `lint`, e inclui `build` (Linux e macOS) em `ci` (tarefa 4).

---

### Task 1: `exec` em `plugin/hooks/hooks.json` e limpeza de `TestHookCommand`

**Files:**
- Modify: `plugin/hooks/hooks.json`, `cmd/aurora/main_test.go`

**Interfaces:**
- Produces: comando `"[ -z \"$AURORA_HOOK\" ] && command -v aurora >/dev/null 2>&1 || exit 0; AURORA_HOOK=1 exec aurora hook"` nos três hooks.

- [ ] **Passo 1: atualizar `TestHookCommand` em `cmd/aurora/main_test.go`**

- Substituir o caso antigo `"AURORA_EXECUTOR alone does not enable"` por verificação de `command` contendo `"exec aurora hook"` e verificar que `cfg.Hooks["PreToolUse"][0].Matcher == "Edit|Write|NotebookEdit"`.

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test ./cmd/aurora -run TestHookCommand`
Expected: FAIL.

- [ ] **Passo 3: atualizar `plugin/hooks/hooks.json`**

Adicionar `exec` antes de `aurora hook` nos três eventos.

- [ ] **Passo 4: rodar o teste**

Run: `go test -race ./cmd/aurora -run TestHookCommand`
Expected: PASS.

---

### Task 2: `hook.Env` sem reflexão no hot path e `pruneStates` apenas no `startup`

**Files:**
- Modify: `internal/hook/hook.go`, `internal/hook/guard.go`, `internal/hook/hook_test.go`, `internal/hook/guard_test.go`, `internal/hook/state_test.go`, `cmd/aurora/main.go`, `cmd/aurora/main_test.go`

**Interfaces:**
- Consumes: `envx.Parse[hook.Env]()` em `cmd/aurora/main.go`.
- Produces:
  - `type Env struct` exportada em `internal/hook/hook.go` com tags `env` para `AURORA_TEAM`, `AURORA_UNSET_MODEL`, `CLAUDE_ENV_FILE`, `CLAUDE_PROJECT_DIR`, `CLAUDE_PLUGIN_ROOT`, `CLAUDE_CONFIG_DIR` e `HOME`
  - `func Run(stdin io.Reader, stdout io.Writer, env Env, now time.Time) error`

- [ ] **Passo 1: adicionar `TestPruneOnlyOnStartup` em `internal/hook/hook_test.go`**

Criar um estado com 31 dias; rodar `SessionStart` com `source: "compact"` e conferir que o arquivo continua lá; rodar com `source: "startup"` e conferir que foi apagado.

- [ ] **Passo 2: atualizar `hook.go`, `guard.go`, `cmd/aurora/main.go` e testes**

- Remover `"github.com/Diaszano/gocore/envx"` de `internal/hook`.
- Eliminar os três ramos `if err != nil` inalcançáveis de `envx.GetOr`.
- Executar `defer func() { _ = pruneStates(now) }()` apenas quando `in.Source == "startup"`.
- Parsear `env, err := envx.Parse[hook.Env]()` em `cmd/aurora/main.go`.
- Atualizar `isolate` e os chamadores nos testes para usar `hook.Env`.

- [ ] **Passo 3: rodar os testes**

Run: `go test -race ./internal/hook ./cmd/aurora`
Expected: PASS.

---

### Task 3: `mergeEnv` sem alocações, `Version()` em cache e pequenos ajustes

**Files:**
- Modify: `internal/launch/launch.go`, `internal/launch/launch_test.go`, `embed.go`, `embed_test.go`, `internal/team/config.go`, `internal/team/team.go`, `cmd/aurora/main.go`

**Interfaces:**
- Produces:
  - `mergeEnv(base, extra []string) []string` não exportada e sem alocação de `key + "="`
  - `aurora.Version()` usando `sync.OnceValue(parseVersion)`
  - `team.Root` com `filepath.Clean(dir)` e uma chamada a `filepath.Dir` por nível
  - `modelID` com `\A...\z`
  - linha em branco antes de `"The rest goes unchanged..."` em `usage`

- [ ] **Passo 1: atualizar testes**

- Em `internal/launch/launch_test.go`: testar `mergeEnv` com chave de prefixo parecido (`AURORA_TEAM` e `AURORA_TEAM_EXTRA`) e sem duplicar variáveis.
- Em `embed_test.go`: validar `aurora.Version()` em duas chamadas consecutivas, `aurora.Skill` com delimitador `\n---\n` e `aurora.Templates` contendo `pro.jsonc`, `max.jsonc` e `ultra.jsonc`.

- [ ] **Passo 2: aplicar os ajustes**

- Unexportar `MergeEnv` para `mergeEnv` e comparar chaves com `ek, _, _ := strings.Cut(e, "="); ek == key`.
- Usar `sync.OnceValue(parseVersion)` em `embed.go`.
- Limpar `dir` e reutilizar `parent := filepath.Dir(d)` em `team.Root`.
- Trocar `^...$` por `\A...\z` em `modelID`.
- Ajustar espaçamento de `usage` em `cmd/aurora/main.go`.

- [ ] **Passo 3: rodar os testes**

Run: `go test -race -count=1 ./...`
Expected: PASS.

---

### Task 4: otimizações em `mise.toml` e `scripts/coverage.sh`

**Files:**
- Modify: `mise.toml`, `scripts/coverage.sh`

- [ ] **Passo 1: ajustar `mise.toml`**

- Remover `"actionlint"` e `"shellcheck scripts/*.sh"` de `[tasks.lint]` (já executados em `[tasks.hygiene]` via `hk check --all`).
- Criar `[tasks.build]` compilando `linux` e `darwin/arm64` (`go build -o /dev/null ./cmd/aurora` e `GOOS=darwin GOARCH=arm64 go build -o /dev/null ./cmd/aurora`).
- Incluir `"build"` em `[tasks.ci].depends`.

- [ ] **Passo 2: ajustar `scripts/coverage.sh`**

- Criar arquivo de profile temporário com `mktemp` e removê-lo em `trap 'rm -f "$profile"' EXIT`.
- Gerar `coverage.html` apenas quando `${COVERAGE_HTML:-0}` for `"1"`.

- [ ] **Passo 3: verificar scripts e cobertura**

Run: `bash -n scripts/coverage.sh && bash -n scripts/test-git-rules.sh && bash scripts/coverage.sh`
Expected: exit 0, cobertura >= 80%, nenhum `coverage.out` ou `coverage.html` criado na raiz do repositório.
