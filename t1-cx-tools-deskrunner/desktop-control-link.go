package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// The files of the desktop folder. The desktop reads the request and writes
// the answer.
const (
	desktopRequestFileName = "request.json"
	desktopAnswerFileName  = "answer.json"
)

// desktopAnswerPollMilliseconds is the time between two looks at the answer.
const desktopAnswerPollMilliseconds = 20

// desktopRequest is one call of the desktop tool, numbered from 1. The
// input is the JSON object that the model sent, not checked here.
type desktopRequest struct {
	RequestIndex int             `json:"number"`
	RequestInput json.RawMessage `json:"input"`
}

// desktopAnswer is the answer to the request with the same number.
type desktopAnswer struct {
	AnswerIndex int    `json:"number"`
	AnswerText  string `json:"text"`
}

// desktopControlLink carries the calls of the desktop tool to a desktop
// through two files in linkFolder, which both programs can reach.
type desktopControlLink struct {
	linkFolder       string
	linkRequestIndex int
}

// desktopControlLinkMake removes the files of an earlier run from folder.
func desktopControlLinkMake(folder string) (*desktopControlLink, error) {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return nil, err
	}
	for _, fileName := range []string{desktopRequestFileName, desktopAnswerFileName} {
		if err := os.Remove(filepath.Join(folder, fileName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	return &desktopControlLink{linkFolder: folder}, nil
}

// CodeToolRun writes the request and waits for its answer. It waits without
// a limit, since the desktop may ask a person first.
func (link *desktopControlLink) CodeToolRun(toolName string, toolInputJSONText []byte) (string, error) {
	if toolName != "desktop" {
		return "", fmt.Errorf("the desktop has no tool %q", toolName)
	}
	link.linkRequestIndex++
	request, err := json.Marshal(desktopRequest{RequestIndex: link.linkRequestIndex, RequestInput: toolInputJSONText})
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(link.linkFolder, desktopRequestFileName), request, 0o644); err != nil {
		return "", err
	}
	for {
		// A file that is written at this moment is no whole JSON text yet.
		var answer desktopAnswer
		answerJSONText, err := os.ReadFile(filepath.Join(link.linkFolder, desktopAnswerFileName))
		if err == nil && json.Unmarshal(answerJSONText, &answer) == nil && answer.AnswerIndex == link.linkRequestIndex {
			return answer.AnswerText, nil
		}
		time.Sleep(desktopAnswerPollMilliseconds * time.Millisecond)
	}
}
