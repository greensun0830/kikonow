-- +goose Up
-- A trusted report may resume the original admitted chat capability scope.
-- A trigger notification has no human speaker and never resolves to one.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_admitted_chat_source(input_id uuid) RETURNS uuid LANGUAGE plpgsql STABLE AS $$
DECLARE root uuid;
BEGIN
 WITH RECURSIVE chain AS (
  SELECT i.id,i.session_id,i.workspace_id,i.seq,i.submitted_by,i.channel_principal_id,i.channel_generation,
   i.chat_admission_snapshot IS NOT NULL AS admitted,i.human_request_id,i.process_completion_id,i.video_generation_id,i.report_id,0 AS depth
  FROM manager_inputs i JOIN manager_sessions s ON s.id=i.session_id WHERE i.id=$1 AND s.mode='chat'
  UNION ALL
  SELECT src.id,src.session_id,src.workspace_id,src.seq,src.submitted_by,src.channel_principal_id,src.channel_generation,
   src.chat_admission_snapshot IS NOT NULL,src.human_request_id,src.process_completion_id,src.video_generation_id,src.report_id,chain.depth+1
  FROM chain JOIN LATERAL (
   SELECT h.authority_input_id AS id FROM manager_human_requests h WHERE h.id=chain.human_request_id
    AND h.resume_input_id=chain.id AND h.session_id=chain.session_id AND h.workspace_id=chain.workspace_id AND h.state IN ('approved','revised')
   UNION ALL
   SELECT turn.input_id FROM manager_process_completions p JOIN manager_turns turn ON turn.id=p.origin_turn_id AND turn.session_id=p.session_id
    WHERE p.process_id=chain.process_completion_id AND p.session_id=chain.session_id AND p.workspace_id=chain.workspace_id
   UNION ALL
   SELECT v.input_id FROM platform_video_generations v WHERE v.id=chain.video_generation_id
    AND v.session_id=chain.session_id AND v.workspace_id=chain.workspace_id AND v.status IN ('ready','failed')
   UNION ALL
   SELECT r.origin_chat_input_id FROM manager_task_reports r
    WHERE r.id=chain.report_id AND r.target_input_id=chain.id AND r.target_session_id=chain.session_id
    AND r.workspace_id=chain.workspace_id AND r.status='admitted'
    AND manager_admitted_task_report_live(chain.id)
  ) origin ON NOT chain.admitted AND chain.depth<16
  JOIN manager_inputs src ON src.id=origin.id AND src.session_id=chain.session_id AND src.workspace_id=chain.workspace_id
   AND src.seq<chain.seq AND src.submitted_by IS NOT DISTINCT FROM chain.submitted_by
   AND src.channel_principal_id IS NOT DISTINCT FROM chain.channel_principal_id
   AND src.channel_generation IS NOT DISTINCT FROM chain.channel_generation
 )
 SELECT id INTO root FROM chain WHERE admitted ORDER BY depth LIMIT 1;
 RETURN root;
END;
$$;
-- +goose StatementEnd

