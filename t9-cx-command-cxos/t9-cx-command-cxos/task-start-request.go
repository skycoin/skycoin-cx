package cxos

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	sandbox "github.com/skycoin/skycoin-cx/t0-cx-library-driver/t1-cx-core-sandbox"
)

// TaskStartRequest is the program a task runs and its sandbox.
type TaskStartRequest struct {
	// TaskStartRequestSourcePathTexts are the .cx files and folders of the
	// program on the host, as cx takes them.
	TaskStartRequestSourcePathTexts []string `json:"sources"`
	// TaskStartRequestProgramArguments are the arguments the program reads
	// as os.Args, each starting with ++ as cx takes them.
	TaskStartRequestProgramArguments []string `json:"arguments,omitempty"`
	// TaskStartRequestEnableText is the --enable list of cx, such as
	// "file" or "file,osproc".
	TaskStartRequestEnableText string `json:"enable,omitempty"`
	// TaskStartRequestFileSystemBackingName is memory, a ram disk that
	// starts empty, or os, the host folder
	// TaskStartRequestSandboxDirectoryText. The default is memory.
	TaskStartRequestFileSystemBackingName string `json:"file_system,omitempty"`
	// TaskStartRequestSandboxDirectoryText is the root of the os backing.
	TaskStartRequestSandboxDirectoryText string `json:"sandbox,omitempty"`
}

// taskStartRequestNormal returns request with its defaults filled in and
// every host path absolute, or why the request cannot start.
func taskStartRequestNormal(request TaskStartRequest) (TaskStartRequest, error) {
	if len(request.TaskStartRequestSourcePathTexts) == 0 {
		return request, errors.New("the request names no source")
	}
	sources := make([]string, len(request.TaskStartRequestSourcePathTexts))
	for i, source := range request.TaskStartRequestSourcePathTexts {
		if source == "" || strings.HasPrefix(source, "-") || strings.HasPrefix(source, "++") {
			return request, fmt.Errorf("the source %q is not a file or folder path", source)
		}
		absolute, err := filepath.Abs(source)
		if err != nil {
			return request, err
		}
		sources[i] = absolute
	}
	request.TaskStartRequestSourcePathTexts = sources
	for _, argument := range request.TaskStartRequestProgramArguments {
		if len(argument) < 3 || !strings.HasPrefix(argument, "++") {
			return request, fmt.Errorf("the program argument %q does not start with ++", argument)
		}
	}
	switch sandbox.FileSystemBackingName(request.TaskStartRequestFileSystemBackingName) {
	case "":
		request.TaskStartRequestFileSystemBackingName = string(sandbox.FileSystemBackingMemory)
		fallthrough
	case sandbox.FileSystemBackingMemory:
		if request.TaskStartRequestSandboxDirectoryText != "" {
			return request, errors.New("a sandbox folder is only for the os file system")
		}
	case sandbox.FileSystemBackingOs:
		if request.TaskStartRequestSandboxDirectoryText == "" {
			return request, errors.New("the os file system needs a sandbox folder")
		}
		absolute, err := filepath.Abs(request.TaskStartRequestSandboxDirectoryText)
		if err != nil {
			return request, err
		}
		request.TaskStartRequestSandboxDirectoryText = absolute
	default:
		return request, fmt.Errorf("unknown file system %q, want memory or os", request.TaskStartRequestFileSystemBackingName)
	}
	return request, nil
}

// taskStartRequestChildArguments are the arguments of TaskChildRun for a
// normal request, after TaskChildCommandWord.
func taskStartRequestChildArguments(request TaskStartRequest) []string {
	arguments := []string{request.TaskStartRequestFileSystemBackingName, request.TaskStartRequestSandboxDirectoryText, "--output-mode=instant"}
	if request.TaskStartRequestEnableText != "" {
		arguments = append(arguments, "--enable="+request.TaskStartRequestEnableText)
	}
	arguments = append(arguments, request.TaskStartRequestSourcePathTexts...)
	return append(arguments, request.TaskStartRequestProgramArguments...)
}
