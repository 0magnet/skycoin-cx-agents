package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
	modelbackend "github.com/skycoin/skycoin-cx-agents/modelbackend-go"
	modelstub "github.com/skycoin/skycoin-cx-agents/modelstub-go"
)

// backendConfig is one backend of the backends file. key is read once from
// key_file and lives only in memory: it goes into the auth header of the
// forwarded request and nowhere else.
type backendConfig struct {
	info        api.Backend
	keyFile     string
	key         string
	apiVersion  string
	promptCache bool
	price       *modelbackend.Price
}

// backendsDefault is the free stub, always present unless the backends
// file names its own "stub".
func backendStubMake() *backendConfig {
	return &backendConfig{info: api.Backend{Name: api.BackendStub, Provider: api.BackendStub, Model: "stub", PricesKnown: true}, price: &modelbackend.Price{}}
}

// backendsParse reads a backends file of text sections:
//
//	backend NAME
//	provider anthropic|openai|openrouter|stub
//	upstream URL
//	model MODEL
//	key_file PATH
//	api_version VERSION
//	max_reply_tokens N
//	reasoning off|low|default
//	prompt_cache on
//	price_input_usd_per_million X
//	price_output_usd_per_million Y
func backendsParse(content []byte) ([]*backendConfig, error) {
	var backends []*backendConfig
	var current *backendConfig
	scanner := bufio.NewScanner(bytes.NewReader(content))
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, _ := strings.Cut(text, " ")
		value = strings.TrimSpace(value)
		if key == "backend" {
			if !sandboxNamePattern.MatchString(value) {
				return nil, fmt.Errorf("backends line %d: backend name %q is not [a-z0-9-]", line, value)
			}
			current = &backendConfig{info: api.Backend{Name: value}, apiVersion: "2023-06-01"}
			backends = append(backends, current)
			continue
		}
		if current == nil {
			return nil, fmt.Errorf("backends line %d: %q before the first backend line", line, key)
		}
		var err error
		switch key {
		case "provider":
			current.info.Provider = value
		case "upstream":
			current.info.Upstream = value
		case "model":
			current.info.Model = value
		case "key_file":
			current.keyFile = value
		case "api_version":
			current.apiVersion = value
		case "max_reply_tokens":
			current.info.ReplyLimit, err = strconv.Atoi(value)
		case "reasoning":
			current.info.Reasoning = value
			_, err = modelbackend.ReasoningJSON(value)
		case "prompt_cache":
			current.promptCache = value == "on"
		case "price_input_usd_per_million", "price_output_usd_per_million":
			var amount float64
			amount, err = strconv.ParseFloat(value, 64)
			if current.price == nil {
				current.price = &modelbackend.Price{}
			}
			if key == "price_input_usd_per_million" {
				current.price.Input = amount
			} else {
				current.price.Output = amount
			}
		default:
			err = fmt.Errorf("unknown key %q", key)
		}
		if err != nil {
			return nil, fmt.Errorf("backends line %d: %v", line, err)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	for _, b := range backends {
		switch b.info.Provider {
		case api.BackendStub:
			b.price = &modelbackend.Price{}
		case modelbackend.ProviderAnthropic, modelbackend.ProviderOpenAI, modelbackend.ProviderOpenRouter:
			if b.info.Upstream == "" {
				b.info.Upstream = modelbackend.ProviderDefaultUpstream[b.info.Provider]
			}
		default:
			return nil, fmt.Errorf("backend %s: provider %q is not anthropic, openai, openrouter or stub", b.info.Name, b.info.Provider)
		}
		if b.info.Model == "" {
			return nil, fmt.Errorf("backend %s has no model", b.info.Name)
		}
	}
	return backends, nil
}

// keyFileRead reads a key file once. It refuses one that group or others
// can read, and never puts the key in an error.
func keyFileRead(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("key file %s: %v", path, err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", fmt.Errorf("key file %s is readable by group or others (mode %v), chmod 600 it", path, info.Mode().Perm())
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("key file %s: %v", path, err)
	}
	key := strings.TrimSpace(string(content))
	if key == "" {
		return "", fmt.Errorf("key file %s is empty", path)
	}
	return key, nil
}

// backendsLoad reads the -backends file and the key files it names.
func (s *server) backendsLoad() error {
	s.backends = map[string]*backendConfig{api.BackendStub: backendStubMake()}
	s.backendNames = []string{api.BackendStub}
	if s.options.backendsFile == "" {
		if s.options.apiKeyFile != "" {
			return fmt.Errorf("-api-key-file needs -backends")
		}
		return nil
	}
	content, err := os.ReadFile(s.options.backendsFile)
	if err != nil {
		return err
	}
	parsed, err := backendsParse(content)
	if err != nil {
		return err
	}
	if s.options.apiKeyFile != "" {
		if len(parsed) != 1 {
			return fmt.Errorf("-api-key-file needs a backends file of one backend, it has %d", len(parsed))
		}
		parsed[0].keyFile = s.options.apiKeyFile
	}
	for _, b := range parsed {
		if b.keyFile != "" {
			if b.key, err = keyFileRead(b.keyFile); err != nil {
				return err
			}
		}
		if _, known := s.backends[b.info.Name]; !known {
			s.backendNames = append(s.backendNames, b.info.Name)
		}
		s.backends[b.info.Name] = b
	}
	return nil
}

func (b *backendConfig) answer() api.Backend {
	info := b.info
	info.KeyPresent = b.key != ""
	_, known := b.priceOf(info.Model)
	info.PricesKnown = known
	return info
}

// priceOf is the backend's own price, else the built in price table.
func (b *backendConfig) priceOf(model string) (modelbackend.Price, bool) {
	if b.price != nil {
		return *b.price, true
	}
	return modelbackend.PriceFind(model)
}

func (s *server) backendFind(name string) (api.Backend, error) {
	if name == "" {
		name = api.BackendStub
	}
	b := s.backends[name]
	if b == nil {
		return api.Backend{}, api.ErrorMake(api.CodeBackendNotFound, "no backend %q", name)
	}
	return b.answer(), nil
}

func (s *server) backendList(w http.ResponseWriter, r *http.Request) error {
	answers := []api.Backend{}
	for _, name := range s.backendNames {
		answers = append(answers, s.backends[name].answer())
	}
	return jsonWrite(w, http.StatusOK, answers)
}

// exchange is one model request of a run and its answer.
type exchange struct {
	request  []byte
	status   int
	reply    []byte
	model    string
	cache    string
	usage    modelbackend.Usage
	usageSet bool
	costUSD  float64
	start    time.Time
	duration time.Duration
}

// modelExchange answers a model request of a run: from the cache, or from
// the run's backend, and adds its tokens and cost to the turn.
func (s *server) modelExchange(r *run, body []byte) (int, []byte, error) {
	s.mu.Lock()
	info := r.info
	s.mu.Unlock()
	backend := s.backends[info.Backend]
	if backend == nil {
		return 0, nil, api.ErrorMake(api.CodeBackendNotFound, "no backend %q", info.Backend)
	}
	e := exchange{request: body, start: time.Now(), model: info.Model}
	var err error
	e.status, e.reply, e.cache, err = s.modelAnswer(r, backend, info, body)
	e.duration = time.Since(e.start)
	if err != nil {
		return 0, nil, err
	}
	var replyModel string
	e.usage, replyModel, e.usageSet = modelbackend.UsageRead(e.reply)
	if replyModel != "" && backend.info.Provider != api.BackendStub {
		e.model = replyModel
	}
	price, priced := backend.priceOf(e.model)
	if e.usageSet && priced {
		e.costUSD = modelbackend.CostUSD(price, e.usage)
	}
	s.mu.Lock()
	if r.turn != nil {
		t := &r.turn.totals
		t.Rounds++
		t.ModelSeconds += e.duration.Seconds()
		t.TokensIn += e.usage.TokensIn
		t.TokensOut += e.usage.TokensOut
		t.CacheRead += e.usage.TokensCacheRead
		t.CacheWrite += e.usage.TokensCacheWrite
		if e.usageSet && !priced {
			t.CostUnknown = true
		}
		switch e.cache {
		case cacheHit:
			t.CacheHits++
			t.CostSavedUSD += e.costUSD
		case cacheMiss:
			t.CacheMisses++
			t.CostUSD += e.costUSD
		default:
			t.CostUSD += e.costUSD
		}
	}
	s.mu.Unlock()
	s.llmEvent(r, e)
	return e.status, e.reply, nil
}

// backendForward sends a request to the backend: the stub answers it in
// the server, any other provider gets a copy with the run's model, reply
// limit and reasoning. Only that copy changes and only it carries the key.
func (s *server) backendForward(backend *backendConfig, info api.Run, body []byte) (int, []byte, error) {
	if backend.info.Provider == api.BackendStub {
		return modelstub.ReplyFor(body)
	}
	forwarded := body
	var err error
	if info.Model != "" && info.Model != modelbackend.RequestModel(body) {
		if forwarded, err = modelbackend.RequestModelSet(forwarded, info.Model); err != nil {
			return 0, nil, err
		}
	}
	maxTokens, reasoning, err := forwardLimits(backend, info)
	if err != nil {
		return 0, nil, err
	}
	if maxTokens > 0 || reasoning != nil {
		if forwarded, err = modelbackend.RequestLimitsSet(forwarded, maxTokens, reasoning); err != nil {
			return 0, nil, err
		}
	}
	if backend.promptCache {
		if forwarded, err = modelbackend.RequestCacheMark(forwarded); err != nil {
			return 0, nil, err
		}
	}
	return modelbackend.Forward(backend.info.Provider, backend.info.Upstream, backend.key, backend.apiVersion, forwarded)
}

// forwardLimits are the reply limit and reasoning of the forwarded copy:
// the run's, else the backend's.
func forwardLimits(backend *backendConfig, info api.Run) (int, json.RawMessage, error) {
	maxTokens := info.MaxReplyTokens
	if maxTokens == 0 {
		maxTokens = backend.info.ReplyLimit
	}
	setting := info.Reasoning
	if setting == "" {
		setting = backend.info.Reasoning
	}
	reasoning, err := modelbackend.ReasoningJSON(setting)
	return maxTokens, reasoning, err
}

// Cache states of an llm event.
const (
	cacheHit  = "hit"
	cacheMiss = "miss"
	cacheOff  = "off"
)

// modelAnswer answers a request without the cache (T58d adds it).
func (s *server) modelAnswer(r *run, backend *backendConfig, info api.Run, body []byte) (int, []byte, string, error) {
	status, reply, err := s.backendForward(backend, info, body)
	if err != nil {
		return 0, nil, "", api.ErrorMake(api.CodeBackendFailed, "backend %s: %v", backend.info.Name, err)
	}
	return status, reply, cacheOff, nil
}

// llmEvent writes the llm and tool events of an exchange to the log (T58c).
func (s *server) llmEvent(r *run, e exchange) {}
