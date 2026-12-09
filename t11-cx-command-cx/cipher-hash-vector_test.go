package cx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cipherHashVector is a BLAKE3 hash mode vector: the input is
// vectorInputLength bytes of the repeating sequence 0, 1, ..., 250.
type cipherHashVector struct {
	vectorInputLength int
	vectorDigest      string
}

// cipherHashVectors are the hash mode vectors of BLAKE3, the first 32 bytes
// of each output, https://github.com/BLAKE3-team/BLAKE3/blob/master/test_vectors/test_vectors.json
var cipherHashVectors = []cipherHashVector{
	{0, "af1349b9f5f9a1a6a0404dea36dcc9499bcb25c9adc112b7cc9a93cae41f3262"},
	{1, "2d3adedff11b61f14c886e35afa036736dcd87a74d27b5c1510225d0f592e213"},
	{2, "7b7015bb92cf0b318037702a6cdd81dee41224f734684c2c122cd6359cb1ee63"},
	{3, "e1be4d7a8ab5560aa4199eea339849ba8e293d55ca0a81006726d184519e647f"},
	{4, "f30f5ab28fe047904037f77b6da4fea1e27241c5d132638d8bedce9d40494f32"},
	{5, "b40b44dfd97e7a84a996a91af8b85188c66c126940ba7aad2e7ae6b385402aa2"},
	{6, "06c4e8ffb6872fad96f9aaca5eee1553eb62aed0ad7198cef42e87f6a616c844"},
	{7, "3f8770f387faad08faa9d8414e9f449ac68e6ff0417f673f602a646a891419fe"},
	{8, "2351207d04fc16ade43ccab08600939c7c1fa70a5c0aaca76063d04c3228eaeb"},
	{63, "e9bc37a594daad83be9470df7f7b3798297c3d834ce80ba85d6e207627b7db7b"},
	{64, "4eed7141ea4a5cd4b788606bd23f46e212af9cacebacdc7d1f4c6dc7f2511b98"},
	{65, "de1e5fa0be70df6d2be8fffd0e99ceaa8eb6e8c93a63f2d8d1c30ecb6b263dee"},
	{127, "d81293fda863f008c09e92fc382a81f5a0b4a1251cba1634016a0f86a6bd640d"},
	{128, "f17e570564b26578c33bb7f44643f539624b05df1a76c81f30acd548c44b45ef"},
	{129, "683aaae9f3c5ba37eaaf072aed0f9e30bac0865137bae68b1fde4ca2aebdcb12"},
	{1023, "10108970eeda3eb932baac1428c7a2163b0e924c9a9e25b35bba72b28f70bd11"},
	{1024, "42214739f095a406f3fc83deb889744ac00df831c10daa55189b5d121c855af7"},
	{1025, "d00278ae47eb27b34faecf67b4fe263f82d5412916c1ffd97c8cb7fb814b8444"},
	{2048, "e776b6028c7cd22a4d0ba182a8bf62205d2ef576467e838ed6f2529b85fba24a"},
	{2049, "5f4d72f40d7a5f82b15ca2b2e44b1de3c2ef86c426c95c1af0b6879522563030"},
	{3072, "b98cb0ff3623be03326b373de6b9095218513e64f1ee2edd2525c7ad1e5cffd2"},
	{3073, "7124b49501012f81cc7f11ca069ec9226cecb8a2c850cfe644e327d22d3e1cd3"},
	{4096, "015094013f57a5277b59d8475c0501042c0b642e531b0a1c8f58d2163229e969"},
	{4097, "9b4052b38f1c5fc8b1f9ff7ac7b27cd242487b3d890d15c96a1c25b8aa0fb995"},
	{5120, "9cadc15fed8b5d854562b26a9536d9707cadeda9b143978f319ab34230535833"},
	{5121, "628bd2cb2004694adaab7bbd778a25df25c47b9d4155a55f8fbd79f2fe154cff"},
	{6144, "3e2e5b74e048f3add6d21faab3f83aa44d3b2278afb83b80b3c35164ebeca205"},
	{6145, "f1323a8631446cc50536a9f705ee5cb619424d46887f3c376c695b70e0f0507f"},
	{7168, "61da957ec2499a95d6b8023e2b0e604ec7f6b50e80a9678b89d2628e99ada77a"},
	{7169, "a003fc7a51754a9b3c7fae0367ab3d782dccf28855a03d435f8cfe74605e7817"},
	{8192, "aae792484c8efe4f19e2ca7d371d8c467ffb10748d8a5a1ae579948f718a2a63"},
	{8193, "bab6c09cb8ce8cf459261398d2e7aef35700bf488116ceb94a36d0f5f1b7bc3b"},
	{16384, "f875d6646de28985646f34ee13be9a576fd515f76b5b0a26bb324735041ddde4"},
	{31744, "62b6960e1a44bcc1eb1a611a8d6235b6b4b78f32e7abc4fb4c6cdcce94895c47"},
	{102400, "bc3e3d41a1146b069abffad3c0d44860cf664390afce4d9661f7902e7943e085"},
}

