# Hook de sessão em Go: plano de implementação (PR 2 de 5)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** levar o hook de sessão do shell para `orq hook`, em Go com `envx`, e separar o plugin do código, sem mudar o time nem as regras do orquestrador.

**Architecture:** tudo o que o plugin instala vai para `plugin/`. Um pacote na raiz embute o `SKILL.md` e o `plugin.json`, então `/orq` e `orq hook` usam o mesmo texto. `cmd/orq` só escolhe entre ajuda, versão, hook e abrir o `claude`; a lógica fica em `internal/`.

**Tech Stack:** Go 1.27, `github.com/Diaszano/gocore/envx` v1.1.0, hooks de plugin do Claude Code.

**Spec:** `docs/superpowers/specs/2026-12-30-orq-team-design.md`, item 2 de "Entrega", com "Linha de comando" e "Organização".

**Escopo:** só o PR 2. Ficam para depois: papéis novos, config, presets, `--agents` e `ORQ_TEAM` (PR 3); estado da sessão, `/orq off` no hook e bloqueio de edição (PR 4); `orq doctor` (PR 5). Até lá, `orq doctor` continua chegando ao `claude`.

## Global Constraints

- Branch `feat/go-session-hook`, a partir da `main`, em `.worktrees/feat-go-session-hook`. Nada é editado na cópia principal.
- `ORQ_EXECUTOR` e `ORQ_REVIEWER` continuam com o mesmo nome e significado.
- O texto que o hook injeta é idêntico, byte a byte, ao do `session-start.sh` atual.
- Um `claude` comum não muda: sem `ORQ_EXECUTOR`, o hook não chama o `orq` nem imprime nada.
- Do gocore entra só `envx`. Nenhuma outra dependência.
- Mensagens ao usuário, README e comentários em português; o texto injetado continua em inglês.
- O `vxc` proíbe comentários dentro de funções e em nomes não exportados.
- `mise run ci` passa em cada commit, com cobertura mínima de 80%.
- Commits em inglês, Conventional Commits, sem card do Jira e sem atribuição de IA.
- Push, PR e merge só com confirmação do usuário.

## Review Focus

1. `orq hook` com entrada inválida: avisa no stderr e sai com 1, nunca com 2, porque 2 bloqueia a ação em alguns eventos (`TestRunHookError`, tarefa 2).
2. `orq` fora do `PATH` do Claude: o hook sai com 0, calado (`TestHookCommand`, tarefa 2).
3. Plugin novo com binário antigo: o `orq hook` antigo abre um `claude`, e o hook desse `claude` tem de parar ali, sem recursão (`TestHookCommand`, tarefa 2).
4. Evento que este PR não trata: calado e com código 0 (`TestRun`, tarefa 2).
5. `--version`, `--help` ou `hook` depois do primeiro argumento, como em `orq -p hook`: chegam intactos ao `claude` (`TestRunPassesThrough`, tarefa 1).

---

### Task 1: Separar o plugin e o código, com `--help` e `--version`

**Files:**
- Move (`git mv`): `.claude-plugin/plugin.json` → `plugin/.claude-plugin/plugin.json`; `agents/`, `hooks/` e `skills/` → `plugin/`
- Create: `embed.go`, `embed_test.go`, `internal/team/team.go`, `internal/launch/launch.go`, `internal/launch/launch_test.go`
- Modify: `cmd/orq/main.go`, `cmd/orq/main_test.go`, `.claude-plugin/marketplace.json`, `.releaserc.json`, `mise.toml`, `README.md`

**Interfaces:**
- Consumes: nada.
- Produces:
  - pacote `orq` (raiz): `var Skill string`, `func Version() string`
  - pacote `team`: `var Aliases []string`, `func IsAlias(s string) bool`
  - pacote `launch`: `func Run(cliArgs []string) error`, `func MergeEnv(base, extra []string) []string`
  - pacote `main`: `func run(args []string, stdout, stderr io.Writer) int`

- [ ] **Step 1: Mover os arquivos do plugin e corrigir os caminhos**

