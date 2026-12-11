# hello

A `rosetta.Func` agent that greets you by the text it receives, served over MCP, A2A and AG-UI from one handler.

```shell
go run ./examples/hello
```

It listens on `:8080` with auth off. In another terminal, try each protocol.

AG-UI streams the reply as server-sent events:

```shell
curl -N localhost:8080/agui/hello \
  -H 'Content-Type: application/json' \
  -d '{"threadId":"t1","runId":"r1","messages":[{"id":"u1","role":"user","content":"Ada"}],"tools":[],"context":[],"state":null}'
```

The stream has a `TEXT_MESSAGE_CONTENT` event with `"delta":"Hello, Ada!"`.

A2A takes a JSON-RPC `SendMessage` and returns the finished task:

```shell
curl localhost:8080/a2a/hello \
  -H 'Content-Type: application/json' -H 'A2A-Version: 1.0' \
  -d '{"jsonrpc":"2.0","id":1,"method":"SendMessage","params":{"message":{"messageId":"m1","role":"ROLE_USER","parts":[{"text":"Ada"}]}}}'
```

The task's `response` artifact holds `Hello, Ada!`. The agent card is at `localhost:8080/a2a/hello/.well-known/agent-card.json`.

MCP lists the agent as a tool named `hello`. A call needs the session ID that `initialize` returns:

```shell
SESSION=$(curl -s -D - -o /dev/null localhost:8080/mcp \
  -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}' \
  | awk -F': ' 'tolower($1)=="mcp-session-id"{print $2}' | tr -d '\r')

curl localhost:8080/mcp \
  -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' \
  -H "Mcp-Session-Id: $SESSION" \
  -d '{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"hello","arguments":{"message":"Ada"}}}'
```

The result's text content is `Hello, Ada!`.
