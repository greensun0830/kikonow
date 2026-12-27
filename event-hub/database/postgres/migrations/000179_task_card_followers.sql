-- +goose Up
ALTER TABLE manager_tasks
 ADD COLUMN card_creator_user_id uuid REFERENCES platform_accounts(id),
 ADD COLUMN card_creator_principal_id uuid,
 ADD FOREIGN KEY (workspace_id,card_creator_principal_id) REFERENCES manager_channel_principals(workspace_id,id),
 ADD CONSTRAINT manager_card_single_creator CHECK (num_nonnulls(card_creator_user_id,card_creator_principal_id)<=1);

-- Only original, authenticated private inputs prove an owner without changing
-- group disclosure. Never infer a historical audience from today's settings.
UPDATE manager_tasks k SET card_creator_user_id=i.submitted_by, card_creator_principal_id=i.channel_principal_id
 FROM manager_inputs i JOIN manager_sessions s ON s.id=i.session_id JOIN manager_conversations c ON c.id=s.conversation_id
 WHERE k.card_title IS NOT NULL AND i.id=k.source_chat_input_id AND s.id=k.source_chat_session_id
 AND i.workspace_id=k.workspace_id AND i.source_kind='user' AND NOT c.workspace_mcp
 AND c.web_group_id IS NULL AND c.channel_chat_type IS DISTINCT FROM 'group';

CREATE TABLE manager_task_card_followers (
 workspace_id uuid NOT NULL,
 task_id uuid NOT NULL,
 kind text NOT NULL CHECK (kind IN ('user','principal','web_group','channel_group')),
 subject_id uuid NOT NULL,
 group_epoch bigint NOT NULL DEFAULT 0,
 PRIMARY KEY(task_id,kind,subject_id),
 FOREIGN KEY(workspace_id,task_id) REFERENCES manager_tasks(workspace_id,id) ON DELETE CASCADE,
 CHECK (CASE WHEN kind='web_group' THEN group_epoch>0 ELSE group_epoch=0 END)
);
CREATE INDEX manager_card_following ON manager_task_card_followers(workspace_id,kind,subject_id,task_id);

-- Web groups are shared across employees. A channel conversation already
-- pins binding, tenant, identity epoch and topic.
-- +goose StatementBegin
CREATE FUNCTION manager_card_group_follows(card uuid,c manager_conversations) RETURNS boolean
LANGUAGE sql STABLE AS $$
 SELECT EXISTS(SELECT FROM manager_task_card_followers f WHERE f.task_id=card AND f.workspace_id=c.workspace_id
 AND ((f.kind='web_group' AND f.subject_id=c.web_group_id AND f.group_epoch=c.web_group_epoch)
 OR (f.kind='channel_group' AND c.channel_chat_type='group' AND f.subject_id=c.id)))
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_web_task_card_can_comment(card uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS (SELECT FROM manager_tasks k
 JOIN platform_members m ON m.workspace_id=k.workspace_id AND m.user_id=actor AND m.status='active'
 JOIN platform_accounts a ON a.id=m.user_id AND a.mcp_workspace_id IS NULL
 WHERE k.id=card AND k.card_title IS NOT NULL AND k.planning_state='started'
 AND (k.card_creator_user_id=actor OR platform_can_manage_agent(k.workspace_id,k.agent_id,actor)
 OR EXISTS(SELECT FROM manager_inputs i WHERE i.id=k.source_chat_input_id AND i.session_id=k.source_chat_session_id
 AND i.workspace_id=k.workspace_id AND i.source_kind='user' AND i.channel_principal_id IS NULL AND i.submitted_by=actor)));
$$;
-- +goose StatementEnd

-- A creator supplement is not a second signed event. Keep the original
-- event-to-input proof unchanged, and validate that proof on the same live
-- execution before admitting a Manager-created control input.
ALTER FUNCTION manager_trigger_input_allowed(uuid) RENAME TO manager_trigger_event_input_allowed;
-- +goose StatementBegin
CREATE FUNCTION manager_trigger_input_allowed(input_id uuid) RETURNS boolean
 LANGUAGE sql STABLE AS $$
 SELECT manager_trigger_event_input_allowed($1) OR EXISTS(
  SELECT FROM manager_inputs i JOIN manager_sessions s ON s.id=i.session_id
  JOIN manager_tasks k ON k.id=s.task_id AND k.workspace_id=i.workspace_id
  JOIN manager_inputs original ON original.id=s.initial_input_id AND original.session_id=s.id
  JOIN manager_task_card_inputs b ON b.input_id=i.id AND b.task_id=k.id AND b.edition=k.card_edition
  JOIN manager_task_card_editions ed ON ed.task_id=k.id AND ed.edition=b.edition
  JOIN platform_members m ON m.workspace_id=k.workspace_id AND m.user_id=k.card_creator_user_id
  WHERE i.id=$1 AND i.card_control_supplement AND i.focus_task_id=k.id AND i.source_kind='system'
   AND s.mode='task' AND s.card_released_at IS NULL AND s.stop_revision=s.applied_stop_revision
   AND i.trigger_event_id=original.trigger_event_id AND i.admission_epoch=original.admission_epoch
   AND m.status='active' AND ed.state<>'stopped' AND i.status NOT IN ('canceled','rejected')
   AND manager_trigger_event_input_allowed(original.id))
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION manager_trigger_input_allowed(uuid);
ALTER FUNCTION manager_trigger_event_input_allowed(uuid) RENAME TO manager_trigger_input_allowed;
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION manager_web_task_card_can_comment(card uuid, actor uuid) RETURNS boolean
    LANGUAGE sql STABLE
    AS $$
 SELECT EXISTS (SELECT FROM manager_tasks k
 JOIN platform_members m ON m.workspace_id=k.workspace_id AND m.user_id=actor AND m.status='active'
 JOIN platform_accounts a ON a.id=m.user_id AND a.mcp_workspace_id IS NULL
 WHERE k.id=card AND k.card_title IS NOT NULL AND k.planning_state='started'
 AND (platform_can_manage_agent(k.workspace_id,k.agent_id,actor)
 OR EXISTS(SELECT FROM manager_inputs i WHERE i.id=k.source_chat_input_id AND i.session_id=k.source_chat_session_id
 AND i.workspace_id=k.workspace_id AND i.source_kind='user' AND i.channel_principal_id IS NULL AND i.submitted_by=actor)));
$$;
-- +goose StatementEnd
DROP FUNCTION manager_card_group_follows(uuid,manager_conversations);
DROP TABLE manager_task_card_followers;
ALTER TABLE manager_tasks DROP COLUMN card_creator_user_id, DROP COLUMN card_creator_principal_id;
