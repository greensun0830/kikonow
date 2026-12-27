package repository

import (
	"context"
	"database/sql"
	"errors"
)

var errInboxLeaseLost = errors.New("channel input lease is no longer current")

const maxInboxAttempts = 5

// The admission savepoint retains its inbox lock. After a submission we
// instead lock by token, which also waits out an uncertain commit. A committed
// input has already cleared that token in the same transaction.
func (s *Store) recordInboxFailure(ctx context.Context, tx *sql.Tx, w inboxWork, cause error, submitted bool) (bool, error) {
	var attempts, deferrals int
	err := tx.QueryRowContext(ctx, `SELECT process_attempts,deferred_count FROM manager_channel_inbox
 WHERE id=$1 AND status IN ('pending','processing') AND input_id IS NULL
 AND (NOT $2 OR (status='processing' AND lease_token=$3)) FOR UPDATE`, w.ID, submitted, nullID(w.Lease)).Scan(&attempts, &deferrals)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	if err != nil {
		return false, errors.Join(cause, err)
	}
	transient := isTransientInboxError(cause)
	code := channelErrorCode(cause)
	if transient {
		deferrals++
	} else {
		attempts++
	}
	shared := false
	exhausted := attempts >= maxInboxAttempts || (transient && deferrals >= maxInboxAttempts)
	if exhausted {
		accepted, checkErr := reconcileInboxInput(ctx, tx, w.ID)
		if checkErr != nil {
			return false, checkErr
		}
		if accepted {
			return true, tx.Commit()
		}
		if transient {
			shared, checkErr = otherInboxDeferred(ctx, tx, w.ID, code)
			if checkErr != nil {
				return false, checkErr
			}
			exhausted = !shared
		}
	}
	_, err = tx.ExecContext(ctx, `UPDATE manager_channel_inbox SET
 process_attempts=$2,deferred_count=$3,
 first_deferred_at=CASE WHEN $3>0 THEN COALESCE(first_deferred_at,clock_timestamp()) END,
 status=CASE WHEN $4 THEN 'rejected' ELSE status END,
 error_code=CASE WHEN $4 THEN 'inbox_processing_failed' ELSE $5 END,
 lease_token=NULL,lease_until=CASE WHEN NOT $4 THEN clock_timestamp()+interval '30 seconds' END,
 updated_at=clock_timestamp() WHERE id=$1`, w.ID, attempts, deferrals, exhausted, code)
	if err != nil {
		return false, err
	}
	if exhausted {
		if err = finishExhaustedInbox(ctx, tx, w); err != nil {
			return false, err
		}
	}
	if err = tx.Commit(); err != nil {
		return false, err
	}
	event := "channel.inbox_processing_failed"
	if submitted {
		event = "channel.inbox_submission_failed"
	}
	s.channelInboxLog(ctx, w, event, "error_code", code, "deferred", !exhausted, "attempts", attempts, "deferrals", deferrals, "shared_failure", shared)
	return true, nil
}

// A legacy accepted request may already have a durable dedup row. Restore
// its link only for the original principal, conversation and input.
func reconcileInboxInput(ctx context.Context, tx *sql.Tx, id string) (bool, error) {
	result, err := tx.ExecContext(ctx, `UPDATE manager_channel_inbox n SET status='accepted',input_id=i.id,
 lease_token=NULL,lease_until=NULL,error_code=NULL,updated_at=now()
 FROM manager_input_dedup d JOIN manager_inputs i ON i.id=d.input_id AND i.session_id=d.session_id
 JOIN manager_sessions s ON s.id=i.session_id
 WHERE n.id=$1 AND d.workspace_id=s.workspace_id AND s.conversation_id=n.conversation_id
 AND d.actor_id=n.principal_id AND i.channel_principal_id=n.principal_id AND i.channel_generation=n.connection_generation
 AND d.operation_kind='session_input' AND d.target=s.id::text AND d.request_key='channel_'||replace(n.id::text,'-','')`, id)
	if err != nil {
		return false, err
	}
	count, err := result.RowsAffected()
	return count == 1, err
}

// A simultaneous outage across independent heads must not drain the inbox
// into rejected. Two independent bad messages must not mask each other
// when a newer submission on this same binding is succeeding.
func otherInboxDeferred(ctx context.Context, tx *sql.Tx, id, code string) (bool, error) {
	var shared bool
	err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT FROM manager_channel_inbox n
 WHERE n.id<>$1 AND n.status IN ('pending','processing') AND n.deferred_count>0
 AND n.error_code=$2 AND n.updated_at>now()-interval '90 seconds')
 AND NOT EXISTS(SELECT FROM manager_channel_inbox me JOIN manager_channel_inbox ok
 ON ok.binding_id=me.binding_id AND ok.connection_generation=me.connection_generation
 AND ok.identity_epoch=me.identity_epoch AND ok.external_tenant_id=me.external_tenant_id
 WHERE me.id=$1 AND ok.status='accepted' AND ok.created_at>greatest(me.first_deferred_at,now()-interval '90 seconds'))`, id, code).Scan(&shared)
	return shared, err
}

func finishExhaustedInbox(ctx context.Context, tx *sql.Tx, w inboxWork) error {
	if _, err := tx.ExecContext(ctx, `UPDATE manager_channel_media SET locator='{}',lease_token=NULL,lease_until=NULL WHERE inbox_id=$1 AND path IS NULL`, w.ID); err != nil {
		return err
	}
	// Before admission there may be no verified destination. Never issue a
	// refusal to a passive group trigger or an unverified/removed principal.
	var allowed bool
	err := tx.QueryRowContext(ctx, `SELECT COALESCE((chat_type='direct' OR bot_mentioned OR provider_directed)
 AND principal_id IS NOT NULL AND conversation_id IS NOT NULL
 AND manager_channel_actor_allowed(principal_id,conversation_id,connection_generation),false)
 FROM manager_channel_inbox WHERE id=$1`, w.ID).Scan(&allowed)
	if err != nil || !allowed {
		return err
	}
	_, err = enqueueFixedChannelReply(ctx, tx, w, "暂时无法处理这条消息，请稍后再试。")
	return err
}
