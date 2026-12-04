# zclaw in CX

A port of the agent of [tnm/zclaw](https://github.com/tnm/zclaw) at commit
`e3ad271244c1f2e01f4df6e81c2bab346e95d1b1` to CX. zclaw is MIT licensed; its
license is in [zclaw-c/LICENSE](../zclaw-c/LICENSE) and covers the upstream
files and the port, which is a derivative work.

zclaw does not share code with femtoclaw and mimiclaw. It keeps the
conversation in RAM, stores user memory and settings in NVS, has slash
commands, cooldowns against repeated messages, a rate limiter, retries and
personas. The port shares the host calls, the tape, the JSON helpers and the
names of the types and functions for the same concepts with the other two.

- [`zclaw-c/`](../zclaw-c) holds the C reference the host harness compiles: the
  upstream files of that commit, and on top of them the date patch, a new
  `n0030-main-date_format.h` and the calls to it, see
  [docs/DateFormat.md](../docs/DateFormat.md). Their upstream folders are part of the file name, with
  a `-` for each `/`, so `test/host/driver/gpio.h` is
  `n0032-test-host-driver-gpio.h`. The n0001- prefix numbers the files in include order, every file
  after the files it includes, and build-reference.sh drops it. The files
  are not split one struct per file, as they are the upstream sources.
- [`zclaw-cx/`](../zclaw-cx) is the CX port, one declaration per
  `n0001-name.cx` file, numbered in import order.
- [`zclaw-cx.test/`](../zclaw-cx.test) holds the tests, as flat files
  named after the test. The `tool-`, `pair-` and `chain-` tests are
  generated from `tests.table`, see the
  [main README](../microagents-cx.tools/README.md).
- `zclaw-cx.tools/`, this folder, has the host harness and
  `build-reference.sh`, which rebuilds the upstream tree in `build/` and
  compiles the harness against it.
  The upstream files are the agent sources from `main/` and the host test
  mocks from `test/host/`. The harness drives `agent.c` through its
  `TEST_BUILD` hooks, as upstream `test/host/test_agent.c` does, with the
  upstream mocks for queues, memory and logging. `shim-esp_timer.h`
  replaces the wall clock uptime of `test/host/esp_timer.h` with the
  uptime from the tape.

## What is ported

`process_message` of `agent.c` with all of its branches except the local
admin commands on the serial console: `/resume`, `/settings`, `/help`,
`/stop`, `/start` with its 30 second cooldown, the 20 second suppression of
a repeated message, the rolling history of 24 messages with orphan tool
results skipped, the rate limiter, three LLM attempts per round, rollback of
the turn on errors, up to five tool rounds, the persona in the system prompt,
and the refusal of `cron_set` in a cron triggered turn. From Telegram the
local admin commands get their refusal, as in C. On the serial console they
drive the hardware, and the port stops with a fatal error.

Twelve tools are ported: `memory_set`, `memory_get`, `memory_delete`,
`set_persona`, `get_persona`, `reset_persona`, `delay`, `get_version`,
`get_health`, `create_tool`, `list_user_tools` and `delete_user_tool`. The
other 16 stay in the tool list sent to the model and answer
`Error: tool '<name>' is not available in the host build` in both the port
and the harness. Every text the C code writes into a fixed buffer is cut to
that buffer in the port as well.

The harness behaves as the upstream mocks do, and the port follows it:

- User tools are `test/host/mock_user_tools.c`: `create_tool` keeps up to 8
  tools, cut to their buffers, and they follow the built-in tools in the
  tool list of the next request. The mock finds none by name, so calling one
  answers `Unknown tool`, and `delete_user_tool` answers `not found`.
- `get_version` and `get_health` take their answers from
  `test/host/mock_system_diag_deps.c`: version `test-version`, clock synced,
  zone `UTC0`, and 0 bytes of heap in a `TEST_BUILD`. `delay` counts the
  delay in `mock_freertos.c`, and no time passes.
- Memory is `test/host/mock_memory.c`, 16 entries with keys of up to 31 bytes
  and values of up to 511 bytes, empty at start.
- `llm.c` is replaced by an `llm_request` that posts the request and keeps
  the status check and the response buffer limit of the real one; backend
  anthropic, model `claude-sonnet-4-6`.
- The uptime of `esp_timer_get_time` is the arrival time of the message and
  does not move while it is processed. The retry delays (`vTaskDelay`) and
  the retry budget therefore take no time.
- Device target is `esp32-family`, as `CONFIG_IDF_TARGET` is not defined in
  a host build, and the rate limiter works in UTC on int32 time, see
  [docs/DateFormat.md](../docs/DateFormat.md).
- `tools_validate_string_input` compares a plain `char` with 0x20. `char` is
  signed on the x86 host, so a memory value with UTF-8 in it is refused as
  an invalid character. The port does the same. On an ESP32 the result
  depends on the signedness of `char` for that target, which is not tested.

Left out: Wi-Fi, Telegram polling, the serial channel task, cron and the
time tools that live beside it, GPIO, I2C, DHT, OTA, `get_diagnostics`,
`memory_list` (it needs the NVS iterator, which the mocks do not have), the
OpenAI, OpenRouter and Ollama formats, the HTTP and TLS diagnostics of
`llm.c`, metrics logging, and Telegram poll pausing. The harness stubs the
left out tools, or renames their handlers away when it builds an upstream
source for the other tools in it. The reply is parsed into a tree as cJSON parses it, and a tool reads its
input from that tree as the C tool reads the cJSON item, so `delay` gets
`valueint`. The history keeps the input as cJSON prints it.

## Tape

```
inbound	telegram	777	3000000	Hello zclaw
clock	1795431355
net-request	https://api.anthropic.com/v1/messages	{"model":"claude-sonnet-4-6",...}
net-reply	200	{"id":"msg_stub_...",...}
inbound-end
```

An inbound record holds the source (`telegram` or `channel`), the chat id,
the uptime in microseconds and the text. The clock records are the
`time()` reads of the rate limiter, two for each successful round. In live
and record mode `inbound.txt` has one message per line: source, chat id,
uptime in milliseconds and text.

## File mapping

Text that carries meaning is held in one-field types, n0001 to n0032, such
as AgentChatUserRequestText or AgentMemoryStoreKeyName, with the names
femtoclaw and mimiclaw use for the same things. Fixed word sets, such as
the slash commands, the personas and the tools, are integer codes, n0032 to
n0039, each with a function that gives its word.

| Reference file : function | Port file |
|---|---|
| (new) one-field types of the text the port holds | n0001 to n0032 |
| (new) code sets: tools, commands, memory operations, roles, personas, arguments, tape kinds, host call modes | n0033 to n0040 |
| config.h, nvs_keys.h, memory_keys.h, mock_memory.c limits | n0041-configuration-values.cx |
| (new) text building without sprintf | n0042-text-join.cx |
| (new) host calls: state, byte table, tape, arguments, setup and finish | n0043 to n0067 |
| (new) port-report.txt, the reports of what C passes over | n0055-port-report-values.cx, n0056-port-report-line-append.cx |
| (new) clock host call, the port of `time()` | n0068-clock-seconds-read.cx |
| (new) network host call | n0065-model-backend-endpoint-url-build.cx, n0069-model-request-live-post.cx, n0070-model-request-post.cx |
| messages.h : channel_msg_t, with the uptime | n0071-agent-chat-user-request.cx |
| agent.c : agent_task, xQueueReceive (host call) | n0072-agent-chat-user-request-take.cx |
| cJSON : parse into a tree, print unformatted, GetObjectItem, print_number, valueint, the shared JSON layer | n0073 to n0097 |
| date_format.h : the shared date layer, date_civil on int32 time | n0098 to n0104 |
| (new) strncpy and snprintf into a fixed buffer | n0105-text-bytes-truncate.cx |
| json_util.h : conversation_msg_t | n0106-agent-model-conversation-entry.cx |
| mock_user_tools.c : a user tool | n0107-agent-user-tool-definition.cx |
| agent.c, ratelimit.c static state, agent_test_reset, mock_memory.c and mock_user_tools.c slots | n0108 to n0110 |
| test/host/mock_memory.c : find_slot_index, memory_get, memory_set, memory_delete | n0111 to n0114 |
| agent_commands.c : is_whitespace_char | n0115-agent-chat-command-byte-whitespace.cx, n0116-agent-chat-command-whitespace-skip.cx |
| agent_commands.c : agent_is_command | n0117-agent-chat-command-word-format.cx, n0118-agent-chat-command-match.cx |
| agent_commands.c : agent_is_slash_command | n0119-agent-chat-command-slash-present.cx |
| agent_commands.c : agent_is_cron_trigger_message | n0120-agent-chat-cron-trigger-present.cx |
| agent.c : is_local_admin_command, local_admin.c : local_admin_is_command | n0121-agent-chat-local-admin-command-match.cx |
| agent_prompt.c : agent_persona_name, agent_parse_persona_name | n0122-agent-persona-word-format.cx, n0123-agent-persona-word-resolve.cx |
| agent_prompt.c : persona_instruction | n0124-agent-persona-instruction-format.cx |
| agent_prompt.c : agent_build_system_prompt, build_gpio_policy_summary | n0125-system-prompt-build.cx |
| ratelimit.c : update_time_window | n0126-rate-limit-window-update.cx |
| ratelimit.c : ratelimit_check | n0127-rate-limit-check.cx |
| ratelimit.c : ratelimit_record_request | n0128-rate-limit-request-record.cx |
| agent.c : history_add | n0129-agent-model-conversation-entry-role-word-format.cx, n0130-agent-history-entry-append.cx |
| agent.c : history_rollback_to | n0131-agent-history-rollback.cx |
| json_util.c : history_has_prior_tool_use | n0132-agent-history-builtin-tool-call-present.cx |
| tools.h : tool_def_t | n0133-agent-builtin-tool-definition.cx |
| builtin_tools.def | n0134-agent-builtin-tool-definitions-build.cx |
| json_util.c : json_parse_response outputs | n0135-agent-builtin-tool-call.cx, n0137-agent-model-reply.cx |
| json_util.c : build_anthropic_request | n0136-model-request-body-build.cx |
| json_util.c : json_parse_response, parse_anthropic_response | n0138-model-reply-parse.cx |
| llm.c : llm_request, after the HTTP exchange | n0139-model-reply-fetch.cx |
| tools_common.c : tools_validate_string_input | n0140-agent-builtin-tool-input-text-validate.cx |
| tools_common.c : tools_validate_nvs_key, tools_validate_user_memory_key | n0141-agent-builtin-tool-memory-key-validate.cx |
| memory_keys.c : memory_keys_is_sensitive | n0142-memory-store-key-sensitive.cx |
| tools_memory.c : the key checks of each handler | n0143-agent-memory-store-operation-word-format.cx, n0144-agent-builtin-tool-memory-key-check.cx |
| tools_memory.c : tools_memory_set_handler | n0145-agent-builtin-tool-memory-set-run.cx |
| tools_memory.c : tools_memory_get_handler | n0146-agent-builtin-tool-memory-get-run.cx |
| tools_memory.c : tools_memory_delete_handler | n0147-agent-builtin-tool-memory-delete-run.cx |
| tools_persona.c : canonicalize_persona_name | n0148-agent-persona-canonical-resolve.cx |
| tools_persona.c : tools_set_persona_handler | n0149-agent-builtin-tool-set-persona-run.cx |
| tools_persona.c : tools_get_persona_handler, load_current_persona | n0150-agent-builtin-tool-get-persona-run.cx |
| tools_persona.c : tools_reset_persona_handler | n0151-agent-builtin-tool-reset-persona-run.cx |
| tools_gpio.c : tools_delay_handler | n0152-agent-builtin-tool-delay-run.cx |
| tools_system.c : tools_get_version_handler | n0153-agent-builtin-tool-get-version-run.cx |
| tools_system.c : tools_get_health_handler | n0154-agent-builtin-tool-get-health-run.cx |
| tools_system.c : tools_create_tool_handler, mock_user_tools.c : user_tools_create | n0155-agent-builtin-tool-create-tool-run.cx |
| tools_system.c : tools_list_user_tools_handler, mock_user_tools.c : user_tools_list | n0156-agent-builtin-tool-list-user-tools-run.cx |
| tools_system.c : tools_delete_user_tool_handler, mock_user_tools.c : user_tools_delete | n0157-agent-builtin-tool-delete-user-tool-run.cx |
| harness.c : tool stubs | n0158-agent-builtin-tool-unavailable-output-format.cx |
| tools.c : tools_execute | n0159-agent-builtin-tool-kind-resolve.cx, n0160-agent-builtin-tool-call-run.cx |
| agent.c : send_response, with the harness queues | n0161-agent-chat-reply-push.cx |
| agent.c : handle_start_command | n0162-agent-chat-help-reply-push.cx |
| agent.c : handle_settings_command | n0163-agent-chat-settings-reply-push.cx |
| agent.c : process_message, the tool step | n0164-agent-model-reply-builtin-tool-call-run.cx |
| agent.c : process_message, the round loop | n0165-agent-model-turn-run.cx |
| agent.c : process_message, commands and cooldowns | n0166-agent-chat-user-request-answer.cx |
| agent.c : agent_task | n0167-agent-loop-run.cx |
| main.c : app_main, reduced to start and stop | n0168-main.cx |

## Running the port

```
cx zclaw-cx ++host-calls=replay ++recording-file=tape.txt
cx zclaw-cx ++host-calls=record ++recording-file=tape.txt ++inbound-file=inbound.txt ++host-client-command=backendstore ++model-backend-url=http://127.0.0.1:18080
```
