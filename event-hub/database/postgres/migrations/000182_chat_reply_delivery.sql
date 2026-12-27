-- +goose Up
-- Claims are diagnostic only. Existing leases have no reliable dispatch count.
ALTER TABLE manager_channel_deliveries
 ADD COLUMN waiting_since timestamptz,
 ADD COLUMN retry_at timestamptz,
 ADD COLUMN dispatch_retries integer NOT NULL DEFAULT 0 CHECK(dispatch_retries>=0),
 ADD COLUMN waiting_turn_id uuid REFERENCES manager_turns(id) ON DELETE CASCADE;
CREATE INDEX manager_channel_waiting_final ON manager_channel_deliveries(created_at,id) WHERE waiting_turn_id IS NOT NULL;
ALTER TABLE manager_turns ADD COLUMN channel_final_parts jsonb;
ALTER TABLE manager_inputs ADD COLUMN web_group_reply_reason text;

-- +goose Down
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT FROM manager_channel_deliveries WHERE waiting_turn_id IS NOT NULL
   OR (status IN ('pending','leased','sending') AND (dispatch_retries>0 OR waiting_since IS NOT NULL)))
 OR EXISTS (SELECT FROM manager_turns t WHERE t.channel_final_parts IS NOT NULL
   AND NOT EXISTS (SELECT FROM manager_inputs i JOIN manager_channel_inbox n ON n.input_id=i.id
     JOIN manager_channel_deliveries d ON d.inbox_id=n.id WHERE i.turn_id=t.id AND d.kind='reply')) THEN
  RAISE EXCEPTION 'Drain unresolved chat replies before downgrade';
 END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE manager_inputs DROP COLUMN web_group_reply_reason;
ALTER TABLE manager_turns DROP COLUMN channel_final_parts;
DROP INDEX manager_channel_waiting_final;
ALTER TABLE manager_channel_deliveries DROP COLUMN waiting_turn_id, DROP COLUMN dispatch_retries,
 DROP COLUMN retry_at, DROP COLUMN waiting_since;
