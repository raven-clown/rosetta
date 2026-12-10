# Protocol support

rosetta serves every agent over four protocols at once. This page says which spec version and SDK each adapter uses, and what each protocol receives for every rosetta event. The design behind it is section 6 of [design.md](design.md).

## Versions

| Protocol | Adapter | Spec version | Go SDK | SDK version |
|---|---|---|---|---|
| MCP | `protocol/mcp` | 2026-07-28, and older versions the SDK negotiates (2025-11-25 down to 2024-11-05) | `github.com/mark3labs/mcp-go` | v1.7.0 |
| A2A | `protocol/a2a` | 1.0, JSON-RPC and REST bindings | `github.com/a2aproject/a2a-go/v2` | v2.9.0 |
| ACP | `protocol/acp` | protocol version 1 | `github.com/coder/acp-go-sdk` | v0.20.0 |
| AG-UI | `protocol/agui` | the event set in the community Go SDK | `github.com/ag-ui-protocol/ag-ui/sdks/community/go` | pseudo-version `v0.0.0-20261104050642-08eae9dc1354` |

The SDK versions are the ones in `go.mod`. When a dependency bump changes them, update this table in the same pull request.

## Runs

| rosetta | MCP | A2A | ACP | AG-UI |
|---|---|---|---|---|
| agent | one tool per agent, named after it, with `message` and `session_id` arguments | one agent card per agent, at `/a2a/{agent}` | one ACP agent per process | one endpoint per agent, at `/agui/{agent}` |
| `SessionID` | `session_id` tool argument | `contextId` | `sessionId` from `session/new` | `threadId` |
| `RunID` | made by rosetta | `taskId` | made by rosetta for each `session/prompt` | `runId` |
| run starts | `tools/call` | `SendMessage` or `SendStreamingMessage` | `session/prompt` | POST of `RunAgentInput`, answered with `RUN_STARTED` |
| `Run` returns nil | the tool result, with the full text | status `TASK_STATE_COMPLETED`, after the last artifact chunk | stop reason `end_turn` | `RUN_FINISHED` |
| `Run` returns an error | tool result with `isError: true` | status `TASK_STATE_FAILED` with the error as the message | JSON-RPC error `-32603` | `RUN_ERROR` |
| cancellation | `notifications/cancelled` | `CancelTask`, then status `TASK_STATE_CANCELED` | `session/cancel`, then stop reason `cancelled` | the client closes the stream |
| caller identity | bearer token on the HTTP request, none on stdio | bearer token | none (stdio) | bearer token |

A2A runs send `TASK_STATE_SUBMITTED` and then `TASK_STATE_WORKING` before the first agent event, so a non-streaming `SendMessage` caller gets a task back. When the agent list changes, the MCP adapter sends `notifications/tools/list_changed`.

## Events

`dropped` means the protocol has no place for the event and the adapter skips it. The run itself carries on.

| rosetta event | MCP | A2A | ACP | AG-UI |
|---|---|---|---|---|
| `TextDelta` | `notifications/progress` with the text, when the client sent a progress token. The full text is in the tool result | artifact update on the `response` artifact, appended after the first chunk | `agent_message_chunk` | `TEXT_MESSAGE_START`, `TEXT_MESSAGE_CONTENT`, `TEXT_MESSAGE_END` |
| `ReasoningDelta` | dropped | dropped | `agent_thought_chunk` | `REASONING_START`, `REASONING_MESSAGE_START`, `REASONING_MESSAGE_CONTENT`, `REASONING_MESSAGE_END`, `REASONING_END` |
| `ToolCall` | progress message `calling <name>` | status update `working` with a `toolCall` data part | `tool_call`, in progress | `TOOL_CALL_START`, `TOOL_CALL_ARGS`, `TOOL_CALL_END` |
| `ToolResult` | dropped | status update `working` with a `toolResult` data part | `tool_call_update`, completed or failed | `TOOL_CALL_RESULT` |
| `Step` | progress message `<name> started` or `<name> finished` | status update `working` with a `step` data part | dropped | `STEP_STARTED`, `STEP_FINISHED` |
| `StateSnapshot` | dropped | dropped | dropped | `STATE_SNAPSHOT` |
| `Artifact` | text parts as extra content blocks, data parts in `structuredContent` under the artifact name | artifact event with the artifact's name | `agent_message_chunk` per part, data as JSON text | `CUSTOM` event `artifact` |
| `Usage` | dropped | dropped | dropped | dropped |
| `Extension` | passed on when `Protocol` is `mcp` and `Value` is an `mcp.Content` | passed on when `Protocol` is `a2a` and `Value` is an `a2a.Event` | passed on when `Protocol` is `acp` and `Value` is an `acp.SessionUpdate` | `RAW` event when `Protocol` is `agui` |

`Usage` never reaches a client. The runner adds it up on the run record, which the admin API shows under `/admin/v1/runs`.

Before any adapter sees an event, the runner in `internal/run` frames the stream: it gives each text message an ID and ends the open message when another kind of event arrives. Adapters don't decide where a message starts and ends.

## How to add a protocol

1. Add a package under `protocol/`, such as `protocol/myproto`. It is the only place, besides `tools/mcp` and `agents/a2a`, that may import that protocol's SDK. The root `rosetta` package stays free of protocol imports.
2. Implement `protocol.HTTPAdapter` (`Name` and `Mount`) or `protocol.StdioAdapter` (`Name` and `ServeStdio`) from `protocol/protocol.go`, or both. Look agents up in the `protocol.Registry` on each request, since the list changes while serving, and run them through the `protocol.Runner` you are given.
3. Map every event in the table above, or drop it on purpose.
4. Test with `protocol/protocoltest`: `ScriptedAgent` with `AllEvents()` sends one of every event type. Compare the wire output with a golden file through `internal/golden`. Run `go test ./protocol/... -update` to write the file, and check the diff by hand.
5. Add a column to the tables on this page.
