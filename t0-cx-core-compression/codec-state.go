package compression

type codecState int

const (
	stateNew codecState = iota
	stateReady
	stateClosed
)
