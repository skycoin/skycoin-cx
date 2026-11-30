package fiberchain

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"

	chain "github.com/skycoin/skycoin-cx/t5-cx-runtime-chain"
)

// Genesis is the CX data of the genesis entry: the whole chain spec text,
// the hash of the program sources, and what the genesis run of chain.StepGenesis
// gives, the hash of the compiled program, the state hash and the steps.
type Genesis struct {
	GenesisSpecText     []byte
	GenesisProgramHash  [sha256.Size]byte
	GenesisCompiledHash [sha256.Size]byte
	GenesisStateHash    [sha256.Size]byte
	GenesisStepCount    uint64
}

// CallResult is what one call of a block gave: its steps and its refusal
// code, 0 when it ran.
type CallResult struct {
	CallResultStepCount   uint64
	CallResultRefusalCode chain.RefusalCode
}

// Receipt is the CX data of the receipt that ends a block with calls: the
// state hash before the block, the state hash after it, and the result of
// each call in order.
type Receipt struct {
	ReceiptPreviousHash [sha256.Size]byte
	ReceiptStateHash    [sha256.Size]byte
	ReceiptResults      []CallResult
}

// ProgramHash returns the hash a genesis entry holds for the source files of
// a program: the sha256 of the sha256 of the base name and of the content of
// each file in order. The compiled program stores the names, so they count.
func ProgramHash(names []string, sources [][]byte) [sha256.Size]byte {
	var hashes []byte
	for index, source := range sources {
		name := sha256.Sum256([]byte(names[index]))
		hash := sha256.Sum256(source)
		hashes = append(append(hashes, name[:]...), hash[:]...)
	}
	return sha256.Sum256(hashes)
}

// GenesisEncode returns genesis as the bytes of a genesis entry.
func GenesisEncode(genesis Genesis) []byte {
	encoded := binary.AppendUvarint(nil, uint64(len(genesis.GenesisSpecText)))
	encoded = append(encoded, genesis.GenesisSpecText...)
	encoded = append(encoded, genesis.GenesisProgramHash[:]...)
	encoded = append(encoded, genesis.GenesisCompiledHash[:]...)
	encoded = append(encoded, genesis.GenesisStateHash[:]...)
	return binary.AppendUvarint(encoded, genesis.GenesisStepCount)
}

// GenesisDecode reads the bytes GenesisEncode writes.
func GenesisDecode(encoded []byte) (Genesis, error) {
	var genesis Genesis
	reader := recordReader{recordReaderRest: encoded}
	genesis.GenesisSpecText = reader.recordReaderBytes(reader.recordReaderUvarint())
	copy(genesis.GenesisProgramHash[:], reader.recordReaderBytes(sha256.Size))
	copy(genesis.GenesisCompiledHash[:], reader.recordReaderBytes(sha256.Size))
	copy(genesis.GenesisStateHash[:], reader.recordReaderBytes(sha256.Size))
	genesis.GenesisStepCount = reader.recordReaderUvarint()
	return genesis, reader.recordReaderEnd("genesis entry")
}

// ReceiptEncode returns receipt as the bytes of a receipt.
func ReceiptEncode(receipt Receipt) []byte {
	encoded := append([]byte(nil), receipt.ReceiptPreviousHash[:]...)
	encoded = append(encoded, receipt.ReceiptStateHash[:]...)
	encoded = binary.AppendUvarint(encoded, uint64(len(receipt.ReceiptResults)))
	for _, result := range receipt.ReceiptResults {
		encoded = binary.AppendUvarint(encoded, result.CallResultStepCount)
		encoded = binary.AppendUvarint(encoded, uint64(result.CallResultRefusalCode))
	}
	return encoded
}

// ReceiptDecode reads the bytes ReceiptEncode writes.
func ReceiptDecode(encoded []byte) (Receipt, error) {
	var receipt Receipt
	reader := recordReader{recordReaderRest: encoded}
	copy(receipt.ReceiptPreviousHash[:], reader.recordReaderBytes(sha256.Size))
	copy(receipt.ReceiptStateHash[:], reader.recordReaderBytes(sha256.Size))
	count := reader.recordReaderUvarint()
	for index := uint64(0); index < count && reader.recordReaderProblem == nil; index++ {
		steps := reader.recordReaderUvarint()
		code := reader.recordReaderUvarint()
		if code > uint64(^chain.RefusalCode(0)) {
			reader.recordReaderProblem = fmt.Errorf("refusal code %d is too large", code)
		}
		receipt.ReceiptResults = append(receipt.ReceiptResults, CallResult{CallResultStepCount: steps, CallResultRefusalCode: chain.RefusalCode(code)})
	}
	return receipt, reader.recordReaderEnd("receipt")
}

// recordReader reads the fields of a record in order and keeps the first
// problem, after which every read gives zero.
type recordReader struct {
	recordReaderRest    []byte
	recordReaderProblem error
}

func (reader *recordReader) recordReaderUvarint() uint64 {
	if reader.recordReaderProblem != nil {
		return 0
	}
	value, size := binary.Uvarint(reader.recordReaderRest)
	if size <= 0 {
		reader.recordReaderProblem = errPayloadShort
		return 0
	}
	reader.recordReaderRest = reader.recordReaderRest[size:]
	return value
}

func (reader *recordReader) recordReaderBytes(size uint64) []byte {
	if reader.recordReaderProblem != nil {
		return nil
	}
	if size > uint64(len(reader.recordReaderRest)) {
		reader.recordReaderProblem = errPayloadShort
		return nil
	}
	read := reader.recordReaderRest[:size]
	reader.recordReaderRest = reader.recordReaderRest[size:]
	return read
}

// recordReaderEnd returns the problem of the read of the record named name,
// or an error when bytes are left after it.
func (reader *recordReader) recordReaderEnd(name string) error {
	if reader.recordReaderProblem != nil {
		return fmt.Errorf("%s: %w", name, reader.recordReaderProblem)
	}
	if len(reader.recordReaderRest) != 0 {
		return fmt.Errorf("%s: %d bytes after the end", name, len(reader.recordReaderRest))
	}
	return nil
}
