package cx

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/skycoin/skycoin-cx/t0-cx-core-textsections"
)

// executionRecordFile is the parsed record file.
type executionRecordFile struct {
	inputs   map[string]executionRecordInput
	records  []executionRecord
	excluded []executionRecordExclusion
}

// executionRecordFileRead parses the record file, in the text form of
// t0-cx-core-textsections.
func executionRecordFileRead(path string) (executionRecordFile, error) {
	file := executionRecordFile{inputs: map[string]executionRecordInput{}}
	content, err := os.ReadFile(path)
	if err != nil {
		return file, err
	}
	sections, err := textsections.TextSectionsRead(content)
	if err != nil {
		return file, fmt.Errorf("%s: %w", path, err)
	}
	for _, section := range sections {
		for _, entry := range section.TextSectionEntries {
			line := entry.TextSectionEntryText
			fail := func(problem string) error {
				return fmt.Errorf("%s:%d: %s: %q", path, entry.TextSectionEntryLine, problem, line)
			}
			fields := strings.Fields(string(line))
			switch section.TextSectionName {
			case "format":
				if len(fields) != 2 || fields[0] != strconv.Itoa(executionRecordsFormatVersion) || fields[1] != executionRecordHashName {
					return file, fail(fmt.Sprintf("want format %d and hash %s", executionRecordsFormatVersion, executionRecordHashName))
				}
			case "inputs":
				var input executionRecordInput
				rest := string(line)
				quoted := func() (string, bool) {
					prefix, err := strconv.QuotedPrefix(rest)
					if err != nil {
						return "", false
					}
					rest = strings.TrimLeft(rest[len(prefix):], " ")
					value, err := strconv.Unquote(prefix)
					return value, err == nil
				}
				stdin, ok := quoted()
				if !ok {
					return file, fail("stdin is not a quoted string")
				}
				input.stdin = stdin
				countText, after, _ := strings.Cut(rest, " ")
				count, err := strconv.Atoi(countText)
				if err != nil {
					return file, fail("no argument count")
				}
				rest = after
				for range count {
					argument, ok := quoted()
					if !ok {
						return file, fail("an argument is not a quoted string")
					}
					input.arguments = append(input.arguments, argument)
				}
				if rest == "" {
					return file, fail("no program name")
				}
				file.inputs[rest] = input
			case "records":
				if len(fields) < 7 {
					return file, fail("want 7 columns")
				}
				exitCode, err := strconv.Atoi(fields[5])
				if err != nil {
					return file, fail("the exit code is not a number")
				}
				file.records = append(file.records, executionRecord{
					recordHash: fields[0], programHash: fields[1], sourceHash: fields[2], inputHash: fields[3],
					outputHash: fields[4], exitCode: exitCode, name: strings.Join(fields[6:], " "),
				})
			case "excluded":
				if len(fields) < 2 {
					return file, fail("want a reason and a name")
				}
				file.excluded = append(file.excluded, executionRecordExclusion{reason: fields[0], name: strings.Join(fields[1:], " ")})
			case "reasons":
			default:
				return file, fail("a line outside a known section")
			}
		}
	}
	return file, nil
}

// executionRecordFileWrite writes the record file.
func executionRecordFileWrite(path string, file executionRecordFile) error {
	section := func(name textsections.TextSectionHeaderName, columns string, lines []string) textsections.TextSection {
		entries := make([]textsections.TextSectionEntry, len(lines))
		for index, line := range lines {
			entries[index].TextSectionEntryText = textsections.TextSectionEntryLineText(line)
		}
		return textsections.TextSection{TextSectionName: name, TextSectionColumns: textsections.TextSectionColumnsParse(columns), TextSectionEntries: entries}
	}
	var inputs, records, reasons, excluded []string
	for _, name := range slices.Sorted(maps.Keys(file.inputs)) {
		input := file.inputs[name]
		line := strconv.Quote(input.stdin) + " " + strconv.Itoa(len(input.arguments))
		for _, argument := range input.arguments {
			line += " " + strconv.Quote(argument)
		}
		inputs = append(inputs, line+" "+name)
	}
	for _, record := range file.records {
		records = append(records, fmt.Sprintf("%s %s %s %s %s %d %s", record.recordHash, record.programHash, record.sourceHash, record.inputHash, record.outputHash, record.exitCode, record.name))
	}
	for _, key := range slices.Sorted(maps.Keys(executionRecordReasons)) {
		reasons = append(reasons, key+" "+executionRecordReasons[key])
	}
	for _, exclusion := range file.excluded {
		excluded = append(excluded, exclusion.reason+" "+exclusion.name)
	}
	content := textsections.TextSectionsWrite([]textsections.TextSectionCommentText{
		"Execution records of the CX programs in tests/, see docs/ExecutionRecords.md.",
		"make records writes this file from the old loop and keeps the inputs",
		"section, which is edited by hand. Review the diff before committing it.",
	}, []textsections.TextSection{
		section("format", "version hash", []string{fmt.Sprintf("%d %s", executionRecordsFormatVersion, executionRecordHashName)}),
		section("inputs", "stdin argument-count arguments name", inputs),
		section("records", "record-hash program-hash source-hash input-hash output-hash exit-code name", records),
		section("reasons", "key text", reasons),
		section("excluded", "reason name", excluded),
	})
	return os.WriteFile(path, content, 0o644)
}
