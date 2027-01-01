# Aurora: renomeação, bloqueio mais preciso e ferramentas

Data: 2027-01-01. Base: `main` em `90ce549` (0.5.0). Complementa `2026-12-30-orq-team-design.md`, que continua valendo no que este texto não muda.

Itens marcados com **[decisão minha]** não foram discutidos com o usuário e podem ser trocados na aprovação.

## Intenção

O usuário usa o `orq` para desenvolver e gosta de superpowers, serena, worktrunk, code-review-graph e rtk. Ele acredita que as cinco ajudam nesse fluxo e pediu:

1. que o projeto passe a se chamar `aurora`;
2. que os limites conhecidos do bloqueio de edição sejam corrigidos;
3. que as ferramentas possam ser instaladas junto com o projeto, e que as regras as levem em conta, "pra não ter limites a mais que deveria".

## Objetivos

- Um nome só, `aurora`, em todo lugar que o usuário vê ou digita.
- A sessão principal não edita código por nenhum caminho comum: ferramentas do Claude Code, serena, code-review-graph ou Bash.
- O uso normal das cinco ferramentas nunca é barrado.
- Um comando instala o que falta, depois de mostrar e perguntar.

## Não objetivos

- Garantia total contra edição por Bash ou por `serena_repl`. Um script sempre pode escapar.
- Cobrir servidores MCP de edição que não sejam os dois citados.
- Manter o comando `orq`, `/orq` ou os caminhos antigos funcionando. Só há um usuário. **[decisão minha]**
- Impedir, por hook, que explorer e oracle editem pelo serena. Eles recebem a instrução. **[decisão minha]**
- Atualizar ou desinstalar as ferramentas.

## O que seria um fracasso

- O bloqueio barrar leitura, busca, git, testes, build ou arquivos de trabalho das ferramentas.
- Um defeito do `aurora` travar a sessão. Erro interno continua liberando a edição, com aviso.
- O `setup` mudar a máquina ou o projeto atual sem perguntar.

## Abordagens

Instalação das ferramentas:

| Opção | Troca |
|---|---|
| A. O plugin declara os outros plugins como dependência | Instala sozinho, mas não cobre programas de terminal, e um plugin que falta pode impedir o aurora de carregar |
| **B. `aurora setup` instala tudo** | Um comando cobre plugins e programas; o aurora funciona mesmo sem alguma ferramenta |
| C. Só verificar e mostrar comandos | Menos código, instalação manual |

**O usuário escolheu a B.**

## Entrega

Três PRs, nesta ordem, cada um com seu plano. Cada branch sai da `main` depois do merge e da release do PR anterior; não é uma pilha:

1. `refactor/rename-to-aurora`
2. `feat/precise-edit-guard`
3. `feat/tool-setup`

O bloqueio vem antes das ferramentas porque o serena edita arquivos por um caminho que hoje não é coberto. O `doctor` que estava previsto para `feat/deepwork-doctor` passa para o PR 3; o deepwork fica para depois. **[decisão minha]**

Nenhum commit usa `!` ou `BREAKING CHANGE`, que publicariam a 1.0.0.

## PR 1: renomeação

| Hoje | Depois |
|---|---|
| repositório e módulo `github.com/Diaszano/orq` | `github.com/Diaszano/aurora` |
| `cmd/orq`, binário `orq`, pacote raiz `orq` | `cmd/aurora`, `aurora`, `aurora` |
| plugin e marketplace `orq` | `aurora` |
| `/orq`, `/orq off`, `plugin/skills/orq` | `/aurora`, `/aurora off`, `plugin/skills/aurora` |
| `orq:explorer`, `orq:oracle`, `orq:designer`, `orq:executor` | `aurora:...` |
| `ORQ_TEAM`, `ORQ_HOOK` | `AURORA_TEAM`, `AURORA_HOOK` |
| `~/.config/orq/config.json`, `.orq/config.json` | `~/.config/aurora/config.json`, `.aurora/config.json` |
| `<cache>/orq/sessions` | `<cache>/aurora/sessions` |

- O comportamento não muda. Os testes mudam só nos nomes.
- O PR também troca o nome em `go.mod`, `.gitignore`, `marketplace.json`, `plugin.json`, `hooks.json` e em qualquer configuração de CI, release ou ferramenta que o cite.
- O nome está livre na conta do GitHub, no `PATH` do usuário e no registro do `mise`.
- `CHANGELOG.md` e os designs e planos anteriores ficam como estão: são histórico. **[decisão minha]**
- O título do PR usa `feat:`, para publicar a 0.6.0.
- Os READMEs trazem a migração de quem usava o `orq`: mover a config, trocar o plugin e o marketplace, apagar o binário antigo.

Passos fora do código, cada um com confirmação própria:

1. Renomear o repositório no GitHub antes do merge, para o módulo e as URLs já apontarem para o nome certo. O GitHub redireciona o nome antigo. Conferir depois os checks e o runner próprio.
2. Na máquina do usuário, depois da release: mover a config, trocar o marketplace e o plugin, instalar o binário novo e apagar o antigo.
3. Renomear a pasta local por último. O Claude Code guarda conversas e memória pelo caminho da pasta, então a memória precisa ser copiada para o caminho novo.

