package main

import (
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
)

// requestBytesMost caps a model request or tool input from a run client.
const requestBytesMost = 32 << 20

// runTokenValid accepts a run token on the run client paths of its run.
func (s *server) runTokenValid(r *http.Request, token string) bool {
	rest, found := strings.CutPrefix(r.URL.Path, "/v1/runs/")
	if !found || r.Method != http.MethodPost {
		return false
	}
	id, operation, found := strings.Cut(rest, "/client/")
	if !found {
		return false
	}
	known := false
	for _, route := range api.RunClientRoutes {
		if strings.HasSuffix(route.Path, "/client/"+operation) {
			known = true
		}
	}
	if !known {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	active := s.runs[id]
	return active != nil && active.token != "" && subtle.ConstantTimeCompare([]byte(token), []byte(active.token)) == 1
}

// runClientRun finds the run of a run client request. The gate has
// checked the token; this checks that the run still has a turn.
func (s *server) runClientRun(r *http.Request) (*run, error) {
	found, err := s.runFind(r.PathValue("run"))
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if found.turn == nil {
		return nil, api.ErrorMake(api.CodeRunStateInvalid, "run %s has no turn in its process", found.record.ID)
	}
	return found, nil
}

// runClientPost answers a model request of the run: the body is the
// request the agent wrote, the answer is the status line and the reply,
// as backendstore post prints them.
func (s *server) runClientPost(w http.ResponseWriter, r *http.Request) error {
	found, err := s.runClientRun(r)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, requestBytesMost+1))
	if err != nil {
		return err
	}
	if len(body) > requestBytesMost {
		return api.ErrorMake(api.CodeTooLarge, "model request is over %d bytes", requestBytesMost)
	}
	if err := s.boundaryWait(r.Context(), found, api.BoundaryModel); err != nil {
		return err
	}
	// The images the request names are read from the sandbox here, so the
	// agent never carries their bytes (T59).
	var images []modelbackend.Image
	if modelbackend.ImageReferenceHas(body) {
		s.mu.Lock()
		sandbox := found.record.Sandbox
		s.mu.Unlock()
		resolved, read, err := modelbackend.ImageReferencesResolve(body, s.sandboxFolder(sandbox))
		if err != nil {
			w.Header().Set("Content-Type", "application/octet-stream")
			fmt.Fprintf(w, "%d\n", http.StatusBadRequest)
			_, err = w.Write(modelbackend.ImageErrorReply(err))
			return err
		}
		body, images = resolved, read
	}
	status, reply, err := s.modelExchange(found, body)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	fmt.Fprintln(w, modelbackend.ImageStatusLine(status, images))
	_, err = w.Write(reply)
	return err
}

// runClientTool runs a code tool of the run and answers what it prints.
func (s *server) runClientTool(w http.ResponseWriter, r *http.Request) error {
	found, err := s.runClientRun(r)
	if err != nil {
		return err
	}
	name := r.URL.Query().Get("name")
	input, err := io.ReadAll(io.LimitReader(r.Body, requestBytesMost+1))
	if err != nil {
		return err
	}
	if err := s.boundaryWait(r.Context(), found, api.BoundaryTool); err != nil {
		return err
	}
	output, err := s.toolRun(found, name, input)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, err = io.WriteString(w, output)
	return err
}

// runClientHead answers the net-head wrapper with the server's clock, in
// the form backendstore head prints.
func (s *server) runClientHead(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.runClientRun(r); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	_, err := fmt.Fprintf(w, "ok\n%s", time.Now().UTC().Format(http.TimeFormat))
	return err
}
