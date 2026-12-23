# mountOS Admin API Reference

Base path: `/api/v1`
Auth: `Authorization: Bearer <JWT>` (ML-DSA-44, sub=mountos:provider, aud=mountos/appserv)

## Response Envelope

All responses use `StandardResponse`:
```
{ "status": "success"|"failure", "message": string, "data"?: object, "errorCode"?: int }
```

Paginated responses nest in `data`:
```
{ "items": T[], "pagination": { "page": int, "limit": int, "total": int64, "totalPages": int64 } }
```

Cursor-paginated responses nest in `data`:
```
{ "items": T[], "nextCursor": int64|null }
```

An endpoint whose `cursor` query param is a `string` returns `"nextCursor": string|null` instead. That cursor is opaque: pass `nextCursor` back unchanged as `cursor` and never parse or build one.

## Error Codes (AppServ 1XXXX)

| Code  | Name                   |
|-------|------------------------|
| 10001 | AUTHENTICATION_REQUIRED |
| 10002 | INVALID_SESSION        |
| 10003 | INVALID_CREDENTIALS    |
| 10004 | SESSION_EXPIRED        |
| 10200 | INVALID_REQUEST_FORMAT |
| 10201 | VALIDATION_FAILED      |
| 10202 | MISSING_PARAMETER      |
| 10900 | INTERNAL_ERROR         |
| 10901 | SERVICE_UNAVAILABLE    |
| 10902 | DATABASE_ERROR         |

---

## Enums

`ClientSessionStatus`: "connected" | "active" | "degraded" | "disconnected" | "expired" | "unknown"

`CopysetState`: "active" | "draining" | "synced_drained" | "retired"

`LicenseQuotaState`: "ok" | "exceeded"

`LicenseStatus`: "valid" | "expiring" | "grace" | "expired_access" | "expired"

---

## Accounts

### POST /api/v1/accounts/create
Request:
```
{
  "name": string(required),
  "description"?: string,
  "iconUrl"?: string,
  "providerInfo"?: object
}
```
Response data: `{ "id": int64 }`

### GET /api/v1/accounts/list
Query: `isActive=bool`, `page=int(default 1)`, `limit=int(default 10)`
Response data: `{ "items": Account[], "pagination": PaginationMeta }`

### GET /api/v1/accounts/:accountId
Param: `accountId`
Response data: `Account`

### PUT /api/v1/accounts/:accountId
Param: `accountId`
Request:
```
{
  "name": string(required),
  "description"?: string,
  "iconUrl"?: string,
  "providerInfo"?: object,
  "retention"?: RetentionPolicy
}
```
Response data: `{ "id": int64 }`

### POST /api/v1/accounts/:accountId/lock
Param: `accountId`
Response data: `{ "id": int64 }`

### POST /api/v1/accounts/:accountId/unlock
Param: `accountId`
Response data: `{ "id": int64 }`

### POST /api/v1/accounts/:accountId/deactivate
Param: `accountId`
Response data: `{ "id": int64 }`

### PUT /api/v1/accounts/:accountId/quota
Param: `accountId`
Request:
```
{
  "quotaLimit": int64(required),
  "quotaExcessPct"?: int32
}
```
Response data: `{ "id": int64 }`

### Account Type
```
{
  "id": int64,
  "name": string,
  "description": string,
  "iconUrl"?: string,
  "providerInfo"?: object,
  "liveVolume": int64,
  "totalVolume": int64,
  "quotaLimit": int64,
  "quotaExcessPct": int32,
  "isActive": bool,
  "locked": bool,
  "retention"?: RetentionPolicy,
  "createdAt": RFC3339,
  "updatedAt": RFC3339
}
```

---

## Users

### POST /api/v1/users/add
Request:
```
{
  "accountId": int64(required),
  "username": string(required),
  "email": string(required),
  "name"?: string,
  "providerInfo"?: object
}
```
Response data: `{ "id": int64 }`

### GET /api/v1/users/list
Query: `accountId=int64(required)`, `search=string`, `username=string`, `isActive=bool`, `page=int(default 1)`, `limit=int(default 10)`
Response data: `{ "items": User[], "pagination": PaginationMeta }`

### GET /api/v1/users/:userId
Param: `userId`
Response data: `User`

### QUERY /api/v1/users/bulk
Request:
```
{
  "ids": int64[](required)
}
```
Response data: `{ "users": UserLite[] }`

### PUT /api/v1/users/:userId
Param: `userId`
Request:
```
{
  "username": string(required),
  "email": string(required),
  "name"?: string,
  "providerInfo"?: object
}
```
Response data: `{ "id": int64 }`

### POST /api/v1/users/:userId/deactivate
Param: `userId`
Response data: `{ "id": int64 }`

### User Type
```
{
  "id": int64,
  "accountId": int64,
  "username": string,
  "email": string,
  "name": string,
  "isActive": bool
}
```

---

## Regions

### POST /api/v1/regions/create
Request:
```
{
  "accountId": int64(required),
  "name": string(required)
}
```
Response data: `{ "id": int64 }`

### GET /api/v1/regions/list
Query: `accountId=int64(required)`, `isActive=bool`, `page=int(default 1)`, `limit=int(default 10)`
Response data: `{ "items": Region[], "pagination": PaginationMeta }`

### GET /api/v1/regions/:regionId
Param: `regionId`
Response data: `Region`

### PUT /api/v1/regions/:regionId
Param: `regionId`
Request:
```
{
  "accountId": int64(required),
  "name": string(required)
}
```
Response data: `{ "id": int64 }`

### POST /api/v1/regions/:regionId/deactivate
Param: `regionId`
Response data: `{ "id": int64 }`

### Region Type
```
{
  "id": int64,
  "exportId": string,
  "accountId": int64,
  "name": string,
  "liveVolume": int64,
  "totalVolume": int64,
  "isActive": bool,
  "createdAt": RFC3339,
  "updatedAt": RFC3339
}
```

---

## Clusters

### GET /api/v1/clusters/list
Query: `accountId=int64(required)`, `regionId=int64`, `isActive=bool`, `page=int(default 1)`, `limit=int(default 100)`
Response data: `{ "items": MetadataCluster[], "pagination": PaginationMeta }`

### MetadataCluster Type
```
{
  "id": int64,
  "exportId": string,
  "regionId": int64,
  "name": string,
  "defaultCluster": bool,
  "isReady": bool,
  "isActive": bool,
  "createdAt": RFC3339,
  "updatedAt": RFC3339
}
```

