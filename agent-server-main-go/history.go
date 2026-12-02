package main

import (
	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// historyLevel is the history setting of a sandbox.
func (s *server) historyLevel(sandbox string) string {
	found, err := s.sandboxSettingsRead(sandbox)
	if err != nil {
		return api.HistoryOff
	}
	return found.get("history")
}

// historyTurnStart takes the snapshot of spiffs/ before turn n. History
// off takes none, so a checkpoint of it cannot put the folder back.
func (s *server) historyTurnStart(info api.Run, n int) (string, error) {
	if s.historyLevel(info.Sandbox) == api.HistoryOff {
		return "", nil
	}
	return s.snapshotTake(info.Sandbox)
}

// historyTurnEnd takes the snapshot of spiffs/ after turn n.
func (s *server) historyTurnEnd(info api.Run, n int, startSnapshot string) (string, error) {
	if s.historyLevel(info.Sandbox) == api.HistoryOff {
		return "", nil
	}
	return s.snapshotTake(info.Sandbox)
}
