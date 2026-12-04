//! ML-DSA-44 (FIPS 204) JWT signing with local token caching. The deprecated
//! untagged Ed25519 key form still signs with EdDSA.
//!
//! Mirrors the Go and TypeScript SDKs: tokens carry `sub=mountos:provider`,
//! `aud=mountos/appserv`, `scope=service`, and `kfp = hex(sha256(pubkey)[:16])`
//! (also the JWT `kid`). Tokens are cached for the full TTL minus a refresh
//! margin and re-signed on demand.

use std::sync::Mutex;
use std::time::{SystemTime, UNIX_EPOCH};

use base64::Engine;
use base64::engine::general_purpose::{STANDARD, URL_SAFE_NO_PAD};
use ed25519_dalek::{Signer, SigningKey as Ed25519SigningKey};
use ml_dsa::{B32, Keypair, MlDsa44, SigningKey as MlDsaSigningKey};
use sha2::{Digest, Sha256};

use crate::errors::Error;

const TOKEN_TTL: i64 = 3600;
const REFRESH_MARGIN: i64 = 300;
const CLOCK_SKEW_LEEWAY: i64 = 5;

/// Text form of an ML-DSA-44 private key: this prefix, then the standard
/// base64 of the 32-byte seed. Untagged text is the deprecated Ed25519 form.
const MLDSA44_PREFIX: &str = "mldsa44:";
const MLDSA44_SEED_SIZE: usize = 32;

enum KeyPair {
    MlDsa44(Box<MlDsaSigningKey<MlDsa44>>),
    Ed25519(Box<Ed25519SigningKey>),
}

impl KeyPair {
    fn alg(&self) -> &'static str {
        match self {
            KeyPair::MlDsa44(_) => "ML-DSA-44",
            KeyPair::Ed25519(_) => "EdDSA",
        }
    }

    fn public_key_bytes(&self) -> Vec<u8> {
        match self {
            KeyPair::MlDsa44(k) => k.verifying_key().encode().as_slice().to_vec(),
            KeyPair::Ed25519(k) => k.verifying_key().as_bytes().to_vec(),
        }
    }

    /// Signs `msg`. ML-DSA-44 uses an empty context and no hedged randomness,
    /// so the signature is deterministic.
    fn sign(&self, msg: &[u8]) -> Result<Vec<u8>, Error> {
        match self {
            KeyPair::MlDsa44(k) => k
                .expanded_key()
                .sign_deterministic(msg, &[])
                .map(|sig| sig.encode().as_slice().to_vec())
                .map_err(|e| Error::Key(format!("ML-DSA-44 signing failed: {e}"))),
            KeyPair::Ed25519(k) => Ok(k.sign(msg).to_bytes().to_vec()),
        }
    }
}

pub(crate) struct TokenCache {
    key: KeyPair,
    kfp: String,
    cached: Mutex<Cached>,
}

#[derive(Default)]
struct Cached {
    token: String,
    expiry: i64,
}

impl TokenCache {
    pub(crate) fn new(private_key: &str) -> Result<Self, Error> {
        let key = parse_private_key(private_key)?;
        let digest = Sha256::digest(key.public_key_bytes());
        let kfp = hex::encode(&digest[..16]);

        Ok(Self {
            key,
            kfp,
            cached: Mutex::new(Cached::default()),
        })
    }

    /// Returns a valid bearer token, signing a fresh one when the cache is
    /// empty or within the refresh margin of expiry.
    ///
    /// The critical section is fully synchronous (no `.await`), so the lock is
    /// never held across a suspension point.
    pub(crate) fn token(&self) -> Result<String, Error> {
        let now = unix_now();
        // Recover from a poisoned lock rather than panicking: the guarded state
        // is a plain cache that is safe to rebuild.
        let mut cached = self.cached.lock().unwrap_or_else(|e| e.into_inner());

        if !cached.token.is_empty() && now < cached.expiry - REFRESH_MARGIN {
            return Ok(cached.token.clone());
        }

        let exp = now + TOKEN_TTL;
        let token = self.sign(now, exp)?;
        cached.token = token.clone();
        cached.expiry = exp;
        Ok(token)
    }

    fn sign(&self, now: i64, exp: i64) -> Result<String, Error> {
        let header = format!(
            r#"{{"alg":"{}","typ":"JWT","kid":"{}"}}"#,
            self.key.alg(),
            self.kfp
        );
        let payload = format!(
            r#"{{"sub":"mountos:provider","aud":"mountos/appserv","iat":{now},"nbf":{},"exp":{exp},"jti":"{}","scope":"service","kfp":"{}"}}"#,
            now - CLOCK_SKEW_LEEWAY,
            uuid::Uuid::new_v4(),
            self.kfp,
        );
        let signing_input = format!(
            "{}.{}",
            URL_SAFE_NO_PAD.encode(header.as_bytes()),
            URL_SAFE_NO_PAD.encode(payload.as_bytes()),
        );
        let sig = self.key.sign(signing_input.as_bytes())?;
        Ok(format!("{signing_input}.{}", URL_SAFE_NO_PAD.encode(sig)))
    }
}

