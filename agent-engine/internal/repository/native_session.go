package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const nativeBlock = "native_identity_uncommitted"

var errNativeConflict = errors.New("native session identity conflict")

// SetNative runs before the first prompt on a new client. Lock and re-read
// on every attempt so a lost COMMIT response never implies a second prompt.
func (s *Store) SetNative(ctx context.Context, w Work, turn, id string) error {
	var err error
	for range 3 {
		attempt, cancel := context.WithTimeout(ctx, 2*time.Second)
		err = s.bindNative(attempt, w, turn, id)
		cancel()
		if err == nil {
			return ctx.Err()
		}
		if errors.Is(err, ErrStale) {
			return err
		}
		if errors.Is(err, errNativeConflict) || ctx.Err() != nil {
			break
		}
	}
	// A bounded independent write can still record a failed or canceled call.
	step, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
	defer cancel()
	return errors.Join(err, s.markNativePending(step, w, turn, id))
}

func (s *Store) bindNative(ctx context.Context, w Work, turn, id string) error {
	return s.transaction(ctx, w, func(tx *sql.Tx) error {
		var stored *string
		err := tx.QueryRowContext(ctx, `SELECT s.native_session_id FROM manager_sessions s
 JOIN manager_turns t ON t.id=s.active_turn_id AND t.session_id=s.id
 WHERE s.id=$1 AND t.id=$2 AND t.status='running' AND s.lifecycle='active'
 AND s.stop_revision=s.applied_stop_revision AND s.stop_revision=$3 AND s.block_reason IS NULL
 AND t.assignment_id=s.assignment_id AND t.generation=s.generation`, w.SessionID, turn, w.StopRevision).Scan(&stored)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrStale
		}
		if err != nil {
			return err
		}
		if id == "" || w.NativeSessionID != nil && *w.NativeSessionID != id {
			return errNativeConflict
		}
		if stored != nil {
			if *stored == id {
				return nil
			}
			return errNativeConflict
		}
		if w.NativeSessionID != nil {
			return errNativeConflict
		}
		_, err = tx.ExecContext(ctx, `UPDATE manager_sessions SET native_session_id=$2 WHERE id=$1`, w.SessionID, id)
		return err
	})
}

func (s *Store) markNativePending(ctx context.Context, w Work, turn, id string) error {
	return s.transaction(ctx, w, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE manager_turns t SET pending_native_id=$3
 FROM manager_sessions s WHERE s.id=$1 AND s.active_turn_id=t.id AND t.id=$2 AND t.session_id=s.id
 AND t.assignment_id=s.assignment_id AND t.generation=s.generation AND t.status='running'
 AND s.block_reason IS NULL AND s.lifecycle='active' AND s.stop_revision=s.applied_stop_revision`, w.SessionID, turn, id)
		if err != nil {
			return err
		}
		if n, e := result.RowsAffected(); e != nil {
			return e
		} else if n != 1 {
			return ErrStale
		}
		if _, err = tx.ExecContext(ctx, `UPDATE manager_sessions SET block_reason=$2,background_process_count=NULL WHERE id=$1`, w.SessionID, nativeBlock); err != nil {
			return err
		}
		return snapshot(ctx, tx, w)
	})
}

type NativeRecovery struct {
	TurnID, Harness, Protocol string
	Candidate                 *string
}

// Only the most recent, closed setup failure can own the block. The caller
// validates the native evidence outside the session transaction.
func (s *Store) NativeRecovery(ctx context.Context, w Work) (NativeRecovery, error) {
	var evidence NativeRecovery
	err := s.DB.QueryRowContext(ctx, `SELECT t.id,t.pending_native_id,COALESCE(s.configuration->>'harness',''),COALESCE(s.configuration->>'protocol','')
 FROM manager_sessions s JOIN manager_turns t ON t.session_id=s.id AND t.turn_no=s.last_turn_no
 WHERE s.id=$1 AND s.engine_id=$2 AND s.assignment_id=$3 AND s.generation=$4 AND s.block_reason=$5
 AND s.active_turn_id IS NULL AND s.lifecycle='active' AND s.stop_revision=s.applied_stop_revision
 AND t.status IN ('failed','interrupted','canceled')`, w.SessionID, s.EngineID, w.AssignmentID, w.Generation, nativeBlock).Scan(&evidence.TurnID, &evidence.Candidate, &evidence.Harness, &evidence.Protocol)
	return evidence, err
}

// A new owner may finish a verified binding but cannot revive the failed
// turn, change a committed ID or clear a different activity block.
func (s *Store) ResolveNative(ctx context.Context, w Work, e NativeRecovery, id string) error {
	if id == "" || (e.Candidate != nil && *e.Candidate != id) || (w.NativeSessionID != nil && *w.NativeSessionID != id) {
		return errNativeConflict
	}
	return s.transaction(ctx, w, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE manager_sessions s SET native_session_id=$3,block_reason=NULL
 FROM manager_turns t WHERE s.id=$1 AND t.id=$2 AND t.session_id=s.id AND t.turn_no=s.last_turn_no
 AND t.status IN ('failed','interrupted','canceled') AND t.pending_native_id IS NOT DISTINCT FROM $4::text
 AND s.block_reason=$5 AND s.native_session_id IS NOT DISTINCT FROM $6::text AND s.active_turn_id IS NULL
 AND s.lifecycle='active' AND s.stop_revision=s.applied_stop_revision AND s.stop_revision=$7
 AND COALESCE(s.configuration->>'harness','')=$8 AND COALESCE(s.configuration->>'protocol','')=$9`,
			w.SessionID, e.TurnID, id, e.Candidate, nativeBlock, w.NativeSessionID, w.StopRevision, e.Harness, e.Protocol)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil {
			return err
		} else if n != 1 {
			return ErrStale
		}
		if _, err = tx.ExecContext(ctx, `UPDATE manager_turns SET pending_native_id=NULL WHERE id=$1`, e.TurnID); err != nil {
			return err
		}
		return snapshot(ctx, tx, w)
	})
}
