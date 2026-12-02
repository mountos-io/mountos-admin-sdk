// Contract test for the vm_disk resources: ids are decimal strings that keep
// all 64 bits, a list page hands next back as after, and a clone and a ref
// delete send the documented JSON body to the documented route. Host enrolment
// sends its label and revoke names the host in the path.
package sdk_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	sdk "github.com/mountos-io/mountos-admin-sdk/go"
)

const vmdiskBase = "/api/v1/volumes/7/forks/main/vmdisk"

// bigID is above the exact integer range of a JSON number.
const bigID = "18446744073709551615"

type vmdiskRequest struct {
	query  url.Values
	body   map[string]any
	method string
	path   string
}

func vmdiskServer(t *testing.T, data string, got *[]vmdiskRequest) *sdk.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := vmdiskRequest{method: r.Method, path: r.URL.Path, query: r.URL.Query()}
		if raw, _ := io.ReadAll(r.Body); len(raw) > 0 {
			if err := json.Unmarshal(raw, &req.body); err != nil {
				t.Errorf("request body is not JSON: %v", err)
			}
		}
		*got = append(*got, req)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","message":"ok","data":` + data + `}`))
	}))
	t.Cleanup(srv.Close)
	return newTestClient(t, srv.URL)
}

func TestVmDiskListPagesCarryNextAsAfter(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"items":[{"id":"`+bigID+`","generation":"3","size":"1048576","headVersion":"9","kind":"root"}],"next":"`+bigID+`"}`, &got)

	page, err := c.VmDisks.ListDisks(context.Background(), 7, "main", "root", "", 50)
	if err != nil {
		t.Fatalf("ListDisks page 1: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].ID != bigID || page.Next != bigID {
		t.Fatalf("page 1 = %+v, want id and next %s", page, bigID)
	}
	if _, err := c.VmDisks.ListDisks(context.Background(), 7, "main", "root", page.Next, 50); err != nil {
		t.Fatalf("ListDisks page 2: %v", err)
	}
	if got[0].path != vmdiskBase+"/disks" || got[0].method != http.MethodGet {
		t.Errorf("request 1 = %s %s", got[0].method, got[0].path)
	}
	if _, has := got[0].query["after"]; has {
		t.Errorf("page 1 sent after %q, want none", got[0].query["after"])
	}
	if a := got[1].query.Get("after"); a != bigID {
		t.Errorf("page 2 after = %q, want %q", a, bigID)
	}
	if k := got[1].query.Get("kind"); k != "root" {
		t.Errorf("kind = %q, want root", k)
	}
}

func TestVmDiskCloneAndRefWrites(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"items":[{"error":"quota"}],"next":"0"}`, &got)
	ctx := context.Background()

	mode, minSize, key := "ephemeral", "4096", "00112233445566778899aabbccddeeff"
	clones, err := c.VmDisks.CloneVersion(ctx, 7, "main", bigID, &sdk.CloneVmDiskVersionRequest{Count: 2, Mode: &mode, MinSize: &minSize, OpKey: &key})
	if err != nil {
		t.Fatalf("CloneVersion: %v", err)
	}
	if len(clones.Items) != 1 || clones.Items[0].Error == nil || *clones.Items[0].Error != "quota" || clones.Items[0].Disk.ID != "" {
		t.Fatalf("clone items = %+v, want one failed child", clones.Items)
	}
	if got[0].method != http.MethodPost || got[0].path != vmdiskBase+"/versions/"+bigID+"/clone" {
		t.Errorf("clone request = %s %s", got[0].method, got[0].path)
	}
	want := map[string]any{"count": float64(2), "mode": mode, "minSize": minSize, "opKey": key}
	if len(got[0].body) != len(want) {
		t.Errorf("clone body = %v, want %v", got[0].body, want)
	}
	for k, v := range want {
		if got[0].body[k] != v {
			t.Errorf("clone body[%s] = %v, want %v", k, got[0].body[k], v)
		}
	}

	if err := c.VmDisks.DeleteRef(ctx, 7, "main", &sdk.DeleteVmDiskRefRequest{Name: "golden/base"}); err != nil {
		t.Fatalf("DeleteRef: %v", err)
	}
	if got[1].method != http.MethodPost || got[1].path != vmdiskBase+"/refs/delete" {
		t.Errorf("delete request = %s %s", got[1].method, got[1].path)
	}
	if len(got[1].body) != 1 || got[1].body["name"] != "golden/base" {
		t.Errorf("delete body = %v, want only name", got[1].body)
	}
}

