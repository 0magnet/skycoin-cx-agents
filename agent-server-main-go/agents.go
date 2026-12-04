package main

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// agentNamesKnown are the agents the server runs, in the folders NAME-cx.
var agentNamesKnown = []string{"femtoclaw", "mimiclaw", "zclaw"}

var (
	agentToolPattern     = regexp.MustCompile(`(?:ToolDefinition\{name|AgentBuiltinToolIdentifierNameStr): "([a-z_]+)"`)
	agentToolNamePattern = regexp.MustCompile(`\bname: "([a-z_]+)"`)
	agentArgumentPattern = regexp.MustCompile(`(?:argumentValueRead\(|argumentWord = )"([a-z-]+)"`)
	agentCXPattern       = regexp.MustCompile(`(?m)^\s*github\.com/skycoin/skycoin-cx (\S+)`)
)

// codeToolNames are the tools the server runs for an agent (question 13).
var codeToolNames = map[string]bool{"run_cx": true, "check": true}

func (s *server) agentFolder(name string) string {
	return filepath.Join(s.agentsDir, name+"-cx")
}

// agentsLoad reads each agent folder once: its tree hash, its tools and the
// arguments it reads with argumentValueRead, or names in femtoclaw's and
// mimiclaw's agentSettingsArgumentWordFormat. A run records the tree hash,
// which names the exact agent code it ran.
func (s *server) agentsLoad() error {
	s.agents = map[string]api.Agent{}
	cxTested := ""
	if goMod, err := os.ReadFile(filepath.Join(s.agentsDir, "go.mod")); err == nil {
		if match := agentCXPattern.FindSubmatch(goMod); match != nil {
			cxTested = string(match[1])
		}
	}
	version := serverVersion()
	for _, name := range agentNamesKnown {
		folder := s.agentFolder(name)
		entries, err := treeRead(folder)
		if err != nil || len(entries) == 0 {
			continue
		}
		agent := api.Agent{Name: name, Version: version, TreeHash: hashHex(treeText(entries)), CXTested: cxTested}
		tools := map[string]bool{}
		arguments := map[string]bool{}
		for _, e := range entries {
			if !strings.HasSuffix(e.path, ".cx") {
				continue
			}
			source, err := os.ReadFile(filepath.Join(folder, e.path))
			if err != nil {
				return err
			}
			pattern := agentToolPattern
			if name == "zclaw" {
				pattern = agentToolNamePattern
			}
			for _, match := range pattern.FindAllSubmatch(source, -1) {
				tools[string(match[1])] = true
			}
			for _, match := range agentArgumentPattern.FindAllSubmatch(source, -1) {
				arguments[string(match[1])] = true
			}
		}
		for tool := range tools {
			if codeToolNames[tool] {
				agent.CodeTools = append(agent.CodeTools, tool)
			} else {
				agent.Tools = append(agent.Tools, tool)
			}
		}
		for argument := range arguments {
			agent.Arguments = append(agent.Arguments, argument)
		}
		sort.Strings(agent.Tools)
		sort.Strings(agent.CodeTools)
		sort.Strings(agent.Arguments)
		if agent.CodeTools == nil {
			agent.CodeTools = []string{}
		}
		s.agents[name] = agent
		s.agentNames = append(s.agentNames, name)
	}
	if len(s.agents) == 0 {
		return &os.PathError{Op: "agents", Path: s.agentsDir, Err: os.ErrNotExist}
	}
	return nil
}

func (s *server) agentList(w http.ResponseWriter, r *http.Request) error {
	answers := []api.Agent{}
	for _, name := range s.agentNames {
		answers = append(answers, s.agents[name])
	}
	return jsonWrite(w, http.StatusOK, answers)
}

func (s *server) agentShow(w http.ResponseWriter, r *http.Request) error {
	name := r.PathValue("name")
	agent, found := s.agents[name]
	if !found {
		return api.ErrorMake(api.CodeAgentNotFound, "no agent %q", name)
	}
	if readme, err := os.ReadFile(filepath.Join(s.agentFolder(name)+".tools", "README.md")); err == nil {
		agent.Readme = string(readme)
	} else if readme, err := os.ReadFile(filepath.Join(s.agentsDir, name+"-c", "README.md")); err == nil {
		agent.Readme = string(readme)
	}
	return jsonWrite(w, http.StatusOK, agent)
}

// agentFoldersNeeded are the spiffs/ folders an agent writes into without
// making them, as on the device's flat file system.
var agentFoldersNeeded = map[string][]string{
	"femtoclaw": {"config", "memory", "sessions", "skills"},
	"mimiclaw":  {"config", "memory", "sessions", "skills"},
}

// agentFoldersMake makes the folders the agent needs in a sandbox.
func (s *server) agentFoldersMake(sandbox, agent string) error {
	for _, folder := range agentFoldersNeeded[agent] {
		if err := os.MkdirAll(filepath.Join(s.sandboxSpiffs(sandbox), folder), 0o700); err != nil {
			return err
		}
	}
	return nil
}
