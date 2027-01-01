# aurora

[![CI](https://github.com/Diaszano/aurora/actions/workflows/ci.yml/badge.svg)](https://github.com/Diaszano/aurora/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Diaszano/aurora)](https://github.com/Diaszano/aurora/releases)
[![License: MITNC-1.1](https://img.shields.io/badge/license-MITNC--1.1-blue)](LICENSE)

[English](README.md)

Modo orquestrador para o Claude Code: um modelo planeja e delega a um time de especialistas.

```bash
aurora                                                 # time do preset default, ou o da config
aurora --preset cheap                                  # outro preset embutido
aurora --oracle fable --executor claude-sonnet-5-5     # escolhe cada papel (todos opcionais)
aurora fable haiku --resume <id>                       # atalho: orquestrador e executor
aurora --executor haiku -c                             # o resto vai intacto para o claude
aurora --help                                          # mostra a ajuda
aurora --version                                       # mostra a versão
aurora template [pro|max|ultra]                        # imprime um template de config (JSONC)
```

Modelos: `fable`, `opus`, `sonnet` e `haiku`. As opções da CLI, os atalhos e os arquivos de config também aceitam o ID completo, como `claude-opus-5-6`.

Dentro de uma sessão:

```
/aurora haiku sonnet   liga o modo ou troca executor e oracle
/aurora off            desliga
```

O `/aurora` aceita apenas os quatro aliases curtos (`fable`, `opus`, `sonnet`, `haiku`) ou `off`; IDs completos `claude-*` são aceitos apenas nas opções da CLI, atalhos e arquivos de config. O orquestrador em uso é o modelo da sessão; para trocá-lo no meio, use `/model`.

## O time

| Papel | Função | `default` | `cheap` |
|---|---|---|---|
| orchestrator | planeja, delega, confere | opus | sonnet |
| explorer | busca no código e na documentação, sem editar | haiku | haiku |
| oracle | arquitetura, debug difícil e review, sem editar | opus, high | opus, medium |
| designer | UI e UX, com implementação | sonnet, medium | haiku |
| executor | implementação, tarefas mecânicas e testes | sonnet, medium | haiku |

Explorer e oracle não podem editar arquivos (`Edit`, `Write` e `NotebookEdit` ficam bloqueados para eles). Eles mantêm o Bash, então isso protege contra engano, não é um isolamento.

## Configuração

JSON ou JSONC (aceita comentários `//`, `/* ... */` e vírgulas finais), lido com a biblioteca padrão:

- Global: `$XDG_CONFIG_HOME/aurora/config.jsonc` (ou `.json`), ou `~/.config/aurora/config.jsonc` (ou `.json`).
- Projeto: `.aurora/config.jsonc` (ou `.json`) na raiz do repositório git, ou no diretório atual fora de um repositório.
- Se `config.json` e `config.jsonc` existirem juntos na mesma pasta, o `aurora` para com erro mostrando os dois caminhos.

```jsonc
{
  "$schema": "https://raw.githubusercontent.com/Diaszano/aurora/main/config.schema.json",
  // Preset usado quando nenhuma flag --preset é passada.
  "preset": "default",
  "presets": {
    "default": {
      "oracle": { "model": "claude-opus-5-5", "effort": "high" },
      "explorer": { "model": "haiku" },
    },
  },
}
```

Precedência, da maior para a menor: opções, projeto, global, embutido. A mescla é campo a campo. Um preset criado pelo usuário completa o que falta com o `default` embutido. Trocar só o `model` descarta o `effort` herdado, porque o esforço aceito depende do modelo.

- `$schema`: URI opcional (ou caminho local do clone, offline) para `config.schema.json`, dando autocomplete, documentação e validação no editor. Ignorado pelo `aurora` em execução.
- `model`: `fable`, `opus`, `sonnet`, `haiku` ou um ID que comece com `claude-`.
- `effort`: `low`, `medium`, `high`, `xhigh`, `max` ou `none` (limpa o esforço herdado mantendo o mesmo modelo). O orquestrador não aceita `effort`: use `/effort` na sessão.
- Chave desconhecida, papel, preset, modelo ou esforço inválido é erro com o caminho do arquivo, e o `claude` não abre. Arquivo ausente não é erro.
- A config do projeto só escolhe modelos e esforço; não carrega prompts nem comandos, então clonar um repositório desconhecido não executa nada.

### Templates por plano

Rode `aurora template` para listar os templates JSONC prontos para os planos pagos da Anthropic (limites e modelos de dezembro de 2026), ou grave um direto no seu arquivo de config:

```bash
aurora template pro > ~/.config/aurora/config.jsonc
aurora template max > ~/.config/aurora/config.jsonc
aurora template ultra > ~/.config/aurora/config.jsonc
```

| Plano | Preço e limites | Modelos incluídos | Presets do template |
|---|---|---|---|
| `pro` | $20/mês; 1x limite de 5h e semanal | `opus`, `sonnet`, `haiku` (sem `fable`) | `pro`, `pro-saver`, `pro-deep` |
| `max` | $100/mês; 5x Pro em 5h e semanal; `fable` até 50% semanal | `fable`, `opus`, `sonnet`, `haiku` | `max`, `max-fable`, `max-saver` |
| `ultra` | $200/mês; 10x Pro semanal, sem limite de 5h; `fable` até 50% semanal | `fable`, `opus`, `sonnet`, `haiku` | `ultra`, `ultra-fable`, `ultra-fast` |

Os arquivos originais ficam em `templates/pro.jsonc`, `templates/max.jsonc` e `templates/ultra.jsonc` e são embutidos no binário.

## Instalação

Suportado em **macOS e Linux**. Tanto o binário `aurora` (no `PATH`) quanto o plugin do Claude Code são obrigatórios, na mesma versão.

### 1. Binário

Escolha um método:

- **Homebrew**:

  ```bash
  brew install --cask diaszano/tap/aurora
  ```

- **mise**:

  ```bash
  mise use -g github:Diaszano/aurora
  ```

- **A partir do código-fonte**:

  ```bash
  git clone https://github.com/Diaszano/aurora.git
  cd aurora
  go build -o ~/.local/bin/aurora ./cmd/aurora
  ```

### 2. Plugin do Claude Code

Pelo GitHub:

```bash
claude plugin marketplace add Diaszano/aurora
claude plugin install aurora@aurora
```

Ao desenvolver a partir de um clone local, passe `"$PWD"`: `claude plugin marketplace add "$PWD"`.

O plugin leva a skill, os agentes e o hook. O comando `aurora` do terminal é o binário Go do passo 1, porque plugins não criam comandos no shell. Sem o `aurora` no `PATH`, o modo não liga.

### Atualização

Atualize o binário e o plugin juntos e abra uma sessão nova:

- Binário: `brew upgrade --cask aurora`, `mise upgrade github:Diaszano/aurora` ou `git pull && go build -o ~/.local/bin/aurora ./cmd/aurora`.
- Plugin: `claude plugin marketplace update aurora && claude plugin update aurora@aurora` (quando instalado a partir de um clone local, `git pull` já atualiza os arquivos do plugin).

Vindo do `orq` (≤ 0.5.0)? Veja [docs/migration-from-orq.md](docs/migration-from-orq.md).

## Como funciona

1. O comando `aurora` (`cmd/aurora`) lê as opções e a config, monta o time e abre o `claude` com `--agents` (um agente por papel, com o modelo e o esforço do time) e com `AURORA_TEAM` no ambiente, uma lista `papel=modelo`. Os outros argumentos vão intactos. O modelo do orquestrador vai em `--model` quando veio de uma opção ou do atalho, e em `ANTHROPIC_MODEL` quando veio de um preset ou da config, para que um `--model` do usuário continue vencendo. Um `ANTHROPIC_MODEL` já exportado no shell perde para o do preset. O `aurora` é substituído pelo `claude` (exec), que fica com o terminal, os sinais e o código de saída.
2. O hook chama `aurora hook`, que lê o estado da sessão e injeta as regras do `SKILL.md` embutido no binário. Um `claude` comum, sem `/aurora` nem `AURORA_TEAM`, não recebe regras nem bloqueio. O estado de cada sessão é um arquivo em `<diretório de cache do usuário>/aurora/sessions/<id da sessão>.json`: `~/Library/Caches` no macOS, `$XDG_CACHE_HOME` ou `~/.cache` no Linux. Arquivos com mais de 30 dias são apagados quando uma sessão começa. Depois de editar o `SKILL.md`, refaça o `go build`.
   - `SessionStart`: com `AURORA_TEAM`, liga o modo, também ao retomar uma sessão que tinha `/aurora off`. Esconde `AURORA_TEAM` do Bash da sessão, para que um `claude` aberto de dentro não herde o modo, e remove `ANTHROPIC_MODEL` (e `AURORA_UNSET_MODEL`) quando o `aurora` injetou o modelo por preset ou config (`AURORA_UNSET_MODEL=1`). Em um `claude` comum, `/clear` apaga o estado salvo. Depois da compactação, injeta as regras de novo com a última escolha do `/aurora`, também em um `claude` comum em que o `/aurora` foi usado. Quando as versões do binário e do plugin diferem, injeta um aviso.
   - `/aurora` e `/aurora off`: o hook grava a escolha. Argumentos inválidos não mudam nada.
   - `PreToolUse`: bloqueia `Edit`, `Write` e `NotebookEdit` feitos pela sessão principal dentro do projeto. Ficam livres: subagentes, `.aurora/`, Markdown em `docs/` (na raiz do repositório git ou da worktree que contém o arquivo, ou na raiz do projeto fora do git), `projects/` e `plans/` dentro de `CLAUDE_CONFIG_DIR` (ou `~/.claude`) e tudo fora do projeto. Se o hook falhar, a edição passa e o erro aparece.
3. O orquestrador delega para `aurora:explorer`, `aurora:oracle`, `aurora:designer` e `aurora:executor`, cada um com o modelo do time.

## Limites

- Opções que desligam hooks, como `--safe-mode`, impedem o modo de ligar.
- Bash e ferramentas de servidores MCP que editam arquivos ainda conseguem alterar o projeto. Só `Edit`, `Write` e `NotebookEdit` são bloqueados.
- Em uma sessão aberta em uma worktree, a cópia principal conta como fora do projeto, então edições nela não são bloqueadas.
- Sem o `aurora` no `PATH`, `/aurora` é só uma instrução. Nada é gravado e nada é bloqueado.
- Atualize o plugin e o binário juntos, e depois abra uma sessão nova. Um binário antigo com o plugin novo liga o modo, mas sem o bloqueio e sem gravar o `/aurora`.
- `--agents` não pode ser combinado com o `aurora`: o `aurora` para com erro, em vez de descartar um dos dois times.
- A config só vale ao abrir pelo `aurora`.

## Desenvolvimento

```bash
mise install                 # ferramentas do mise.toml
mise run hooks               # instala os hooks de git, uma vez por clone
mise run ci                  # tudo o que o CI roda; não gasta tokens
mise run snapshot            # dry run local do release em dist/ (não publica nada)
mise run plugin-validate     # precisa do Claude Code
```

Veja [CONTRIBUTING.md](CONTRIBUTING.md) para diretrizes e padrões de código, e [docs/README.md](docs/README.md) para o índice de documentação e visão geral da arquitetura.

## Licença

Licenciado sob [MITNC-1.1 (MIT + No Capture License v1.1)](LICENSE) ([the-shop/mitnc](https://github.com/the-shop/mitnc)). Trata-se de uma licença source-available: `NC` significa *No Capture* (não Non-Commercial), portanto o uso pessoal e comercial comum é permitido para partes não excluídas (*non-Excluded Parties*).
