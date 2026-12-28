package main

import (
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// NameCheckVagueWords are the words of the AGENTS.md Naming section that do
// not say what a name is. A Go name with one of them as a word is a finding.
var NameCheckVagueWords = map[NameWordText]bool{
	"data": true, "info": true, "tmp": true, "temp": true, "item": true,
	"thing": true, "stuff": true, "misc": true, "do": true, "handle": true,
	"handler": true, "process": true, "manager": true, "helper": true,
	"util": true, "message": true,
}

// NameWords splits a name into its lowercase words at underscores, at a
// lower to upper case step and at the end of an upper case run.
func NameWords(identifierName NameDeclaredIdentifier) []NameWordText {
	var words []NameWordText
	runes := []rune(identifierName)
	start := 0
	flush := func(end int) {
		if end > start {
			words = append(words, NameWordText(strings.ToLower(string(runes[start:end]))))
		}
	}
	for i, r := range runes {
		if r == '_' {
			flush(i)
			start = i + 1
			continue
		}
		if i == start || !unicode.IsUpper(r) {
			continue
		}
		previous := runes[i-1]
		nextLower := i+1 < len(runes) && unicode.IsLower(runes[i+1])
		if unicode.IsLower(previous) || unicode.IsDigit(previous) || (unicode.IsUpper(previous) && nextLower) {
			flush(i)
			start = i
		}
	}
	flush(len(runes))
	return words
}

// NameFinding returns why a Go name breaks the Naming rules, or "" when it
// does not. The R6 representation check comes last, so a name keeps the
// finding it had before that rule was checked.
func NameFinding(row NameRow) NameFindingText {
	words := NameWords(row.DeclaredName)
	if len(words) > 1 && (words[0] == "is" || words[0] == "has") {
		return "is/has prefix"
	}
	for _, word := range words {
		if NameCheckVagueWords[word] {
			return NameFindingText("vague word " + word)
		}
	}
	if word := NameCheckUnqualifiedWord(words); word != "" {
		return NameFindingText("unqualified " + word)
	}
	if NameCheckPackageLevel(row) {
		if finding := NameCheckPackageLevelFinding(row, words); finding != "" {
			return finding
		}
	}
	if NameCheckGenericNames[row.DeclaredName] {
		return NameFindingText("generic name " + string(row.DeclaredName))
	}
	return NameCheckRepresentationFinding(row, words)
}

// NameCheckPackageLevelFinding returns why a package level name breaks the
// Naming rules that apply only there, or "".
func NameCheckPackageLevelFinding(row NameRow, words []NameWordText) NameFindingText {
	if len([]rune(row.DeclaredName)) == 1 {
		return "single letter"
	}
	if strings.Contains(strings.Trim(string(row.DeclaredName), "_"), "_") {
		return "underscore, not Java type name style"
	}
	if row.Exported && row.Kind != "field" && row.Kind != "method" && row.Kind != "interface_method" &&
		len(words) > 1 && words[0] == NameWordText(strings.ToLower(string(row.Package))) {
		return "repeats the package name"
	}
	if row.Exported && (row.Kind == "function" || row.Kind == "method") && len(words) > 1 &&
		NameCheckVerbs[words[0]] && !NameCheckInterfaceMethods[row.DeclaredName] {
		return "verb first, the subject leads"
	}
	for _, word := range words {
		if NameCheckAbbreviations[word] {
			return NameFindingText("abbreviation " + word)
		}
	}
	return ""
}

// NameCheckKey names a finding without its line, so an allowlist entry
// survives edits elsewhere in the file. A package is keyed by its directory.
func NameCheckKey(row NameRow) NameCheckKeyText {
	if row.Kind == "package" {
		return NameCheckKeyText(path.Dir(string(row.File)) + "|package||" + string(row.DeclaredName))
	}
	return NameCheckKeyText(string(row.File) + "|" + string(row.Kind) + "|" + string(row.Parent) + "|" + string(row.DeclaredName))
}

// NameCheckFindings returns the sorted keys of the Go findings outside test
// files, each with its reason. Imports are skipped, their names are not ours.
func NameCheckFindings(rows []NameRow) map[NameCheckKeyText]NameFindingText {
	findings := map[NameCheckKeyText]NameFindingText{}
	for _, row := range rows {
		if row.Language != NameLanguageGo || row.Kind == "import" {
			continue
		}
		if directory := NameDirectoryName(path.Dir(string(row.File))); row.Kind == "package" && !strings.Contains(string(directory), "/") && strings.HasPrefix(string(directory), "t") {
			if finding := NameCheckDirectoryFinding(directory, NamePackageName(strings.TrimSuffix(string(row.DeclaredName), "_test"))); finding != "" {
				findings[NameCheckKeyText(string(directory)+"|directory||"+string(directory))] = finding
			}
		}
		if row.TestFile {
			continue
		}
		if finding := NameFinding(row); finding != "" {
			findings[NameCheckKey(row)] = finding
		}
	}
	return findings
}

// NameCheckAllowlistRead reads the allowlist keys, one per line. Blank lines
// and lines starting with # are skipped, so a comment can give the reason.
func NameCheckAllowlistRead(file string) (map[NameCheckKeyText]bool, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	allowed := map[NameCheckKeyText]bool{}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		allowed[NameCheckKeyText(line)] = true
	}
	return allowed, nil
}

