package main

import (
	"bufio"
	"encoding/json"
	"strings"
	"testing"
)

// TestIntegrationMCPServe drives agent-server-cli mcp as Crush does: it
// creates a sandbox, starts cx-agent on the stub backend, which writes a
// file, then sends a second turn and reads the file back.
func TestIntegrationMCPServe(t *testing.T) {
	e := e2eStart(t, cxPath(t))
	firstMessage, err := json.Marshal(toolDirective("write_file", map[string]any{"path": "/spiffs/a.txt", "content": "mcp\n"}) + "[[then]][[say written]]")
	if err != nil {
		t.Fatal(err)
	}
	requests := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"sandbox_create","arguments":{"sandbox":"work"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"run_start","arguments":{"sandbox":"work","backend":"stub","message":` + string(firstMessage) + `}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"file_read","arguments":{"sandbox":"work","path":"/spiffs/a.txt"}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"run_list","arguments":{"sandbox":"work"}}}`,
		`{"jsonrpc":"2.0","id":7,"method":"resources/list"}`,
	}, "\n") + "\n"
	out, err := e.runInput([]byte(requests), "mcp")
	if err != nil {
		t.Fatalf("agent-server-cli mcp: %v\n%s", err, out)
	}
	responses := map[float64]map[string]any{}
	scanner := bufio.NewScanner(strings.NewReader(out))
	scanner.Buffer(make([]byte, 64<<10), 1<<20)
	for scanner.Scan() {
		var response map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &response); err != nil {
			t.Fatalf("%v: %s", err, scanner.Text())
		}
		responses[response["id"].(float64)] = response
	}
	if len(responses) != 7 {
		t.Fatalf("%d responses, want 7 (the notification gets none):\n%s", len(responses), out)
	}
	toolText := func(id float64) string {
		t.Helper()
		toolResult := responses[id]["result"].(map[string]any)
		if toolResult["isError"] != nil {
			t.Fatalf("response %v is an error: %v", id, toolResult)
		}
		return toolResult["content"].([]any)[0].(map[string]any)["text"].(string)
	}
	if count := len(responses[2]["result"].(map[string]any)["tools"].([]any)); count != 12 {
		t.Fatalf("tools/list gives %d tools, want 12", count)
	}
	var answer mcpTurnAnswer
	if err := json.Unmarshal([]byte(toolText(4)), &answer); err != nil {
		t.Fatal(err)
	}
	if answer.MCPTurnAnswerState != "idle" || answer.MCPTurnAnswerTurnIndex != 1 || !strings.Contains(answer.MCPTurnAnswerText, "written") || answer.MCPTurnAnswerExitCode != 0 {
		t.Fatalf("run_start: %+v", answer)
	}
	if fileText := toolText(5); fileText != "mcp\n" {
		t.Fatalf("file_read gives %q", fileText)
	}
	if !strings.Contains(toolText(6), answer.MCPTurnAnswerRunIdentifier) {
		t.Fatalf("run_list does not list %s", answer.MCPTurnAnswerRunIdentifier)
	}
	if responses[7]["error"] == nil {
		t.Fatalf("an unknown method gives no error: %v", responses[7])
	}
}
