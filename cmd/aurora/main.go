// Command aurora opens Claude Code in orchestrator mode: aurora [models] [claude arguments].
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Diaszano/aurora"
	"github.com/Diaszano/aurora/internal/hook"
	"github.com/Diaszano/aurora/internal/launch"
)

const usage = `aurora opens Claude Code in orchestrator mode.

Usage:
  aurora [orchestrator [executor]] [options] [claude arguments]

Options:
  --preset <name>           the preset team: default or cheap, or one from the config (default: default)
  --orchestrator <model>    plans and delegates
  --explorer <model>        searches the code and the documentation
  --oracle <model>          architecture, hard debugging and review
  --reviewer <model>        alias of --oracle; the last of the two wins
  --designer <model>        UI and UX, with implementation
  --executor <model>        implementation, mechanical tasks and tests
  -h, --help                shows this help
  -v, --version             shows the aurora version

Models: fable, opus, sonnet and haiku. All also accept a full ID, such as claude-opus-5-6.

Configuration: ~/.config/aurora/config.json (global) and .aurora/config.json at the root of the repository (project). Options win over the config.

Examples:
  aurora --preset cheap
  aurora --oracle fable --executor claude-sonnet-5-5
The rest goes unchanged to claude. For its help and version, use claude --help and claude --version.
`

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "hook":
			if err := hook.Run(stdin, stdout, time.Now()); err != nil {
				fmt.Fprintln(stderr, "aurora:", err)
				if errors.Is(err, hook.ErrBlocked) {
					return 2
				}
				return 1
			}
			return 0
		case "--help", "-h":
			fmt.Fprint(stdout, usage)
			return 0
		case "--version", "-v":
			fmt.Fprintln(stdout, "aurora", aurora.Version())
			return 0
		}
	}
	if err := launch.Run(args, os.Environ()); err != nil {
		fmt.Fprintln(stderr, "aurora:", err)
		return 2
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
