package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	sandbox "github.com/skycoin/skycoin-cx/t1-cx-runtime-sandbox"
	"github.com/skycoin/skycoin-cx/t2-cx-library-cxshell"
)

// shellCommand is the first argument of cx that runs cxshell, the shell
// inside the executor, decision D172.
const shellCommand = "shell"

// shellRun runs cx shell with args, the arguments after "shell", and
// returns the exit code of the script.
func shellRun(args []string) int {
	commandLine := flag.NewFlagSet("cx shell", flag.ContinueOnError)
	commandLine.SetOutput(os.Stderr)
	fileSystemName := commandLine.String("file-system", "", "Backing of the files: os, the host directory --sandbox names, or memory, a ram disk that starts empty. Defaults to os, and to memory under js/wasm.")
	directory := commandLine.String("sandbox", "", "Directory the files of the os backing are confined to. Defaults to the working directory.")
	script := commandLine.String("c", "", "Script to run. Without -c the script is the file named by the first argument, or standard input.")
	clock := commandLine.Int64("clock", 0, "Time date prints, in seconds since 1970 UTC. The host clock is never read.")
	builtins := commandLine.Bool("builtins", false, "Print the names of the cxshell builtins and exit.")
	commandLine.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: cx shell [flags] [-c script | file] [arguments]\n\ncxshell runs a shell script with in-process builtins on a file backing. It runs no host program and reads no host path, environment, network or clock. The same script gives the same output and file tree on every backing and host.\n\n")
		commandLine.PrintDefaults()
	}
	if err := commandLine.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return valuetypes.CXSuccess
		}
		return valuetypes.CXCompilationError
	}
	if *builtins {
		fmt.Println(strings.Join(cxshell.CommandNames(), " "))
		return valuetypes.CXSuccess
	}
	arguments := commandLine.Args()
	text := *script
	var stdin io.Reader = os.Stdin
	scriptGiven := false
	commandLine.Visit(func(given *flag.Flag) { scriptGiven = scriptGiven || given.Name == "c" })
	switch {
	case scriptGiven:
	case len(arguments) > 0:
		content, err := os.ReadFile(arguments[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "cx shell: %v\n", err)
			return valuetypes.CXCompilationError
		}
		text, arguments = string(content), arguments[1:]
	default:
		content, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cx shell: %v\n", err)
			return valuetypes.CXCompilationError
		}
		text, stdin = string(content), strings.NewReader("")
	}
	fileSystem, fileError := sandbox.FileSystemOpen(*fileSystemName, *directory)
	if fileError != nil {
		fmt.Fprintf(os.Stderr, "cx shell: cannot open the sandbox: %s\n", fileError.FileErrorMessage)
		return valuetypes.CXCompilationError
	}
	defer func() {
		if err := sandbox.FileSystemClose(fileSystem); err != nil {
			fmt.Fprintf(os.Stderr, "cx shell: %v\n", err)
		}
	}()
	return cxshell.Run(context.Background(), text, cxshell.Options{
		OptionsFileSystem: fileSystem,
		OptionsStdin:      stdin,
		OptionsStdout:     os.Stdout,
		OptionsStderr:     os.Stderr,
		OptionsArguments:  arguments,
		OptionsClock:      *clock,
	})
}
