package agentserverapi

import (
	"io"
	"net/url"
	"strconv"
	"time"
)

// Run states. A run is one conversation of one agent in one sandbox, a
// turn one message and the agent's work on it, one cx process.
const (
	RunStateStarting     = "starting"
	RunStateRunning      = "running"
	RunStateIdle         = "idle"
	RunStatePausing      = "pausing"
	RunStatePaused       = "paused"
	RunStateCheckpointed = "checkpointed"
	RunStateStopping     = "stopping"
	RunStateStopped      = "stopped"
	RunStateFinished     = "finished"
	RunStateFailed       = "failed"
	RunStateImported     = "imported"
)

// Run modes, cache modes and the reasons of a state.
const (
	ModeRecord        = "record"
	ModeLive          = "live"
	ModeReplay        = "replay"
	CacheUse          = "use"
	CacheRefresh      = "refresh"
	CacheOff          = "off"
	ReasonUser        = "user"
	ReasonCostLimit   = "cost_limit"
	ReasonHoldLimit   = "hold_limit"
	ReasonServerStop  = "server_stop"
	ReasonTurnFailed  = "turn_failed"
	ReasonWallLimit   = "wall_limit"
	BoundaryModel     = "model"
	BoundaryTool      = "tool"
	BoundaryTurn      = "turn"
	ExecutorAuto      = "auto"
	ExecutorOld       = "old"
	ExecutorVM        = "vm"
	ExecutorWasm      = "wasm"
	BackendStub       = "stub"
	MaxCostUSDDefault = 1.0
	WallSecondsMost   = 600
)

// RunActive says whether a run in this state has, or may soon have, a
// process.
func RunActive(state string) bool {
	switch state {
	case RunStateStarting, RunStateRunning, RunStatePausing, RunStatePaused, RunStateStopping:
		return true
	}
	return false
}

// RunStart is the request of POST /v1/runs.
type RunStart struct {
	Sandbox        string   `json:"sandbox"`
	Agent          string   `json:"agent"`
	Message        string   `json:"message"`
	Mode           string   `json:"mode,omitempty"`
	Backend        string   `json:"backend,omitempty"`
	Model          string   `json:"model,omitempty"`
	CodeTools      []string `json:"code_tools,omitempty"`
	Executor       string   `json:"executor,omitempty"`
	Cache          string   `json:"cache,omitempty"`
	MaxCostUSD     *float64 `json:"max_cost_usd,omitempty"`
	MaxReplyTokens int      `json:"max_reply_tokens,omitempty"`
	Reasoning      string   `json:"reasoning,omitempty"`
	WallSeconds    int      `json:"wall_seconds,omitempty"`
	// Clock fixes the values the agent's clock reads, one per read and the
	// last one again when used up, for a repeatable run.
	Clock []int64 `json:"clock,omitempty"`
}

// Totals are the summed counts of a run or a turn.
type Totals struct {
	TokensIn     int64   `json:"tokens_in"`
	TokensOut    int64   `json:"tokens_out"`
	CacheRead    int64   `json:"cache_read"`
	CacheWrite   int64   `json:"cache_write"`
	CostUSD      float64 `json:"cost_usd"`
	CostSavedUSD float64 `json:"cost_saved_usd"`
	CostUnknown  bool    `json:"cost_unknown,omitempty"`
	CacheHits    int     `json:"cache_hits"`
	CacheMisses  int     `json:"cache_misses"`
	Rounds       int     `json:"rounds"`
	ToolRuns     int     `json:"tool_runs"`
	ModelSeconds float64 `json:"model_seconds"`
	WallSeconds  float64 `json:"wall_seconds"`
}

// Turn is one message and the agent's work on it.
type Turn struct {
	N             int       `json:"n"`
	Message       string    `json:"message"`
	Start         time.Time `json:"start"`
	End           time.Time `json:"end,omitzero"`
	ExitCode      int       `json:"exit_code"`
	Answer        string    `json:"answer"`
	Interrupted   bool      `json:"interrupted,omitempty"`
	StartSnapshot string    `json:"start_snapshot,omitempty"`
	EndSnapshot   string    `json:"end_snapshot,omitempty"`
	TapeHash      string    `json:"tape_hash,omitempty"`
	RecordHead    string    `json:"record_head,omitempty"`
	Totals        Totals    `json:"totals"`
}