---

## MetadataClusters

### POST /api/v1/regions/:regionId/clusters/create
Param: `regionId`
Request:
```
{
  "name": string(required)
}
```
Response data: `{ "id": int64 }`

### GET /api/v1/regions/:regionId/clusters/list
Param: `regionId`
Query: `isActive=bool`, `page=int(default 1)`, `limit=int(default 20)`
Response data: `{ "items": MetadataCluster[], "pagination": PaginationMeta }`

### GET /api/v1/regions/:regionId/clusters/:clusterId
Param: `regionId`
Param: `clusterId`
Response data: `MetadataCluster`

### PUT /api/v1/regions/:regionId/clusters/:clusterId
Param: `regionId`
Param: `clusterId`
Request:
```
{
  "name": string(required)
}
```
Response data: `{ "id": int64 }`

### POST /api/v1/regions/:regionId/clusters/:clusterId/set-default
Param: `regionId`
Param: `clusterId`
Response data: `{ "id": int64 }`

### POST /api/v1/regions/:regionId/clusters/:clusterId/set-ready
Param: `regionId`
Param: `clusterId`
Request:
```
{
  "ready": bool(required)
}
```
Response data: `{ "id": int64, "ready": bool }`

### POST /api/v1/regions/:regionId/clusters/:clusterId/deactivate
Param: `regionId`
Param: `clusterId`
Response data: `{ "id": int64 }`

---

## Storages

### POST /api/v1/storages/create
Request:
```
{
  "accountId": int64(required),
  "regionId": int64(required),
  "name": string(required),
  "description"?: string,
  "storageType": string(required),
  "providerType": string(required),
  "endpoint": string(required),
  "region"?: string,
  "bucket"?: string,
  "base"?: string,
  "blockRegion"?: string,
  "blockSize"?: int32,
  "vmdiskDedup"?: bool,
  "vmdiskTuning"?: VMDiskTuningInput,
  "accessKey"?: string,
  "secretKey"?: string
}
```
Response data: `{ "id": int64 }`

### GET /api/v1/storages/list
Query: `accountId=int64(required)`, `search=string`, `regionId=int64`, `storageType=string`, `providerType=string`, `isActive=bool`, `directAccess=bool`, `page=int(default 1)`, `limit=int(default 10)`
Response data: `{ "items": Storage[], "pagination": PaginationMeta }`

### GET /api/v1/storages/:storageId
Param: `storageId`
Response data: `Storage`

### GET /api/v1/storages/:storageId/block-volumes
Param: `storageId`
Response data: `BlockVolume[]`

### PUT /api/v1/storages/:storageId
Param: `storageId`
Request:
```
{
  "name": string(required),
  "description"?: string,
  "endpoint"?: string,
  "accessKey"?: string,
  "secretKey"?: string,
  "directAccess"?: bool,
  "blockSize"?: int32,
  "vmdiskDedup"?: bool,
  "vmdiskTuning"?: VMDiskTuningInput
}
```
Response data: `{ "id": int64 }`

### POST /api/v1/storages/:storageId/deactivate
Param: `storageId`
Response data: `{ "id": int64 }`

### POST /api/v1/storages/test-bucket
Request:
```
{
  "endpoint": string(required),
  "region"?: string,
  "bucket": string(required),
  "accessKey": string(required),
  "secretKey": string(required),
  "providerType"?: string
}
```
Response data: `{ "bucketExists": bool, "list": bool, "write": bool, "read": bool, "delete": bool, "multipart": bool }`

### POST /api/v1/storages/:storageId/test-bucket
Param: `storageId`
Response data: `{ "bucketExists": bool, "list": bool, "write": bool, "read": bool, "delete": bool, "multipart": bool }`

### GET /api/v1/storages/:storageId/compatible
Param: `storageId`
Response data: `{ "storages": CompatibleStorage[] }`

### POST /api/v1/storages/:storageId/move-volumes
Param: `storageId`
Request:
```
{
  "volumeIds": string[](required)
}
```
Response data: `{ "moved": string[], "failures": MoveVolumeFailure[] }`

### GET /api/v1/storages/:storageId/copysets
Param: `storageId`
Query: `state=string`, `includeRetired=bool`, `limit=int(default 500)`, `offset=int(default 0)`
Response data: `Copyset[]`

### GET /api/v1/storages/:storageId/copysets/:copysetId
Param: `storageId`
Param: `copysetId`
Response data: `Copyset`

### POST /api/v1/storages/:storageId/copysets/:copysetId/drain
Param: `storageId`
Param: `copysetId`
Request:
```
{
  "force"?: bool
}
```
Response data: `{ "id": string, "state": string }`

### POST /api/v1/storages/:storageId/copysets/:copysetId/cancel-drain
Param: `storageId`
Param: `copysetId`
Request:
```
{
  "force"?: bool
}
```
Response data: `{ "id": string, "state": string }`

### PUT /api/v1/storages/:storageId/copysets/:copysetId/tags
Param: `storageId`
Param: `copysetId`
Request:
```
{
  "tags"?: string[]
}
```
Response data: `Copyset`

### POST /api/v1/storages/:storageId/copysets
Param: `storageId`
Request:
```
{
  "name"?: string,
  "failureDomainA"?: string,
  "failureDomainB"?: string
}
```
Response data: `Copyset`

### POST /api/v1/storages/:storageId/copysets/bulk
Param: `storageId`
Request:
```
{
  "count": int32(required),
  "failureDomainA"?: string,
  "failureDomainB"?: string
}
```
Response data: `{ "copysets": Copyset[] }`

### POST /api/v1/storages/:storageId/copysets/:copysetId/members
Param: `storageId`
Param: `copysetId`
Request:
```
{
  "failureDomain"?: string
}
```
Response data: `PoolMember`

### POST /api/v1/storages/:storageId/copysets/:copysetId/members/mark-lost
Param: `storageId`
Param: `copysetId`
Request:
```
{
  "blockVolumeId": string(required),
  "force"?: bool
}
```
Response data: `PoolMember`

### DELETE /api/v1/storages/:storageId/members/:blockVolumeId
Param: `storageId`
Param: `blockVolumeId`
Response data: `{ "id": string }`

### POST /api/v1/storages/backfill-fingerprints
Response data: `{ "scanned": int32, "updated": int32, "failures": BackfillFailure[], "hasMore": bool }`

