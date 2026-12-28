package main

import (
	"bytes"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// dispatchGroup is one switch opcodegen writes, with the build tag of its
// file and of the file that stands in for it without the tag.
type dispatchGroup struct {
	group      opcodetable.OpcodeGroup
	path       generatedFilePathText
	pkg        goPackageName
	function   goFunctionName
	tag        goBuildTagText
	tagOff     goBuildTagText
	importPath goImportPathText
	importName goPackageName
}

var dispatchGroups = []dispatchGroup{
	{opcodetable.OpcodeGroupOsCore, "t5-cx-library-core/core-opcode-dispatch-os-core", "core", "coreOpcodeDispatchOsCore", "!nocxos", "nocxos", "github.com/skycoin/skycoin-cx/t4-cx-library-osopcodes", "osopcodes"},
	{opcodetable.OpcodeGroupRegexp, "t5-cx-library-core/core-opcode-dispatch-regexp", "core", "coreOpcodeDispatchRegexp", "!noregexp", "noregexp", "github.com/skycoin/skycoin-cx/t4-cx-library-regexp", "regexp"},
	{opcodetable.OpcodeGroupTerminal, "t5-cx-library-core/core-opcode-dispatch-terminal", "core", "coreOpcodeDispatchTerminal", "", "", "github.com/skycoin/skycoin-cx/t4-cx-library-terminalopcodes", "terminalopcodes"},
	{opcodetable.OpcodeGroupCxfx, "t5-cx-library-graphics/cxfx-opcode-dispatch", "graphics", "CxfxOpcodeDispatch", "cxfx && !js", "!cxfx", "", ""},
	{opcodetable.OpcodeGroupCxfx, cxfxDispatchWebglPath, "graphics", "CxfxOpcodeDispatch", "cxfx && js", "", "", ""},
	{opcodetable.OpcodeGroupCipher, "t4-cx-library-cipher/cipher-opcode-dispatch", "cipher", "CipherOpcodeDispatch", "!nocipher", "nocipher", "", ""},
	{opcodetable.OpcodeGroupNet, "t4-cx-library-netopcodes/net-opcode-dispatch", "netopcodes", "NetOpcodeDispatch", "", "", "", ""},
	{opcodetable.OpcodeGroupFile, "t5-cx-library-fileopcodes/file-opcode-dispatch", "fileopcodes", "FileOpcodeDispatch", "!nocxos", "nocxos", "", ""},
	{opcodetable.OpcodeGroupOsproc, "t5-cx-library-fileopcodes/osproc-opcode-dispatch", "fileopcodes", "OsprocOpcodeDispatch", "!nocxos", "nocxos", "", ""},
	{opcodetable.OpcodeGroupReflect, "t4-cx-library-reflectopcodes/reflect-opcode-dispatch", "reflectopcodes", "ReflectOpcodeDispatch", "", "", "", ""},
	{opcodetable.OpcodeGroupSerialize, "t4-cx-library-serializeopcodes/serialize-opcode-dispatch", "serializeopcodes", "SerializeOpcodeDispatch", "", "", "", ""},
	{opcodetable.OpcodeGroupMeta, "t4-cx-library-metaopcodes/meta-opcode-dispatch", "metaopcodes", "MetaOpcodeDispatch", "", "", "", ""},
	{opcodetable.OpcodeGroupCxir, "t4-cx-library-cxiropcodes/cxir-opcode-dispatch", "cxiropcodes", "CxirOpcodeDispatch", "", "", "", ""},
	{opcodetable.OpcodeGroupCompiler, "t4-cx-library-compileropcodes/compiler-opcode-dispatch", "compileropcodes", "CompilerOpcodeDispatch", "", "", "", ""},
	{opcodetable.OpcodeGroupHostAbi, "t4-cx-library-hostabiopcodes/host-abi-opcode-dispatch", "hostabiopcodes", "HostAbiOpcodeDispatch", "", "", "", ""},
}

// cxfxDispatchWebglPath is the cxfx switch of the js/wasm build, which calls
// t0-cx-library-webgl where the desktop switch calls go-gl.
const cxfxDispatchWebglPath generatedFilePathText = "t5-cx-library-graphics/cxfx-opcode-dispatch-webgl"

// coreImports are the handler packages of OpcodeGroupCore.
var coreImports = map[goPackageName]goImportPathText{
	"opcodes": "github.com/skycoin/skycoin-cx/t4-cx-runtime-opcodes",
	"printer": "github.com/skycoin/skycoin-cx/t4-cx-runtime-printer",
}

const astImport goSourceText = "\t// GCREACH: t3-cx-core-ast owns the heap. The switch hands the operands to the\n\t// handlers and allocates nothing, see docs/GarbageCollector.md.\n\t\"github.com/skycoin/skycoin-cx/t3-cx-core-ast\"\n"

const dispatchParameters goSourceText = "(prgrm *ast.CXProgram, code int, inputs []ast.CXValue, outputs []ast.CXValue) bool"

// dispatchFiles returns the switch files: CoreOpcodeDispatch for the core
// group, with the opcodes of the tagged core groups in their own files, and
// CxfxOpcodeDispatch in t5-cx-library-graphics.
func (gen *generated) dispatchFiles() map[generatedFilePathText][]byte {
	files := map[generatedFilePathText][]byte{}
	var b bytes.Buffer
	b.WriteString(string(header))
	b.WriteString("package core\n\nimport (\n" + string(astImport))
	for _, packageName := range []goPackageName{"opcodes", "printer"} {
		fmt.Fprintf(&b, "\t%s %q\n", packageName, coreImports[packageName])
	}
	b.WriteString(")\n\n// CoreOpcodeDispatch runs opcode code of the core on its operands, the\n// handler of its row of opcodetable.OpcodeDefinitionTable, and reports false for\n// an opcode the core does not link (decision D21).\n")
	b.WriteString("func CoreOpcodeDispatch" + string(dispatchParameters) + " {\n\tswitch code {\n")
	for _, row := range opcodetable.OpcodeDefinitionTable {
		pkg, function, _ := goFunctionSplit(row.GoFunction)
		if goFunctionPackages[pkg] == opcodetable.OpcodeGroupCore && row.GoFunction != "" {
			fmt.Fprintf(&b, "\tcase %d:\n\t\t%s.%s(prgrm, inputs, outputs)\n", row.Code, pkg, function)
		}
	}
	for _, group := range dispatchGroups[:3] {
		b.WriteString("\tcase ")
		for i, code := range gen.groupNumbers(group.group) {
			if i > 0 {
				b.WriteString(", ")
			}
			fmt.Fprint(&b, code)
		}
		fmt.Fprintf(&b, ":\n\t\treturn %s(prgrm, code, inputs, outputs)\n", group.function)
	}
	b.WriteString("\tdefault:\n\t\treturn false\n\t}\n\treturn true\n}\n")
	files["t5-cx-library-core/core-opcode-dispatch_gen.go"] = b.Bytes()
	for _, group := range dispatchGroups {
		files[group.path+"_gen.go"] = gen.dispatchGroupFile(group)
		if group.tagOff != "" {
			files[group.path+"_"+generatedFilePathText(strings.Replace(string(group.tagOff), "!", "no", 1))+"_gen.go"] = dispatchGroupOffFile(group)
		}
	}
	return files
}

// groupNumbers returns the numbers of the handled opcodes of group.
func (gen *generated) groupNumbers(group opcodetable.OpcodeGroup) []int {
	var numbers []int
	for _, row := range opcodetable.OpcodeDefinitionTable {
		if rowGroup, _ := definitionGroup(row); row.GoFunction != "" && rowGroup == group {
			numbers = append(numbers, row.Code)
		}
	}
	return numbers
}

func (gen *generated) dispatchGroupFile(group dispatchGroup) []byte {
	var cases bytes.Buffer
	importsUsed := map[goPackageName]bool{}
	valueTypesUsed := false
	for _, row := range opcodetable.OpcodeDefinitionTable {
		_, function, _ := goFunctionSplit(row.GoFunction)
		if rowGroup, _ := definitionGroup(row); row.GoFunction == "" || rowGroup != group.group {
			continue
		}
		if goFunctionInline(function) {
			body, _ := inlineCase(row, function)
			inlinePackages(function, importsUsed)
			valueTypesUsed = true
			fmt.Fprintf(&cases, "\tcase %d:\n\t\t%s\n", row.Code, body)
			continue
		}
		call := function
		if group.importName != "" {
			call = goFunctionText(group.importName) + "." + function
		}
		fmt.Fprintf(&cases, "\tcase %d:\n\t\t%s(prgrm, inputs, outputs)\n", row.Code, call)
	}
	var b bytes.Buffer
	if group.tag != "" {
		fmt.Fprintf(&b, "//go:build %s\n\n", group.tag)
	}
	fmt.Fprintf(&b, "%spackage %s\n\nimport (\n", header, group.pkg)
	importNames := make([]goPackageName, 0, len(importsUsed))
	for importName := range importsUsed {
		importNames = append(importNames, importName)
	}
	slices.Sort(importNames)
	imports := inlineImports
	if group.path == cxfxDispatchWebglPath {
		imports = inlineImportsWebgl
	}
	for _, importName := range importNames {
		importPath := imports[importName]
		if path.Base(string(importPath)) == string(importName) {
			fmt.Fprintf(&b, "\t%q\n", importPath)
		} else {
			fmt.Fprintf(&b, "\t%s %q\n", importName, importPath)
		}
	}
	if len(importNames) > 0 {
		b.WriteString("\n")
	}
	if valueTypesUsed {
		b.WriteString("\t\"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes\"\n")
	}
	if group.pkg == "core" {
		b.WriteString(string(astImport))
	} else {
		b.WriteString("\t\"github.com/skycoin/skycoin-cx/t3-cx-core-ast\"\n")
	}
	if group.importPath != "" {
		fmt.Fprintf(&b, "\t%s %q\n", group.importName, group.importPath)
	}
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "// %s runs the opcode code of opcodetable.%s on its operands\n// and reports false for any other opcode.\n", group.function, groupNames[group.group])
	fmt.Fprintf(&b, "func %s%s {\n\tswitch code {\n", group.function, dispatchParameters)
	b.Write(cases.Bytes())
	b.WriteString("\tdefault:\n\t\treturn false\n\t}\n\treturn true\n}\n")
	return b.Bytes()
}

func dispatchGroupOffFile(group dispatchGroup) []byte {
	var b bytes.Buffer
	fmt.Fprintf(&b, "//go:build %s\n\n%spackage %s\n\nimport (\n", group.tagOff, header, group.pkg)
	if group.pkg == "core" {
		b.WriteString(string(astImport))
	} else {
		b.WriteString("\t\"github.com/skycoin/skycoin-cx/t3-cx-core-ast\"\n")
	}
	b.WriteString(")\n\n")
	fmt.Fprintf(&b, "// %s reports false, the build tags leave out opcodetable.%s.\n", group.function, groupNames[group.group])
	fmt.Fprintf(&b, "func %s%s {\n\treturn false\n}\n", group.function, dispatchParameters)
	return b.Bytes()
}