// cipherHashPieceSizes are the sizes of the pieces the program writes to a
// hash state, for the vectors up to cipherHashPiecesLengthLimit bytes.
var cipherHashPieceSizes = []int{1, 63, 64, 97, 1024}

const cipherHashPiecesLengthLimit = 8193

const cipherHashProgramFunctions = `package main

import "sys/cipher"
import "sys/string"

func hexDigit(value ui8) (digit ui8) {
	if value < 10UB {
		digit = value + 48UB
	} else {
		digit = value + 87UB
	}
}

func hexOfBytes(input []ui8) (text str) {
	var out []ui8
	for i := 0; i < len(input); i++ {
		out = append(out, hexDigit(input[i]/16UB))
		out = append(out, hexDigit(input[i]%16UB))
	}
	text = string.StringOfBytes(out)
}

func vectorInput(length i32) (input []ui8) {
	for i := 0; i < length; i++ {
		input = append(input, i32.ui8(i%251))
	}
}

func hashPrint(length i32) {
	string.PrintLine(hexOfBytes(cipher.HashOfBytes(vectorInput(length))))
}

func piecesHashPrint(length i32, piece i32) {
	var input []ui8 = vectorInput(length)
	var state i32 = cipher.HashStateNew()
	for offset := 0; offset < length; offset = offset + piece {
		var part []ui8
		for i := offset; i < offset+piece; i++ {
			if i < length {
				part = append(part, input[i])
			}
		}
		cipher.HashStateWrite(state, part)
	}
	string.PrintLine(hexOfBytes(cipher.HashStateSum(state)))
	cipher.HashStateRelease(state)
}

func sumThenWritePrint() {
	var input []ui8 = vectorInput(1025)
	var head []ui8
	for i := 0; i < 1024; i++ {
		head = append(head, input[i])
	}
	var state i32 = cipher.HashStateNew()
	cipher.HashStateWrite(state, head)
	string.PrintLine(hexOfBytes(cipher.HashStateSum(state)))
	cipher.HashStateWrite(state, []ui8{input[1024]})
	string.PrintLine(hexOfBytes(cipher.HashStateSum(state)))
	cipher.HashStateRelease(state)
	var reused i32 = cipher.HashStateNew()
	string.PrintLine(hexOfBytes(cipher.HashStateSum(reused)))
	cipher.HashStateRelease(reused)
}
`

// programRunExecutable is the cx a test program runs with, the cx that
// CX_EXECUTION_RECORDS_CX names, such as a TinyGo build, or the test binary.
func programRunExecutable() (string, []string) {
	if executable := os.Getenv(executionRecordsCxEnv); executable != "" {
		return executable, nil
	}
	return os.Args[0], []string{"CX_TEST_RUN_MAIN=1"}
}

// TestFunctionalCipherHashMatchesBlake3Vectors hashes the BLAKE3 vectors with
// cipher.HashOfBytes, and with a hash state written in pieces of several
// sizes, across the block, chunk and tree boundaries. It also checks that a
// sum leaves the state as it was and that a reused state starts empty. Run
// it with CX_EXECUTION_RECORDS_CX set to check the portable hash of TinyGo.
func TestFunctionalCipherHashMatchesBlake3Vectors(t *testing.T) {
	var source strings.Builder
	source.WriteString(cipherHashProgramFunctions)
	source.WriteString("\nfunc main() {\n")
	var want []string
	for _, vector := range cipherHashVectors {
		fmt.Fprintf(&source, "\thashPrint(%d)\n", vector.vectorInputLength)
		want = append(want, vector.vectorDigest)
	}
	for _, vector := range cipherHashVectors {
		if vector.vectorInputLength == 0 || vector.vectorInputLength > cipherHashPiecesLengthLimit {
			continue
		}
		for _, piece := range cipherHashPieceSizes {
			fmt.Fprintf(&source, "\tpiecesHashPrint(%d, %d)\n", vector.vectorInputLength, piece)
			want = append(want, vector.vectorDigest)
		}
	}
	source.WriteString("\tsumThenWritePrint()\n}\n")
	want = append(want, cipherHashVectors[16].vectorDigest, cipherHashVectors[17].vectorDigest, cipherHashVectors[0].vectorDigest)

	directory := t.TempDir()
	path := filepath.Join(directory, "hash.cx")
	if err := os.WriteFile(path, []byte(source.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	executable, environment := programRunExecutable()
	run := executionRecordProcess(t, executable, environment, directory, "", "--enable=cipher", path)
	if run.exitCode != 0 {
		t.Fatalf("cx exit code %d\n%s", run.exitCode, run.stderr)
	}
	lines := strings.Split(strings.TrimSuffix(string(run.stdout), "\n"), "\n")
	if len(lines) != len(want) {
		t.Fatalf("cx printed %d lines, want %d\n%s", len(lines), len(want), run.stdout)
	}
	for index := range want {
		if lines[index] != want[index] {
			t.Errorf("line %d: %s, want %s", index+1, lines[index], want[index])
		}
	}
}
