// Comando orq abre o Claude Code em modo orquestrador: orq [modelos] [argumentos do claude].
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Diaszano/orq"
	"github.com/Diaszano/orq/internal/hook"
	"github.com/Diaszano/orq/internal/launch"
)

const usage = `orq abre o Claude Code em modo orquestrador.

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
`

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "hook":
			if err := hook.Run(stdin, stdout); err != nil {
				fmt.Fprintln(stderr, "orq:", err)
				return 1
			}
			return 0
		case "--help", "-h":
			fmt.Fprint(stdout, usage)
			return 0
		case "--version", "-v":
			fmt.Fprintln(stdout, "orq", orq.Version())
			return 0
		}
	}
	if err := launch.Run(args, os.Environ()); err != nil {
		fmt.Fprintln(stderr, "orq:", err)
		return 2
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
