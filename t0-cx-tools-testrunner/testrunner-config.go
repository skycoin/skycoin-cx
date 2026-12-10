package testrunner

type Config struct {
	CxPath                ExecutablePathText
	WorkingDir            DirectoryPathText
	TestsMask             Bits
	LogMask               Bits
	TimeoutDefaultSeconds int
}
