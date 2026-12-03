package testrunner

const (
	TestNone   Bits = 0
	TestStable Bits = 1 << iota
	TestIssue
	TestGui
	TestExamples
	TestAll = TestStable | TestIssue | TestGui | TestExamples
)

// FlagBitName is the word of one bit in the --log, --enable-tests and
// --disable-tests flags.
type FlagBitName string

var TestBits = map[FlagBitName]Bits{
	"all":      TestAll,
	"stable":   TestStable,
	"issue":    TestIssue,
	"gui":      TestGui,
	"examples": TestExamples,
}

const (
	LogNone    Bits = 0
	LogSuccess Bits = 1 << iota
	LogStderr
	LogFail
	LogSkip
	LogTime
	LogAll = LogSuccess | LogStderr | LogFail | LogSkip | LogTime
)

var LogBits = map[FlagBitName]Bits{
	"all":     LogAll,
	"success": LogSuccess,
	"stderr":  LogStderr,
	"fail":    LogFail,
	"skip":    LogSkip,
	"time":    LogTime,
}
