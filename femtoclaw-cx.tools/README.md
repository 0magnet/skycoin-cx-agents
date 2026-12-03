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
| femto_config.h, bus/message_bus.h channel names | n0001-configuration-values.cx |
| (new) text building without sprintf | n0002-join-strings.cx |
| (new) host calls: mode, state, byte table, tape | n0003 to n0024 |
| harness.c : code_tool_enabled, ++code-tools-enabled read once into two bools | n0022-code-tool-enabled.cx |
| (new) port-report.txt, the reports of what C passes over | n0016-port-report-values.cx, n0017-port-report.cx |
| (new) file host call | n0025-file-read.cx, n0026-file-append-open.cx, n0027-file-append.cx, n0028-file-write.cx |
| (new) directory host call, the port of opendir and readdir on SPIFFS | n0029-dir-list.cx |
| (new) clock host call, the port of `time(NULL)` | n0030-clock-now.cx |
| (new) network host call | n0031-live-net-post.cx, n0032-net-post.cx |
| bus/message_bus.h : femto_msg_t | n0033-inbound-message.cx |
| bus/message_bus.c : message_bus_pop_inbound (host call) | n0034-inbound-next.cx |
| bus/message_bus.c : message_bus_pop_inbound, the strncpy into the message | n0035-inbound-message-fit.cx |
| cJSON : parse into a tree, print unformatted, GetObjectItem, print_number, the shared JSON layer | 034 to 058 |
| date_format.h : the shared date layer, yymmdd and yymmdd hhmmss on int32 time | 059 to 065 |
| memory/memory_store.c : get_date_str | n0068-memory-date-string.cx |
| memory/memory_store.c : memory_read_long_term | n0069-memory-read-long-term.cx |
| memory/memory_store.c : memory_read_recent | n0070-memory-read-recent.cx |
| (new) fgets into a fixed buffer | n0071-skill-read-line.cx |
| skills/skill_loader.c : extract_title | n0072-skill-extract-title.cx |
| skills/skill_loader.c : extract_description | n0073-skill-extract-description.cx |
| skills/skill_loader.c : skill_loader_build_summary | n0074-skill-build-summary.cx |
| agent/context_builder.c : append_file | n0075-context-append-file.cx |
| agent/context_builder.c : context_build_system_prompt | n0076-context-build-system-prompt.cx |
| memory/session_mgr.c : session_path | n0077-session-path.cx |
| memory/session_mgr.c : session_append | n0078-session-append.cx |
| memory/session_mgr.c : session_get_history_json | n0079-session-history-messages.cx |
| tools/tool_registry.h : femto_tool_t | n0080-tool-definition.cx |
| tools/tool_registry.c : tool_registry_init | n0081-tool-definitions.cx |
| tools/tool_registry.c : build_tools_json | n0082-tools-json.cx |
| harness.c : message_bus_push_outbound | n0083-message-bus-push-outbound.cx |
| tools/tool_files.c : validate_path | n0084-tool-validate-path.cx |
| tools/tool_files.c : tool_read_file_execute | n0085-tool-read-file.cx |
| tools/tool_files.c : tool_write_file_execute | n0086-tool-write-file.cx |
| tools/tool_files.c : tool_edit_file_execute | n0087-tool-edit-file.cx |
| tools/tool_files.c : tool_list_dir_execute | n0088-tool-list-dir.cx |
| tools/tool_send_message.c : tool_send_message_execute | n0089-tool-send-message.cx |
| tools/tool_get_time.c : tool_get_time_execute | n0090-tool-get-time.cx |
| (new) code tool host call, run_cx and check through backendstore tool, see microagents-cx.tools/README.md | n0091-live-tool-run.cx, n0092-tool-run.cx |
| harness.c : tool stubs | n0093-tool-unavailable.cx |
| tools/tool_registry.c : tool_registry_execute | n0094-tool-registry-execute.cx |
| llm/llm_proxy.h : llm_tool_call_t | n0095-tool-call.cx |
| llm/llm_proxy.h : llm_response_t | n0096-llm-reply.cx |
| llm/llm_proxy.c : llm_chat_tools, the strncpy into llm_tool_call_t | n0097-llm-tool-call-fit.cx |
| llm/llm_proxy.c : llm_api_url | n0098-llm-api-url.cx |
| llm/llm_proxy.c : llm_chat_tools, request body | n0099-llm-request-body.cx |
| llm/llm_proxy.c : llm_chat_tools, response parsing | n0100-llm-parse-reply.cx |
| llm/llm_proxy.c : llm_chat_tools | n0101-llm-chat-tools.cx |
| agent/agent_loop.c : build_assistant_content | n0102-agent-assistant-content.cx |
| agent/agent_loop.c : append_turn_context_prompt | n0103-agent-turn-context.cx |
| agent/agent_loop.c : build_tool_results | n0104-agent-tool-results.cx |
| agent/agent_loop.c : agent_loop_task, one message | n0105-agent-process-message.cx |
| agent/agent_loop.c : agent_loop_task, the loop | n0106-agent-loop-run.cx |
| main/femto.c : app_main, reduced to start and stop | n0107-main.cx |

## Running the port

```
cx femtoclaw-cx ++host-calls=replay ++recording-file=tape.txt
cx femtoclaw-cx ++host-calls=record ++recording-file=tape.txt ++inbound-file=inbound.txt ++host-client-command=backendstore ++model-backend-url=http://127.0.0.1:18080
```

Run it in the directory that holds `spiffs/`, since CX confines file access
to the working directory. `inbound.txt` has one message per line as channel,
chat id and content separated by tabs, with `\n`, `\t` and `\\` escapes.
`live` mode is `record` without the tape.