## PR 2: bloqueio mais preciso

### O que é o projeto

O arquivo é do projeto se está na raiz da sessão, como hoje, **ou** em qualquer worktree do mesmo repositório. A comparação usa o diretório git comum, lido dos arquivos `.git` e `commondir`, sem chamar o `git`. Assim, uma sessão aberta em uma worktree também protege a cópia principal.

### O que fica livre para a sessão principal

| Caminho | Motivo |
|---|---|
| `docs/**/*.md` | designs e planos |
| `.aurora/` | config do projeto |
| `.superpowers/` | ledger, briefs e mockups do superpowers |
| `.serena/memories/` | memórias do serena |
| `projects/` e `plans/` no diretório de config do Claude (`CLAUDE_CONFIG_DIR` ou `~/.claude`) | memória e planos do Claude, mesmo quando a pasta pessoal é um repositório git |
| fora do projeto | não é código do projeto |

Arquivos de configuração, como `.gitignore` e `.serena/project.yml`, não entram na lista: a sessão delega a mudança. O que as próprias ferramentas gravam em disco não passa pelo hook e nunca é barrado.

Os quatro primeiros valem a partir da raiz git do arquivo ou da sessão, como hoje. Subagentes continuam livres.

### Quando o hook roda

O `PreToolUse` passa a cobrir `Edit`, `Write`, `NotebookEdit`, `Bash` e as ferramentas MCP cujo servidor tem um dos dois nomes abaixo, inclusive na forma `mcp__plugin_serena_serena__...`.

### Ferramentas MCP

Vale para qualquer nome de servidor que contenha `serena` ou `code-review-graph`, instalado como plugin ou à mão.

- **serena, bloqueadas:** `create_text_file`, `replace_content`, `replace_in_files`, `replace_lines`, `replace_symbol_body`, `insert_after_symbol`, `insert_before_symbol`, `insert_at_line`, `delete_lines`, `rename_symbol`, `safe_delete_symbol`, `execute_shell_command`, `jet_brains_rename`, `jet_brains_move`, `jet_brains_inline_symbol`, `jet_brains_safe_delete`.
- **`serena_repl`:** bloqueado só quando o código chama um método que edita: qualquer um de `s.edit` e `s.shell`, `s.fs.create_text_file`, `s.lsp.rename_symbol`, `s.lsp.safe_delete_symbol`, `s.jb.rename`, `s.jb.move`, `s.jb.safe_delete` e `s.jb.inline_symbol`. Ler, buscar, `s.info(...)` e `s.mem` ficam livres. A checagem é por expressão regular no texto do código; apelidos como `e = s.edit` escapam, e isso é aceito.
- **code-review-graph:** `apply_refactor_tool` bloqueado, exceto com `dry_run: true`.
- O resto fica livre, inclusive memórias e atualização do grafo.
- Essas edições são barradas sem olhar o caminho, que é relativo ao projeto ativo no serena. Para Markdown em `docs/`, a sessão usa `Edit` ou `Write`. **[decisão minha]**

### Bash

O comando é lido por um analisador de shell de verdade, `mvdan.cc/sh/v3/syntax`. Uma busca por texto confundiria `>` dentro de aspas ou de um heredoc com escrita em arquivo. **[decisão minha]**

Bloqueia quando o destino é um caminho literal, dentro do projeto e fora da lista livre:

- redirecionamentos `>`, `>>`, `>|` e `&>`;
- `tee`;
- `sed -i` e `perl -i`;
- destino de `cp` e `mv`;
- `git apply` e `patch`, sem olhar o caminho, inclusive com `--index` e `--3way`, exceto `git apply` com `--check` ou `--stat` e `patch` com `--dry-run`.

Na dúvida, libera: destino com variável ou glob, comando que o analisador não entende (inclusive heredoc malformado), conteúdo de `$(...)`, `cd` para um lugar não literal. Um `cd` literal muda a base dos caminhos relativos seguintes. O hook do rtk pode reescrever o comando antes ou depois do nosso, então os prefixos `rtk`, `rtk bypass` e `rtk proxy` são ignorados na análise, e o resultado é o mesmo nas duas formas.

Ficam livres, mesmo mudando arquivos: `git` em geral, `wt`, `rm`, formatadores, geradores, `go`, `mise` e scripts. A instrução no `SKILL.md` continua dizendo para não editar por Bash. **[decisão minha]**

### Estado da sessão

O `session_id` continua o mesmo ao retomar e ao compactar, já testado no Claude Code 2.1.352, e o hook recebe `source: "resume"`.

- **`/aurora off` ao retomar:** reabrir com `aurora --resume` uma sessão que estava desligada mantém o modo desligado, e o modelo recebe uma linha dizendo isso e que `/aurora` liga. Se o modo estava ligado, vale o time novo e a escolha antiga do `/aurora` é descartada, como hoje.
- **Esquecimento depois de 30 dias:** cada início e cada verificação do bloqueio renova a data do arquivo. Só some o estado de uma sessão parada por mais de 30 dias.

