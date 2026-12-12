# cxos, the CX process server

cxos manages CX programs the way an operating system manages processes. It
starts a program as a task with an id, lists the tasks, reports the state,
exit code, open files and output of each, and stops them. It is layer 2 of
the CX stack.

| Layer | What | Where |
|---|---|---|
| 0 | base drivers, the sandbox file system with its OS, memory and browser backings | `t0-cx-library-driver` |
| 1 | the CX language and VM | the cx module |
| 2 | the CX process server | this module |
| 3 | agents and skills | skycoin-cx-agents |

This folder is a Go module of its own,
`github.com/skycoin/skycoin-cx/t12-cx-runtime-cxos`. It requires the cx
module and the driver module, and neither imports it. Its packages sit one
level below it and keep the tier of their folder.

- `t12-cx-runtime-cxos`, package `cxos`, the library: `TaskServer` and its
  HTTP API.
- `t13-cx-command-cxos`, the `cxos` command, which serves the API alone.

## Run it

```
cd t12-cx-runtime-cxos
go build -o cxos ./t13-cx-command-cxos
./cxos -address 127.0.0.1:7480
curl -X POST localhost:7480/tasks -d '{"sources": ["/path/hello.cx"]}'
curl localhost:7480/tasks/1/output
```

## Use it from Go

```go
func main() {
	if code, child := cxos.TaskChildRun(os.Args[1:]); child {
		os.Exit(code)
	}
	server, err := cxos.TaskServerNew(cxos.TaskServerOptions{})
	...
	http.Handle("/cxos/", http.StripPrefix("/cxos", server))
}
```

`TaskChildRun` must come first in main, because each task runs in a child
of the same binary (see below). `TaskServerOptionsChildCommandPathText`
names another binary that calls it.

| Go | HTTP |
|---|---|
| `TaskStart(TaskStartRequest) (TaskStatus, error)` | `POST /tasks`, 201 |
| `TaskList() []TaskStatus` | `GET /tasks` |
| `TaskStatusRead(id) (TaskStatus, error)` | `GET /tasks/{id}` |
| `TaskStop(id) error` | `POST /tasks/{id}/stop`, 202 |
| `TaskOutputRead(id) (TaskOutput, error)` | `GET /tasks/{id}/output` |
| `TaskWait(ctx, id) (TaskStatus, error)` | |
| `HealthRead() TaskServerHealth` | `GET /health` |
| `Close(ctx) error` | |

A start request is

```json
{"sources": ["prog/"], "arguments": ["++name=x"], "enable": "file",
 "file_system": "memory"}
```

`file_system` is `memory`, a ram disk that starts empty and is the default,
or `os` with `"sandbox": "/host/folder"`. A status gives `state` (running,
exited, stopped or failed), `exit_code`, `error`, and `open_files` with the
path, mode and bytes read and written of each file the program has open.
Output keeps the last 1 MiB of stdout and of stderr.

## Use it from an agent

`cxos -mcp` serves the same tasks over the Model Context Protocol on stdin
and stdout, in place of HTTP, so a coding agent such as Crush can run CX.
`TaskServer.MCPServe` is the same from Go. The tools are `task_run` (compile
and run CX source text or files, wait up to `wait_seconds` and return the
status and output, with compile errors in stderr), `task_start`,
`task_list`, `task_status_read`, `task_output_read`, `task_stop` and
`health_read`. The tasks stop when stdin ends.

In `crush.json`:

```json
{
  "mcp": {
    "cxos": {"type": "stdio", "command": "/path/to/cxos", "args": ["-mcp"]}
  }
}
```

`cxos -mcp-http -address 127.0.0.1:7481` serves the same tools over HTTP at
`/mcp`, the Streamable HTTP transport with JSON answers, and serves
nothing else, so it can be offered to an agent on another machine, such as
Crush in the skywire wasm desk through `skywire cli serve`.
`TaskServer.MCPHTTPRoutes` is the same from Go. Over HTTP a task takes CX
source text only, never a host path, and may not enable `osproc` or `net`.

## Why each task is a child process

The CX VM keeps state per process. The compiler, the library tables and
the open file table of `t0-cx-library-filetable` are globals, and
`cx.ProgramRun` runs a program that uses any system library but osproc,
clock and random to its end under one lock. In one process a task that
reads a file in a loop would hold every other task back. So each task is a
child that runs one program with `cx.ProgramRun`, on a file system backing
it watches. The child sends the output and the file opens and closes as
JSON lines on its stdout, and stops the program through the stop context of
`cx.ProgramRun` when its stdin closes. The program then ends at its next
step or backward jump with `valuetypes.CXRuntimeStopped`. A child that has
not ended five seconds later is killed.

## Not done yet

- Networking. There is no network driver in `t0-cx-library-driver` yet, so a
  task lists no sockets, and a program enabled for `net` reaches the host
  network as cx does.
- Standard input. A program reads end of input.
- Ended tasks stay in the list until the server closes.
- The agent server of skycoin-cx-agents still runs programs itself. Moving
  it onto cxos is the next step.
