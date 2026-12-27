package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestContextOnlyChatIdleAndTriggeredBatch(t *testing.T) {
	db, store, w := triggerFixture(t)
	ctx := context.Background()
	triggerInsert(t, db, fixtureID(20), 1, false, "user")
	claimExec(t, db, `UPDATE manager_inputs SET web_group_prefix='[speaker=a]' WHERE id=$1`, fixtureID(20))
	fresh, err := store.Refresh(ctx, w.Assignment)
	if err != nil || fresh.PendingInput {
		t.Fatal(fresh.PendingInput, err)
	}
	triggerInsert(t, db, fixtureID(21), 2, true, "user")
	claimExec(t, db, `UPDATE manager_inputs SET web_group_prefix='[speaker=b]',text=repeat('界',65536) WHERE id=$1`, fixtureID(21))
	fresh, err = store.Refresh(ctx, w.Assignment)
	if err != nil || !fresh.PendingInput {
		t.Fatal(fresh.PendingInput, err)
	}
	turn, err := store.Claim(ctx, fresh, fixtureID(30))
	if err != nil || turn == nil || !strings.Contains(turn.Input.Text, "[speaker=a]fixture") || !strings.Contains(turn.Input.Text, "[speaker=b]"+strings.Repeat("界", 65536)) {
		t.Fatal("missing context or trigger", err)
	}
}

func TestNativeBindingLostResponseAndTransientWrite(t *testing.T) {
	db, store, w := triggerFixture(t)
	ctx := context.Background()
	triggerInsert(t, db, fixtureID(20), 1, true, "user")
	turn, err := store.Claim(ctx, w, fixtureID(30))
	if err != nil || turn == nil {
		t.Fatal(turn, err)
	}
	// A sequence survives rollback. The second transaction must succeed,
	// and a lost response to that transaction must not require another write.
	claimExec(t, db, `CREATE SEQUENCE native_writes;
 CREATE FUNCTION native_fail_once() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN IF nextval('native_writes')<>2 THEN RAISE EXCEPTION 'write failed'; END IF; RETURN NEW; END $$;
 CREATE TRIGGER fail_before_write BEFORE UPDATE OF native_session_id ON manager_sessions FOR EACH ROW EXECUTE FUNCTION native_fail_once()`)
	id := fixtureID(50)
	for range 2 {
		if err = store.SetNative(ctx, w, turn.ID, id); err != nil {
			t.Fatal(err)
		}
	}
	var writes int
	if err = db.QueryRow(`SELECT last_value FROM native_writes`).Scan(&writes); err != nil || writes != 2 {
		t.Fatal(writes, err)
	}
	fresh, err := store.Refresh(ctx, w.Assignment)
	if err != nil || fresh.NativeSessionID == nil || *fresh.NativeSessionID != id || fresh.BlockReason != nil {
		t.Fatal(fresh, err)
	}
	stale := w
	stale.Generation++
	if err = store.SetNative(ctx, stale, turn.ID, fixtureID(51)); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
	if err = store.SetNative(ctx, w, fixtureID(31), id); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
}

func TestNativePendingReconciledAfterTurnWithNewAssignment(t *testing.T) {
	db, store, w := triggerFixture(t)
	ctx := context.Background()
	triggerInsert(t, db, fixtureID(20), 1, true, "user")
	triggerInsert(t, db, fixtureID(21), 2, true, "user")
	turn, err := store.Claim(ctx, w, fixtureID(30))
	if err != nil || turn == nil {
		t.Fatal(turn, err)
	}
	claimExec(t, db, `CREATE FUNCTION reject_native() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN RAISE EXCEPTION 'write failed'; END $$;
 CREATE TRIGGER fail_native BEFORE UPDATE OF native_session_id ON manager_sessions FOR EACH ROW EXECUTE FUNCTION reject_native()`)
	id := fixtureID(50)
	if err = store.SetNative(ctx, w, turn.ID, id); err == nil {
		t.Fatal("expected persistent failure")
	}
	if _, err = store.NativeRecovery(ctx, w); err == nil {
		t.Fatal("recovery during active turn")
	}
	if err = store.Complete(ctx, w, *turn, "failed", "configuration_unusable", ""); err != nil {
		t.Fatal(err)
	}
	zero := 0
	if err = store.Activity(ctx, w, &zero, nil); err != nil {
		t.Fatal(err)
	}
	if claimed, e := store.Claim(ctx, w, fixtureID(31)); e != nil || claimed != nil {
		t.Fatal("claimed while unresolved", e)
	}
	claimExec(t, db, `DROP TRIGGER fail_native ON manager_sessions`)
	claimExec(t, db, `UPDATE manager_sessions SET assignment_id=$2,generation=generation+1 WHERE id=$1`, w.SessionID, fixtureID(55))
	assignment := Assignment{SessionID: w.SessionID, AssignmentID: fixtureID(55), Generation: w.Generation + 1}
	next, err := store.Refresh(ctx, assignment)
	if err != nil || next.BlockReason == nil || *next.BlockReason != nativeBlock {
		t.Fatal(err, next)
	}
	evidence, err := store.NativeRecovery(ctx, next)
	if err != nil || evidence.Candidate == nil || *evidence.Candidate != id {
		t.Fatal(err, evidence)
	}
	if err = store.ResolveNative(ctx, w, evidence, id); !errors.Is(err, ErrStale) {
		t.Fatal("old worker resolved", err)
	}
	if err = store.ResolveNative(ctx, next, evidence, fixtureID(51)); err == nil {
		t.Fatal("conflict was accepted")
	}
	if err = store.ResolveNative(ctx, next, evidence, id); err != nil {
		t.Fatal(err)
	}
	if err = store.ResolveNative(ctx, next, evidence, id); !errors.Is(err, ErrStale) {
		t.Fatal("duplicate recovery", err)
	}
	next, err = store.Refresh(ctx, assignment)
	if err != nil || next.BlockReason != nil || next.NativeSessionID == nil || *next.NativeSessionID != id {
		t.Fatal(err, next)
	}
	claimed, err := store.Claim(ctx, next, fixtureID(31))
	if err != nil || claimed == nil || claimed.Input.ID != fixtureID(21) {
		t.Fatal(claimed, err)
	}
}

