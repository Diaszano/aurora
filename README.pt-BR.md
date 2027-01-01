# aurora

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

Modelos: `fable`, `opus`, `sonnet` e `haiku`. Todas as opções e os dois atalhos também aceitam o ID completo, como `claude-opus-5-6`.

Dentro de uma sessão:

```
/aurora haiku sonnet   liga o modo ou troca executor e oracle
/aurora off            desliga
```

O orquestrador em uso é o modelo da sessão; para trocá-lo no meio, use `/model`.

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

```bash
git clone git@github.com:Diaszano/aurora.git
cd aurora
claude plugin marketplace add "$PWD"
claude plugin install aurora@aurora
go build -o ~/.local/bin/aurora ./cmd/aurora
```

O plugin leva a skill, os agentes e o hook. O comando `aurora` do terminal é o binário Go do último passo, porque plugins não criam comandos no shell. Só funciona em macOS e Linux.

O plugin e o binário precisam ser da mesma versão, e o `aurora` precisa estar no `PATH`. Sem ele, o modo não liga.

## Vindo do orq

O projeto se chamava `orq` até a 0.5.0. Nenhum nome antigo funciona.

Feche as sessões abertas do Claude Code antes. Sem o binário antigo, elas perdem a proteção de edição sem nenhuma mensagem. Depois rode estes comandos:

```bash
claude plugin uninstall orq@orq
claude plugin marketplace remove orq
rm -f ~/.local/bin/orq
```

Depois:

1. Se você tem config global, mova-a antes de abrir o `aurora` pela primeira vez: `mv ~/.config/orq ~/.config/aurora`. Com `XDG_CONFIG_HOME` definido, as pastas ficam dentro dele. Sem isso, o `aurora` abre com o time `default` e não avisa.
2. Em cada projeto com config, renomeie `.orq/` para `.aurora/`.
3. Siga a instalação acima, em um clone novo. O clone antigo do `orq` pode ser apagado depois.
4. Abra uma sessão nova.

## Como funciona

1. O comando `aurora` (`cmd/aurora`) lê as opções e a config, monta o time e abre o `claude` com `--agents` (um agente por papel, com o modelo e o esforço do time) e com `AURORA_TEAM` no ambiente, uma lista `papel=modelo`. Os outros argumentos vão intactos. O modelo do orquestrador vai em `--model` quando veio de uma opção ou do atalho, e em `ANTHROPIC_MODEL` quando veio de um preset ou da config, para que um `--model` do usuário continue vencendo. Um `ANTHROPIC_MODEL` já exportado no shell perde para o do preset. O `aurora` é substituído pelo `claude` (exec), que fica com o terminal, os sinais e o código de saída.
2. O hook chama `aurora hook`, que lê o estado da sessão e injeta as regras do `SKILL.md` embutido no binário. Um `claude` comum, sem `/aurora` nem `AURORA_TEAM`, não recebe regras nem bloqueio. O estado de cada sessão é um arquivo em `<diretório de cache do usuário>/aurora/sessions/<id da sessão>.json`: `~/Library/Caches` no macOS, `$XDG_CACHE_HOME` ou `~/.cache` no Linux. Arquivos com mais de 30 dias são apagados quando uma sessão começa. Depois de editar o `SKILL.md`, refaça o `go build`.
   - `SessionStart`: com `AURORA_TEAM`, liga o modo, também ao retomar uma sessão que tinha `/aurora off`. Também esconde `AURORA_TEAM` do Bash da sessão, para que um `claude` aberto de dentro não herde o modo. Depois da compactação, injeta as regras de novo com a última escolha do `/aurora`, também em um `claude` comum em que o `/aurora` foi usado.
   - `/aurora` e `/aurora off`: o hook grava a escolha. Argumentos inválidos não mudam nada.
   - `PreToolUse`: bloqueia `Edit`, `Write` e `NotebookEdit` feitos pela sessão principal dentro do projeto. Ficam livres: subagentes, `.aurora/`, Markdown em `docs/` (na raiz do repositório git ou da worktree que contém o arquivo, ou na raiz do projeto fora do git) e tudo fora do projeto. Se o hook falhar, a edição passa e o erro aparece.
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
mise run plugin-validate     # precisa do Claude Code
```

O release grava a versão em `plugin/.claude-plugin/plugin.json`. O Claude Code lê o plugin direto da pasta do clone, então não há `plugin update` a rodar. Para atualizar os dois juntos: `git pull && go build -o ~/.local/bin/aurora ./cmd/aurora`, e abrir uma sessão nova.
