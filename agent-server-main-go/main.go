// Command agent-server runs the CX micro agents in sandboxes. It is the
// only process that starts cx and tool processes and the only one that
// reads model keys. agent-server-cli and the web GUI call its HTTP API.
//
//	agent-server [-data DIR] [-listen 127.0.0.1:18090] [-agents DIR] [-cx CX]
//	agent-server client -server URL -run RUN -token-file F post|head|listdir|tool ...
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "client" {
		if err := clientMain(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "agent-server client:", err)
			os.Exit(1)
		}
		return
	}
	if err := serverMain(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "agent-server:", err)
		os.Exit(1)
	}
}

// serverOptions are the flags of the server.
type serverOptions struct {
	dataDir      string
	listen       string
	listenPublic bool
	addressFile  string
	agentsDir    string
	cxPath       string
	cxWasm       string
	backendsFile string
	apiKeyFile   string
	allowOrigin  string
	tokenRotate  bool
	holdSeconds  int
	maxRuns      int
	fileBytesMax int64
	webguiDir    string
	// turnRunnerKind is process or in-process, see turnRunnerMake.
	turnRunnerKind string
}

func serverOptionsParse(args []string) (serverOptions, error) {
	var o serverOptions
	flags := flag.NewFlagSet("agent-server", flag.ContinueOnError)
	flags.StringVar(&o.dataDir, "data", api.DataDirDefault(), "data folder, created 0700")
	flags.StringVar(&o.listen, "listen", api.ListenDefault, "listen address, loopback unless -listen-public")
	flags.BoolVar(&o.listenPublic, "listen-public", false, "allow a listen address that is not loopback")
	flags.StringVar(&o.addressFile, "address-file", "", "file that receives the server URL once it listens")
	flags.StringVar(&o.agentsDir, "agents", "", "checkout of skycoin-cx-agents holding the agent folders (default: the working folder or the one above the binary)")
	flags.StringVar(&o.cxPath, "cx", "", "cx binary (default: AGENTS/build/microagents/cx, else cx on PATH)")
	flags.StringVar(&o.cxWasm, "cx-wasm", "", "cx.wasm for the wasm executor of replays and checks (default: AGENTS/build/microagents/cx.wasm when it exists)")
	flags.StringVar(&o.backendsFile, "backends", "", "backends file, text sections naming a key file per backend, never a key")
	flags.StringVar(&o.apiKeyFile, "api-key-file", "", "key file of the backend when the backends file has one backend")
	flags.StringVar(&o.allowOrigin, "allow-origin", "", "comma separated origins a GUI served elsewhere may call from")
	flags.BoolVar(&o.tokenRotate, "token-rotate", false, "write a new API token")
	flags.IntVar(&o.holdSeconds, "hold-seconds", 100, "longest hold of a paused run at a host boundary before a checkpoint")
	flags.IntVar(&o.maxRuns, "max-runs", 4, "most runs active at once")
	flags.Int64Var(&o.fileBytesMax, "file-bytes-max", 16<<20, "largest file upload")
	flags.StringVar(&o.webguiDir, "webgui", "", "serve the web GUI from this folder instead of the one built in")
	flags.StringVar(&o.turnRunnerKind, "turn-runner", turnRunnerKindCommand, "process starts cx for each turn; in-process runs cx inside the server, one turn at a time")
	if err := flags.Parse(args); err != nil {
		return o, err
	}
	if flags.NArg() > 0 {
		return o, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	return o, nil
}

// listenCheck refuses a listen address that is not loopback unless public.
func listenCheck(listen string, public bool) (string, error) {
	host, _, err := net.SplitHostPort(listen)
	if err != nil {
		return "", err
	}
	if !hostLoopback(host) && !public {
		return "", fmt.Errorf("-listen %s is not a loopback address, add -listen-public to use it", listen)
	}
	return strings.Trim(host, "[]"), nil
}

func serverMain(args []string) error {
	options, err := serverOptionsParse(args)
	if err != nil {
		return err
	}
	listenHost, err := listenCheck(options.listen, options.listenPublic)
	if err != nil {
		return err
	}
	s, err := serverOpen(options)
	if err != nil {
		return err
	}
	s.listenHost = listenHost
	defer s.close()
	ln, err := net.Listen("tcp", options.listen)
	if err != nil {
		return err
	}
	if !hostLoopback(listenHost) {
		fmt.Fprintf(os.Stderr, "agent-server: WARNING listening on %s, a public address; the API token is the only guard\n", ln.Addr())
	}
	s.listen = ln.Addr().String()
	address := "http://" + s.listen
	if options.addressFile != "" {
		if err := os.WriteFile(options.addressFile, []byte(address), 0o600); err != nil {
			return err
		}
	}
	fmt.Fprintf(os.Stderr, "agent-server: listening on %s, data %s\n", address, s.dataDir)
	fmt.Fprintf(os.Stderr, "agent-server: GUI %s/#token=%s\n", address, s.token)
	httpServer := &http.Server{Handler: &gate{server: s, next: s.mux()}, ReadHeaderTimeout: 10 * time.Second}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	done := make(chan error, 1)
	go func() { done <- httpServer.Serve(ln) }()
	select {
	case err := <-done:
		return err
	case <-signals:
	}
	s.shutdown()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

// agentsDirFind is the working folder or the folder above the binary's
// folder, whichever holds t0-femtoclaw-cx.
func agentsDirFind() (string, error) {
	var candidates []string
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, wd)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates, dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir)))
	}
	for _, dir := range candidates {
		if info, err := os.Stat(filepath.Join(dir, "t0-femtoclaw-cx")); err == nil && info.IsDir() {
			return dir, nil
		}
	}
	return "", errors.New("no agent folders found, give -agents DIR (a skycoin-cx-agents checkout)")
}
