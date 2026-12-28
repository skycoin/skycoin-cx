package cxos

// TaskServerOptions are the settings of a TaskServer. A zero field takes
// its default.
type TaskServerOptions struct {
	// TaskServerOptionsChildCommandPathText is the program a task runs in,
	// one that calls TaskChildRun first thing in main. The default is the
	// running program, os.Executable.
	TaskServerOptionsChildCommandPathText string
	// TaskServerOptionsChildCommandArguments come before the arguments of
	// TaskChildRun. The default is TaskChildCommandWord alone.
	TaskServerOptionsChildCommandArguments []string
	// TaskServerOptionsOutputLimitBytes is how much of stdout and of stderr
	// a task keeps, the last bytes. The default is 1 MiB each.
	TaskServerOptionsOutputLimitBytes int
	// TaskServerOptionsStopWaitMilliseconds is how long TaskStop waits for
	// the program to stop before it kills the child. The default is 5000.
	TaskServerOptionsStopWaitMilliseconds int
}
