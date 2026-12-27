package repository

import "testing"

func TestChannelFinalPrivateEvidence(t *testing.T) {
	db, s, w := triggerFixture(t)
	ctx := t.Context()
	triggerInsert(t, db, fixtureID(20), 1, true, "user")
	turn, err := s.Claim(ctx, w, fixtureID(30))
	if err != nil || turn == nil {
		t.Fatal(turn, err)
	}
	parts := []ChannelParagraph{{Text: "private-coverage", Intermediate: fixtureID(40)}}
	if err = s.ChannelFinal(ctx, w, *turn, nil, parts); err != nil {
		t.Fatal(err)
	}
	fields := map[string]any{"message_id": fixtureID(41), "status": "completed", "content": []any{map[string]string{"type": "text", "text": "new"}}}
	if err = s.ChannelFinal(ctx, w, *turn, fields, append(parts, ChannelParagraph{Text: "new"})); err != nil {
		t.Fatal(err)
	}
	var ok bool
	if err = db.QueryRow(`SELECT jsonb_array_length(channel_final_parts)=2 AND
 (SELECT count(*)=1 AND bool_and(event::text NOT LIKE '%private-coverage%') FROM manager_session_events WHERE event->>'type'='agent.message') FROM manager_turns WHERE id=$1`, turn.ID).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
