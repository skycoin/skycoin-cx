package cxos

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// The Model Context Protocol, https://modelcontextprotocol.io/specification/2025-06-18:
// JSON-RPC 2.0 messages, one per line on stdio (Basic, Transports, stdio).
const mcpProtocolVersionText = "2025-06-18"

const (
	mcpErrorParse          = -32700
	mcpErrorMethodNotFound = -32601
	mcpErrorParamsInvalid  = -32602
)

const (
	mcpRunWaitSecondsDefault = 10
	mcpRunWaitSecondsLimit   = 120
)

// mcpLineBytesLimit bounds one request line, which carries CX source.
const mcpLineBytesLimit = 16 << 20

type mcpRequest struct {
	MCPRequestVersionText string          `json:"jsonrpc"`
	MCPRequestIdentifier  json.RawMessage `json:"id,omitempty"`
	MCPRequestMethodText  string          `json:"method"`
	MCPRequestParameters  json.RawMessage `json:"params,omitempty"`
}

type mcpResponse struct {
	MCPResponseVersionText string          `json:"jsonrpc"`
	MCPResponseIdentifier  json.RawMessage `json:"id"`
	MCPResponseResult      any             `json:"result,omitempty"`
	MCPResponseError       *mcpError       `json:"error,omitempty"`
}

type mcpError struct {
	MCPErrorCode            int    `json:"code"`
	MCPErrorDescriptionText string `json:"message"`
}

type mcpTool struct {
	MCPToolName            string         `json:"name"`
	MCPToolDescriptionText string         `json:"description"`
	MCPToolInputSchema     map[string]any `json:"inputSchema"`
}

type mcpToolCall struct {
	MCPToolCallName      string          `json:"name"`
	MCPToolCallArguments json.RawMessage `json:"arguments,omitempty"`
}

type mcpToolArguments struct {
	MCPToolArgumentsSourceText      string   `json:"source,omitempty"`
	MCPToolArgumentsSourcePathTexts []string `json:"sources,omitempty"`
	MCPToolArgumentsProgram         []string `json:"arguments,omitempty"`
	MCPToolArgumentsEnableText      string   `json:"enable,omitempty"`
	MCPToolArgumentsWaitSeconds     int      `json:"wait_seconds,omitempty"`
	MCPToolArgumentsIdentifier      string   `json:"id,omitempty"`
}

type mcpSession struct {
	mcpSessionServer        *TaskServer
	mcpSessionSourceFolder  string
	mcpSessionRemote        bool
	mcpSessionWriterLock    sync.Mutex
	mcpSessionWriterEncoder *json.Encoder
}

// mcpRemoteLibraryRefused names the libraries an HTTP client may not
// enable: they reach host processes or the host network.
var mcpRemoteLibraryRefused = map[string]bool{"osproc": true, "net": true}

// MCPHTTPRoutes answers the Model Context Protocol over HTTP, the Streamable
// HTTP transport with JSON answers only (Basic, Transports). A task it
// starts takes CX source text only and may not enable osproc or net, so
// the routes can be served to other machines. It serves only MCP, never
// the /tasks routes.
func (server *TaskServer) MCPHTTPRoutes() http.Handler {
	return http.HandlerFunc(server.mcpHTTPServe)
}

func (server *TaskServer) mcpHTTPServe(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.Header().Set("Allow", http.MethodPost)
		http.Error(writer, "MCP takes POST", http.StatusMethodNotAllowed)
		return
	}
	var mcpRequestRead mcpRequest
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, mcpLineBytesLimit)).Decode(&mcpRequestRead); err != nil {
		taskServerJSONWrite(writer, http.StatusBadRequest, mcpResponse{MCPResponseVersionText: "2.0", MCPResponseIdentifier: json.RawMessage("null"), MCPResponseError: &mcpError{MCPErrorCode: mcpErrorParse, MCPErrorDescriptionText: err.Error()}})
		return
	}
	if len(mcpRequestRead.MCPRequestIdentifier) == 0 {
		writer.WriteHeader(http.StatusAccepted)
		return
	}
	sourceFolder, err := server.mcpSourceFolderRead()
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	var answerBuffer bytes.Buffer
	session := &mcpSession{mcpSessionServer: server, mcpSessionSourceFolder: sourceFolder, mcpSessionRemote: true, mcpSessionWriterEncoder: json.NewEncoder(&answerBuffer)}
	session.mcpSessionRequestAnswer(request.Context(), mcpRequestRead)
	writer.Header().Set("Content-Type", "application/json")
	writer.Write(answerBuffer.Bytes()) //nolint:errcheck
}

// mcpSourceFolderRead makes the folder of the source text that HTTP
// clients send, once, and Close removes it.
func (server *TaskServer) mcpSourceFolderRead() (string, error) {
	server.taskServerLock.Lock()
	defer server.taskServerLock.Unlock()
	if server.taskServerMCPSourceFolder == "" {
		sourceFolder, err := os.MkdirTemp("", "cxos-mcp-")
		if err != nil {
			return "", fmt.Errorf("cxos: the source folder: %w", err)
		}
		server.taskServerMCPSourceFolder = sourceFolder
	}
	return server.taskServerMCPSourceFolder, nil
}

