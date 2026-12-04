package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	sourceargs "github.com/skycoin/skycoin-cx/t0-cx-compiler-sourceargs"
	valuetypes "github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	terminal "github.com/skycoin/skycoin-cx/t0-cx-library-terminal"
	output "github.com/skycoin/skycoin-cx/t0-cx-runtime-output"
	opcodetable "github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
	networkbatch "github.com/skycoin/skycoin-cx/t1-cx-library-networkbatch"
	hosttrace "github.com/skycoin/skycoin-cx/t1-cx-runtime-hosttrace"
	sandbox "github.com/skycoin/skycoin-cx/t1-cx-runtime-sandbox"
	embedding "github.com/skycoin/skycoin-cx/t10-cx-compiler-embedding"
	ast "github.com/skycoin/skycoin-cx/t3-cx-core-ast"
	astbuild "github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	opcodes "github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes"
	fileopcodes "github.com/skycoin/skycoin-cx/t5-cx-library-fileopcodes"
	core "github.com/skycoin/skycoin-cx/t5-cx-runtime-core"
)

// turnRunnerEmbedded runs the cx program of a turn inside the server, built
// from the skycoin-cx packages the cx command is made of, the way the cx
// command runs a program. The run client commands of the turn are answered
// in Go by runClientCommandAnswer, and no other program is started, so the
// runner works where a process cannot be started.
//
// skycoin-cx keeps the program, the opcode tables and the osproc library in
// globals, and cx prints to os.Stdout, so one program runs at a time
// (turnRunnerEmbeddedLock) and the server's own os.Stdout and os.Stderr go
// to the turn while it runs.
type turnRunnerEmbedded struct{}

// turnRunnerEmbeddedLock holds the one embedded run.
var turnRunnerEmbeddedLock sync.Mutex

// osprocLibraryFunctionRun is the number of osproc.Run in the osproc
// library, see LibraryOsprocDispatch in skycoin-cx t5-cx-library-fileopcodes.
const osprocLibraryFunctionRun = 1

// turnRunnerEmbeddedStop ends a vm run from inside a host call once the turn
// is cancelled; the vm has no flag the server could set.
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
	options := turnEmbeddedOptions{executor: core.ExecutorAuto}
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

// turnEmbeddedLibrariesParse is the --enable list of cx as the libraries and
// operations a program may call.
func turnEmbeddedLibrariesParse(list string) ([opcodetable.LibraryCount]bool, opcodetable.OpcodeSet, error) {
	enabled := embedding.LibrariesDefault()
	var operations opcodetable.OpcodeSet
	for _, word := range strings.Split(list, ",") {
		word = strings.TrimSpace(word)
		if word == "" {
			continue
		}
		if library, found := opcodetable.LibraryByName(word); found {
			enabled[library.LibraryNumber] = true
			continue
		}
		if code, found := opcodetable.LibraryOperationByName(word); found {
			operations.OpcodeSetAdd(code)
			continue
		}
		return enabled, operations, fmt.Errorf("unknown library or operation %q in --enable", word)
	}
	return enabled, operations, nil
}

// turnEmbeddedRun is the state of the embedded run while it runs. The run
// loop calls the hooks on its own goroutine, one at a time.
type turnEmbeddedRun struct {
	ctx     context.Context
	program turnProgram
	// clientWords are the words of the turn's ++host-client-command.
	clientWords []string
	trace       *turnEmbeddedTraceWriter
	exitCalled  bool
	exitCode    int32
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
	restore, err := turnEmbeddedOutputCapture(program.stdout, program.stderr)
	if err != nil {
		return turnProgramEnd{exitCode: -1, err: err}
	}
	defer restore()
	state := &turnEmbeddedRun{ctx: ctx, program: program, clientWords: clientWords}
	return turnProgramEnd{exitCode: int(state.programRun(options))}
}

