package runstate

import (
	"strings"

	"github.com/skycoin/skycoin-cx/t1-cx-core-opcodetable"
)

// cxRunStateOpcodeCodes is what a run does in each built-in opcode on the old
// loop, and cxRunStateOpcodesShort marks the short commands. An opcode that
// waits only sometimes, as net.Update, sets the wait itself. Read only.
var cxRunStateOpcodeCodes, cxRunStateOpcodesShort = cxRunStateOpcodeCodesMake()

func cxRunStateOpcodeCodesMake() (codes [opcodetable.OpcodeSignatureTableSize]CxRunStateCode, short [opcodetable.OpcodeSignatureTableSize]bool) {
	for opcode := range codes {
		codes[opcode] = CxRunStateCodeInstructionsExecute
	}
	for _, row := range opcodetable.OpcodeLifecycleTable {
		if row.Code <= 0 || row.Code >= len(codes) {
			continue
		}
		codes[row.Code], short[row.Code] = cxRunStateOpcodeCodeOfRow(row.Code, row.BuiltinName)
	}
	return codes, short
}

// cxRunStateOpcodeCodeOfRow returns the state of the opcode with builtinName, and
// whether it is a short command.
func cxRunStateOpcodeCodeOfRow(opcode int, builtinName opcodetable.CXBuiltinName) (code CxRunStateCode, short bool) {
	switch builtinName {
	case "glfw.SwapBuffers":
		return CxRunStateCodeScreenFrameWait, false
	case "cxir.CxProgramImageRun":
		return CxRunStateCodeImageEndWait, false
	case "osproc.RunOutputSplit", "osproc.RunWait":
		return CxRunStateCodeHostAnswerWait, false
	case "read", "os.InputLineRead":
		return CxRunStateCodeInputWait, false
	case "printf":
		return CxRunStateCodeOutputWrittenWait, false
	case "net.ReadyCount", "net.ReadyNext", "net.Clock":
		return CxRunStateCodeHostCommandExecute, true
	}
	if strings.HasSuffix(string(builtinName), ".print") {
		return CxRunStateCodeOutputWrittenWait, false
	}
	switch opcodetable.OpcodeLibraryOf(opcode) {
	case opcodetable.LibraryCodeFile, opcodetable.LibraryCodeNet, opcodetable.LibraryCodeOsproc, opcodetable.LibraryCodeTerminal:
		return CxRunStateCodeHostCommandExecute, false
	case opcodetable.LibraryCodeGraphics, opcodetable.LibraryCodeHostAbi, opcodetable.LibraryCodeClock, opcodetable.LibraryCodeRandom:
		return CxRunStateCodeHostCommandExecute, true
	case opcodetable.LibraryCodeCompiler:
		return CxRunStateCodeImageCompile, false
	}
	return CxRunStateCodeInstructionsExecute, false
}

// CxRunStateOpcodeCodeOf returns what the run does in opcode on the old loop.
// A short command that no reader asked for counts as an instruction.
func (state *CxRunState) CxRunStateOpcodeCodeOf(opcode int) CxRunStateCode {
	if uint(opcode) >= uint(len(cxRunStateOpcodeCodes)) {
		// A registered Go function.
		return CxRunStateCodeHostCommandExecute
	}
	if opcode == opcodetable.OpLibraryCall {
		return CxRunStateCodeHostAnswerWait
	}
	if cxRunStateOpcodesShort[opcode] && !state.CxRunStateShortCommandsShown() {
		return CxRunStateCodeInstructionsExecute
	}
	return cxRunStateOpcodeCodes[opcode]
}
