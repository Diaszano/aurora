# Correções de bugs do aurora: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** corrigir os 10 bugs identificados na revisão do `aurora` v0.6.0, cobrindo segurança do edit guard, atomicidade e limpeza de estado, escrita em `CLAUDE_ENV_FILE`, resolução de `PATH`/flags no `launch` e validação mais rígida de config e agentes.

**Architecture:** as correções atuam nos pacotes existentes (`internal/hook`, `internal/launch` e `internal/team`), mantendo as interfaces enxutas e sem novas dependências. Cada bug recebe um teste de regressão que falha antes da correção e passa depois.

**Tech Stack:** Go 1.27, biblioteca padrão, plugin do Claude Code.

**Spec:** revisão técnica do repositório em `main` (`b457e3a`, v0.6.0) e `docs/superpowers/specs/2027-01-01-aurora-design.md`.

## Global Constraints

- Nenhuma dependência externa nova em `go.mod` (`go mod tidy -diff` vazio).
- Código, comentários, mensagens e testes em inglês; documentação em `docs/` e `README.pt-BR.md` em português.
- Regras do `vxc`: sem comentários dentro de funções ou em nomes não exportados; imports agrupados (stdlib, terceiros, módulo local); linhas Go com até 100 caracteres; literais octais (`0o600`, `0o700`, `0o755`).
- Nenhum acesso direto a `os.Getenv`, `os.LookupEnv` ou `os.Environ` em `internal/*`.
- Defeito do `aurora` nunca trava a sessão: apenas bloqueio intencional retorna `ErrBlocked` (código 2).
- `bash scripts/coverage.sh` com cobertura mínima de 80%.
- Nenhum teste automático executa o `claude` real nem toca em `HOME`/`XDG_CACHE_HOME` reais.

## Review Focus

1. Symlink quebrado com `..` formando ciclo (`docs/dangling-loop.md -> nonexistent/../dangling-loop.md` ou ciclo de dois nós): `resolve` devolve `syscall.ELOOP` em vez de entrar em recursão infinita até estourar pilha ou timeout (`TestGuardErrors`, tarefa 1).
2. Caminhos com casing diferente no macOS (`/Users/Dev/App` vs `/users/dev/app/main.go`, `Docs/plan.MD`, `.Aurora/config.jsonc`): `withinCase` e `exemptCase` tratam prefixos sem permitir bypass (`TestGuardCaseInsensitive`, tarefa 1).
3. Gravações e leituras concorrentes de estado sob `-race`: nenhum JSON truncado e nenhum arquivo temporário `.state-*.tmp` sobrando (`TestStateAtomicConcurrent`, tarefa 2).
4. `/clear` em sessão comum (sem `AURORA_TEAM`): o estado é removido para não deixar o edit guard ligado sem as regras no contexto (`TestStartPlainClear`, tarefa 2).
5. `CLAUDE_ENV_FILE` sem quebra de linha final ou chamado duas vezes: `unsetVars` preserva a linha anterior com `\n` e não duplica `unset` (`TestStartEnvFile`, tarefa 3).

---

### Task 1: ciclo de symlink quebrado e case-insensitivity no macOS

**Files:**
- Modify: `internal/hook/guard.go`, `internal/hook/guard_test.go`

**Interfaces:**
- Produces, no pacote `hook`:
  - `resolve(path string) (string, error)` delegando para `resolveDepth(path string, depth int) (string, error)` com limite `maxSymlinks = 40` (`syscall.ELOOP`)
  - `withinCase(root, path string, fold bool) bool`
  - `exemptCase(file, root string, fold bool) bool`

- [ ] **Passo 1: escrever testes de regressão em `internal/hook/guard_test.go`**

Adicionar em `newRepo`:
- `docs/dangling-loop.md -> nonexistent/../dangling-loop.md`
- `docs/cycle-a.md -> nonexistent/../cycle-b.md`
- `docs/cycle-b.md -> nonexistent/../cycle-a.md`

