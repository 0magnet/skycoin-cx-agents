# mimiclaw in CX

A port of the agent core of
[memovai/mimiclaw](https://github.com/memovai/mimiclaw) at commit
`dcc1c8c7bcccfc60bc336c76666b67d4bdb50648` to CX. mimiclaw is MIT
licensed; its license is in [mimiclaw-c/LICENSE](../mimiclaw-c/LICENSE) and
covers the upstream files and the port, which is a derivative work.

mimiclaw is the codebase femtoclaw was forked from, so this port has the
shape of the [femtoclaw port](../t0-femtoclaw-cx.tools/README.md): the same
systems, managers, host calls, tape and modules. What differs is the
context text, the tool list, the working status, the fixed Anthropic URL and
`get_current_time`.

- [`mimiclaw-c/`](../mimiclaw-c) holds the C reference the host harness compiles: the
  upstream files of that commit, and on top of them the date patch, a new
  `n0013-main-date_format.h` and the calls to it, see
  [docs/DateFormat.md](../docs/DateFormat.md). Their upstream folders are part of the file name, with
  a `-` for each `/`, so `main/agent/agent_loop.c` is
  `n0008-main-agent-agent_loop.c`. The n0001- prefix numbers the files in include order, every file
  after the files it includes, and build-reference.sh drops it. The files
  are not split one struct per file, as they are the upstream sources.
- [`t0-mimiclaw-cx/`](../t0-mimiclaw-cx) is the CX port, one declaration per
  `N<system><file>-<system>-<object>.cx` file, numbered in import order,
  each system in its own hundred.
- [`t0-mimiclaw-cx.test/`](../t0-mimiclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `t0-mimiclaw-cx.tools/`, this folder, has the host harness and
  `build-reference.sh`, which rebuilds the upstream tree in `build/` and
  compiles the harness against it.
  The harness is adapted from the femtoclaw one, and the `shim-` headers
  stand in for ESP-IDF and FreeRTOS.

## What is ported

The Anthropic provider path of the agent loop: build the system prompt from
SOUL.md, USER.md, MEMORY.md and the daily notes of the last three days, load
the chat session, call the model with the tool list, run the tools it asks
for, loop until a final answer, save the session and send the reply, with
the skill summary of `skills/` in the system prompt. Five tools are ported:
`get_current_time`, `read_file`, `write_file`, `edit_file` and `list_dir`.
The other seven stay registered, so the tool list sent to the model is the
reference one. `web_search`, the cron tools and the GPIO tools return
`Error: tool '<name>' is not available in the host build` in both the port
and the harness.

`get_current_time` in mimiclaw has no local clock branch. It sends a HEAD
request to `https://api.telegram.org/`, reads its Date header strictly as an
IMF-fixdate and prints the time as `yymmdd hhmmss`. The HEAD request goes
through a `net-head` host call. Upstream switched `TZ` to Pacific time here;
the date patch keeps every date in UTC, see
[docs/DateFormat.md](../docs/DateFormat.md).

Left out: Wi-Fi, Telegram, Feishu, WebSocket, GPIO, OTA, the serial CLI, the
OpenAI provider path, the HTTP CONNECT proxy (and its chunked decoder), NVS,
the FreeRTOS task setup, the cron_add input patch (it only changes what
cron_add receives), `settimeofday` (the clock host call is the clock), and three of
the fixed C buffers: the 16 KB system prompt, the 8 KB tool output and the
listing buffer of `list_dir`.

The port cuts where C cuts, and reports each cut in `port-report.txt`: the
channel and chat id of `mimi_msg_t`, the id and name of a tool call in
`llm_tool_call_t`, MEMORY.md and the recent notes at the 4 KB of `mem_buf`
and `recent_buf`, a session line at the 2047 bytes `fgets` reads, the
history at its 32 KB buffer (C then sends no history), and the skill
summary at 2 KB.

SPIFFS has no directories, only file names with slashes in them, and
`list_dir` and the skill summary read it with `opendir("/spiffs")`. The
harness shims `opendir` and `readdir` to list every file below `spiffs/` by
its relative path in byte order, and the port's `dir-list` host call lists the
same way, both through `backendstore listdir`. A device lists in SPIFFS
order, which is not covered.

The API key is not part of the request body. The harness sets one in
`shim-mimi_secrets.h` because `llm_chat_tools` refuses to run without
it.

## Tape

The records are those of the femtoclaw port, `file-write` and `dir-list`
among them, plus one:

```
net-head	https://api.telegram.org/	ok	Mon, 23 Nov 2026 10:44:24 GMT
```

The fields are the URL, `ok` or `error`, and the Date header. In live and
record mode the port gets them from `backendstore head`. Model requests keep
the URL the agent asked for, `https://api.anthropic.com/v1/messages`, on the
tape; the host call and the harness send them to the `++model-backend-url` server with the
same path.

## File mapping

The port is in the system layout of `t0-femtoclaw-cx`: one hundred per
system, its nouns first and its operations after them. `FILES.txt` says
what each file holds. The systems are femtoclaw's, with the device error
codes in place of the target chip and one more, the clock server of
`get_current_time`, so the systems from agent-settings on are one hundred
higher.

| Reference file : function | Port files |
|---|---|
| (new) the Gid layout and the type tags of the managed kinds, see t0-cx-tools-mimiclaw | N001 agent-gid |
| (new) the file system texts; mimi_config.h paths and mem_buf of agent/context_builder.c | N002 agent-file-system |
| (new) the esp_err_t names get_current_time prints | N003 agent-device-error-code |
| bus/message_bus.h : mimi_msg_t, the channel names; the user request manager | N004 agent-chat |
| llm/llm_proxy.c : the fixed Anthropic URL, sent to the backend with the same path; the system prompt head; agent/agent_loop.c : append_turn_context_prompt | N005 agent-model |
| skills/skill_loader.c : extract_title, extract_description, and fgets into a fixed buffer | N006 agent-skill |
| memory/session_mgr.c : session_get_history_json | N007 agent-session |
| tools/tool_registry.h : mimi_tool_t; tools/tool_registry.c : tool_registry_init; llm/llm_proxy.h : llm_tool_call_t | N008 agent-builtin-tool |
| llm/llm_proxy.h : llm_response_t; the typed request, reply and conversation | N009 agent-llm |
| (new) host calls: the tape, the host call modes and the live file listing, model post and code tool run | N010 agent-host-call |
| (new) the ++clock-override-file values | N011 agent-clock-override |
| tools/tool_get_time.c : the server whose Date header gives the time, and the live HEAD request | N012 agent-clock-server |
| (new) the ++name=value arguments; harness.c : code_tool_enabled | N013 agent-settings |
| (new) the turn and its phase | N014 agent-chat-turn |
| agent/agent_loop.c : the error and status replies; the stop of a replay that no longer matches | N015 agent-execution |
| (new) AgentState, the one state of the run | N016 agent-state |
| harness.c : message_bus_push_outbound | N017 agent-chat-reply-push |
| (new) the init, setup, load and finish stages | N018 agent-run-stage |
| bus/message_bus.c : message_bus_pop_inbound | N019 agent-chat-user-request-take-system-update |
| agent/context_builder.c : context_build_system_prompt; memory/memory_store.c; memory/session_mgr.c; skills/skill_loader.c : skill_loader_build_summary | N020 agent-llm-instructions-build-system-update |
| llm/llm_proxy.c : llm_chat_tools, the request | N021 agent-llm-request-build-system-update |
| llm/llm_proxy.c : llm_chat_tools, the body and the HTTP call | N022 agent-llm-http-call-system-update |
| llm/llm_proxy.c : llm_chat_tools, response parsing | N023 agent-llm-reply-parse-system-update |
| tools/tool_registry.c : tool_registry_execute; tools/tool_files.c; tools/tool_get_time.c : tool_get_time_execute, fetch_time_direct; harness.c : tool stubs | N024 agent-builtin-tool-call-run-system-update |
| agent/agent_loop.c : the end of a turn; memory/session_mgr.c : session_append | N025 agent-chat-turn-end-system-update |
| main/mimi.c : app_main; agent/agent_loop.c : agent_loop_task | N026 agent-main |
| cJSON and date_format.h, shared with femtoclaw and zclaw | the t0-text and t0-date modules |

## Running the port

```
cx t0-mimiclaw-cx ++host-calls=replay ++recording-file=tape.txt
cx t0-mimiclaw-cx ++host-calls=record ++recording-file=tape.txt ++inbound-file=inbound.txt ++host-client-command=backendstore ++model-backend-url=http://127.0.0.1:18080
```

Run it in the directory that holds `spiffs/`. `inbound.txt` has the format of
the femtoclaw port. Recording needs network access for the HEAD request;
when it fails the tape records `error` and the tool reports
`Error: failed to fetch time (ESP_FAIL)`, as the reference does.