// programRun compiles and runs the program of options as cx does, and
// returns the exit code cx would end with.
func (state *turnEmbeddedRun) programRun(options turnEmbeddedOptions) (code int32) {
	cxArguments, files, fileNames, err := sourceargs.Parse(options.sourceArguments, true)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return valuetypes.CXCompilationError
	}
	sources := make([]string, len(files))
	for i, file := range files {
		source, err := io.ReadAll(file)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return valuetypes.CXCompilationError
		}
		sources[i] = string(source)
	}
	if options.executor != core.ExecutorAuto && options.executor != core.ExecutorOld && options.executor != core.ExecutorVm {
		fmt.Fprintf(os.Stderr, "unknown --executor %q, want auto, old or vm\n", options.executor)
		return valuetypes.CXCompilationError
	}
	enabled, operations, err := turnEmbeddedLibrariesParse(options.enable)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return valuetypes.CXCompilationError
	}

	embedding.LibrariesPrepare()
	core.ExecutorMemoryLimitsClamp()
	prgrm := embedding.ProgramNew()
	defer func() { astbuild.AST = nil }()
	if home, err := os.UserHomeDir(); err == nil {
		prgrm.ProgramSourcePath = filepath.Join(home, "cx", "src")
	}
	prgrm.CxIrState.CxIrStateCompileTarget.CompileTargetExecutor = options.executor
	prgrm.ProgramLibrariesEnabled = enabled
	prgrm.ProgramOperationsEnabled = operations
	prgrm.ProgramOutputMode, _ = output.ModeByName("batch")
	networkbatch.NetRunMode, networkbatch.NetRunRecordPath = networkbatch.NetModeLive, ""
	defer networkbatch.NetRunStop()
	if lines, err := embedding.ProgramCompile(prgrm, fileNames, sources); err != nil {
		for _, line := range lines {
			fmt.Fprintln(os.Stderr, line)
		}
		return valuetypes.CXCompilationError
	}

	fileSystem, fileError := sandbox.FileSystemOpen("", options.sandbox)
	if fileError != nil {
		fmt.Fprintf(os.Stderr, "cannot open the sandbox: %s\n", fileError.FileErrorMessage)
		return valuetypes.CXCompilationError
	}
	defer func() { _ = sandbox.FileSystemClose(fileSystem) }()
	prgrm.ProgramFileSystem = fileSystem
	if options.trace != "" {
		if state.trace, err = turnEmbeddedTraceOpen(options.trace); err != nil {
			fmt.Fprintf(os.Stderr, "cannot open the --trace file: %v\n", err)
			return valuetypes.CXCompilationError
		}
		defer state.trace.close()
		prgrm.ProgramHostProvider = hosttrace.TraceProviderMake(prgrm.ProgramHostProviderOf(), state.trace)
	}
	prgrm.ProgramStdinInit(strings.NewReader(""))
	terminal.ArgsSet(cxArguments)

	// The hooks that keep the run inside the server: osproc.Run on both
	// loops, and os.Exit on the old loop, which would end the server.
	prgrm.ProgramOsprocRun = state.osprocMachineRun
	opcodes.LibraryLink(opcodetable.LibraryNumberOsproc, state.osprocLibraryDispatch)
	defer opcodes.LibraryLink(opcodetable.LibraryNumberOsproc, fileopcodes.LibraryOsprocDispatch)
	dispatch := ast.OpcodeDispatch
	defer func() { ast.OpcodeDispatch = dispatch }()
	if exitEntry, found := ast.NativeNames.NativeNameIndexText("os.Exit"); found {
		ast.OpcodeDispatch = state.exitDispatch(dispatch, exitEntry.NativeNameEntryCode)
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			if _, stop := recovered.(turnRunnerEmbeddedStop); !stop {
				fmt.Fprintf(os.Stderr, "cx panic: %v\n", recovered)
				code = 2
				return
			}
			code = -1
		}
	}()
	code = core.ExecutorRun(prgrm, options.executor, cxArguments)
	switch {
	case state.stopped:
		return -1
	case state.exitCalled:
		return state.exitCode
	}
	return code
}

// exitDispatch wraps the opcode switch of the old loop so os.Exit halts the
// program with its code instead of ending the server.
func (state *turnEmbeddedRun) exitDispatch(dispatch ast.OpcodeDispatchFunction, exitCode int) ast.OpcodeDispatchFunction {
	return func(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
		if code != exitCode {
			return dispatch(prgrm, code, inputs, outputs)
		}
		state.exitCalled = true
		state.exitCode = inputs[0].I32Get(prgrm)
		prgrm.ProgramHalted = true
		return true
	}
}

// osprocLibraryDispatch is the osproc library of the old loop with
// osproc.Run answered by osprocAnswer. A cancelled turn halts the program
// at the call.
func (state *turnEmbeddedRun) osprocLibraryDispatch(prgrm *ast.CXProgram, function int, inputs []ast.CXValue, outputs []ast.CXValue) bool {
	if function != osprocLibraryFunctionRun {
		return fileopcodes.LibraryOsprocDispatch(prgrm, function, inputs, outputs)
	}
	runError, exitCode, answer := state.osprocAnswer(inputs[0].StrBytesGet(prgrm), inputs[1].I32Get(prgrm), inputs[3].StrBytesGet(prgrm))
	outputs[0].I32Set(prgrm, runError)
	outputs[1].I32Set(prgrm, exitCode)
	outputs[2].StrBytesSet(prgrm, answer)
	if state.stopped {
		prgrm.ProgramHalted = true
	}
	return true
}

