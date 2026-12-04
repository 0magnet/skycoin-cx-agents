package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"

	cx "github.com/skycoin/skycoin-cx/t11-cx-command-cx"
	fileopcodes "github.com/skycoin/skycoin-cx/t5-cx-library-fileopcodes"
	core "github.com/skycoin/skycoin-cx/t5-cx-runtime-core"
)

// turnRunnerEmbedded runs the cx program of a turn inside the server with
// cx.ProgramRun, the way the cx command runs a program. The run client
// commands of the turn are answered in Go by runClientCommandAnswer, and no
// other program is started, so the runner works where a process cannot be
// started.
//
// skycoin-cx keeps the program, the opcode tables and the osproc library in
// globals, so one program runs at a time (turnRunnerEmbeddedLock).
type turnRunnerEmbedded struct{}

// turnRunnerEmbeddedLock holds the one embedded run.
var turnRunnerEmbeddedLock sync.Mutex

// turnRunnerEmbeddedStop ends a run from inside osproc.Run once the turn is
// cancelled; the run loops have no flag the server could set.
type turnRunnerEmbeddedStop struct{}

// turnEmbeddedOptions are the cx flags the embedded runner takes, the ones
// turnArguments gives.
type turnEmbeddedOptions struct {
	enable   string
	sandbox  string
	executor string
	trace    string
	// sourceArguments are the source paths and ++ arguments, in order.
	sourceArguments []string
}

// turnEmbeddedOptionsParse reads the cx arguments of a turn. A relative
// path is made relative to folder, where cx would run.
func turnEmbeddedOptionsParse(arguments []string, folder string) (turnEmbeddedOptions, error) {
	options := turnEmbeddedOptions{executor: string(core.ExecutorAuto)}
	inFolder := func(path string) string {
		if path == "" || filepath.IsAbs(path) {
			return path
		}
		return filepath.Join(folder, path)
	}
	for _, argument := range arguments {
		if strings.HasPrefix(argument, "++") {
			options.sourceArguments = append(options.sourceArguments, argument)
			continue
		}
		flagName, flagText, found := strings.Cut(strings.TrimLeft(argument, "-"), "=")
		if !strings.HasPrefix(argument, "-") {
			options.sourceArguments = append(options.sourceArguments, inFolder(argument))
			continue
		}
		if !found {
			return options, fmt.Errorf("the in-process runner takes cx flags as --name=value, not %q", argument)
		}
		switch flagName {
		case "enable":
			options.enable = flagText
		case "sandbox":
			options.sandbox = inFolder(flagText)
		case "executor":
			options.executor = flagText
		case "trace":
			options.trace = inFolder(flagText)
		default:
			return options, fmt.Errorf("the in-process runner does not take the cx flag --%s", flagName)
		}
	}
	if options.sandbox == "" {
		options.sandbox = folder
	}
	return options, nil
}

// cxArguments are the arguments of cx.ProgramRun for options, every path
// absolute.
func (options turnEmbeddedOptions) cxArguments() []string {
	arguments := []string{"--output-mode=batch", "--sandbox=" + options.sandbox, "--executor=" + options.executor}
	if options.enable != "" {
		arguments = append(arguments, "--enable="+options.enable)
	}
	if options.trace != "" {
		arguments = append(arguments, "--trace="+options.trace)
	}
	return append(arguments, options.sourceArguments...)
}

// turnEmbeddedRun is the state of the embedded run while it runs. The run
// loop calls osprocAnswer on its own goroutine, one call at a time.
type turnEmbeddedRun struct {
	ctx     context.Context
	program turnProgram
	// clientWords are the words of the turn's ++host-client-command.
	clientWords []string
	stopped     bool
}

func (turnRunnerEmbedded) turnProgramRun(ctx context.Context, program turnProgram) turnProgramEnd {
	if !turnRunnerEmbeddedLock.TryLock() {
		return turnProgramEnd{exitCode: -1, err: errors.New("another in-process turn is running, skycoin-cx runs one program per process")}
	}
	defer turnRunnerEmbeddedLock.Unlock()
	options, err := turnEmbeddedOptionsParse(program.arguments, program.folder)
	if err != nil {
		return turnProgramEnd{exitCode: -1, err: err}
	}
	clientWords, closed := osprocCommandWords(program.clientCommand)
	if !closed || len(clientWords) == 0 {
		return turnProgramEnd{exitCode: -1, err: fmt.Errorf("the client command %q has no words", program.clientCommand)}
	}
	state := &turnEmbeddedRun{ctx: ctx, program: program, clientWords: clientWords}
	return turnProgramEnd{exitCode: state.programRun(options)}
}

// programRun runs the program of options with cx.ProgramRun and returns its
// exit code, -1 for a cancelled turn.
func (state *turnEmbeddedRun) programRun(options turnEmbeddedOptions) (code int) {
	defer func() {
		if recovered := recover(); recovered != nil {
			if _, stop := recovered.(turnRunnerEmbeddedStop); !stop {
				fmt.Fprintf(state.program.stderr, "cx panic: %v\n", recovered)
				code = 2
				return
			}
			code = -1
		}
	}()
	code = cx.ProgramRun(options.cxArguments(), cx.ProgramRunOptions{
		ProgramRunOptionsStdoutWriter:     state.program.stdout,
		ProgramRunOptionsStderrWriter:     state.program.stderr,
		ProgramRunOptionsOsprocCommandRun: state.osprocAnswer,
	})
	if state.stopped {
		return -1
	}
	return code
}

// osprocAnswer answers osproc.Run: a run client command by the turn's
// clientAnswer, any other command as a program that did not start. cx cuts
// the answer to maxSize and traces it. A cancelled turn ends the run at the
// call.
func (state *turnEmbeddedRun) osprocAnswer(command []byte, maxSize int32, timeoutMs int32, directory []byte) (runError int32, exitCode int32, answer []byte) {
	words, closed := osprocCommandWords(string(command))
	switch {
	case state.ctx.Err() != nil:
		runError = fileopcodes.OsprocRunStartFailed
	case !closed:
		runError = fileopcodes.OsprocRunStartFailed
	case len(words) == 0:
		runError = fileopcodes.OsprocRunEmptyCommand
	case len(words) < len(state.clientWords) || !stringsEqual(words[:len(state.clientWords)], state.clientWords):
		runError = fileopcodes.OsprocRunStartFailed
	default:
		folder := string(directory)
		if !filepath.IsAbs(folder) {
			folder = filepath.Join(state.program.folder, folder)
		}
		answer, exitCode = state.program.clientAnswer(state.ctx, folder, words[len(state.clientWords):])
	}
	if state.ctx.Err() != nil {
		state.stopped = true
		panic(turnRunnerEmbeddedStop{})
	}
	return runError, exitCode, answer
}

func stringsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