// NameCheckCompare returns the findings missing from the allowlist and the
// allowlist entries that are no longer findings, both sorted.
func NameCheckCompare(findings map[NameCheckKeyText]NameFindingText, allowed map[NameCheckKeyText]bool) (added []NameCheckReportLineText, fixed []NameCheckKeyText) {
	for key, finding := range findings {
		if !allowed[key] {
			added = append(added, NameCheckReportLineText(string(key)+"  ("+string(finding)+")"))
		}
	}
	for key := range allowed {
		if _, found := findings[key]; !found {
			fixed = append(fixed, key)
		}
	}
	slices.Sort(added)
	slices.Sort(fixed)
	return added, fixed
}

// NameCheckRun prints the new and the fixed findings and reports whether
// both lists are empty.
func NameCheckRun(rows []NameRow, allowlistPath string, output io.Writer) (bool, error) {
	allowed, err := NameCheckAllowlistRead(allowlistPath)
	if err != nil {
		return false, err
	}
	added, fixed := NameCheckCompare(NameCheckFindings(rows), allowed)
	var report strings.Builder
	for _, key := range added {
		report.WriteString("name breaks the Naming section of AGENTS.md, rename it: " + string(key) + "\n")
	}
	for _, key := range fixed {
		report.WriteString("fixed, remove from " + allowlistPath + ": " + string(key) + "\n")
	}
	report.WriteString(fmt.Sprintln(len(allowed), "allowlisted names"))
	if _, err := io.WriteString(output, report.String()); err != nil {
		return false, err
	}
	return len(added) == 0 && len(fixed) == 0, nil
}

// NameCheckVerbs are the verbs that may not lead an exported function or
// method name. The subject leads, so related names sort together:
// RouteGroupClose, not CloseRouteGroup. Run and compile are not listed, they
// are subjects as well, as in RunBuffersPrepare and CompileErrorList.
var NameCheckVerbs = map[NameWordText]bool{
	"add": true, "alloc": true, "allocate": true, "append": true, "apply": true,
	"assign": true, "build": true, "calculate": true, "cast": true,
	"check": true, "clear": true, "close": true, "collect": true,
	"compute": true, "convert": true, "copy": true, "create": true, "declare": true,
	"decode": true, "delete": true, "deserialize": true, "emit": true, "encode": true,
	"execute": true, "extract": true, "find": true, "format": true, "free": true,
	"generate": true, "get": true, "init": true, "insert": true, "load": true,
	"lookup": true, "make": true, "mark": true, "new": true, "open": true,
	"parse": true, "pop": true, "print": true, "push": true, "read": true,
	"register": true, "release": true, "remove": true, "reset": true,
	"resize": true, "resolve": true, "save": true, "scan": true,
	"serialize": true, "set": true, "start": true, "stop": true, "update": true,
	"validate": true, "verify": true, "write": true,
}

// NameCheckInterfaceMethods are method names that a standard interface or a
// generated parser calls, which keep their Go name.
var NameCheckInterfaceMethods = map[NameDeclaredIdentifier]bool{
	"String": true, "Error": true, "Unwrap": true, "Is": true, "As": true,
	"Read": true, "Write": true, "Close": true, "Seek": true, "Format": true,
	"MarshalBinary": true, "UnmarshalBinary": true, "MarshalJSON": true,
	"UnmarshalJSON": true, "MarshalText": true, "UnmarshalText": true,
	"Len": true, "Less": true, "Swap": true, "Lex": true, "ReadByte": true,
	"WriteByte": true, "WriteString": true, "ReadRune": true, "Reset": true,
}

// NameCheckAbbreviations are shortened words that are not the usual name of
// what they stand for. CX type and opcode words such as str, ptr and jmp are
// CX names, and the compiler words arg, instr and spec are usual, so none of
// them is listed.
var NameCheckAbbreviations = map[NameWordText]bool{
	"prgrm": true, "expr": true, "exprs": true, "fn": true, "fns": true,
	"glbl": true, "glbls": true, "inp": true, "inps": true, "idx": true,
	"sym": true, "syms": true, "decl": true, "decls": true, "obj": true,
	"objs": true, "val": true, "vals": true, "num": true, "cnt": true,
	"sig": true, "typ": true, "cur": true, "curr": true, "prev": true,
	"res": true, "ret": true, "elt": true, "elem": true, "cxe": true,
	"cxf": true, "strct": true,
}

