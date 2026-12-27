package repository

import (
	"encoding/json"
	"testing"

	managerrepo "github.com/unrealm-ai/kikonow/backend/internal/manager/repository"
	manager "github.com/unrealm-ai/kikonow/backend/internal/manager/service"
	"github.com/unrealm-ai/kikonow/backend/internal/platform/service"
)

func audienceChat(t *testing.T, m *manager.Service, store *managerrepo.Store, w, actor, agent string) manager.WorkScope {
	t.Helper()
	c, err := m.ResolveWebConversation(t.Context(), w, actor, agent)
	if err != nil {
		t.Fatal(err)
	}
	s, _, err := m.CreateSession(t.Context(), w, actor, manager.NewID(), manager.CreateSession{ConversationID: c.ID, Mode: "chat", Input: &struct {
		Text string `json:"text"`
	}{"查一下任务卡"}})
	if err != nil {
		t.Fatal(err)
	}
	scope, _ := startHistoryTestTask(t, store, w, s.ID, *s.InitialInputID)
	return manager.WorkScope{Identity: scope.DelegationIdentity, InputID: *s.InitialInputID}
}

func TestTaskCardAudience(t *testing.T) {
	db, m, _, w, owner, agent, _ := managerFixture(t)
	store := m.Store.(*managerrepo.Store)
	ctx := t.Context()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var profile string
	check(db.QueryRow("SELECT model_profile_id FROM platform_agents WHERE id=$1", agent).Scan(&profile))
	agents := &service.AgentService{Store: NewAgentStore(db)}
	other, err := agents.Create(ctx, w, owner, service.AgentCreate{Name: "另一个员工", ModelProfileID: profile})
	check(err)
	follower := manager.NewID()
	reviewExec(t, db, `INSERT INTO platform_accounts(id,email,name) VALUES($1,'follower@cards.test','李四')`, follower)
	reviewExec(t, db, `INSERT INTO platform_members(workspace_id,user_id,role) VALUES($1,$2,'member')`, w, follower)
	origin := audienceChat(t, m, store, w, owner, agent)
	out, err := store.WorkTool(ctx, origin, "create_task", manager.WorkArguments{RequestKey: "monthly", Title: "运营月报", Goal: "私密要求", NeedsAcceptance: true})
	check(err)
	var card struct {
		ID string `json:"task_id"`
	}
	check(json.Unmarshal(out.(json.RawMessage), &card))
	detail, err := m.GetTask(ctx, w, owner, card.ID)
	check(err)
	if !detail.Card.CanManage || len(detail.Card.Followers) != 1 || detail.Card.Followers[0].ID != owner {
		t.Fatal(detail.Card)
	}
	sidebar, err := m.ListTasks(ctx, w, owner, "", manager.TaskFilter{Conversation: detail.ConversationID})
	check(err)
	if detail.ConversationID == "" || len(sidebar.Items) != 1 || !sidebar.Items[0].Card.CanManage {
		t.Fatal("creator actions missing from conversation sidebar", sidebar)
	}
	choices, err := m.CardCandidates(ctx, w, owner, card.ID, "李四")
	check(err)
	if len(choices) != 1 || choices[0].ID != follower {
		t.Fatal(choices)
	}
	edit := manager.CardFollowerChange{Kind: "user", ID: follower, Version: detail.Card.Version}
	if m.ChangeCardFollower(ctx, w, follower, card.ID, edit) == nil {
		t.Fatal("self-grant")
	}
	check(m.ChangeCardFollower(ctx, w, owner, card.ID, edit))
	filter := manager.TaskFilter{CardsOnly: true, Relation: "following", BusinessState: "working", IncludeCounts: true}
	page, err := m.ListTasks(ctx, w, follower, "", filter)
	check(err)
	if len(page.Items) != 1 || page.StatusCounts["working"] != 1 || !page.Items[0].Card.SharedOnly {
		t.Fatal(page)
	}
	view, err := m.GetTask(ctx, w, follower, card.ID)
	check(err)
	if view.Card.Requirements != "" || view.Card.Creator != "" || view.Card.CanManage || len(view.Card.Followers) != 0 || view.Source.ChatInputID != nil || view.SessionID != "" {
		t.Fatal("private fields in shared projection", view)
	}
	peer := audienceChat(t, m, store, w, follower, other.ID)
	query := manager.WorkArguments{TaskID: card.ID}
	out, err = store.WorkTool(ctx, peer, "get_card", query)
	check(err)
	var summary map[string]any
	check(json.Unmarshal(out.(json.RawMessage), &summary))
	if summary["business_state"] != "working" || summary["requirements"] != nil || summary["can_manage"] != false {
		t.Fatal(summary)
	}
	for _, op := range []string{"stop_card", "supplement_card"} {
		if _, err = store.WorkTool(ctx, peer, op, manager.WorkArguments{TaskID: card.ID, Goal: "不能补充"}); err == nil {
			t.Fatal("unauthorized", op)
		}
	}
	third := audienceChat(t, m, store, w, owner, other.ID)
	for range 2 {
		_, err = store.WorkTool(ctx, third, "supplement_card", manager.WorkArguments{TaskID: card.ID, Goal: "补充本月变化"})
		check(err)
	}
	var count int
	var admitted bool
	check(db.QueryRow(`SELECT count(*),COALESCE(bool_and(manager_input_admission_allowed(id)),false) FROM manager_inputs WHERE session_id=$1 AND focus_task_id=$2 AND card_control_supplement`, origin.Identity.SessionID, card.ID).Scan(&count, &admitted))
	if count != 1 || !admitted {
		t.Fatalf("inline routed %d admitted=%v", count, admitted)
	}
	detail, err = m.GetTask(ctx, w, owner, card.ID)
	check(err)
	edit.Remove = true
	if m.ChangeCardFollower(ctx, w, owner, card.ID, edit) == nil {
		t.Fatal("stale edit")
	}
	edit.Version = detail.Card.Version
	check(m.ChangeCardFollower(ctx, w, owner, card.ID, edit))
	if _, err = m.GetTask(ctx, w, follower, card.ID); err == nil {
		t.Fatal("revoked follower read card")
	}
	if _, err = store.WorkTool(ctx, peer, "get_card", query); err == nil {
		t.Fatal("revoked private query")
	}
	page, err = m.ListTasks(ctx, w, follower, "", filter)
	check(err)
	if len(page.Items) != 0 || len(page.StatusCounts) != 0 {
		t.Fatal(page)
	}

	// Removing the private default does not relinquish creator permissions.
	detail, err = m.GetTask(ctx, w, owner, card.ID)
	check(err)
	check(m.ChangeCardFollower(ctx, w, owner, card.ID, manager.CardFollowerChange{Kind: "user", ID: owner, Version: detail.Card.Version, Remove: true}))
	reviewExec(t, db, `UPDATE manager_task_card_editions SET state='review',result='交付内容' WHERE task_id=$1`, card.ID)
	if store.DecideCard(ctx, w, follower, card.ID, 1, "delivered") == nil || store.DecideCard(ctx, w, owner, card.ID, 2, "delivered") == nil {
		t.Fatal("accepted unauthorized or stale delivery")
	}
	check(store.DecideCard(ctx, w, owner, card.ID, 1, "delivered"))
	detail, err = m.GetTask(ctx, w, owner, card.ID)
	check(err)
	if len(detail.Card.Timeline) != 1 || detail.Card.Timeline[0].Kind != "delivered" || detail.Card.Timeline[0].At != "" {
		t.Fatal(detail.Card.Timeline)
	}
	page, err = m.ListTasks(ctx, w, owner, "", manager.TaskFilter{CardsOnly: true, Relation: "created", BusinessState: "completed", IncludeCounts: true})
	check(err)
	if len(page.Items) != 1 || page.StatusCounts["completed"] != 1 || page.Items[0].Card.BusinessState != "completed" {
		t.Fatal(page)
	}
}

