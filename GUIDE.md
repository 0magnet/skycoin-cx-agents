# User guide: cx-agent and the agent-server GUI

This guide is for people who are new to the CX agents. It shows how to
build them, start the web GUI, and do a first run. Every step was done on
Linux while writing it. Nothing here costs money, because it all uses the
free stub model.

For more detail on femtoclaw, mimiclaw and zclaw, on the browser and on
Android, read [microagents-guide.txt](microagents-guide.txt).
[agent-server-main-go/README.md](agent-server-main-go/README.md) is the
full reference for the server.

## Contents

1. [What cx-agent is](#what-cx-agent-is)
2. [What you need](#what-you-need)
3. [Install and build](#install-and-build)
4. [Start the web GUI](#start-the-web-gui)
5. [Your first run, step by step](#your-first-run-step-by-step)
6. [What each screen shows](#what-each-screen-shows)
7. [The same steps with the CLI](#the-same-steps-with-the-cli)
8. [cx-agent on the command line](#cx-agent-on-the-command-line)
9. [The terminal UI](#the-terminal-ui)
10. [Using a real model safely](#using-a-real-model-safely)
11. [Troubleshooting](#troubleshooting)
12. [Where to ask](#where-to-ask)

## What cx-agent is

An agent is a program that talks to an AI model and uses tools for it.
The tools read and write files, tell the time, and run CX programs.

cx-agent is a coding agent written in CX, the Skycoin language. It sits
next to three smaller agents that were ported to CX from C: femtoclaw,
mimiclaw and zclaw. They all speak to the model the same way.

The agents only see one folder, called `/spiffs`. They cannot touch
other files on your computer.

agent-server runs agents for you. It keeps each agent in its own folder,
called a sandbox. It records everything the agent does, so you can see
each change, undo it, and run it again. You use it through a web page
(the GUI) or through a command line tool (the CLI).

The server runs all four agents. This guide uses cx-agent, which the GUI
picks for you. You can also run cx-agent from the command line or the
terminal UI, shown later in this guide.

## What you need

- Linux. macOS and Windows may work but were not tested for this guide.
- Go 1.27.4 or newer. Check with `go version`.
- `make` and `git`.
- A web browser.

`make test` also needs a C compiler and libcjson. This guide does not
use it.

## Install and build

Get the code:

```
git clone https://github.com/skycoin/skycoin-cx-agents
```

```
cd skycoin-cx-agents
```

Build cx, the tools and the server:

```
make cx tools server
```

This made five programs:

- `build/microagents/cx` runs CX programs, including the agents.
- `build/microagents/backendstore` talks to the model for the agents.
- `build/microagents/codingbench` is the coding benchmark.
- `build/agent-server/agent-server` is the server with the GUI inside.
- `build/agent-server/agent-server-cli` is the command line tool.

On our test machine the build took 49 seconds the first time and 11
seconds after that. The first time Go also downloads the code it needs,
so it takes longer on a slow network.

## Start the web GUI

Run the server from the `skycoin-cx-agents` folder:

```
build/agent-server/agent-server
```

It prints two lines. The second line is the GUI address:

```
agent-server: listening on http://127.0.0.1:18090, data ...
agent-server: GUI http://127.0.0.1:18090/#token=...
```

Copy the whole GUI address, including the part after `#token=`, and open
it in your browser. The page keeps the token for that browser tab and
removes it from the address bar.

The token is a password. Do not share it or post it in a chat.

The server only listens on your own computer. Leave it running in its
own terminal. Press Ctrl+C in that terminal to stop it.

If port 18090 is already used, pick another one:

```
build/agent-server/agent-server -listen 127.0.0.1:18391
```

## Your first run, step by step

### 1. Make a sandbox

Click **Sandboxes** at the top. Type a name such as `first-try`. Names use
only small letters, numbers and `-`. Click **Create**.

![The sandbox list with one new sandbox](docs/guide-images/sandbox-list.png)

### 2. Start a run

Click **Chat**. On the right, pick:

- **sandbox**: `first-try`
- **agent**: `cx-agent`, already picked for you
- **backend**: `stub (stub)`, the free test model

Type this message. It tells the stub model to write a file:

```
[[tool write_file {"path":"/spiffs/hello.txt","content":"hi"}]]
```

![The chat page ready to send the first message](docs/guide-images/new-run.png)

Click **Send**.

### 3. Watch it

The agent's answer appears in the chat:

```
Stub cae57dcd4d3a: the tools returned 1 result(s):
OK: wrote 2 bytes to /spiffs/hello.txt
```

The **Activity** list on the right fills in as the agent works. Each line
is one step: a model request (`llm`), a tool call (`tool`), or a file read
or write (`file`). Click **delta** under a file write to see what changed.

### 4. Send a second message

Type a plain message and click **Send**:

```
Hello. What is in hello.txt?
```

This is the second turn of the same conversation. The stub model just
repeats what you said. A real model would answer.

![A conversation with two turns](docs/guide-images/conversation.png)

### 5. Pause and resume

Click **Pause**. The run waits at its next model request or tool call.
Click **Resume** to let it go on.

While a run is paused you cannot send a new message. If you try, the page
says so under the message box:

```
run_state_invalid: run r-... is paused, resume it first and then send the message (Resume in the GUI, or agent-server-cli run resume r-...)
```

Click **Resume**, then **Send** again. Your message stays in the box.

![A paused run that refused a message, with the Resume button](docs/guide-images/paused.png)

### 6. Open the log and the diff

Click the run name at the top of the chat, the blue `r-...` link. This
opens the run page. Click **log** to see every step. The boxes at the
top hide or show each kind of step.

![The log of a run](docs/guide-images/run-log.png)

Click **diff** to see every file the run changed. Lines that start with
`+` were added. Pick one turn in the list to see only that turn.

![The diff of the whole run](docs/guide-images/run-diff.png)

### 7. Look at the history

Click **operations**. It lists each model request, tool call and file
write. Click a row to see it. A file write shows its diff and a button to
put the sandbox back to how it was just before that write.

![One file write with its revert button](docs/guide-images/history-operation.png)

### 8. Revert

Go back to **diff** and click **Revert the sandbox to before this run**.
The page first asks if you are sure and lists the files that change:

```
Revert the sandbox to before this run? 1 files change: hello.txt. The revert prints a snapshot that undoes it.
```

Click **OK**. The files go back to how they were before the run started.
The top right corner says `reverted 1 files`. If you revert by mistake,
the CLI can undo it, see [the CLI section](#the-same-steps-with-the-cli).

![After the revert](docs/guide-images/revert.png)

### 9. Replay and check

Click **Replay**. The server runs the whole conversation again from its
recording. It does not ask the model again, so it is free even with a
real model. The new run is marked `replay` and `same` when it did exactly
the same thing. Its **turns** tab shows the answers the replay printed,
with the model rounds and tool runs of the first run.

![A replay that matched the original](docs/guide-images/replay.png)

Go back to the first run and click **Check**. It replays the run several
times with different CX engines and compares the results. Click
**checks** to see the table. `same` on every row means they all agree.

![The check table](docs/guide-images/check.png)

## What each screen shows

**Chat** is where you talk to an agent. The left side is the
conversation. The right side picks the sandbox, agent and model, and
shows the activity of the run. **New chat** starts a new run.

**Runs** lists every run with its sandbox, agent, state, turns, tokens
and cost. Click a run to open it.

![The list of runs](docs/guide-images/runs-list.png)

**A run page** shows the totals at the top: turns, model rounds, tool
runs (each tool call the model asked for), tokens and cost. Its buttons are Pause, Stop, Replay, Check, Export (a file with
the whole run) and Open in chat. Its tabs are:

- **turns**: each message and answer.
- **log**: every step, as it happened.
- **operations**: model requests, tool calls and file writes, each one
  you can open and revert to.
- **diff**: what the run changed in the sandbox.
- **checks**: the results of Check.

**Sandboxes** lists your sandboxes. Click one to see its files, its runs
and how much history it keeps. You can upload a file into `/spiffs`,
start a chat in it, or delete it.

![One sandbox](docs/guide-images/sandbox-page.png)

## The same steps with the CLI

Everything the GUI does, the CLI does too. Run these in a second
terminal while the server runs. The CLI finds the server and its token
by itself.

To save typing, set a short name for the CLI:

```
C=build/agent-server/agent-server-cli
```

Make a sandbox:

```
$C sandbox create cli-try
```

Start a run and watch it (`-follow` prints each step as it happens):

```
$C run start -sandbox cli-try -agent cx-agent -follow -message '[[tool write_file {"path":"/spiffs/hello.txt","content":"hi"}]]'
```

Find the run name. It starts with `r-`:

```
$C run list
```

In the commands below, put that name where it says `RUN`.

See the file steps of the log, and the diff:

```
$C log RUN -kind file
```

```
$C diff RUN
```

Send the next message:

```
$C run send RUN 'Hello. Please read /spiffs/hello.txt' -follow
```

Pause and resume:

```
$C run pause RUN
```

```
$C run resume RUN
```

See what a revert would do, then do it:

```
$C revert RUN -before run -dry-run
```

```
$C revert RUN -before run
```

The revert prints an `undo` line, such as
`undo revert -before snapshot:08da8e...`. To undo the revert, copy the
whole `snapshot:...` part into this command:

```
$C revert RUN -before snapshot:ID
```

Replay and check. Both start in the background, so look at the result
after a few seconds:

```
$C replay RUN
```

```
$C check RUN
```

```
$C check show CHECK
```

`CHECK` is the `c-...` name that `check` printed. The line
`verdict same` means every replay matched.

Other useful commands:

```
$C help
```

```
$C sandbox list
```

```
$C run show RUN
```

If you started the server on another port, tell the CLI where it is:

```
$C -server http://127.0.0.1:18391 sandbox list
```

## cx-agent on the command line

You can also run cx-agent without the server. You need two terminals.

In the first terminal, start the free stub model:

```
build/microagents/backendstore stub -listen 127.0.0.1:18080
```

In the second terminal, make a folder for the agent. It must hold a
`spiffs` folder, because that is the only place the agent can write:

```
mkdir -p ~/cx-agent-work/spiffs
```

Then, from the `skycoin-cx-agents` folder, set two short names and run
cx-agent with one message:

```
A=$PWD
```

```
cd ~/cx-agent-work
```

```
$A/build/microagents/cx --enable=file,net,osproc $A/t0-cx-agent-cx '++task=[[tool write_file {"path":"/spiffs/hello.txt","content":"hi"}]]' ++model-backend-url=http://127.0.0.1:18080 ++host-client-command=$A/build/microagents/backendstore
```

It prints the answer and makes `spiffs/hello.txt`:

```
Stub cae57dcd4d3a: the tools returned 1 result(s):
OK: wrote 2 bytes to /spiffs/hello.txt
```

Lines that start with `warning: object model ... grew` are harmless. Add
`2>/dev/null` to the end of the command to hide them.

## The terminal UI

The terminal UI is a chat in your terminal. It works with cx-agent and
the other three agents.

Start the stub model in one terminal, as in the section above. Then, in
the `skycoin-cx-agents` folder, start the chat:

```
sh cxtui-cx.tools/run.sh cx-agent
```

Type a message and press Enter. It shows each model round and tool call,
then the answer:

```
you> [[tool write_file {"path":"/spiffs/hello.txt","content":"hi"}]]
  . model round 1: status 200, tool_use
    tool write_file {"path":"/spiffs/hello.txt","content":"hi"}
  . model round 2: status 200, end_turn
--- outbound channel=cli chat_id=1 bytes=89
Stub cae57dcd4d3a: the tools returned 1 result(s):
OK: wrote 2 bytes to /spiffs/hello.txt
turn 1 done after 2 model rounds
```

Commands you can type:

- `/help` lists the commands.
- `/run FILE` runs a CX program.
- `/programs` lists the example programs.
- `/cx` lets you type a CX program, ended by a line with only `.`.
- `/clear` clears the screen.
- `/quit` ends the session.

The files the agent writes are in `build/cxtui/cx-agent/spiffs`. `run.sh`
makes that folder for you.

### Record and replay a session

You can record a session to a tape file and play it back later with no
model at all.

Record:

```
sh cxtui-cx.tools/run.sh cx-agent ++host-calls=record ++recording-file=my-session.tape
```

Play it back. Type the same messages in the same order:

```
sh cxtui-cx.tools/run.sh cx-agent ++host-calls=replay ++recording-file=my-session.tape
```

The tape is saved in `build/cxtui/cx-agent`. Type exactly the same
messages as when you recorded. The stub does not have to be running.

The model address is part of the tape, and `run.sh` reads it from there
for a replay. If you set `BACKEND` for a replay, it must be the address
you recorded with.

## Using a real model safely

A real model costs money for each request. Read this whole section before
you try it. Nothing in this section was run with a real key while
writing this guide.

### The key file

Your API key goes in a file of its own, never on the command line, in a
chat, or in a script. Make the file readable only by you:

```
chmod 600 ~/keys/anthropic.key
```

The server refuses to start if other users can read the key file:

```
agent-server: key file ... is readable by group or others (mode -rw-r--r--), chmod 600 it
```

The server is the only program that reads the key. It never writes the
key into a log, a recording, an export or the GUI.

### The backends file

A backends file says which models you can use. It names the key file,
never the key itself. Save this as `backends.txt`:

```
backend haiku
provider anthropic
model claude-haiku-5-5
key_file /home/you/keys/anthropic.key
```

Use your own path to the key file. The providers are:

- `anthropic` for Claude models.
- `openai` for OpenAI and servers that copy its API, such as Ollama and
  llama.cpp.
- `openrouter` for the models on OpenRouter.
- `stub` for the free test model, which is always there.

A section can also set `upstream URL`, `max_reply_tokens N`,
`reasoning off|low|default`, and the prices
`price_input_usd_per_million X` and `price_output_usd_per_million Y`.

Start the server with it:

```
build/agent-server/agent-server -backends backends.txt
```

Check that the server sees it. `KEY true` means it found the key file:

```
build/agent-server/agent-server-cli backend list
```

In the GUI, pick the new backend in the **backend** list. In the CLI, add
`-backend haiku` to `run start`. A run uses the free stub unless you pick
another backend.

### The cost limit

Each run stops spending at a cost limit. It is 1 US dollar unless you
set another one:

```
$C run start -sandbox first-try -agent cx-agent -backend haiku -max-cost-usd 0.20 -message 'Write /spiffs/hello.cx that prints Hello'
```

When a run reaches the limit it pauses with the reason `cost_limit`. To
let it spend more, resume it with a new limit:

```
$C run resume RUN -max-cost-usd 0.50
```

The server also keeps a cache of model answers. If you send exactly the
same request again, it uses the saved answer for free. The run page
shows how much the cache saved.

## Troubleshooting

These are the problems we hit while writing this guide.

**The agent says `Error: cannot open file for writing: /spiffs/hello.txt`.**
You ran cx-agent on the command line in a folder with no `spiffs`
folder. Make `spiffs` inside the folder you run cx-agent from and try
again. The server and the terminal UI make it for you.

**`run_state_invalid: run ... is paused, resume it first`.**
You sent a message to a paused run. Click **Resume**, or run
`$C run resume RUN`, then send it again.

**`Sorry, I encountered an error.`**
The agent could not reach the model. Check that the stub or backendstore
is running, and that the address in `++model-backend-url` or `BACKEND` is
the same one it listens on.

**`FATAL tape record 2 (net-request) differs from what cx-agent did`.**
A replay saw something different from the recording. Type the same
messages as when you recorded and start from an empty `spiffs` folder.
If you set `BACKEND`, use the address you recorded with, or leave it
unset so `run.sh` reads it from the tape.

**`bind: address already in use`.**
Another program uses the port. The server is maybe already running.
Stop it, or start the new one with `-listen 127.0.0.1:18391`.

**`key file ... is readable by group or others`.**
Run `chmod 600` on the key file.

**Check shows only `old` and `vm`, not `wasm`.**
Check uses the wasm engine only when `build/microagents/cx.wasm` exists.
Build it with `make cx-wasm` if you want it. It is optional.

## Where to ask

Ask in the Skywire Telegram group: https://t.me/skywire

When you ask, say what you ran, what you expected and what you saw.
Paste the error text. Never paste your API key or the GUI token.
