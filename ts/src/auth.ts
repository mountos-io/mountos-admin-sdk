import { ml_dsa44 } from '@noble/post-quantum/ml-dsa.js'

const TOKEN_TTL = 3600
const REFRESH_MARGIN = 300
const CLOCK_SKEW_LEEWAY = 5

// Text form of an ML-DSA-44 private key: this prefix, then the standard base64
// of the 32-byte seed. Any other key text is refused.
const MLDSA44_PREFIX = 'mldsa44:'
const MLDSA44_SEED_SIZE = 32

function decodeBase64(base64: string): Uint8Array {
  const bin = atob(base64)
  const out = new Uint8Array(bin.length)
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i)
  return out
}

function encodeBase64(bytes: Uint8Array): string {
  let bin = ''
  for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i])
  return btoa(bin)
}

function base64UrlEncode(bytes: Uint8Array): string {
  return encodeBase64(bytes).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

// hex(sha256(public key)[:16]), used as the JWT kid and kfp.
async function fingerprint(pub: Uint8Array): Promise<string> {
  const digest = new Uint8Array(await crypto.subtle.digest('SHA-256', pub as ArrayBufferView<ArrayBuffer>))
  return Array.from(digest.subarray(0, 16), b => b.toString(16).padStart(2, '0')).join('')
}

interface SigningKey {
  alg: 'ML-DSA-44'
  kfp: string
  sign(signingInput: string): Promise<string>
}

async function mldsa44Key(seedBase64: string): Promise<SigningKey> {
  let seed: Uint8Array
  try {
    seed = decodeBase64(seedBase64)
  } catch (e) {
    throw new Error('invalid ML-DSA-44 private key: not valid base64', { cause: e })
  }
  if (encodeBase64(seed) !== seedBase64) {
    throw new Error('invalid ML-DSA-44 private key: base64 is not canonical')
  }
  if (seed.length !== MLDSA44_SEED_SIZE) {
    throw new Error(`ML-DSA-44 private key seed must be ${MLDSA44_SEED_SIZE} bytes, got ${seed.length}`)
  }
  const { secretKey, publicKey } = ml_dsa44.keygen(seed)
  return {
    alg: 'ML-DSA-44',
    kfp: await fingerprint(publicKey),
    // Empty context, hedged randomness off: the signature is deterministic.
    sign: (signingInput: string) => Promise.resolve(base64UrlEncode(
      ml_dsa44.sign(new TextEncoder().encode(signingInput), secretKey, { extraEntropy: false }),
    )),
  }
}

// Parses the private key text. Only a key tagged "mldsa44:" (an ML-DSA-44 seed) is accepted.
export async function parsePrivateKey(text: string): Promise<SigningKey> {
  const privateKey = text.trim()
  if (!privateKey.startsWith(MLDSA44_PREFIX)) {
    throw new Error(`private key must start with "${MLDSA44_PREFIX}" followed by the base64 of a 32-byte ML-DSA-44 seed`)
  }
  return mldsa44Key(privateKey.slice(MLDSA44_PREFIX.length))
}

export class TokenSigner {
  private token?: string
  private expiry = 0
  private key?: SigningKey
  private refreshPromise?: Promise<string>

  constructor(private readonly privateKeyBase64: string) {}

  async getToken(): Promise<string> {
    const now = Math.floor(Date.now() / 1000)

    if (this.token && now < this.expiry - REFRESH_MARGIN) {
      return this.token
    }

    if (this.refreshPromise) {
      return this.refreshPromise
    }

    this.refreshPromise = this.refreshToken(now)

    try {
      return await this.refreshPromise
    } finally {
      this.refreshPromise = undefined
    }
  }

  private async refreshToken(now: number): Promise<string> {
    if (!this.key) {
      this.key = await parsePrivateKey(this.privateKeyBase64)
    }
    const { alg, kfp } = this.key

    const exp = now + TOKEN_TTL

    // hub understands only one role: user and rest of them are admin
    // since we dont pass in role info, token level opt-in auth will be ignored
    // DashboardUser (opt-in) may provide user level auth through http header
    const header = base64UrlEncode(new TextEncoder().encode(JSON.stringify({ alg, typ: 'JWT', kid: kfp })))
    const payload = base64UrlEncode(new TextEncoder().encode(JSON.stringify({
      sub: 'mountos:provider',
      aud: 'mountos/appserv',
      iat: now,
      nbf: now - CLOCK_SKEW_LEEWAY,
      exp,
      jti: crypto.randomUUID(),
      scope: 'service',
      kfp,
    })))
    const signingInput = `${header}.${payload}`
    const token = `${signingInput}.${await this.key.sign(signingInput)}`

    this.token = token
    this.expiry = exp
    return token
  }
}
