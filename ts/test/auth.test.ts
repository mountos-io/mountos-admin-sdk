// Interop vector shared with the Go and Rust SDKs, plus token header and key
// error checks. Imports the tsc output (dist/), see copysets.test.ts.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { ml_dsa44 } from '@noble/post-quantum/ml-dsa.js'
import { parsePrivateKey, TokenSigner } from '../dist/auth.js'

const KEY = 'mldsa44:AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8='
const MESSAGE = 'mountos-sdk-mldsa44-vector'
const PUB_SHA256 = '9f107644c1084526af3bc8098680b05499a2325a644e388fb4f970e058d19d46'
const KFP = '9f107644c1084526af3bc8098680b054'
const SIG_SHA256 = '3b5e95ec5104de6e7b6e64d950aad5ad6a53f134ad22e9eb456f4b422ea621ca'

const decodePart = (part: string) => JSON.parse(Buffer.from(part, 'base64url').toString()) as Record<string, unknown>
const sha256Hex = (b: Uint8Array) => createHash('sha256').update(b).digest('hex')

test('ML-DSA-44 interop vector', async () => {
  const key = await parsePrivateKey(KEY)
  assert.equal(key.kfp, KFP)
  const { publicKey } = ml_dsa44.keygen(Buffer.from(KEY.slice('mldsa44:'.length), 'base64'))
  assert.equal(publicKey.length, 1312)
  assert.equal(sha256Hex(publicKey), PUB_SHA256)
  const sig = Buffer.from(await key.sign(MESSAGE), 'base64url')
  assert.equal(sig.length, 2420)
  assert.equal(sha256Hex(sig), SIG_SHA256)
})

test('minted token header says ML-DSA-44 and kid is the kfp', async () => {
  const token = await new TokenSigner(KEY).getToken()
  const [h, p, s] = token.split('.')
  const header = decodePart(h)
  assert.deepEqual(header, { alg: 'ML-DSA-44', typ: 'JWT', kid: KFP })
  const claims = decodePart(p)
  assert.equal(claims.kfp, KFP)
  assert.equal(claims.scope, 'service')
  const { publicKey } = ml_dsa44.keygen(Buffer.from(KEY.slice('mldsa44:'.length), 'base64'))
  assert.ok(ml_dsa44.verify(Buffer.from(s, 'base64url'), new TextEncoder().encode(`${h}.${p}`), publicKey))
})

test('deprecated untagged Ed25519 key still signs with EdDSA', async () => {
  const token = await new TokenSigner(Buffer.alloc(32, 7).toString('base64')).getToken()
  const header = decodePart(token.split('.')[0])
  assert.equal(header.alg, 'EdDSA')
})

test('bad key text fails with a clear error', async () => {
  const b64 = (n: number) => Buffer.alloc(n).toString('base64')
  await assert.rejects(parsePrivateKey(`mldsa44:${b64(31)}`), /seed must be 32 bytes, got 31/)
  await assert.rejects(parsePrivateKey(`mldsa44:${b64(64)}`), /seed must be 32 bytes, got 64/)
  await assert.rejects(parsePrivateKey(`mldsa65:${b64(32)}`), /unknown private key tag/)
  await assert.rejects(parsePrivateKey(`mldsa44:${b64(32).replace(/=+$/, '')}`), /not canonical/)
  await assert.rejects(parsePrivateKey(b64(31)), /got 31 bytes/)
})
