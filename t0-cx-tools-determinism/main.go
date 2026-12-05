// determinism collects old-loop and record-encoding evidence, or compares
// evidence from the existing CI jobs. See docs/DeterminismCI.md.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type EvidenceFile struct {
	SHA256 string
	Size   int64
}

type EvidenceManifest struct {
	Schema             int
	Lane               string
	SourceCommit       string
	Repository         string
	RunID              string
	Attempt            string
	Workflow           string
	Job                string
	RunnerImage        string
	HostOS             string
	HostArchitecture   string
	TargetOS           string
	TargetArchitecture string
	GoVersion          string
	NodeVersion        string
	Tags               string
	Profile            string
	CorpusSHA256       string
	Binaries           map[string]string
	Files              map[string]EvidenceFile
	Complete           bool
	ProducerStatus     string
}

type EvidenceReport struct {
	Manifest EvidenceManifest
	Chain    []byte
	Spec     []byte
	Record   []byte
	Output   []byte
}

var evidenceLanes = []string{"ubuntu-latest", "ubuntu-24.04-arm", "macos-latest", "windows-latest", "linux-386", "go-wasm"}
var evidenceFiles = []string{"chain.tsv", "chain-spec.txt", "chain-output.txt", "record.tsv", "chain-test.log", "record-test.log"}

func main() {
	collect := flag.String("collect", "", "new directory to receive evidence")
	compare := flag.String("compare", "", "directory containing the six downloaded CI lanes")
	lane := flag.String("lane", "", "CI lane name")
	target := flag.String("target", "native", "native, 386 or wasm")
	tags := flag.String("tags", "netgo osusergo", "build tags, identical across lanes")
	flag.Parse()
	var problem error
	if flag.NArg() != 0 || (*collect == "") == (*compare == "") {
		problem = fmt.Errorf("give exactly one of -collect or -compare")
	} else if *collect != "" {
		problem = evidenceCollect(*collect, *lane, *target, *tags)
	} else {
		problem = evidenceCompare(*compare, *tags)
	}
	if problem != nil {
		fmt.Fprintln(os.Stderr, problem)
		os.Exit(1)
	}
}

func evidenceCommand(arguments ...string) (string, error) {
	// #nosec G204 -- Only fixed git/go/node invocations constructed in this collector reach this function; no shell or artifact-supplied command is used.
	output, problem := exec.Command(arguments[0], arguments[1:]...).CombinedOutput()
	if problem != nil {
		return "", fmt.Errorf("%s: %w\n%s", arguments[0], problem, output)
	}
	return strings.TrimSpace(string(output)), nil
}

