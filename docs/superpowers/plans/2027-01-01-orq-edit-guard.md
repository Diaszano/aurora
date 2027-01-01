# Bloqueio de edição: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** com o modo orquestrador ligado, impedir de fato que a sessão principal edite arquivos do projeto, e fazer `/orq` e `/orq off` valerem para o hook.

**Architecture:** `orq hook` passa a guardar o modo de cada sessão em um arquivo e a tratar três eventos: `SessionStart` liga ou reinjeta as regras, `UserPromptExpansion` grava a escolha do `/orq` e `PreToolUse` bloqueia a edição com código de saída 2.

**Tech Stack:** Go 1.27, biblioteca padrão, `gocore/envx` v1.1.0, plugin do Claude Code.

**Spec:** `docs/superpowers/specs/2026-12-30-orq-team-design.md`: "Ligar, trocar e desligar", "Bloqueio de edição" e item 4 de "Entrega".

**Escopo:** só `feat/edit-guard`. Deepwork e doctor ficam para o PR seguinte.

## Global Constraints

- Branch `feat/edit-guard`, em `.worktrees/feat-edit-guard`. Nada é editado na cópia principal.
- Código, mensagens, testes, agentes, `SKILL.md` e `README.md` em inglês; `README.pt-BR.md` e `docs/` em português. Os dois READMEs mudam juntos.
- Um `claude` comum sem `/orq` não muda: nada é injetado nem bloqueado.
- Defeito do `orq` nunca trava a sessão: só um bloqueio intencional sai com código 2; qualquer erro sai com 1 e libera a edição.
- Os hooks saem com código 0, calados, sem o `orq` no `PATH` ou com `ORQ_HOOK` definido.
- Nenhuma dependência nova. Ambiente lido com `envx` no pacote `hook`.
- O `vxc` proíbe comentários dentro de funções e em nomes não exportados.
- `mise run ci` e `mise run plugin-validate` passam em cada commit; cobertura mínima de 80%.
- Nenhum teste automático abre o `claude` real nem toca no cache real do usuário: `HOME` e `XDG_CACHE_HOME` são temporários.
- Commits em inglês, Conventional Commits, sem `!` nem rodapé `BREAKING CHANGE`: publicariam a `1.0.0`. Sem card e sem atribuição de IA.
- Push, PR e merge só com confirmação do usuário.

## Fatos verificados para este plano

Capturados no Claude Code 2.1.352, com uma cópia temporária do plugin:

- `PreToolUse` traz `session_id`, `cwd`, `tool_name` e `tool_input.file_path`, absoluto. Na chamada do subagente vêm também `agent_id` e `agent_type`; na da sessão principal, não.
- `/orq haiku` gera `UserPromptExpansion` com `command_name: "orq:orq"` e `command_args: "haiku"`; `/orq:orq off` traz `"off"`.
- `--resume` e `/compact` mantêm o `session_id`. Compactar gera `SessionStart` com `source: "compact"`.
- `CLAUDE_PROJECT_DIR` chega aos hooks. `CLAUDE_ENV_FILE` só chega ao `SessionStart`.
- Com `unset ORQ_TEAM` gravado em `CLAUDE_ENV_FILE`, o Bash da sessão principal e o do subagente não veem a variável, e os hooks seguintes continuam vendo.

## Decisões deste plano

- **Estado:** `{"on":true,"args":"haiku opus"}`. `args` é o que o `/orq` recebeu, já validado, e entra no lugar de `$ARGUMENTS` ao reinjetar as regras. Assim a interpretação dos argumentos fica só no `SKILL.md`.
- **Exceções em worktrees:** `docs/` e `.orq/` são relativos à raiz git **do arquivo**, não à da sessão. Sem isso, um plano em `.worktrees/x/docs/plano.md` seria barrado em uma sessão aberta na cópia principal.
- **Falha ao gravar o estado na abertura:** as regras entram mesmo assim, com uma linha avisando que o bloqueio está desligado. Um erro no hook descartaria as regras também.
- **Compactação sem estado, com `ORQ_TEAM`:** liga o modo. Cobre a sessão que já estava aberta durante a atualização do `orq`.
- **`hooks.json`:** o comando deixa de exigir `ORQ_TEAM`, porque `/orq` também funciona em um `claude` comum.

## Review Focus

1. Arquivo novo em pasta que ainda não existe: o bloqueio vale, sem erro de caminho (`TestGuard`, tarefa 2).
2. Link simbólico em `docs/` com nome `.md` que aponta para código: bloqueia, porque vale o destino (`TestGuard`, tarefa 2).
3. Plano escrito em `.worktrees/x/docs/`, com a sessão na cópia principal: passa (`TestGuard`, tarefa 2).
4. `/orq` com argumento errado depois de `/orq off`: o modo continua desligado (`TestCommand`, tarefa 1).
5. Cache sem permissão de escrita ao abrir: a sessão abre com as regras e o aviso (`TestStartWithoutCache`, tarefa 1).

