package cx

// executionRecordForm is one way of running a program.
type executionRecordForm string

const (
	executionRecordFormOld       executionRecordForm = "old"
	executionRecordFormVm        executionRecordForm = "vm"
	executionRecordFormImageOld  executionRecordForm = "image-old"
	executionRecordFormImageVm   executionRecordForm = "image-vm"
	executionRecordFormBuilt     executionRecordForm = "built"
	executionRecordFormNative    executionRecordForm = "native"
	executionRecordFormImageCore executionRecordForm = "image-core"
)
