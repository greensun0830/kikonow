package runtime

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/unrealm-ai/kikonow/agent-engine/internal/repository"
)

func TestRecoverOnlyVerifiedPrivateNativeHistory(t *testing.T) {
	worker := Worker{Root: t.TempDir()}
	work := repository.Work{WorkspaceID: NewID()}
	work.SessionID = NewID()
	info := repository.NativeRecovery{Harness: "pi"}
	if _, err := worker.nativeRecoveryID(work, info); err == nil {
		t.Fatal("missing history recovered")
	}
	dir := worker.nativeDirectory(work)
	if err := os.MkdirAll(filepath.Join(dir, "sessions"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "sessions", "history.jsonl")
	id := NewID()
	if err := os.WriteFile(filepath.Join(dir, "session.json"), []byte(`{"id":"`+id+`","nativeId":"history-id","sessionFile":"`+path+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	header := `{"type":"session","id":"history-id"}` + "\n"
	for _, history := range []string{`{"type":"session","id":"other"}`, header + "{", header} {
		if err := os.WriteFile(path, []byte(history), 0600); err != nil {
			t.Fatal(err)
		}
		verified, err := worker.nativeRecoveryID(work, info)
		if history == header {
			if err != nil || verified != id {
				t.Fatal(verified, err)
			}
		} else if err == nil {
			t.Fatal("accepted invalid history")
		}
		if read, e := os.ReadFile(path); e != nil || string(read) != history {
			t.Fatal("modified history while checking", e)
		}
	}
	info = repository.NativeRecovery{Harness: "codex", Candidate: &id}
	if got, err := worker.nativeRecoveryID(work, info); err != nil || got != id {
		t.Fatal(got, err)
	}
	work.ChatGroup = true
	if _, err := worker.nativeRecoveryID(work, info); err == nil {
		t.Fatal("adopted group identity")
	}
}
