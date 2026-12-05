package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// evidenceTestReports describes a synthetic six-host agreement. These are
// parser/comparator controls, never claims of execution on those hosts.
func evidenceTestReports() ([]EvidenceReport, EvidenceManifest) {
	hash := strings.Repeat("a", 64)
	expected := EvidenceManifest{Schema: 1, SourceCommit: hash, Repository: "skycoin/skycoin-cx", RunID: "42", Attempt: "1", Workflow: "check", Job: "check", GoVersion: "go1.27.4", Tags: "netgo osusergo", Profile: "old-loop/default-pointers/spec-v2/report-v1", CorpusSHA256: hash, Complete: true, ProducerStatus: "success"}
	var rows strings.Builder
	fmt.Fprintln(&rows, "old-loop\t4\t2612010002")
	for _, name := range evidenceCaseNames() {
		if strings.HasPrefix(name, "refusal/") {
			fmt.Fprintf(&rows, "%s\t%s\t%s\t-\t2007\ttrue\n", name, hash, hash)
		} else {
			fmt.Fprintf(&rows, "%s\t%s\t%s\t2\t0\t-\n", name, hash, hash)
		}
	}
	var reports []EvidenceReport
	for _, lane := range evidenceLanes {
		manifest := expected
		manifest.Lane, manifest.HostOS, manifest.HostArchitecture = lane, "linux", "amd64"
		manifest.TargetOS, manifest.TargetArchitecture = "linux", "amd64"
		switch lane {
		case "ubuntu-24.04-arm":
			manifest.HostArchitecture, manifest.TargetArchitecture = "arm64", "arm64"
		case "macos-latest":
			manifest.HostOS, manifest.TargetOS, manifest.HostArchitecture, manifest.TargetArchitecture = "darwin", "darwin", "arm64", "arm64"
		case "windows-latest":
			manifest.HostOS, manifest.TargetOS = "windows", "windows"
		case "linux-386":
			manifest.TargetArchitecture = "386"
		case "go-wasm":
			manifest.TargetOS, manifest.TargetArchitecture, manifest.NodeVersion = "js", "wasm", "v22.14.0"
			manifest.Job = "build-wasm"
		}
		reports = append(reports, EvidenceReport{Manifest: manifest, Chain: []byte(rows.String()), Spec: []byte("[chain] key value\nlanguage_version 2612010002\nspec_version 2\n"), Record: []byte("1\t60\t" + hash + "\t" + hash + "\n")})
	}
	return reports, expected
}

