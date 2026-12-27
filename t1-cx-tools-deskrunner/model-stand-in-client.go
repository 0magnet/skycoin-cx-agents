package main

import (
	"bytes"
	"io"
	"net/http"

	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

// modelStandInTransport answers every request with modelstub, so the agent
// runs with no model, no key and no network.
type modelStandInTransport struct{}

// RoundTrip answers request as backendstore stub does.
func (modelStandInTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	var body []byte
	if request.Body != nil {
		var err error
		body, err = io.ReadAll(request.Body)
		_ = request.Body.Close()
		if err != nil {
			return nil, err
		}
	}
	status, reply, err := modelstub.ReplyFor(body)
	if err != nil {
		return nil, err
	}
	return &http.Response{
		Status:     http.StatusText(status),
		StatusCode: status,
		Proto:      "HTTP/1.1",
		ProtoMajor: 1,
		ProtoMinor: 1,
		Header:     http.Header{"Content-Type": {"application/json"}},
		Body:       io.NopCloser(bytes.NewReader(reply)),
		Request:    request,
	}, nil
}
