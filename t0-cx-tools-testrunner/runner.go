package testrunner

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// ExecutablePathText is the path of the cx binary the tests run.
type ExecutablePathText string

// DirectoryPathText is the directory the tests run cx in.
type DirectoryPathText string

// CommandLineText is the arguments of one cx run, split at each space.
type CommandLineText string

// StandardInputText is what a test pipes to the standard input of cx.
type StandardInputText string

// TestDescriptionText says what a test checks, for the report.
type TestDescriptionText string

// OutputMatchText is a text the output of a test must contain, or must not.
type OutputMatchText string

type Config struct {
	CxPath         ExecutablePathText
	WorkingDir     DirectoryPathText
	TestsMask      Bits
	LogMask        Bits
	DefaultTimeout time.Duration
}

type TestRunner struct {
	// VIOLATION: pointer at rest; becomes TestConfigGid in phase 3.
	cfg         *Config
	TestCount   int
	TestSuccess int
	TestSkipped int
}

func TestRunnerNew(cfg *Config) *TestRunner {
	return &TestRunner{
		cfg: cfg,
	}
}

func (t *TestRunner) Run(args CommandLineText, exitCode int, desc TestDescriptionText) {
	t.RunEx(args, exitCode, desc, TestStable, t.cfg.DefaultTimeout)
}

// RunWant is Run that also requires each of want to appear in the output.
func (t *TestRunner) RunWant(args CommandLineText, exitCode int, desc TestDescriptionText, want ...OutputMatchText) {
	t.runEx(args, "", exitCode, desc, TestStable, t.cfg.DefaultTimeout, want, nil)
}

// RunWantInput is RunWant with input piped to the program's stdin.
func (t *TestRunner) RunWantInput(args CommandLineText, input StandardInputText, exitCode int, desc TestDescriptionText, want ...OutputMatchText) {
	t.runEx(args, input, exitCode, desc, TestStable, t.cfg.DefaultTimeout, want, nil)
}

// RunMissing is Run that also requires none of missing to appear in the output.
func (t *TestRunner) RunMissing(args CommandLineText, exitCode int, desc TestDescriptionText, missing ...OutputMatchText) {
	t.runEx(args, "", exitCode, desc, TestStable, t.cfg.DefaultTimeout, nil, missing)
}

// RunWantEx is RunWant for the test sets in filter.
func (t *TestRunner) RunWantEx(args CommandLineText, exitCode int, desc TestDescriptionText, filter Bits, want ...OutputMatchText) {
	t.runEx(args, "", exitCode, desc, filter, t.cfg.DefaultTimeout, want, nil)
}

func (t *TestRunner) RunEx(args CommandLineText, exitCode int, desc TestDescriptionText, filter Bits, timeout time.Duration) {
	t.runEx(args, "", exitCode, desc, filter, timeout, nil, nil)
}

func (t *TestRunner) runEx(args CommandLineText, input StandardInputText, exitCode int, desc TestDescriptionText, filter Bits, timeout time.Duration, want []OutputMatchText, missing []OutputMatchText) {
	if timeout == 0 {
		timeout = t.cfg.DefaultTimeout
	}

	// A test runs only when every set it belongs to is enabled.
	if !BitsAllSet(t.cfg.TestsMask, filter) {
		if Has(t.cfg.LogMask, LogSkip) {
			fmt.Printf("#--- | SKIPPED | na | '%s' | na | na | %s\\n", args, desc)
		}

		t.TestSkipped = t.TestSkipped + 1
		return
	}

	start := time.Now().Unix()
	out, stderr, err := runCmd(t.cfg.CxPath, strings.Split(string(args), " "), input, t.cfg.WorkingDir, timeout)
	end := time.Now().Unix()

	timing := "na"
	if Has(t.cfg.LogMask, LogTime) {
		timing = fmt.Sprintf("%dms", end-start)
	}

	t.TestCount += 1

	var ec int
	if err != nil {
		if err == context.DeadlineExceeded {
			fmt.Printf("#%s%d | FAILED  | %s | '%s' | exec.Command timeout\n",
				padding(t), t.TestCount, timing, args)
			return
		}

		exitError, ok := err.(*exec.ExitError)
		if !ok {
			fmt.Printf("#%s%d | FAILED  | %s | '%s' | %v\n",
				padding(t), t.TestCount, timing, args, err)
			return
		}
		ec = exitError.ExitCode()
	}

	if ec != exitCode {
		if Has(t.cfg.LogMask, LogFail) {
			fmt.Printf("#%s%d | FAILED  | %s | '%s' | exec.Command exited with code %d, expected %d\n",
				padding(t), t.TestCount, timing, args, ec, exitCode)
		}

		if Has(t.cfg.LogMask, LogStderr) {
			fmt.Printf("#%s%d | Stderr: %v, %v\n",
				padding(t), t.TestCount, string(out), string(stderr))
		}
		return
	}

	output := string(out) + "\n" + string(stderr)
	fileLineOutput := compileErrorColumn.ReplaceAllString(output, "$1")
	for _, w := range want {
		if !strings.Contains(output, string(w)) && !strings.Contains(fileLineOutput, string(w)) {
			if Has(t.cfg.LogMask, LogFail) {
				fmt.Printf("#%s%d | FAILED  | %s | '%s' | output does not contain %q\n",
					padding(t), t.TestCount, timing, args, w)
			}
			return
		}
	}

	for _, absent := range missing {
		// A missing ":17 " names a line, not the column of another line.
		if strings.Contains(fileLineOutput, string(absent)) || (compileErrorColumn.MatchString(string(absent)) && strings.Contains(output, string(absent))) {
			if Has(t.cfg.LogMask, LogFail) {
				fmt.Printf("#%s%d | FAILED  | %s | '%s' | output contains %q\n",
					padding(t), t.TestCount, timing, args, absent)
			}
			return
		}
	}

	if Has(t.cfg.LogMask, LogSuccess) {
		fmt.Printf("#%s%d | SUCCESS | %s | '%s' | expected %d | got %d \n",
			padding(t), t.TestCount, timing, args, exitCode, ec)
	}
	t.TestSuccess += 1
}

func runCmd(path ExecutablePathText, args []string, input StandardInputText, dir DirectoryPathText, timeout time.Duration) (stdout []byte, stderr []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, string(path), args...)
	cmd.Dir = string(dir)
	cmd.Stdin = strings.NewReader(string(input))
	var stderrBuffer bytes.Buffer
	cmd.Stderr = &stderrBuffer
	stdout, err = cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		return stdout, stderrBuffer.Bytes(), ctx.Err()
	}
	return stdout, stderrBuffer.Bytes(), err
}

func padding(t *TestRunner) string {
	var padding string
	if t.TestCount < 10 {
		padding = "  "
	} else if t.TestCount < 100 {
		padding = " "
	}
	return padding
}

// compileErrorColumn matches the column of a file:line:column position, so a
// want or missing text written as file:line also matches with the column.
var compileErrorColumn = regexp.MustCompile(`(\.cx:\d+):\d+`)
