-- +goose Up
-- Existing rows have already rendered the speaker in text. New Web group
-- rows store the trusted labels separately from the 65,536-character body.
ALTER TABLE manager_inputs ADD COLUMN web_group_prefix text;
ALTER TABLE manager_web_group_inbox ADD COLUMN retry_at timestamptz;

-- Count transient deferrals separately from permanent processing failures.
ALTER TABLE manager_channel_inbox
 ADD COLUMN deferred_count integer NOT NULL DEFAULT 0 CHECK (deferred_count>=0),
 ADD COLUMN first_deferred_at timestamptz;

-- Evidence scoped to the Turn which started the native client, before prompt.
-- Legacy unresolved sessions have no evidence and are never guessed.
ALTER TABLE manager_turns ADD COLUMN pending_native_id text;

-- +goose Down
-- Stop both writers first. Never truncate accepted messages or discard the
-- only evidence of an unresolved identity on rollback.
-- +goose StatementBegin
DO $$
BEGIN
 IF EXISTS (SELECT FROM manager_turns WHERE pending_native_id IS NOT NULL)
 OR EXISTS (SELECT FROM manager_inputs WHERE length(web_group_prefix||text)>65536) THEN
   RAISE EXCEPTION 'resolve pending native identities and oversized Web group inputs before rollback';
 END IF;
END $$;
-- +goose StatementEnd
UPDATE manager_inputs SET text=web_group_prefix||text WHERE web_group_prefix IS NOT NULL;
ALTER TABLE manager_turns DROP COLUMN pending_native_id;
ALTER TABLE manager_channel_inbox DROP COLUMN first_deferred_at, DROP COLUMN deferred_count;
ALTER TABLE manager_web_group_inbox DROP COLUMN retry_at;
ALTER TABLE manager_inputs DROP COLUMN web_group_prefix;
