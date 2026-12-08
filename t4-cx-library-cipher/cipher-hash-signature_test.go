//go:build !nocipher

package cipher

import (
	"testing"

	"github.com/skycoin/skycoin-cx/t0-cx-core-digest"
	"github.com/skycoin/skycoin/src/cipher"
)

func BenchmarkCipherSignatureVerify(b *testing.B) {
	pubKey, secKey := cipher.GenerateKeyPair()
	digest := cipher.SHA256(digest.CxHashOfBytes([]byte("abc")))
	signature := cipher.MustSignHash(digest, secKey)
	b.ReportAllocs()
	for b.Loop() {
		SignatureVerify(digest[:], signature[:], pubKey[:])
	}
}