func TestNativeConflictCannotOverwriteOrUnblock(t *testing.T) {
	db, store, w := triggerFixture(t)
	ctx := context.Background()
	triggerInsert(t, db, fixtureID(20), 1, true, "user")
	turn, err := store.Claim(ctx, w, fixtureID(30))
	if err != nil || turn == nil {
		t.Fatal(turn, err)
	}
	stored, candidate := fixtureID(50), fixtureID(51)
	claimExec(t, db, `UPDATE manager_sessions SET native_session_id=$2 WHERE id=$1`, w.SessionID, stored)
	if err = store.SetNative(ctx, w, turn.ID, candidate); !errors.Is(err, errNativeConflict) {
		t.Fatal(err)
	}
	if err = store.Complete(ctx, w, *turn, "failed", "configuration_unusable", ""); err != nil {
		t.Fatal(err)
	}
	fresh, err := store.Refresh(ctx, w.Assignment)
	if err != nil || fresh.NativeSessionID == nil || *fresh.NativeSessionID != stored || fresh.BlockReason == nil {
		t.Fatal(err, fresh)
	}
	evidence, err := store.NativeRecovery(ctx, fresh)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{stored, candidate} {
		if err = store.ResolveNative(ctx, fresh, evidence, id); !errors.Is(err, errNativeConflict) {
			t.Fatal("conflicting ID cleared block", err)
		}
	}
}

func TestChatBacklogLeavesExcessForNextAuthorizedBatch(t *testing.T) {
	db, store, w := triggerFixture(t)
	ctx := context.Background()
	claimExec(t, db, `INSERT INTO manager_inputs(id,workspace_id,session_id,submitted_by,admission_epoch,seq,text,trigger_agent_loop)
 SELECT gen_random_uuid(),workspace_id,id,created_by,1,n,'history-'||n||'!',false FROM manager_sessions CROSS JOIN generate_series(1,101) n WHERE id=$1`, w.SessionID)
	triggerInsert(t, db, fixtureID(20), 102, true, "user")
	first, err := store.Claim(ctx, w, fixtureID(30))
	if err != nil || first == nil || first.Input.ID != fixtureID(20) || strings.Count(first.Input.Text, "history-") != 99 ||
		!strings.Contains(first.Input.Text, "history-99!") || strings.Contains(first.Input.Text, "history-100!") || !strings.HasSuffix(first.Input.Text, "fixture") {
		t.Fatal("incorrect first batch", err)
	}
	if err = store.ContextReceipt(ctx, w, first.Input.ID, "committed"); err != nil {
		t.Fatal(err)
	}
	if err = store.Complete(ctx, w, *first, "completed", "", ""); err != nil {
		t.Fatal(err)
	}
	fresh, err := store.Refresh(ctx, w.Assignment)
	if err != nil || fresh.PendingInput {
		t.Fatal("excess context counted as trigger", err)
	}
	triggerInsert(t, db, fixtureID(21), 103, true, "user")
	second, err := store.Claim(ctx, fresh, fixtureID(31))
	if err != nil || second == nil || second.Input.ID != fixtureID(21) || strings.Count(second.Input.Text, "history-") != 2 ||
		!strings.Contains(second.Input.Text, "history-100!\n\nhistory-101!") {
		t.Fatal("excess context lost or replayed", err)
	}
}
