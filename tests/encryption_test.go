package tests

import (
	"testing"

	commoncrypto "github.com/thetroott/troott-common-go/crypto"
)

func TestCBCCompatibilityRoundTrip(t *testing.T) {
	encrypted := commoncrypto.EncryptAESGCM("gamrtag", "secret")
	if encrypted.Error {
		t.Fatalf("encryption failed: %#v", encrypted)
	}
	decrypted := commoncrypto.DecryptAESGCM(encrypted.Data.(string), encrypted.Vector, "secret")
	if decrypted.Error || decrypted.Data != "gamrtag" {
		t.Fatalf("decryption failed: %#v", decrypted)
	}
}

func TestAuthenticatedGCMRoundTrip(t *testing.T) {
	encrypted := commoncrypto.EncryptAESGCM2(map[string]any{"name": "Gamr"}, "secret")
	if encrypted.Error {
		t.Fatalf("encryption failed: %#v", encrypted)
	}
	decrypted := commoncrypto.DecryptAESGCM2(commoncrypto.DecryptGCM2DTO{
		Encrypted: encrypted.Data.(string), Salt: encrypted.Salt, Vector: encrypted.Vector,
		AuthTag: encrypted.AuthTag, Password: "secret",
	})
	if decrypted.Error || decrypted.Data != `{"name":"Gamr"}` {
		t.Fatalf("decryption failed: %#v", decrypted)
	}
}