func evidenceEnvironment(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func evidenceContext(tags string) (EvidenceManifest, error) {
	manifest := EvidenceManifest{Schema: 1, Tags: tags, Profile: "old-loop/default-pointers/spec-v2/report-v1", Files: map[string]EvidenceFile{}, Binaries: map[string]string{}}
	var problem error
	manifest.SourceCommit, problem = evidenceCommand("git", "rev-parse", "HEAD")
	if problem != nil {
		return manifest, problem
	}
	status, problem := evidenceCommand("git", "status", "--porcelain", "--untracked-files=normal")
	if problem != nil {
		return manifest, problem
	}
	if status != "" {
		return manifest, fmt.Errorf("evidence requires a clean committed checkout:\n%s", status)
	}
	manifest.Repository = evidenceEnvironment("GITHUB_REPOSITORY", "skycoin/skycoin-cx")
	manifest.RunID = evidenceEnvironment("GITHUB_RUN_ID", "local")
	manifest.Attempt = evidenceEnvironment("GITHUB_RUN_ATTEMPT", "1")
	manifest.Workflow = evidenceEnvironment("GITHUB_WORKFLOW", "local")
	manifest.Job = evidenceEnvironment("GITHUB_JOB", "local")
	manifest.ProducerStatus = evidenceEnvironment("CX_DETERMINISM_PRODUCER_STATUS", "success")
	manifest.RunnerImage = evidenceEnvironment("ImageOS", "local") + "/" + evidenceEnvironment("ImageVersion", "local")
	if source := os.Getenv("GITHUB_SHA"); source != "" && source != manifest.SourceCommit {
		return manifest, fmt.Errorf("checkout %s differs from workflow commit %s", manifest.SourceCommit, source)
	}
	version, problem := evidenceCommand("go", "env", "GOVERSION", "GOHOSTOS", "GOHOSTARCH")
	if problem != nil {
		return manifest, problem
	}
	values := strings.Fields(version)
	if len(values) != 3 {
		return manifest, fmt.Errorf("unexpected go env output %q", version)
	}
	manifest.GoVersion, manifest.HostOS, manifest.HostArchitecture = values[0], values[1], values[2]
	names, problem := evidenceCommand("git", "ls-files", "tests/examples/chain", "t11-cx-command-cx/chain_determinism_test.go", "t1-cx-runtime-hostrecord/testdata", "t0-cx-runtime-hostcommand/command_test.go", "t1-cx-runtime-hostrecord/record_test.go", "t1-cx-runtime-hostrecord/fixture_test.go", "t1-cx-runtime-hostrecord/determinism_test.go")
	if problem != nil {
		return manifest, problem
	}
	if names == "" {
		return manifest, fmt.Errorf("empty corpus")
	}
	hash := sha256.New()
	for _, name := range strings.Split(names, "\n") {
		content, problem := os.ReadFile(name)
		if problem != nil {
			return manifest, problem
		}
		if _, problem := fmt.Fprintf(hash, "%s\x00%x\n", name, sha256.Sum256(content)); problem != nil {
			return manifest, problem
		}
	}
	manifest.CorpusSHA256 = fmt.Sprintf("%x", hash.Sum(nil))
	return manifest, nil
}

func evidenceManifestWrite(directory string, manifest EvidenceManifest) error {
	content, problem := json.MarshalIndent(manifest, "", "  ")
	if problem != nil {
		return problem
	}
	return os.WriteFile(filepath.Join(directory, "manifest.json"), append(content, '\n'), 0o644)
}

func evidenceCollect(directory, lane, target, tags string) error {
	manifest, problem := evidenceContext(tags)
	if problem != nil {
		return problem
	}
	manifest.Lane, manifest.TargetOS, manifest.TargetArchitecture = lane, manifest.HostOS, manifest.HostArchitecture
	switch target {
	case "native":
	case "386":
		manifest.TargetOS, manifest.TargetArchitecture = "linux", "386"
	case "wasm":
		manifest.TargetOS, manifest.TargetArchitecture = "js", "wasm"
	default:
		return fmt.Errorf("unknown target %q", target)
	}
	if target == "wasm" {
		manifest.NodeVersion, problem = evidenceCommand("node", "--version")
		if problem != nil {
			return problem
		}
	}
	if problem := evidenceLaneCheck(manifest); problem != nil {
		return problem
	}
	directory, problem = filepath.Abs(directory)
	if problem != nil {
		return problem
	}
	if _, problem := os.Stat(directory); !os.IsNotExist(problem) {
		return fmt.Errorf("evidence destination must not already exist: %s", directory)
	}
	if problem := os.MkdirAll(directory, 0o755); problem != nil {
		return problem
	}
	if problem := evidenceManifestWrite(directory, manifest); problem != nil {
		return problem
	}
	binaryDirectory, problem := os.MkdirTemp("", "cx-determinism-")
	if problem != nil {
		return problem
	}
	defer func() {
		if problem := os.RemoveAll(binaryDirectory); problem != nil {
			fmt.Fprintln(os.Stderr, "temporary executable cleanup:", problem)
		}
	}()
	for _, suite := range []struct{ name, packagePath, testName string }{
		{"chain", "./t11-cx-command-cx", "TestChainDeterminismEvidence"},
		{"record", "./t1-cx-runtime-hostrecord", "TestRecordDeterminismEvidence"},
	} {
		binary := filepath.Join(binaryDirectory, suite.name+".test")
		if manifest.TargetOS == "windows" {
			binary += ".exe"
		}
		// #nosec G204 -- Builds the two fixed repository test packages with explicit flags and no shell.
		build := exec.Command("go", "test", "-c", "-tags="+tags, "-o", binary, suite.packagePath)
		build.Env = evidenceTargetEnvironment(manifest, "")
		output, problem := build.CombinedOutput()
		if problem != nil {
			if writeProblem := os.WriteFile(filepath.Join(directory, suite.name+"-test.log"), output, 0o644); writeProblem != nil {
				return writeProblem
			}
			return fmt.Errorf("build %s: %w\n%s", suite.name, problem, output)
		}
		content, problem := os.ReadFile(binary)
		if problem != nil {
			return problem
		}
		manifest.Binaries[suite.name] = fmt.Sprintf("%x", sha256.Sum256(content))
		arguments := []string{"-test.run=^" + suite.testName + "$", "-test.count=1", "-test.timeout=5m", "-test.v"}
		var run *exec.Cmd
		if target == "wasm" {
			goroot, problem := evidenceCommand("go", "env", "GOROOT")
			if problem != nil {
				return problem
			}
			arguments = append([]string{filepath.Join(goroot, "lib", "wasm", "wasm_exec_node.js"), binary}, arguments...)
			// #nosec G204 -- Runs Go's matching wasm launcher and the test binary just built locally, never code from downloaded artifacts.
			run = exec.Command("node", arguments...)
		} else {
			// #nosec G204 -- Executes only the test binary just built in this collector's private temporary directory.
			run = exec.Command(binary, arguments...)
		}
		run.Dir = strings.TrimPrefix(suite.packagePath, "./")
		run.Env = evidenceTargetEnvironment(manifest, directory)
		output, problem = run.CombinedOutput()
		if writeProblem := os.WriteFile(filepath.Join(directory, suite.name+"-test.log"), output, 0o644); writeProblem != nil {
			return writeProblem
		}
		if problem != nil {
			return fmt.Errorf("run %s: %w\n%s", suite.name, problem, output)
		}
	}
	for _, name := range evidenceFiles {
		content, problem := os.ReadFile(filepath.Join(directory, name))
		if problem != nil {
			return problem
		}
		manifest.Files[name] = EvidenceFile{SHA256: fmt.Sprintf("%x", sha256.Sum256(content)), Size: int64(len(content))}
	}
	manifest.Complete = manifest.ProducerStatus == "success"
	if problem := evidenceManifestWrite(directory, manifest); problem != nil {
		return problem
	}
	if !manifest.Complete {
		return fmt.Errorf("%s: earlier producer steps failed; diagnostics retained", lane)
	}
	fmt.Printf("%s: collected %s/%s evidence\n", lane, manifest.TargetOS, manifest.TargetArchitecture)
	return nil
}

func evidenceTargetEnvironment(manifest EvidenceManifest, directory string) []string {
	// Remove inherited target flags rather than introducing duplicate keys,
	// including on Windows, where environment names are case insensitive.
	var environment []string
	replaced := map[string]bool{"GOOS": true, "GOARCH": true, "CGO_ENABLED": true, "GOFLAGS": true, "GOEXPERIMENT": true, "GOAMD64": true, "GOARM64": true, "GO386": true, "CX_DETERMINISM_DIRECTORY": true}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if !replaced[strings.ToUpper(name)] {
			environment = append(environment, entry)
		}
	}
	return append(environment, "GOOS="+manifest.TargetOS, "GOARCH="+manifest.TargetArchitecture, "CGO_ENABLED=0", "GOFLAGS=", "GOEXPERIMENT=", "GOAMD64=v1", "GOARM64=v8.0", "GO386=sse2", "CX_DETERMINISM_DIRECTORY="+directory)
}