### Storage Type
```
{
  "id": int64,
  "uuid": string,
  "account": Ref,
  "regionInfo": Ref,
  "name": string,
  "description"?: string,
  "storageType": string,
  "providerType": string,
  "endpoint": string,
  "region"?: string,
  "bucket"?: string,
  "base"?: string,
  "physicalFingerprint"?: string,
  "blockRegion"?: string,
  "blockSize"?: int32,
  "vmdiskDedup": bool,
  "vmdiskTuning": VMDiskTuning,
  "directAccess"?: bool,
  "isActive": bool,
  "createdAt": RFC3339,
  "updatedAt": RFC3339
}
```

---

## Volumes

### POST /api/v1/volumes/create
Request:
```
{
  "accountId": int64(required),
  "storageId": int64(required),
  "name": string(required),
  "description"?: string,
  "volumeType": string(required),
  "encryption"?: bool,
  "encryptionKey"?: string,
  "retention"?: VolumeRetentionPolicy,
  "versioning"?: VolumeVersioningPolicy,
  "compaction"?: string,
  "strictSnapshot"?: bool,
  "quotaLimit"?: int64,
  "metadataClusterId"?: int64,
  "metadataClusterUuid"?: string
}
```
Response data: `{ "id": int64, "encryptionKey?": string }`

### GET /api/v1/volumes/list
Query: `accountId=int64(required)`, `regionId=int64`, `metadataClusterId=int64`, `storageId=int64`, `volumeType=string`, `locked=bool`, `isActive=bool`, `page=int(default 1)`, `limit=int(default 10)`
Response data: `{ "items": Volume[], "pagination": PaginationMeta }`

### GET /api/v1/volumes/:volumeId
Param: `volumeId`
Response data: `Volume`

### PUT /api/v1/volumes/:volumeId
Param: `volumeId`
Request:
```
{
  "description"?: string,
  "retention"?: VolumeRetentionPolicy,
  "versioning"?: VolumeVersioningPolicy,
  "compaction"?: string,
  "strictSnapshot"?: bool
}
```
Response data: `{ "id": int64 }`

### POST /api/v1/volumes/:volumeId/lock
Param: `volumeId`
Response data: `{ "id": int64 }`

### POST /api/v1/volumes/:volumeId/unlock
Param: `volumeId`
Response data: `{ "id": int64 }`

### POST /api/v1/volumes/:volumeId/move-cluster
Param: `volumeId`
Request:
```
{
  "targetClusterId"?: int64,
  "targetClusterUuid"?: string
}
```
Response data: `{ "id": int64, "sourceClusterId": int64, "targetClusterId": int64, "handoverUntil": int64 }`

### POST /api/v1/volumes/:volumeId/deactivate
Param: `volumeId`
Request:
```
{
  "isCleanupMetaEnabled"?: bool,
  "isCleanupStorageEnabled"?: bool,
  "isCleanupVaultEnabled"?: bool
}
```
Response data: `{ "id": int64 }`

### POST /api/v1/volumes/:volumeId/activate
Param: `volumeId`
Response data: `{ "id": int64 }`

### POST /api/v1/volumes/:volumeId/api-keys/generate
Param: `volumeId`
Request:
```
{
  "userId": int64(required),
  "name"?: string
}
```
Response data: `{ "apiKey": string, "apiSecret": string, "evictedApiKeys?": string[] }`

### GET /api/v1/volumes/:volumeId/api-keys
Param: `volumeId`
Response data: `{ "keys": VolumeApiKey[] }`

### POST /api/v1/volumes/:volumeId/api-keys/revoke
Param: `volumeId`
Request:
```
{
  "apiKey": string(required)
}
```

### POST /api/v1/volumes/:volumeId/api-keys/revoke-by-user
Param: `volumeId`
Request:
```
{
  "userId": int64(required)
}
```

### POST /api/v1/volumes/:volumeId/stt-key/generate
Param: `volumeId`
Request:
```
{
  "userId"?: int64,
  "expirySeconds": int64(required)
}
```
Response data: `{ "apiKey": string, "apiSecret": string, "expiresAt": string }`

### PUT /api/v1/volumes/:volumeId/quota
Param: `volumeId`
Request:
```
{
  "quotaLimit": int64(required)
}
```
Response data: `{ "id": int64 }`

### GET /api/v1/volumes/:volumeId/copyset-config
Param: `volumeId`
Response data: `VolumeBlockPlacementConfig`

### PUT /api/v1/volumes/:volumeId/copyset-config
Param: `volumeId`
Request:
```
{
  "targetCopysetCount": int32(required)
}
```
Response data: `VolumeBlockPlacementResizeResult`

### GET /api/v1/volumes/:volumeId/stats
Param: `volumeId`
Response data: `{ "volumeId": string, "liveVolume": int64, "totalVolume": int64, "pendingVolume": int64, "liveInactiveVolume": int64 }`

### GET /api/v1/volumes/:volumeId/size-history
Param: `volumeId`
Query: `from=string`, `to=string`
Response data: `{ "points": VolumeSizePoint[] }`

### POST /api/v1/volumes/:volumeId/forks/create
Param: `volumeId`
Request:
```
{
  "name": string(required),
  "parentName"?: string,
  "asOf"?: int64,
  "volumeType"?: string
}
```
Response data: `Fork`

### GET /api/v1/volumes/:volumeId/exclusive-grants
Param: `volumeId`
Query: `limit=int(default 200)`
Response data: `ExclusiveGrantsResponse`

### GET /api/v1/volumes/:volumeId/forks
Param: `volumeId`
Query: `volumeType=string`, `includeInactive=bool(default false)`
Response data: `Fork[]`

### POST /api/v1/volumes/:volumeId/forks/:forkName/delete
Param: `volumeId`
Param: `forkName`
Request:
```
{
  "force"?: bool,
  "volumeType"?: string
}
```
Response data: `{ "inactivatedFids": int32[] }`

### POST /api/v1/volumes/:volumeId/forks/:forkName/restore
Param: `volumeId`
Param: `forkName`
Request:
```
{
  "volumeType"?: string
}
```
Response data: `Fork`