// MCPServe answers Model Context Protocol requests read from reader on
// writer, so an agent such as Crush can start, watch and stop CX tasks.
// It returns when reader ends or ctx is done.
func (server *TaskServer) MCPServe(ctx context.Context, reader io.Reader, writer io.Writer) error {
	sourceFolder, err := os.MkdirTemp("", "cxos-mcp-")
	if err != nil {
		return fmt.Errorf("cxos: the source folder: %w", err)
	}
	defer os.RemoveAll(sourceFolder) //nolint:errcheck
	session := &mcpSession{mcpSessionServer: server, mcpSessionSourceFolder: sourceFolder, mcpSessionWriterEncoder: json.NewEncoder(writer)}
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64<<10), mcpLineBytesLimit)
	for scanner.Scan() {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var request mcpRequest
		if err := json.Unmarshal(line, &request); err != nil {
			session.mcpSessionErrorWrite(json.RawMessage("null"), mcpErrorParse, err.Error())
			continue
		}
		if len(request.MCPRequestIdentifier) == 0 {
			continue
		}
		session.mcpSessionRequestAnswer(ctx, request)
	}
	return scanner.Err()
}

func (session *mcpSession) mcpSessionRequestAnswer(ctx context.Context, request mcpRequest) {
	switch request.MCPRequestMethodText {
	case "initialize":
		session.mcpSessionResultWrite(request.MCPRequestIdentifier, map[string]any{
			"protocolVersion": mcpProtocolVersionText,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "cxos", "version": "0.1.0"},
			"instructions":    "cxos runs CX programs as tasks. Use task_run with CX source text to compile and run a program and read its output.",
		})
	case "ping":
		session.mcpSessionResultWrite(request.MCPRequestIdentifier, map[string]any{})
	case "tools/list":
		session.mcpSessionResultWrite(request.MCPRequestIdentifier, map[string]any{"tools": mcpToolsList()})
	case "tools/call":
		var call mcpToolCall
		if err := json.Unmarshal(request.MCPRequestParameters, &call); err != nil {
			session.mcpSessionErrorWrite(request.MCPRequestIdentifier, mcpErrorParamsInvalid, err.Error())
			return
		}
		session.mcpSessionResultWrite(request.MCPRequestIdentifier, session.mcpSessionToolCall(ctx, call))
	default:
		session.mcpSessionErrorWrite(request.MCPRequestIdentifier, mcpErrorMethodNotFound, "unknown method "+request.MCPRequestMethodText)
	}
}

func (session *mcpSession) mcpSessionResultWrite(identifier json.RawMessage, responseBody any) {
	session.mcpSessionWriterLock.Lock()
	defer session.mcpSessionWriterLock.Unlock()
	session.mcpSessionWriterEncoder.Encode(mcpResponse{MCPResponseVersionText: "2.0", MCPResponseIdentifier: identifier, MCPResponseResult: responseBody}) //nolint:errcheck
}

func (session *mcpSession) mcpSessionErrorWrite(identifier json.RawMessage, code int, errorText string) {
	session.mcpSessionWriterLock.Lock()
	defer session.mcpSessionWriterLock.Unlock()
	session.mcpSessionWriterEncoder.Encode(mcpResponse{MCPResponseVersionText: "2.0", MCPResponseIdentifier: identifier, MCPResponseError: &mcpError{MCPErrorCode: code, MCPErrorDescriptionText: errorText}}) //nolint:errcheck
}

func mcpToolsList() []mcpTool {
	identifierSchema := map[string]any{
		"type":       "object",
		"properties": map[string]any{"id": map[string]any{"type": "string", "description": "the task id"}},
		"required":   []string{"id"},
	}
	startProperties := map[string]any{
		"source":    map[string]any{"type": "string", "description": "CX source text of a main package, used when sources is empty"},
		"sources":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "paths of CX files or folders"},
		"arguments": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "program arguments, each starting with ++"},
		"enable":    map[string]any{"type": "string", "description": "comma separated libraries to enable, such as clock or random"},
	}
	runProperties := map[string]any{"wait_seconds": map[string]any{"type": "integer", "description": "seconds to wait for the task to end, default 10, at most 120"}}
	for propertyName, property := range startProperties {
		runProperties[propertyName] = property
	}
	return []mcpTool{
		{"health_read", "Counts of the tasks by state.", map[string]any{"type": "object", "properties": map[string]any{}}},
		{"task_list", "Every task with its id, state, exit code and sources.", map[string]any{"type": "object", "properties": map[string]any{}}},
		{"task_output_read", "The kept stdout and stderr of a task.", identifierSchema},
		{"task_run", "Compile and run a CX program as a task, wait for it to end and return its status and output. Compile errors are in stderr. A task still running after wait_seconds keeps running; read it later with task_output_read.", map[string]any{"type": "object", "properties": runProperties}},
		{"task_start", "Start a CX program as a task and return its id without waiting.", map[string]any{"type": "object", "properties": startProperties}},
		{"task_status_read", "The state, exit code and open files of a task.", identifierSchema},
		{"task_stop", "Stop a running task.", identifierSchema},
	}
}

