# femtoclaw in CX

A port of the agent core of
[manjunathshiva/femtoclaw](https://github.com/manjunathshiva/femtoclaw) at
commit `389effb450e4db2d2806af5c78010f4b38c114ad` to CX. femtoclaw is MIT
licensed; its license is in [femtoclaw-c/LICENSE](../femtoclaw-c/LICENSE)
and covers the upstream files and the port, which is a derivative work.
femtoclaw is forked from [memovai/mimiclaw](https://github.com/memovai/mimiclaw),
also MIT, whose notice is kept in
[femtoclaw-c/LICENSE-mimiclaw](../femtoclaw-c/LICENSE-mimiclaw).

- [`femtoclaw-c/`](../femtoclaw-c) holds the C reference the host harness compiles: the
  upstream files of that commit, and on top of them the date patch, a new
  `n0013-main-date_format.h` and the calls to it, see
  [docs/DateFormat.md](../docs/DateFormat.md). Their upstream folders are part of the file name, with
  a `-` for each `/`, so `main/agent/agent_loop.c` is
  `n0008-main-agent-agent_loop.c`. The n0001- prefix numbers the files in include order, every file
  after the files it includes, and build-reference.sh drops it. The files
  are not split one struct per file, as they are the upstream sources.
- [`femtoclaw-cx/`](../femtoclaw-cx) is the CX port, one declaration per
  `n0001-name.cx` file, numbered in import order.
- [`femtoclaw-cx.test/`](../femtoclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `femtoclaw-cx.tools/`, this folder, has the host harness and
  `build-reference.sh`, which rebuilds the upstream tree in `build/` and
  compiles the harness against it.
  `harness.c` feeds the reference inbound messages and clock reads from a
  tape, maps `/spiffs/` to the working directory, sends model requests to
  the backend store and prints outbound messages. The `shim-` headers stand
  in for ESP-IDF and FreeRTOS.

## What is ported

The Anthropic provider path of the agent loop: build the system prompt from
SOUL.md, USER.md, MEMORY.md and the daily notes of the last three days, load
the chat session, call the model with the tool list, run the tools it asks
for, loop until a final answer, save the session and send the reply, with
the skill summary of `skills/` in the system prompt. Six tools are ported:
`get_current_time`, `read_file`, `write_file`, `edit_file`, `list_dir` and
`send_message`. The other five (`web_search`, the three cron tools and
`gpio_control`) stay registered, so the tool list sent to the model is the
reference one, and return
`Error: tool '<name>' is not available in the host build` in both the port
and the harness.

The port cuts where C cuts, and reports each cut in `port-report.txt`: the
channel and chat id of `femto_msg_t`, the id and name of a tool call in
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

Left out: Wi-Fi, Telegram, WebSocket, GPIO, display and button drivers, the
OpenAI provider path, the HTTP CONNECT proxy, NVS, payload logging, the
FreeRTOS task setup, the cron_add input patch (it only changes what cron_add
receives), the HTTP Date fallback of `get_current_time`, and three of the fixed C
buffers: the 16 KB system prompt, the 8 KB tool output and the listing
buffer of `list_dir`.
Every date is written in one format, `yymmdd` and `yymmdd hhmmss` in UTC on
int32 time, see [docs/DateFormat.md](../docs/DateFormat.md).

## File mapping

| Reference file : function | Port file |
|---|---|
| (new) one-field types, one per kind of text, so no meaningful text is a bare str | n0001 to n0033 |
| (new) code sets: tool kinds, recording outcomes, conversation roles, ++name arguments, tape record kinds, host call modes | n0034 to n0039 |
| femto_config.h, bus/message_bus.h channel names | n0040-configuration-values.cx |
| (new) text building without sprintf | n0041-join-strings.cx |
| (new) host calls: state, byte table, tape | n0042 to n0064 |
| harness.c : code_tool_enabled, ++code-tools-enabled read once into two bools | n0065-text-comma-list-contains.cx |
| (new) port-report.txt, the reports of what C passes over | n0055-port-report-values.cx, n0056-port-report.cx |
| llm/llm_proxy.c : llm_api_url, run once at start | n0067-model-endpoint-url-build.cx |
| (new) host call setup and finish | n0066-host-call-mode-resolve.cx, n0068-host-calls-setup.cx, n0069-host-calls-finish.cx |
| (new) file host call | n0070-file-read.cx, n0071-file-append-open.cx, n0072-file-append.cx, n0073-file-write.cx |
| (new) directory host call, the port of opendir and readdir on SPIFFS | n0074-directory-list.cx |
| (new) clock host call, the port of `time(NULL)` | n0075-clock-seconds-read.cx |
| (new) network host call | n0076-model-request-live-post.cx, n0077-model-request-post.cx |
| bus/message_bus.h : femto_msg_t | n0078-agent-chat-user-request.cx |
| bus/message_bus.c : message_bus_pop_inbound (host call) | n0079-agent-chat-user-request-take.cx |
| bus/message_bus.c : message_bus_pop_inbound, the strncpy into the request | n0080-agent-chat-user-request-fit.cx |
| cJSON : parse into a tree, print unformatted, GetObjectItem, print_number, the shared JSON layer | n0081 to n0104 |
| date_format.h : the shared date layer, yymmdd and yymmdd hhmmss on int32 time | n0105 to n0111 |
| memory/memory_store.c : get_date_str and the daily note path | n0112-memory-daily-note-path-build.cx |
| memory/memory_store.c : memory_read_long_term | n0113-memory-long-term-read.cx |
| memory/memory_store.c : memory_read_recent | n0114-memory-recent-notes-read.cx |
| (new) fgets into a fixed buffer | n0115-skill-file-line-read.cx |
| skills/skill_loader.c : extract_title | n0116-skill-title-extract.cx |
| skills/skill_loader.c : extract_description | n0117-skill-description-extract.cx |
| skills/skill_loader.c : skill_loader_build_summary | n0118-skill-summary-build.cx |
| agent/context_builder.c : append_file | n0119-system-prompt-file-append.cx |
| agent/context_builder.c : context_build_system_prompt | n0120-system-prompt-build.cx |
| memory/session_mgr.c : session_path | n0121-session-file-path-build.cx |
| memory/session_mgr.c : session_append | n0122-agent-model-conversation-entry-role-word-format.cx, n0123-session-entry-append.cx |
| memory/session_mgr.c : session_get_history_json | n0124-session-history-entries-read.cx |
| tools/tool_registry.h : femto_tool_t | n0125-agent-builtin-tool-definition.cx |
| tools/tool_registry.c : tool_registry_init | n0126-agent-builtin-tool-definitions-build.cx |
| tools/tool_registry.c : build_tools_json | n0127-agent-builtin-tools-json-build.cx |
| agent/agent_loop.c : the error and status replies | n0128-agent-execution-reply-values.cx |
| harness.c : message_bus_push_outbound | n0129-agent-chat-reply-push.cx |
| tools/tool_files.c : validate_path | n0130-agent-builtin-tool-path-valid.cx |
| tools/tool_files.c : tool_read_file_execute | n0131-agent-builtin-tool-read-file-run.cx |
| tools/tool_files.c : tool_write_file_execute | n0132-agent-builtin-tool-write-file-run.cx |
| tools/tool_files.c : tool_edit_file_execute | n0133-agent-builtin-tool-edit-file-run.cx |
| tools/tool_files.c : tool_list_dir_execute | n0134-agent-builtin-tool-list-directory-run.cx |
| tools/tool_send_message.c : tool_send_message_execute | n0135-agent-builtin-tool-chat-reply-send-run.cx |
| tools/tool_get_time.c : tool_get_time_execute | n0136-agent-builtin-tool-get-current-time-run.cx |
| (new) code tool host call, run_cx and check through backendstore tool, see microagents-cx.tools/README.md | n0137-code-tool-live-run.cx, n0138-code-tool-run.cx |
| harness.c : tool stubs | n0139-agent-builtin-tool-unavailable-output-format.cx |
| tools/tool_registry.c : tool_registry_execute | n0140-agent-builtin-tool-kind-resolve.cx, n0141-agent-builtin-tool-call-run.cx |
| llm/llm_proxy.h : llm_tool_call_t | n0142-agent-builtin-tool-call.cx |
| llm/llm_proxy.h : llm_response_t | n0143-agent-model-reply.cx |
| llm/llm_proxy.c : llm_chat_tools, the strncpy into llm_tool_call_t | n0144-agent-builtin-tool-call-part-fit.cx |
| llm/llm_proxy.c : llm_chat_tools, request body | n0145-model-request-body-build.cx |
| llm/llm_proxy.c : llm_chat_tools, response parsing | n0146-model-reply-parse.cx |
| llm/llm_proxy.c : llm_chat_tools | n0147-model-round-run.cx |
| agent/agent_loop.c : build_assistant_content | n0148-agent-model-reply-content-encode.cx |
| agent/agent_loop.c : append_turn_context_prompt | n0149-system-prompt-turn-context-append.cx |
| agent/agent_loop.c : build_tool_results | n0150-agent-builtin-tool-call-outputs-build.cx |
| agent/agent_loop.c : agent_loop_task, one request | n0151-agent-chat-user-request-answer.cx |
| agent/agent_loop.c : agent_loop_task, the loop | n0152-agent-loop-run.cx |
| main/femto.c : app_main, reduced to start and stop | n0153-main.cx |

## Running the port

```
cx femtoclaw-cx ++host-calls=replay ++recording-file=tape.txt
cx femtoclaw-cx ++host-calls=record ++recording-file=tape.txt ++inbound-file=inbound.txt ++host-client-command=backendstore ++model-backend-url=http://127.0.0.1:18080
```

Run it in the directory that holds `spiffs/`, since CX confines file access
to the working directory. `inbound.txt` has one message per line as channel,
chat id and content separated by tabs, with `\n`, `\t` and `\\` escapes.
`live` mode is `record` without the tape.
