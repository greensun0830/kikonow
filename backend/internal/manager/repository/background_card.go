package repository

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/unrealm-ai/kikonow/backend/internal/manager/service"
)

// A new independent goal in a background turn creates a new executing card,
// never replaces its current task or transfers the caller's writer authority.
func (s *Store) createBackgroundCard(ctx context.Context, tx *sql.Tx, src workSource, scope service.WorkScope, arg service.WorkArguments) (any, error) {
	if err := arg.ValidateCard(); err != nil {
		return nil, err
	}
	if arg.DeferStart || len(arg.AttachmentIDs)+len(arg.AttachmentPaths) > 0 {
		return nil, service.Fail("invalid_card", 400, "后台跟进任务直接执行；附件通过已授权的任务产物读取")
	}
	id := scope.Identity
	id.InputID = scope.InputID
	owner, err := readScheduleAuthority(ctx, tx, id, true)
	if err != nil {
		return nil, err
	}
	if owner.TriggerID != "" {
		receipt, err := s.createTriggerFollowup(ctx, tx, owner, "card:"+arg.RequestKey, arg, time.Now().UTC())
		if err != nil {
			return nil, err
		}
		return readCardReceipt(ctx, tx, receipt.TaskID)
	}
	return s.createChatBackgroundCard(ctx, tx, src, owner, arg)
}

func (s *Store) createChatBackgroundCard(ctx context.Context, tx *sql.Tx, src workSource, owner service.DelegationScope, arg service.WorkArguments) (any, error) {
	// Existing conversation remains the business scope. A background task's
	// own accepted capability snapshot is carried forward, not refreshed to
	// whatever permissions a later chat speaker may have.
	var parent, task string
	var raw []byte
	if err := tx.QueryRowContext(ctx, `SELECT s.task_id,s.configuration FROM manager_sessions s
 WHERE s.id=$1 AND s.mode='task' AND s.conversation_id=$2 AND s.agent_id=$3 AND s.workspace_id=$4 AND s.card_released_at IS NULL`, src.session, owner.ConversationID, owner.AgentID, owner.WorkspaceID).Scan(&parent, &raw); err != nil {
		return nil, visibleError(err)
	}
	if arg.RelatedTaskID != "" && arg.RelatedTaskID != parent {
		return nil, service.Fail("invalid_card", 400, "关联任务必须是当前来源任务")
	}
	var cfg service.Configuration
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	body, err := json.Marshal(arg)
	if err != nil {
		return nil, err
	}
	sha := sha256.Sum256(body)
	key := sha256.Sum256([]byte(src.input + "\x00" + arg.RequestKey))
	digest, requestKey := hex.EncodeToString(sha[:]), hex.EncodeToString(key[:])
	err = tx.QueryRowContext(ctx, `INSERT INTO manager_tasks(id,workspace_id,agent_id,conversation_id,source_chat_session_id,source_chat_input_id,card_title,card_goal,card_key,card_request_digest,related_task_id)
 VALUES(gen_random_uuid(),$1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT(source_chat_input_id,card_key) WHERE card_key IS NOT NULL DO NOTHING RETURNING id`,
		owner.WorkspaceID, owner.AgentID, owner.ConversationID, owner.Identity.SessionID, owner.InputID, arg.Title, arg.Goal, requestKey, digest, parent).Scan(&task)
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, `SELECT id FROM manager_tasks WHERE source_chat_input_id=$1 AND card_key=$2 AND card_request_digest=$3`, owner.InputID, requestKey, digest).Scan(&task)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, service.Fail("idempotency_conflict", 409, "跟进任务创建键已用于其他内容")
		}
		if err != nil {
			return nil, err
		}
		return readCardReceipt(ctx, tx, task)
	}
	if err != nil {
		return nil, err
	}
	if owner.Channel != nil {
		ctx = service.WithChannelActor(ctx, *owner.Channel)
	}
	if owner.WebGroup != nil {
		ctx = service.WithWebGroupExecution(ctx, *owner.WebGroup)
	}
	t := &sessionTx{ctx: ctx, tx: tx, store: s, target: chatScheduleSource(owner)}
	t.state.Conversation, err = scanConversation(tx.QueryRowContext(ctx, `SELECT `+conversationColumns+` FROM manager_conversations c WHERE c.id=$1 FOR SHARE`, owner.ConversationID))
	if err != nil {
		return nil, err
	}
	t.state.AgentID = owner.AgentID
	t.state.OwnerLifecycle = t.state.Conversation.Lifecycle
	if t.state.OwnerLifecycle != "active" {
		return nil, service.Fail("conversation_archived", 409, "业务会话已归档")
	}
	session := service.NewID()
	title := arg.Title
	if err = t.InsertSession(service.Session{ID: session, WorkspaceID: owner.WorkspaceID, AgentID: owner.AgentID, ConversationID: owner.ConversationID, TaskID: &task, Mode: "task", Title: &title, CreatedBy: owner.ActorID, Configuration: cfg, CreatedAt: time.Now().UTC()}); err != nil {
		return nil, err
	}
	if _, err = startCardEdition(ctx, tx, task, 1, arg, true); err != nil {
		return nil, err
	}
	t.delegationInput = &delegatedInputAdmission{} // retain exact authorized chat input
	input, err := t.InsertInput(service.Input{ID: service.NewID(), SessionID: session, SubmittedBy: owner.ActorID, Text: arg.Goal, DeliveryMode: "queue", SourceKind: "user", Status: "queued", CreatedAt: time.Now().UTC()})
	if err != nil {
		return nil, err
	}
	if err = t.SetInitialInput(input.ID); err != nil {
		return nil, err
	}
	if err = t.Event("user.message", &input.ID, nil, service.InputFields(input)); err != nil {
		return nil, err
	}
	if err = t.Event("input.updated", &input.ID, nil, service.InputFields(input)); err != nil {
		return nil, err
	}
	if len(arg.Steps) > 0 {
		p := progressRecord{ReportedProgress: service.ReportedProgress{TurnID: src.turn, PlanVersion: "1", Steps: arg.InitialSteps()}}
		if err = saveCardProgress(ctx, tx, cardBinding{ID: task, Edition: 1}, &p); err != nil {
			return nil, err
		}
	}
	if err = t.SnapshotEvent(); err != nil {
		return nil, err
	}
	return readCardReceipt(ctx, tx, task)
}