// Run is the answer of run show and run start.
type Run struct {
	ID             string    `json:"id"`
	Sandbox        string    `json:"sandbox"`
	Agent          string    `json:"agent"`
	AgentTreeHash  string    `json:"agent_tree_hash"`
	CXVersion      string    `json:"cx_version"`
	Executor       string    `json:"executor"`
	Mode           string    `json:"mode"`
	Backend        string    `json:"backend"`
	Model          string    `json:"model"`
	CodeTools      []string  `json:"code_tools"`
	Cache          string    `json:"cache"`
	MaxCostUSD     float64   `json:"max_cost_usd"`
	MaxReplyTokens int       `json:"max_reply_tokens,omitempty"`
	Reasoning      string    `json:"reasoning,omitempty"`
	WallSeconds    int       `json:"wall_seconds"`
	Clock          []int64   `json:"clock,omitempty"`
	PolicyHash     string    `json:"policy_hash,omitempty"`
	State          string    `json:"state"`
	Reason         string    `json:"reason,omitempty"`
	Boundary       string    `json:"boundary,omitempty"`
	Turns          []Turn    `json:"turns"`
	Totals         Totals    `json:"totals"`
	Created        time.Time `json:"created"`
	Started        time.Time `json:"started,omitzero"`
	Ended          time.Time `json:"ended,omitzero"`
	ReplayOf       string    `json:"replay_of,omitempty"`
	Replay         *Replay   `json:"replay,omitempty"`
	Checks         []string  `json:"checks"`
}

