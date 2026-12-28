# Host paths

This page is the policy for the paths of the host file system that cx and
the tools read and write, the types of `t0-cx-library-driver/t0-cx-core-hostpath`. Program
paths inside the sandbox, `sandbox.Path`, are covered in the file library
section of the language guide and are unchanged by this page.

## The decision

Synth set the rule in the dev group on 2026-12-09:

> No unicode relative to project folder working folder or inside. And warning
> if os path contains any unicode. But allow. document policy

and then the form a path takes:

> So oath [path] is prefix/directory/working path. Probably gid. And then the
> relative or internal path from base.

It narrows the rules of 2026-12-08 in #414, "Unicode banned in path names"
and "Path lengths max of 255 characters", which #798 applied to the whole
path. A non-ASCII home directory, TMPDIR or cache was then refused.

## A path is a base and a relative part

Every host path is held as two parts.

- The base is a directory that cx did not choose: the working directory, the
  project folder, or a directory the system gives. It may hold any byte but
  NUL. A base is registered once in the base table of the process and named
  by a `hostpath.BaseGid`. When its text holds a byte outside printable ASCII,
  registration prints one warning to stderr.
- The relative part is the path below the base. It holds only printable
  ASCII, the bytes 0x20 to 0x7e, and is at most 255 bytes, not counting the
  separator after the base. A path that breaks this is refused.

The text of a path is the text of its base followed by its relative part,
byte for byte as it was given, so the os calls and the names the compiler
stores for source files are unchanged.

There are two kinds of base. A project base is a project or working folder,
and an absolute path below one is split at the longest one that holds it. A
system base is a directory the system gives, and only a path joined to it
through its Gid is below it, so the order in which system bases are
registered never changes how another path is split.

## Where the boundary is drawn

| Path | Base | Relative part |
| --- | --- | --- |
| A relative path, such as an argument `src/main.cx` or `-o out` | the working directory, `BaseGidWorkingDirectory` | the whole path |
| An absolute path below the working directory | the working directory, a project base | the rest |
| A workspace from `--cxpath`, `CXPATH` or the home directory, `WorkspaceRoot` | the workspace itself, a project base, unless it is below another | `/src` and the import directories below it |
| A source directory named on the command line, or an import directory, `SourceFileInDirectoryNew` | that directory, a project base | every file found below it |
| The root of `--sandbox`, `SandboxRoot` | the root, a project base | the paths below it |
| A directory the system gives as a directory, `CoreDirectory` and `OutputDirectory`: the cores cache key directory, the directory of the cx executable, a `--core` directory | the directory itself, a system base | each core or file joined to it |
| Any other absolute file path: a temporary directory under TMPDIR, the LLVM runtime in the user cache, an absolute `-o` | its directory, a system base | its last element |

A path outside every project folder is a system path, so a file under TMPDIR,
a file in the user cache and an absolute `-o` elsewhere are allowed with a
warning about their directory. The name of the file itself is still chosen by
cx or by the user, and stays printable ASCII.

The working directory is read with `os.Getwd` when a path is split, so a
path is split against the working directory of the moment. Bases are
compared as text, so a path that reaches a project folder through another
spelling, such as `/var` for `/private/var` on macOS, is outside it.

## The warning

```
warning: host path "/home/josé" holds bytes that are not printable ASCII, which are allowed only above the project and working folder, see docs/HostPaths.md
```

The warning names the base up to the end of the element that holds its first
byte outside printable ASCII, and prints once per such prefix in a process.
The home directory, the user cache below it, the cores cache and a TMPDIR
below it give one warning, not one per directory or per file.

## The length limit

The 255 byte limit is on the relative part only. The base gets no limit of
cx beyond what the OS enforces, `ENAMETOOLONG` past `PATH_MAX` (4096 bytes
on Linux, 1024 on macOS) and 255 bytes per element, while Go opens a long
absolute path on Windows with the `\\?\` prefix. The base is where the user
or the system put the project, the home or the temporary directory, which cx
cannot change. A second limit there would refuse an install that is
otherwise valid, as the ASCII rule did, so it is left to the OS.

## Examples

| Path | Working directory | Result |
| --- | --- | --- |
| `café.cx` | any | refused, byte 0xc3 at offset 3 |
| `tree/süb/x.cx`, found below the argument `tree` | any | refused |
| `/home/josé/work/main.cx` | `/home/josé/work` | accepted, warning for `/home/josé` |
| `main.cx` | `/home/josé/work` | accepted, warning for `/home/josé` |
| `/home/josé/other/süb/x.cx`, found below the argument `/home/josé/other` | `/home/josé/work` | refused, the argument is the project folder |
| `/home/josé/other/main.cx` | `/home/josé/work` | accepted, warning for `/home/josé` |
| `/home/jo/cx/src/lïb/a.cx`, an import below the workspace `/home/jo/cx` | any | refused |
| `/tmp/josé/cx-llvm-123`, from TMPDIR `/tmp/josé` | any | accepted, warning for `/tmp/josé` |
| `/home/josé/.cache/cx/cores/v1-linux-amd64/cx-core` | any | accepted, warning for `/home/josé` |
| `/tmp/josé/fïle`, as an absolute `-o` | any | refused, the file name is the relative part |
| a relative `-o` of 254 bytes with `--target=llvm` | any | refused, its LLVM module `.ll` is 257 bytes |
| a path 256 bytes below `/home/jo/cx` | any | refused |

## The base table stays in the process

A `BaseGid` is an index into a table of the process. It is never serialized,
never written to a record or a file, and never reaches the program hash. The
types keep only the Gid and the relative part, and every caller reads the path
through `Text`, which joins them. The order in which bases are registered is
therefore never visible outside the process. Interning order fed the program
hash in #808, which is why this matters.

`BaseGid` is not a tagged handle of [GidVariants.md](GidVariants.md). Those
are the handles of CX programs, and `t0-cx-core-gidtag` is tier 0 like
`t0-cx-library-driver/t0-cx-core-hostpath`, which cannot import it.

The existing types, `Path`, `SourceFile`, `CoreDirectory` and the rest, carry
the base Gid with their relative part rather than a second set of types. Their
constructors still take the whole path, so the call sites that build them did
not change, and the boundary is drawn in one place, the split in
`path-validate.go`. The one new entry point is `SourceFileInDirectoryNew`,
which `sourceargs.ProjectDirectoryParse` calls with the directory a file was
found in.