- `marketplace.json`: `"source": "./plugin"`. O arquivo continua em `.claude-plugin/`, na raiz.
- `.releaserc.json`: `.claude-plugin/plugin.json` vira `plugin/.claude-plugin/plugin.json` em todas as ocorrências (o `prepareCmd` e os `assets`).
- `mise.toml`: o shellcheck passa a ler `plugin/hooks/*.sh`; `plugin-validate` roda `["claude plugin validate .", "claude plugin validate ./plugin"]`.
- `TestSessionStartHook`: o caminho vira `../../plugin/hooks/session-start.sh`.

Run: `go test ./... && mise run plugin-validate`
Expected: PASS; as duas validações saem com 0. A falta de licença e de ícone aparece como aviso e está fora do escopo.

- [ ] **Step 2: Escrever os testes do pacote raiz e da linha de comando**

`embed_test.go`:

```go
func TestEmbedded(t *testing.T) {
	if !strings.HasPrefix(orq.Skill, "---\nname: orq\n") {
		t.Errorf("SKILL.md inesperado: %.40q", orq.Skill)
	}
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(orq.Version()) {
		t.Errorf("versão = %q", orq.Version())
	}
}
```

`cmd/orq/main_test.go`:

```go
func TestRunOwnCommands(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	tests := []struct {
		arg  string
		want string
	}{
		{"--help", "claude --help"},
		{"-h", "claude --help"},
		{"--version", "orq " + orq.Version() + "\n"},
		{"-v", "orq " + orq.Version() + "\n"},
	}
	for _, tt := range tests {
		var stdout, stderr strings.Builder
		if code := run([]string{tt.arg}, &stdout, &stderr); code != 0 {
			t.Errorf("%s: código = %d, stderr = %q", tt.arg, code, stderr.String())
		}
		if !strings.Contains(stdout.String(), tt.want) {
			t.Errorf("%s: stdout = %q, esperado conter %q", tt.arg, stdout.String(), tt.want)
		}
	}
}

func TestRunPassesThrough(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, args := range [][]string{nil, {"-p", "--version"}, {"-p", "--help"}, {"-p", "hook"}} {
		var stdout, stderr strings.Builder
		code := run(args, &stdout, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), "não encontrei o comando claude") {
			t.Errorf("%q: código = %d, stderr = %q", args, code, stderr.String())
		}
	}
}
```

Os testes atuais de `parse`, `command`, `mergeEnv`, `TestRunErrors` e `TestRunExecsClaude` vão para `internal/launch/launch_test.go` com as mesmas asserções; só mudam os nomes `Run` e `MergeEnv`. `TestSessionStartHook` fica em `cmd/orq` até a tarefa 2.

Run: `go test ./...`
Expected: não compila, porque os pacotes ainda não existem.

- [ ] **Step 3: Criar `embed.go`, `internal/team` e `internal/launch`**

- `embed.go`: `Skill` com `//go:embed plugin/skills/orq/SKILL.md`; o `plugin.json` embutido em uma variável não exportada; `Version()` devolve o campo `version` dele.
- `team`: `Aliases` é `fable, opus, sonnet, haiku`, nessa ordem.
- `launch`: o código atual de `main.go`, movido sem mudar comportamento. `run` vira `Run`, `mergeEnv` vira `MergeEnv`; `aliases` e `isAlias` passam a vir de `team`; `parse`, `command` e `isOrchestrator` continuam internos.

- [ ] **Step 4: Reescrever `cmd/orq/main.go`**

`main` só chama `os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))`. `run` olha apenas `args[0]`: `--help` e `-h` imprimem a ajuda, `--version` e `-v` imprimem `orq <versão>`, e o resto vai para `launch.Run`. Um erro sai no stderr como `orq: <erro>`, com código 2, como hoje.

A ajuda:

```text
orq abre o Claude Code em modo orquestrador.

Uso:
  orq [orquestrador [executor]] [opções] [argumentos do claude]

Opções:
  --orquestrador <modelo>   quem pensa e delega (padrão: opus)
  --executor <modelo>       quem implementa (padrão: sonnet)
  --reviewer <modelo>       quem revisa (padrão: opus)
  -h, --help                mostra esta ajuda
  -v, --version             mostra a versão do orq

Modelos: fable, opus, sonnet e haiku. O orquestrador também aceita um ID completo, como claude-opus-5-6.
O resto vai intacto para o claude. Para a ajuda e a versão dele, use claude --help e claude --version.
```

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Atualizar o README**