---

### Tarefa 1: estado da sessão e `/orq`

**Files:**
- Create: `internal/hook/state.go`, `internal/hook/state_test.go`
- Modify: `internal/hook/hook.go`, `internal/hook/hook_test.go`, `plugin/hooks/hooks.json`, `cmd/orq/main_test.go`

**Interfaces:**
- Consumes: `team.IsFormatted(string) bool`, `team.IsAlias(string) bool`, `orq.Skill`.
- Produces, no pacote `hook`:
  - `type state struct { On bool; Args string }`, com chaves JSON `on` e `args`
  - `loadState(session string) (s state, found bool, err error)`: arquivo ausente devolve `found == false`, sem erro
  - `saveState(session string, s state) error`
  - `pruneStates(now time.Time) error`
  - `event` com os campos novos `SessionID`, `CWD`, `AgentID`, `CommandName`, `CommandArgs` e `ToolInput{FilePath, NotebookPath}`

- [ ] **Passo 1: testes do estado, em `state_test.go`**

Um auxiliar `isolate(t)` aponta `HOME` e `XDG_CACHE_HOME` para `t.TempDir()`, e zera `ORQ_TEAM`, `CLAUDE_ENV_FILE` e `CLAUDE_PROJECT_DIR`. Todos os testes do pacote o usam.

- `TestState`: salvar `{On: true, Args: "haiku opus"}` e carregar devolve o mesmo valor; sessão desconhecida devolve `found == false` e `err == nil`; conteúdo `{` devolve erro.
- `TestStateSessionID`: `""`, `"../x"`, `"a/b"`, `"a.b"` e `"a\n"` dão erro em `loadState` e em `saveState`, e nenhum arquivo é criado.
- `TestPruneStates`: com `os.Chtimes`, um estado de 31 dias some e um de 29 dias fica; pasta inexistente não é erro.

- [ ] **Passo 2: testes dos eventos, em `hook_test.go`**

Os casos atuais de `TestRun` ganham `"session_id":"s1"`. O caso `compacts` muda: sem estado e com `ORQ_TEAM`, liga o modo.

- `TestStart`: com `ORQ_TEAM`, `startup`, `resume` e `clear` gravam `{On: true}` mesmo por cima de `{On: false}` ou de `Args` antigos.
- `TestStartPlain`: sem `ORQ_TEAM`, `resume` não imprime nada e mantém o estado `{On: true, Args: "haiku"}`.
- `TestStartWithoutCache`: com um arquivo comum no lugar da pasta de cache, a saída tem as regras e `edit guard is off`, e `err == nil`.
- `TestStartEnvFile`: com `ORQ_TEAM`, `CLAUDE_ENV_FILE` mantém o conteúdo anterior e termina com `unset ORQ_TEAM\n`; sem `ORQ_TEAM`, o arquivo não muda.
- `TestCompact`, em tabela:

| Estado | `ORQ_TEAM` | Saída |
|---|---|---|
| ligado, `haiku opus` | definido | time e `Requested arguments: "haiku opus"` |
| ligado, `haiku` | ausente | `Requested arguments: "haiku"` |
| desligado | definido | vazia |
| ausente | ausente | vazia |

- `TestCommand`, evento `UserPromptExpansion`, em tabela, partindo de `{On: false}`:

| Comando | Argumentos | Estado final |
|---|---|---|
| `orq:orq` | vazio | `{true, ""}` |
| `orq:orq` | `haiku` | `{true, "haiku"}` |
| `orq:orq` | `  haiku   opus ` | `{true, "haiku opus"}` |
| `orq:orq` | `gpt`, `haiku opus sonnet`, `haiku off` ou `claude-opus-5-6` | `{false, ""}` |
| `outro:comando` | `haiku` | `{false, ""}` |

Mais um caso: de `{On: true, Args: "haiku"}`, `off` leva a `{false, ""}`. Nenhum caso imprime nada.

- [ ] **Passo 3: teste do `hooks.json`, em `cmd/orq/main_test.go`**

`TestHookCommand` percorre todos os comandos do arquivo e confere que existem exatamente `SessionStart`, `UserPromptExpansion` e `PreToolUse`. Os casos "plain claude" e "ORQ_EXECUTOR alone" passam a esperar `1 hook\n`; "no orq in PATH" e "already inside the hook" continuam vazios.

- [ ] **Passo 4: rodar e ver falhar**

