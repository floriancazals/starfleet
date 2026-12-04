package gate

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"errors"
	"strings"
	"testing"
	"time"
)

// THE RSA GOLDEN VECTOR (gt2, since 2026-12-04), copied byte for byte from gate's
// ticket/rsa_test.go. RSA-PSS is randomised, so gate cannot re-produce these
// strings; they were signed once, and both repositories must go on ACCEPTING
// them. Never re-sign to make a test pass: find out which side moved.
const (
	testRSAKid      = "rTEST"
	testRSAPub      = "MIIBojANBgkqhkiG9w0BAQEFAAOCAY8AMIIBigKCAYEAl61-wL2U2VdHu9jT_I8t2rUURDuRWTPYDjEYvaJoROcf0EOnIJf-afRvyd_ZDkV4EF3G26Vwj31vYOLJWq8l91umv54zrnPaAAmepQaNPVDy9VxNBeDQMi93x-smnz767litl7RvoPIZxdyVqC8z9sdee5f1arUJpy0mUrw9B9zrq7N_1f8BiK_Kr0CqK0CNSzGmBnOg87kgn0aIjwANx5ohojADebwqd9nO5KT3l309BT8lQq1G03KsVg5TBXoMmSNfTiVvyDiBtR2k8_Dg-U7wo9M2ZPiC_WOpCeBMdmdDQX7sauj677ZJYZwr4F5VrQt2mnW9Ep1EcLzT4PC6puWb9t4FJLpTdZH6GCHRf3LWV5OPTbqWJNqPfeymT2XJJgfaA9-DzzV0qQwHxQhLMdGhUHIxqRzUdwGTyH4OY2sqRbG4XLHMdH_3H1fnyQoxishZGUUdqomwBB1aV9GJdVIHczs2QfeaHhuF6emil-ElG9Pp7VAEkLhMKKj4hQkFAgMBAAE"
	goldenLoginRSA  = "gt2.eyJ2IjoxLCJraWQiOiJyVEVTVCIsImFjdCI6ImxvZ2luIiwiYXVkIjoidG9kbyIsInN1YiI6ImdfN2YzYTljMmUxMWQ0IiwiZW1sIjoiYW5uZUBleGFtcGxlLmZyIiwicm9sIjpbImNvYWNoIl0sInNpZCI6InNfOWMxZjRiN2UiLCJqdGkiOiJaR1YwWlhKdGFXNXBjM1JwWTJwMGFRIiwiaWF0IjoxNzg3MDAwMDAwLCJleHAiOjE3ODcwMDAwNjB9.QPR1KAX9Doki3MwpvxAO6DmxMkUMVHuDlFaDNORIEXUTlJxx6_IG3VQ7jGTxdY2E5N8UCwEKdg84BsGnQ0jo5QStfLm0Ft2zYPRbFXlOyOpJ8Mj2mY-qsDN0LVqFnB6DO62H2Ba78B2L4OHbJhSDV209qYOJfAA8wC8LsYzTnL_wrrSLPg34zsPZ8jJWa6Ig9vi8LMvHFFq5hLMG3jTIpx5DNvP_FQz7s9JSHxtAZaw97SyxGDKt7cBC7ur93AU0FKVk1nMugz8XvN46IMFdTeiXfRLOWRiruHaw_ZtIQw2EQq4Ac-BAZoDyZn8JGJrif5lqcxnBP-oXxA1BDXiBhvkBMxnq4PEgowIxKMAI0b58blyM2LDafw_DgnmuuE08I0g9__uL_odXbCUIluMtAadfmIXmzpw7rM1mUXiKRuRv9xlC7amO3pdLKXTwzD4wgiQQbPH0rQSjKyB-feJbKdtWnTc6Es-xoy3xIX7xYBzTpWuRAEHzfGc3SwJ1VLoT"
	goldenRevokeRSA = "gt2.eyJ2IjoxLCJraWQiOiJyVEVTVCIsImFjdCI6InJldm9rZSIsImF1ZCI6ImJyZWFrZmFzdCIsImtpbmQiOiJzdWIiLCJ2YWx1ZSI6ImdfN2YzYTljMmUxMWQ0IiwiaWQiOiJydl85ZDJjMWEiLCJqdGkiOiJaR1YwWlhKdGFXNXBjM1JwWTJwMGFRIiwiaWF0IjoxNzg3MDAwMDAwLCJleHAiOjE3ODcwMDAwNjB9.VVY5XRd_9MxB7yHWJIa2JC1H1Y0XNxbZHcjpUm2EKBPCby9FXe7q28QCm5LS-FvYyAWmNdyPgfXyiy6GeApEjnQ-LXRF92gx3NIrEwIqC1CFMfvCSuaXNuDLZyA3VljkgP-c-kaHleVe7nZOCM94qApYQGOUn_8dUrY5cEOTB-LHzruAx8vpohmHJErbl15s2ozeYZF0iLmdBjPTgxavmYwL1EQz-x2lfR3Fh-we5eVLpuB1_aHEHTEDy8CB2CdZZmnejuC_VyybEwW-jfiRozVwXmsPTYGv1_xiphG5KZ5JjodFlNtVwNk1l5CNTKCub42k1FBtbaO2f-22evm-o76LnCqSo_QSnJ0j_U2vvL52jXCGiGwDzDZoCAVQTaygZu3CotVQ_RW8HVwNhl7upRslSQRmVS1aE8yQlrt9xrOc6RgP8WDQWMZFLBRFE5Lp5aKwrPxM_WLPXdgTo4UwITtfZdivsU0J1oujKuQKql8hDCY32bTCn1LBYFU4GW7v"
)

