# Renomeação para aurora: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** o projeto, o binário, o plugin e tudo que o usuário digita passam de `orq` para `aurora`, sem mudar comportamento.

**Architecture:** substituição mecânica por um comando revisável, com `git mv` das duas pastas que levam o nome. Depois, uma seção de migração nos READMEs.

**Tech Stack:** Go 1.27, `gocore/envx` v1.1.0, plugin do Claude Code.

**Spec:** `docs/superpowers/specs/2027-01-01-aurora-design.md`, seção "PR 1: renomeação".

## Global Constraints

- Branch `refactor/rename-to-aurora`, em `.worktrees/refactor-rename-to-aurora`. Nada é editado na cópia principal.
- Nenhum comportamento muda, nenhum teste é apagado e nenhuma dependência entra.
- Sem compatibilidade com os nomes antigos: nem apelido de comando, nem leitura de config ou variável antiga.
- `docs/` e `CHANGELOG.md` não mudam na substituição: são histórico.
- Código e `README.md` em inglês; `README.pt-BR.md` e `docs/` em português. Os dois READMEs mudam juntos.
- `mise run ci` e `mise run plugin-validate` passam em cada commit; cobertura mínima de 80%.
- Nenhum teste automático abre o `claude` real nem toca no cache ou na config reais do usuário.
- Commits em inglês, Conventional Commits, sem `!` nem rodapé `BREAKING CHANGE`: publicariam a `1.0.0`. Sem card e sem atribuição de IA.
- Push, PR, renomeação do repositório, merge e mudanças na máquina do usuário só com confirmação dele.

## Review Focus

- **Palavras que contêm "orq":** `orquestrador` e `porque`, no `README.pt-BR.md`, continuam iguais (Task 1, passo 4).
- **Nome antigo esquecido:** uma variável ou um caminho não trocado deixa o modo desligado sem erro. A busca do passo 4 não pode achar nada.
- **Plugin e binário com nomes diferentes:** o hook chama `aurora`, lê `AURORA_TEAM` e compara com `aurora:aurora`. Cobertos pelos testes de `cmd/aurora` e `internal/hook`, já existentes.
- **Config antiga ignorada em silêncio:** quem não move `~/.config/orq` volta ao time padrão. A migração no README diz isso (Task 2).
- **Plugins `orq` e `aurora` ativos ao mesmo tempo:** cada um só reage à sua variável. Conferido na Task 3.

### Task 1: trocar o nome no código e no plugin

**Files:**
- Move: `cmd/orq/` → `cmd/aurora/`; `plugin/skills/orq/` → `plugin/skills/aurora/`
- Modify: todo arquivo versionado que contém o nome, fora de `docs/` e `CHANGELOG.md`

**Interfaces:**
- Produces: módulo `github.com/Diaszano/aurora`; pacote raiz `aurora` (`aurora.Skill`, `aurora.Agents`, `aurora.Version()`); binário `aurora`; agentes `aurora:<papel>`; comando `aurora:aurora`; variáveis `AURORA_TEAM` e `AURORA_HOOK`; pastas `.aurora/`, `~/.config/aurora/` e `<cache>/aurora/sessions/`.

- [ ] **Step 1: mover as pastas**

```bash
git mv cmd/orq cmd/aurora
git mv plugin/skills/orq plugin/skills/aurora
```

- [ ] **Step 2: trocar primeiro só nos testes e ver a falha**

```bash
git ls-files -z '*_test.go' | xargs -0 perl -pi -e 's/ORQ/AURORA/g; s/(?<![A-Za-z])orq(?![a-z])/aurora/g'
go vet ./...
```

Esperado: falha, porque o módulo `github.com/Diaszano/aurora` ainda não existe.

- [ ] **Step 3: trocar no resto**

```bash
git ls-files -z -- ':!docs' ':!CHANGELOG.md' | xargs -0 perl -pi -e 's/ORQ/AURORA/g; s/(?<![A-Za-z])orq(?![a-z])/aurora/g'
go mod tidy
```

- [ ] **Step 4: conferir que nada sobrou e que nada foi trocado a mais**

