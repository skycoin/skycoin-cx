package cxos

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestFunctionalTaskServerMCP runs a CX program and a program that does not
// compile through task_run, as an agent does over stdio.
func TestFunctionalTaskServerMCP(t *testing.T) {
	server, err := TaskServerNew(TaskServerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close(context.Background()) //nolint:errcheck
	requestReader, requestWriter := io.Pipe()
	responseReader, responseWriter := io.Pipe()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	go func() {
		server.MCPServe(ctx, requestReader, responseWriter) //nolint:errcheck
		responseWriter.Close()                              //nolint:errcheck
	}()
	responses := bufio.NewScanner(responseReader)
	responses.Buffer(make([]byte, 64<<10), 1<<20)
	call := func(request string) map[string]any {
		t.Helper()
		if _, err := io.WriteString(requestWriter, request+"\n"); err != nil {
			t.Fatal(err)
		}
		if !responses.Scan() {
			t.Fatalf("no response to %s: %v", request, responses.Err())
		}
		var response map[string]any
		if err := json.Unmarshal(responses.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		return response
	}

	initialize := call(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`)
	if initialize["result"].(map[string]any)["serverInfo"].(map[string]any)["name"] != "cxos" {
		t.Fatalf("initialize: %v", initialize)
	}
	if _, err := io.WriteString(requestWriter, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n"); err != nil {
		t.Fatal(err)
	}
	tools := call(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`)
	if count := len(tools["result"].(map[string]any)["tools"].([]any)); count != 7 {
		t.Fatalf("tools/list gives %d tools, want 7", count)
	}

	sourceJSONText, err := json.Marshal(taskTestHelloSource)
	if err != nil {
		t.Fatal(err)
	}
	hello := call(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"task_run","arguments":{"source":` + string(sourceJSONText) + `}}}`)
	helloResult := hello["result"].(map[string]any)
	helloText := helloResult["content"].([]any)[0].(map[string]any)["text"].(string)
	if helloResult["isError"] != nil || !strings.Contains(helloText, `"stdout": "hello\n"`) || !strings.Contains(helloText, `"state": "exited"`) {
		t.Fatalf("task_run hello: %v", hello)
	}

	broken := call(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"task_run","arguments":{"source":"package main\nfunc main() { x := }"}}}`)
	brokenResult := broken["result"].(map[string]any)
	brokenText := brokenResult["content"].([]any)[0].(map[string]any)["text"].(string)
	if brokenResult["isError"] != true || !strings.Contains(brokenText, "syntax error") {
		t.Fatalf("task_run of a program that does not compile: %v", broken)
	}

	unknown := call(`{"jsonrpc":"2.0","id":5,"method":"resources/list"}`)
	if unknown["error"] == nil {
		t.Fatalf("an unknown method gives no error: %v", unknown)
	}
	requestWriter.Close() //nolint:errcheck
}

// TestFunctionalTaskServerMCPHTTP runs a program through the HTTP handler
// and checks that it refuses host paths and the osproc library.
func TestFunctionalTaskServerMCPHTTP(t *testing.T) {
	server, err := TaskServerNew(TaskServerOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close(context.Background()) //nolint:errcheck
	httpServer := httptest.NewServer(server.MCPHTTPRoutes())
	defer httpServer.Close()
	call := func(request string) (int, map[string]any) {
		t.Helper()
		response, err := http.Post(httpServer.URL, "application/json", strings.NewReader(request))
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close() //nolint:errcheck
		var answer map[string]any
		if response.StatusCode == http.StatusOK {
			if err := json.NewDecoder(response.Body).Decode(&answer); err != nil {
				t.Fatal(err)
			}
		}
		return response.StatusCode, answer
	}
	toolText := func(answer map[string]any) (string, bool) {
		toolResult := answer["result"].(map[string]any)
		return toolResult["content"].([]any)[0].(map[string]any)["text"].(string), toolResult["isError"] == true
	}

	if statusCode, _ := call(`{"jsonrpc":"2.0","method":"notifications/initialized"}`); statusCode != http.StatusAccepted {
		t.Fatalf("a notification gives %d, want 202", statusCode)
	}
	sourceJSONText, err := json.Marshal(taskTestHelloSource)
	if err != nil {
		t.Fatal(err)
	}
	_, hello := call(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"task_run","arguments":{"source":` + string(sourceJSONText) + `}}}`)
	if helloText, failed := toolText(hello); failed || !strings.Contains(helloText, `"stdout": "hello\n"`) {
		t.Fatalf("task_run over HTTP: %v", hello)
	}
	_, hostPath := call(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"task_run","arguments":{"sources":["/etc/passwd"]}}}`)
	if hostPathText, failed := toolText(hostPath); !failed || !strings.Contains(hostPathText, "host paths") {
		t.Fatalf("a host path over HTTP is not refused: %v", hostPath)
	}
	_, osproc := call(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"task_run","arguments":{"source":` + string(sourceJSONText) + `,"enable":"clock,osproc"}}}`)
	if osprocText, failed := toolText(osproc); !failed || !strings.Contains(osprocText, "osproc") {
		t.Fatalf("osproc over HTTP is not refused: %v", osproc)
	}
	response, err := http.Get(httpServer.URL)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close() //nolint:errcheck
	if response.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET gives %d, want 405", response.StatusCode)
	}
}
