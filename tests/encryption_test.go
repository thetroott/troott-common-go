package tests

import (
	"testing"

	commoncrypto "github.com/thetroott/troott-common-go/crypto"
)

func TestCBCCompatibilityRoundTrip(t *testing.T) {
	encrypted := commoncrypto.EncryptAESGCM("troott", "secret")
	if encrypted.Error {
		t.Fatalf("encryption failed: %#v", encrypted)
	}
	decrypted := commoncrypto.DecryptAESGCM(encrypted.Data.(string), encrypted.Vector, "secret")
	if decrypted.Error || decrypted.Data != "troott" {
		t.Fatalf("decryption failed: %#v", decrypted)
	}
}

func TestAuthenticatedGCMRoundTrip(t *testing.T) {
	encrypted := commoncrypto.EncryptAESGCM2(map[string]any{"name": "Troott"}, "secret")
	if encrypted.Error {
		t.Fatalf("encryption failed: %#v", encrypted)
	}
	decrypted := commoncrypto.DecryptAESGCM2(commoncrypto.DecryptGCM2DTO{
		Encrypted: encrypted.Data.(string), Salt: encrypted.Salt, Vector: encrypted.Vector,
		AuthTag: encrypted.AuthTag, Password: "secret",
	})
	if decrypted.Error || decrypted.Data != `{"name":"Troott"}` {
		t.Fatalf("decryption failed: %#v", decrypted)
	}
}
