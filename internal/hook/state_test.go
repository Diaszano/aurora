package hook

import (
	"os"
	"testing"
	"time"
)

func isolate(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("AURORA_TEAM", "")
	t.Setenv("CLAUDE_ENV_FILE", "")
	t.Setenv("CLAUDE_PROJECT_DIR", "")
}

func TestState(t *testing.T) {
	isolate(t)
	want := state{On: true, Args: "haiku opus"}
	if err := saveState("s1", want); err != nil {
		t.Fatal(err)
	}
	got, found, err := loadState("s1")
	if err != nil || !found || got != want {
		t.Errorf("loadState = %+v, %v, %v; want %+v, true, nil", got, found, err, want)
	}

	_, found, err = loadState("other")
	if err != nil || found {
		t.Errorf("unknown session: found = %v, err = %v; want false, nil", found, err)
	}

	path, err := statePath("s1")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := loadState("s1"); err == nil {
		t.Error("expected an error for invalid JSON")
	}
}

func TestStateSessionID(t *testing.T) {
	isolate(t)
	dir, err := sessionsDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"", "../x", "a/b", "a.b", "a\n"} {
		if _, _, err := loadState(id); err == nil {
			t.Errorf("loadState(%q): expected an error", id)
		}
		if err := saveState(id, state{On: true}); err == nil {
			t.Errorf("saveState(%q): expected an error", id)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("invalid session IDs created %d files", len(entries))
	}
}

func TestPruneStates(t *testing.T) {
	isolate(t)
	now := time.Now()
	for id, age := range map[string]time.Duration{
		"old":    31 * 24 * time.Hour,
		"recent": 29 * 24 * time.Hour,
	} {
		if err := saveState(id, state{On: true}); err != nil {
			t.Fatal(err)
		}
		path, err := statePath(id)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, now.Add(-age), now.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	if err := pruneStates(now); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := loadState("old"); found {
		t.Error("state older than 30 days was not pruned")
	}
	if _, found, _ := loadState("recent"); !found {
		t.Error("state younger than 30 days was pruned")
	}
}

func TestPruneStatesWithoutDir(t *testing.T) {
	isolate(t)
	if err := pruneStates(time.Now()); err != nil {
		t.Errorf("pruneStates without a sessions folder: %v", err)
	}
}