func (session *mcpSession) mcpSessionToolCall(ctx context.Context, call mcpToolCall) map[string]any {
	var arguments mcpToolArguments
	if len(call.MCPToolCallArguments) > 0 {
		if err := json.Unmarshal(call.MCPToolCallArguments, &arguments); err != nil {
			return mcpToolResultError(err)
		}
	}
	server := session.mcpSessionServer
	identifier := TaskIdentifier(arguments.MCPToolArgumentsIdentifier)
	switch call.MCPToolCallName {
	case "health_read":
		return mcpToolResultJSON(server.HealthRead())
	case "task_list":
		return mcpToolResultJSON(server.TaskList())
	case "task_output_read":
		output, err := server.TaskOutputRead(identifier)
		if err != nil {
			return mcpToolResultError(err)
		}
		return mcpToolResultJSON(output)
	case "task_status_read":
		status, err := server.TaskStatusRead(identifier)
		if err != nil {
			return mcpToolResultError(err)
		}
		return mcpToolResultJSON(status)
	case "task_stop":
		if err := server.TaskStop(identifier); err != nil {
			return mcpToolResultError(err)
		}
		status, err := server.TaskStatusRead(identifier)
		if err != nil {
			return mcpToolResultError(err)
		}
		return mcpToolResultJSON(status)
	case "task_start", "task_run":
		request, err := session.mcpSessionStartRequestBuild(arguments)
		if err != nil {
			return mcpToolResultError(err)
		}
		status, err := server.TaskStart(request)
		if err != nil {
			return mcpToolResultError(err)
		}
		if call.MCPToolCallName == "task_start" {
			return mcpToolResultJSON(status)
		}
		return session.mcpSessionRunWait(ctx, status.TaskStatusIdentifier, arguments.MCPToolArgumentsWaitSeconds)
	default:
		return mcpToolResultError(errors.New("unknown tool " + call.MCPToolCallName))
	}
}

func (session *mcpSession) mcpSessionRunWait(ctx context.Context, identifier TaskIdentifier, waitSeconds int) map[string]any {
	if waitSeconds <= 0 {
		waitSeconds = mcpRunWaitSecondsDefault
	}
	waitSeconds = min(waitSeconds, mcpRunWaitSecondsLimit)
	waitContext, cancel := context.WithTimeout(ctx, time.Duration(waitSeconds)*time.Second)
	defer cancel()
	status, err := session.mcpSessionServer.TaskWait(waitContext, identifier)
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return mcpToolResultError(err)
	}
	output, err := session.mcpSessionServer.TaskOutputRead(identifier)
	if err != nil {
		return mcpToolResultError(err)
	}
	toolResult := mcpToolResultJSON(map[string]any{"status": status, "output": output})
	if status.TaskStatusState == TaskStateFailed || (status.TaskStatusState == TaskStateExited && status.TaskStatusExitCode != 0) {
		toolResult["isError"] = true
	}
	return toolResult
}

// mcpSessionStartRequestBuild writes source text to a file of the session,
// as a task reads its sources from paths.
func (session *mcpSession) mcpSessionStartRequestBuild(arguments mcpToolArguments) (TaskStartRequest, error) {
	request := TaskStartRequest{
		TaskStartRequestSourcePathTexts:  arguments.MCPToolArgumentsSourcePathTexts,
		TaskStartRequestProgramArguments: arguments.MCPToolArgumentsProgram,
		TaskStartRequestEnableText:       arguments.MCPToolArgumentsEnableText,
	}
	if session.mcpSessionRemote {
		if len(request.TaskStartRequestSourcePathTexts) > 0 {
			return request, errors.New("over HTTP a task takes source text, not host paths")
		}
		for _, libraryName := range strings.Split(request.TaskStartRequestEnableText, ",") {
			if mcpRemoteLibraryRefused[strings.TrimSpace(libraryName)] {
				return request, fmt.Errorf("over HTTP the %s library is refused, as it reaches the host", libraryName)
			}
		}
	}
	if len(request.TaskStartRequestSourcePathTexts) > 0 {
		return request, nil
	}
	if arguments.MCPToolArgumentsSourceText == "" {
		return request, errors.New("give source text or sources paths")
	}
	folder, err := os.MkdirTemp(session.mcpSessionSourceFolder, "source-")
	if err != nil {
		return request, err
	}
	path := filepath.Join(folder, "main.cx")
	if err := os.WriteFile(path, []byte(arguments.MCPToolArgumentsSourceText), 0o600); err != nil {
		return request, err
	}
	request.TaskStartRequestSourcePathTexts = []string{path}
	return request, nil
}

func mcpToolResultJSON(toolResultBody any) map[string]any {
	text, err := json.MarshalIndent(toolResultBody, "", "  ")
	if err != nil {
		return mcpToolResultError(err)
	}
	return map[string]any{"content": []map[string]any{{"type": "text", "text": string(text)}}}
}

func mcpToolResultError(err error) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": err.Error()}}, "isError": true}
}