func TestVmDiskResolveRefSendsNameAsQuery(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"ref":{"name":"a b/c","id":"1","version":"2","fixed":true,"createdAt":5,"creatorFork":1},"version":{"id":"2","parent":"0","disk":"1","size":"1","logicalBytes":"1","physicalBytes":"1","createdAt":5,"pins":1,"state":"live","flattened":false,"delta":false}}`, &got)

	res, err := c.VmDisks.ResolveRef(context.Background(), 7, "main", "a b/c")
	if err != nil {
		t.Fatalf("ResolveRef: %v", err)
	}
	if res.Ref.Name != "a b/c" || res.Version.State != "live" {
		t.Errorf("resolved = %+v", res)
	}
	if got[0].path != vmdiskBase+"/refs/resolve" || got[0].query.Get("name") != "a b/c" {
		t.Errorf("request path %q query %v, want name in the query", got[0].path, got[0].query)
	}
}

func TestVmDiskHostsEnrolListRevoke(t *testing.T) {
	const hostsBase = "/api/v1/volumes/7/vmdisk/hosts"
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"hostId":"`+bigID+`","apiKey":"K","apiSecret":"S","hosts":[{"hostId":"`+bigID+`","name":"a","apiKey":"K","createdAt":"2026-11-04T00:00:00Z","revokedAt":"2026-11-05T00:00:00Z"},{"hostId":"2","name":"b","apiKey":"L","createdAt":"2026-11-04T00:00:00Z"}]}`, &got)
	ctx := context.Background()

	name := "node-a"
	enrolled, err := c.VmDiskHosts.Enrol(ctx, 7, &sdk.EnrolVmDiskHostRequest{Name: &name})
	if err != nil {
		t.Fatalf("Enrol: %v", err)
	}
	if enrolled.HostID != bigID || enrolled.APIKey != "K" || enrolled.APISecret != "S" {
		t.Errorf("enrol answer = %+v", enrolled)
	}
	if got[0].method != http.MethodPost || got[0].path != hostsBase || len(got[0].body) != 1 || got[0].body["name"] != name {
		t.Errorf("enrol request = %s %s %v", got[0].method, got[0].path, got[0].body)
	}

	list, err := c.VmDiskHosts.List(ctx, 7)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list.Hosts) != 2 || list.Hosts[0].HostID != bigID || list.Hosts[0].RevokedAt == nil || list.Hosts[1].RevokedAt != nil {
		t.Errorf("hosts = %+v", list.Hosts)
	}
	if got[1].method != http.MethodGet || got[1].path != hostsBase {
		t.Errorf("list request = %s %s", got[1].method, got[1].path)
	}

	if err := c.VmDiskHosts.Revoke(ctx, 7, bigID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	if got[2].method != http.MethodPost || got[2].path != hostsBase+"/"+bigID+"/revoke" {
		t.Errorf("revoke request = %s %s", got[2].method, got[2].path)
	}
}

