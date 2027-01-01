//go:build !unix

package launch

import "errors"

func execClaude(string, []string, []string) error {
	return errors.New("aurora is only supported on macOS and Linux")
}
