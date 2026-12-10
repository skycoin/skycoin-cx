package main

// functionQualifiedName is the full name of a function from go/types, such
// as (*pkg.Type).Method.
type functionQualifiedName string

// runRoot is the run loop. Every function with the OpcodeGoFunction signature
// is a root as well, and every ProviderCommandRun method, which the host
// opcodes call through the hostcommand.Provider interface.
const runRoot functionQualifiedName = modulePath + "/t4-cx-runtime-interpreter.RunCxAst"
