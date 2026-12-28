package cx

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-valuetypes"
	"github.com/skycoin/skycoin-cx/t4-cx-compiler-astbuild"
	"github.com/skycoin/skycoin-cx/t4-cx-runtime-interpreter"
	"github.com/skycoin/skycoin-cx/t6-cx-command-programrun"
)

// heapStartsAtNoDataSource has no literal, so it has no data segment. Its
// appends wrote over the locals of main when the heap started at 0.
const heapStartsAtNoDataSource = `package main

func main()() {
	var a i64
	var b i64
	var c i64
	var d i64
	var s []i64
	s = append(s, a)
	s = append(s, b)
	s = append(s, c)
	s = append(s, d)
	i64.print(a)
	i64.print(b)
	i64.print(c)
	i64.print(d)
	i32.print(len(s))
}
`

const heapStartsAtNoDataOutput = "0\n0\n0\n0\n4\n"

// A program with no data segment kept its heap at 0, inside the stack,
// because only PrimaryWrite set Heap.StartsAt (D213).
func TestFunctionalHeapStartsAtDataEndWithoutData(t *testing.T) {
	prgrm := serializeCompile(t, "nodata.cx", heapStartsAtNoDataSource)
	if prgrm.Data.SizeBytes != 0 {
		t.Fatalf("the program has %d bytes of data, want none", prgrm.Data.SizeBytes)
	}
	if want := prgrm.Data.StartsAt + prgrm.Data.SizeBytes; prgrm.Heap.StartsAt != want {
		t.Fatalf("Heap.StartsAt = %d, want the data end %d", prgrm.Heap.StartsAt, want)
	}
	out := lowerCompareCaptureStdout(t, func() {
		if err := interpreter.RunCompiled(prgrm, 0, nil); err != nil {
			t.Fatal(err)
		}
	})
	if string(out) != heapStartsAtNoDataOutput {
		t.Errorf("the old loop printed %q, want %q", out, heapStartsAtNoDataOutput)
	}

	prgrm = serializeCompile(t, "nodata.cx", heapStartsAtNoDataSource)
	image, _, outside := programrun.ExecutorLower(astbuild.AST)
	if outside != "" {
		t.Fatalf("the program stays on the old loop: %s", outside)
	}
	var code int32
	out = lowerCompareCaptureStdout(t, func() { code = programrun.ExecutorVmRun(prgrm, &image, nil) })
	if code != valuetypes.CXSuccess || string(out) != heapStartsAtNoDataOutput {
		t.Errorf("vm exited %d and printed %q, want %q", code, out, heapStartsAtNoDataOutput)
	}
}
