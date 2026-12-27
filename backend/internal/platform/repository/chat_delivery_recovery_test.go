package repository

import (
	managercontroller "github.com/unrealm-ai/kikonow/backend/internal/manager/controller"
	manager "github.com/unrealm-ai/kikonow/backend/internal/manager/service"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReplyRecoveryAfterClaimLoss(t *testing.T) {
	db, _, s, _, _, _, binding := channelManagerFixture(t)
	ctx := t.Context()
	box, err := s.ReceiveChannel(ctx, inboundFixture(binding, "lost", "sender"))
	if err != nil {
		t.Fatal(err)
	}
	id := manager.NewID()
	reviewExec(t, db, `INSERT INTO manager_channel_deliveries(id,inbox_id,binding_id,connection_generation,kind,text) VALUES($1,$2,$3,1,'fixed','fixture')`, id, box.ID, binding)
	claim := func() manager.ChannelDelivery {
		items, err := s.ClaimChannelDeliveries(ctx, 1, true)
		if err != nil || len(items) != 1 {
			t.Fatal(items, err)
		}
		return items[0]
	}
	for range 8 {
		claim()
		reviewExec(t, db, `UPDATE manager_channel_deliveries SET lease_until=now()-interval '1 second' WHERE id=$1`, id)
	}
	d := claim()
	token := strings.Repeat("t", 40)
	mux := http.NewServeMux()
	(&managercontroller.ChannelServer{Store: s, Token: token}).Routes(mux)
	for range 2 {
		req := httptest.NewRequest(http.MethodPost, "/api/internal/v1/channel-deliveries/"+id+"/release", strings.NewReader(`{"lease_token":"`+d.LeaseToken+`"}`))
		req.Header.Set("Authorization", "Bearer "+token)
		out := httptest.NewRecorder()
		mux.ServeHTTP(out, req)
		if out.Code != http.StatusOK {
			t.Fatal(out.Code, out.Body.String())
		}
	}
	if rows, e := s.ClaimChannelDeliveries(ctx, 1, true); e != nil || len(rows) != 0 {
		t.Fatal(rows, e)
	}
	reviewExec(t, db, `UPDATE manager_channel_deliveries SET retry_at=now() WHERE id=$1`, id)
	current := claim()
	if err = s.ReleaseChannelDelivery(ctx, id, d.LeaseToken); err != nil {
		t.Fatal(err)
	}
	a, err := s.AuthorizeChannelDelivery(ctx, id, current.LeaseToken)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.CompleteChannelDelivery(ctx, id, manager.DeliveryCompletion{LeaseToken: a.LeaseToken, TargetDigest: a.TargetDigest, Status: "sent", ProviderMessageID: "m", EvidenceType: "send_response", EvidenceID: "m"}); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err = db.QueryRow(`SELECT status='sent' AND dispatch_retries=0 AND attempts=10 FROM manager_channel_deliveries WHERE id=$1`, id).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
func TestReplyRecoveryConfirmedUnsent(t *testing.T) {
	for _, provider := range []string{"feishu", "dingtalk", "wecom"} {
		t.Run(provider, func(t *testing.T) {
			thread := ""
			if provider == "feishu" {
				thread = "topic"
			}
			db, s, d := confirmationFixture(t, provider, "group", thread)
			ctx := t.Context()
			for attempt := 0; attempt <= 5; attempt++ {
				r := manager.DeliveryCompletion{LeaseToken: d.LeaseToken, TargetDigest: d.TargetDigest, Status: "failed", EvidenceType: "not_dispatched", ErrorCode: "binding_unavailable_before_send"}
				for range 2 {
					if err := s.CompleteChannelDelivery(ctx, d.ID, r); err != nil {
						t.Fatal(err)
					}
				}
				if attempt == 5 {
					break
				}
				reviewExec(t, db, `UPDATE manager_channel_deliveries SET retry_at=now() WHERE id=$1`, d.ID)
				batch, err := s.ClaimChannelDeliveries(ctx, 1, true)
				if err != nil || len(batch) != 1 || batch[0].ID != d.ID || batch[0].ThreadID != d.ThreadID || batch[0].ChatID != d.ChatID {
					t.Fatal(batch, err)
				}
				d, err = s.AuthorizeChannelDelivery(ctx, d.ID, batch[0].LeaseToken)
				if err != nil {
					t.Fatal(err)
				}
			}
			var ok bool
			if err := db.QueryRow(`SELECT status='failed' AND dispatch_retries=5 FROM manager_channel_deliveries WHERE id=$1`, d.ID).Scan(&ok); err != nil || !ok {
				t.Fatal(ok, err)
			}
		})
	}
}
func TestReplyRecoveryQueuedCancellation(t *testing.T) {
	db, m, s, _, _, _, binding := channelManagerFixture(t)
	ctx := t.Context()
	for _, what := range []string{"session_stopped", "withdrawn", "unknown", "tamper", "revoked"} {
		n, err := s.ReceiveChannel(ctx, inboundFixture(binding, what, "sender"))
		if err != nil {
			t.Fatal(err)
		}
		if err = s.ProcessChannelInbox(ctx, m); err != nil {
			t.Fatal(err)
		}
		reason := what
		if what == "revoked" || what == "tamper" {
			reason = "session_stopped"
		}
		reviewExec(t, db, `UPDATE manager_inputs SET status='canceled',cancel_reason=$2 WHERE id=(SELECT input_id FROM manager_channel_inbox WHERE id=$1)`, n.ID, reason)
		for range 2 {
			if err = s.MaterializePrimaryChannelReplies(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if what == "tamper" {
			reviewExec(t, db, `UPDATE manager_channel_deliveries SET text='secret' WHERE inbox_id=$1`, n.ID)
		}
		batch, err := s.ClaimChannelDeliveries(ctx, 1, true)
		if err != nil {
			t.Fatal(err)
		}
		if reason != "session_stopped" {
			if len(batch) > 0 {
				t.Fatal("unexpected broadcast", what)
			}
			continue
		}
		if len(batch) != 1 {
			t.Fatal(what, batch)
		}
		if what == "revoked" {
			reviewExec(t, db, `UPDATE platform_channel_bindings SET enabled=false WHERE id=$1`, binding)
		}
		d, err := s.AuthorizeChannelDelivery(ctx, batch[0].ID, batch[0].LeaseToken)
		if what != "session_stopped" {
			assertChannelError(t, err, "access_revoked")
			continue
		}
		if err != nil || !d.RecheckReply || d.Text != "本次处理已取消，未完成。" {
			t.Fatal(d, err)
		}
		if handled, e := s.CheckTaskDetailDispatch(ctx, d.ID, d.LeaseToken); e != nil || !handled {
			t.Fatal(handled, e)
		}
		reviewExec(t, db, `UPDATE manager_channel_deliveries SET text='invalid' WHERE id=$1`, d.ID)
		_, e := s.CheckTaskDetailDispatch(ctx, d.ID, d.LeaseToken)
		assertChannelError(t, e, "access_revoked")
	}
}
func TestReplyRecoveryWebGroupStopped(t *testing.T) {
	f := webGroupQueueTest(t)
	group := f.group(t)
	for _, reason := range []string{"session_stopped", "withdrawn"} {
		msg := f.post(t, group, reason)
		f.next(t)
		reviewExec(t, f.db, `UPDATE manager_inputs SET status='canceled',cancel_reason=$2 WHERE id=(SELECT input_id FROM manager_web_group_inbox WHERE message_id=$1)`, msg.ID, reason)
		for range 2 {
			if err := f.store.MaterializeWebGroupReplies(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
	}
	var count int
	if err := f.db.QueryRow(`SELECT count(*) FROM manager_web_group_messages WHERE author_kind='assistant' AND text='本次处理已取消，未完成。'`).Scan(&count); err != nil || count != 1 {
		t.Fatal(count, err)
	}
}
func TestReplyRecoveryFinalCoverage(t *testing.T) {
	db, m, s, w, _, _, binding := channelManagerFixture(t)
	ctx := t.Context()
	for _, scenario := range []string{"callback", "partial", "empty", "unknown", "before", "sent", "exhausted"} {
		n, err := s.ReceiveChannel(ctx, inboundFixture(binding, scenario, scenario))
		if err != nil {
			t.Fatal(err)
		}
		if err = s.ProcessChannelInbox(ctx, m); err != nil {
			t.Fatal(err)
		}
		var session, input string
		if err = db.QueryRow(`SELECT i.session_id,i.id FROM manager_channel_inbox n JOIN manager_inputs i ON i.id=n.input_id WHERE n.id=$1`, n.ID).Scan(&session, &input); err != nil {
			t.Fatal(err)
		}
		turn := reviewStartTurn(t, db, w, session, input, manager.NewID(), 1)
		mid := writePiIntermediate(t, db, w, session, turn, input, "progress\n\nanswer")
		if err = s.MaterializePrimaryChannelReplies(ctx); err != nil {
			t.Fatal(err)
		}
		if scenario != "empty" {
			reviewExec(t, db, `UPDATE manager_turns SET channel_final_parts=jsonb_build_array(jsonb_build_object('after',100,'parts',
   jsonb_build_array(jsonb_build_object('text','answer','intermediate',$2::text)) ||
   CASE WHEN $3='partial' THEN '[{"text":"more"}]'::jsonb ELSE '[]' END)) WHERE id=$1`, turn, mid, scenario)
		}
		if scenario == "before" {
			reviewExec(t, db, `UPDATE manager_channel_deliveries SET status='failed' WHERE id=$1`, mid)
		}
		reviewFinishTurn(t, db, session, input, turn)
		if err = s.MaterializePrimaryChannelReplies(ctx); err != nil {
			t.Fatal(err)
		}
		var ok bool
		if scenario != "before" {
			if err = db.QueryRow(`SELECT status='pending' AND waiting_turn_id=$2 FROM manager_channel_deliveries WHERE inbox_id=$1 AND kind='reply'`, n.ID, turn).Scan(&ok); err != nil || !ok {
				t.Fatal(scenario, ok, err)
			}
		}
		if scenario == "callback" {
			claims, e := s.ClaimChannelDeliveries(ctx, 10, true)
			if e != nil || len(claims) != 1 || claims[0].ID != mid {
				t.Fatal(claims, e)
			}
			early, e := s.AuthorizeChannelDelivery(ctx, mid, claims[0].LeaseToken)
			if e != nil {
				t.Fatal(e)
			}
			receipt := manager.DeliveryCompletion{LeaseToken: early.LeaseToken, TargetDigest: early.TargetDigest, Status: "sent", ProviderMessageID: "om_seen", EvidenceType: "send_response", EvidenceID: "om_seen"}
			for range 2 {
				if e = s.CompleteChannelDelivery(ctx, mid, receipt); e != nil {
					t.Fatal(e)
				}
			}
			if e = db.QueryRow(`SELECT status='cancelled' AND waiting_turn_id IS NULL AND error_code='already_delivered' FROM manager_channel_deliveries WHERE inbox_id=$1 AND kind='reply'`, n.ID).Scan(&ok); e != nil || !ok {
				t.Fatal("not reconciled on receipt", ok, e)
			}
			continue
		}
		status, want, text := "failed", "pending", "answer"
		switch scenario {
		case "partial":
			text = "answer\n\nmore"
		case "empty":
			text = "本次处理已结束，没有可发送的文字回复。"
		case "unknown":
			status, want, text = "unknown", "unknown", ""
		case "sent":
			status, want, text = "sent", "cancelled", ""
		case "exhausted":
			want, text = "failed", ""
			reviewExec(t, db, `UPDATE manager_channel_deliveries SET dispatch_retries=5 WHERE id=$1`, mid)
		}
		reviewExec(t, db, `UPDATE manager_channel_deliveries SET status=$2 WHERE id=$1`, mid, status)
		for range 2 {
			if err = s.MaterializePrimaryChannelReplies(ctx); err != nil {
				t.Fatal(err)
			}
		}
		if err = db.QueryRow(`SELECT status=$2 AND text=$3 FROM manager_channel_deliveries WHERE inbox_id=$1 AND kind='reply'`, n.ID, want, text).Scan(&ok); err != nil || !ok {
			t.Fatal(scenario, ok, err)
		}
	}
}

func TestGuardedReplyLateNonDispatchCannotRestart(t *testing.T) {
	db, s, d := confirmationFixture(t, "feishu", "direct", "")
	ctx := t.Context()
	reviewExec(t, db, `UPDATE manager_channel_deliveries SET lease_until=now()-interval '1 second' WHERE id=$1`, d.ID)
	if items, err := s.ClaimChannelDeliveries(ctx, 1, true); err != nil || len(items) != 0 {
		t.Fatal(items, err)
	}
	err := s.CompleteChannelDelivery(ctx, d.ID, manager.DeliveryCompletion{LeaseToken: d.LeaseToken, TargetDigest: d.TargetDigest, Status: "failed", EvidenceType: "not_dispatched", ErrorCode: "binding_unavailable_before_send"})
	assertChannelError(t, err, "receipt_mismatch")
	var ok bool
	if err = db.QueryRow(`SELECT status='unknown' AND dispatch_retries=0 FROM manager_channel_deliveries WHERE id=$1`, d.ID).Scan(&ok); err != nil || !ok {
		t.Fatal(err)
	}
}

func TestReplyRecoveryWaitingDeadlineAndRevocation(t *testing.T) {
	db, _, s, _, _, _, binding := channelManagerFixture(t)
	ctx := t.Context()
	for _, sender := range []string{"expired", "revoked"} {
		n, err := s.ReceiveChannel(ctx, inboundFixture(binding, sender, sender))
		if err != nil {
			t.Fatal(err)
		}
		reviewExec(t, db, `INSERT INTO manager_channel_deliveries(id,inbox_id,binding_id,connection_generation,kind,text,waiting_since)
    VALUES(gen_random_uuid(),$1,$2,1,'fixed','fixture',CASE WHEN $3='expired' THEN now()-interval '241 seconds' END)`, n.ID, binding, sender)
	}
	ds, err := s.ClaimChannelDeliveries(ctx, 2, true)
	if err != nil || len(ds) != 1 || ds[0].RecipientID != "revoked" {
		t.Fatal(ds, err)
	}
	reviewExec(t, db, `UPDATE platform_channel_bindings SET enabled=false WHERE id=$1`, binding)
	if err = s.ReleaseChannelDelivery(ctx, ds[0].ID, ds[0].LeaseToken); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err = db.QueryRow(`SELECT count(*) FILTER(WHERE status='failed' AND error_code='delivery_connection_unavailable')=1
 AND count(*) FILTER(WHERE status='cancelled' AND error_code='binding_unavailable')=1 FROM manager_channel_deliveries`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
