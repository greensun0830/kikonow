package postgres

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/unrealm-ai/kikonow/event-hub/internal/testpg"
)

func TestMainChatRecoveryUpgradePreservesExistingWork(t *testing.T) {
	_, db := testpg.New(t)
	c, ctx := borrowed(t, db)
	const name = "000181_main_chat_recovery.sql"
	body, err := fs.ReadFile(Files(), name)
	if err != nil {
		t.Fatal(err)
	}
	files := fstest.MapFS{
		"000001_fixture.sql": {Data: []byte(`-- +goose Up
CREATE TABLE manager_inputs (id integer PRIMARY KEY,text text NOT NULL CHECK(length(text)<=65536));
CREATE TABLE manager_web_group_inbox (id integer PRIMARY KEY,status text NOT NULL);
CREATE TABLE manager_channel_inbox (id integer PRIMARY KEY,process_attempts integer NOT NULL);
CREATE TABLE manager_turns (id integer PRIMARY KEY);
INSERT INTO manager_inputs VALUES(1,'[speaker=a]old');
INSERT INTO manager_web_group_inbox VALUES(1,'pending');
INSERT INTO manager_channel_inbox VALUES(1,3);
INSERT INTO manager_turns VALUES(1);
`)},
		name: {Data: body},
	}
	for range 2 {
		if err = Migrate(ctx, c, files, quiet()); err != nil {
			t.Fatal(err)
		}
	}
	var ok bool
	if err = c.QueryRowContext(ctx, `SELECT i.web_group_prefix IS NULL AND i.text='[speaker=a]old' AND g.status='pending' AND g.retry_at IS NULL
 AND n.process_attempts=3 AND n.deferred_count=0 AND n.first_deferred_at IS NULL AND t.pending_native_id IS NULL
 FROM manager_inputs i,manager_web_group_inbox g,manager_channel_inbox n,manager_turns t`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
	_, down, found := strings.Cut(string(body), "-- +goose Down")
	if !found {
		t.Fatal("missing downgrade")
	}
	exec := func(q string) {
		t.Helper()
		if _, e := c.ExecContext(ctx, q); e != nil {
			t.Fatal(e)
		}
	}
	exec(`INSERT INTO manager_inputs VALUES(2,repeat('界',65536),'[speaker=b]')`)
	if _, err = c.ExecContext(ctx, down); err == nil {
		t.Fatal("downgrade allowed truncation")
	}
	exec(`UPDATE manager_inputs SET text='new' WHERE id=2; UPDATE manager_turns SET pending_native_id='pending'`)
	if _, err = c.ExecContext(ctx, down); err == nil {
		t.Fatal("downgrade discarded native identity evidence")
	}
	exec(`UPDATE manager_turns SET pending_native_id=NULL`)
	exec(down)
	if err = c.QueryRowContext(ctx, `SELECT text='[speaker=b]new' FROM manager_inputs WHERE id=2`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
