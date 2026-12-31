# orq

Modo orquestrador para o Claude Code: um modelo pensa e delega, outro põe a mão na massa e outro revisa.

```bash
orq                                                            # opus pensa, sonnet executa, opus revisa
orq --orquestrador sonnet --executor haiku --reviewer sonnet   # escolhe cada papel (todos opcionais)
orq fable haiku                                                # atalho: orquestrador e executor
orq --executor haiku --resume <id>                             # o resto vai intacto para o claude
orq --help                                                     # mostra a ajuda
orq --version                                                  # mostra a versão
```

Modelos: `fable`, `opus`, `sonnet` e `haiku`. O orquestrador também aceita o ID completo, como `claude-opus-5-6`.

Dentro de uma sessão:

```
/orq haiku sonnet   liga o modo ou troca executor e reviewer
/orq off            desliga
```

O orquestrador em uso é o modelo da sessão; para trocá-lo no meio, use `/model`.

## Instalação

```bash
git clone git@github.com:Diaszano/orq.git
cd orq
claude plugin marketplace add "$PWD"
claude plugin install orq@orq
go build -o ~/.local/bin/orq ./cmd/orq
```

O plugin leva a skill, os agentes e o hook. O comando `orq` do terminal é o binário Go do último passo, porque plugins não criam comandos no shell. Só funciona em macOS e Linux.

## Como funciona

1. O comando `orq` (`cmd/orq`) separa os modelos, define `ORQ_EXECUTOR` e `ORQ_REVIEWER` e abre o `claude` com os outros argumentos intactos. Sem orquestrador escolhido, o modelo vai em `ANTHROPIC_MODEL`, para que subcomandos e um `--model` do usuário continuem funcionando. O `orq` é substituído pelo `claude` (exec), que fica com o terminal, os sinais e o código de saída.
2. `plugin/hooks/session-start.sh` vê essas variáveis e injeta as regras de `plugin/skills/orq/SKILL.md`. Sem elas, não faz nada: o `claude` normal não muda.
3. O orquestrador delega para `orq:executor`, `orq:reviewer` e `orq:assistant`, passando o modelo escolhido.

## Limites

- "O orquestrador não edita arquivos" é uma instrução, não um bloqueio técnico.
- Opções que desligam hooks, como `--safe-mode`, impedem o modo de ligar.
- Um `claude` aberto de dentro de uma sessão `orq` herda o modo.

## Desenvolvimento

```bash
mise install                 # ferramentas do mise.toml
mise run hooks               # instala os hooks de git, uma vez por clone
mise run ci                  # tudo o que o CI roda; não gasta tokens
mise run plugin-validate     # precisa do Claude Code
```

O release grava a versão em `plugin/.claude-plugin/plugin.json`. O Claude Code lê o plugin direto da pasta do clone, então não há `plugin update` a rodar. Para atualizar os dois juntos: `git pull && go build -o ~/.local/bin/orq ./cmd/orq`, e abrir uma sessão nova.
