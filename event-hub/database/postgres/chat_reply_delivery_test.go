package postgres

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/unrealm-ai/kikonow/event-hub/internal/testpg"
)

func TestChatDeliveryMigrationSeparatesLegacyClaims(t *testing.T) {
	_, db := testpg.New(t)
	c, ctx := borrowed(t, db)
	const name = "000182_chat_reply_delivery.sql"
	body, err := fs.ReadFile(Files(), name)
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{
		"000001_fixture.sql": {Data: []byte(`-- +goose Up
 CREATE TABLE manager_turns(id uuid PRIMARY KEY);
 CREATE TABLE manager_inputs(id uuid PRIMARY KEY,turn_id uuid);
 CREATE TABLE manager_channel_inbox(id uuid PRIMARY KEY,input_id uuid);
 CREATE TABLE manager_channel_deliveries(id uuid PRIMARY KEY,inbox_id uuid,kind text,created_at timestamptz,status text,attempts integer);
 INSERT INTO manager_channel_deliveries VALUES(gen_random_uuid(),gen_random_uuid(),'reply',now(),'leased',8);
 INSERT INTO manager_turns VALUES(gen_random_uuid());
 `)},
		name: {Data: body},
	}
	for range 2 {
		if err = Migrate(ctx, c, files, quiet()); err != nil {
			t.Fatal(err)
		}
	}
	var ok bool
	if err = c.QueryRowContext(ctx, `SELECT dispatch_retries=0 AND attempts=8 AND waiting_since IS NULL AND status='leased' FROM manager_channel_deliveries`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
	_, down, found := strings.Cut(string(body), "-- +goose Down")
	if !found {
		t.Fatal("missing downgrade")
	}
	if _, err = c.ExecContext(ctx, `UPDATE manager_channel_deliveries SET waiting_turn_id=(SELECT id FROM manager_turns)`); err != nil {
		t.Fatal(err)
	}
	if _, err = c.ExecContext(ctx, down); err == nil {
		t.Fatal("lost pending evidence")
	}
	if _, err = c.ExecContext(ctx, `UPDATE manager_channel_deliveries SET waiting_turn_id=NULL,status='sent'`); err != nil {
		t.Fatal(err)
	}
	if _, err = c.ExecContext(ctx, down); err != nil {
		t.Fatal(err)
	}
}
