package service

import "testing"

func TestSessionCreatedEventFilter(t *testing.T) {
	got, err := normalizeTypes("session.updated,session.created,session.created")
	if err != nil || got != "session.created,session.updated" {
		t.Fatalf("filter does not admit durable session creation event: %q %v", got, err)
	}
	if _, err = normalizeTypes("session.invented"); err == nil {
		t.Fatal("unregistered event unexpectedly accepted")
	}
}