## PR 3: ferramentas

### `aurora doctor`

Só lê. Mostra uma linha por item, com `ok` ou `missing` e o comando que resolve. Sai com 0 se está tudo certo e 1 se falta algo.

```text
superpowers        ok       plugin 7.0.2
serena             ok       plugin
worktrunk          missing  wt: mise use -g worktrunk
code-review-graph  ok       2.4.0
rtk                missing  hook: rtk init -g --auto-patch
```

`doctor` e `setup` só valem como primeiro argumento. `aurora doctor` deixa de chegar ao `claude`; para o dele, `claude doctor`.

### `aurora setup`

1. Faz a mesma verificação.
2. Mostra os comandos que vai rodar e o que cada um altera.
3. Pergunta uma vez. Sem terminal interativo, só mostra, a menos que receba `--yes`.
4. Roda em ordem, segue se um falhar e termina com o resultado do `doctor`.

| Ferramenta | Programa | Ligação com o Claude Code | Como o `doctor` confere a ligação |
|---|---|---|---|
| superpowers | — | `claude plugin install superpowers@claude-plugins-official -s user` | `claude plugin list --json`, plugin `superpowers` ativo |
| serena | `pypi:serena-agent` → `serena` | `serena setup claude-code` | plugin `serena` ativo ou servidor MCP `serena` registrado |
| worktrunk | `worktrunk` → `wt` | `wt config plugins claude install` | plugin `worktrunk` ativo |
| code-review-graph | `pypi:code-review-graph` → `code-review-graph` | `claude mcp add -s user code-review-graph -- code-review-graph serve` | servidor MCP `code-review-graph` registrado |
| rtk | `rtk` | `rtk init -g --auto-patch` | `rtk init --show` informa o hook como ok |

- Programas entram com `mise use -g <nome>`. Sem `mise`, o `setup` não instala programas: mostra o comando oficial de cada um.
- O marketplace oficial é adicionado antes, se faltar: `claude plugin marketplace add anthropics/claude-plugins-official`.
- Servidor MCP registrado: `claude mcp get <nome>`. O plano confirma o código de saída quando o servidor não existe.
- **serena:** a documentação oficial pede para não instalar por marketplace, então uma instalação nova usa o comando do próprio serena. O plugin que o usuário já tem conta como `ok` e não é trocado; nesse caso, o programa `serena` também não é exigido, porque o plugin usa `uvx`. **[decisão minha]**
- **code-review-graph:** o `code-review-graph install` fica de fora, porque altera 14 arquivos no projeto atual (`.mcp.json`, `.gitignore`, skills). O `setup` só registra o servidor. **[decisão minha]**
- O `setup` não escreve no projeto atual nem altera o arquivo de inicialização do shell. O do rtk altera `settings.json`, `CLAUDE.md` e `RTK.md` globais, e o `setup` diz isso antes de perguntar.

### Aviso ao abrir

`aurora` procura `wt`, `code-review-graph` e `rtk` no `PATH`. O serena fica de fora porque pode vir só como plugin. Se faltar algum, escreve uma linha no stderr apontando para `aurora setup` e abre normalmente. Plugins não são verificados aqui, porque isso atrasaria a abertura. **[decisão minha]**

### Regras

No `SKILL.md`, uma seção curta e fixa. Ela diz ao modelo para aplicar cada regra só se a ferramenta aparecer na sessão: ele já vê suas skills e ferramentas, e o hook não verifica nada.

- **superpowers:** planos são executados com subagentes. O modo direto, em que a sessão principal implementa, não é usado. Implementador é o `aurora:executor` e revisor é o `aurora:oracle`.
- **worktrunk:** worktrees sempre por `wt`, nunca por `git worktree` direto.
- **code-review-graph e serena:** a sessão principal usa para entender, medir impacto e revisar. Se o projeto não tem grafo ou ele está velho, ela o cria ou atualiza com a ferramenta do próprio servidor.
- **rtk:** nada a fazer; age sozinho no Bash.

Nos agentes:

- **explorer e oracle:** começam pelo grafo e pela busca por símbolos do serena, confirmam no código e nunca editam por eles.
- **executor e designer:** podem editar pelo serena.

As instruções do usuário (`CLAUDE.md`) vencem essas regras.

## Verificação

- Testes em tabela para cada linha das listas de livre e bloqueado, inclusive comandos reais desta conversa que não podem ser barrados: heredoc com `>` no texto, `git commit`, `gh pr create`, testes com saída para fora do projeto.
- Testes de worktree com repositórios git reais em diretório temporário.
- `setup` e `doctor` com programas falsos no `PATH`; nenhum teste instala nada.
- Em cada PR, um roteiro com o Claude real em pasta temporária. No PR 2, ele confirma o formato da entrada do hook para ferramentas MCP e o convívio com o hook do rtk no Bash, que ainda não foram testados.

## A cargo de quem implementa

Nomes de arquivos e funções internas, a divisão em tarefas e os textos exatos das mensagens, desde que digam o que foi barrado e o que fazer.
