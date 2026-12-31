# Ferramentas do projeto: plano de implementação (PR 1 de 5)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** dar ao `orq` o mesmo padrão de qualidade, hooks de git, CI e release do gocore, sem mudar o comportamento do comando nem do plugin.

**Architecture:** os arquivos de ferramentas são copiados do gocore, com as diferenças listadas aqui. `mise run ci` é a única definição de "tudo certo", usada localmente e no GitHub. O código Go só muda no que o lint e o mínimo de cobertura exigem.

**Tech Stack:** Go 1.27, mise, hk, vxc, commitlint, typos, gitleaks, GitHub Actions, semantic-release.

**Spec:** `docs/superpowers/specs/2026-12-30-orq-team-design.md`, seção "Ferramentas" e item 1 de "Entrega".

**Escopo:** só o PR 1. Os PRs 2 a 5 ganham um plano próprio cada, escrito quando o anterior estiver pronto, porque dependem das interfaces que ele deixar.

## Global Constraints

- Origem das cópias: `/Users/lucas.santos/Documents/Github/Diaszano/gocore` (abaixo, `$GOCORE`), somente leitura.
- Branch `chore/project-tooling`, base da pilha do `gh-stack`, em `.worktrees/chore-project-tooling`, criada com `wt`. Nada é editado na cópia principal.
- Commits em inglês, Conventional Commits, sem card do Jira e sem atribuição de IA.
- Cobertura mínima: 80%.
- `source` do marketplace continua `./`, e `.claude-plugin/`, `agents/`, `hooks/` e `skills/` não mudam de lugar.
- Mensagens ao usuário, README e comentários em português.
- `security` só com gitleaks.
- `claude plugin validate` fica fora da task `ci`.
- Sem GoReleaser, Homebrew, badge de cobertura ou licença.
- Push, abertura de PR, tag, secrets e rulesets só com confirmação do usuário.

## Review Focus

1. `claude` termina com erro: o código de saída dele chega intacto a quem chamou o `orq` (`TestRunExecsClaude`, tarefa 1).
2. Argumento com espaço, como um prompt: chega ao `claude` como um só (`TestRunExecsClaude`, tarefa 1).
3. `claude` ausente do `PATH`: mensagem clara, sem panic (`TestRunErrors`, tarefa 1).
4. Release grava a versão, mas o padrão do `sed` não casa: o release tem de falhar, em vez de publicar uma versão antiga no `plugin.json` (tarefa 2, passo 4).
5. Texto em português não barra um commit, mas um identificador Go com erro de digitação barra (tarefa 1, passo 7).

---

### Task 1: Ferramentas locais e código dentro do padrão

**Files:**
- Create, cópia idêntica do gocore: `.editorconfig`, `hk.pkl`, `vxc.yml`, `commitlint.config.mjs`, `scripts/test-git-rules.sh`
- Create, adaptados: `mise.toml`, `_typos.toml`, `scripts/coverage.sh`
- Modify: `.gitignore`, `cmd/orq/main.go`, `cmd/orq/main_test.go`, `README.md`, `hooks/session-start.sh` (só o modo do arquivo)
- Add: `docs/superpowers/` (este plano e o design, hoje sem commit)

**Interfaces:**
- Consumes: nada.
- Produces: `func run(cliArgs []string) error` em `cmd/orq/main.go`; tasks do mise `fmt`, `fmt-check`, `lint`, `test`, `coverage`, `hooks`, `hygiene`, `vuln`, `ci` e `plugin-validate`.

- [ ] **Step 1: Criar a branch e levar os documentos**

```bash
WORKTRUNK_WORKTREE_PATH='{{ repo_path }}/.worktrees/{{ branch | sanitize }}' wt switch --create chore/project-tooling
```

Copiar `docs/superpowers/` da cópia principal para a worktree, entrar nela, rodar `gh stack init chore/project-tooling` e fazer o commit:

```bash
git add docs && git commit -m "docs: add specialist team design and tooling plan"
```

- [ ] **Step 2: Escrever os testes que faltam em `cmd/orq/main_test.go`**

Acrescentar `errors` aos imports.

