package hostpath

// DatabaseFile is the bolt file of the package store tools. The zero value
// is no file.
type DatabaseFile struct {
	pathText string
}

// DatabaseFileNew validates pathText as a host path that names a file.
func DatabaseFileNew(pathText string) (DatabaseFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return DatabaseFile{}, refusal
	}
	return DatabaseFile{pathText: pathText}, nil
}

// Text returns the path as given.
func (databaseFile DatabaseFile) Text() string {
	return databaseFile.pathText
}

// ProfileFile is a CPU or heap profile that cx writes.
type ProfileFile struct {
	pathText string
}

// ProfileFileNew validates pathText as a host path that names a file.
func ProfileFileNew(pathText string) (ProfileFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return ProfileFile{}, refusal
	}
	return ProfileFile{pathText: pathText}, nil
}

// BuiltProgramFile is the file cx build writes, a program appended to a core,
// an image or an LLVM module or executable.
type BuiltProgramFile struct {
	pathText string
}

// BuiltProgramFileNew validates pathText as a host path that names a file.
func BuiltProgramFileNew(pathText string) (BuiltProgramFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return BuiltProgramFile{}, refusal
	}
	return BuiltProgramFile{pathText: pathText}, nil
}

// Text returns the path as given.
func (builtProgramFile BuiltProgramFile) Text() string {
	return builtProgramFile.pathText
}

// SourceFile is a CX source file that cx or a tool reads from the host, as
// the command line names it or a directory listing finds it.
type SourceFile struct {
	pathText string
}

// SourceFileNew validates pathText as a host path that names a file.
func SourceFileNew(pathText string) (SourceFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return SourceFile{}, refusal
	}
	return SourceFile{pathText: pathText}, nil
}

// Text returns the path as given.
func (sourceFile SourceFile) Text() string {
	return sourceFile.pathText
}

// Path returns the profile as a host path, for the file log.
func (profileFile ProfileFile) Path() Path {
	return Path(profileFile)
}

// NetReplayRecordFile is the replay record of the net library that a run
// writes with --net-record or reads with --net-replay or CX_NET_REPLAY.
type NetReplayRecordFile struct {
	pathText string
}

// NetReplayRecordFileNew validates pathText as a host path that names a file.
func NetReplayRecordFileNew(pathText string) (NetReplayRecordFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return NetReplayRecordFile{}, refusal
	}
	return NetReplayRecordFile{pathText: pathText}, nil
}

// Text returns the path as given.
func (recordFile NetReplayRecordFile) Text() string {
	return recordFile.pathText
}

// HostTraceFile is the file cx --trace appends the host commands of a run
// to, in the text form of t1-cx-runtime-hosttrace.
type HostTraceFile struct {
	pathText string
}

// HostTraceFileNew validates pathText as a host path that names a file.
func HostTraceFileNew(pathText string) (HostTraceFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return HostTraceFile{}, refusal
	}
	return HostTraceFile{pathText: pathText}, nil
}

// Text returns the path as given, or "" for the zero value, no trace.
func (traceFile HostTraceFile) Text() string {
	return traceFile.pathText
}

// ChainFile is a file cx chain reads or writes: the spec, a state, the
// calls, the log, the secret key or the output of -o.
type ChainFile struct {
	pathText string
}

// ChainFileNew validates pathText as a host path that names a file.
func ChainFileNew(pathText string) (ChainFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return ChainFile{}, refusal
	}
	return ChainFile{pathText: pathText}, nil
}

// Text returns the path as given, or "" for the zero value, a flag not given.
func (chainFile ChainFile) Text() string {
	return chainFile.pathText
}

// ShellScriptFile is the script cx shell reads when it is named as the
// first argument.
type ShellScriptFile struct {
	pathText string
}

// ShellScriptFileNew validates pathText as a host path that names a file.
func ShellScriptFileNew(pathText string) (ShellScriptFile, error) {
	if refusal := filePathTextCheck(pathText); refusal != nil {
		return ShellScriptFile{}, refusal
	}
	return ShellScriptFile{pathText: pathText}, nil
}

// Text returns the path as given.
func (scriptFile ShellScriptFile) Text() string {
	return scriptFile.pathText
}
