package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWecomContactPermissionCacheDeduplicatesAndExpires(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var cache wecomContactPermissionCache
	key := wecomContactPermissionKey{id: "binding", generation: 1, revision: 1}
	var calls atomic.Int32
	release := make(chan struct{})
	started := make(chan struct{}, 2)
	probe := func() WecomContactPermission {
		calls.Add(1)
		started <- struct{}{}
		select {
		case <-ctx.Done():
		case <-release:
		}
		return WecomContactPermission{Status: "unavailable"}
	}
	done := make(chan error, 2)
	run := func() {
		v, err := cache.get(ctx, key, probe)
		if v.Status != "unavailable" && err == nil {
			err = Fail("test_outcome", 500, "unexpected outcome")
		}
		done <- err
	}
	go run()
	select {
	case <-started:
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	go run()
	close(release)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("duplicate provider call")
	}
	cache.mu.Lock()
	ttl := time.Until(cache.entries[key].expiry)
	cache.entries[key].expiry = time.Time{}
	cache.mu.Unlock()
	if ttl <= 0 || ttl > 5*time.Second {
		t.Fatalf("transient retry delay = %v", ttl)
	}
	if _, err := cache.get(ctx, key, probe); err != nil || calls.Load() != 2 {
		t.Fatal("expired outcome was not retried", err)
	}
}

type contactObservationStore struct {
	WecomPermissionHealthStore
	writes []WecomPermissionObservation
	err    error
}

func (s *contactObservationStore) Observe(_ context.Context, v WecomPermissionObservation) error {
	s.writes = append(s.writes, v)
	return s.err
}

func TestWecomContactPermissionObservationFailure(t *testing.T) {
	var logs bytes.Buffer
	store := &contactObservationStore{}
	s := WecomContactsService{PermissionHealth: store, Logger: slog.New(slog.NewJSONHandler(&logs, nil))}
	b := ChannelBinding{ID: "11111111-1111-4111-8111-111111111111", Generation: 2, Revision: 5}
	expired := Fail("wecom_contacts_authorization_expired", 502, "private provider detail")
	s.observeContactPermission(t.Context(), b, Fail("wecom_contacts_authorization_denied", 502, "resource-specific denial"))
	if len(store.writes) != 0 {
		t.Fatal("resource-specific denial was recorded as a general failure")
	}
	s.observeContactPermission(t.Context(), b, expired)
	if logs.Len() != 0 {
		t.Fatalf("unexpected log on success: %s", logs.String())
	}

	store.err = errors.New("private storage detail")
	s.observeContactPermission(t.Context(), b, expired)
	want := WecomPermissionObservation{BindingID: b.ID, Generation: 2, Revision: 5, Capability: "contacts", ProviderCode: 850003}
	if len(store.writes) != 2 || store.writes[0] != want || store.writes[1] != want {
		t.Fatalf("unexpected writes: %+v", store.writes)
	}
	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatalf("missing or malformed observation warning: %v", err)
	}
	if entry["level"] != "WARN" || entry["event"] != "wecom.permission_observation_failed" || entry["binding_id"] != b.ID || entry["capability"] != "contacts" {
		t.Fatalf("unexpected observation warning: %s", logs.String())
	}
	if strings.Contains(logs.String(), "private") {
		t.Fatal("observation warning exposed raw errors")
	}
}