func TestVmDiskSummaryRouteAndShape(t *testing.T) {
	var got []vmdiskRequest
	data := `{"disks":[{"name":"root","count":2}],"versions":[{"name":"live","count":3}],"sessions":[{"state":"attached","mode":"streamed","count":1}],` +
		`"chunks":[],"packs":[{"name":"written","count":4}],"liveLogicalBytes":"` + bigID + `","livePhysicalBytes":"10","packBytes":"40","packLiveBytes":"10","deadBytes":"30","deadShare":0.75,"dedupRatio":2.5}`
	c := vmdiskServer(t, data, &got)

	s, err := c.VmDisks.GetSummary(context.Background(), 7, "main")
	if err != nil {
		t.Fatalf("GetSummary: %v", err)
	}
	if got[0].method != http.MethodGet || got[0].path != vmdiskBase+"/summary" {
		t.Fatalf("request %s %s, want GET %s/summary", got[0].method, got[0].path, vmdiskBase)
	}
	if s.LiveLogicalBytes != bigID || s.DeadShare != 0.75 || s.DedupRatio != 2.5 || len(s.Chunks) != 0 {
		t.Fatalf("summary = %+v, want the 64-bit byte count kept as a string and the ratios as numbers", s)
	}
	if s.Sessions[0].State != "attached" || s.Sessions[0].Mode != "streamed" || s.Sessions[0].Count != 1 || s.Packs[0].Name != "written" || s.Packs[0].Count != 4 {
		t.Fatalf("counts = %+v %+v", s.Sessions, s.Packs)
	}
}

func TestVmDiskCreateDiskPostsSizeAndKind(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"id":"`+bigID+`","generation":"3","size":"1048576","headVersion":"0","kind":"data"}`, &got)

	d, err := c.VmDisks.CreateDisk(context.Background(), 7, "main", &sdk.CreateVmDiskDiskRequest{Size: "1048576", Kind: "data"})
	if err != nil {
		t.Fatalf("CreateDisk: %v", err)
	}
	if d.ID != bigID || d.Kind != "data" {
		t.Fatalf("disk = %+v", d)
	}
	if got[0].method != http.MethodPost || got[0].path != vmdiskBase+"/disks" {
		t.Errorf("request = %s %s", got[0].method, got[0].path)
	}
	if got[0].body["size"] != "1048576" || got[0].body["kind"] != "data" {
		t.Errorf("body = %v, want size as string and kind data", got[0].body)
	}
}

func TestVmDiskGrowDiskPostsNewSize(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"diskId":"`+bigID+`","size":"2097152"}`, &got)

	key := "00112233445566778899aabbccddeeff"
	res, err := c.VmDisks.GrowDisk(context.Background(), 7, "main", bigID, &sdk.GrowVmDiskDiskRequest{NewSize: "2097152", OpKey: &key})
	if err != nil {
		t.Fatalf("GrowDisk: %v", err)
	}
	if res.DiskID != bigID || res.Size != "2097152" {
		t.Fatalf("answer = %+v, want disk %s and size 2097152", res, bigID)
	}
	if got[0].method != http.MethodPost || got[0].path != vmdiskBase+"/disks/"+bigID+"/grow" {
		t.Errorf("request = %s %s", got[0].method, got[0].path)
	}
	if len(got[0].body) != 2 || got[0].body["newSize"] != "2097152" || got[0].body["opKey"] != key {
		t.Errorf("body = %v, want newSize as string and opKey", got[0].body)
	}
}

func TestVmDiskGrowDiskRefusals(t *testing.T) {
	const attached = "the disk is attached to a session; detach it and try again later"
	tests := []struct {
		name     string
		message  string
		status   int
		attached bool
	}{
		{"attached", attached, http.StatusConflict, true},
		{"locked is a conflict but not attached", "vm_disk: disk is locked", http.StatusConflict, false},
		{"too small", "vm_disk: new size is not above the size of the disk", http.StatusBadRequest, false},
		{"unknown disk", "vm_disk: disk not found", http.StatusNotFound, false},
		{"attached text with another status", attached, http.StatusBadRequest, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_ = json.NewEncoder(w).Encode(map[string]any{"status": "failure", "message": tc.message})
			}))
			t.Cleanup(srv.Close)
			c := newTestClient(t, srv.URL)

			_, err := c.VmDisks.GrowDisk(context.Background(), 7, "main", "1", &sdk.GrowVmDiskDiskRequest{NewSize: "1"})
			var apiErr *sdk.Error
			if !errors.As(err, &apiErr) || apiErr.Status != tc.status || apiErr.Message != tc.message {
				t.Fatalf("err = %v, want API error %d %q", err, tc.status, tc.message)
			}
			if got := sdk.IsDiskAttached(err); got != tc.attached {
				t.Errorf("IsDiskAttached = %v, want %v", got, tc.attached)
			}
		})
	}
	if sdk.IsDiskAttached(nil) || sdk.IsDiskAttached(errors.New("attached to a session")) {
		t.Error("IsDiskAttached accepted a nil or a plain error")
	}
}