### Volume Type
```
{
  "id": int64,
  "account": Ref,
  "storage": Ref,
  "region": Ref,
  "metadataCluster"?: Ref,
  "name": string,
  "description"?: string,
  "volumeType": string,
  "storageType"?: string,
  "encryption": bool,
  "quotaLimit": int64,
  "liveVolume": int64,
  "totalVolume": int64,
  "pendingVolume": int64,
  "liveInactiveVolume": int64,
  "locked": bool,
  "retention": VolumeRetentionPolicy,
  "versioning": VolumeVersioningPolicy,
  "compaction": string,
  "strictSnapshot": bool,
  "isActive": bool,
  "isCleanupMetaEnabled": bool,
  "isCleanupStorageEnabled": bool,
  "isCleanupVaultEnabled": bool,
  "createdAt": RFC3339,
  "updatedAt": RFC3339
}
```

---

## VolumeForkTrees

### GET /api/v1/volumes/:volumeId/forks/:forkName/tree
Param: `volumeId`
Param: `forkName`
Query: `path=string`, `asOf=int64`, `cursor=string`, `limit=int(default 20)`, `sort=string`, `kind=string`
Response data: `{ "items": ForkTreeEntry[], "nextCursor": string|null }`

### ForkTreeEntry Type
```
{
  "inode": int64,
  "name": string,
  "kind": string,
  "size": int64,
  "mtime": int64,
  "ctime": int64,
  "creatorId"?: int64,
  "updaterId"?: int64
}
```

---

## VolumeForkEntries

### GET /api/v1/volumes/:volumeId/forks/:forkName/entry
Param: `volumeId`
Param: `forkName`
Query: `path=string`, `inode=int64`, `asOf=int64`
Response data: `ForkEntryDetail`

### GET /api/v1/volumes/:volumeId/forks/:forkName/entry/versions
Param: `volumeId`
Param: `forkName`
Query: `path=string`, `cursor=int64`, `limit=int(default 20)`
Response data: `{ "items": ForkEntryVersion[], "nextCursor": int64|null }`

### ForkEntryDetail Type
```
{
  "inode": int64,
  "path": string,
  "name": string,
  "kind": string,
  "size": int64,
  "mtime": int64,
  "ctime": int64,
  "generation": int64,
  "owner"?: string,
  "mode"?: int32,
  "xattrs"?: object,
  "creatorId"?: int64,
  "updaterId"?: int64
}
```

---

## VolumeForkSearches

### GET /api/v1/volumes/:volumeId/forks/:forkName/search
Param: `volumeId`
Param: `forkName`
Query: `q=string`, `path=string`, `asOf=int64`, `exact=bool`, `cursor=string`, `limit=int(default 20)`, `kind=string`
Response data: `{ "items": ForkTreeMatch[], "nextCursor": string|null }`

### ForkTreeMatch Type
```
{
  "path": string,
  "inode": int64,
  "kind": string,
  "size": int64,
  "mtime": int64
}
```

---

## VmDisks

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/summary
Param: `volumeId`
Param: `forkName`
Response data: `VmDiskSummary`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/disks
Param: `volumeId`
Param: `forkName`
Query: `kind=string`, `after=string`, `limit=int`
Response data: `VmDiskPage`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/disks/:diskId
Param: `volumeId`
Param: `forkName`
Param: `diskId`
Response data: `VmDisk`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/disks
Param: `volumeId`
Param: `forkName`
Request:
```
{
  "size": string(required),
  "kind": string(required),
  "name"?: string,
  "opKey"?: string
}
```
Response data: `VmDisk`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/disks/:diskId/delete
Param: `volumeId`
Param: `forkName`
Param: `diskId`
Request:
```
{
  "force"?: bool,
  "opKey"?: string
}
```

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/disks/:diskId/lock
Param: `volumeId`
Param: `forkName`
Param: `diskId`
Request:
```
{
  "opKey"?: string
}
```

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/disks/:diskId/unlock
Param: `volumeId`
Param: `forkName`
Param: `diskId`
Request:
```
{
  "opKey"?: string
}
```

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/disks/:diskId/grow
Param: `volumeId`
Param: `forkName`
Param: `diskId`
Request:
```
{
  "newSize": string(required),
  "opKey"?: string
}
```
Response data: `VmDiskGrown`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/versions
Param: `volumeId`
Param: `forkName`
Query: `disk=string`, `parent=string`, `state=string`, `after=string`, `limit=int`
Response data: `VmDiskVersionPage`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/versions/:versionId
Param: `volumeId`
Param: `forkName`
Param: `versionId`
Response data: `VmDiskVersion`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/versions/:versionId/children
Param: `volumeId`
Param: `forkName`
Param: `versionId`
Query: `after=string`, `limit=int`
Response data: `VmDiskVersionPage`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/versions/:versionId/checkpoint
Param: `volumeId`
Param: `forkName`
Param: `versionId`
Response data: `VmDiskCheckpoint`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/versions/:versionId/clone
Param: `volumeId`
Param: `forkName`
Param: `versionId`
Request:
```
{
  "count": int32(required),
  "kind"?: string,
  "mode"?: string,
  "minSize"?: string,
  "opKey"?: string
}
```
Response data: `VmDiskClonePage`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/refs
Param: `volumeId`
Param: `forkName`
Query: `prefix=string`, `version=string`, `after=string`, `limit=int`
Response data: `VmDiskRefPage`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/refs/resolve
Param: `volumeId`
Param: `forkName`
Query: `name=string(required)`
Response data: `VmDiskResolvedRef`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/refs
Param: `volumeId`
Param: `forkName`
Request:
```
{
  "name": string(required),
  "versionId": string(required),
  "fixed"?: bool,
  "opKey"?: string
}
```
Response data: `VmDiskRef`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/refs/move
Param: `volumeId`
Param: `forkName`
Request:
```
{
  "name": string(required),
  "expectVersionId": string(required),
  "newVersionId": string(required),
  "opKey"?: string
}
```
Response data: `VmDiskRef`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/refs/delete
Param: `volumeId`
Param: `forkName`
Request:
```
{
  "name": string(required),
  "expectVersionId"?: string,
  "opKey"?: string
}
```

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/groups
Param: `volumeId`
Param: `forkName`
Query: `after=string`, `limit=int`
Response data: `VmDiskGroupPage`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/groups/delete
Param: `volumeId`
Param: `forkName`
Request:
```
{
  "name": string(required),
  "confirm": bool(required),
  "opKey"?: string
}
```
Response data: `VmDiskRefPage`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/sessions
Param: `volumeId`
Param: `forkName`
Query: `state=string`, `host=string`, `disk=string`, `after=string`, `limit=int`
Response data: `VmDiskSessionPage`

