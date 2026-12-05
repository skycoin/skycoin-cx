package hostrecord

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"
)

// TestRecordDeterminismEvidence exports a newly encoded unsigned record,
// never a copy of the golden fixture. No host provider or T55c is involved.
func TestRecordDeterminismEvidence(test *testing.T) {
	directory := os.Getenv("CX_DETERMINISM_DIRECTORY")
	if directory == "" {
		test.Skip("run make determinism-evidence to export measurements")
	}
	content, head := recordFixtureWrite(test, cipher.SecKey{})
	want, err := os.ReadFile(filepath.Join("testdata", "record-v1.cxrecord"))
	if err != nil {
		test.Fatal(err)
	}
	if !bytes.Equal(content, want) || fmt.Sprintf("%x", head) != recordGoldenHead {
		test.Fatal("regenerated record differs from its golden bytes or head")
	}
	record, problem := RecordRead(content)
	if problem != nil || RecordHead(record) != head {
		test.Fatalf("record does not read back: %v", problem)
	}
	line := fmt.Sprintf("%d\t%d\t%x\t%x\n", RecordFormatVersion, len(record.RecordEntries), sha256.Sum256(content), head)
	if err := os.WriteFile(filepath.Join(directory, "record.tsv"), []byte(line), 0o644); err != nil {
		test.Fatal(err)
	}
}
