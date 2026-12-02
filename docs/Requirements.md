# CX requirements

Requirements set for CX by its lead developer, Synth. Each one is a rule the
language, the compiler, the runtime and the repository must keep. The date is
when the requirement was stated. Where a requirement is in progress, the task
or pull request is named.

## Language

1. **Compile-time if is separate from runtime if.** (2026-12-02) A
   compile-time conditional is its own construct. Its condition is a
   constant expression, and the branch not taken is not compiled. The runtime
   `if` is unchanged. Built as `#if` in skycoin-cx#701, see
   [Compile-time if](../LanguageGuide.md#compile-time-if).
2. **No floating point in chain programs.** (2026-12-01, D194) Chain mode
   refuses every f32 and f64 type and operation at compile time, under chain
   spec version 2.

## Execution environment

3. **CX is a minimal language.** (2026-12-02, T55) Shell, networking, file
   system, graphics, processes, user input and the clock are provided by the
   execution environment, not the language. See [Sandbox.md](Sandbox.md).
4. **One command per host action.** (2026-12-02, T55) Every host action is a
   command run by a provider, so a program can be limited to an allowed subset
   and its run can be recorded and replayed deterministically.
5. **System libraries are separate from utility libraries.** (2026-12-02) The
   libraries that touch the host (networking, file system, GPU and so on) are
   named apart from pure utility libraries, by a prefix such as `sys/`. In
   progress.
6. **The shell is part of the environment, not the host.** (2026-11-29, D172)
   `cxshell` runs inside the process on the environment's file backing, with
   no host processes, network or clock.

## Dependencies and builds

7. **Dependencies are packaged locally.** (2026-12-02) A project keeps its
   dependencies with it. There is no global, system wide distribution of CX
   packages. In progress.
8. **No cgo in the core.** (2026-12-02) The compiler, the executor and chain
   mode build without cgo. Only the optional `cxfx` graphics build uses cgo.
   `make check` fails on any cgo package in the default build.
9. **The fiber chain is a separate project.** (2026-12-02, T54) The fiber
   chain node lives in
   [skycoin-cx-fiber](https://github.com/skycoin/skycoin-cx-fiber), so CX
   does not depend on the Skycoin daemon, gnet or pex.
10. **Library packages do not read the environment.** (2026-12-02) Only the
    command packages read environment variables. `make check-environment`
    enforces this.
11. **Builds are reproducible.** (2026-12-02) The same commit gives the same
    release binary on any machine. `make check-reproducible` builds every
    release platform twice and compares hashes.

## Programs and agents

12. **JSON only on the LLM path.** (2026-12-02) JSON is isolated to the
    request and response path of a language model. Internal state, tool
    dispatch, storage and logs use typed records, not JSON. The agents
    support both a JSON and a non-JSON model path. In progress (per agent
    reports).
13. **No strings on the hot path.** (2026-12-02) Function calls, dispatch
    and lookups on a hot path use ids, enums or typed values, not strings.
    String use that remains on a hot path is commented where it occurs.
    In progress.