### GET /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/sessions/:sessionId
Param: `volumeId`
Param: `forkName`
Param: `sessionId`
Response data: `VmDiskSession`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/sessions/:sessionId/detach
Param: `volumeId`
Param: `forkName`
Param: `sessionId`
Request:
```
{
  "epoch"?: string
}
```
Response data: `VmDiskSession`

### POST /api/v1/volumes/:volumeId/forks/:forkName/vmdisk/sessions/:sessionId/discard
Param: `volumeId`
Param: `forkName`
Param: `sessionId`
Request:
```
{
  "epoch"?: string
}
```
Response data: `VmDiskSession`

---

## VmDiskHosts

### POST /api/v1/volumes/:volumeId/vmdisk/hosts
Param: `volumeId`
Request:
```
{
  "name"?: string
}
```
Response data: `VmDiskHostKey`

### GET /api/v1/volumes/:volumeId/vmdisk/hosts
Param: `volumeId`
Response data: `{ "hosts": VmDiskHost[] }`

### POST /api/v1/volumes/:volumeId/vmdisk/hosts/:hostId/revoke
Param: `volumeId`
Param: `hostId`

---

## AuditLogs

### GET /api/v1/audit-logs/list
Query: `accountId=int64(required)`, `regionId=int64`, `metadataClusterId=int64`, `cursor=int64`, `limit=int(default 20)`, `subject=string`, `createdBy=string`
Response data: `{ "items": AuditLog[], "nextCursor": int64|null }`

### AuditLog Type
```
{
  "id": int64,
  "title": string,
  "description"?: string,
  "subject"?: string,
  "success": bool,
  "data"?: object,
  "createdBy"?: string,
  "node"?: string,
  "accountId"?: int64,
  "regionId"?: int64,
  "metadataClusterId"?: int64,
  "createdAt"?: RFC3339,
  "updatedAt"?: RFC3339
}
```

---

## RegionAuditLogs

### GET /api/v1/regions/:regionId/audit-logs/list
Param: `regionId`
Query: `metadataClusterId=int64`, `cursor=int64`, `limit=int(default 20)`, `subject=string`, `node=string`
Response data: `{ "items": AuditLog[], "nextCursor": int64|null }`

---

## ServiceNodes

### GET /api/v1/regions/:regionId/nodes
Param: `regionId`
Query: `serviceType=string`, `status=string`, `inactiveHours=int`, `metadataClusterId=int64`
Response data: `ServiceNode[]`

### GET /api/v1/regions/:regionId/nodes/:nodeId/stats
Param: `regionId`
Param: `nodeId`
Response data: `string`

### GET /api/v1/regions/:regionId/nodes/:nodeId/stats/history
Param: `regionId`
Param: `nodeId`
Response data: `{ "intervalMs": int64, "samples": NodeStatsSample[] }`

### ServiceNode Type
```
{
  "id": int64,
  "regionId": int64,
  "metadataClusterId"?: int64,
  "serviceType": string,
  "nodeId": string,
  "advertiseAddr": string,
  "rpcAddr"?: string,
  "addrs"?: NodeAddress[],
  "metadata"?: object,
  "metricsEndpoint"?: string,
  "instanceId"?: string,
  "instanceInfo"?: object,
  "status": string,
  "lastHeartbeat"?: int64,
  "isActive": bool,
  "memUsage"?: float,
  "sysLoad"?: int,
  "binaryVersion"?: int32
}
```

---

## Nodes

### GET /api/v1/nodes
Query: `accountId=int64(required)`, `serviceType=string`, `status=string`, `inactiveHours=int`
Response data: `ServiceNode[]`

---

## ClientSessions

### GET /api/v1/client-sessions/list
Query: `accountId=int64(required)`, `regionId=int64`, `metadataClusterId=int64`, `volumeId=int64`, `userId=int64`, `clientType=string`, `status=ClientSessionStatus`, `isActive=bool`, `osName=string`, `platform=string`, `search=string`, `page=int(default 1)`, `limit=int(default 20)`
Response data: `{ "items": ClientSession[], "pagination": PaginationMeta }`

### GET /api/v1/client-sessions/:sessionId
Param: `sessionId`
Response data: `ClientSession`

### GET /api/v1/client-sessions/summary
Query: `accountId=int64(required)`, `regionId=int64`, `metadataClusterId=int64`, `volumeId=int64`, `userId=int64`
Response data: `SessionSummary`

### GET /api/v1/client-sessions/:sessionId/mount-report
Param: `sessionId`
Response data: `MountReportResponse`

### GET /api/v1/client-sessions/:sessionId/support-bundle
Param: `sessionId`
Response data: `SupportBundle`

### ClientSession Type
```
{
  "id": int64,
  "account": Ref,
  "region": Ref,
  "metadataCluster"?: Ref,
  "volume": VolumeRef,
  "user"?: Ref,
  "clientType": string,
  "osName": string,
  "osVersion"?: string,
  "appVersion"?: string,
  "hostname"?: string,
  "ipAddr": string,
  "mountMode"?: string,
  "mountPath"?: string,
  "forkName"?: string,
  "isTemporaryFork": bool,
  "metadata"?: object,
  "metrics"?: object,
  "status": ClientSessionStatus,
  "lastHeartbeat"?: int64,
  "connectedAt"?: int64,
  "disconnectedAt"?: int64,
  "isActive": bool
}
```

---

## Discover

### GET /api/v1/discover/meta
Query: `accessKeyId=string(required)`
Response data: `DiscoverMetaResponse`

### GET /api/v1/discover/metrics-targets
Response data: `MetricsTarget[]`

### MetricsTarget Type
```
{
  "targets": string[],
  "labels": object
}
```

---

## Metrics

### POST /api/v1/metrics/token
Request:
```
{
  "expirySeconds": int64(required)
}
```
Response data: `MetricsTokenResponse`

---

## Dashboard

### GET /api/v1/dashboard/stats
Query: `accountId=int64(required)`
Response data: `DashboardStats`

---

## License

### GET /api/v1/license
Response data: `LicenseDetails`

### GET /api/v1/license/terms
Response data: `LicenseTerms`

### POST /api/v1/license/load
Request:
```
{
  "payloads": string[](required)
}
```
Response data: `LicenseLoadResult`

### GET /api/v1/license/list
Response data: `LicenseList`