/// Parses the private key text. A key tagged `mldsa44:` is an ML-DSA-44 seed.
/// Untagged text is the deprecated Ed25519 form: base64 of a 32-byte seed or a
/// 64-byte seed and public key.
fn parse_private_key(text: &str) -> Result<KeyPair, Error> {
    let text = text.trim();
    if text.contains(':') {
        let rest = text.strip_prefix(MLDSA44_PREFIX).ok_or_else(|| {
            Error::Key(format!(
                "unknown private key tag, expected {MLDSA44_PREFIX:?}"
            ))
        })?;
        // The decode error can show a byte of the key, so it is not returned.
        let seed = STANDARD.decode(rest).map_err(|_| {
            Error::Key("invalid ML-DSA-44 private key: not canonical base64".into())
        })?;
        if seed.len() != MLDSA44_SEED_SIZE {
            return Err(Error::Key(format!(
                "ML-DSA-44 private key seed must be {MLDSA44_SEED_SIZE} bytes, got {}",
                seed.len()
            )));
        }
        let xi = B32::try_from(seed.as_slice())
            .map_err(|_| Error::Key("invalid ML-DSA-44 seed length".into()))?;
        return Ok(KeyPair::MlDsa44(Box::new(
            MlDsaSigningKey::<MlDsa44>::from_seed(&xi),
        )));
    }
    let raw = STANDARD
        .decode(text)
        .map_err(|_| Error::Key("invalid private key: not valid base64".into()))?;
    let seed: [u8; 32] = match raw.len() {
        32 | 64 => raw[..32].try_into().expect("slice of 32 bytes"),
        n => {
            return Err(Error::Key(format!(
                "private key must be tagged {MLDSA44_PREFIX:?} or be an Ed25519 key of 32 or 64 bytes, got {n} bytes"
            )));
        }
    };
    Ok(KeyPair::Ed25519(Box::new(Ed25519SigningKey::from_bytes(
        &seed,
    ))))
}

fn unix_now() -> i64 {
    SystemTime::now()
        .duration_since(UNIX_EPOCH)
        .map(|d| d.as_secs() as i64)
        .unwrap_or(0)
}

#[cfg(test)]
mod tests {
    use super::*;

    const KEY: &str = "mldsa44:AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8=";
    const MESSAGE: &[u8] = b"mountos-sdk-mldsa44-vector";
    const PUB_SHA256: &str = "9f107644c1084526af3bc8098680b05499a2325a644e388fb4f970e058d19d46";
    const KFP: &str = "9f107644c1084526af3bc8098680b054";
    const SIG_SHA256: &str = "3b5e95ec5104de6e7b6e64d950aad5ad6a53f134ad22e9eb456f4b422ea621ca";

    fn sha256_hex(b: &[u8]) -> String {
        hex::encode(Sha256::digest(b))
    }

    #[test]
    fn mldsa44_interop_vector() {
        let key = parse_private_key(KEY).expect("parse key");
        let pk = key.public_key_bytes();
        assert_eq!(pk.len(), 1312);
        assert_eq!(sha256_hex(&pk), PUB_SHA256);
        let sig = key.sign(MESSAGE).expect("sign");
        assert_eq!(sig.len(), 2420);
        assert_eq!(sha256_hex(&sig), SIG_SHA256);
        assert_eq!(TokenCache::new(KEY).expect("cache").kfp, KFP);
    }

    #[test]
    fn token_header_names_algorithm_and_kid() {
        let token = TokenCache::new(KEY).expect("cache").token().expect("token");
        let header = URL_SAFE_NO_PAD
            .decode(token.split('.').next().expect("header part"))
            .expect("header base64");
        let header: serde_json::Value = serde_json::from_slice(&header).expect("header json");
        assert_eq!(header["alg"], "ML-DSA-44");
        assert_eq!(header["typ"], "JWT");
        assert_eq!(header["kid"], KFP);
    }

    #[test]
    fn untagged_ed25519_key_signs_with_eddsa() {
        let key = parse_private_key(&STANDARD.encode([7u8; 32])).expect("parse key");
        assert_eq!(key.alg(), "EdDSA");
    }

    #[test]
    fn bad_key_text_fails_with_clear_error() {
        let b64 = |n: usize| STANDARD.encode(vec![0u8; n]);
        let err = |text: String| match parse_private_key(&text) {
            Err(e) => e.to_string(),
            Ok(_) => panic!("key {text:?} parsed"),
        };
        assert!(err(format!("mldsa44:{}", b64(31))).contains("must be 32 bytes, got 31"));
        assert!(err(format!("mldsa44:{}", b64(64))).contains("must be 32 bytes, got 64"));
        assert!(err(format!("mldsa65:{}", b64(32))).contains("unknown private key tag"));
        assert!(
            err(format!("mldsa44:{}", b64(32).trim_end_matches('='))).contains("not canonical")
        );
        assert!(err(b64(31)).contains("got 31 bytes"));
    }
}
