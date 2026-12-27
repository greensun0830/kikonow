package runtime

import (
	"context"
	"errors"
	"path/filepath"
	"time"

	"github.com/unrealm-ai/kikonow/agent-engine/internal/pi"
	"github.com/unrealm-ai/kikonow/agent-engine/internal/repository"
)

func (w *Worker) reconcileNative(ctx context.Context, current repository.Work) bool {
	step, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	evidence, err := w.Store.NativeRecovery(step, current)
	if err == nil {
		var id string
		id, err = w.nativeRecoveryID(current, evidence)
		if err == nil {
			err = w.Store.ResolveNative(step, current, evidence, id)
		}
	}
	if err != nil {
		w.Log.Warn("Native identity requires verification", "event", "session.native_recovery_pending", "session_id", current.SessionID, "turn_id", evidence.TurnID)
		return false
	}
	w.Log.Info("Native identity reconciled", "event", "session.native_recovered", "session_id", current.SessionID, "turn_id", evidence.TurnID)
	return true
}

func (w *Worker) nativeRecoveryID(current repository.Work, e repository.NativeRecovery) (string, error) {
	if current.ChatGroup || !uuidPattern.MatchString(current.WorkspaceID) || !uuidPattern.MatchString(current.SessionID) {
		return "", errors.New("invalid native recovery scope")
	}
	switch e.Harness {
	case "pi", "":
		dir := w.nativeDirectory(current)
		id, err := groupNativeRecord(dir, "")
		if err != nil || id == "" {
			return "", errors.New("missing Pi identity record")
		}
		verified, err := pi.VerifiedSessionID(dir)
		if err != nil || verified != id {
			return "", errors.New("unverified Pi history")
		}
		return verified, nil
	case "codex", claudeCodeHarness:
		// These clients validate the requested ID at startup. A pending ID was
		// recorded under the turn's assignment before any prompt. The DB is
		// authoritative; never infer an ID by scanning host thread directories.
		if e.Candidate != nil && uuidPattern.MatchString(*e.Candidate) {
			return *e.Candidate, nil
		}
		// Older records can only corroborate, never replace, an existing binding.
		if current.NativeSessionID == nil || e.Protocol == "codex_local" {
			break
		}
		kind, protocol := "cx", e.Protocol
		if e.Harness == claudeCodeHarness {
			kind, protocol = "cc", claudeCodeHarness
		}
		id, err := groupNativeRecord(filepath.Join(sessionDataDirectory(w.Root, current.WorkspaceID, current.SessionID), kind), protocol)
		if err == nil && id == *current.NativeSessionID && id != "" {
			return id, nil
		}
	}
	return "", errors.New("missing trusted native session identity")
}