Run: `go test ./internal/hook ./cmd/orq`
Expected: FAIL, com `undefined: loadState`

- [ ] **Passo 5: implementar**

- Caminho: `<os.UserCacheDir()>/orq/sessions/<session_id>.json`. Pasta `0o700`, arquivo `0o600`. O `session_id` precisa casar com `\A[A-Za-z0-9-]+\z`.
- `Run` continua com a assinatura atual e separa por `HookEventName`.
- `SessionStart` com `ORQ_TEAM` válido e `source` diferente de `compact`: grava o estado, acrescenta `unset ORQ_TEAM` a `CLAUDE_ENV_FILE`, se existir, e injeta as regras. O `unset` também é gravado em `compact`.
- `pruneStates` roda em todo `SessionStart`, depois de gravar. O erro dela é ignorado de propósito: limpeza não pode atrapalhar a abertura.
- Textos de abertura:
  - início: o atual, sem mudança
  - compactação com time: ``Orchestrator mode is still on in this session, opened with `orq`, with this team: %s.``
  - compactação sem time: `Orchestrator mode is still on in this session, with the models defined in the plugin agents.`
  - falha no estado: ``The edit guard is off in this session, because `orq` could not save its state: %v``
- `hooks.json`: o mesmo comando nos três eventos, com `timeout` 5. `PreToolUse` tem `"matcher": "Edit|Write|NotebookEdit"`.

```sh
[ -z "$ORQ_HOOK" ] && command -v orq >/dev/null 2>&1 || exit 0; ORQ_HOOK=1 orq hook
```

- [ ] **Passo 6: rodar e ver passar**

Run: `mise run ci && mise run plugin-validate`
Expected: código 0 nos dois

- [ ] **Passo 7: commit**

```bash
git add internal/hook plugin/hooks cmd/orq
git commit -m "feat: keep the orchestrator mode of each session in a state file"
```

---

### Tarefa 2: bloqueio de edição

**Files:**
- Create: `internal/hook/guard.go`, `internal/hook/guard_test.go`
- Modify: `internal/hook/hook.go`, `internal/team/config.go`, `internal/team/config_test.go`, `cmd/orq/main.go`, `cmd/orq/main_test.go`

**Interfaces:**
- Consumes: `loadState`, `saveState`, `event` e `isolate`, da tarefa 1.
- Produces:
  - `team.Root(dir string) string`: a raiz do repositório git que contém `dir`, ou `dir` fora do git. É o laço que hoje está dentro de `ProjectConfig`, que passa a usá-la.
  - `hook.ErrBlocked error`, devolvido por `Run`; `cmd/orq` o converte em código 2.

- [ ] **Passo 1: testes do bloqueio, em `guard_test.go`**

`TestGuard` monta um repositório temporário com `.git/`, `main.go`, `docs/`, uma worktree em `.worktrees/x/` (com `.git` como arquivo) e estado `{On: true}`. `CLAUDE_PROJECT_DIR` é a raiz, salvo indicação. Em tabela:

| Caso | Bloqueia |
|---|---|
| `main.go` | sim |
| `new/deep/file.go`, em pasta inexistente | sim |
| `README.md` na raiz | sim |
| `docs/script.sh` | sim |
| `docs/link.md`, link simbólico para `../main.go` | sim |
| `docs/../main.go` | sim |
| caminho relativo `main.go`, com `cwd` na raiz | sim |
| `notebook_path` com `a.ipynb` | sim |
| `CLAUDE_PROJECT_DIR` em uma subpasta, arquivo na raiz | sim |
| raiz acessada por um link simbólico | sim |
| `.worktrees/x/main.go` | sim |
| `docs/plan.md`, `docs/a/b/plan.MD` | não |
| `.orq/deepwork/x.md` | não |
| `.worktrees/x/docs/plan.md` | não |
| arquivo em outro `t.TempDir()` | não |
| pasta irmã com o mesmo prefixo, `<raiz>-other/a.go` | não |
| `main.go` com `agent_id` | não |
| `main.go` com estado `{On: false}` | não |
| `main.go` sem estado | não |

Quando bloqueia, `errors.Is(err, ErrBlocked)` é verdadeiro e a mensagem contém `orq:executor`, `orq:designer` e `/orq off`.

`TestGuardErrors`: estado corrompido, `session_id` igual a `../x` e entrada sem caminho de arquivo devolvem erro que **não** é `ErrBlocked`.

- [ ] **Passo 2: testes de `team.Root` e do código de saída**