// RunSummary is one row of run list.
type RunSummary struct {
	ID        string    `json:"id"`
	Sandbox   string    `json:"sandbox"`
	Agent     string    `json:"agent"`
	Mode      string    `json:"mode"`
	State     string    `json:"state"`
	Turns     int       `json:"turns"`
	TokensIn  int64     `json:"tokens_in"`
	TokensOut int64     `json:"tokens_out"`
	CostUSD   float64   `json:"cost_usd"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
}

// RunListFilter narrows run list.
type RunListFilter struct {
	Sandbox string
	Agent   string
	State   string
	Limit   int
	After   string
}

// RunSend is the request of POST /v1/runs/RUN/messages.
type RunSend struct {
	Message string `json:"message"`
}

// RunSent is the answer of a message sent to a run.
type RunSent struct {
	Turn int `json:"turn"`
	Run  Run `json:"run"`
}

// RunResume is the request of resume, to raise a cost limit.
type RunResume struct {
	MaxCostUSD *float64 `json:"max_cost_usd,omitempty"`
}

// RunStop is the request of stop.
type RunStop struct {
	Force bool `json:"force,omitempty"`
}

// Replay is the result of a replay run, per turn.
type Replay struct {
	Same  bool          `json:"same"`
	Turns []ReplayTurn  `json:"turns"`
	First *ReplayDiffer `json:"first_difference,omitempty"`
}

// ReplayTurn compares one replayed turn with the original.
type ReplayTurn struct {
	N        int    `json:"n"`
	Same     bool   `json:"same"`
	ExitCode int    `json:"exit_code"`
	Message  string `json:"message,omitempty"`
}

// ReplayDiffer names the first value that differs.
type ReplayDiffer struct {
	Code     string `json:"code"`
	Turn     int    `json:"turn"`
	Value    string `json:"value"`
	Executor string `json:"executor,omitempty"`
	Repeat   int    `json:"repeat,omitempty"`
	Want     string `json:"want"`
	Got      string `json:"got"`
	Message  string `json:"message,omitempty"`
}

// CodeReplayDiverged marks a replay or check result that differs. It is
// a result field, never an HTTP error.
const CodeReplayDiverged = "replay_diverged"

var (
	RouteRunStart  = Route{"POST", "/v1/runs"}
	RouteRunList   = Route{"GET", "/v1/runs"}
	RouteRunShow   = Route{"GET", "/v1/runs/{run}"}
	RouteRunDelete = Route{"DELETE", "/v1/runs/{run}"}
	RouteRunSend   = Route{"POST", "/v1/runs/{run}/messages"}
	RouteRunPause  = Route{"POST", "/v1/runs/{run}/pause"}
	RouteRunResume = Route{"POST", "/v1/runs/{run}/resume"}
	RouteRunStop   = Route{"POST", "/v1/runs/{run}/stop"}

	// The run client routes. Only the run client of a run calls them, with
	// the run token; they are not CLI or GUI operations.
	RouteRunClientPost = Route{"POST", "/v1/runs/{run}/client/post"}
	RouteRunClientTool = Route{"POST", "/v1/runs/{run}/client/tool"}
	RouteRunClientHead = Route{"POST", "/v1/runs/{run}/client/head"}
)

// RunClientRoutes are the routes a run token may call.
var RunClientRoutes = []Route{RouteRunClientPost, RouteRunClientTool, RouteRunClientHead}

func (c *Client) RunStart(in RunStart) (Run, error) {
	var out Run
	return out, c.call(RouteRunStart, nil, nil, in, &out)
}

func (c *Client) RunList(filter RunListFilter) ([]RunSummary, error) {
	query := url.Values{}
	for key, value := range map[string]string{"sandbox": filter.Sandbox, "agent": filter.Agent, "state": filter.State, "after": filter.After} {
		if value != "" {
			query.Set(key, value)
		}
	}
	if filter.Limit > 0 {
		query.Set("limit", strconv.Itoa(filter.Limit))
	}
	var out []RunSummary
	return out, c.call(RouteRunList, nil, query, nil, &out)
}

func (c *Client) RunShow(run string) (Run, error) {
	var out Run
	return out, c.call(RouteRunShow, []string{run}, nil, nil, &out)
}

func (c *Client) RunDelete(run string) (Deleted, error) {
	var out Deleted
	return out, c.call(RouteRunDelete, []string{run}, nil, nil, &out)
}

func (c *Client) RunSend(run, message string) (RunSent, error) {
	var out RunSent
	return out, c.call(RouteRunSend, []string{run}, nil, RunSend{Message: message}, &out)
}

func (c *Client) RunPause(run string) (Run, error) {
	var out Run
	return out, c.call(RouteRunPause, []string{run}, nil, struct{}{}, &out)
}

func (c *Client) RunResume(run string, in RunResume) (Run, error) {
	var out Run
	return out, c.call(RouteRunResume, []string{run}, nil, in, &out)
}

func (c *Client) RunStop(run string, force bool) (Run, error) {
	var out Run
	return out, c.call(RouteRunStop, []string{run}, nil, RunStop{Force: force}, &out)
}

// RunClientCall is a run client request: the body in, the bytes out.
func (c *Client) RunClientCall(route Route, run string, query url.Values, body io.Reader) ([]byte, error) {
	response, err := c.Send(Request{Route: route, Values: []string{run}, Query: query, Body: body, ContentType: "application/octet-stream"})
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	return io.ReadAll(response.Body)
}

// Cache is the answer of cache show, for the shared model cache.
type Cache struct {
	Path      string    `json:"path"`
	Entries   int       `json:"entries"`
	Bytes     int64     `json:"bytes"`
	FileBytes int64     `json:"file_bytes"`
	Hits      int64     `json:"hits"`
	Misses    int64     `json:"misses"`
	SavedUSD  float64   `json:"saved_usd"`
	Oldest    time.Time `json:"oldest,omitzero"`
}

// CacheCleared is the answer of cache clear.
type CacheCleared struct {
	Removed int `json:"removed"`
}

var (
	RouteCacheShow  = Route{"GET", "/v1/cache"}
	RouteCacheClear = Route{"DELETE", "/v1/cache"}
)

func (c *Client) CacheShow() (Cache, error) {
	var out Cache
	return out, c.call(RouteCacheShow, nil, nil, nil, &out)
}

// CacheClear removes the entries older than olderDays (all when 0) of
// backend (all when "").
func (c *Client) CacheClear(olderDays float64, backend string) (CacheCleared, error) {
	query := url.Values{}
	if olderDays > 0 {
		query.Set("older", strconv.FormatFloat(olderDays, 'f', -1, 64))
	}
	if backend != "" {
		query.Set("backend", backend)
	}
	var out CacheCleared
	return out, c.call(RouteCacheClear, nil, query, nil, &out)
}
