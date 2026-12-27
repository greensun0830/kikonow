package repository

import (
	"context"
	"database/sql"
	"testing"

	manager "github.com/unrealm-ai/kikonow/backend/internal/manager/service"
	platform "github.com/unrealm-ai/kikonow/backend/internal/platform/service"
)

func timeoutSnapshot(context.Context, *sql.Tx, string, string, string) (platform.ExecutionCapabilities, error) {
	return platform.ExecutionCapabilities{}, context.DeadlineExceeded
}

func TestInboxPersistentTimeoutUnblocksFollowingInput(t *testing.T) {
	db, m, store, ws, _, _, binding := channelManagerFixture(t)
	ctx := context.Background()
	for _, event := range []string{"a", "b"} {
		if _, err := store.ReceiveChannel(ctx, inboundFixture(binding, event, "sender")); err != nil {
			t.Fatal(err)
		}
	}
	original := store.SnapshotCapabilities
	store.SnapshotCapabilities = timeoutSnapshot
	for n := 1; n <= 5; n++ {
		reviewExec(t, db, `UPDATE manager_channel_inbox SET lease_until=now()-interval '1 second' WHERE provider_event_id='a'`)
		if err := store.ProcessChannelInbox(ctx, m); err != nil {
			t.Fatal(err)
		}
		var state, waiting string
		var count, ordinary int
		if err := db.QueryRow(`SELECT a.status,a.deferred_count,a.process_attempts,b.status FROM manager_channel_inbox a,manager_channel_inbox b
 WHERE a.provider_event_id='a' AND b.provider_event_id='b'`).Scan(&state, &count, &ordinary, &waiting); err != nil || count != n || ordinary != 0 || waiting != "pending" ||
			(n < 5 && state != "processing") || (n == 5 && state != "rejected") {
			t.Fatal(n, state, count, ordinary, waiting, err)
		}
	}
	var principal, conversation, inbox string
	if err := db.QueryRow(`SELECT principal_id,conversation_id,id FROM manager_channel_inbox WHERE provider_event_id='a'`).Scan(&principal, &conversation, &inbox); err != nil {
		t.Fatal(err)
	}
	store.SnapshotCapabilities = original
	if err := store.ProcessChannelInbox(ctx, m); err != nil {
		t.Fatal(err)
	}
	late := manager.WithChannelActor(ctx, manager.ChannelActor{ID: principal, Generation: 1, InboxID: inbox, InboxLease: manager.NewID()})
	if _, _, err := m.SubmitChannelInput(late, ws, conversation, "hello"); err == nil {
		t.Fatal("late receipt revived rejected input")
	}
	var ok bool
	if err := db.QueryRow(`SELECT (SELECT count(*) FROM manager_inputs)=1 AND (SELECT count(*) FROM manager_channel_deliveries WHERE kind='fixed')=1
 AND EXISTS(SELECT FROM manager_channel_inbox WHERE provider_event_id='b' AND status='accepted')`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}

func TestInboxSharedTimeoutAndStaleLease(t *testing.T) {
	db, m, store, ws, _, _, binding := channelManagerFixture(t)
	ctx := context.Background()
	original := store.SnapshotCapabilities
	store.SnapshotCapabilities = timeoutSnapshot
	for _, id := range []string{"a", "b"} {
		if _, err := store.ReceiveChannel(ctx, inboundFixture(binding, id, id)); err != nil {
			t.Fatal(err)
		}
		if err := store.ProcessChannelInbox(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	reviewExec(t, db, `UPDATE manager_channel_inbox SET deferred_count=4,lease_until=now()-interval '1 second'`)
	for range 2 {
		if err := store.ProcessChannelInbox(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.QueryRow(`SELECT count(*) FROM manager_channel_inbox WHERE status='processing' AND deferred_count=5`).Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
	store.SnapshotCapabilities = original
	var id, actor, conv, lease string
	if err := db.QueryRow(`UPDATE manager_channel_inbox SET lease_token=gen_random_uuid(),lease_until=now()+interval '30 seconds' WHERE provider_event_id='a' RETURNING id,principal_id,conversation_id,lease_token`).Scan(&id, &actor, &conv, &lease); err != nil {
		t.Fatal(err)
	}
	attempt := func(token string) (manager.Input, bool, error) {
		return m.SubmitChannelInput(manager.WithChannelActor(ctx, manager.ChannelActor{ID: actor, Generation: 1, InboxID: id, InboxLease: token}), ws, conv, "hello")
	}
	if _, _, err := attempt(manager.NewID()); err == nil {
		t.Fatal("stale owner committed")
	}
	if err := db.QueryRow(`SELECT count(*) FROM manager_inputs`).Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
	first, dup, err := attempt(lease)
	if err != nil || dup {
		t.Fatal(dup, err)
	}
	repeated, dup, err := attempt(lease)
	if err != nil || !dup || first.ID != repeated.ID {
		t.Fatal(dup, err)
	}
	reviewExec(t, db, `UPDATE manager_channel_inbox SET lease_until=now()-interval '1 second' WHERE provider_event_id='b'`)
	if err = store.ProcessChannelInbox(ctx, m); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT count(*) FROM manager_inputs`).Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
}

func TestInboxAdmissionSavepointIsBounded(t *testing.T) {
	db, m, store, _, _, _, binding := channelManagerFixture(t)
	ctx := context.Background()
	if _, err := store.ReceiveChannel(ctx, inboundFixture(binding, "a", "sender")); err != nil {
		t.Fatal(err)
	}
	reviewExec(t, db, `UPDATE manager_channel_inbox SET deferred_count=4`)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }() //nolint:errcheck // Hold competing row lock until assertions finish.
	if _, err = tx.Exec(`SELECT id FROM platform_channel_bindings WHERE id=$1 FOR UPDATE`, binding); err != nil {
		t.Fatal(err)
	}
	if err = store.ProcessChannelInbox(ctx, m); err != nil {
		t.Fatal(err)
	}
	var state string
	if err = db.QueryRow(`SELECT status FROM manager_channel_inbox`).Scan(&state); err != nil || state != "rejected" {
		t.Fatal(state, err)
	}
}

func TestInboxCommittedInputSurvivesExhaustion(t *testing.T) {
	db, m, store, _, _, _, binding := channelManagerFixture(t)
	ctx := context.Background()
	if _, err := store.ReceiveChannel(ctx, inboundFixture(binding, "committed", "sender")); err != nil {
		t.Fatal(err)
	}
	if err := store.ProcessChannelInbox(ctx, m); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := db.QueryRow(`SELECT input_id FROM manager_channel_inbox WHERE status='accepted'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	// Model a legacy commit whose input and dedup survived, but whose outer
	// inbox update did not. Even an admission failure must not reject it.
	reviewExec(t, db, `UPDATE manager_channel_inbox SET status='processing',input_id=NULL,lease_until=now()-interval '1 second',deferred_count=4`)
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }() //nolint:errcheck // Competing lock held until the recovery decision.
	if _, err = tx.Exec(`SELECT id FROM platform_channel_bindings WHERE id=$1 FOR UPDATE`, binding); err != nil {
		t.Fatal(err)
	}
	if err = store.ProcessChannelInbox(ctx, m); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err = db.QueryRow(`SELECT status='accepted' AND input_id=$1 AND lease_until IS NULL
 AND (SELECT count(*) FROM manager_inputs)=1 AND NOT EXISTS(SELECT FROM manager_channel_deliveries WHERE kind='fixed')
 FROM manager_channel_inbox`, id).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