### LicenseDetails Type
```
{
  "licenseId": string,
  "licensee": string,
  "contact": string,
  "licenseType": string,
  "issuedAt": string,
  "expiresAt": string,
  "gracePeriodDays": int,
  "expiredAccessDays": int,
  "maxNodes": int64,
  "maxVolumes": int64,
  "maxUsers": int64,
  "maxAccounts": int64,
  "maxRegions": int64,
  "maxStorageBytes": int64,
  "status": LicenseStatus,
  "daysRemaining": int,
  "graceEndsAt": string,
  "graceDaysLeft": int,
  "expiredAccessEndsAt": string,
  "expiredAccessDaysLeft": int,
  "quota": LicenseQuota,
  "distribution"?: string,
  "distributionRef"?: string[],
  "deployment"?: string,
  "domains"?: string[],
  "unlimitedStorage"?: bool
}
```

---

## Alerts

### GET /api/v1/alerts/list
Query: `active=bool(default true)`, `accountId=int64`, `regionId=int64`, `severity=int`, `category=string`, `since=string`, `page=int(default 1)`, `limit=int(default 20)`
Response data: `{ "items": ServiceAlert[], "pagination": PaginationMeta }`
Error 400: A filter value is not valid. The message names the parameter (`accountId`, `regionId`, `severity` or `since`). The server does not ignore a filter value that it cannot read.
Error 400: `severity` must be 0 (info), 1 (warning) or 2 (critical).
Error 400: `since` must be an RFC 3339 time that is not before 1970-01-01T00:00:00Z. A time in the future is valid.

### GET /api/v1/alerts/count
Response data: `AlertCountResponse`

### POST /api/v1/alerts/:alertId/resolve
Param: `alertId`
Response data: `{ "alertId": string }`

### ServiceAlert Type
```
{
  "id": int64,
  "alertId": string,
  "source": string,
  "nodeId": string,
  "severity": int,
  "category": string,
  "title": string,
  "description"?: string,
  "region"?: Ref,
  "account"?: Ref,
  "eventTime": RFC3339,
  "resolvedAt"?: RFC3339,
  "createdAt"?: RFC3339
}
```

---

## RegionAlerts

### GET /api/v1/regions/:regionId/alerts/list
Param: `regionId`
Query: `active=bool(default true)`, `severity=int`, `category=string`, `nodeId=string`, `metadataClusterId=int64`, `since=string`, `page=int(default 1)`, `limit=int(default 20)`
Response data: `{ "items": RegionAlert[], "pagination": PaginationMeta }`
Error 400: A filter value is not valid (`severity`, `metadataClusterId` or `since`). The server does not ignore a filter value that it cannot read.
Error 400: `severity` must be 0 (info), 1 (warning) or 2 (critical).
Error 400: `since` must be an RFC 3339 time that is not before 1970-01-01T00:00:00Z. A time in the future is valid.

### GET /api/v1/regions/:regionId/alerts/count
Param: `regionId`
Query: `metadataClusterId=int64`
Response data: `AlertCountResponse`

### POST /api/v1/regions/:regionId/alerts/:alertId/resolve
Param: `regionId`
Param: `alertId`
Response data: `{ "alertId": string }`

### RegionAlert Type
```
{
  "id": int64,
  "alertId": string,
  "source": string,
  "nodeId": string,
  "metadataClusterId"?: int64,
  "severity": int,
  "category": string,
  "title": string,
  "description"?: string,
  "eventTime": RFC3339,
  "resolvedAt"?: RFC3339,
  "createdAt"?: RFC3339
}
```

---

## GCWorkerEvents

### GET /api/v1/regions/:regionId/gc-worker-events/list
Param: `regionId`
Query: `nodeId=string`, `goal=string`, `sid=int64`, `metadataClusterId=int64`, `since=string`, `page=int(default 1)`, `limit=int(default 20)`
Response data: `{ "items": GCWorkerEvent[], "pagination": PaginationMeta }`
Error 400: A filter value is not valid (`sid`, `metadataClusterId` or `since`). The server does not ignore a filter value that it cannot read.
Error 400: `since` must be an RFC 3339 time that is not before 1970-01-01T00:00:00Z. A time in the future is valid.

### GET /api/v1/regions/:regionId/gc-worker-events/histogram
Param: `regionId`
Query: `nodeId=string`, `goal=string`, `sid=int64`, `metadataClusterId=int64`, `since=string`, `bucketSeconds=int64(default 900)`
Response data: `GCWorkerEventHistogramResponse`
Error 400: A filter value is not valid (`sid`, `metadataClusterId`, `bucketSeconds` or `since`). The server does not ignore a filter value that it cannot read.
Error 400: `since` must be an RFC 3339 time that is not before 1970-01-01T00:00:00Z. A time in the future is valid.

### GET /api/v1/regions/:regionId/gc-worker-events/goals
Param: `regionId`
Query: `nodeId=string`
Response data: `GCWorkerEventGoalsResponse`

### GCWorkerEvent Type
```
{
  "id": int64,
  "nodeId": string,
  "metadataClusterId"?: int64,
  "goal": string,
  "sid"?: int64,
  "subject"?: string,
  "ops": object,
  "durationMs": int64,
  "eventTime": RFC3339,
  "createdAt"?: RFC3339
}
```

---

## Vault

### POST /api/v1/vault/resync

---

## Types

### AlertCountResponse Type
```
{
  "active": int64,
  "recent": int64,
  "infoCount": int64,
  "warningCount": int64,
  "criticalCount": int64,
  "asOf": RFC3339
}
```

### BackfillFailure Type
```
{
  "shardId": int64,
  "error": string
}
```

### BlockVolume Type
```
{
  "id": string,
  "name"?: string,
  "shardId": int64,
  "isActive": bool,
  "createdAt": RFC3339,
  "updatedAt": RFC3339,
  "memberState"?: string,
  "copysetId"?: string
}
```

### CompatibleStorage Type
```
{
  "id": int64,
  "uuid": string,
  "name": string,
  "storageType": string,
  "providerType": string,
  "volumes": CompatibleVolume[]
}
```

### CompatibleVolume Type
```
{
  "id": string,
  "name": string
}
```

### Copyset Type
```
{
  "id": string,
  "storageId": string,
  "name": string,
  "state": CopysetState,
  "memberA"?: string,
  "memberB"?: string,
  "drainStartedAt"?: RFC3339,
  "syncedAt"?: RFC3339,
  "retiredAt"?: RFC3339,
  "pendingSyncJobsA"?: int32,
  "pendingSyncJobsB"?: int32,
  "pendingSyncJobsObservedAt"?: RFC3339,
  "volumeCount": int64,
  "drainInitiatedBy"?: int64,
  "tags": string[]
}
```