```go
func TestRunErrors(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := run([]string{"--executor", "gpt"}); err == nil ||
		!strings.Contains(err.Error(), "modelo inválido") {
		t.Errorf("modelo inválido: err = %v", err)
	}
	if err := run(nil); err == nil || !strings.Contains(err.Error(), "não encontrei o comando claude") {
		t.Errorf("sem claude no PATH: err = %v", err)
	}
}

func TestRunExecsClaude(t *testing.T) {
	if os.Getenv("ORQ_TEST_EXEC") == "1" {
		t.Fatal(run([]string{"fable", "haiku", "-p", "faz isso"}))
	}
	dir := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$ORQ_EXECUTOR\" \"$ORQ_REVIEWER\" \"$@\"\nexit 7\n"
	if err := os.WriteFile(dir+"/claude", []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestRunExecsClaude$")
	cmd.Env = mergeEnv(os.Environ(), []string{"ORQ_TEST_EXEC=1", "PATH=" + dir})
	out, err := cmd.Output()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("o código de saída do claude deveria passar intacto: %v", err)
	}
	if want := "haiku\nopus\n--model\nfable\n-p\nfaz isso\n"; string(out) != want {
		t.Errorf("saída = %q, esperado %q", out, want)
	}
}
```

- [ ] **Step 3: Ver os testes falharem**

Run: `go test ./cmd/orq`
Expected: não compila, com `too many arguments in call to run`.

- [ ] **Step 4: Ajustar `cmd/orq/main.go`, sem mudar comportamento**

- `run()` vira `run(cliArgs []string) error`, e `main` chama `run(os.Args[1:])`.
- `command()` passa a devolver `([]string, []string)`, sem retornos nomeados: argumentos primeiro, ambiente depois.
- O `vxc` proíbe comentários dentro de funções e em nomes não exportados. Remover todos e deixar o do pacote em uma linha: `// Comando orq abre o Claude Code em modo orquestrador: orq [modelos] [argumentos do claude].`
- Dois comentários explicam decisões que o código não mostra. Levar o conteúdo para o item 1 de "Como funciona" no `README.md`: sem orquestrador escolhido, o modelo vai em `ANTHROPIC_MODEL`, para subcomandos e um `--model` do usuário funcionarem; e o `orq` é substituído pelo `claude` (exec), que fica com o terminal, os sinais e o código de saída.

Run: `go test ./cmd/orq`
Expected: PASS.

- [ ] **Step 5: Copiar e adaptar as ferramentas**

- Copiar os cinco arquivos idênticos, preservando o modo executável do script.
- `scripts/coverage.sh`: cópia sem `--badge` (o bloco `if` final e a menção a ele no cabeçalho).
- `mise.toml`: cópia. Em `tasks.lint`, a linha do shellcheck vira `shellcheck scripts/*.sh hooks/*.sh`. Acrescentar a task abaixo, fora de `ci`:

```toml
[tasks.plugin-validate]
description = "Validate the plugin manifest (needs Claude Code)"
run = "claude plugin validate ."
```

- `.gitignore`: o conteúdo do gocore mais `/orq`. `.worktrees/` já está nele.
- `chmod +x hooks/session-start.sh`, porque o hk exige que script com shebang seja executável.
- `_typos.toml`:

