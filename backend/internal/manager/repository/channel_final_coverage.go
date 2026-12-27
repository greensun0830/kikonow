package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

type finalSegment struct {
	After int64 `json:"after"`
	Parts []struct {
		Text         string `json:"text"`
		Intermediate string `json:"intermediate"`
	} `json:"parts"`
}
type earlyDelivery struct {
	Status      string
	Retries     int
	Recoverable bool
}
type finalCoverage struct {
	Segments []finalSegment
	Early    map[string]earlyDelivery
	stopped  bool
}

// Only a delivery anchored to the same conversation, speaker and topic can
// cover this final. Do not infer coverage from matching prose alone.
func (s *Store) channelCoverage(ctx context.Context, v finalChannelReply) (finalCoverage, error) {
	c := finalCoverage{Early: make(map[string]earlyDelivery)}
	if v.turn != "completed" {
		return c, nil
	}
	var raw []byte
	err := s.DB.QueryRowContext(ctx, `SELECT t.channel_final_parts,
 i.seq<=s.stop_input_seq OR s.lifecycle<>'active' OR conv.lifecycle<>'active'
 FROM manager_turns t JOIN manager_sessions s ON s.id=t.session_id JOIN manager_inputs i ON i.id=t.input_id
 JOIN manager_conversations conv ON conv.id=s.conversation_id WHERE t.id=$1 AND t.session_id=$2`, v.turnID, v.sessionID).Scan(&raw, &c.stopped)
	if err != nil {
		return c, err
	}
	if len(raw) > 0 {
		if err = json.Unmarshal(raw, &c.Segments); err != nil {
			return c, err
		}
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT d.id,d.status,d.dispatch_retries,
 d.status='failed' AND d.accepted_at IS NULL AND d.provider_request_id IS NULL AND d.provider_message_id IS NULL
 AND d.dispatch_retries<$4 AND COALESCE(d.error_code,'') NOT IN ('delivery_connection_unavailable','delivery_attempts_exhausted')
 AND (d.authorized_at IS NULL OR EXISTS(SELECT FROM manager_channel_delivery_receipts r
   WHERE r.delivery_id=d.id AND r.attempt_token=d.lease_token AND r.authorization_current
   AND r.receipt->>'evidence_type'='not_dispatched' AND r.receipt->>'status'='failed'
   AND r.receipt->>'error_code' IN ('binding_unavailable_before_send','cancelled_before_send','send_cancelled','wecom_session_unavailable','wecom_send_busy','dingtalk_authentication_failed','thread_reply_source_unavailable')))
 FROM manager_session_events e
 JOIN manager_channel_deliveries d ON d.id=(e.event->>'message_id')::uuid AND d.kind='chat_intermediate:'||d.id::text
 JOIN manager_channel_inbox src ON src.id=d.inbox_id AND src.input_id::text=e.event->>'input_id'
 JOIN manager_channel_inbox dest ON dest.id=$3
 WHERE e.session_id=$1 AND e.event->>'turn_id'=$2 AND e.event->>'source_kind'='chat_intermediate'
 AND (src.binding_id,src.connection_generation,src.identity_epoch,src.conversation_id,src.principal_id,src.external_tenant_id,src.external_chat_id,src.chat_type,src.thread_id)
 =(dest.binding_id,dest.connection_generation,dest.identity_epoch,dest.conversation_id,dest.principal_id,dest.external_tenant_id,dest.external_chat_id,dest.chat_type,dest.thread_id)`, v.sessionID, v.turnID, v.id, maxTextDeliveryRetries)
	if err != nil {
		return c, err
	}
	defer func() { _ = rows.Close() }() //nolint:errcheck // Iteration errors checked below.
	for rows.Next() {
		var id string
		var d earlyDelivery
		if err = rows.Scan(&id, &d.Status, &d.Retries, &d.Recoverable); err != nil {
			return c, err
		}
		c.Early[id] = d
	}
	return c, rows.Err()
}

type finalProjection struct {
	text, format, state, reason string
	wait                        any
	retries                     int
}

func (c finalCoverage) project(v finalChannelReply, texts []string) finalProjection {
	out := finalProjection{state: "pending"}
	if c.stopped && (len(c.Segments) > 0 || len(c.Early) > 0) {
		return finalProjection{state: "cancelled", format: "text", reason: "session_stopped"}
	}
	var waiting, uncertain, covered, failed bool
	for _, segment := range c.Segments {
		var parts []string
		for _, p := range segment.Parts {
			if p.Intermediate != "" {
				d := c.Early[p.Intermediate]
				switch d.Status {
				case "pending", "leased", "sending":
					waiting = true
					continue
				case "sent":
					covered = true
					continue
				case "unknown", "accepted":
					uncertain = true
					continue
				case "failed":
					if !d.Recoverable {
						failed = true
						continue
					}
					out.retries = max(out.retries, d.Retries+1)
				default:
					failed = true
					continue
				}
			}
			parts = append(parts, p.Text)
		}
		if len(parts) > 0 {
			texts = append(texts, strings.Join(parts, "\n\n"))
		}
	}
	// With no formal text, wait until progress is known before selecting
	// the empty-answer notice. Never copy a progress message as a conclusion.
	empty := strings.TrimSpace(strings.Join(texts, "\n")) == ""
	if empty && len(c.Segments) == 0 {
		for _, d := range c.Early {
			switch d.Status {
			case "pending", "leased", "sending":
				waiting = true
			case "sent":
				covered = true
			case "unknown", "accepted":
				uncertain = true
			}
		}
	}
	switch {
	case waiting:
		out.wait = v.turnID
		out.reason = "awaiting_intermediate"
		out.format = "text"
	case empty && uncertain:
		out.state, out.reason, out.format, out.wait = "unknown", "intermediate_unconfirmed", "text", v.turnID
	case empty && failed:
		out.state, out.reason, out.format = "failed", "intermediate_delivery_failed", "text"
	case empty && covered:
		out.state, out.reason, out.format = "cancelled", "already_delivered", "text"
	default:
		out.text, out.format = channelReplyContent(v.provider, v.status, v.turn, texts)
		if failed {
			out.reason = "intermediate_delivery_failed"
		}
	}
	return out
}

// Reserve the pending row's original FIFO position until all relevant sends
// settle. Accepted/unknown outcomes release the lane but can still be audited.
func (s *Store) resolveWaitingReplies(ctx context.Context) error {
	return s.resolveWaitingFor(ctx, "")
}
func (s *Store) resolveWaitingFor(ctx context.Context, inbox string) error {
	rows, err := s.DB.QueryContext(ctx, `SELECT n.id,n.binding_id,n.connection_generation,n.input_id,t.input_id,i.status,t.status,b.provider,t.session_id,t.id
 FROM manager_channel_deliveries d JOIN manager_channel_inbox n ON n.id=d.inbox_id
 JOIN manager_turns t ON t.id=d.waiting_turn_id JOIN manager_inputs i ON i.id=t.input_id
 JOIN platform_channel_bindings b ON b.id=n.binding_id
 WHERE d.waiting_turn_id IS NOT NULL AND ($1='' OR t.id=(SELECT i.turn_id FROM manager_channel_inbox src
 JOIN manager_inputs i ON i.id=src.input_id WHERE src.id=NULLIF($1,'')::uuid)) AND d.status IN ('pending','unknown') AND NOT EXISTS(
 SELECT FROM manager_inputs x JOIN manager_channel_inbox a ON a.input_id=x.id
 JOIN manager_channel_deliveries p ON p.inbox_id=a.id AND p.kind LIKE 'chat_intermediate:%'
 WHERE x.session_id=t.session_id AND x.turn_id=t.id AND (p.status IN ('pending','leased','sending')
 OR (d.status='unknown' AND p.status IN ('accepted','unknown'))))
 ORDER BY d.created_at,d.id LIMIT 50`, inbox)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }() //nolint:errcheck // Explicit close below.
	var items []finalChannelReply
	for rows.Next() {
		var v finalChannelReply
		if err = rows.Scan(&v.id, &v.binding, &v.generation, &v.input, &v.rootInput, &v.status, &v.turn, &v.provider, &v.sessionID, &v.turnID); err != nil {
			return err
		}
		items = append(items, v)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	if err = rows.Close(); err != nil {
		return err
	}
	var result error
	for _, v := range items {
		if ctx.Err() != nil {
			return errors.Join(result, ctx.Err())
		}
		if err = runChannelMaterializationItem(ctx, func(step context.Context) error {
			return s.materializeFinalChannelReply(step, v)
		}); err != nil {
			result = errors.Join(result, err)
		}
	}
	return result
}