### DashboardStats Type
```
{
  "userCount": int64,
  "volumeCount": int64,
  "regionCount": int64,
  "storageCount": int64,
  "totalVolumeUsed": int64,
  "totalQuotaLimit": int64,
  "activeSessionCount": int64,
  "regionBreakdown": RegionVolumeMetrics[]
}
```

### DashboardUser Type
```
{
  "id": string,
  "name": string,
  "email"?: string,
  "role": string,
  "username"?: string,
  "accountId"?: int64,
  "userId"?: int64,
  "volumeId"?: int64,
  "exp"?: int64
}
```

### DiscoverEndpoint Type
```
{
  "nodeId": string,
  "status": string,
  "public"?: DiscoverEndpointAddr[],
  "private"?: DiscoverEndpointAddr[]
}
```

### DiscoverEndpointAddr Type
```
{
  "tcp": string,
  "udp"?: string,
  "family": int
}
```

### DiscoverMetaResponse Type
```
{
  "regionId": int64,
  "region": string,
  "endpoints": DiscoverEndpoint[]
}
```

### ExclusiveGrant Type
```
{
  "sessionId": string,
  "sessionName": string,
  "fork": string,
  "holderIp": string,
  "path": string,
  "scopeInode": string,
  "kind": string,
  "state": string,
  "role": string,
  "durability": string,
  "takeOverText": string,
  "sinceUnixMs": int64,
  "holderEpoch": uint64,
  "windowSeconds": int32,
  "standbyPosition": int32,
  "live"?: bool,
  "lastRenewAgeMs"?: int64,
  "lastSeenAgeMs"?: int64,
  "fencedSinceUnixMs"?: int64,
  "failoverGraceMs"?: int64
}
```

### ExclusiveGrantsResponse Type
```
{
  "volumeId": int64,
  "grants": ExclusiveGrant[],
  "ownerReachable": bool,
  "truncated": bool
}
```

### Fork Type
```
{
  "fid": int32,
  "name": string,
  "parentFid": int32,
  "parentName": string,
  "snapshotTs": int64,
  "createdBy"?: int64,
  "createdAt": int64,
  "childrenCount": int32,
  "inactive"?: bool,
  "inactiveAt"?: int64,
  "status": string,
  "size": int64
}
```

### ForkEntryVersion Type
```
{
  "generation": int64,
  "size": int64,
  "mtime": int64,
  "updaterId"?: int64,
  "contentHash"?: string
}
```

### GCWorkerEventBucket Type
```
{
  "bucketStart": RFC3339,
  "goal": string,
  "count": int64
}
```

### GCWorkerEventGoalsResponse Type
```
{
  "goals": string[]
}
```

### GCWorkerEventHistogramResponse Type
```
{
  "buckets": GCWorkerEventBucket[]
}
```

### LicenseList Type
```
{
  "items": LicenseRecord[]
}
```

### LicenseLoadResult Type
```
{
  "loaded": int,
  "ignored": int
}
```

### LicenseQuota Type
```
{
  "state": LicenseQuotaState,
  "liveVolume": int64,
  "totalVolume": int64,
  "generation": int64,
  "lastTransitionAtMs": int64
}
```

### LicenseRecord Type
```
{
  "key": string,
  "licensee": string,
  "status": LicenseStatus,
  "issuedAt": string,
  "expiresAt": string,
  "maxStorageBytes": int64,
  "insertedAt": RFC3339
}
```

### LicenseTerms Type
```
{
  "terms": string
}
```

### MetricsTokenResponse Type
```
{
  "token": string
}
```

### MountDetails Type
```
{
  "command"?: string,
  "mountPoint"?: string,
  "args"?: string[],
  "truncated"?: bool,
  "mountOptions"?: string[],
  "flags"?: MountFlag[],
  "additionalSettings"?: MountSetting[]
}
```

### MountFlag Type
```
{
  "name": string,
  "value": string,
  "source"?: string
}
```

### MountReportResponse Type
```
{
  "mount"?: MountDetails,
  "lastHeartbeat"?: int64,
  "ageSeconds"?: int64
}
```

### MountSetting Type
```
{
  "label": string,
  "value": string
}
```

### MoveVolumeFailure Type
```
{
  "volumeId": string,
  "error": string
}
```

### NodeAddress Type
```
{
  "family": int,
  "scope": string,
  "advertise": string,
  "rpc"?: string
}
```

### NodeStatsSample Type
```
{
  "timestampMs": int64,
  "intervalMs": int64,
  "loadAvg1": float,
  "loadAvg5": float,
  "loadAvg15": float,
  "memUsage": float,
  "readIops": float,
  "writeIops": float,
  "netRxBytesPerSec": float,
  "netTxBytesPerSec": float,
  "processCount": int,
  "diskUsedBytes"?: int64,
  "diskTotalBytes"?: int64,
  "dbLatency1mUs"?: float,
  "dbLatency5mUs"?: float,
  "dbLatency15mUs"?: float,
  "dbQueriesPerSec"?: float,
  "dbConnsInUse"?: int,
  "dbConnsMax"?: int,
  "dbConnsIdle"?: int,
  "dbConnsFree"?: int,
  "dbConnsInUse1m"?: float,
  "dbConnsInUse5m"?: float,
  "dbConnsInUse15m"?: float,
  "dbPingAvgUs"?: float,
  "dbPingMinUs"?: float,
  "dbPingMaxUs"?: float,
  "dbPingStdDevUs"?: float,
  "dbDispatchOutstanding"?: int64,
  "dbDispatchLaneCap"?: int
}
```

### PoolMember Type
```
{
  "id": string,
  "name": string,
  "regionId": int64,
  "memberState": string,
  "failureDomain"?: string
}
```

### Ref Type
```
{
  "id": int64,
  "name": string
}
```

### RegionVolumeMetrics Type
```
{
  "regionId": int64,
  "regionName": string,
  "volumeCount": int64,
  "totalVolumeUsed": int64,
  "totalQuotaLimit": int64
}
```

### RetentionPolicy Type
```
{
  "clientSessionDays"?: int32
}
```

### SessionSummary Type
```
{
  "byStatus": SessionSummaryStatusEntry[],
  "byPlatform": SessionSummaryFacet[],
  "byOsName": SessionSummaryFacet[],
  "regionCount": int64,
  "volumeCount": int64,
  "hostCount": int64,
  "degradedCount": int64
}
```