- Bloco de uso: acrescentar `orq --help` e `orq --version`.
- "Como funciona": os caminhos viram `plugin/hooks/session-start.sh` e `plugin/skills/orq/SKILL.md`.
- Último parágrafo de "Desenvolvimento": o release grava a versão em `plugin/.claude-plugin/plugin.json`. O Claude Code lê o plugin direto da pasta do clone, então não há `plugin update` a rodar. Para atualizar os dois juntos: `git pull && go build -o ~/.local/bin/orq ./cmd/orq`, e abrir uma sessão nova.

- [ ] **Step 6: Testar o `prepareCmd` em uma cópia**

Em um diretório temporário com uma cópia de `plugin/`, extrair o comando de `.releaserc.json` com `jq`, trocar `${nextRelease.version}` por `0.2.0` e rodar.
Expected: saída 0, e o `diff` com o original mostra só a linha `version`.

- [ ] **Step 7: Verificar e fazer o commit**

Run: `mise run fmt && git add -A && mise run ci`
Expected: saída 0.

```bash
git commit -m "feat: add help and version, and move the plugin to its own folder"
```

### Task 2: `orq hook`

**Files:**
- Create: `internal/hook/hook.go`, `internal/hook/hook_test.go`, `internal/hook/testdata/startup.txt`, `internal/hook/testdata/compact.txt`, `go.sum`
- Modify: `cmd/orq/main.go`, `cmd/orq/main_test.go`, `plugin/hooks/hooks.json`, `go.mod`, `mise.toml`, `README.md`
- Delete: `plugin/hooks/session-start.sh`

**Interfaces:**
- Consumes: `orq.Skill`, `team.IsAlias`, `launch.MergeEnv`.
- Produces: pacote `hook`: `func Run(stdin io.Reader, stdout io.Writer) error`. No `main`, a assinatura vira `run(args []string, stdin io.Reader, stdout, stderr io.Writer) int`.

- [ ] **Step 1: Gravar a saída atual do shell como referência**

Antes de apagar o script:

```bash
mkdir -p internal/hook/testdata
for source in startup compact; do
  printf '{"source":"%s"}' "$source" |
    ORQ_EXECUTOR=haiku ORQ_REVIEWER=sonnet sh plugin/hooks/session-start.sh > "internal/hook/testdata/$source.txt"
done
```

- [ ] **Step 2: Escrever os testes**

`internal/hook/hook_test.go`, com `TestRun` em tabela. A entrada é `{"hook_event_name":"<evento>","source":"<source>"}`:

| Caso | Evento e source | `ORQ_EXECUTOR` | `ORQ_REVIEWER` | Saída |
|---|---|---|---|---|
| abre | `SessionStart`, `startup` | `haiku` | `sonnet` | igual a `testdata/startup.txt` |
| retoma | `SessionStart`, `resume` | `haiku` | `sonnet` | igual a `testdata/startup.txt` |
| compacta | `SessionStart`, `compact` | `haiku` | `sonnet` | igual a `testdata/compact.txt` |
| reviewer ausente | `SessionStart`, `startup` | `haiku` | vazio | contém `Requested arguments: "haiku opus"` |
| sem orq | `SessionStart`, `startup` | vazio | vazio | vazia |
| modelo inválido | `SessionStart`, `startup` | `gpt` | `sonnet` | vazia |
| outro evento | `PreToolUse`, sem source | `haiku` | `sonnet` | vazia |

Todos devolvem erro nulo. `TestRunInvalidJSON` passa `{` e espera erro.

Em `cmd/orq/main_test.go`, trocar `TestSessionStartHook` por:

```go
func TestRunHookError(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{"hook"}, strings.NewReader("{"), &stdout, &stderr)
	if code != 1 || stdout.String() != "" || !strings.HasPrefix(stderr.String(), "orq: ") {
		t.Errorf("código = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
	}
}
```

