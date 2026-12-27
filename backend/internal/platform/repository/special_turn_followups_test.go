package repository

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	delegationmcp "github.com/unrealm-ai/kikonow/backend/internal/manager/mcp/taskdelegation"
	managerrepo "github.com/unrealm-ai/kikonow/backend/internal/manager/repository"
	manager "github.com/unrealm-ai/kikonow/backend/internal/manager/service"
)

func TestScheduledExecutionCanCancelItsSourcePlan(t *testing.T) {
	db, m, d, scope := plannedFixture(t)
	ctx := t.Context()
	store := d.Store.(*managerrepo.Store)
	raw, err := d.Call(ctx, scope, "create_scheduled_task", manager.DelegationArgs{Instruction: "Check and stop when done", Schedule: &manager.ChatScheduleRule{Frequency: "hourly"}})
	if err != nil {
		t.Fatal(err)
	}
	plan := raw.(manager.ChatSchedule)
	var rootTurn string
	if err = db.QueryRowContext(ctx, "SELECT active_turn_id FROM manager_sessions WHERE id=$1", scope.Identity.SessionID).Scan(&rootTurn); err != nil {
		t.Fatal(err)
	}
	reviewFinishTurn(t, db, scope.Identity.SessionID, scope.InputID, rootTurn)
	due := time.Now().UTC().Truncate(time.Minute).Add(-time.Minute)
	reviewExec(t, db, "UPDATE manager_chat_schedules SET next_due=$2 WHERE id=$1", plan.ID, due)
	res, err := m.TickChatSchedule(ctx, plan.ID, manager.TriggerScheduleTick{Version: 1, ExpectedDue: due, RecoveryStartedAt: due})
	if err != nil || res.Receipt == nil {
		t.Fatal(res, err)
	}
	id, _ := startHistoryTestTask(t, store, scope.WorkspaceID, res.Receipt.SessionID, res.Receipt.InputID)
	identity := id.DelegationIdentity
	identity.InputID = res.Receipt.InputID
	list, status := delegationmcp.InvokeCLI(ctx, d, identity, "list_scheduled_tasks", false, true, nil)
	if status != http.StatusOK {
		t.Fatalf("task list %d %#v", status, list)
	}
	out, status := delegationmcp.InvokeCLI(ctx, d, identity, "update_scheduled_task", true, true, []byte(fmt.Sprintf(`{"schedule_id":%q}`, plan.ID)))
	if status != http.StatusOK {
		t.Fatalf("task cancel %d %#v", status, out)
	}
	var state string
	var next *time.Time
	if err = db.QueryRowContext(ctx, "SELECT status,next_due FROM manager_chat_schedules WHERE id=$1", plan.ID).Scan(&state, &next); err != nil || state != "canceled" || next != nil {
		t.Fatal(state, next, err)
	}
	future, err := store.PollChatSchedules(ctx, time.Now().Add(7*24*time.Hour), 100)
	if err != nil || len(future) != 0 {
		t.Fatal(future, err)
	}
	// Replayed grant cannot choose a different session/input.
	identity.InputID = scope.InputID
	if _, status = delegationmcp.InvokeCLI(ctx, d, identity, "list_scheduled_tasks", false, true, nil); status != http.StatusForbidden && status != http.StatusConflict {
		t.Fatal("foreign input authorized", status)
	}
}

