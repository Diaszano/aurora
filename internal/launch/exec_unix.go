//go:build unix

package launch

import "syscall"

func execClaude(claude string, args, env []string) error {
	return syscall.Exec(claude, args, env)
}