-- Internal follow-up tools use the actual admitted chat input, not the
-- caller's running session id, a new speaker, or a mutable schedule revision.
-- +goose StatementBegin
CREATE FUNCTION manager_followup_chat_source(input_id uuid) RETURNS uuid LANGUAGE sql STABLE AS $$
 SELECT root.id FROM manager_inputs i JOIN manager_sessions s ON s.id=i.session_id
 LEFT JOIN manager_tasks k ON k.id=s.task_id
 LEFT JOIN manager_inputs first ON first.id=s.initial_input_id
 LEFT JOIN LATERAL (
   SELECT k2.source_chat_input_id AS id FROM manager_task_reports r
   JOIN manager_inputs src ON src.id=r.source_input_id AND src.workspace_id=s.workspace_id
   JOIN manager_sessions ex ON ex.id=src.session_id AND ex.mode='task' AND ex.workspace_id=s.workspace_id AND ex.agent_id=s.agent_id
   JOIN manager_tasks k2 ON k2.id=ex.task_id AND k2.workspace_id=s.workspace_id AND k2.conversation_id=s.conversation_id
   WHERE r.id=i.report_id AND r.status='admitted' AND r.target_input_id=i.id AND r.target_session_id=s.id
     AND r.workspace_id=s.workspace_id AND k2.source_chat_session_id=s.id AND i.source_kind='task_report'
     AND manager_runtime_input_actor_allowed(i.id)
   UNION ALL
   SELECT h.authority_input_id FROM manager_human_requests h
   WHERE h.id=i.human_request_id AND h.session_id=s.id AND h.workspace_id=s.workspace_id AND h.resume_input_id=i.id
     AND h.state IN ('approved','revised') AND manager_runtime_input_actor_allowed(i.id)
   UNION ALL
   SELECT t.input_id FROM manager_process_completions pc JOIN manager_turns t ON t.id=pc.origin_turn_id AND t.session_id=s.id
   WHERE pc.process_id=i.process_completion_id AND pc.session_id=s.id AND pc.workspace_id=s.workspace_id
     AND manager_runtime_input_actor_allowed(i.id)
 ) continuation ON s.mode='chat'
 JOIN manager_inputs root ON root.id=CASE
   WHEN s.mode='chat' THEN COALESCE(manager_admitted_chat_source(i.id),CASE WHEN manager_ordinary_chat_source(i.id) THEN i.id END,continuation.id)
   ELSE COALESCE(manager_admitted_chat_source(i.delegated_from_input_id),manager_admitted_chat_source(first.delegated_from_input_id),k.source_chat_input_id,i.delegated_from_input_id,first.delegated_from_input_id) END
 JOIN manager_sessions origin ON origin.id=root.session_id AND origin.mode='chat'
 WHERE i.id=$1 AND s.workspace_id=origin.workspace_id AND s.conversation_id=origin.conversation_id
 AND s.agent_id=origin.agent_id AND root.source_kind='user' AND root.trigger_agent_loop
 AND root.submitted_by IS NOT DISTINCT FROM i.submitted_by
 AND root.channel_principal_id IS NOT DISTINCT FROM i.channel_principal_id
 AND root.channel_generation IS NOT DISTINCT FROM i.channel_generation
 AND root.status NOT IN ('canceled','rejected')
 AND COALESCE(manager_admitted_chat_input_live(root.id),manager_runtime_input_actor_allowed(root.id),false)
$$;
-- +goose StatementEnd

-- Follow-up plans are owned by either the existing chat actor or a
-- configured trigger inside a particular space. No invented user actor.
ALTER TABLE manager_chat_schedules
 ALTER COLUMN actor_id DROP NOT NULL,
 ADD COLUMN task_space_id uuid REFERENCES manager_task_spaces(id) ON DELETE CASCADE,
 ADD COLUMN owner_trigger_id uuid REFERENCES manager_triggers(id) ON DELETE CASCADE,
 ADD COLUMN owner_trigger_version bigint,
 ADD CONSTRAINT manager_schedule_owner CHECK (
  (actor_id IS NOT NULL AND task_space_id IS NULL AND owner_trigger_id IS NULL AND owner_trigger_version IS NULL)
  OR (actor_id IS NULL AND task_space_id IS NOT NULL AND owner_trigger_id IS NOT NULL AND owner_trigger_version>0)
 );
CREATE INDEX manager_schedule_space_owner ON manager_chat_schedules(workspace_id,task_space_id,owner_trigger_id,created_at DESC,id DESC) WHERE task_space_id IS NOT NULL;
ALTER TABLE manager_chat_schedule_operations
 DROP CONSTRAINT manager_chat_schedule_operations_pkey,
 ALTER COLUMN actor_id DROP NOT NULL,
 ADD COLUMN trigger_id uuid REFERENCES manager_triggers(id) ON DELETE CASCADE,
 ADD CONSTRAINT manager_schedule_operation_owner CHECK ((actor_id IS NULL)<>(trigger_id IS NULL));
CREATE UNIQUE INDEX manager_schedule_actor_operation ON manager_chat_schedule_operations(source_session_id,actor_id,request_hash) WHERE actor_id IS NOT NULL;
CREATE UNIQUE INDEX manager_schedule_trigger_operation ON manager_chat_schedule_operations(source_session_id,trigger_id,request_hash) WHERE trigger_id IS NOT NULL;
ALTER TABLE manager_trigger_events ADD COLUMN derived_from_input_id uuid REFERENCES manager_inputs(id);