func TestTaskCardControlsUnstartedTodo(t *testing.T) {
	db, m, d, scope := plannedFixture(t)
	ctx := t.Context()
	raw, err := d.Call(ctx, scope, "create_todo", manager.DelegationArgs{Instruction: "核对营业数据"})
	if err != nil {
		t.Fatal(err)
	}
	item := raw.(manager.PlannedTask)
	store := m.Store.(*managerrepo.Store)
	work := manager.WorkScope{Identity: scope.Identity, InputID: scope.InputID}
	for _, op := range []string{"supplement_card", "stop_card"} {
		out, err := store.WorkTool(ctx, work, op, manager.WorkArguments{TaskID: item.TaskID, Goal: "按区域分组"})
		if err != nil {
			t.Fatal(err)
		}
		v := out.(manager.PlannedTask)
		if v.InitialInputID != nil || v.Instruction != "核对营业数据\n按区域分组" || (op == "stop_card") != (v.BusinessState == "canceled") {
			t.Fatal(v)
		}
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM manager_inputs WHERE session_id=$1", item.SessionID).Scan(&count); err != nil || count > 0 {
		t.Fatal(count, err)
	}
}

func TestTaskCardTriggerCreatorControl(t *testing.T) {
	store, m, w, owner, agent, b, c := triggerFixture(t)
	ctx := t.Context()
	q := manager.TriggerCommand{Version: 1, EventID: "card-control", Action: "create_task", Description: "核对报表"}
	receipt, err := signedTrigger(t, store, b, c, q)
	if err != nil {
		t.Fatal(err)
	}
	scope := audienceChat(t, m, store, w, owner, agent)
	query := manager.WorkArguments{TaskID: receipt.TaskID}
	if _, err = store.WorkTool(ctx, scope, "get_card", query); err != nil {
		t.Fatal(err)
	}
	out, err := store.WorkTool(ctx, scope, "supplement_card", manager.WorkArguments{TaskID: receipt.TaskID, Goal: "加上对比数据"})
	if err != nil {
		t.Fatal(err)
	}
	var allowed bool
	input := out.(map[string]any)["input_id"]
	if err = store.DB.QueryRow(`SELECT manager_runtime_input_admission_allowed(id) FROM manager_inputs WHERE id=$1 AND session_id=$2`, input, receipt.SessionID).Scan(&allowed); err != nil || !allowed {
		t.Fatal("trigger creator supplement not admitted", err)
	}
	if _, err = store.WorkTool(ctx, scope, "stop_card", query); err != nil {
		t.Fatal(err)
	}
	if err = store.DB.QueryRow(`SELECT enabled FROM manager_triggers WHERE id=$1`, b.ID).Scan(&allowed); err != nil || !allowed {
		t.Fatal("canceled future trigger", err)
	}
}

