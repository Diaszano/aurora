package hook

import (
	"os"
	"path/filepath"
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
	if err := saveState("sess_123", state{On: true}); err != nil {
		t.Errorf("underscore session ID rejected: %v", err)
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

func TestStateAtomicConcurrent(t *testing.T) {
	isolate(t)
	if err := saveState("s1", state{On: true, Args: "haiku"}); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	errCh := make(chan error, 100)
	go func() {
		defer close(done)
		for range 50 {
			if err := saveState("s1", state{On: true, Args: "haiku opus"}); err != nil {
				errCh <- err
				return
			}
		}
	}()
	for {
		select {
		case <-done:
			close(errCh)
			for err := range errCh {
				t.Errorf("concurrent error: %v", err)
			}
			dir, err := sessionsDir()
			if err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if e.Name() != "s1.json" {
					t.Errorf("unexpected leftover file: %s", e.Name())
				}
			}
			return
		default:
			if _, _, err := loadState("s1"); err != nil {
				errCh <- err
				<-done
				close(errCh)
				for e := range errCh {
					t.Errorf("concurrent error: %v", e)
				}
				return
			}
		}
	}
}

func TestPruneStatesIgnoresOtherEntries(t *testing.T) {
	isolate(t)
	dir, err := sessionsDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "subdir"), 0o700); err != nil {
		t.Fatal(err)
	}
	notes := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(notes, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	oldTime := now.Add(-31 * 24 * time.Hour)
	if err := os.Chtimes(filepath.Join(dir, "subdir"), oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(notes, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := saveState("old", state{On: true}); err != nil {
		t.Fatal(err)
	}
	oldPath, err := statePath("old")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := pruneStates(now); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := loadState("old"); found {
		t.Error("expired state file was not pruned")
	}
	if _, err := os.Stat(filepath.Join(dir, "subdir")); err != nil {
		t.Errorf("subdir should remain: %v", err)
	}
	if _, err := os.Stat(notes); err != nil {
		t.Errorf("notes.txt should remain: %v", err)
	}
}

func TestRemoveState(t *testing.T) {
	isolate(t)
	if err := saveState("s1", state{On: true, Args: "haiku"}); err != nil {
		t.Fatal(err)
	}
	if err := removeState("s1"); err != nil {
		t.Fatal(err)
	}
	if _, found, err := loadState("s1"); err != nil || found {
		t.Errorf("after removeState: found = %v, err = %v", found, err)
	}
	for _, id := range []string{"missing", "", "../bad"} {
		if err := removeState(id); err != nil {
			t.Errorf("removeState(%q) = %v, expected nil", id, err)
		}
	}
}
