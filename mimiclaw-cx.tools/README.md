# mimiclaw in CX

A port of the agent core of
[memovai/mimiclaw](https://github.com/memovai/mimiclaw) at commit
`dcc1c8c7bcccfc60bc336c76666b67d4bdb50648` to CX. mimiclaw is MIT
licensed; its license is in [mimiclaw-c/LICENSE](../mimiclaw-c/LICENSE) and
covers the upstream files and the port, which is a derivative work.

mimiclaw is the codebase femtoclaw was forked from, so this port starts from
the [femtoclaw port](../t0-femtoclaw-cx.tools/README.md). The host calls, the tape, the JSON
helpers and the session and memory code are the same. What differs is the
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
- [`mimiclaw-cx/`](../mimiclaw-cx) is the CX port, one declaration per
  `n0001-name.cx` file, numbered in import order.
- [`mimiclaw-cx.test/`](../mimiclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `mimiclaw-cx.tools/`, this folder, has the host harness and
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

| Reference file : function | Port file |
|---|---|
| (new) one-field types, one per kind of text, so no meaningful text is a bare str | n0001 to n0035 |
| (new) code sets: tool kinds, esp_err_t names, recording outcomes, conversation roles, ++name arguments, tape record kinds, host call modes | n0036 to n0042 |
| mimi_config.h, bus/message_bus.h channel names | n0043-configuration-values.cx |
| (new) text building without sprintf | n0044-text-join.cx |
| (new) host calls: state, byte table, tape | n0045 to n0068 |
| harness.c : code_tool_enabled, ++code-tools-enabled read once into two bools | n0069-text-comma-list-contains.cx |
| (new) port-report.txt, the reports of what C passes over | n0058-port-report-values.cx, n0059-port-report-line-append.cx |
| llm/llm_proxy.c : llm_api_url, the fixed Anthropic URL in MimiModelEndpointUrl, sent to the backend with the same path | n0071-model-backend-endpoint-url-build.cx |
| (new) host call setup and finish | n0070-host-call-mode-resolve.cx, n0072-host-calls-setup.cx, n0073-host-calls-finish.cx |
| (new) file host call | n0074-file-read.cx, n0075-file-append-open.cx, n0076-file-append.cx, n0077-file-write.cx |
| (new) directory host call, the port of opendir and readdir on SPIFFS | n0078-directory-list.cx |
| (new) clock host call, the port of `time(NULL)` | n0079-clock-seconds-read.cx |
| (new) network host call for POST | n0080-model-request-live-post.cx, n0081-model-request-post.cx |
| (new) network host call for HEAD | n0082-clock-server-date-live-read.cx, n0083-clock-server-date-read.cx |
| bus/message_bus.h : mimi_msg_t | n0084-agent-chat-user-request.cx |
| bus/message_bus.c : message_bus_pop_inbound (host call) | n0085-agent-chat-user-request-take.cx |
| bus/message_bus.c : message_bus_pop_inbound, the strncpy into the request | n0086-agent-chat-user-request-fit.cx |
| cJSON : parse into a tree, print unformatted, GetObjectItem, print_number, the shared JSON layer | n0087 to n0110 |
| date_format.h : the shared date layer, yymmdd and yymmdd hhmmss on int32 time | n0111 to n0117 |
| memory/memory_store.c : get_date_str and the daily note path | n0118-memory-daily-note-path-build.cx |
| memory/memory_store.c : memory_read_long_term | n0119-memory-long-term-read.cx |
| memory/memory_store.c : memory_read_recent | n0120-memory-recent-notes-read.cx |
| (new) fgets into a fixed buffer | n0121-skill-file-line-read.cx |
| skills/skill_loader.c : extract_title | n0122-skill-title-extract.cx |
| skills/skill_loader.c : extract_description | n0123-skill-description-extract.cx |
| skills/skill_loader.c : skill_loader_build_summary | n0124-skill-summary-build.cx |
| agent/context_builder.c : append_file | n0125-system-prompt-file-append.cx |
| agent/context_builder.c : context_build_system_prompt | n0126-system-prompt-build.cx |
| memory/session_mgr.c : session_path | n0127-session-file-path-build.cx |
| memory/session_mgr.c : session_append | n0128-agent-model-conversation-entry-role-word-format.cx, n0129-session-entry-append.cx |
| memory/session_mgr.c : session_get_history_json | n0130-session-history-entries-read.cx |
| tools/tool_registry.h : mimi_tool_t | n0131-agent-builtin-tool-definition.cx |
| tools/tool_registry.c : tool_registry_init | n0132-agent-builtin-tool-definitions-build.cx |
| tools/tool_registry.c : build_tools_json | n0133-agent-builtin-tools-json-build.cx |
| agent/agent_loop.c : the error and status replies | n0134-agent-execution-reply-values.cx |
| harness.c : message_bus_push_outbound | n0135-agent-chat-reply-push.cx |
| tools/tool_files.c : validate_path | n0136-agent-builtin-tool-path-valid.cx |
| tools/tool_files.c : tool_read_file_execute | n0137-agent-builtin-tool-read-file-run.cx |
| tools/tool_files.c : tool_write_file_execute | n0138-agent-builtin-tool-write-file-run.cx |
| tools/tool_files.c : tool_edit_file_execute | n0139-agent-builtin-tool-edit-file-run.cx |
| tools/tool_files.c : tool_list_dir_execute | n0140-agent-builtin-tool-list-directory-run.cx |
| tools/tool_get_time.c : tool_get_time_execute, fetch_time_direct | n0141-agent-builtin-tool-get-current-time-run.cx |
| (new) code tool host call, run_cx and check through backendstore tool, see microagents-cx.tools/README.md | n0142-code-tool-live-run.cx, n0143-code-tool-run.cx |
| harness.c : tool stubs | n0144-agent-builtin-tool-unavailable-output-format.cx |
| tools/tool_registry.c : tool_registry_execute | n0145-agent-builtin-tool-kind-resolve.cx, n0146-agent-builtin-tool-call-run.cx |
| llm/llm_proxy.h : llm_tool_call_t | n0147-agent-builtin-tool-call.cx |
| llm/llm_proxy.h : llm_response_t | n0148-agent-model-reply.cx |
| llm/llm_proxy.c : llm_chat_tools, the strncpy into llm_tool_call_t | n0149-agent-builtin-tool-call-part-fit.cx |
| llm/llm_proxy.c : llm_chat_tools, request body | n0150-model-request-body-build.cx |
| llm/llm_proxy.c : llm_chat_tools, response parsing | n0151-model-reply-parse.cx |
| llm/llm_proxy.c : llm_chat_tools | n0152-model-round-run.cx |
| agent/agent_loop.c : build_assistant_content | n0153-agent-model-reply-content-encode.cx |
| agent/agent_loop.c : append_turn_context_prompt | n0154-system-prompt-turn-context-append.cx |
| agent/agent_loop.c : build_tool_results | n0155-agent-builtin-tool-call-outputs-build.cx |
| agent/agent_loop.c : agent_loop_task, one request | n0156-agent-chat-user-request-answer.cx |
| agent/agent_loop.c : agent_loop_task, the loop | n0157-agent-loop-run.cx |
| main/mimi.c : app_main, reduced to start and stop | n0158-main.cx |
|---|---|

## Running the port

```
cx mimiclaw-cx ++host-calls=replay ++recording-file=tape.txt
cx mimiclaw-cx ++host-calls=record ++recording-file=tape.txt ++inbound-file=inbound.txt ++host-client-command=backendstore ++model-backend-url=http://127.0.0.1:18080
```

Run it in the directory that holds `spiffs/`. `inbound.txt` has the format of
the femtoclaw port. Recording needs network access for the HEAD request;
when it fails the tape records `error` and the tool reports
`Error: failed to fetch time (ESP_FAIL)`, as the reference does.