// NameCheckPackageLevel reports whether a row is declared at package level,
// where a name is read far from its declaration.
func NameCheckPackageLevel(row NameRow) bool {
	switch row.Kind {
	case "function", "method", "struct", "type", "enum", "enum_value", "constant",
		"global_variable", "field", "interface", "interface_method", "function_type":
		return true
	}
	return false
}

// NameCheckDirectoryPattern is the form of a package directory,
// t<N>-cx-<layer>-<subject>, see docs/NamingPlan.md.
var NameCheckDirectoryPattern = regexp.MustCompile(`^t[0-9]+-cx-(core|host|compiler|runtime|library|tools|command)-([a-z0-9]+)$`)

// NameCheckDirectoryFinding returns why a package directory breaks the
// form, or why its package clause is not its subject, or "".
func NameCheckDirectoryFinding(directory NameDirectoryName, packageName NamePackageName) NameFindingText {
	match := NameCheckDirectoryPattern.FindStringSubmatch(string(directory))
	if match == nil {
		return "directory not t<N>-cx-<layer>-<subject>"
	}
	if packageName != "main" && packageName != NamePackageName(match[2]) {
		return NameFindingText("package clause is not the directory subject " + match[2])
	}
	return ""
}

// NameCheckQualifiedWords name a real concept only together with the thing
// they belong to: ConstantValue and FunctionResult say what they hold, value
// and result do not. docs/NamingStandard.md rule R2.
var NameCheckQualifiedWords = map[NameWordText]bool{
	"value": true, "result": true, "object": true, "tool": true, "name": true,
}

// NameCheckTypeWords name only how a value is stored, so they do not qualify
// a word of NameCheckQualifiedWords: valueStr is as vague as value.
var NameCheckTypeWords = map[NameWordText]bool{
	"str": true, "string": true, "text": true, "bytes": true, "byte": true,
	"int": true, "i8": true, "i16": true, "i32": true, "i64": true,
	"ui8": true, "ui16": true, "ui32": true, "ui64": true,
	"f32": true, "f64": true, "bool": true, "ptr": true, "slice": true,
}

// NameCheckUnqualifiedWord returns the word of NameCheckQualifiedWords that a
// name has without anything it belongs to, or "".
func NameCheckUnqualifiedWord(words []NameWordText) NameWordText {
	var qualified NameWordText
	for _, word := range words {
		switch {
		case NameCheckQualifiedWords[word] && qualified == "":
			qualified = word
		case NameCheckTypeWords[word]:
		default:
			return ""
		}
	}
	return qualified
}

// NameCheckGenericNames are whole names that AGENTS.md lists as not saying
// what they are. The Naming section, "A name that does not say what it is".
var NameCheckGenericNames = map[NameDeclaredIdentifier]bool{"Get": true, "get": true}

// NameCheckRepresentationKinds are the kinds that hold a value, whose last
// word names its representation (docs/NamingWorkflow.md, Names by kind).
var NameCheckRepresentationKinds = map[NameKindName]bool{
	"type": true, "field": true, "global_variable": true, "constant": true,
	"local_variable": true, "local_constant": true, "loop_variable": true,
	"parameter": true, "result": true,
}

// NameCheckRepresentationWords are last words that name a representation or
// a quantity outside the closed list of rule R6 in docs/NamingStandard.md,
// each with the list word that replaces it.
var NameCheckRepresentationWords = map[NameWordText]NameWordText{
	"str": "Text", "string": "Text", "txt": "Text",
	"id": "Identifier", "ids": "Identifier",
	"uri": "Url", "json": "JsonText",
	"num": "Count or Index", "number": "Count or Index",
	"len": "Count or Bytes", "length": "Count or Bytes", "size": "Count or Bytes",
	"ms": "Milliseconds", "msec": "Milliseconds", "millis": "Milliseconds", "millisecond": "Milliseconds",
	"sec": "Seconds", "secs": "Seconds",
	"timeout": "a unit, Seconds or Milliseconds", "duration": "a unit, Seconds or Milliseconds",
	"delay": "a unit, Seconds or Milliseconds", "interval": "a unit, Seconds or Milliseconds",
}

// NameCheckRepresentationFinding returns why the last word of a value name
// is a representation outside the R6 list, or "".
func NameCheckRepresentationFinding(row NameRow, words []NameWordText) NameFindingText {
	if !NameCheckRepresentationKinds[row.Kind] || len(words) == 0 {
		return ""
	}
	last := words[len(words)-1]
	replacement, found := NameCheckRepresentationWords[last]
	if !found {
		return ""
	}
	return NameFindingText("representation " + string(last) + ", R6 takes " + string(replacement))
}
