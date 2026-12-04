// Contract test for the vm_disk resources: ids are decimal strings that keep
// all 64 bits, a list page hands next back as after, and a clone and a ref
// delete send the documented JSON body to the documented route. Host enrolment
// sends its label and revoke names the host in the path.
import { test } from 'node:test'
import assert from 'node:assert/strict'
import http from 'node:http'
import type { AddressInfo } from 'node:net'
import { createServerClient, isDiskAttached, MountOSError } from '../dist/index.js'

const base = '/api/v1/volumes/7/forks/main/vmdisk'
// Above the exact integer range of a JSON number.
const bigId = '18446744073709551615'

interface Seen { method: string, url: URL, body?: Record<string, unknown> }

async function withServer(data: unknown, run: (client: ReturnType<typeof createServerClient>, seen: Seen[]) => Promise<void>) {
  const seen: Seen[] = []
  const server = http.createServer((req, res) => {
    const chunks: Buffer[] = []
    req.on('data', (c: Buffer) => chunks.push(c))
    req.on('end', () => {
      const raw = Buffer.concat(chunks).toString()
      seen.push({ method: req.method ?? '', url: new URL(req.url ?? '', 'http://x'), body: raw ? JSON.parse(raw) as Record<string, unknown> : undefined })
      res.setHeader('content-type', 'application/json')
      res.end(JSON.stringify({ status: 'success', message: 'ok', data }))
    })
  })
  await new Promise<void>(resolve => server.listen(0, resolve))
  const { port } = server.address() as AddressInfo
  const privateKey = `mldsa44:${Buffer.from(new Uint8Array(32).fill(7)).toString('base64')}`
  const client = createServerClient({ baseUrl: `http://127.0.0.1:${port}`, privateKey })
  try {
    await run(client, seen)
  } finally {
    await new Promise<void>(resolve => server.close(() => resolve()))
  }
}

test('vmdisk list page hands next back as after', async () => {
  const data = { items: [{ id: bigId, generation: '3', size: '1048576', headVersion: '9', kind: 'root' }], next: bigId }
  await withServer(data, async (client, seen) => {
    const page = await client.vmDisks.listDisks(7, 'main', 'root', undefined, 50)
    assert.equal(page.items[0].id, bigId)
    assert.equal(page.next, bigId)
    await client.vmDisks.listDisks(7, 'main', 'root', page.next, 50)
    assert.equal(seen[0].url.pathname, `${base}/disks`)
    assert.equal(seen[0].url.searchParams.has('after'), false)
    assert.equal(seen[1].url.searchParams.get('after'), bigId)
    assert.equal(seen[1].url.searchParams.get('kind'), 'root')
  })
})

test('vmdisk clone and ref delete send the documented bodies', async () => {
  await withServer({ items: [{ error: 'quota' }], next: '0' }, async (client, seen) => {
    const key = '00112233445566778899aabbccddeeff'
    const clones = await client.vmDisks.cloneVersion(7, 'main', bigId, { count: 2, mode: 'ephemeral', minSize: '4096', opKey: key })
    assert.equal(clones.items[0].error, 'quota')
    assert.equal(clones.items[0].disk, undefined)
    assert.equal(seen[0].method, 'POST')
    assert.equal(seen[0].url.pathname, `${base}/versions/${bigId}/clone`)
    assert.deepEqual(seen[0].body, { count: 2, mode: 'ephemeral', minSize: '4096', opKey: key })

    await client.vmDisks.deleteRef(7, 'main', { name: 'golden/base' })
    assert.equal(seen[1].url.pathname, `${base}/refs/delete`)
    assert.deepEqual(seen[1].body, { name: 'golden/base' })
  })
})

test('vmdisk resolveRef sends the name as a query value', async () => {
  await withServer({ ref: { name: 'a b/c' }, version: { state: 'live' } }, async (client, seen) => {
    const res = await client.vmDisks.resolveRef(7, 'main', 'a b/c')
    assert.equal(res.ref.name, 'a b/c')
    assert.equal(seen[0].url.pathname, `${base}/refs/resolve`)
    assert.equal(seen[0].url.searchParams.get('name'), 'a b/c')
  })
})

test('vmdisk hosts enrol, list and revoke use the documented routes', async () => {
  const hostsBase = '/api/v1/volumes/7/vmdisk/hosts'
  const data = {
    hostId: bigId, apiKey: 'K', apiSecret: 'S',
    hosts: [{ hostId: bigId, name: 'a', apiKey: 'K', createdAt: '2026-11-04T00:00:00Z', revokedAt: '2026-11-05T00:00:00Z' }, { hostId: '2', name: 'b', apiKey: 'L', createdAt: '2026-11-04T00:00:00Z' }],
  }
  await withServer(data, async (client, seen) => {
    const enrolled = await client.vmDiskHosts.enrol(7, { name: 'node-a' })
    assert.equal(enrolled.hostId, bigId)
    assert.equal(enrolled.apiSecret, 'S')
    assert.equal(seen[0].method, 'POST')
    assert.equal(seen[0].url.pathname, hostsBase)
    assert.deepEqual(seen[0].body, { name: 'node-a' })

    const list = await client.vmDiskHosts.list(7)
    assert.equal(list.hosts[0].hostId, bigId)
    assert.equal(list.hosts[1].revokedAt, undefined)
    assert.equal(seen[1].method, 'GET')
    assert.equal(seen[1].url.pathname, hostsBase)

    await client.vmDiskHosts.revoke(7, bigId)
    assert.equal(seen[2].method, 'POST')
    assert.equal(seen[2].url.pathname, `${hostsBase}/${bigId}/revoke`)
  })
})

