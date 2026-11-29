//go:build !nocipher

package cipher

import (
	"bytes"
	"crypto/mlkem"
	"crypto/mlkem/mlkemtest"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/skycoin/skycoin/src/cipher"
)

// testBytesOfLength returns length bytes of the sequence 0, 1, ..., 250, as
// bytesOfLength of tests/test-cipher-noise-primitives.cx.
func testBytesOfLength(length int) []byte {
	out := make([]byte, length)
	for i := range out {
		out[i] = byte(i % 251)
	}
	return out
}

// testBytesOfHex decodes text, failing t when it is not hex.
func testBytesOfHex(t *testing.T, text string) []byte {
	t.Helper()
	out, err := hex.DecodeString(text)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// The ChaCha20-Poly1305 seal of RFC 8439 section 2.8.2, its tag, and a
// changed ciphertext that does not open.
func TestCipherChaCha20Poly1305Rfc8439(t *testing.T) {
	key := testBytesOfHex(t, "808182838485868788898a8b8c8d8e8f909192939495969798999a9b9c9d9e9f")
	nonce := testBytesOfHex(t, "070000004041424344454647")
	associatedBytes := testBytesOfHex(t, "50515253c0c1c2c3c4c5c6c7")
	plaintext := []byte("Ladies and Gentlemen of the class of '99: If I could offer you only one tip for the future, sunscreen would be it.")
	sealed, ok := ChaCha20Poly1305Seal(key, nonce, associatedBytes, plaintext)
	if !ok {
		t.Fatal("does not seal")
	}
	if got := hex.EncodeToString(sealed[:16]); got != "d31a8d34648e60db7b86afbc53ef7ec2" {
		t.Errorf("ciphertext starts %s", got)
	}
	if got := hex.EncodeToString(sealed[len(sealed)-16:]); got != "1ae10b594f09e26a7e902ecbd0600691" {
		t.Errorf("tag %s", got)
	}
	opened, ok := ChaCha20Poly1305Open(key, nonce, associatedBytes, sealed)
	if !ok || !bytes.Equal(opened, plaintext) {
		t.Error("does not open")
	}
	sealed[3] ^= 1
	if _, ok := ChaCha20Poly1305Open(key, nonce, associatedBytes, sealed); ok {
		t.Error("a changed ciphertext opens")
	}
	if _, ok := ChaCha20Poly1305Seal(key[:31], nonce, nil, nil); ok {
		t.Error("a short key seals")
	}
}

// HMAC-SHA256 of RFC 4231 test case 2.
func TestCipherHmacSha256Rfc4231(t *testing.T) {
	mac := HmacSha256OfBytes([]byte("Jefe"), []byte("what do ya want for nothing?"))
	if got := hex.EncodeToString(mac[:]); got != "5bdcc146bf60754e6a042426089575c75a003f089d2739839dec58b964ec3843" {
		t.Errorf("mac %s", got)
	}
}

// The secp256k1 and ML-KEM-768 lines of test-cipher-noise-primitives.cx,
// computed straight from Skycoin and crypto/mlkem.
func TestCipherNoisePrimitivesProgram(t *testing.T) {
	secKeyA := cipher.SecKey(sha256.Sum256([]byte("skycoin-cx#643 a")))
	secKeyB := cipher.SecKey(sha256.Sum256([]byte("skycoin-cx#643 b")))
	pubKeyA := cipher.MustPubKeyFromSecKey(secKeyA)
	pubKeyB := cipher.MustPubKeyFromSecKey(secKeyB)
	if got := pubKeyA.Hex(); got != "02ca3c69e9570861b85d5f295bbfd5d11a187bcccefe92fa738f2bb281a8ac55b0" {
		t.Errorf("pubkey a %s", got)
	}
	secret, err := cipher.ECDH(pubKeyB, secKeyA)
	if err != nil {
		t.Fatal(err)
	}
	if got := hex.EncodeToString(secret); got != "ec54b968f84973c7afa39c56311b0fd105151b054737c45acb3b0234522e4cf9" {
		t.Errorf("ecdh %s", got)
	}
	viewSecret, ok := EcdhSharedSecret(pubKeyB[:], secKeyA[:])
	if !ok || !bytes.Equal(viewSecret, secret) {
		t.Error("EcdhSharedSecret is not cipher.ECDH")
	}

	dk, err := mlkem.NewDecapsulationKey768(testBytesOfLength(64))
	if err != nil {
		t.Fatal(err)
	}
	ekDigest := sha256.Sum256(dk.EncapsulationKey().Bytes())
	if got := hex.EncodeToString(ekDigest[:]); got != "0b7934c83125c788995e2ba6bd761e33046b3e40571be53e023309a29f398cc9" {
		t.Errorf("mlkem key %s", got)
	}
	sharedKey, ciphertext, err := mlkemtest.Encapsulate768(dk.EncapsulationKey(), testBytesOfLength(32))
	if err != nil {
		t.Fatal(err)
	}
	ciphertextDigest := sha256.Sum256(ciphertext)
	if got := hex.EncodeToString(ciphertextDigest[:]); got != "39826fe40dc54a3fef68b7c228ed8fb22931012b6fa3bd3e7f204d54db0ac1e1" {
		t.Errorf("mlkem ciphertext %s", got)
	}
	if got := hex.EncodeToString(sharedKey); got != "42f558b0bc5d700a911b0fc67f62376f7aee4667f1969e03f18bdfdf3c59fbdc" {
		t.Errorf("mlkem shared key %s", got)
	}
	decapsulated, ok := MlKem768Decapsulate(testBytesOfLength(64), ciphertext)
	if !ok || !bytes.Equal(decapsulated, sharedKey) {
		t.Error("MlKem768Decapsulate does not give the shared key")
	}
	if _, _, ok := MlKem768Encapsulate(dk.EncapsulationKey().Bytes()[:100], nil); ok {
		t.Error("a short encapsulation key encapsulates")
	}
}
