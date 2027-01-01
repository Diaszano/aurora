# orq: time de especialistas para o Claude Code

Data: 2026-12-30. Estado: aguardando aprovação.

Marcações: **[pedido]** é decisão do usuário; **[proposta]** é escolha deste documento, aberta a correção.

## Intenção

**[pedido]** Transformar o `orq` em algo parecido com o [oh-my-opencode-slim](https://github.com/alvinunreal/oh-my-opencode-slim), só para o Claude Code: um orquestrador que planeja e delega a especialistas, cada um com o modelo adequado ao seu custo e à sua dificuldade. Junto disso, organizar o projeto, usar o [gocore](https://github.com/Diaszano/gocore) e copiar dele hooks de git, actions e ferramentas.

Hoje o `orq` tem um lançador em Go (`cmd/orq/main.go`), três agentes fixos (`executor`, `reviewer`, `assistant`), a skill `/orq` e um hook `SessionStart` em shell. Não tem CI, hooks de git, release nem configuração persistente.

## Metas

- Um time de quatro especialistas, com modelo e esforço configuráveis por papel.
- Presets nomeados, com configuração global e por projeto.
- Orquestrador impedido de editar o projeto pelas ferramentas de edição.
- Mesmo padrão de qualidade e release do gocore.

## Fora do escopo

Observer, Council, marketplace de agentes, janela flutuante, painéis de terminal, prompts ou agentes personalizados pela config, modelos que não sejam Claude, Windows, GoReleaser e Homebrew. A licença fica para o usuário decidir.

Seria um fracasso se: um `claude` comum mudasse de comportamento; o `orq` deixasse de repassar argumentos ao `claude`; ou `/orq off` deixasse a sessão bloqueada.

## Abordagens

1. **O binário monta o time. Escolhida [pedido].** O `orq` lê a config e abre o `claude` com `--agents <json>`. Aceita ID completo e esforço por agente. Em troca, a config só vale ao abrir pelo `orq`.
2. **Tudo no plugin.** Funciona em qualquer sessão, mas o esforço fica fixo nos arquivos e o modelo depende de o orquestrador lembrar de passá-lo.

Para o hook, **[pedido]** a lógica sai do shell e vai para `orq hook`, em Go, com `envx`. A alternativa, manter o shell e usar só `errorsx` e `slicesx`, traria a dependência sem ganho.

## Fatos verificados

Testados no Claude Code 2.1.352, em um diretório temporário:

- Em `PreToolUse`, a entrada traz `agent_id` dentro de um subagente e não traz na sessão principal. Sair com código 2 bloqueia a chamada e mostra o stderr ao modelo.
- `--agents` aplica `model` (inclusive ID completo) e `effort` a cada agente.
- Uma chave `orq:executor` em `--agents` substitui o agente do plugin com o mesmo nome, sem duplicar.
- `--agents` antes de um subcomando (`claude --agents ... plugin list`) não atrapalha.
- O parâmetro `model` da ferramenta Agent vence o modelo definido em `--agents`, e um esforço herdado (`haiku` em um agente com `high`) não causa erro.
- `UserPromptExpansion` recebe `command_name: "orq:orq"` e `command_args`, tanto para `/orq` quanto para `/orq:orq`.
- Com `unset ORQ_TEAM` gravado em `CLAUDE_ENV_FILE`, o Bash da sessão principal e o do subagente deixam de ver a variável; os hooks seguintes continuam vendo.

## O time

| Papel | Substitui | Função | `default` | `cheap` |
|---|---|---|---|---|
| orchestrator | — | planeja, delega, confere | opus | sonnet |
| explorer | parte do `assistant` | busca no código e na documentação, sem editar | haiku | haiku |
| oracle | `reviewer` | arquitetura, debug difícil e review, sem editar | opus, high | opus, medium |
| designer | — | UI e UX, com implementação | sonnet, medium | haiku |
| executor | resto do `assistant` | implementação, tarefas mecânicas e testes | sonnet, medium | haiku |

- `haiku` vai sem `effort` nos presets **[proposta]**.
- Explorer e oracle têm `disallowedTools: Edit, Write, NotebookEdit`. Eles mantêm Bash, então isso é proteção contra engano, não um isolamento.
- Os prompts são escritos para o `orq`, em inglês como os atuais. O oh-my-opencode-slim serve de inspiração, sem cópia de texto.
- Os arquivos `plugin/agents/*.md` são a única fonte: o plugin os usa direto, e o binário os embute (`go:embed`) e só troca `model` e `effort`. Os valores do frontmatter são os do preset `default`, e um teste garante a igualdade.

## Configuração

JSON, lido com a biblioteca padrão:

- Global: `$XDG_CONFIG_HOME/orq/config.json`, ou `~/.config/orq/config.json`.
- Projeto: `.orq/config.json` na raiz do repositório git, ou no diretório atual fora de um repositório.

```json
{
  "preset": "default",
  "presets": {
    "default": {
      "oracle": { "model": "claude-opus-5-5", "effort": "high" },
      "explorer": { "model": "haiku" }
    }
  }
}
```

Precedência, da maior para a menor: flags, projeto, global, embutido. A mescla é campo a campo. Um preset criado pelo usuário completa o que falta com o `default` embutido. Trocar só o `model` descarta o `effort` herdado, porque o esforço aceito depende do modelo.

- `model`: `fable`, `opus`, `sonnet`, `haiku` ou um ID que comece com `claude-`.
- `effort`: `low`, `medium`, `high`, `xhigh` ou `max`. O orquestrador não aceita `effort`: use `/effort` na sessão.
- Chave desconhecida, papel, preset, modelo ou esforço inválido é erro com o caminho do arquivo, e o `claude` não abre. Arquivo ausente não é erro.
- A config do projeto só escolhe modelos e esforço; não carrega prompts nem comandos, então clonar um repositório desconhecido não executa nada.

## Linha de comando

```bash
orq                                   # preset da config, ou default
orq --preset cheap
orq --oracle fable --executor claude-sonnet-5-5
orq fable haiku --resume <id>         # atalho atual: orquestrador e executor
orq doctor
orq --help
orq --version
```

- Continuam valendo o atalho posicional, `--orchestrator`, `--executor`, a forma `--flag=valor`, o corte em `--` e o repasse intacto do resto. `--reviewer` vira sinônimo de `--oracle`. Novas: `--preset`, `--explorer`, `--oracle`, `--designer`.
- `--executor` e as demais flags passam a aceitar ID completo; hoje isso é erro, e o teste muda.
- Só como primeiro argumento, `doctor`, `hook`, `--help`, `-h`, `--version` e `-v` são do `orq`. A ajuda explica que `claude doctor` e `claude --help` continuam disponíveis.
- O orquestrador escolhido por flag vai em `--model`; o que vem da config vai em `ANTHROPIC_MODEL`, para um `--model` do usuário vencer, como hoje.
- Se o usuário passar `--agents`, o `orq` para com um erro claro, em vez de descartar um dos dois times em silêncio.
- A versão vem de `plugin/.claude-plugin/plugin.json`, embutido.

## Ligar, trocar e desligar

O modo de cada sessão fica em `<os.UserCacheDir>/orq/sessions/<session_id>.json`. Esse arquivo é a única verdade para os hooks.

O binário define `ORQ_TEAM`, uma lista `papel=modelo` separada por vírgulas, só para dizer ao `SessionStart` que a sessão nasceu do `orq`. Ela substitui `ORQ_EXECUTOR` e `ORQ_REVIEWER`. O `orq hook` a lê com `envx`.

| Evento | O que `orq hook` faz |
|---|---|
| `SessionStart`: `startup`, `resume`, `clear` | com `ORQ_TEAM`, liga o modo, grava o estado e injeta as regras, substituindo uma escolha antiga; sem ela, não injeta nada e mantém o estado que existir |
| `SessionStart`: `compact` | se o estado está ligado, injeta de novo as regras com as trocas gravadas; se não, fica calado |
| `UserPromptExpansion` de `orq:orq` | valida os argumentos e grava ligado, com as trocas, ou desligado; com argumento inválido, não muda nada |
| `PreToolUse` de `Edit`, `Write`, `NotebookEdit` | bloqueia conforme a próxima seção |

- `/orq [executor] [oracle] | off` continua, e aceita só os quatro apelidos, porque o parâmetro `model` da ferramenta Agent não recebe ID completo.
- Aberto pelo `orq`, o orquestrador **não** passa `model` ao delegar: quem define é o agente.
- `/orq` só troca o que foi citado. `/orq haiku` muda o executor, e o oracle fica com o modelo do time; `/orq` sem argumentos liga o modo com o time original, sem trocas. Cada chamada substitui a anterior por inteiro. O estado guarda só as trocas, e o orquestrador passa `model` só para elas.
- O time original é o montado pelo `orq` ou, em um `claude` comum, o dos agentes do plugin, com os valores do `default`.
- Para um `claude` aberto de dentro da sessão não herdar o modo nem o bloqueio, o `SessionStart` grava `unset ORQ_TEAM` em `$CLAUDE_ENV_FILE`.
- `session_id` é validado (`[A-Za-z0-9-]+`) antes de virar nome de arquivo. Estados com mais de 30 dias são apagados no `SessionStart`.
- Os hooks do plugin saem com código 0, calados, quando o `orq` não está no `PATH`.

## Bloqueio de edição

`PreToolUse` bloqueia quando as três condições valem: o modo está ligado, a entrada não tem `agent_id` e o arquivo está dentro do projeto (a raiz do repositório git que contém `CLAUDE_PROJECT_DIR`, ou esse diretório fora do git, com links simbólicos resolvidos). A mensagem manda delegar ao executor ou ao designer.

- Ficam livres `.orq/`, arquivos Markdown em `docs/` **[proposta]** e tudo fora do projeto, como scratchpad e memória. `.orq/` e `docs/` valem a partir da raiz git do arquivo, não da sessão: um plano em `.worktrees/x/docs/` passa mesmo com a sessão na cópia principal. Escrever designs e planos é trabalho do orquestrador; README e demais arquivos são delegados.
- Erro interno do hook (estado ilegível, JSON inesperado) libera a edição e avisa no stderr: um defeito do `orq` não pode travar a sessão.
- Limite conhecido: Bash e ferramentas MCP de edição ainda conseguem alterar arquivos. O README diz isso.

## Regras do orquestrador

`plugin/skills/orq/SKILL.md` continua como fonte única, usada por `/orq` e pelo hook. Muda para:

- escolher o papel pela tarefa: buscar é explorer; decidir, investigar ou revisar é oracle; interface é designer; o resto é executor;
- rodar em paralelo as frentes independentes, com arquivos distintos por agente que edita;
- tratar o relatório de um agente como alegação e conferir o diff e a saída dos testes;
- manter as regras atuais: review depois de implementar, no máximo 2 rodadas de correção, delegação com objetivo, arquivos, restrições e critério de pronto, e confirmação do usuário antes de ações destrutivas;
- quando outra skill pedir implementador ou revisor, usar executor ou oracle.

## Deepwork

Skill `/orq:deepwork <tarefa>`, chamada só pelo usuário, para trabalho grande e arriscado:

1. Esboço de ponta a ponta, depois estrutura, depois detalhe. Segurança e correção de dados não são adiadas.
2. Cada fase é dividida em até quatro frentes com arquivos distintos.
3. No fim da fase: testes completos uma vez, review do oracle (até duas novas rodadas) e replanejamento. Commits seguem as regras do usuário; a skill não os autoriza.
4. O progresso fica em `.orq/deepwork/<slug>.md`, com até 40 linhas, para retomar após compactação. A skill inclui `.orq/deepwork/` em `info/exclude` do git, pelo Bash, sem tocar no `.gitignore`.

Se o modo estiver desligado, ela pede para rodar `/orq` antes.

## Doctor

`orq doctor` só lê e imprime uma linha por checagem: `claude` no `PATH` e versão mínima 2.1.352 (a testada); plugin instalado e ativo; versão do plugin igual à do binário; config válida; e o time resultante, com a origem de cada valor. Sai com código 1 se algo falhar.

## Organização

```text
.claude-plugin/marketplace.json   # source: ./plugin
plugin/
  .claude-plugin/plugin.json
  agents/  hooks/hooks.json  skills/orq/  skills/deepwork/
embed.go                          # embute plugin/agents, a skill orq e o plugin.json
cmd/orq/main.go                   # só chama internal
internal/launch/                  # argumentos, ambiente e exec
internal/team/                    # papéis, presets, config e validação
internal/hook/                    # eventos e estado da sessão
internal/doctor/
```

Com `plugin/` separado, a instalação deixa de copiar o código Go. Todo o código fica em inglês (identificadores, comentários, mensagens, `--help`, testes, presets e opções), assim como os prompts e o `README.md`. A documentação secundária fica em português do Brasil: `README.pt-BR.md` e `docs/superpowers/`.

Do gocore: `envx` para o ambiente do hook. Os demais pacotes entram só onde encurtarem o código.

## Ferramentas

Copiar do gocore e adaptar: `mise.toml`, `hk.pkl`, `commitlint.config.mjs`, `vxc.yml`, `_typos.toml`, `.editorconfig`, `.gitignore`, `scripts/coverage.sh` (mínimo de 80%), `scripts/test-git-rules.sh`, `.releaserc.json`, dependabot e os workflows `ci`, `release`, `auto-merge`, `mise-tools` e `security`. Diferenças:

- `security` só com gitleaks: CodeQL e dependency review pedem licença paga em repositório privado.
- `claude plugin validate` fica em uma task própria do mise, fora da task `ci`, para o CI não depender do Claude Code.
- typos ignora só a documentação em português (`README.pt-BR.md` e `docs/`) e o `CHANGELOG.md`.
- O release grava a versão em `plugin/.claude-plugin/plugin.json`; o badge de cobertura não entra.
- **[proposta]** Criar a tag `v0.1.0` no commit atual da `main`, para os próximos releases seguirem em `0.x`. Sem ela, o primeiro sairia como `1.0.0`.

A cobertura atual é de 77,1%, então o primeiro PR acrescenta os testes que faltam para o mínimo de 80%.

Passos no GitHub, nesta ordem e com confirmação do usuário em cada um:

1. O usuário instala o app de release e cria a variável `RELEASE_APP_ID` e o secret `RELEASE_APP_PRIVATE_KEY`; para o Dependabot, os dois entram como secrets próprios. Sem isso o release falha.
2. Criar e enviar a tag `v0.1.0`, antes do ruleset que restringe tags ao app.
3. Depois do merge do primeiro PR, rodar `scripts/github-standard.sh Diaszano/orq` do repositório `workflows`. Ele liga o auto-merge e cria os rulesets, exigindo `pr-checks` e `quality`. O `callia`, também privado, já usa essa configuração.

## Testes

- Testes de tabela para argumentos, mescla de config e validação, partindo dos casos atuais.
- Hooks testados com o JSON real capturado, inclusive: subagente edita, orquestrador é barrado, `/orq off` libera, arquivo fora do projeto passa, estado corrompido libera, `session_id` malicioso é recusado.
- `orq` testado com um `claude` falso no `PATH`, que registra argumentos e ambiente. Nada disso gasta tokens.
- Antes de cada PR que mexe em hooks ou agentes, um teste manual com o Claude real.

## Entrega

Cinco PRs planejados, com `gh-stack`, cada um utilizável sozinho:

1. `chore/project-tooling`: ferramentas e workflows. O `source` do marketplace e os caminhos ainda são os atuais.
2. `feat/go-session-hook`: `plugin/`, `internal/`, `orq hook` com `envx`, `--help` e `--version`, sem mudar o time. É `feat` para publicar uma versão, sem a qual o plugin instalado não atualizaria.
3. `feat/specialist-team`: papéis, config, presets, `--agents` e novas regras.
4. `feat/edit-guard`: estado da sessão, `/orq off` e bloqueio de edição.
5. `feat/deepwork-doctor`: deepwork e doctor.

Entre o 3 e o 4 entrou `refactor/english-codebase`, pedido pelo usuário em 2027-01-01: código e `README.md` em inglês, sem nomes antigos como sinônimos (`padrao` → `default`, `barato` → `cheap`, `--orquestrador` → `--orchestrator`).

A partir do PR 2, plugin e binário precisam ser atualizados juntos: um plugin novo com um binário antigo faria `orq hook` abrir o `claude`. Para isso não virar recursão, o comando em `hooks.json` primeiro checa, no shell, se `ORQ_HOOK` já existe e, se existir, para; só então roda `ORQ_HOOK=1 orq hook`. O `timeout` continua em 5 segundos, e o README traz os dois comandos de atualização juntos.

## Livre para quem constrói

Nomes de tipos e funções, texto exato das mensagens e dos prompts, formato interno do arquivo de estado e divisão dos testes.