test('vmdisk getSummary reads the summary route and keeps 64-bit byte counts as strings', async () => {
  const data = {
    disks: [{ name: 'root', count: 2 }], versions: [{ name: 'live', count: 3 }],
    sessions: [{ state: 'attached', mode: 'streamed', count: 1 }], chunks: [], packs: [{ name: 'written', count: 4 }],
    liveLogicalBytes: bigId, livePhysicalBytes: '10', packBytes: '40', packLiveBytes: '10', deadBytes: '30', deadShare: 0.75, dedupRatio: 2.5,
  }
  await withServer(data, async (client, seen) => {
    const s = await client.vmDisks.getSummary(7, 'main')
    assert.equal(seen[0].method, 'GET')
    assert.equal(seen[0].url.pathname, `${base}/summary`)
    assert.equal(s.liveLogicalBytes, bigId)
    assert.equal(s.deadShare, 0.75)
    assert.equal(s.sessions[0].mode, 'streamed')
    assert.equal(s.packs[0].count, 4)
  })
})

test('vmdisk growDisk posts newSize and keeps the size as a string', async () => {
  await withServer({ diskId: bigId, size: '2097152' }, async (client, seen) => {
    const key = '00112233445566778899aabbccddeeff'
    const res = await client.vmDisks.growDisk(7, 'main', bigId, { newSize: '2097152', opKey: key })
    assert.equal(res.diskId, bigId)
    assert.equal(res.size, '2097152')
    assert.equal(seen[0].method, 'POST')
    assert.equal(seen[0].url.pathname, `${base}/disks/${bigId}/grow`)
    assert.deepEqual(seen[0].body, { newSize: '2097152', opKey: key })
  })
})

test('vmdisk listGroups pages by name and deleteGroup sends confirm', async () => {
  const data = { next: 'vm1', truncated: false, items: [{ name: 'vm1', complete: true, restoring: false, endpoints: [{ endpoint: 'mem', ref: '@group/vm1/mem', durability: 'floored', version: bigId, disk: '2', creatorFork: 0, memory: true }] }] }
  await withServer(data, async (client, seen) => {
    const page = await client.vmDisks.listGroups(7, 'main', undefined, 1)
    assert.equal(page.next, 'vm1')
    assert.equal(page.items[0].endpoints[0].version, bigId)
    assert.equal(page.items[0].complete, true)
    await client.vmDisks.listGroups(7, 'main', page.next, 1)
    assert.equal(seen[0].url.pathname, `${base}/groups`)
    assert.equal(seen[0].url.searchParams.has('after'), false)
    assert.equal(seen[1].url.searchParams.get('after'), 'vm1')
    await client.vmDisks.deleteGroup(7, 'main', { name: 'vm1', confirm: true })
    assert.equal(seen[2].method, 'POST')
    assert.equal(seen[2].url.pathname, `${base}/groups/delete`)
    assert.deepEqual(seen[2].body, { name: 'vm1', confirm: true })
  })
})

test('vmdisk getCheckpoint reads the checkpoint of a version', async () => {
  const data = { compat: '', durability: 'floored', version: bigId, disk: '2', bytes: '100', plainBytes: '0', parts: 1, fullyDurable: true }
  await withServer(data, async (client, seen) => {
    const cp = await client.vmDisks.getCheckpoint(7, 'main', bigId)
    assert.equal(cp.version, bigId)
    assert.equal(cp.fullyDurable, true)
    assert.equal(seen[0].url.pathname, `${base}/versions/${bigId}/checkpoint`)
  })
})

async function growRefusal(status: number, message: string): Promise<unknown> {
  const server = http.createServer((_req, res) => {
    res.statusCode = status
    res.setHeader('content-type', 'application/json')
    res.end(JSON.stringify({ status: 'failure', message }))
  })
  await new Promise<void>(resolve => server.listen(0, resolve))
  const { port } = server.address() as AddressInfo
  const privateKey = `mldsa44:${Buffer.from(new Uint8Array(32).fill(7)).toString('base64')}`
  const client = createServerClient({ baseUrl: `http://127.0.0.1:${port}`, privateKey })
  try {
    await client.vmDisks.growDisk(7, 'main', '1', { newSize: '1' })
    assert.fail('growDisk must refuse')
  } catch (err) {
    return err
  } finally {
    await new Promise<void>(resolve => server.close(() => resolve()))
  }
}

test('vmdisk growDisk refusals: only a 409 attached answer is isDiskAttached', async () => {
  const attached = 'the disk is attached to a session; detach it and try again later'
  const cases: Array<[string, number, string, boolean]> = [
    ['attached', 409, attached, true],
    ['locked', 409, 'vm_disk: disk is locked', false],
    ['too small', 400, 'vm_disk: new size is not above the size of the disk', false],
    ['unknown disk', 404, 'vm_disk: disk not found', false],
    ['attached text, other status', 400, attached, false],
  ]
  for (const [name, status, message, isAttached] of cases) {
    const err = await growRefusal(status, message)
    assert.ok(err instanceof MountOSError, name)
    assert.equal(err.status, status, name)
    assert.equal(err.message, message, name)
    assert.equal(isDiskAttached(err), isAttached, name)
  }
  assert.equal(isDiskAttached(new Error('attached to a session')), false)
  assert.equal(isDiskAttached(undefined), false)
})