func testRSAConfig(t *testing.T, aud string) *Config {
	t.Helper()
	cfg, err := ParseConfig(aud, "https://gate.example.fr", testRSAKid+":"+testRSAPub, 12)
	if err != nil {
		t.Fatalf("parsing the RSA test configuration: %v", err)
	}
	return cfg
}

func TestGoldenRSATicketVerifies(t *testing.T) {
	at := testNow().Add(30 * time.Second)
	tk, err := testRSAConfig(t, "todo").VerifyLogin(goldenLoginRSA, at)
	if err != nil {
		t.Fatalf("the RSA golden ticket no longer verifies: %v", err)
	}
	if tk.Sub != "g_7f3a9c2e11d4" || tk.Sid != "s_9c1f4b7e" || tk.Eml != "anne@example.fr" || tk.Kid != testRSAKid {
		t.Errorf("claims came back wrong: %+v", tk)
	}
	rev, err := testRSAConfig(t, "breakfast").VerifyRevoke(goldenRevokeRSA, at)
	if err != nil {
		t.Fatalf("the RSA golden revocation no longer verifies: %v", err)
	}
	if rev.Kind != KindSub || rev.Value != "g_7f3a9c2e11d4" || rev.ID != "rv_9d2c1a" {
		t.Errorf("claims came back wrong: %+v", rev)
	}
}

// TestRotationWindow is the state every app sits in between "the RSA key is
// added" and "the Ed25519 key is dropped": both kinds in one set, each ticket
// checked with its own key's algorithm.
func TestRotationWindow(t *testing.T) {
	cfg, err := ParseConfig("todo", "https://gate.example.fr", testKid+":"+testPubKey+" "+testRSAKid+":"+testRSAPub, 12)
	if err != nil {
		t.Fatalf("a set holding both kinds of key was refused: %v", err)
	}
	now := testNow()
	if _, err := cfg.VerifyLogin(goldenLogin, now); err != nil {
		t.Errorf("gt1 refused during the rotation: %v", err)
	}
	if _, err := cfg.VerifyLogin(goldenLoginRSA, now); err != nil {
		t.Errorf("gt2 refused during the rotation: %v", err)
	}
	for _, c := range []struct{ name, raw string }{
		{"gt1 body relabelled gt2", PrefixRSA + goldenLogin[3:]},
		{"gt2 body relabelled gt1", Prefix + goldenLoginRSA[3:]},
	} {
		if _, err := cfg.VerifyLogin(c.raw, now); !errors.Is(err, ErrAlgorithm) {
			t.Errorf("%s: got %v, want ErrAlgorithm", c.name, err)
		}
	}
	// Dropping the Ed25519 key is the last step, and from then on gt1 is refused.
	rsaOnly := testRSAConfig(t, "todo")
	if _, err := rsaOnly.VerifyLogin(goldenLogin, now); !errors.Is(err, ErrUnknownKey) {
		t.Errorf("gt1 after the Ed25519 key is dropped: got %v, want ErrUnknownKey", err)
	}
}

func TestRSARejects(t *testing.T) {
	cfg := testRSAConfig(t, "todo")
	now := testNow()
	tampered := []byte(goldenLoginRSA)
	if tampered[len(tampered)-10] == 'A' {
		tampered[len(tampered)-10] = 'B'
	} else {
		tampered[len(tampered)-10] = 'A'
	}
	if _, err := cfg.VerifyLogin(string(tampered), now); !errors.Is(err, ErrSignature) {
		t.Errorf("a tampered RSA signature: got %v, want ErrSignature", err)
	}
	short := goldenLoginRSA[:strings.LastIndex(goldenLoginRSA, ".")+1] + "AAAA"
	if _, err := cfg.VerifyLogin(short, now); !errors.Is(err, ErrMalformed) {
		t.Errorf("a short RSA signature: got %v, want ErrMalformed", err)
	}
	if _, err := testRSAConfig(t, "breakfast").VerifyLogin(goldenLoginRSA, now); !errors.Is(err, ErrAudience) {
		t.Errorf("another app accepted an RSA ticket for todo: %v", err)
	}
	if _, err := cfg.VerifyLogin(goldenLoginRSA, now.Add(61*time.Second)); !errors.Is(err, ErrExpired) {
		t.Errorf("an expired RSA ticket: got %v, want ErrExpired", err)
	}
	// The same kid bound to an Ed25519 key refuses the gt2 ticket outright.
	swapped := &Config{AppID: "todo", URL: "https://gate.example.fr", Keys: map[string]crypto.PublicKey{testRSAKid: testConfig(t).Keys[testKid]}}
	if _, err := swapped.VerifyLogin(goldenLoginRSA, now); !errors.Is(err, ErrAlgorithm) {
		t.Errorf("gt2 under an Ed25519 key: got %v, want ErrAlgorithm", err)
	}
}

func TestShortRSAKeyRefused(t *testing.T) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&k.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParsePublicKeys("rSHORT:" + enc.EncodeToString(der)); err == nil {
		t.Error("a 2048-bit RSA key was accepted in GATE_PUBLIC_KEYS")
	}
}