- `TestRoot`, em `config_test.go`: subpasta de um repositório, worktree com `.git` como arquivo e pasta fora do git.
- `TestRunHookBlocked`, em `cmd/orq/main_test.go`: liga o modo com um `SessionStart`, envia um `PreToolUse` de `Write` no projeto e espera código 2, stdout vazio e a mensagem no stderr. `TestRunHookError` continua esperando 1.

- [ ] **Passo 3: rodar e ver falhar**

Run: `go test ./...`
Expected: FAIL, com `undefined: ErrBlocked` e `undefined: team.Root`

- [ ] **Passo 4: implementar `guard(in event) error`**

Ordem: `agent_id` presente libera; estado ausente ou desligado libera; depois vem o caminho. Um caminho relativo parte de `cwd`. Sem `CLAUDE_PROJECT_DIR`, vale `cwd`.

O arquivo e a raiz passam por `resolve(path string) (string, error)`: `filepath.EvalSymlinks` no ancestral mais próximo que existe, mais o resto do caminho. "Dentro" se decide com `filepath.Rel`, nunca por prefixo de texto. As exceções usam o caminho relativo a `team.Root` da pasta do arquivo já resolvido.

Mensagem:

```text
orchestrator mode is on, so this session does not edit project files. Delegate this change to orq:executor, or to orq:designer for interface work. Only .orq/ and Markdown files in docs/ are yours to edit. Do not make the change through Bash or another tool. The user can turn the mode off with /orq off.
```

- [ ] **Passo 5: rodar e ver passar**

Run: `mise run ci && mise run plugin-validate`
Expected: código 0 nos dois

- [ ] **Passo 6: commit**

```bash
git add internal cmd/orq
git commit -m "feat: block project edits by the orchestrator"
```

---

### Tarefa 3: regras e documentação

**Files:**
- Modify: `plugin/skills/orq/SKILL.md`, `README.md`, `README.pt-BR.md`, `docs/superpowers/specs/2026-12-30-orq-team-design.md`

**Interfaces:**
- Consumes: o comportamento das tarefas 1 e 2.
- Produces: nada usado por outra tarefa.

- [ ] **Passo 1: `SKILL.md`**

Trocar o parágrafo de "Your role: orchestrator" por:

```text
You think: understand the request, plan, delegate, verify and report. You do not edit project files yourself, not even for small changes, and not through Bash either. A hook blocks Edit, Write and NotebookEdit in the project, except for `.orq/` and Markdown files in `docs/`: designs and plans are yours to write. When an edit is blocked, delegate it.
```

- [ ] **Passo 2: os dois READMEs**

- "How it works": os três eventos, onde fica o estado e o que fica livre (`.orq/`, Markdown em `docs/`, tudo fora do projeto).
- "Limits": sai "is an instruction, not a technical block" e sai "inherits the mode". Entram: Bash e ferramentas de edição de servidores MCP ainda conseguem alterar arquivos; em uma sessão aberta em uma worktree, a cópia principal conta como fora do projeto; sem o `orq` no `PATH`, `/orq` volta a ser só instrução.
- Atualização: plugin e binário juntos, e uma sessão nova.

- [ ] **Passo 3: design**

Passar para "Fatos verificados" o `unset ORQ_TEAM`, tirar "Isso ainda precisa ser testado" e registrar que as exceções valem a partir da raiz git do arquivo.

- [ ] **Passo 4: conferir e fazer o commit**

Run: `mise run ci && mise run plugin-validate`
Expected: código 0 nos dois

```bash
git add plugin/skills README.md README.pt-BR.md docs
git commit -m "docs: describe the edit guard"
```

---

### Tarefa 4: teste com o Claude real

Feita pelo orquestrador, com o binário da branch e o plugin da worktree, em um projeto temporário. Não muda a instalação do usuário. O cache é o real, porque trocar `HOME` tiraria o login; os estados criados são apagados no fim, pelos IDs das sessões do teste.

- [ ] **Passo 1:** aberta com `orq`, a sessão principal tenta criar `a.txt`. Esperado: bloqueado, e o arquivo não existe.
- [ ] **Passo 2:** o executor cria `b.txt`, e a sessão principal cria `docs/plan.md`. Esperado: os dois arquivos existem.
- [ ] **Passo 3:** na mesma sessão, `/orq haiku` e depois `/compact`. Esperado: o estado mantém `haiku`, e `a.txt` continua bloqueado.
- [ ] **Passo 4:** `/orq off`, e a sessão retomada com `claude --resume`, sem `ORQ_TEAM`, cria `a.txt`. Esperado: o arquivo existe.
- [ ] **Passo 5:** um `claude` comum cria `c.txt`. Esperado: o arquivo existe, e nenhum estado é criado.
- [ ] **Passo 6:** revisão final da branch inteira pelo oracle e relato ao usuário, antes de pedir o push.
