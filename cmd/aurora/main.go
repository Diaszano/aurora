// Command aurora opens Claude Code in orchestrator mode: aurora [models] [claude arguments].
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Diaszano/gocore/envx"

	"github.com/Diaszano/aurora"
	"github.com/Diaszano/aurora/internal/hook"
	"github.com/Diaszano/aurora/internal/launch"
	"github.com/Diaszano/aurora/internal/team"
)

const usage = `aurora opens Claude Code in orchestrator mode.

Usage:
  aurora [orchestrator [executor]] [options] [claude arguments]
  aurora template [pro|max|ultra]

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

Configuration: ~/.config/aurora/config.jsonc (or .json) globally, and .aurora/config.jsonc (or .json) at the root of the repository. Options win over the config.

Templates: run "aurora template" to see presets tailored to Claude Pro, Max, and Ultra plans.

Examples:
  aurora --preset cheap
  aurora --oracle fable --executor claude-sonnet-5-5

The rest goes unchanged to claude. For its help and version, use claude --help and claude --version.
`

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "hook":
			env, err := envx.Parse[hook.Env]()
			if err != nil {
				fmt.Fprintln(stderr, "aurora:", err)
				return 1
			}
			if err := hook.Run(stdin, stdout, env, time.Now()); err != nil {
				fmt.Fprintln(stderr, "aurora:", err)
				if errors.Is(err, hook.ErrBlocked) {
					return 2
				}
				return 1
			}
			return 0
		case "template":
			if len(args) == 1 {
				fmt.Fprint(stdout, team.TemplateSummary())
				return 0
			}
			if len(args) > 2 {
				fmt.Fprintln(stderr, "aurora: usage: aurora template [pro|max|ultra]")
				return 2
			}
			tmpl, err := team.Template(args[1])
			if err != nil {
				fmt.Fprintln(stderr, "aurora:", err)
				return 2
			}
			fmt.Fprint(stdout, tmpl)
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
