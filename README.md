# orq

Modo orquestrador para o Claude Code: um modelo pensa e delega, outro põe a mão na massa e outro revisa.

```bash
orq                                                            # opus pensa, sonnet executa, opus revisa
orq --orquestrador sonnet --executor haiku --reviewer sonnet   # escolhe cada papel (todos opcionais)
orq fable haiku                                                # atalho: orquestrador e executor
orq --executor haiku --resume <id>                             # o resto vai intacto para o claude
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

1. O comando `orq` (`cmd/orq`) separa os modelos, define `ORQ_EXECUTOR` e `ORQ_REVIEWER` e abre o `claude` com os outros argumentos intactos.
2. `hooks/session-start.sh` vê essas variáveis e injeta as regras de `skills/orq/SKILL.md`. Sem elas, não faz nada: o `claude` normal não muda.
3. O orquestrador delega para `orq:executor`, `orq:reviewer` e `orq:assistant`, passando o modelo escolhido.

## Limites

- "O orquestrador não edita arquivos" é uma instrução, não um bloqueio técnico.
- Opções que desligam hooks, como `--safe-mode`, impedem o modo de ligar.
- Um `claude` aberto de dentro de uma sessão `orq` herda o modo.

## Desenvolvimento

```bash
go test ./...                # não gasta tokens
claude plugin validate .
```

Para usar uma mudança no plugin, aumente `version` em `.claude-plugin/plugin.json` e rode `claude plugin marketplace update orq && claude plugin update orq@orq`. Para uma mudança no comando, refaça o `go build`.
