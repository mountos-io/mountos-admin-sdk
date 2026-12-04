package sdk

import (
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

const (
	vectorKey       = "mldsa44:AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8="
	vectorMessage   = "mountos-sdk-mldsa44-vector"
	vectorPubSHA256 = "9f107644c1084526af3bc8098680b05499a2325a644e388fb4f970e058d19d46"
	vectorKFP       = "9f107644c1084526af3bc8098680b054"
	vectorSigSHA256 = "3b5e95ec5104de6e7b6e64d950aad5ad6a53f134ad22e9eb456f4b422ea621ca"
)

func TestMLDSA44Vector(t *testing.T) {
	tc, err := newTokenCache(vectorKey)
	if err != nil {
		t.Fatalf("newTokenCache: %v", err)
	}
	if tc.kfp != vectorKFP {
		t.Fatalf("kfp = %s, want %s", tc.kfp, vectorKFP)
	}
	seed, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(vectorKey, mldsa44Prefix))
	sk, err := mldsa.NewPrivateKey(mldsa.MLDSA44(), seed)
	if err != nil {
		t.Fatal(err)
	}
	pub := sk.PublicKey().Bytes()
	if len(pub) != 1312 {
		t.Fatalf("public key length = %d, want 1312", len(pub))
	}
	if got := sha256.Sum256(pub); hex.EncodeToString(got[:]) != vectorPubSHA256 {
		t.Fatalf("sha256(public key) = %x", got)
	}
	sig, err := tc.sign([]byte(vectorMessage))
	if err != nil {
		t.Fatal(err)
	}
	if len(sig) != 2420 {
		t.Fatalf("signature length = %d, want 2420", len(sig))
	}
	if got := sha256.Sum256(sig); hex.EncodeToString(got[:]) != vectorSigSHA256 {
		t.Fatalf("sha256(signature) = %x", got)
	}
}

func TestMLDSA44TokenHeaderAndSignature(t *testing.T) {
	tc, err := newTokenCache(vectorKey)
	if err != nil {
		t.Fatal(err)
	}
	tok, err := tc.getToken()
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		t.Fatalf("token has %d parts", len(parts))
	}
	hdr, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatal(err)
	}
	var h map[string]string
	if err = json.Unmarshal(hdr, &h); err != nil {
		t.Fatal(err)
	}
	if h["alg"] != "ML-DSA-44" || h["typ"] != "JWT" || h["kid"] != vectorKFP {
		t.Fatalf("header = %v", h)
	}
	seed, _ := base64.StdEncoding.DecodeString(strings.TrimPrefix(vectorKey, mldsa44Prefix))
	sk, _ := mldsa.NewPrivateKey(mldsa.MLDSA44(), seed)
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	if err := mldsa.Verify(sk.PublicKey(), []byte(parts[0]+"."+parts[1]), sig, nil); err != nil {
		t.Fatalf("signature does not verify: %v", err)
	}
}

func TestEd25519KeyStillSigns(t *testing.T) {
	seed := base64.StdEncoding.EncodeToString(make([]byte, 32))
	tc, err := newTokenCache(seed)
	if err != nil {
		t.Fatal(err)
	}
	if tc.alg != "EdDSA" {
		t.Fatalf("alg = %s", tc.alg)
	}
}

func TestPrivateKeyErrors(t *testing.T) {
	short := base64.StdEncoding.EncodeToString(make([]byte, 31))
	cases := []struct{ name, key, want string }{
		{"short seed", "mldsa44:" + short, "must be 32 bytes, got 31"},
		{"long seed", "mldsa44:" + base64.StdEncoding.EncodeToString(make([]byte, 64)), "must be 32 bytes, got 64"},
		{"bad base64", "mldsa44:!!!", "invalid ML-DSA-44 private key"},
		{"unpadded", "mldsa44:" + strings.TrimRight(base64.StdEncoding.EncodeToString(make([]byte, 32)), "="), "invalid ML-DSA-44 private key"},
		{"trailing bits", "mldsa44:" + strings.Repeat("A", 42) + "B=", "not canonical"},
		{"bad tag", "mldsa65:" + short, "unknown private key tag"},
		{"untagged wrong length", short, "got 31 bytes"},
	}
	for _, c := range cases {
		_, err := newTokenCache(c.key)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want containing %q", c.name, err, c.want)
		}
	}
}
