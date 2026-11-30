package fiberchain

import (
	"bytes"
	"crypto/sha256"
	"reflect"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"
	"github.com/skycoin/skycoin/src/coin"

	chain "github.com/skycoin/skycoin-cx/t5-cx-runtime-chain"
)

// TestPayloadRoundTrip writes CX data of several sizes into outputs after a
// change output and reads it back.
func TestPayloadRoundTrip(t *testing.T) {
	for _, size := range []int{0, 1, 12, 13, 31, 32, 200, PayloadSizeMax} {
		payload := bytes.Repeat([]byte{0xa5}, size)
		data, err := PayloadOutputsMake(PayloadKindCall, payload)
		if err != nil {
			t.Fatalf("size %d: %v", size, err)
		}
		txn := coin.Transaction{Out: append([]coin.TransactionOutput{{Address: cipher.Address{Key: cipher.Ripemd160{1}}, Coins: 5e6}}, data...)}
		kind, read, found := PayloadRead(&txn)
		if !found || kind != PayloadKindCall || !bytes.Equal(read, payload) {
			t.Fatalf("size %d: read %v %d bytes of kind %d", size, found, len(read), kind)
		}
	}
	if _, err := PayloadOutputsMake(PayloadKindCall, make([]byte, PayloadSizeMax+1)); err == nil {
		t.Fatal("CX data above PayloadSizeMax was written")
	}
}

// TestPayloadReadRefused reads no CX data from a transaction without it, or
// with a data output missing, out of order or worth another amount.
func TestPayloadReadRefused(t *testing.T) {
	data, err := PayloadOutputsMake(PayloadKindCall, []byte("bc.addCounter 10 and a longer tail"))
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 3 {
		t.Fatalf("want at least 3 data outputs, got %d", len(data))
	}
	cases := map[string][]coin.TransactionOutput{
		"none":    {{Coins: 1e6}},
		"missing": data[:len(data)-1],
		"order":   {data[0], data[2], data[1]},
		"coins":   append(append([]coin.TransactionOutput{}, data[:1]...), coin.TransactionOutput{Address: data[1].Address, Coins: 2 * PayloadOutputCoins}),
	}
	if len(data) == 3 {
		cases["missing"] = data[:2]
	}
	for name, outputs := range cases {
		txn := coin.Transaction{Out: outputs}
		if _, _, found := PayloadRead(&txn); found {
			t.Errorf("%s: CX data was read", name)
		}
	}
}

// TestRecordRoundTrip writes a genesis entry and a receipt and reads them
// back, and refuses them cut short or with bytes after the end.
func TestRecordRoundTrip(t *testing.T) {
	genesis := Genesis{GenesisSpecText: []byte("[chain] key value\nstep_limit 5\n"), GenesisProgramHash: sha256.Sum256([]byte("p")), GenesisCompiledHash: sha256.Sum256([]byte("c")), GenesisStateHash: sha256.Sum256([]byte("s")), GenesisStepCount: 1239}
	encoded := GenesisEncode(genesis)
	if read, err := GenesisDecode(encoded); err != nil || !reflect.DeepEqual(read, genesis) {
		t.Fatalf("genesis read back as %+v, %v", read, err)
	}
	receipt := Receipt{ReceiptPreviousHash: sha256.Sum256([]byte("a")), ReceiptStateHash: sha256.Sum256([]byte("b")), ReceiptResults: []CallResult{{CallResultStepCount: 40928}, {CallResultStepCount: 7, CallResultRefusalCode: chain.RefusalCodeRun}}}
	encodedReceipt := ReceiptEncode(receipt)
	if read, err := ReceiptDecode(encodedReceipt); err != nil || !reflect.DeepEqual(read, receipt) {
		t.Fatalf("receipt read back as %+v, %v", read, err)
	}
	if _, err := GenesisDecode(encoded[:len(encoded)-1]); err == nil {
		t.Error("a genesis entry cut short was read")
	}
	if _, err := ReceiptDecode(append(encodedReceipt, 0)); err == nil {
		t.Error("a receipt with a byte after the end was read")
	}
}

// TestTransactionCallMakeVerifies makes a call and a split that Skycoin
// accepts as well formed, and that burn the least coin hours burn factor
// 10 allows.
func TestTransactionCallMakeVerifies(t *testing.T) {
	_, key := cipher.GenerateKeyPair()
	input := sha256.Sum256([]byte("input"))
	call, err := TransactionCallMake(input, 10e6, 1000, key, `bc.add 5 "in"`, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := call.Verify(); err != nil {
		t.Fatalf("the call does not verify: %v", err)
	}
	if kind, payload, found := PayloadRead(&call); !found || kind != PayloadKindCall || string(payload) != `bc.add 5 "in"` {
		t.Fatalf("the call holds %v %d %q", found, kind, payload)
	}
	hours, err := call.OutputHours()
	if err != nil || hours != 900 {
		t.Fatalf("the call keeps %d coin hours of 1000, want 900: %v", hours, err)
	}
	split, err := TransactionSplitMake(input, 10e6, 1000, key, 4, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := split.Verify(); err != nil || len(split.Out) != 5 {
		t.Fatalf("the split has %d outputs: %v", len(split.Out), err)
	}
}