func TestVmDiskListGroupsPagesByName(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"next":"vm1","truncated":false,"items":[{"name":"vm1","complete":true,"restoring":true,`+
		`"endpoints":[{"endpoint":"mem","ref":"@group/vm1/mem","durability":"floored","version":"`+bigID+`","disk":"2","creatorFork":0,"memory":true}]}]}`, &got)

	page, err := c.VmDisks.ListGroups(context.Background(), 7, "main", "", 1)
	if err != nil {
		t.Fatalf("ListGroups page 1: %v", err)
	}
	if len(page.Items) != 1 || page.Next != "vm1" || !page.Items[0].Complete || !page.Items[0].Restoring {
		t.Fatalf("page 1 = %+v", page)
	}
	ep := page.Items[0].Endpoints
	if len(ep) != 1 || ep[0].Version != bigID || !ep[0].Memory || ep[0].Durability != "floored" {
		t.Errorf("endpoints = %+v", ep)
	}
	if _, err := c.VmDisks.ListGroups(context.Background(), 7, "main", page.Next, 1); err != nil {
		t.Fatalf("ListGroups page 2: %v", err)
	}
	if got[0].path != vmdiskBase+"/groups" || got[0].method != http.MethodGet {
		t.Errorf("request 1 = %s %s", got[0].method, got[0].path)
	}
	if _, has := got[0].query["after"]; has {
		t.Errorf("page 1 sent after %q, want none", got[0].query["after"])
	}
	if a := got[1].query.Get("after"); a != "vm1" {
		t.Errorf("page 2 after = %q, want vm1", a)
	}
}

func TestVmDiskDeleteGroupSendsConfirm(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"items":[{"name":"@group/vm1/mem","id":"3","version":"5"}],"next":"0"}`, &got)
	page, err := c.VmDisks.DeleteGroup(context.Background(), 7, "main", &sdk.DeleteVmDiskGroupRequest{Name: "vm1", Confirm: true})
	if err != nil {
		t.Fatalf("DeleteGroup: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].Name != "@group/vm1/mem" {
		t.Errorf("answer = %+v", page)
	}
	r := got[0]
	if r.method != http.MethodPost || r.path != vmdiskBase+"/groups/delete" || r.body["name"] != "vm1" || r.body["confirm"] != true {
		t.Errorf("request = %s %s %v", r.method, r.path, r.body)
	}
	if _, has := r.body["opKey"]; has {
		t.Errorf("body sent opKey %v, want none", r.body["opKey"])
	}
}

func TestVmDiskGetCheckpoint(t *testing.T) {
	var got []vmdiskRequest
	c := vmdiskServer(t, `{"compat":"","durability":"two_copies","version":"`+bigID+`","disk":"2","bytes":"100","plainBytes":"0","parts":1,"fullyDurable":false}`, &got)
	cp, err := c.VmDisks.GetCheckpoint(context.Background(), 7, "main", bigID)
	if err != nil {
		t.Fatalf("GetCheckpoint: %v", err)
	}
	if cp.Version != bigID || cp.FullyDurable || cp.Durability != "two_copies" || cp.Parts != 1 {
		t.Errorf("checkpoint = %+v", cp)
	}
	if got[0].path != vmdiskBase+"/versions/"+bigID+"/checkpoint" || got[0].method != http.MethodGet {
		t.Errorf("request = %s %s", got[0].method, got[0].path)
	}
}