// osprocMachineRun is osproc.Run of the vm. A cancelled turn ends the run
// at the call.
func (state *turnEmbeddedRun) osprocMachineRun(command []byte, maxSize int32, timeoutMilliseconds int32, directory []byte) (int32, int32, []byte) {
	runError, exitCode, answer := state.osprocAnswer(command, maxSize, directory)
	if state.stopped {
		panic(turnRunnerEmbeddedStop{})
	}
	return runError, exitCode, answer
}

// osprocAnswer answers osproc.Run: a run client command by the turn's
// clientAnswer, any other command as a program that did not start.
func (state *turnEmbeddedRun) osprocAnswer(command []byte, maxSize int32, directory []byte) (runError int32, exitCode int32, answer []byte) {
	start := time.Now()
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
	if maxSize > 0 && len(answer) > int(maxSize) {
		answer = answer[:maxSize]
	}
	state.stopped = state.ctx.Err() != nil
	if state.trace != nil {
		state.trace.TraceProgramRunWrite(&hosttrace.TraceProgramRun{TraceProgramRunStartNano: start.UnixNano(), TraceProgramRunDurationNano: int64(time.Since(start)), TraceProgramRunCommand: command, TraceProgramRunDirectory: directory, TraceProgramRunError: runError, TraceProgramRunExitCode: exitCode, TraceProgramRunOutput: answer})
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

// turnEmbeddedTraceWriter writes the trace of an embedded run in the text
// form of hosttrace, one write per line, as cx --trace does.
type turnEmbeddedTraceWriter struct {
	traceFile  *os.File
	sequence   uint64
	line       []byte
	writeError error
}

// turnEmbeddedTraceOpen opens the trace file at path for appending, with
// the header when it is empty.
func turnEmbeddedTraceOpen(path string) (*turnEmbeddedTraceWriter, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, err
	}
	writer := &turnEmbeddedTraceWriter{traceFile: file}
	if status, err := file.Stat(); err == nil && status.Size() == 0 {
		writer.line = append(writer.line[:0], hosttrace.TraceTextHeader...)
		writer.lineWrite()
	}
	return writer, nil
}

func (writer *turnEmbeddedTraceWriter) lineWrite() {
	if writer.writeError == nil {
		_, writer.writeError = writer.traceFile.Write(writer.line)
	}
}

func (writer *turnEmbeddedTraceWriter) TraceEntryWrite(entry *hosttrace.TraceEntry) {
	writer.sequence++
	writer.line = hosttrace.TraceEntryTextAppend(writer.line[:0], writer.sequence, entry)
	writer.lineWrite()
}

func (writer *turnEmbeddedTraceWriter) TraceProgramRunWrite(run *hosttrace.TraceProgramRun) {
	writer.sequence++
	writer.line = hosttrace.TraceProgramRunTextAppend(writer.line[:0], writer.sequence, run)
	writer.lineWrite()
}

func (writer *turnEmbeddedTraceWriter) close() {
	if err := writer.traceFile.Close(); err != nil && writer.writeError == nil {
		writer.writeError = err
	}
	if writer.writeError != nil {
		fmt.Fprintf(os.Stderr, "cannot write the --trace file: %v\n", writer.writeError)
	}
}

// turnEmbeddedOutputCapture sends os.Stdout to stdout and os.Stderr to
// stderr until restore is called, because cx prints to them.
func turnEmbeddedOutputCapture(stdout, stderr io.Writer) (restore func(), err error) {
	stdoutSaved, stderrSaved := os.Stdout, os.Stderr
	var closers []func()
	closeAll := func() {
		for _, closer := range closers {
			closer()
		}
	}
	pipe := func(target io.Writer) (*os.File, error) {
		reader, writer, err := os.Pipe()
		if err != nil {
			return nil, err
		}
		copied := make(chan struct{})
		go func() {
			// The turn's writers are outputCapped, whose writes never fail.
			_, _ = io.Copy(target, reader)
			close(copied)
		}()
		closers = append(closers, func() {
			_ = writer.Close()
			<-copied
			_ = reader.Close()
		})
		return writer, nil
	}
	stdoutPipe, err := pipe(stdout)
	if err != nil {
		return nil, err
	}
	stderrPipe, err := pipe(stderr)
	if err != nil {
		closeAll()
		return nil, err
	}
	os.Stdout, os.Stderr = stdoutPipe, stderrPipe
	return func() {
		os.Stdout, os.Stderr = stdoutSaved, stderrSaved
		closeAll()
	}, nil
}
