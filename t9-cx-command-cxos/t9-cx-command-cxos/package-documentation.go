// Package cxos is the CX process server, layer 2 of the CX stack: base
// drivers (t0-cx-library-driver), the CX language and VM, this server, then
// agents and skills. A TaskServer starts CX programs as tasks, lists them,
// reports their state, open files and output, and stops them. It is also an
// http.Handler that serves the same as JSON, so another Go program can mount
// it, and t10-cx-command-main serves it alone.
//
// Each task is a child process that runs one program with cx.ProgramRun.
// Two programs cannot share one process: the compiler, the library tables
// and the open file table of t0-cx-core-filetable are process globals,
// and cx.ProgramRun runs a program that uses a system library other than
// osproc, clock and random to its end under one lock. The child sends its
// output and the open and close of its files to the server as JSON lines on
// its stdout, and stops the program when its stdin closes. A program that
// sends to the network reaches the host network as cx does. There is no
// network driver yet, so a task lists no sockets (TODO: list them once
// t0-cx-library-driver has a network driver).
package cxos
