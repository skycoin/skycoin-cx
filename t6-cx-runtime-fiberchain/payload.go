// Package fiberchain runs a CX chain on a Skycoin fiber chain, see
// docs/ChainOnSkycoin.md. The fiber chain orders, signs and charges for the
// calls, and every node checks each block by running its calls again.
package fiberchain

import (
	"encoding/binary"
	"errors"
	"fmt"

	"github.com/skycoin/skycoin/src/cipher"
	"github.com/skycoin/skycoin/src/coin"
)

// PayloadKind says what the CX data of a transaction is.
type PayloadKind uint8

// The kinds of CX data. The genesis entry and the receipts are written by
// the publisher, the calls by anyone.
const (
	PayloadKindGenesis PayloadKind = 1
	PayloadKindCall    PayloadKind = 2
	PayloadKindReceipt PayloadKind = 3
)

// PayloadOutputCoins is what each data output sends, in droplets: 0.001 coin,
// the least amount at 3 decimals.
const PayloadOutputCoins = 1000

// payloadMagic starts the data of every transaction with CX data.
const payloadMagic = "cxfc"

// payloadChunkSize is the data in one output: the 20 bytes of its address
// less the index of the output.
const payloadChunkSize = 19

// payloadChunksMax is the most data outputs, as the index is one byte.
const payloadChunksMax = 256

// payloadHeaderSize is the magic, the kind and the 2 byte length.
const payloadHeaderSize = len(payloadMagic) + 1 + 2

// PayloadSizeMax is the most CX data one transaction holds.
const PayloadSizeMax = payloadChunksMax*payloadChunkSize - payloadHeaderSize

// PayloadOutputsMake returns the data outputs that hold payload of kind.
func PayloadOutputsMake(kind PayloadKind, payload []byte) ([]coin.TransactionOutput, error) {
	if len(payload) > PayloadSizeMax {
		return nil, fmt.Errorf("the CX data is %d bytes, at most %d fit in a transaction", len(payload), PayloadSizeMax)
	}
	stream := append([]byte(payloadMagic), byte(kind))
	stream = binary.BigEndian.AppendUint16(stream, uint16(len(payload))) //nolint:gosec // PayloadSizeMax is below 65536
	stream = append(stream, payload...)
	var outputs []coin.TransactionOutput
	for index := 0; index*payloadChunkSize < len(stream); index++ {
		var key cipher.Ripemd160
		key[0] = byte(index)
		copy(key[1:], stream[index*payloadChunkSize:])
		outputs = append(outputs, coin.TransactionOutput{Address: cipher.Address{Key: key}, Coins: PayloadOutputCoins})
	}
	return outputs, nil
}

// PayloadRead returns the CX data of txn and its kind, false when txn holds
// none. The data outputs are the last outputs of txn, from the one with
// index 0 that starts with the magic.
func PayloadRead(txn *coin.Transaction) (PayloadKind, []byte, bool) {
	start := -1
	for index, output := range txn.Out {
		if payloadOutputChunk(output, 0) && string(output.Address.Key[1:1+len(payloadMagic)]) == payloadMagic {
			start = index
			break
		}
	}
	if start < 0 || len(txn.Out)-start > payloadChunksMax {
		return 0, nil, false
	}
	var stream []byte
	for index, output := range txn.Out[start:] {
		if !payloadOutputChunk(output, index) {
			return 0, nil, false
		}
		stream = append(stream, output.Address.Key[1:]...)
	}
	size := int(binary.BigEndian.Uint16(stream[len(payloadMagic)+1:]))
	if payloadHeaderSize+size > len(stream) || len(stream)-(payloadHeaderSize+size) >= payloadChunkSize {
		return 0, nil, false
	}
	return PayloadKind(stream[len(payloadMagic)]), stream[payloadHeaderSize : payloadHeaderSize+size], true
}

// payloadOutputChunk returns true when output is a data output with index.
func payloadOutputChunk(output coin.TransactionOutput, index int) bool {
	return output.Address.Version == 0 && int(output.Address.Key[0]) == index && output.Coins == PayloadOutputCoins && output.Hours == 0
}

// errPayloadShort is the error of CX data that ends early.
var errPayloadShort = errors.New("the CX data ends early")