func TestEvidenceComparisonControls(test *testing.T) {
	reports, expected := evidenceTestReports()
	if problem := evidenceReportsCompare(reports, expected); problem != nil {
		test.Fatal(problem)
	}
	for name, change := range map[string]func(*EvidenceReport){
		"state hash": func(report *EvidenceReport) {
			report.Chain = bytes.Replace(report.Chain, []byte(strings.Repeat("a", 64)), []byte(strings.Repeat("b", 64)), 1)
		},
		"step count": func(report *EvidenceReport) {
			report.Chain = bytes.Replace(report.Chain, []byte("\t2\t0\t-"), []byte("\t3\t0\t-"), 1)
		},
		"refusal code": func(report *EvidenceReport) {
			report.Chain = bytes.Replace(report.Chain, []byte("\t2\t0\t-"), []byte("\t-\t2007\ttrue"), 1)
		},
		"record head": func(report *EvidenceReport) {
			report.Record = append([]byte(nil), report.Record...)
			report.Record[len(report.Record)-2] = 'b'
		},
		"record bytes": func(report *EvidenceReport) {
			report.Record = bytes.Replace(report.Record, []byte(strings.Repeat("a", 64)), []byte(strings.Repeat("b", 64)), 1)
		},
		"missing row": func(report *EvidenceReport) {
			lines := strings.Split(string(report.Chain), "\n")
			report.Chain = []byte(strings.Join(append(lines[:1], lines[2:]...), "\n"))
		},
		"duplicate row": func(report *EvidenceReport) {
			report.Chain = append(report.Chain, []byte(strings.Split(string(report.Chain), "\n")[1]+"\n")...)
		},
		"truncated row": func(report *EvidenceReport) { report.Chain = report.Chain[:len(report.Chain)-1] },
		"unknown row": func(report *EvidenceReport) {
			report.Chain = bytes.Replace(report.Chain, []byte("counter/0"), []byte("unknown/0"), 1)
		},
		"spec": func(report *EvidenceReport) { report.Spec = []byte("spec_version 1\n") },
		"pointer format": func(report *EvidenceReport) {
			report.Chain = bytes.Replace(report.Chain, []byte("old-loop\t4"), []byte("old-loop\t8"), 1)
		},
		"executor":            func(report *EvidenceReport) { report.Manifest.Profile = "vm" },
		"commit":              func(report *EvidenceReport) { report.Manifest.SourceCommit = strings.Repeat("b", 64) },
		"corpus":              func(report *EvidenceReport) { report.Manifest.CorpusSHA256 = strings.Repeat("b", 64) },
		"schema":              func(report *EvidenceReport) { report.Manifest.Schema++ },
		"run":                 func(report *EvidenceReport) { report.Manifest.RunID = "other" },
		"attempt":             func(report *EvidenceReport) { report.Manifest.Attempt = "2" },
		"workflow":            func(report *EvidenceReport) { report.Manifest.Workflow = "other" },
		"job provenance":      func(report *EvidenceReport) { report.Manifest.Job = "other" },
		"repository":          func(report *EvidenceReport) { report.Manifest.Repository = "other/repository" },
		"toolchain":           func(report *EvidenceReport) { report.Manifest.GoVersion = "other" },
		"build tags":          func(report *EvidenceReport) { report.Manifest.Tags += " ptr64" },
		"failed producer":     func(report *EvidenceReport) { report.Manifest.Complete = false },
		"earlier failed step": func(report *EvidenceReport) { report.Manifest.ProducerStatus = "failure" },
		"stdout":              func(report *EvidenceReport) { report.Output = []byte("changed\n") },
		"duplicate lane":      func(report *EvidenceReport) { report.Manifest.Lane = "ubuntu-latest" },
		"spoofed target":      func(report *EvidenceReport) { report.Manifest.TargetArchitecture = "arm64" },
	} {
		test.Run(name, func(test *testing.T) {
			reports, expected := evidenceTestReports()
			change(&reports[len(reports)-1])
			if problem := evidenceReportsCompare(reports, expected); problem == nil {
				test.Fatal("changed evidence accepted")
			}
		})
	}
	if problem := evidenceReportsCompare(reports[:len(reports)-1], expected); problem == nil {
		test.Fatal("missing artifact accepted")
	}
	reports[1] = reports[0]
	if problem := evidenceReportsCompare(reports, expected); problem == nil {
		test.Fatal("duplicated compatible lane accepted")
	}
}

func TestEvidenceFileIntegrity(test *testing.T) {
	directory := test.TempDir()
	reports, _ := evidenceTestReports()
	report := reports[0]
	report.Manifest.Files = map[string]EvidenceFile{}
	report.Manifest.Binaries = map[string]string{"chain": strings.Repeat("a", 64), "record": strings.Repeat("b", 64)}
	contents := map[string][]byte{"chain.tsv": report.Chain, "chain-spec.txt": report.Spec, "chain-output.txt": []byte("program output\n"), "record.tsv": report.Record, "chain-test.log": []byte("PASS\n"), "record-test.log": []byte("PASS\n")}
	for name, content := range contents {
		if problem := os.WriteFile(filepath.Join(directory, name), content, 0o644); problem != nil {
			test.Fatal(problem)
		}
		report.Manifest.Files[name] = EvidenceFile{SHA256: fmt.Sprintf("%x", sha256.Sum256(content)), Size: int64(len(content))}
	}
	if problem := evidenceManifestWrite(directory, report.Manifest); problem != nil {
		test.Fatal(problem)
	}
	if _, problem := evidenceRead(directory); problem != nil {
		test.Fatal(problem)
	}
	if problem := os.WriteFile(filepath.Join(directory, "chain.tsv"), []byte("truncated"), 0o644); problem != nil {
		test.Fatal(problem)
	}
	if _, problem := evidenceRead(directory); problem == nil {
		test.Fatal("changed file accepted with stale checksum")
	}
	if problem := os.WriteFile(filepath.Join(directory, "chain.tsv"), report.Chain, 0o644); problem != nil {
		test.Fatal(problem)
	}
	if problem := os.Remove(filepath.Join(directory, "record.tsv")); problem != nil {
		test.Fatal(problem)
	}
	if _, problem := evidenceRead(directory); problem == nil {
		test.Fatal("missing file accepted")
	}
}