```toml
# CHANGELOG.md is generated by semantic-release: commit hashes read as typos.
# The others are written in Portuguese, which typos does not know.
[files]
extend-exclude = ["CHANGELOG.md", "README.md", "docs/", ".claude-plugin/"]

# Messages, comments and test names are in Portuguese; identifiers are still checked.
[type.go]
extend-ignore-re = ['"[^"\n]*"', '`[^`]*`', '//.*']

[type.sh]
extend-ignore-re = ['(?m)^\s*#.*$']
```

- [ ] **Step 6: Atualizar "Desenvolvimento" no `README.md`**

Trocar o bloco de comandos por este, mantendo o parágrafo sobre publicar uma mudança no plugin:

```bash
mise install                 # ferramentas do mise.toml
mise run hooks               # instala os hooks de git, uma vez por clone
mise run ci                  # tudo o que o CI roda; não gasta tokens
mise run plugin-validate     # precisa do Claude Code
```

- [ ] **Step 7: Verificar**

Na primeira vez, `mise trust` na worktree. Fazer `git add -A` antes, porque o hk só vê arquivos rastreados.

Run: `mise run fmt && git add -A && mise run ci && mise run plugin-validate`
Expected: saída 0; cobertura total por volta de 89%; o validate termina com `Validation passed with warnings` (faltam licença, ícone e descrição, fora do escopo).

Conferir também o typos: criar `cmd/orq/typo.go` com `package main` e `var recieve = 1`, rodar `typos` e esperar erro em `recieve`. Apagar o arquivo.

- [ ] **Step 8: Commit**

```bash
git add -A && git commit -m "chore: add project tooling and git hooks"
```

Não rodar `mise run hooks` sem o usuário pedir: os hooks valem para todas as worktrees do clone, inclusive para a `main`, que ainda não tem `hk.pkl`.

### Task 2: Workflows e release

**Files:**
- Create, cópia idêntica do gocore: `.github/dependabot.yml`, `.github/workflows/auto-merge.yml`, `.github/workflows/mise-tools.yml`, `.github/workflows/release.yml`
- Create, adaptados: `.github/workflows/ci.yml`, `.github/workflows/security.yml`, `.releaserc.json`
- Modify: `README.md`

**Interfaces:**
- Consumes: task `ci` do mise, da tarefa 1.
- Produces: checks `pr-checks` e `quality`, exigidos pelo ruleset; versão gravada em `.claude-plugin/plugin.json` (o PR 2 muda o caminho para `plugin/.claude-plugin/plugin.json`).

- [ ] **Step 1: Copiar os quatro arquivos idênticos**

- [ ] **Step 2: Adaptar `ci.yml` e `security.yml`**

- `ci.yml`: só `cache-key-files` muda, para `go.*`, porque ainda não existe `go.sum`.
- `security.yml`: manter os gatilhos e trocar o job, sem `security-events`:

```yaml
jobs:
  security:
    permissions:
      contents: read
      pull-requests: read
    uses: Diaszano/workflows/.github/workflows/security.yml@v2
    with:
      runs-on: "ubuntu-latest"
      # CodeQL and Dependency Review need a paid license in private repositories.
      codeql-languages: ''
      dependency-review: false
      # Gitleaks runs without generic exclusions; any false positive must be reviewed individually.
      gitleaks: true
```

- [ ] **Step 3: Adaptar `.releaserc.json`**

Partir do arquivo do gocore, com um só `@semantic-release/exec` e estes valores:

```json
{ "prepareCmd": "sed -i.bak -E 's/(\"version\": )\"[^\"]*\"/\\1\"${nextRelease.version}\"/' .claude-plugin/plugin.json && rm .claude-plugin/plugin.json.bak && grep -qF '\"version\": \"${nextRelease.version}\"' .claude-plugin/plugin.json" }
```

`assets`: `["CHANGELOG.md", ".claude-plugin/plugin.json"]`.

- [ ] **Step 4: Testar o `prepareCmd` em uma cópia**

Em um diretório temporário com uma cópia de `.claude-plugin/`, extrair o comando com `jq`, trocar `${nextRelease.version}` por `0.2.0` e rodar.
Expected: saída 0, e `diff` com o original mostra só a linha `version`.
Repetir com um `plugin.json` sem a chave `version`.
Expected: saída diferente de 0.

- [ ] **Step 5: Corrigir o README**

O release passa a gravar a versão, então o último parágrafo de "Desenvolvimento" deixa de mandar aumentar `version` à mão: depois de um release, rode `claude plugin marketplace update orq && claude plugin update orq@orq` e refaça o `go build` a partir da tag nova.

- [ ] **Step 6: Verificar e fazer o commit**

Run: `git add -A && mise run ci`
Expected: saída 0, com `actionlint` lendo os cinco workflows.

```bash
git commit -m "ci: add workflows, dependabot and semantic-release"
```

## Depois das tarefas

Cada item pede confirmação do usuário:

1. Enviar a branch e abrir o PR em rascunho: `gh stack submit --auto` e depois `gh pr edit`, com o título `chore: add project tooling and workflows` e o corpo em português.
2. O usuário instala o app de release e cria a variável `RELEASE_APP_ID` e o secret `RELEASE_APP_PRIVATE_KEY`; os dois também como secrets do Dependabot. Sem isso, `auto-merge` e `release` falham na `main` depois do merge.
3. Criar e enviar a tag `v0.1.0` no commit `7b16155`, antes do merge e do ruleset.
4. Depois do merge, rodar `scripts/github-standard.sh Diaszano/orq` do repositório `workflows`.

O PR é `chore`, então o merge não gera versão nova: sai só uma pré-release `v0.1.1-pre.N`.
