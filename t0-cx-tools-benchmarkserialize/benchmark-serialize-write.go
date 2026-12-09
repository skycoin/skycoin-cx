package main

import (
	"fmt"
	"github.com/skycoin/skycoin/src/cipher/encoder"
	"os"
	"time"
)

type Arrays struct {
	Ints   []int32
	Floats []float32
}

func main() {

	fileName := "serial"

	testArrays := Arrays{
		Ints:   []int32{1, 2, 3},
		Floats: []float32{1.0, 2.0, 3.0},
	}

	// serialization only
	start := time.Now()
	for c := 0; c < 100000; c++ {
		encoder.Serialize(testArrays)
	}
	elapsedNanoseconds := time.Since(start).Nanoseconds()
	fmt.Println("s\t", time.Duration(elapsedNanoseconds))

	// serialization + write
	start = time.Now()
	for c := 0; c < 100; c++ {
		mustWrite(fileName, encoder.Serialize(testArrays))
	}
	elapsedNanoseconds = time.Since(start).Nanoseconds()
	fmt.Println("s+w\t", time.Duration(elapsedNanoseconds))

	// write only
	byts := encoder.Serialize(testArrays)
	start = time.Now()
	for c := 0; c < 100; c++ {
		mustWrite(fileName, byts)
	}
	elapsedNanoseconds = time.Since(start).Nanoseconds()
	fmt.Println("w\t", time.Duration(elapsedNanoseconds))
}

func writeFile(fileName string, b []byte) error {
	return os.WriteFile(fileName, b, 0644)
}

// mustWrite exits on a failed write so it does not count in the timing.
func mustWrite(fileName string, b []byte) {
	if err := writeFile(fileName, b); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
