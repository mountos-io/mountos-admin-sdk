package sdk

import (
	"crypto/mldsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

const (
	tokenTTL        = 3600
	refreshMargin   = 300
	clockSkewLeeway = 5
)

const (
	algMLDSA44 = "ML-DSA-44"

	// mldsa44Prefix tags the text form of an ML-DSA-44 private key: the prefix
	// followed by the standard base64 of the 32-byte seed.
	mldsa44Prefix = "mldsa44:"
)

type tokenCache struct {
	sign   func(msg []byte) ([]byte, error)
	token  string
	kfp    string
	alg    string
	expiry int64
	mu     sync.Mutex
}

// newTokenCache parses the private key text. Only a key tagged "mldsa44:"
// (an ML-DSA-44 seed) is accepted. Untagged text is refused.
func newTokenCache(privateKey string) (*tokenCache, error) {
	privateKey = strings.TrimSpace(privateKey)
	seed, ok := strings.CutPrefix(privateKey, mldsa44Prefix)
	if !ok {
		return nil, fmt.Errorf("mountos: private key must start with %q followed by the base64 of a 32-byte ML-DSA-44 seed", mldsa44Prefix)
	}
	return newMLDSA44Cache(seed)
}

func newMLDSA44Cache(seedBase64 string) (*tokenCache, error) {
	seed, err := base64.StdEncoding.DecodeString(seedBase64)
	if err != nil {
		return nil, fmt.Errorf("mountos: invalid ML-DSA-44 private key: %w", err)
	}
	if base64.StdEncoding.EncodeToString(seed) != seedBase64 {
		return nil, errors.New("mountos: invalid ML-DSA-44 private key: base64 is not canonical")
	}
	if len(seed) != mldsa.PrivateKeySize {
		return nil, fmt.Errorf("mountos: ML-DSA-44 private key seed must be %d bytes, got %d", mldsa.PrivateKeySize, len(seed))
	}
	k, err := mldsa.NewPrivateKey(mldsa.MLDSA44(), seed)
	if err != nil {
		return nil, fmt.Errorf("mountos: invalid ML-DSA-44 private key: %w", err)
	}
	return &tokenCache{
		alg: algMLDSA44,
		kfp: fingerprint(k.PublicKey().Bytes()),
		sign: func(msg []byte) ([]byte, error) {
			return k.SignDeterministic(msg, nil)
		},
	}, nil
}

// fingerprint is hex(sha256(public key)[:16]), used as the JWT kid and kfp.
func fingerprint(pub []byte) string {
	h := sha256.Sum256(pub)
	return hex.EncodeToString(h[:16])
}

func (tc *tokenCache) getToken() (string, error) {
	tc.mu.Lock()
	defer tc.mu.Unlock()

	now := time.Now().Unix()
	if tc.token != "" && now < tc.expiry-refreshMargin {
		return tc.token, nil
	}

	exp := now + tokenTTL
	jti := generateUUID()

	header := fmt.Sprintf(`{"alg":"%s","typ":"JWT","kid":"%s"}`, tc.alg, tc.kfp)
	payload := fmt.Sprintf(
		`{"sub":"mountos:provider","aud":"mountos/appserv","iat":%d,"nbf":%d,"exp":%d,"jti":"%s","scope":"service","kfp":"%s"}`,
		now, now-clockSkewLeeway, exp, jti, tc.kfp,
	)

	signingInput := base64URLEncode([]byte(header)) + "." + base64URLEncode([]byte(payload))
	sig, err := tc.sign([]byte(signingInput))
	if err != nil {
		return "", fmt.Errorf("mountos: sign token: %w", err)
	}

	tc.token = signingInput + "." + base64URLEncode(sig)
	tc.expiry = exp
	return tc.token, nil
}

func generateUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func base64URLEncode(data []byte) string {
	return base64.RawURLEncoding.EncodeToString(data)
}