### SessionSummaryFacet Type
```
{
  "label": string,
  "count": int64
}
```

### SessionSummaryStatusEntry Type
```
{
  "clientType": string,
  "status": string,
  "count": int64
}
```

### SupportBundle Type
```
{
  "session": ClientSession,
  "mountReport": MountReportResponse,
  "serverTime": int64
}
```

### UserLite Type
```
{
  "id": int64,
  "username": string,
  "name": string
}
```

### VMDiskTuning Type
```
{
  "ioTimeoutS": int,
  "probeWidth": int,
  "readAheadBlocks": int,
  "readAheadMib": int
}
```

### VMDiskTuningInput Type
```
{
  "ioTimeoutS"?: int,
  "probeWidth"?: int,
  "readAheadBlocks"?: int,
  "readAheadMib"?: int
}
```

### VmDisk Type
```
{
  "id": string,
  "generation": string,
  "size": string,
  "headVersion": string,
  "kind": string
}
```

### VmDiskCheckpoint Type
```
{
  "compat": string,
  "durability": string,
  "version": string,
  "disk": string,
  "bytes": string,
  "plainBytes": string,
  "parts": int64,
  "fullyDurable": bool
}
```

### VmDiskClone Type
```
{
  "disk"?: VmDisk,
  "session"?: VmDiskSession,
  "error"?: string
}
```

### VmDiskClonePage Type
```
{
  "items": VmDiskClone[],
  "next": string
}
```

### VmDiskCount Type
```
{
  "name": string,
  "count": int64
}
```

### VmDiskGroup Type
```
{
  "name": string,
  "endpoints": VmDiskGroupEndpoint[],
  "complete": bool,
  "restoring": bool
}
```

### VmDiskGroupEndpoint Type
```
{
  "endpoint": string,
  "ref": string,
  "durability": string,
  "version": string,
  "disk": string,
  "creatorFork": int64,
  "memory": bool
}
```

### VmDiskGroupPage Type
```
{
  "next": string,
  "items": VmDiskGroup[],
  "truncated": bool
}
```

### VmDiskGrown Type
```
{
  "diskId": string,
  "size": string
}
```

### VmDiskHost Type
```
{
  "hostId": string,
  "name": string,
  "apiKey": string,
  "createdAt": string,
  "revokedAt"?: string
}
```

### VmDiskHostKey Type
```
{
  "hostId": string,
  "apiKey": string,
  "apiSecret": string
}
```

### VmDiskPage Type
```
{
  "items": VmDisk[],
  "next": string
}
```

### VmDiskRef Type
```
{
  "name": string,
  "id": string,
  "version": string,
  "fixed": bool,
  "createdAt": int64,
  "creatorFork": int64
}
```

### VmDiskRefPage Type
```
{
  "items": VmDiskRef[],
  "next": string
}
```

### VmDiskResolvedRef Type
```
{
  "ref": VmDiskRef,
  "version": VmDiskVersion
}
```

### VmDiskSession Type
```
{
  "id": string,
  "disk": string,
  "base": string,
  "host": string,
  "epoch": string,
  "mode": string,
  "state": string,
  "readOnly": bool,
  "createdAt": int64,
  "updatedAt": int64
}
```

### VmDiskSessionCount Type
```
{
  "state": string,
  "mode": string,
  "count": int64
}
```

### VmDiskSessionPage Type
```
{
  "items": VmDiskSession[],
  "next": string
}
```

### VmDiskSummary Type
```
{
  "disks": VmDiskCount[],
  "versions": VmDiskCount[],
  "sessions": VmDiskSessionCount[],
  "chunks": VmDiskCount[],
  "packs": VmDiskCount[],
  "liveLogicalBytes": string,
  "livePhysicalBytes": string,
  "packBytes": string,
  "packLiveBytes": string,
  "deadBytes": string,
  "deadShare": float,
  "dedupRatio": float
}
```

### VmDiskVersion Type
```
{
  "id": string,
  "parent": string,
  "disk": string,
  "size": string,
  "logicalBytes": string,
  "physicalBytes": string,
  "createdAt": int64,
  "pins": int64,
  "state": string,
  "flattened": bool,
  "delta": bool
}
```

### VmDiskVersionPage Type
```
{
  "items": VmDiskVersion[],
  "next": string
}
```

### VolumeApiKey Type
```
{
  "apiKey": string,
  "name"?: string,
  "createdAt"?: RFC3339,
  "lastUsedAt"?: RFC3339
}
```

### VolumeBlockPlacementConfig Type
```
{
  "id": int64,
  "targetCopysetCount": int32,
  "currentEpoch": int64,
  "copysetIds": string[]
}
```

### VolumeBlockPlacementResizeResult Type
```
{
  "id": int64,
  "targetCopysetCount": int32,
  "copysetCountBefore": int32,
  "copysetsAdded": int32,
  "copysetsRemoved": int32,
  "copysetCountAfter": int32,
  "epoch": int64,
  "partial": bool,
  "reason"?: string
}
```

### VolumeRef Type
```
{
  "id": int64,
  "name": string,
  "type"?: string
}
```

### VolumeRetentionPolicy Type
```
{
  "dataDays"?: int32,
  "graceDays"?: int32,
  "forkGraceDays"?: int32,
  "eventLogDays"?: int32
}
```

### VolumeSizePoint Type
```
{
  "bucketEnd": RFC3339,
  "liveVolume": int64,
  "totalVolume": int64,
  "pendingVolume": int64,
  "liveInactiveVolume": int64
}
```

### VolumeVersioningPolicy Type
```
{
  "contentWindowSeconds"?: int32
}
```

---

## JWT Construction

```
Header:  { "alg": "ML-DSA-44", "typ": "JWT", "kid": "<kfp>" }
Payload: {
  "sub": "mountos:provider",
  "aud": ["mountos/appserv"],
  "iat": unix_now,
  "nbf": unix_now,
  "exp": unix_now + 3600,
  "jti": "<nanosecond_timestamp_string>",
  "scope": "service",
  "kfp": "<hex(sha256(ml_dsa_44_public_key)[:16])>"
}
Signature: ML-DSA-44 sign(header.payload, privateKey), base64url without padding
```

Key format: "mldsa44:" followed by the standard base64 of the 32-byte ML-DSA-44 seed (FIPS 204, empty context, deterministic signature).

## PaginationMeta Type
```
{ "page": int, "limit": int, "total": int64, "totalPages": int64 }
```