func TestPlatformTriggerDerivedTaskAndScheduleStayInSpace(t *testing.T) {
	db, m, d, scope := plannedFixture(t)
	ctx := t.Context()
	store := d.Store.(*managerrepo.Store)
	tr, err := store.SaveTrigger(ctx, scope.WorkspaceID, scope.ActorID, scope.AgentID, "", manager.TriggerWrite{
		Name: "platform fixture", Kind: "schedule", Enabled: true, Config: json.RawMessage(`{"cron":"* * * * *","description":"fixture"}`), AllowedActions: []string{"create_task"},
	})
	if err != nil {
		t.Fatal(err)
	}
	due := time.Now().UTC().Truncate(time.Minute).Add(-time.Minute)
	reviewExec(t, db, "UPDATE manager_triggers SET next_due=$2 WHERE id=$1", tr.ID, due)
	res, err := store.TickTriggerSchedule(ctx, tr.ID, manager.TriggerScheduleTick{Version: tr.Version, ExpectedDue: due, RecoveryStartedAt: due})
	if err != nil || res.Receipt == nil {
		t.Fatal(res, err)
	}
	id, _ := startHistoryTestTask(t, store, scope.WorkspaceID, res.Receipt.SessionID, res.Receipt.InputID)
	identity := id.DelegationIdentity
	identity.InputID = res.Receipt.InputID
	args := manager.WorkArguments{Title: "Independent follow-up", Goal: "Verify fixture", RequestKey: "followup"}
	card, err := store.WorkTool(ctx, manager.WorkScope{Identity: identity, InputID: identity.InputID}, "create_task", args)
	if err != nil {
		t.Fatal(err)
	}
	replay, err := store.WorkTool(ctx, manager.WorkScope{Identity: identity, InputID: identity.InputID}, "create_task", args)
	if err != nil || fmt.Sprint(card) != fmt.Sprint(replay) {
		t.Fatal("duplicate followup", card, replay, err)
	}
	var tasks int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM manager_tasks WHERE task_space_id=$1 AND trigger_id=$2`, res.Receipt.TaskSpaceID, tr.ID).Scan(&tasks); err != nil || tasks != 2 {
		t.Fatal(tasks, err)
	}
	raw, status := delegationmcp.InvokeCLI(ctx, d, identity, "create_scheduled_task", false, true, []byte(`{"instruction":"Check later","schedule":{"frequency":"hourly"}}`))
	if status != http.StatusOK {
		t.Fatalf("trigger plan HTTP %d %#v", status, raw)
	}
	var plan string
	var actor *string
	if err = db.QueryRowContext(ctx, `SELECT id,actor_id FROM manager_chat_schedules WHERE task_space_id=$1 AND owner_trigger_id=$2`, res.Receipt.TaskSpaceID, tr.ID).Scan(&plan, &actor); err != nil || actor != nil {
		t.Fatal(plan, actor, err)
	}
	// No fake chat actor or cross-conversation access.
	inChat := scope.Identity
	inChat.InputID = scope.InputID
	if _, status = delegationmcp.InvokeCLI(ctx, d, inChat, "update_scheduled_task", true, true, []byte(fmt.Sprintf(`{"schedule_id":%q}`, plan))); status == http.StatusOK {
		t.Fatal("unrelated chat canceled trigger plan")
	}
	reviewExec(t, db, "UPDATE manager_chat_schedules SET next_due=$2 WHERE id=$1", plan, due)
	run, err := m.TickChatSchedule(ctx, plan, manager.TriggerScheduleTick{Version: 1, ExpectedDue: due, RecoveryStartedAt: due})
	if err != nil || run.Receipt == nil || run.Receipt.TaskSpaceID != res.Receipt.TaskSpaceID {
		t.Fatal(run, err)
	}
	var space string
	if err = db.QueryRowContext(ctx, `SELECT task_space_id FROM manager_tasks WHERE id=$1 AND trigger_id=$2`, run.Receipt.TaskID, tr.ID).Scan(&space); err != nil || space != res.Receipt.TaskSpaceID {
		t.Fatal(space, err)
	}
	nextID, _ := startHistoryTestTask(t, store, scope.WorkspaceID, run.Receipt.SessionID, run.Receipt.InputID)
	next := nextID.DelegationIdentity
	next.InputID = run.Receipt.InputID
	if out, status := delegationmcp.InvokeCLI(ctx, d, next, "update_scheduled_task", true, true, []byte(fmt.Sprintf(`{"schedule_id":%q}`, plan))); status != http.StatusOK {
		t.Fatal("same trigger space could not stop follow-up", status, out)
	}
	reviewExec(t, db, "UPDATE manager_triggers SET enabled=false WHERE id=$1", tr.ID)
	if _, status = delegationmcp.InvokeCLI(ctx, d, next, "create_scheduled_task", false, true, []byte(`{"instruction":"Not authorized","schedule":{"frequency":"hourly"}}`)); status != http.StatusForbidden {
		t.Fatal("revoked trigger could schedule", status)
	}
}

func TestTaskReportCanCancelAndCreateFollowup(t *testing.T) {
	db, m, d, scope := plannedFixture(t)
	ctx := t.Context()
	store := d.Store.(*managerrepo.Store)
	raw, err := d.Call(ctx, scope, "create_scheduled_task", manager.DelegationArgs{Instruction: "Check then report", Schedule: &manager.ChatScheduleRule{Frequency: "hourly"}})
	if err != nil {
		t.Fatal(err)
	}
	plan := raw.(manager.ChatSchedule)
	var rootTurn string
	if err = db.QueryRowContext(ctx, "SELECT active_turn_id FROM manager_sessions WHERE id=$1", scope.Identity.SessionID).Scan(&rootTurn); err != nil {
		t.Fatal(err)
	}
	reviewFinishTurn(t, db, scope.Identity.SessionID, scope.InputID, rootTurn)
	due := time.Now().UTC().Truncate(time.Minute).Add(-time.Minute)
	reviewExec(t, db, "UPDATE manager_chat_schedules SET next_due=$2 WHERE id=$1", plan.ID, due)
	run, err := m.TickChatSchedule(ctx, plan.ID, manager.TriggerScheduleTick{Version: 1, ExpectedDue: due, RecoveryStartedAt: due})
	if err != nil || run.Receipt == nil {
		t.Fatal(run, err)
	}
	child, turn := startHistoryTestTask(t, store, scope.WorkspaceID, run.Receipt.SessionID, run.Receipt.InputID)
	id := child.DelegationIdentity
	id.InputID = run.Receipt.InputID
	if _, err = store.WorkTool(ctx, manager.WorkScope{Identity: id, InputID: id.InputID}, "create_task", manager.WorkArguments{Title: "Independent detail", Goal: "Check supporting data", RequestKey: "detail"}); err != nil {
		t.Fatal(err)
	}
	if _, err = store.WorkTool(ctx, manager.WorkScope{Identity: id, InputID: id.InputID}, "finish_task", manager.WorkArguments{TaskID: run.Receipt.TaskID, Result: "Completed"}); err != nil {
		t.Fatal(err)
	}
	reviewFinishTurn(t, db, run.Receipt.SessionID, run.Receipt.InputID, turn)
	report, err := store.ReportTaskResult(ctx, manager.TaskResult{TurnID: turn})
	if err != nil || report.TargetInputID == nil {
		t.Fatal(report, err)
	}
	reportID := scope.Identity
	reportID.InputID = *report.TargetInputID
	reviewStartTurn(t, db, scope.WorkspaceID, reportID.SessionID, reportID.InputID, reportID.AssignmentID, reportID.Generation)
	cfg, _, err := store.HarnessConfig(ctx, reportID.EngineID, reportID.SessionID, reportID.AssignmentID, reportID.Generation, reportID.InputID)
	if err != nil || !cfg.ReportOnly || !cfg.ChatExecution || !cfg.EmployeeResourcesAllowed() {
		t.Fatal("report lost authorized tools", err)
	}
	if out, status := delegationmcp.InvokeCLI(ctx, d, reportID, "update_scheduled_task", true, true, []byte(fmt.Sprintf(`{"schedule_id":%q}`, plan.ID))); status != http.StatusOK {
		t.Fatal(status, out)
	}
	if _, err = store.WorkTool(ctx, manager.WorkScope{Identity: reportID, InputID: reportID.InputID}, "create_task", manager.WorkArguments{Title: "Report followup", Goal: "Investigate another detail", RequestKey: "from-report"}); err != nil {
		t.Fatal(err)
	}
	var count int
	if err = db.QueryRowContext(ctx, `SELECT count(*) FROM manager_tasks WHERE conversation_id=$1 AND source_chat_input_id=$2`, scope.ConversationID, scope.InputID).Scan(&count); err != nil || count != 3 {
		t.Fatal(count, err)
	}
}