Adicionar ambos os cenários em `TestGuardErrors` esperando erro diferente de `ErrBlocked`.
Criar `TestGuardCaseInsensitive` cobrindo:
- `withinCase("/Users/Dev/App", "/users/dev/app/main.go", true) == true`
- `withinCase("/Users/Dev/App", "/users/dev/app-other/main.go", true) == false`
- `exemptCase("/users/dev/app/Docs/plan.MD", "/Users/Dev/App", true) == true`
- `exemptCase("/users/dev/app/.Aurora/config.jsonc", "/Users/Dev/App", true) == true`
- `exemptCase("/users/dev/app/main.go", "/Users/Dev/App", true) == false`

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test -timeout 5s ./internal/hook -run 'TestGuardErrors|TestGuardCaseInsensitive'`
Expected: FAIL (timeout/stack overflow em `dangling-loop.md` e `undefined: withinCase`).

- [ ] **Passo 3: implementar em `internal/hook/guard.go`**

- Definir `const maxSymlinks = 40` e `const caseInsensitive = runtime.GOOS == "darwin"`.
- Em `resolveDepth`, retornar `"", syscall.ELOOP` quando `depth > maxSymlinks`, incrementando `depth+1` ao seguir `os.Readlink`.
- Implementar `pathEqual`, `splitPath`, `relWithin`, `withinCase` e `exemptCase`.
- Fazer `within` e `exempt` delegarem usando `caseInsensitive`.

- [ ] **Passo 4: rodar os testes**

Run: `go test -race ./internal/hook`
Expected: PASS.

---

### Task 2: estado atômico, limpeza resiliente e `/clear` em sessão comum

**Files:**
- Modify: `internal/hook/state.go`, `internal/hook/state_test.go`, `internal/hook/hook.go`, `internal/hook/hook_test.go`

**Interfaces:**
- Produces, no pacote `hook`:
  - `saveState(session string, s state) error` atômico (arquivo temporário + `os.Rename`)
  - `removeState(session string) error` (no-op para sessão ausente ou ID vazio/inválido)
  - `pruneStates(now time.Time) error` ignorando subdiretórios, arquivos não-`.json` e `fs.ErrNotExist`, acumulando erros via `errors.Join`

- [ ] **Passo 1: escrever testes que falham**

Em `internal/hook/state_test.go`:
- `TestStateAtomicConcurrent`: goroutines gravando e lendo `"s1"` em paralelo sob `-race`; nenhum erro de JSON e nenhum `.state-*.tmp` remanescente.
- `TestPruneStatesIgnoresOtherEntries`: subdiretório e arquivo `notes.txt` com 31 dias permanecem enquanto `old.json` com 31 dias é apagado.
- `TestRemoveState`: remove estado existente e não retorna erro para sessão inexistente ou `""`.

Em `internal/hook/hook_test.go`:
- `TestStartPlainClear`: com estado `{On: true, Args: "haiku"}` e sem `AURORA_TEAM`, evento `SessionStart` com `source: "clear"` devolve saída vazia e apaga o arquivo de estado.

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test -race ./internal/hook -run 'TestStateAtomicConcurrent|TestPruneStatesIgnoresOtherEntries|TestRemoveState|TestStartPlainClear'`
Expected: FAIL.

- [ ] **Passo 3: implementar em `internal/hook/state.go` e `internal/hook/hook.go`**

- Em `saveState`, usar `os.CreateTemp(dir, ".state-*.tmp")`, `Write`, `Close` e `os.Rename`, removendo o temporário em caso de erro antes do rename.
- Em `pruneStates`, pular `e.IsDir() || !strings.HasSuffix(e.Name(), ".json")`, ignorar `fs.ErrNotExist` e retornar `errors.Join(errs...)`.
- Criar `removeState`.
- Em `start`, quando `!team.IsFormatted(...)` e `in.Source == "clear"`, retornar `removeState(in.SessionID)`.

- [ ] **Passo 4: rodar os testes**

Run: `go test -race ./internal/hook`
Expected: PASS.

---

### Task 3: escrita segura e idempotente em `CLAUDE_ENV_FILE`

**Files:**
- Modify: `internal/hook/hook.go`, `internal/hook/hook_test.go`

**Interfaces:**
- Produces, no pacote `hook`:
  - `unsetVars(path string, names ...string)` garantindo quebra de linha antes de adicionar e evitando linhas `unset <NAME>` duplicadas

- [ ] **Passo 1: ampliar `TestStartEnvFile` em `internal/hook/hook_test.go`**