E `TestHookCommand`, que lê o `command` de `../../plugin/hooks/hooks.json` e o roda com `/bin/sh -c`, com um `orq` falso (`#!/bin/sh`, depois `echo "$ORQ_HOOK $*"`) em um diretório temporário:

| Caso | `PATH` | `ORQ_EXECUTOR` | `ORQ_HOOK` | Saída | Código |
|---|---|---|---|---|---|
| sessão do orq | com o falso | `haiku` | vazio | `1 hook\n` | 0 |
| claude comum | com o falso | vazio | vazio | vazia | 0 |
| sem orq no PATH | vazio | `haiku` | vazio | vazia | 0 |
| já dentro do hook | com o falso | `haiku` | `1` | vazia | 0 |

Run: `go test ./...`
Expected: não compila, porque `hook` ainda não existe.

- [ ] **Step 3: Implementar `hook.Run`**

`go get github.com/Diaszano/gocore@v1.1.0`. Decodificar `hook_event_name` e `source`; fora de `SessionStart`, devolver nulo. Ler as variáveis com `envx.GetOr`: `ORQ_EXECUTOR` com padrão vazio, `ORQ_REVIEWER` com padrão `opus`. Se algum dos dois não for `team.IsAlias`, devolver nulo sem escrever. O corpo é o `orq.Skill` sem o frontmatter, com `$ARGUMENTS` trocado por `<executor> <reviewer>`, depois da mesma frase de abertura do shell.

- [ ] **Step 4: Ligar em `main.go` e no plugin**

Com `args[0] == "hook"`, `run` chama `hook.Run`, e um erro sai com código 1. O `command` de `hooks.json`, com `timeout` ainda em 5:

```sh
[ -z "$ORQ_HOOK" ] && [ -n "$ORQ_EXECUTOR" ] && command -v orq >/dev/null 2>&1 || exit 0; ORQ_HOOK=1 orq hook
```

Apagar `plugin/hooks/session-start.sh` e tirar `plugin/hooks/*.sh` do shellcheck em `mise.toml`. `hook` não entra na ajuda: é de uso interno.

Run: `go test ./...`
Expected: PASS.

- [ ] **Step 5: Atualizar o README**

- "Instalação": o plugin e o binário precisam ser da mesma versão, e o `orq` precisa estar no `PATH`; sem ele, o modo não liga.
- "Como funciona", item 2: o hook chama `orq hook`, que lê as variáveis e injeta as regras do `SKILL.md` embutido no binário. Depois de editar o `SKILL.md`, refaça o `go build`.
- "Limites": um plugin novo com um binário anterior a esta versão abre um `claude` extra no início de cada sessão do `orq`, por até 5 segundos, e pode gastar tokens. Resolve-se com o `go build`.

- [ ] **Step 6: Verificar e fazer o commit**

Run: `mise run fmt && git add -A && mise run ci && mise run plugin-validate`
Expected: saída 0.

```bash
git commit -m "feat: run the session hook in Go"
```

- [ ] **Step 7: Testar com o Claude real**

Gasta poucos tokens. Compilar em um diretório temporário e desligar o plugin instalado só nesta chamada, para valer o da worktree:

```bash
bin="$(mktemp -d)" && go build -o "$bin/orq" ./cmd/orq
PATH="$bin:$PATH" orq haiku haiku --plugin-dir "$PWD/plugin" \
  --settings '{"enabledPlugins":{"orq@orq":false}}' \
  -p "Sem usar ferramentas: quais modelos executam e revisam nesta sessão?"
```

Expected: responde `haiku` para executor e `opus` para reviewer. Repetir com `claude` no lugar de `orq haiku haiku`: a resposta não cita o modo orquestrador.

## Depois das tarefas

Cada item pede confirmação do usuário:

1. Enviar a branch e abrir o PR em rascunho, com o título `feat: run the session hook in Go` e o corpo em português.
2. Fazer o merge com squash. Por ser `feat`, ele deve publicar a versão `0.2.0`, o primeiro teste real do release.
3. Atualizar a cópia principal e refazer o binário, juntos: `git pull && go build -o ~/.local/bin/orq ./cmd/orq`. O plugin instalado é lido dessa pasta, então o `git pull` sozinho deixaria um plugin novo com um binário antigo.