func evidenceLaneCheck(manifest EvidenceManifest) error {
	valid := false
	switch manifest.Lane {
	case "ubuntu-latest":
		valid = manifest.HostOS == "linux" && manifest.HostArchitecture == "amd64" && manifest.TargetOS == "linux" && manifest.TargetArchitecture == "amd64"
	case "ubuntu-24.04-arm":
		valid = manifest.HostOS == "linux" && manifest.HostArchitecture == "arm64" && manifest.TargetOS == "linux" && manifest.TargetArchitecture == "arm64"
	case "macos-latest":
		valid = manifest.HostOS == "darwin" && manifest.TargetOS == "darwin" && manifest.HostArchitecture == manifest.TargetArchitecture && (manifest.HostArchitecture == "amd64" || manifest.HostArchitecture == "arm64")
	case "windows-latest":
		valid = manifest.HostOS == "windows" && manifest.TargetOS == "windows" && manifest.HostArchitecture == manifest.TargetArchitecture && (manifest.HostArchitecture == "amd64" || manifest.HostArchitecture == "arm64")
	case "linux-386":
		valid = manifest.HostOS == "linux" && manifest.HostArchitecture == "amd64" && manifest.TargetOS == "linux" && manifest.TargetArchitecture == "386"
	case "go-wasm":
		valid = manifest.HostOS == "linux" && manifest.HostArchitecture == "amd64" && manifest.TargetOS == "js" && manifest.TargetArchitecture == "wasm" && manifest.NodeVersion != ""
	}
	if !valid {
		return fmt.Errorf("lane %q has incompatible host %s/%s and target %s/%s", manifest.Lane, manifest.HostOS, manifest.HostArchitecture, manifest.TargetOS, manifest.TargetArchitecture)
	}
	expectedJob := "check"
	if manifest.Lane == "go-wasm" {
		expectedJob = "build-wasm"
	}
	if manifest.RunID == "local" {
		expectedJob = "local"
	}
	if manifest.Job != expectedJob {
		return fmt.Errorf("%s: evidence belongs to job %q, want %q", manifest.Lane, manifest.Job, expectedJob)
	}
	return nil
}

