// Command cxos serves the CX process server of t12-cx-runtime-cxos over
// HTTP. Each task it starts runs in a child of this same binary.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	cxos "github.com/skycoin/skycoin-cx/t12-cx-runtime-cxos/t12-cx-runtime-cxos"
)

func main() {
	if code, child := cxos.TaskChildRun(os.Args[1:]); child {
		os.Exit(code)
	}
	address := flag.String("address", "127.0.0.1:7480", "address the HTTP API listens on")
	outputLimitBytes := flag.Int("output-limit-bytes", 1<<20, "bytes of stdout and of stderr each task keeps")
	mcp := flag.Bool("mcp", false, "serve the Model Context Protocol on stdin and stdout in place of HTTP, for agents such as Crush")
	mcpHTTP := flag.Bool("mcp-http", false, "serve only the Model Context Protocol at /mcp of -address, with no /tasks routes, for agents on other machines")
	flag.Parse()
	server, err := cxos.TaskServerNew(cxos.TaskServerOptions{TaskServerOptionsOutputLimitBytes: *outputLimitBytes})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *mcp {
		os.Exit(mcpServe(server))
	}
	var rootRoutes http.Handler = server
	if *mcpHTTP {
		mcpRoutes := http.NewServeMux()
		mcpRoutes.Handle("/mcp", server.MCPHTTPRoutes())
		rootRoutes = mcpRoutes
	}
	httpServer := &http.Server{Addr: *address, Handler: rootRoutes, ReadHeaderTimeout: 10 * time.Second}
	interrupt, interruptStop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer interruptStop()
	go func() {
		<-interrupt.Done()
		closeContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Close(closeContext); err != nil {
			fmt.Fprintln(os.Stderr, "cxos: stopping the tasks:", err)
		}
		if err := httpServer.Shutdown(closeContext); err != nil {
			fmt.Fprintln(os.Stderr, "cxos: closing the HTTP server:", err)
		}
	}()
	fmt.Fprintln(os.Stderr, "cxos: serving on", *address)
	serveHTTP(httpServer)
}

// mcpServe answers MCP on stdio until stdin ends or an interrupt, then stops
// every task.
func mcpServe(server *cxos.TaskServer) int {
	interrupt, interruptStop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer interruptStop()
	err := server.MCPServe(interrupt, os.Stdin, os.Stdout)
	closeContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if closeErr := server.Close(closeContext); closeErr != nil {
		fmt.Fprintln(os.Stderr, "cxos: stopping the tasks:", closeErr)
	}
	if err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(os.Stderr, "cxos:", err)
		return 1
	}
	return 0
}

func serveHTTP(httpServer *http.Server) {
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