func TestTriggerGroupFollowerRemovalAndReplay(t *testing.T) {
	store, m, w, owner, agent, b, c := triggerFixture(t)
	db, ctx := store.DB, t.Context()
	group, conv := manager.NewID(), manager.NewID()
	reviewExec(t, db, `INSERT INTO platform_web_groups(id,workspace_id,title,created_by) VALUES($1,$2,'报表群',$3)`, group, w, owner)
	reviewExec(t, db, `INSERT INTO platform_web_group_members(group_id,workspace_id,user_id,role,status) VALUES($1,$2,$3,'owner','active')`, group, w, owner)
	reviewExec(t, db, `INSERT INTO platform_web_group_agents(group_id,workspace_id,agent_id,status) VALUES($1,$2,$3,'active')`, group, w, agent)
	reviewExec(t, db, `INSERT INTO manager_conversations(id,workspace_id,agent_id,created_by,web_group_id,web_group_epoch,web_group_agent_epoch) VALUES($1,$2,$3,$4,$5,1,1)`, conv, w, agent, owner, group)
	reviewExec(t, db, `INSERT INTO manager_sessions(id,workspace_id,agent_id,conversation_id,created_by,mode,configuration) VALUES($1,$2,$3,$4,$5,'chat','{}')`, manager.NewID(), w, agent, conv, owner)
	target := json.RawMessage(`[{"conversation_id":"` + conv + `"}]`)
	b, err := store.SaveTrigger(ctx, w, owner, agent, b.ID, manager.TriggerWrite{Version: b.Version, Kind: b.Kind, Enabled: true, Config: b.Config, AllowedActions: b.AllowedActions, NotificationTargets: target})
	if err != nil {
		t.Fatal(err)
	}
	q := manager.TriggerCommand{Version: 1, EventID: "replay", Action: "create_task", Description: "报表"}
	r, err := signedTrigger(t, store, b, c, q)
	if err != nil {
		t.Fatal(err)
	}
	v, err := m.GetTask(ctx, w, owner, r.TaskID)
	if err != nil || !v.Card.CanManage || len(v.Card.Followers) != 1 || v.Card.Followers[0].ID != group {
		t.Fatal("missing creator or initial group", err)
	}
	if err = m.ChangeCardFollower(ctx, w, owner, r.TaskID, manager.CardFollowerChange{Kind: "web_group", ID: group, Version: v.Card.Version, Remove: true}); err != nil {
		t.Fatal(err)
	}
	replay, err := signedTrigger(t, store, b, c, q)
	if err != nil || !replay.Duplicate || replay.TaskID != r.TaskID {
		t.Fatal(replay, err)
	}
	var count int
	if err = db.QueryRow("SELECT count(*) FROM manager_task_card_followers WHERE task_id=$1", r.TaskID).Scan(&count); err != nil || count != 0 {
		t.Fatal("replayed a removed group", count, err)
	}
	startHistoryTestTask(t, store, w, r.SessionID, r.InputID)
	endNoticeExecution(t, db, r.InputID)
	if err = store.MaterializeTriggerNotifications(ctx); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow("SELECT count(*) FROM manager_trigger_notifications WHERE task_id=$1 AND status='cancelled'", r.TaskID).Scan(&count); err != nil || count != 1 {
		t.Fatal("delivery was not cancelled", count, err)
	}
}
