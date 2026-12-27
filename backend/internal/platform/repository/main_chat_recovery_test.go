package repository

import (
	"context"
	"strings"
	"testing"

	manager "github.com/unrealm-ai/kikonow/backend/internal/manager/service"
)

func TestWebGroupLongInputAndBacklog(t *testing.T) {
	f := webGroupQueueTest(t)
	a, b := f.group(t), f.group(t)
	body := strings.Repeat("界", 65536)
	first := f.post(t, a, body)
	second := f.post(t, b, "other group")
	f.setTimes(t, first.ID, second.ID)
	f.next(t)
	f.want(t, first.ID, "accepted")
	var saved, prefix string
	if err := f.db.QueryRow(`SELECT i.text,i.web_group_prefix FROM manager_inputs i JOIN manager_web_group_inbox j ON j.input_id=i.id WHERE j.message_id=$1`, first.ID).Scan(&saved, &prefix); err != nil || saved != body || !strings.Contains(prefix, "[说话人=") || !strings.Contains(prefix, "[被@人=") {
		t.Fatal(len(saved), prefix, err)
	}
	f.next(t)
	f.want(t, second.ID, "accepted")
	session := f.session(t, first.ID)
	reviewExec(t, f.db, `UPDATE manager_inputs SET status='canceled' WHERE session_id=$1`, session)
	seedPassiveBacklog(t, f, session)
	head := f.post(t, a, "rescue")
	behind := f.post(t, a, "wait")
	f.next(t)
	f.next(t)
	f.want(t, head.ID, "accepted")
	f.want(t, behind.ID, "pending")
}

func TestWebGroupFailedJobIsolatedUntilRetry(t *testing.T) {
	f := webGroupQueueTest(t)
	a, b := f.group(t), f.group(t)
	first := f.post(t, a, "bad")
	behind := f.post(t, a, "same group")
	healthy := f.post(t, b, "other group")
	f.setTimes(t, first.ID, healthy.ID)
	// Fail after the input, event and boundary were written in this transaction.
	reviewExec(t, f.db, `CREATE FUNCTION fail_group() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN IF NEW.status='accepted' AND EXISTS (SELECT FROM manager_web_group_messages WHERE id=NEW.message_id AND text='bad')
 THEN RAISE EXCEPTION 'temporary failure'; END IF; RETURN NEW; END $$;
 CREATE TRIGGER local_failure BEFORE UPDATE ON manager_web_group_inbox FOR EACH ROW EXECUTE FUNCTION fail_group()`)
	f.next(t)
	f.want(t, first.ID, "pending")
	f.want(t, healthy.ID, "accepted")
	f.next(t)
	f.want(t, behind.ID, "pending")
	var ok bool
	if err := f.db.QueryRow(`SELECT retry_at>now() AND input_id IS NULL AND NOT EXISTS(SELECT FROM manager_conversations WHERE web_group_id=$2)
 FROM manager_web_group_inbox WHERE message_id=$1`, first.ID, a).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
	reviewExec(t, f.db, `DROP TRIGGER local_failure ON manager_web_group_inbox; UPDATE manager_web_group_inbox SET retry_at=now()`)
	f.next(t)
	f.want(t, first.ID, "accepted")
	f.want(t, behind.ID, "pending")
}

func seedPassiveBacklog(t *testing.T, f webGroupQueueFixture, session string) {
	t.Helper()
	reviewExec(t, f.db, `INSERT INTO manager_inputs(id,workspace_id,session_id,submitted_by,admission_epoch,seq,text,trigger_agent_loop)
 SELECT gen_random_uuid(),s.workspace_id,s.id,$2,a.admission_epoch,s.last_input_seq+n,'context',false FROM manager_sessions s JOIN platform_agents a ON a.id=s.agent_id CROSS JOIN generate_series(1,100) n WHERE s.id=$1`, session, f.actor)
	reviewExec(t, f.db, `UPDATE manager_sessions SET last_input_seq=last_input_seq+100 WHERE id=$1`, session)
}