func evidenceHashValid(value string) bool {
	decoded, problem := hex.DecodeString(value)
	return problem == nil && len(decoded) == sha256.Size && strings.ToLower(value) == value
}

func evidenceRead(directory string) (EvidenceReport, error) {
	var report EvidenceReport
	manifestFile, problem := os.Open(filepath.Join(directory, "manifest.json"))
	if problem != nil {
		return report, problem
	}
	content, problem := io.ReadAll(io.LimitReader(manifestFile, 65537))
	closeProblem := manifestFile.Close()
	if problem != nil {
		return report, problem
	}
	if closeProblem != nil {
		return report, closeProblem
	}
	if len(content) > 65536 {
		return report, fmt.Errorf("manifest too large")
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if problem := decoder.Decode(&report.Manifest); problem != nil {
		return report, problem
	}
	if problem := decoder.Decode(new(any)); problem != io.EOF {
		return report, fmt.Errorf("trailing manifest content")
	}
	manifest := report.Manifest
	if !manifest.Complete || len(manifest.Files) != len(evidenceFiles) || len(manifest.Binaries) != 2 || !evidenceHashValid(manifest.Binaries["chain"]) || !evidenceHashValid(manifest.Binaries["record"]) {
		return report, fmt.Errorf("incomplete producer manifest")
	}
	for _, name := range evidenceFiles {
		fingerprint, present := manifest.Files[name]
		if !present || !evidenceHashValid(fingerprint.SHA256) || fingerprint.Size <= 0 || fingerprint.Size > 10<<20 {
			return report, fmt.Errorf("invalid file manifest for %s", name)
		}
		file, problem := os.Open(filepath.Join(directory, name))
		if problem != nil {
			return report, problem
		}
		content, problem := io.ReadAll(io.LimitReader(file, fingerprint.Size+1))
		closeProblem := file.Close()
		if problem != nil {
			return report, problem
		}
		if closeProblem != nil {
			return report, closeProblem
		}
		if int64(len(content)) != fingerprint.Size || fmt.Sprintf("%x", sha256.Sum256(content)) != fingerprint.SHA256 {
			return report, fmt.Errorf("%s checksum or size differs", name)
		}
		switch name {
		case "chain.tsv":
			report.Chain = content
		case "chain-spec.txt":
			report.Spec = content
		case "chain-output.txt":
			report.Output = content
		case "record.tsv":
			report.Record = content
		}
	}
	return report, nil
}

func evidenceCaseNames() []string {
	var names []string
	for _, example := range []struct {
		name  string
		count int
	}{{"counter", 5}, {"genetic", 4}, {"slices", 4}, {"contract", 4}} {
		for sequence := 0; sequence < example.count; sequence++ {
			names = append(names, fmt.Sprintf("%s/%d", example.name, sequence))
		}
	}
	return append(names, "refusal/log-count", "refusal/call", "refusal/limit", "limit/exact", "refusal/one-less", "recovery/count", "refusal/memory", "refusal/damaged", "refusal/version", "refusal/float", "refusal/host", "refusal/recursion")
}

func evidenceRows(content []byte) (map[string]string, error) {
	lines := strings.Split(string(content), "\n")
	if len(lines) < 2 || lines[len(lines)-1] != "" {
		return nil, fmt.Errorf("chain report is truncated")
	}
	header := strings.Split(lines[0], "\t")
	if len(header) != 3 || header[0] != "old-loop" || header[1] != "4" {
		return nil, fmt.Errorf("incompatible chain executor/pointer profile")
	}
	if _, problem := strconv.ParseUint(header[2], 10, 64); problem != nil {
		return nil, fmt.Errorf("invalid language version")
	}
	expected := map[string]bool{}
	for _, name := range evidenceCaseNames() {
		expected[name] = true
	}
	rows := map[string]string{"profile": lines[0]}
	for _, line := range lines[1 : len(lines)-1] {
		columns := strings.Split(line, "\t")
		if len(columns) != 6 || !expected[columns[0]] {
			return nil, fmt.Errorf("unknown or malformed chain row %q", line)
		}
		if _, present := rows[columns[0]]; present {
			return nil, fmt.Errorf("duplicate case %s", columns[0])
		}
		for _, hash := range columns[1:3] {
			if hash != "-" && !evidenceHashValid(hash) {
				return nil, fmt.Errorf("invalid hash in %s", columns[0])
			}
		}
		code, problem := strconv.ParseUint(columns[4], 10, 32)
		if problem != nil {
			return nil, fmt.Errorf("invalid refusal code in %s", columns[0])
		}
		if code == 0 {
			if _, problem := strconv.ParseUint(columns[3], 10, 64); problem != nil || strings.HasPrefix(columns[0], "refusal/") || columns[1] == "-" || columns[2] == "-" || columns[5] != "-" {
				return nil, fmt.Errorf("invalid successful step %s", columns[0])
			}
		} else if !strings.HasPrefix(columns[0], "refusal/") || code < 2001 || code > 2008 || columns[3] != "-" || columns[1] != columns[2] || (columns[1] == "-" && columns[5] != "-") || (columns[1] != "-" && columns[5] != "true") {
			return nil, fmt.Errorf("invalid refused step %s", columns[0])
		}
		rows[columns[0]] = line
	}
	if len(rows) != len(expected)+1 {
		return nil, fmt.Errorf("missing chain rows: got %d, want %d", len(rows)-1, len(expected))
	}
	return rows, nil
}

func evidenceReportsCompare(reports []EvidenceReport, expected EvidenceManifest) error {
	if len(reports) != len(evidenceLanes) {
		return fmt.Errorf("got %d lanes, require %d", len(reports), len(evidenceLanes))
	}
	seen := map[string]bool{}
	var reference EvidenceReport
	var referenceRows map[string]string
	for index, report := range reports {
		manifest := report.Manifest
		if problem := evidenceLaneCheck(manifest); problem != nil {
			return problem
		}
		if seen[manifest.Lane] {
			return fmt.Errorf("duplicate lane %s", manifest.Lane)
		}
		seen[manifest.Lane] = true
		if !manifest.Complete || manifest.ProducerStatus != "success" || manifest.Schema != 1 || manifest.SourceCommit != expected.SourceCommit || manifest.Repository != expected.Repository || manifest.RunID != expected.RunID || manifest.Attempt != expected.Attempt || manifest.Workflow != expected.Workflow || manifest.GoVersion != expected.GoVersion || manifest.CorpusSHA256 != expected.CorpusSHA256 || manifest.Profile != expected.Profile || manifest.Tags != expected.Tags {
			return fmt.Errorf("%s: incompatible schema, provenance, corpus or execution profile", manifest.Lane)
		}
		rows, problem := evidenceRows(report.Chain)
		if problem != nil {
			return fmt.Errorf("%s: %w", manifest.Lane, problem)
		}
		language := strings.Split(rows["profile"], "\t")[2]
		if !bytes.Contains(report.Spec, []byte("\nspec_version 2\n")) || !bytes.Contains(report.Spec, []byte("\nlanguage_version "+language+"\n")) {
			return fmt.Errorf("%s: spec does not match the evidence profile", manifest.Lane)
		}
		fields := strings.Split(strings.TrimSuffix(string(report.Record), "\n"), "\t")
		if len(fields) != 4 || fields[0] != "1" || !evidenceHashValid(fields[2]) || !evidenceHashValid(fields[3]) || !bytes.HasSuffix(report.Record, []byte("\n")) {
			return fmt.Errorf("%s: malformed record evidence", manifest.Lane)
		}
		if count, problem := strconv.ParseUint(fields[1], 10, 64); problem != nil || count == 0 {
			return fmt.Errorf("%s: invalid record entry count", manifest.Lane)
		}
		if index == 0 {
			reference, referenceRows = report, rows
			continue
		}
		if !bytes.Equal(reference.Spec, report.Spec) {
			return fmt.Errorf("%s: chain spec differs from %s", manifest.Lane, reference.Manifest.Lane)
		}
		if !bytes.Equal(reference.Output, report.Output) {
			return fmt.Errorf("%s: chain stdout differs from %s", manifest.Lane, reference.Manifest.Lane)
		}
		keys := append([]string{"profile"}, evidenceCaseNames()...)
		for _, name := range keys {
			if rows[name] != referenceRows[name] {
				return fmt.Errorf("%s: %s differs from %s\nwant %s\n got %s", manifest.Lane, name, reference.Manifest.Lane, referenceRows[name], rows[name])
			}
		}
		if !bytes.Equal(reference.Record, report.Record) {
			return fmt.Errorf("%s: record format, bytes or BLAKE3 head differs from %s", manifest.Lane, reference.Manifest.Lane)
		}
	}
	return nil
}

func evidenceCompare(directory, tags string) error {
	expected, problem := evidenceContext(tags)
	if problem != nil {
		return problem
	}
	var paths []string
	fileDirectories := map[string]bool{}
	problem = filepath.WalkDir(directory, func(path string, entry fs.DirEntry, walkProblem error) error {
		if walkProblem != nil {
			return walkProblem
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink in evidence: %s", path)
		}
		if !entry.IsDir() {
			if !entry.Type().IsRegular() {
				return fmt.Errorf("non-regular evidence file %s", path)
			}
			fileDirectories[filepath.Dir(path)] = true
			known := entry.Name() == "manifest.json"
			for _, name := range evidenceFiles {
				known = known || entry.Name() == name
			}
			if !known {
				return fmt.Errorf("unexpected evidence file %s", path)
			}
			if entry.Name() == "manifest.json" {
				paths = append(paths, filepath.Dir(path))
			}
		}
		return nil
	})
	if problem != nil {
		return problem
	}
	if len(paths) != len(fileDirectories) {
		return fmt.Errorf("evidence directory without a producer manifest")
	}
	sort.Strings(paths)
	var reports []EvidenceReport
	for _, path := range paths {
		report, problem := evidenceRead(path)
		if problem != nil {
			return fmt.Errorf("%s: %w", path, problem)
		}
		reports = append(reports, report)
	}
	if problem := evidenceReportsCompare(reports, expected); problem != nil {
		return problem
	}
	fmt.Printf("all six lanes agree: %d chain cases, old-loop/default-pointers, record format 1\n", len(evidenceCaseNames()))
	return nil
}
