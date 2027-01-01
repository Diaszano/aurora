package hook

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

type state struct {
	On   bool   `json:"on"`
	Args string `json:"args"`
}

const stateTTL = 30 * 24 * time.Hour

var sessionID = regexp.MustCompile(`\A[A-Za-z0-9-]+\z`)

func sessionsDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "aurora", "sessions"), nil
}

func statePath(session string) (string, error) {
	if !sessionID.MatchString(session) {
		return "", fmt.Errorf("invalid session ID %q", session)
	}
	dir, err := sessionsDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, session+".json"), nil
}

func loadState(session string) (state, bool, error) {
	path, err := statePath(session)
	if err != nil {
		return state{}, false, err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return state{}, false, nil
	}
	if err != nil {
		return state{}, false, err
	}
	var s state
	if err := json.Unmarshal(raw, &s); err != nil {
		return state{}, false, err
	}
	return s, true, nil
}

func saveState(session string, s state) error {
	path, err := statePath(session)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o600)
}

func pruneStates(now time.Time) error {
	dir, err := sessionsDir()
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			return err
		}
		if now.Sub(info.ModTime()) > stateTTL {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}
