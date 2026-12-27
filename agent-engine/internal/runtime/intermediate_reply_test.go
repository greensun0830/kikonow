package runtime

import (
	"github.com/unrealm-ai/kikonow/agent-engine/internal/pi"
	"testing"
)

func TestIntermediateReplyRequiresNativeContinuation(t *testing.T) {
	text := map[string]any{"type": "text", "text": "我先检查文件"}
	if nativeContinuesWithTool(map[string]any{"stopReason": "stop", "content": []any{text}}) {
		t.Fatal("ordinary final text was recognized as intermediate")
	}
	if !nativeContinuesWithTool(map[string]any{"stopReason": "toolUse", "content": []any{text}}) {
		t.Fatal("Pi's native continuation was missed")
	}
	if !nativeContinuesWithTool(map[string]any{"content": []any{text, map[string]any{"type": "toolCall"}}}) {
		t.Fatal("completed assistant message with a tool block was missed")
	}
	if nativeContinuesWithTool(map[string]any{"content": []any{map[string]any{"type": "thinking", "thinking": "toolCall"}}}) {
		t.Fatal("model reasoning was recognized as a typed tool call")
	}
}

func TestIntermediateReplyRemovesOnlyExactRepeatedParagraphs(t *testing.T) {
	sent := map[string]string{"已 回答。": "id"}
	if got := uniqueReplyParagraphs("已  回答。\r\n\r\n 视频已生成。\n请查收。\n", sent); got != "视频已生成。\n请查收。" {
		t.Fatalf("got %q", got)
	}
	if got := uniqueReplyParagraphs("已 回答。视频随后会发。", sent); got != "已 回答。视频随后会发。" {
		t.Fatalf("overbroad deduplication: %q", got)
	}
	if got := uniqueReplyParagraphs("已 回答。", sent); got != "" {
		t.Fatalf("exact duplicate persisted: %q", got)
	}
}

func nativeContinuesWithTool(message map[string]any) bool {
	message["role"] = "assistant"
	event, _ := pi.ProjectUpdate(pi.Update{"type": "message_end", "message": message})
	return event.ContinuesWithTool
}

func TestIMFinalCoverageSurvivesWebDedup(t *testing.T) {
	sink := &memoryEventSink{}
	writer := eventWriter{store: sink}
	principal := NewID()
	writer.turn.Input.ChannelPrincipalID = &principal
	writer.text.WriteString("progress\n\nanswer")
	writer.flushMessage("completed", true)
	writer.text.WriteString("answer")
	writer.flush("completed")
	if len(sink.events) != 1 || len(sink.parts) != 1 || sink.parts[0].Text != "answer" || sink.parts[0].Intermediate == "" {
		t.Fatal(sink)
	}
	writer.text.WriteString("answer\n\nnew")
	writer.flush("completed")
	if len(sink.events) != 2 || writer.answer != "new" || len(sink.parts) != 3 || sink.parts[1].Intermediate != sink.parts[0].Intermediate || sink.parts[2].Intermediate != "" {
		t.Fatal(sink)
	}
}
