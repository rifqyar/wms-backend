package security

import (
	"strings"
	"testing"
)

func TestEncryptSecretRoundTripAndDoesNotStorePlaintext(t *testing.T) {
	t.Setenv("ERP_CREDENTIAL_KEY", "0123456789abcdef0123456789abcdef")
	encrypted, err := EncryptSecret("super-secret-password")
	if err != nil {
		t.Fatalf("EncryptSecret returned error: %v", err)
	}
	if !IsEncryptedSecret(encrypted) {
		t.Fatalf("expected encrypted prefix, got %q", encrypted)
	}
	if strings.Contains(encrypted, "super-secret-password") {
		t.Fatalf("encrypted secret leaked plaintext: %q", encrypted)
	}
	plain, err := DecryptSecret(encrypted)
	if err != nil {
		t.Fatalf("DecryptSecret returned error: %v", err)
	}
	if plain != "super-secret-password" {
		t.Fatalf("unexpected decrypted value %q", plain)
	}
}

func TestMaskSensitiveJSONMasksNestedSecrets(t *testing.T) {
	raw := []byte(`{"username":"manager","password":"secret","nested":{"api_key":"k","items":[{"Authorization":"Bearer token","doc_no":"PO-1"}]}}`)
	masked := string(MaskSensitiveJSON(raw))
	for _, leaked := range []string{"secret", "Bearer token", `"k"`} {
		if strings.Contains(masked, leaked) {
			t.Fatalf("masked payload leaked %q in %s", leaked, masked)
		}
	}
	if !strings.Contains(masked, MaskValue) || !strings.Contains(masked, "PO-1") {
		t.Fatalf("masked payload lost expected shape: %s", masked)
	}
}
