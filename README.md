# skycoin-cx-agents

CX ports of three micro agents written in C for microcontrollers, with their
tests, tools, a coding benchmark and a terminal UI.

- femtoclaw, a port of manjunathshiva/femtoclaw
- mimiclaw, a port of memovai/mimiclaw
- zclaw, a port of tnm/zclaw

Each port is kept byte for byte faithful to its C original. The tests run the
C and the CX side by side and compare every model request and every output.
The agents never hold an API key. They send Anthropic format requests to
backendstore, which holds the key and talks to the provider.

[microagents-guide.txt](microagents-guide.txt) says how to install, set up
and run them. [microagents-cx.tools/README.md](microagents-cx.tools/README.md)
is the full reference.

## Quick start

Needs Go 1.27.4 or newer, make, a C compiler and libcjson.

```
git clone https://github.com/skycoin/skycoin-cx-agents
cd skycoin-cx-agents
make cx tools     # cx at the version go.mod pins, backendstore, codingbench
make test         # every agent test on native cx
make test-wasm    # the same on cx.wasm under Node
make test-tui     # each agent through the TUI
```

`make help` lists every target. `CX=/path/to/cx` or
`SKYCOIN_CX_DIR=/path/to/skycoin-cx` tests another cx.

## Layout

Every folder sits at the root and holds only files, named `NAME-LANGUAGE`,
with `.test` for its tests and `.tools` for what builds and runs them.

```
femtoclaw-c/ femtoclaw-cx/ femtoclaw-cx.app/ femtoclaw-cx.test/ femtoclaw-cx.tools/
mimiclaw-c/  mimiclaw-cx/  mimiclaw-cx.app/  mimiclaw-cx.test/  mimiclaw-cx.tools/
zclaw-c/     zclaw-cx/     zclaw-cx.app/     zclaw-cx.test/     zclaw-cx.tools/
microagents-cx.test/     provider and memoizing tests
microagents-cx.tools/    run-tests.sh, the CX test runner, backendstore and codingbench (Go)
codingbench-cx/          the coding benchmark tasks
codingbench-cx.test/     scripted stub runs, replayed by the tests
codingbench-cx.results/  live model runs, outside the Go module download
agenttrace-go/           the NDJSON trace of a run and its line diff (Go)
modelstub-go/            the deterministic stub model of backendstore stub (Go)
cxtui-cx/ cxtui-cx.*/    the terminal UI that drives an agent
agent-server-main-go/     the agent server: HTTP API, runs, keys, sandboxes
agent-server-cli-main-go/ its CLI, every operation one API call
agent-server-api-go/      the API types, error codes, routes and Go client
```

The `.app` folders hold the overrides the app hosts use (the Android app in
skycoin/skycoin-cx-playground-android).

The Go module is `github.com/skycoin/skycoin-cx-agents`. A front end that
needs the agent folders can require it and find them with
`go list -m -f '{{.Dir}}' github.com/skycoin/skycoin-cx-agents`.

This history was split out of skycoin/skycoin-cx-playground-android.
References such as `(skycoin/skycoin-cx-playground-android#62)` in commit
messages point at pull requests there.

## License

See [LICENSE](LICENSE). The C originals keep their own MIT licenses, in the
LICENSE files of each `NAME-c` folder.
