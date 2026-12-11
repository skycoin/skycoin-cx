# Clean core

Rule R19 of
[NamingStandard.md](../../../docs/NamingStandard.md#the-structure-rules).

The CX compiler and interpreter are pure. They use no file system, no network
and no OS. The caller fills a struct and feeds it in.

- The Go CLI may open files, gather them and inject them, "as needed for bootstrap".
- Inside the compiler and interpreter there is no `os`, `net`, `os/exec`, `io/fs` file access, environment read or clock read.
- File, network and process access in a running program goes through the system libraries the host enables (Conventions.md, rule 16), never through the core.

Check a change with

```
go list -deps ./<compiler-or-interpreter-package> | grep -E '^(os|net|os/exec|syscall)$'
```

Any line printed is a finding. Report the package and the import chain that
brings it in (`go list -deps -f '{{.ImportPath}} {{.Imports}}'`).

A name that hides the boundary is also a finding. `programhost` says neither
which side of the boundary it is on nor what it hosts (R20).