Adicionar casos:
- arquivo existente sem `\n` final (`"export A=1"` → `"export A=1\nunset AURORA_TEAM\n"`)
- chamada repetida com `"unset AURORA_TEAM\n"` já presente (não duplica)

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test ./internal/hook -run TestStartEnvFile`
Expected: FAIL.

- [ ] **Passo 3: substituir `unsetTeam` por `unsetVars` em `internal/hook/hook.go`**

Ler o arquivo existente (se existir), filtrar nomes que já possuem linha `unset <nome>`, prefixar `\n` quando o conteúdo anterior não estiver vazio e não terminar com `\n`, e fazer append em modo `0o600`.

- [ ] **Passo 4: rodar os testes**

Run: `go test -race ./internal/hook`
Expected: PASS.

---

### Task 4: `PATH` de `environ`, erros do `LookPath` e conflitos de flags no `launch`

**Files:**
- Modify: `internal/launch/launch.go`, `internal/launch/launch_test.go`

**Interfaces:**
- Produces, no pacote `launch`:
  - `lookPath(file, pathEnv string) (string, error)` respeitando o `PATH` recebido em `environ`, retornando erro específico para arquivo não executável e `exec.ErrDot` quando vier de `.`
  - `parse(args []string) (launch, error)` rejeitando `--model` combinado com orquestrador explícito e impedindo `--preset` de consumir outra flag como valor

- [ ] **Passo 1: escrever testes em `internal/launch/launch_test.go`**

- `TestLookPath`: `PATH` vindo de `environ` com `PATH` do processo vazio; `claude` presente sem permissão de execução reporta `"not executable"`; ausente reporta `"claude command not found in PATH"`.
- Em `TestParseErrors`:
  - `[]string{"--preset", "--oracle", "fable"}` contém `"--preset"`
  - `[]string{"--orchestrator", "sonnet", "--model", "haiku"}` contém `"--model"`
  - `[]string{"opus", "--model=haiku"}` contém `"--model"`

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test ./internal/launch -run 'TestLookPath|TestParseErrors'`
Expected: FAIL.

- [ ] **Passo 3: implementar em `internal/launch/launch.go`**

- Implementar `lookPath` usando `filepath.SplitList(pathEnv)` e `os.Stat`, e chamá-lo em `Run` com `envValue(environ, "PATH")`.
- Em `parse`, registrar `hasModelFlag`, não consumir argumentos iniciados por `-` como valor de `--preset`, e retornar erro se `hasModelFlag && l.flags[team.Orchestrator].Model != ""`.

- [ ] **Passo 4: rodar os testes**

Run: `go test -race ./internal/launch`
Expected: PASS.

---

### Task 5: validação estrita em `team.Load` e parser endurecido de `plugin/agents/*.md`

**Files:**
- Modify: `internal/team/config.go`, `internal/team/config_test.go`, `internal/team/agents.go`, `internal/team/agents_test.go`

**Interfaces:**
- Produces, no pacote `team`:
  - `Load(path string) (Config, error)` rejeitando `null`, `[]`, nome de preset vazio e preset `null`
  - `parseAgent(src string) (map[string]string, string, error)` normalizando CRLF e desescapando aspas YAML simples/duplas
  - `AgentsJSON(p Preset) (string, error)` exigindo `description` e `body` não vazios e ignorando itens vazios em `disallowedTools`

- [ ] **Passo 1: escrever testes em `config_test.go` e `agents_test.go`**

- Em `TestLoadErrors`: adicionar `null`, `[]`, `{"presets":{"":{"oracle":{"model":"opus"}}}}`, `{"presets":{"x":null}}`. Confirmar que `{"presets":{"x":{}}}` continua válido.
- Em `agents_test.go`: testar `description` com aspas duplas contendo `: `, aspas simples com `''`, frontmatter CRLF, vírgula extra em `disallowedTools`, e erro para `description` ou corpo vazio.

- [ ] **Passo 2: rodar e confirmar a falha**

Run: `go test ./internal/team`
Expected: FAIL.

- [ ] **Passo 3: implementar em `internal/team/config.go` e `internal/team/agents.go`**

- Em `Load`, após normalizar o JSON, exigir primeiro byte não-whitespace igual a `'{'`; validar `name != ""` e `p != nil`.
- Em `parseAgent`, normalizar `\r\n` para `\n` e aplicar `unquoteFrontmatter`.
- Em `AgentsJSON`, validar `front["description"] != ""` e `body != ""`, e ignorar ferramentas vazias após `strings.TrimSpace`.

- [ ] **Passo 4: rodar toda a suíte**

Run: `go test -race -count=1 ./...`
Expected: PASS em todos os pacotes.
