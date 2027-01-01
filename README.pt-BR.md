# orq

[English](README.md)

Modo orquestrador para o Claude Code: um modelo planeja e delega a um time de especialistas.

```bash
orq                                                 # time do preset default, ou o da config
orq --preset cheap                                  # outro preset embutido
orq --oracle fable --executor claude-sonnet-5-5     # escolhe cada papel (todos opcionais)
orq fable haiku --resume <id>                       # atalho: orquestrador e executor
orq --executor haiku -c                             # o resto vai intacto para o claude
orq --help                                          # mostra a ajuda
orq --version                                       # mostra a versão
```

Modelos: `fable`, `opus`, `sonnet` e `haiku`. Todas as opções e os dois atalhos também aceitam o ID completo, como `claude-opus-5-6`.

Dentro de uma sessão:

```
/orq haiku sonnet   liga o modo ou troca executor e oracle
/orq off            desliga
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

Precedência, da maior para a menor: opções, projeto, global, embutido. A mescla é campo a campo. Um preset criado pelo usuário completa o que falta com o `default` embutido. Trocar só o `model` descarta o `effort` herdado, porque o esforço aceito depende do modelo.

- `model`: `fable`, `opus`, `sonnet`, `haiku` ou um ID que comece com `claude-`.
- `effort`: `low`, `medium`, `high`, `xhigh` ou `max`. O orquestrador não aceita `effort`: use `/effort` na sessão.
- Chave desconhecida, papel, preset, modelo ou esforço inválido é erro com o caminho do arquivo, e o `claude` não abre. Arquivo ausente não é erro.
- A config do projeto só escolhe modelos e esforço; não carrega prompts nem comandos, então clonar um repositório desconhecido não executa nada.

## Instalação

```bash
git clone git@github.com:Diaszano/orq.git
cd orq
claude plugin marketplace add "$PWD"
claude plugin install orq@orq
go build -o ~/.local/bin/orq ./cmd/orq
```

O plugin leva a skill, os agentes e o hook. O comando `orq` do terminal é o binário Go do último passo, porque plugins não criam comandos no shell. Só funciona em macOS e Linux.

O plugin e o binário precisam ser da mesma versão, e o `orq` precisa estar no `PATH`. Sem ele, o modo não liga.

## Como funciona

1. O comando `orq` (`cmd/orq`) lê as opções e a config, monta o time e abre o `claude` com `--agents` (um agente por papel, com o modelo e o esforço do time) e com `ORQ_TEAM` no ambiente, uma lista `papel=modelo`. Os outros argumentos vão intactos. O modelo do orquestrador vai em `--model` quando veio de uma opção ou do atalho, e em `ANTHROPIC_MODEL` quando veio de um preset ou da config, para que um `--model` do usuário continue vencendo. Um `ANTHROPIC_MODEL` já exportado no shell perde para o do preset. O `orq` é substituído pelo `claude` (exec), que fica com o terminal, os sinais e o código de saída.
2. O hook chama `orq hook`, que lê `ORQ_TEAM` e injeta as regras do `SKILL.md` embutido no binário. Sem a variável, não faz nada: o `claude` normal não muda. Depois de editar o `SKILL.md`, refaça o `go build`.
3. O orquestrador delega para `orq:explorer`, `orq:oracle`, `orq:designer` e `orq:executor`, cada um com o modelo do time.

## Limites

- "O orquestrador não edita arquivos" é uma instrução, não um bloqueio técnico.
- Opções que desligam hooks, como `--safe-mode`, impedem o modo de ligar.
- Um `claude` aberto de dentro de uma sessão `orq` herda o modo.
- Plugin e binário de versões diferentes deixam o modo desligado, porque a variável mudou de nome. Resolve-se com o `go build`.
- `--agents` não pode ser combinado com o `orq`: o `orq` para com erro, em vez de descartar um dos dois times.
- A config só vale ao abrir pelo `orq`.

## Desenvolvimento

```bash
mise install                 # ferramentas do mise.toml
mise run hooks               # instala os hooks de git, uma vez por clone
mise run ci                  # tudo o que o CI roda; não gasta tokens
mise run plugin-validate     # precisa do Claude Code
```

O release grava a versão em `plugin/.claude-plugin/plugin.json`. O Claude Code lê o plugin direto da pasta do clone, então não há `plugin update` a rodar. Para atualizar os dois juntos: `git pull && go build -o ~/.local/bin/orq ./cmd/orq`, e abrir uma sessão nova.