-- A known card-scoped boundary is not a blanket close of the entire model
-- turn. The actual card stays gated by its pending confirmation/handoff;
-- legacy unscoped requests and the Engine's closed execution remain fenced.
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_turn_accepts_tool_calls(p_turn uuid) RETURNS boolean
LANGUAGE sql STABLE AS $$
 SELECT NOT EXISTS(SELECT FROM manager_human_requests r WHERE r.turn_id=p_turn AND r.card_task_id IS NULL)
 AND NOT EXISTS(SELECT FROM manager_work_boundaries b WHERE b.turn_id=p_turn)
$$;
-- +goose StatementEnd

-- A completed preparation command may continue the same still-revised
-- request. Follow only the recorded same-session process completion chain,
-- never a model-supplied request id or another chat/employee.
-- +goose StatementBegin
CREATE FUNCTION manager_correction_request(input_id uuid) RETURNS uuid LANGUAGE sql STABLE AS $$
 WITH RECURSIVE chain AS (
 SELECT i.id,i.session_id,i.workspace_id,i.seq,i.human_request_id,i.process_completion_id,
      i.submitted_by,i.channel_principal_id,i.channel_generation,i.admission_epoch,0 AS depth
 FROM manager_inputs i WHERE i.id=$1
 UNION ALL
 SELECT src.id,src.session_id,src.workspace_id,src.seq,src.human_request_id,src.process_completion_id,
      src.submitted_by,src.channel_principal_id,src.channel_generation,src.admission_epoch,c.depth+1
 FROM chain c JOIN manager_process_completions p ON p.process_id=c.process_completion_id AND p.session_id=c.session_id AND p.workspace_id=c.workspace_id
 JOIN manager_turns t ON t.id=p.origin_turn_id AND t.session_id=c.session_id
 JOIN manager_inputs src ON src.id=t.input_id AND src.session_id=c.session_id AND src.workspace_id=c.workspace_id AND src.seq<c.seq
 WHERE c.depth<16 AND c.human_request_id IS NULL
 AND src.submitted_by IS NOT DISTINCT FROM c.submitted_by AND src.channel_principal_id IS NOT DISTINCT FROM c.channel_principal_id
 AND src.channel_generation IS NOT DISTINCT FROM c.channel_generation AND src.admission_epoch=c.admission_epoch
 )
 SELECT h.id FROM chain c JOIN manager_human_requests h ON h.id=c.human_request_id AND h.resume_input_id=c.id AND h.session_id=c.session_id AND h.workspace_id=c.workspace_id
 JOIN manager_sessions s ON s.id=c.session_id
 WHERE h.state='revised' AND h.answer->>'decision'='revise' AND h.card_task_id IS NOT NULL AND h.card_gate_released_at IS NULL
 AND s.lifecycle='active' AND s.card_released_at IS NULL AND s.stop_revision=s.applied_stop_revision AND h.stop_revision=s.stop_revision
 AND manager_task_card_confirmation_current(h,s)
 ORDER BY c.depth LIMIT 1
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_input_actor_before_trigger_reports(input_id uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $_$
 SELECT CASE
 WHEN i.process_completion_id IS NOT NULL THEN EXISTS(
  SELECT FROM manager_process_completions p JOIN manager_turns t ON t.id=p.origin_turn_id
  JOIN manager_inputs src ON src.id=t.input_id
  JOIN manager_sessions s ON s.id=p.session_id JOIN platform_agents a ON a.id=s.agent_id
  WHERE p.process_id=i.process_completion_id AND p.session_id=i.session_id AND p.workspace_id=i.workspace_id
  AND src.seq<i.seq AND src.seq>s.stop_input_seq AND src.admission_epoch=i.admission_epoch
  AND s.lifecycle='active' AND s.card_released_at IS NULL AND s.stop_revision=s.applied_stop_revision
  AND manager_execution_epoch_matches(src.id,a.admission_epoch)
  AND src.submitted_by IS NOT DISTINCT FROM i.submitted_by AND src.channel_principal_id IS NOT DISTINCT FROM i.channel_principal_id
  AND src.channel_generation IS NOT DISTINCT FROM i.channel_generation AND src.trigger_event_id IS NOT DISTINCT FROM i.trigger_event_id
  AND src.web_group_member_epoch IS NOT DISTINCT FROM i.web_group_member_epoch
  AND src.delegated_from_input_id IS NOT DISTINCT FROM i.delegated_from_input_id
  AND src.card_handoff_id IS NOT DISTINCT FROM i.card_handoff_id
  AND manager_runtime_input_actor_allowed(src.id)
  AND (i.focus_task_id IS NULL OR EXISTS(
   SELECT FROM manager_task_card_inputs b JOIN manager_tasks k ON k.id=b.task_id
   JOIN manager_task_card_editions e ON (e.task_id,e.edition)=(k.id,k.card_edition)
   WHERE b.input_id=i.id AND b.task_id=i.focus_task_id AND b.edition=k.card_edition
   AND (i.status<>'queued' OR e.state IN ('working','awaiting_files','review'))
   AND ((s.mode='task' AND s.task_id=k.id) OR (s.mode='chat' AND k.source_chat_session_id=s.id AND NOT EXISTS(
    SELECT FROM manager_sessions ex WHERE ex.task_id=k.id AND ex.card_released_at IS NULL)))))
 )
 WHEN EXISTS(SELECT FROM manager_task_card_comments cc WHERE cc.queued_input_id=i.id) THEN EXISTS(
  SELECT FROM manager_task_card_comments cc
  JOIN manager_sessions s ON s.id=i.session_id JOIN manager_tasks k ON k.id=cc.task_id
  JOIN manager_task_card_inputs f ON f.input_id=i.id AND f.task_id=k.id AND f.edition=k.card_edition
  JOIN manager_task_card_editions ed ON ed.task_id=k.id AND ed.edition=f.edition
  JOIN platform_agents a ON a.id=s.agent_id AND a.enabled AND i.admission_epoch=a.admission_epoch
  JOIN manager_inputs authority ON authority.id=CASE WHEN s.mode='chat' THEN k.source_chat_input_id ELSE s.initial_input_id END
  WHERE cc.queued_input_id=i.id AND i.workspace_id=k.workspace_id AND s.workspace_id=k.workspace_id AND s.lifecycle='active'
   AND i.card_control_supplement AND i.focus_task_id=k.id
   AND (i.status<>'queued' OR ed.state IN ('working','awaiting_files','review'))
   AND manager_web_task_card_can_comment(k.id,cc.actor_id)
   AND ((s.mode='chat' AND k.source_chat_session_id=s.id AND authority.session_id=s.id AND NOT EXISTS(
      SELECT FROM manager_sessions dst WHERE dst.task_id=k.id AND dst.card_released_at IS NULL))
    OR (s.mode='task' AND s.task_id=k.id AND s.card_released_at IS NULL AND authority.session_id=s.id))
   AND (i.status<>'queued' OR NOT EXISTS(SELECT FROM manager_task_card_handoffs h WHERE h.task_id=k.id AND h.state IN ('preparing','safe')))
   AND (i.status<>'queued' OR NOT EXISTS(SELECT FROM manager_human_requests r WHERE r.card_task_id=k.id AND r.card_gate_released_at IS NULL
      AND (r.state IN ('preparing','pending','blocked','revised') OR (r.state='approved' AND EXISTS(
        SELECT FROM manager_inputs p WHERE p.id=r.resume_input_id AND p.status IN ('queued','started'))))))
   AND manager_input_actor_before_web_card_comment(authority.id)
 )
 ELSE manager_input_actor_before_web_card_comment(i.id)
 END
 FROM manager_inputs i WHERE i.id=$1;
$_$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_input_actor_before_trigger_reports(input_id uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $_$
 SELECT CASE
 WHEN i.process_completion_id IS NOT NULL THEN EXISTS(
  SELECT FROM manager_process_completions p JOIN manager_turns t ON t.id=p.origin_turn_id
  JOIN manager_inputs src ON src.id=t.input_id
  JOIN manager_sessions s ON s.id=p.session_id JOIN platform_agents a ON a.id=s.agent_id
  WHERE p.process_id=i.process_completion_id AND p.session_id=i.session_id AND p.workspace_id=i.workspace_id
  AND src.seq<i.seq AND src.seq>s.stop_input_seq AND src.admission_epoch=i.admission_epoch
  AND s.lifecycle='active' AND s.card_released_at IS NULL AND s.stop_revision=s.applied_stop_revision
  AND manager_execution_epoch_matches(src.id,a.admission_epoch)
  AND src.submitted_by IS NOT DISTINCT FROM i.submitted_by AND src.channel_principal_id IS NOT DISTINCT FROM i.channel_principal_id
  AND src.channel_generation IS NOT DISTINCT FROM i.channel_generation AND src.trigger_event_id IS NOT DISTINCT FROM i.trigger_event_id
  AND src.web_group_member_epoch IS NOT DISTINCT FROM i.web_group_member_epoch
  AND src.delegated_from_input_id IS NOT DISTINCT FROM i.delegated_from_input_id
  AND src.card_handoff_id IS NOT DISTINCT FROM i.card_handoff_id
  AND NOT EXISTS(SELECT FROM manager_human_requests h WHERE h.id=src.human_request_id AND h.state='revised')
  AND manager_runtime_input_actor_allowed(src.id)
  AND (i.focus_task_id IS NULL OR EXISTS(
   SELECT FROM manager_task_card_inputs b JOIN manager_tasks k ON k.id=b.task_id
   JOIN manager_task_card_editions e ON (e.task_id,e.edition)=(k.id,k.card_edition)
   WHERE b.input_id=i.id AND b.task_id=i.focus_task_id AND b.edition=k.card_edition
   AND (i.status<>'queued' OR e.state IN ('working','awaiting_files','review'))
   AND ((s.mode='task' AND s.task_id=k.id) OR (s.mode='chat' AND k.source_chat_session_id=s.id AND NOT EXISTS(
    SELECT FROM manager_sessions ex WHERE ex.task_id=k.id AND ex.card_released_at IS NULL)))))
 )
 WHEN EXISTS(SELECT FROM manager_task_card_comments cc WHERE cc.queued_input_id=i.id) THEN EXISTS(
  SELECT FROM manager_task_card_comments cc
  JOIN manager_sessions s ON s.id=i.session_id JOIN manager_tasks k ON k.id=cc.task_id
  JOIN manager_task_card_inputs f ON f.input_id=i.id AND f.task_id=k.id AND f.edition=k.card_edition
  JOIN manager_task_card_editions ed ON ed.task_id=k.id AND ed.edition=f.edition
  JOIN platform_agents a ON a.id=s.agent_id AND a.enabled AND i.admission_epoch=a.admission_epoch
  JOIN manager_inputs authority ON authority.id=CASE WHEN s.mode='chat' THEN k.source_chat_input_id ELSE s.initial_input_id END
  WHERE cc.queued_input_id=i.id AND i.workspace_id=k.workspace_id AND s.workspace_id=k.workspace_id AND s.lifecycle='active'
   AND i.card_control_supplement AND i.focus_task_id=k.id
   AND (i.status<>'queued' OR ed.state IN ('working','awaiting_files','review'))
   AND manager_web_task_card_can_comment(k.id,cc.actor_id)
   AND ((s.mode='chat' AND k.source_chat_session_id=s.id AND authority.session_id=s.id AND NOT EXISTS(
      SELECT FROM manager_sessions dst WHERE dst.task_id=k.id AND dst.card_released_at IS NULL))
    OR (s.mode='task' AND s.task_id=k.id AND s.card_released_at IS NULL AND authority.session_id=s.id))
   AND (i.status<>'queued' OR NOT EXISTS(SELECT FROM manager_task_card_handoffs h WHERE h.task_id=k.id AND h.state IN ('preparing','safe')))
   AND (i.status<>'queued' OR NOT EXISTS(SELECT FROM manager_human_requests r WHERE r.card_task_id=k.id AND r.card_gate_released_at IS NULL
      AND (r.state IN ('preparing','pending','blocked','revised') OR (r.state='approved' AND EXISTS(
        SELECT FROM manager_inputs p WHERE p.id=r.resume_input_id AND p.status IN ('queued','started'))))))
   AND manager_input_actor_before_web_card_comment(authority.id)
 )
 ELSE manager_input_actor_before_web_card_comment(i.id)
 END
 FROM manager_inputs i WHERE i.id=$1;
$_$;
-- +goose StatementEnd
DROP FUNCTION manager_correction_request(uuid);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_turn_accepts_tool_calls(p_turn uuid) RETURNS boolean
LANGUAGE sql STABLE AS $$
 SELECT NOT EXISTS(SELECT FROM manager_human_requests r WHERE r.turn_id=p_turn)
 AND NOT EXISTS(SELECT FROM manager_task_card_handoffs h WHERE h.source_turn_id=p_turn)
 AND NOT EXISTS(SELECT FROM manager_work_boundaries b WHERE b.turn_id=p_turn)
$$;
-- +goose StatementEnd
-- +goose StatementBegin
DO $$ BEGIN
 IF EXISTS(SELECT FROM manager_chat_schedules WHERE owner_trigger_id IS NOT NULL)
 OR EXISTS(SELECT FROM manager_trigger_events WHERE derived_from_input_id IS NOT NULL) THEN
 RAISE EXCEPTION 'preserve derived tasks and schedules; use a forward migration';
 END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE manager_trigger_events DROP COLUMN derived_from_input_id;
DROP INDEX manager_schedule_trigger_operation;
DROP INDEX manager_schedule_actor_operation;
ALTER TABLE manager_chat_schedule_operations DROP CONSTRAINT manager_schedule_operation_owner,DROP COLUMN trigger_id,
 ALTER COLUMN actor_id SET NOT NULL, ADD PRIMARY KEY(source_session_id,actor_id,request_hash);
DROP INDEX manager_schedule_space_owner;
ALTER TABLE manager_chat_schedules DROP CONSTRAINT manager_schedule_owner, DROP COLUMN task_space_id,DROP COLUMN owner_trigger_id,DROP COLUMN owner_trigger_version, ALTER COLUMN actor_id SET NOT NULL;
DROP FUNCTION manager_followup_chat_source(uuid);
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_admitted_chat_source(input_id uuid) RETURNS uuid LANGUAGE plpgsql STABLE AS $$
DECLARE root uuid;
BEGIN
 WITH RECURSIVE chain AS (
  SELECT i.id,i.session_id,i.workspace_id,i.seq,i.submitted_by,i.channel_principal_id,i.channel_generation,
   i.chat_admission_snapshot IS NOT NULL AS admitted,i.human_request_id,i.process_completion_id,i.video_generation_id,0 AS depth
  FROM manager_inputs i JOIN manager_sessions s ON s.id=i.session_id WHERE i.id=$1 AND s.mode='chat'
  UNION ALL
  SELECT src.id,src.session_id,src.workspace_id,src.seq,src.submitted_by,src.channel_principal_id,src.channel_generation,
   src.chat_admission_snapshot IS NOT NULL,src.human_request_id,src.process_completion_id,src.video_generation_id,chain.depth+1
  FROM chain JOIN LATERAL (
   SELECT h.authority_input_id AS id FROM manager_human_requests h WHERE h.id=chain.human_request_id
    AND h.resume_input_id=chain.id AND h.session_id=chain.session_id AND h.workspace_id=chain.workspace_id AND h.state IN ('approved','revised')
   UNION ALL
   SELECT turn.input_id FROM manager_process_completions p JOIN manager_turns turn ON turn.id=p.origin_turn_id AND turn.session_id=p.session_id
    WHERE p.process_id=chain.process_completion_id AND p.session_id=chain.session_id AND p.workspace_id=chain.workspace_id
   UNION ALL
   SELECT v.input_id FROM platform_video_generations v WHERE v.id=chain.video_generation_id
    AND v.session_id=chain.session_id AND v.workspace_id=chain.workspace_id AND v.status IN ('ready','failed')
  ) origin ON NOT chain.admitted AND chain.depth<16
  JOIN manager_inputs src ON src.id=origin.id AND src.session_id=chain.session_id AND src.workspace_id=chain.workspace_id
   AND src.seq<chain.seq AND src.submitted_by IS NOT DISTINCT FROM chain.submitted_by
   AND src.channel_principal_id IS NOT DISTINCT FROM chain.channel_principal_id
   AND src.channel_generation IS NOT DISTINCT FROM chain.channel_generation
 )
 SELECT id INTO root FROM chain WHERE admitted ORDER BY depth LIMIT 1;
 RETURN root;
END;
$$;
-- +goose StatementEnd
