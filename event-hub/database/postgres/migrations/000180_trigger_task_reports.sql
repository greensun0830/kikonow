-- +goose Up
-- A single execution can report once to each authorized group chat.
ALTER TABLE manager_task_reports
 DROP CONSTRAINT manager_task_reports_source_input_id_key,
 DROP CONSTRAINT manager_task_reports_source_turn_id_key,
 ADD CONSTRAINT manager_report_input_chat UNIQUE(source_input_id,target_session_id),
 ADD CONSTRAINT manager_report_turn_chat UNIQUE(source_turn_id,target_session_id);

ALTER TABLE manager_trigger_notifications
 DROP CONSTRAINT manager_trigger_notifications_status_check,
 ADD CONSTRAINT manager_trigger_notifications_status_check CHECK
 (status IN ('reporting','pending','leased','sending','accepted','sent','failed','unknown','cancelled'));
CREATE INDEX manager_trigger_reports_waiting ON manager_trigger_notifications(created_at,id) WHERE status='reporting';

ALTER TABLE manager_inputs DROP CONSTRAINT manager_notification_context_only,
 ADD CONSTRAINT manager_notification_context_only CHECK (notification_id IS NULL OR
 (delivery_mode='queue' AND ((NOT trigger_agent_loop AND report_id IS NULL) OR
 (trigger_agent_loop AND source_kind='task_report' AND report_id IS NOT NULL))));
CREATE UNIQUE INDEX manager_trigger_report_input ON manager_inputs(notification_id)
 WHERE notification_id IS NOT NULL AND source_kind='task_report';

-- A report carries the destination grant, never an impersonated group member.
-- The runtime uses this check for admission, turn start and harness credentials.
ALTER FUNCTION manager_input_actor_allowed(uuid) RENAME TO manager_input_actor_before_trigger_reports;
-- +goose StatementBegin
CREATE FUNCTION manager_input_actor_allowed(input_id uuid) RETURNS boolean LANGUAGE sql STABLE AS $$
 SELECT CASE WHEN i.notification_id IS NOT NULL AND i.source_kind='task_report' THEN EXISTS(
  SELECT FROM manager_trigger_notifications n
  JOIN manager_task_reports r ON r.id=i.report_id AND r.source_input_id=n.source_input_id
  JOIN manager_sessions s ON s.id=i.session_id AND s.mode='chat' AND s.conversation_id=n.conversation_id
  JOIN manager_conversations c ON c.id=s.conversation_id AND c.workspace_id=i.workspace_id AND c.agent_id=s.agent_id
  JOIN platform_agents a ON a.id=c.agent_id AND a.enabled AND a.admission_epoch=i.admission_epoch
  JOIN manager_triggers t ON t.id=n.trigger_id AND t.workspace_id=c.workspace_id AND t.agent_id=c.agent_id
  JOIN manager_tasks k ON k.id=n.task_id AND k.workspace_id=c.workspace_id AND k.trigger_id=t.id
  LEFT JOIN platform_channel_bindings b ON b.id=c.channel_binding_id
  WHERE n.id=i.notification_id AND n.context_input_id=i.id AND n.status='reporting'
   AND r.target_session_id=s.id AND r.target_input_id=i.id AND r.status='admitted'
   AND r.workspace_id=i.workspace_id AND s.lifecycle='active' AND c.lifecycle='active'
   AND t.enabled AND n.trigger_version BETWEEN t.min_execution_version AND t.version
   AND ((k.card_creator_user_id IS NULL AND k.card_creator_principal_id IS NULL) OR manager_card_group_follows(k.id,c))
   AND ((c.web_group_id IS NOT NULL AND c.web_group_id::text=n.target->>'web_group_id'
     AND EXISTS(SELECT FROM platform_web_groups g JOIN platform_web_group_agents ga ON ga.group_id=g.id
      WHERE g.id=c.web_group_id AND g.status='active' AND ga.status='active' AND ga.agent_id=c.agent_id
      AND g.admission_epoch=c.web_group_epoch AND ga.admission_epoch=c.web_group_agent_epoch
      AND g.admission_epoch::text=n.target->>'group_epoch' AND ga.admission_epoch::text=n.target->>'agent_epoch'))
    OR (c.channel_chat_type='group' AND b.enabled AND b.agent_id=a.id AND b.identity_epoch=c.channel_identity_epoch
     AND b.external_tenant_id=c.channel_tenant_id AND b.external_tenant_id=n.target->>'tenant_id'
     AND b.id::text=n.target->>'binding_id' AND b.identity_epoch::text=n.target->>'identity_epoch'
     AND c.external_chat_id=n.target->>'chat_id' AND c.channel_thread_id=''
     AND (b.provider='feishu' OR b.identity_verified_generation=b.connection_generation)
     AND manager_channel_group_allowed(b.id,b.identity_epoch,c.channel_tenant_id,c.external_chat_id,'')))
 ) ELSE manager_input_actor_before_trigger_reports(i.id) END FROM manager_inputs i WHERE i.id=$1
$$;
-- +goose StatementEnd

-- +goose Down
-- Refuse rollback over already-admitted reports. Never turn a queued report
-- into a directly sendable notification or discard a group's delivery history.
DROP FUNCTION manager_input_actor_allowed(uuid);
ALTER FUNCTION manager_input_actor_before_trigger_reports(uuid) RENAME TO manager_input_actor_allowed;
DROP INDEX manager_trigger_report_input;
ALTER TABLE manager_inputs DROP CONSTRAINT manager_notification_context_only,
 ADD CONSTRAINT manager_notification_context_only CHECK (notification_id IS NULL OR
 (NOT trigger_agent_loop AND report_id IS NULL AND delivery_mode='queue'));
DROP INDEX manager_trigger_reports_waiting;
ALTER TABLE manager_trigger_notifications
 DROP CONSTRAINT manager_trigger_notifications_status_check,
 ADD CONSTRAINT manager_trigger_notifications_status_check CHECK
 (status IN ('pending','leased','sending','accepted','sent','failed','unknown','cancelled'));
ALTER TABLE manager_task_reports
 DROP CONSTRAINT manager_report_input_chat, DROP CONSTRAINT manager_report_turn_chat,
 ADD CONSTRAINT manager_task_reports_source_input_id_key UNIQUE(source_input_id),
 ADD CONSTRAINT manager_task_reports_source_turn_id_key UNIQUE(source_turn_id);