func TestMainChatPassiveQueueAdmitsOneConcurrentTrigger(t *testing.T) {
	db, m, _, ws, actor, agent, _ := managerFixture(t)
	ctx := context.Background()
	conv, err := m.CreateConversation(ctx, ws, actor, manager.CreateConversation{AgentID: agent})
	if err != nil {
		t.Fatal(err)
	}
	chat, _, err := m.CreateSession(ctx, ws, actor, "", manager.CreateSession{ConversationID: conv.ID, Mode: "chat"})
	if err != nil {
		t.Fatal(err)
	}
	seedPassiveBacklog(t, webGroupQueueFixture{db: db, actor: actor}, chat.ID)
	current, err := m.Store.Session(ctx, ws, actor, chat.ID)
	if err != nil || current.Execution.State != "idle" || current.Execution.QueuedInputCount != 100 {
		t.Fatal(current.Execution, err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { _, _, e := m.SubmitInput(ctx, ws, actor, chat.ID, manager.NewID(), "go"); results <- e }()
	}
	a, b := <-results, <-results
	if a == nil {
		a, b = b, a
	}
	if b != nil {
		t.Fatal(a, b)
	}
	assertChannelError(t, a, "session_queue_full")
}

func TestWebGroupLongHistoryUsesSpeakerSnapshot(t *testing.T) {
	f := webGroupQueueTest(t)
	group := f.group(t)
	reviewExec(t, f.db, `UPDATE platform_agents SET usage_config=jsonb_set(usage_config,'{history}','{"enabled":true,"limit":20,"channels":["web"]}'::jsonb) WHERE id=$1`, f.agent)
	reviewExec(t, f.db, `INSERT INTO manager_web_group_streams(group_id,last_seq) VALUES($1,2)`, group)
	reviewExec(t, f.db, `INSERT INTO manager_web_group_messages(id,group_id,workspace_id,seq,author_kind,sender_id,display_name,text)
 VALUES(gen_random_uuid(),$1,$2,1,'user',$3,'Speaker',repeat('界',65536))`, group, f.ws, f.actor)
	reviewExec(t, f.db, `INSERT INTO manager_web_group_messages(id,group_id,workspace_id,seq,author_kind,agent_id,display_name,text)
 VALUES(gen_random_uuid(),$1,$2,2,'system',$3,'Agent',repeat('y',65537))`, group, f.ws, f.agent)
	current := f.post(t, group, "new question")
	f.next(t)
	f.want(t, current.ID, "accepted")
	var total, triggers, quoted int
	if err := f.db.QueryRow(`SELECT count(*),count(*) FILTER(WHERE trigger_agent_loop),count(*) FILTER(WHERE length(text)=65536 AND web_group_prefix='[说话人=Speaker]')
 FROM manager_inputs WHERE session_id=$1`, f.session(t, current.ID)).Scan(&total, &triggers, &quoted); err != nil || total != 2 || triggers != 1 || quoted != 1 {
		t.Fatal(total, triggers, quoted, err)
	}
	var gap string
	if err := f.db.QueryRow(`SELECT error_code FROM manager_web_group_inbox WHERE message_id=$1`, current.ID).Scan(&gap); err != nil || gap != "history_input_unavailable" {
		t.Fatal(gap, err)
	}
}

func TestChannelPassiveBacklogAllowsOneRealInput(t *testing.T) {
	db, m, store, _, actor, _, binding := channelManagerFixture(t)
	ctx := context.Background()
	send := func(id string) {
		t.Helper()
		if _, err := store.ReceiveChannel(ctx, inboundFixture(binding, id, "speaker")); err != nil {
			t.Fatal(err)
		}
		if err := store.ProcessChannelInbox(ctx, m); err != nil {
			t.Fatal(err)
		}
	}
	send("seed")
	var session string
	if err := db.QueryRow(`SELECT session_id FROM manager_inputs`).Scan(&session); err != nil {
		t.Fatal(err)
	}
	reviewExec(t, db, `UPDATE manager_inputs SET status='processed'`)
	seedPassiveBacklog(t, webGroupQueueFixture{db: db, actor: actor}, session)
	send("recover")
	send("blocked")
	var ok bool
	if err := db.QueryRow(`SELECT EXISTS(SELECT FROM manager_channel_inbox WHERE provider_event_id='recover' AND status='accepted')
 AND EXISTS(SELECT FROM manager_channel_inbox WHERE provider_event_id='blocked' AND status='rejected' AND error_code='session_queue_full')
 AND (SELECT count(*) FROM manager_inputs WHERE trigger_agent_loop AND status='queued')=1`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}

func TestFeishuNoticeReservesTriggerAtHistoryLimit(t *testing.T) {
	db, s, notice, _, conv, chat := feishuNoticeFixture(t)
	ctx := context.Background()
	reviewExec(t, db, `UPDATE platform_agents SET usage_config=jsonb_set(usage_config,'{history,limit}','100'::jsonb) WHERE id=(SELECT agent_id FROM manager_conversations WHERE id=$1)`, conv)
	jobs, err := s.ClaimNotificationContexts(ctx, 1)
	if err != nil || len(jobs) != 1 || jobs[0].Limit != 98 {
		t.Fatal(jobs, err)
	}
	items := make([]manager.ChannelHistoryItem, jobs[0].Limit)
	for i := range items {
		items[i] = manager.ChannelHistoryItem{MessageID: manager.NewID(), SenderID: "ou_user", SenderType: "user", SenderName: "成员", Text: "prior", CreatedAtMS: int64(2000 + i)}
	}
	items[0].Text = "oldest"
	v := manager.NotificationContextCompletion{LeaseToken: jobs[0].LeaseToken, AnchorID: "om_result", AnchorTime: 3000, ChatID: chat, Snapshot: manager.ChannelHistorySnapshot{Status: "complete", Items: items}}
	if err = s.CompleteNotificationContext(ctx, notice, v); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err = db.QueryRow(`SELECT context_status='admitted' AND context_snapshot->'snapshot'->>'status'='partial'
 AND (SELECT count(*)=99 AND bool_and(text NOT LIKE '%oldest%') FROM manager_inputs WHERE status='queued')
 FROM manager_trigger_notifications WHERE id=$1`, notice).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}

func TestWebGroupDeferredHeadsDoNotExhaustNextPass(t *testing.T) {
	f := webGroupQueueTest(t)
	for range 8 {
		f.post(t, f.group(t), "defer")
	}
	healthy := f.post(t, f.group(t), strings.Repeat("😀", 65536))
	reviewExec(t, f.db, `UPDATE manager_web_group_messages SET created_at=now()-interval '1 hour' WHERE text='defer';
 CREATE FUNCTION defer_history() RETURNS trigger LANGUAGE plpgsql AS $$
 BEGIN IF NEW.text='defer' THEN RAISE EXCEPTION 'temporary failure'; END IF; RETURN NEW; END $$;
 CREATE TRIGGER defer_history BEFORE INSERT ON manager_inputs FOR EACH ROW EXECUTE FUNCTION defer_history()`)
	f.next(t)
	f.want(t, healthy.ID, "pending")
	f.next(t)
	f.want(t, healthy.ID, "accepted")
	var count int
	if err := f.db.QueryRow(`SELECT count(*) FROM manager_web_group_inbox WHERE status='pending' AND retry_at>now()`).Scan(&count); err != nil || count != 8 {
		t.Fatal(count, err)
	}
}
