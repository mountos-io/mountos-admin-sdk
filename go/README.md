# mountOS Admin SDK for Go

Go SDK for [mountOS](https://mountos.io), a cross-platform, forkable, time-traveling distributed filesystem over object storage. Automate accounts, users, volumes, forks, quotas, and audit logs. Zero external dependencies, pure stdlib.

## Install

```bash
go get github.com/mountos-io/mountos-admin-sdk/go
```

## Usage

```go
package main

import (
  "context"
  "fmt"
  "log"

  sdk "github.com/mountos-io/mountos-admin-sdk/go"
)

func main() {
  client, err := sdk.NewClient(sdk.Config{
    BaseURL:    "https://appserv.example.com",
    PrivateKey: "mldsa44:<base64 seed>",
  })
  if err != nil {
    log.Fatal(err)
  }

  ctx := context.Background()

  // Accounts
  acct, err := client.Accounts.Create(ctx, &sdk.CreateAccountRequest{Name: "Acme"})
  if err != nil {
    log.Fatal(err)
  }
  fmt.Println("Created account:", acct.ID)

  list, _ := client.Accounts.List(ctx, &sdk.ListOptions{Page: 1, Limit: 10})
  fmt.Println("Total accounts:", list.Pagination.Total)

  account, _ := client.Accounts.Get(ctx, acct.ID)
  fmt.Println("Account name:", account.Name)

  _, _ = client.Accounts.Edit(ctx, acct.ID, &sdk.EditAccountRequest{Name: "Acme Corp"})
  _, _ = client.Accounts.Lock(ctx, acct.ID)
  _, _ = client.Accounts.Unlock(ctx, acct.ID)
  _, _ = client.Accounts.Deactivate(ctx, acct.ID)

  // Users
  user, _ := client.Users.Add(ctx, &sdk.AddUserRequest{
    AccountID: acct.ID, Email: "a@b.com", Username: "alice",
  })
  users, _ := client.Users.List(ctx, &sdk.UserListOptions{AccountID: acct.ID})
  _ = users
  _, _ = client.Users.Edit(ctx, user.ID, &sdk.EditUserRequest{
    Username: "bob", Email: "b@c.com",
  })

  // Regions
  regionResp, _ := client.Regions.Create(ctx, &sdk.CreateRegionRequest{
    AccountID: acct.ID, Name: "us-east",
  })
  fmt.Println("Region ID:", regionResp.ID)

  // Storages
  storage, _ := client.Storages.Create(ctx, &sdk.CreateStorageRequest{
    AccountID: acct.ID, RegionID: regionResp.ID,
    Name: "prod-s3", StorageType: "object",
    ProviderType: "s3", Endpoint: "https://s3.example.com",
  })
  _ = storage

  // Volumes
  _, _ = client.Volumes.UpdateQuota(ctx, 42, &sdk.UpdateVolumeQuotaRequest{
    QuotaLimit: 1073741824,
  })

  // Audit logs
  logs, _ := client.AuditLogs.List(ctx, &sdk.AuditLogListOptions{
    AccountID: acct.ID, Limit: 20,
  })
  fmt.Println("Audit log entries:", len(logs.Items))
}
```

Build every struct by field name. Each struct starts with a blank `_ struct{}` field, so a positional literal does not compile, and a new field in a minor version never breaks a caller.

## Error Handling

```go
account, err := client.Accounts.Get(ctx, 999)
if err != nil {
  var sdkErr *sdk.Error
  if errors.As(err, &sdkErr) {
    fmt.Println(sdkErr.Message)   // "account not found"
    fmt.Println(sdkErr.Status)    // 404
    fmt.Println(sdkErr.ErrorCode) // 10900
  }
}
```

## Auth

JWT tokens are auto-generated using your ML-DSA-44 private key (`mldsa44:` followed by the base64 of the 32-byte seed; requires Go 1.27) and cached for ~55 minutes (1h TTL with 5min refresh margin). Thread-safe via `sync.Mutex`.

## License

Apache-2.0