```bash
git grep -nP '(?i)(?<![a-z])orq(?!uestr)' -- ':!docs' ':!CHANGELOG.md'   # esperado: nenhuma linha
git grep -c porque -- README.pt-BR.md                                     # esperado: 2
git grep -c orquestrador -- README.pt-BR.md                               # esperado: igual a git show HEAD:README.pt-BR.md | grep -c orquestrador
git diff --stat HEAD -- go.sum docs CHANGELOG.md                          # esperado: vazio
```

Ler o diff inteiro. Ele só pode ter o nome trocado; qualquer outra mudança, como formatação, é explicada no relatório.

- [ ] **Step 5: rodar tudo**

Run: `mise run ci && mise run plugin-validate`
Expected: saída 0. O número de testes é o mesmo de antes: 141.

```bash
go build -o "$(mktemp -d)/aurora" ./cmd/aurora
go run ./cmd/aurora --version   # esperado: aurora 0.5.0
```

- [ ] **Step 6: commit**

```bash
git add -A
git commit -m "feat: rename the project to aurora"
```

Corpo: diz que comandos, plugin, variáveis e pastas mudaram de nome, que não há compatibilidade e que o README traz a migração. Sem a expressão `BREAKING CHANGE`.

### Task 2: migração nos READMEs

**Files:**
- Modify: `README.md`, `README.pt-BR.md`, logo depois de "Installation" / "Instalação"

- [ ] **Step 1: escrever a seção** "Coming from orq" / "Vindo do orq", com o mesmo conteúdo nas duas línguas:

1. O projeto se chamava `orq` até a 0.5.0. Nenhum nome antigo funciona.
2. Os comandos, nesta ordem:

```bash
claude plugin uninstall orq@orq
claude plugin marketplace remove orq
mv ~/.config/orq ~/.config/aurora
rm ~/.local/bin/orq
```

3. Depois, seguir a instalação acima.
4. Em cada projeto com config, renomear `.orq/` para `.aurora/`.
5. Sem mover a config, o `aurora` abre com o time `default`, sem avisar.
6. Abrir uma sessão nova: as que já estavam abertas continuam com o plugin antigo.

- [ ] **Step 2: conferir os comandos** com `claude plugin uninstall --help` e `claude plugin marketplace remove --help`. Só a ajuda; nada é executado.

- [ ] **Step 3: rodar** `mise run ci`. Esperado: saída 0.

- [ ] **Step 4: commit**

```bash
git add README.md README.pt-BR.md
git commit -m "docs: explain how to migrate from orq"
```

### Task 3: teste com o Claude real

Feito por quem coordena, com o roteiro do PR anterior adaptado ao nome novo, em pasta temporária, com binário e plugin desta branch e config isolada. O plugin `orq` instalado fica **ativo**, para conferir a convivência.

- [ ] **Step 1:** com `aurora`, a sessão principal tenta criar `a.txt`. Esperado: barrado, e a mensagem cita `aurora:executor`.
- [ ] **Step 2:** ela cria `docs/plan.md`, e o `aurora:executor` cria `b.txt`. Esperado: os dois existem.
- [ ] **Step 3:** `/aurora haiku`. Esperado: estado `{"on":true,"args":"haiku"}` em `<cache>/aurora/sessions/`, e nada novo em `<cache>/orq/sessions/`.
- [ ] **Step 4:** `/aurora off` e nova tentativa de `a.txt`. Esperado: criado.
- [ ] **Step 5:** apagar só os estados criados pelo teste.
- [ ] **Step 6:** revisão da branch inteira pelo oracle e relato ao usuário, antes de pedir o push.

## Depois do plano, cada item com confirmação própria

1. Push e PR em rascunho, com o título `feat: rename the project to aurora`.
2. Com os checks verdes, renomear o repositório no GitHub para `aurora` e atualizar o `origin` local.
3. Conferir se o runner próprio, os segredos e o app da release seguem valendo no nome novo. Rodar os checks de novo.
4. Squash merge e release da 0.6.0.
5. Na máquina do usuário: a migração do README, com a config copiada antes.
6. Renomear a pasta local e copiar a memória do Claude para o caminho novo. Isso encerra a sessão aberta nela.
