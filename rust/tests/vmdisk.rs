//! Contract test for the vm_disk resources: ids are decimal strings that keep
//! all 64 bits, a list page hands `next` back as `after`, and a clone and a
//! ref delete send the documented JSON body to the documented route. Host
//! enrolment sends its label and revoke names the host in the path.

use base64::Engine;
use base64::engine::general_purpose::STANDARD;
use mountos_admin_sdk::{
    Client, CloneVmDiskVersionRequest, Config, DeleteVmDiskGroupRequest, DeleteVmDiskRefRequest,
    EnrolVmDiskHostRequest, Error, GrowVmDiskDiskRequest,
};
use std::io::{Read, Write};
use std::net::TcpListener;
use std::thread;

const BASE: &str = "/api/v1/volumes/7/forks/main/vmdisk";
/// Above the exact integer range of a JSON number.
const BIG_ID: &str = "18446744073709551615";

/// One request: the request line and the body.
type Seen = (String, String);

/// Answers each request with `data` and returns what each request held.
fn fixture_server(
    data: serde_json::Value,
    requests: usize,
) -> (String, thread::JoinHandle<Vec<Seen>>) {
    let listener = TcpListener::bind("127.0.0.1:0").expect("bind ephemeral port");
    let addr = listener.local_addr().expect("local addr");

    let handle = thread::spawn(move || {
        let mut seen = Vec::new();
        for _ in 0..requests {
            let (mut stream, _) = listener.accept().expect("accept");
            let mut buf = [0u8; 8192];
            let n = stream.read(&mut buf).expect("read request");
            let text = String::from_utf8_lossy(&buf[..n]).to_string();
            let line = text.lines().next().expect("request line").to_string();
            let body = text.split("\r\n\r\n").nth(1).unwrap_or("").to_string();
            seen.push((line, body));

            let envelope = serde_json::json!({"status": "success", "message": "ok", "data": data});
            let body = serde_json::to_vec(&envelope).expect("serialize envelope");
            let head = format!(
                "HTTP/1.1 200 OK\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
                body.len()
            );
            stream.write_all(head.as_bytes()).expect("write head");
            stream.write_all(&body).expect("write body");
            stream.flush().ok();
        }
        seen
    });

    (format!("http://{}", addr), handle)
}

fn client(base_url: String) -> Client {
    Client::new(Config::new(
        base_url,
        format!("mldsa44:{}", STANDARD.encode([7u8; 32])),
    ))
    .expect("new client")
}

#[tokio::test]
async fn vmdisk_list_page_hands_next_back_as_after() {
    let data = serde_json::json!({
        "items": [{"id": BIG_ID, "generation": "3", "size": "1048576", "headVersion": "9", "kind": "root"}],
        "next": BIG_ID,
    });
    let (base_url, handle) = fixture_server(data, 2);
    let c = client(base_url);

    let page = c
        .vm_disks
        .list_disks(7, "main", Some("root"), None, Some(50))
        .await
        .expect("page 1");
    assert_eq!(page.items[0].id, BIG_ID);
    assert_eq!(page.next, BIG_ID);
    c.vm_disks
        .list_disks(7, "main", Some("root"), Some(&page.next), Some(50))
        .await
        .expect("page 2");

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0].0.contains(&format!("GET {BASE}/disks?")),
        "{}",
        seen[0].0
    );
    assert!(
        !seen[0].0.contains("after="),
        "page 1 must not send after: {}",
        seen[0].0
    );
    assert!(
        seen[1].0.contains(&format!("after={BIG_ID}")),
        "{}",
        seen[1].0
    );
    assert!(seen[1].0.contains("kind=root"), "{}", seen[1].0);
}

#[tokio::test]
async fn vmdisk_clone_and_ref_delete_send_the_documented_bodies() {
    let data = serde_json::json!({"items": [{"error": "quota"}], "next": "0"});
    let (base_url, handle) = fixture_server(data, 2);
    let c = client(base_url);

    let key = "00112233445566778899aabbccddeeff";
    let mut req = CloneVmDiskVersionRequest::default();
    req.count = 2;
    req.mode = Some("ephemeral".to_string());
    req.min_size = Some("4096".to_string());
    req.op_key = Some(key.to_string());
    let clones = c
        .vm_disks
        .clone_version(7, "main", BIG_ID, &req)
        .await
        .expect("clone");
    assert_eq!(clones.items[0].error.as_deref(), Some("quota"));
    assert!(clones.items[0].disk.is_none());

    let mut del = DeleteVmDiskRefRequest::default();
    del.name = "golden/base".to_string();
    c.vm_disks
        .delete_ref(7, "main", &del)
        .await
        .expect("delete ref");

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0]
            .0
            .starts_with(&format!("POST {BASE}/versions/{BIG_ID}/clone ")),
        "{}",
        seen[0].0
    );
    let body: serde_json::Value = serde_json::from_str(&seen[0].1).expect("clone body");
    assert_eq!(
        body,
        serde_json::json!({"count": 2, "mode": "ephemeral", "minSize": "4096", "opKey": key})
    );
    assert!(
        seen[1].0.starts_with(&format!("POST {BASE}/refs/delete ")),
        "{}",
        seen[1].0
    );
    let body: serde_json::Value = serde_json::from_str(&seen[1].1).expect("delete body");
    assert_eq!(body, serde_json::json!({"name": "golden/base"}));
}

#[tokio::test]
async fn vmdisk_resolve_ref_sends_the_name_as_a_query_value() {
    let data = serde_json::json!({
        "ref": {"name": "a b/c", "id": "1", "version": "2", "fixed": true, "createdAt": 5, "creatorFork": 1},
        "version": {"id": "2", "parent": "0", "disk": "1", "size": "1", "logicalBytes": "1", "physicalBytes": "1",
                    "createdAt": 5, "pins": 1, "state": "live", "flattened": false, "delta": false},
    });
    let (base_url, handle) = fixture_server(data, 1);
    let c = client(base_url);

    let res = c
        .vm_disks
        .resolve_ref(7, "main", "a b/c")
        .await
        .expect("resolve");
    assert_eq!(res.r#ref.name, "a b/c");

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0]
            .0
            .starts_with(&format!("GET {BASE}/refs/resolve?name=a")),
        "{}",
        seen[0].0
    );
}

#[tokio::test]
async fn vmdisk_hosts_enrol_list_and_revoke_use_the_documented_routes() {
    const HOSTS: &str = "/api/v1/volumes/7/vmdisk/hosts";
    let data = serde_json::json!({
        "hostId": BIG_ID, "apiKey": "K", "apiSecret": "S",
        "hosts": [
            {"hostId": BIG_ID, "name": "a", "apiKey": "K", "createdAt": "2026-11-04T00:00:00Z", "revokedAt": "2026-11-05T00:00:00Z"},
            {"hostId": "2", "name": "b", "apiKey": "L", "createdAt": "2026-11-04T00:00:00Z"},
        ],
    });
    let (base_url, handle) = fixture_server(data, 3);
    let c = client(base_url);

    let mut req = EnrolVmDiskHostRequest::default();
    req.name = Some("node-a".to_string());
    let enrolled = c.vm_disk_hosts.enrol(7, &req).await.expect("enrol");
    assert_eq!(enrolled.host_id, BIG_ID);
    assert_eq!(enrolled.api_secret, "S");

    let list = c.vm_disk_hosts.list(7).await.expect("list");
    assert!(list.hosts[0].revoked_at.is_some());
    assert!(list.hosts[1].revoked_at.is_none());

    c.vm_disk_hosts.revoke(7, BIG_ID).await.expect("revoke");

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0].0.starts_with(&format!("POST {HOSTS} ")),
        "{}",
        seen[0].0
    );
    let body: serde_json::Value = serde_json::from_str(&seen[0].1).expect("enrol body");
    assert_eq!(body, serde_json::json!({"name": "node-a"}));
    assert!(
        seen[1].0.starts_with(&format!("GET {HOSTS} ")),
        "{}",
        seen[1].0
    );
    assert!(
        seen[2]
            .0
            .starts_with(&format!("POST {HOSTS}/{BIG_ID}/revoke ")),
        "{}",
        seen[2].0
    );
}

#[tokio::test]
async fn vmdisk_get_summary_reads_the_summary_route() {
    let data = serde_json::json!({
        "disks": [{"name": "root", "count": 2}], "versions": [{"name": "live", "count": 3}],
        "sessions": [{"state": "attached", "mode": "streamed", "count": 1}],
        "chunks": [], "packs": [{"name": "written", "count": 4}],
        "liveLogicalBytes": BIG_ID, "livePhysicalBytes": "10", "packBytes": "40",
        "packLiveBytes": "10", "deadBytes": "30", "deadShare": 0.75, "dedupRatio": 2.5,
    });
    let (base_url, handle) = fixture_server(data, 1);
    let c = client(base_url);

    let s = c.vm_disks.get_summary(7, "main").await.expect("summary");
    assert_eq!(s.live_logical_bytes, BIG_ID);
    assert_eq!(s.dead_share, 0.75);
    assert_eq!(s.sessions[0].mode, "streamed");
    assert_eq!(s.packs[0].count, 4);

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0].0.starts_with(&format!("GET {BASE}/summary ")),
        "{}",
        seen[0].0
    );
}

#[tokio::test]
async fn vmdisk_grow_disk_posts_new_size() {
    let data = serde_json::json!({"diskId": BIG_ID, "size": "2097152"});
    let (base_url, handle) = fixture_server(data, 1);
    let c = client(base_url);

    let key = "00112233445566778899aabbccddeeff";
    let req = GrowVmDiskDiskRequest::new("2097152").with_op_key(key);
    let res = c
        .vm_disks
        .grow_disk(7, "main", BIG_ID, &req)
        .await
        .expect("grow");
    assert_eq!(res.disk_id, BIG_ID);
    assert_eq!(res.size, "2097152");

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0]
            .0
            .starts_with(&format!("POST {BASE}/disks/{BIG_ID}/grow ")),
        "{}",
        seen[0].0
    );
    let body: serde_json::Value = serde_json::from_str(&seen[0].1).expect("grow body");
    assert_eq!(
        body,
        serde_json::json!({"newSize": "2097152", "opKey": key})
    );
}

#[tokio::test]
async fn vmdisk_list_groups_pages_by_name() {
    let data = serde_json::json!({"next": "vm1", "truncated": false, "items": [{"name": "vm1", "complete": true, "restoring": false,
        "endpoints": [{"endpoint": "mem", "ref": "@group/vm1/mem", "durability": "floored", "version": BIG_ID, "disk": "2", "creatorFork": 0, "memory": true}]}]});
    let (base_url, handle) = fixture_server(data, 2);
    let c = client(base_url);

    let page = c
        .vm_disks
        .list_groups(7, "main", None, Some(1))
        .await
        .expect("page 1");
    assert_eq!(page.next, "vm1");
    assert_eq!(page.items[0].endpoints[0].version, BIG_ID);
    assert!(page.items[0].complete);
    c.vm_disks
        .list_groups(7, "main", Some(&page.next), Some(1))
        .await
        .expect("page 2");

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0].0.starts_with(&format!("GET {BASE}/groups?")) && !seen[0].0.contains("after="),
        "{}",
        seen[0].0
    );
    assert!(seen[1].0.contains("after=vm1"), "{}", seen[1].0);
}

#[tokio::test]
async fn vmdisk_delete_group_sends_confirm() {
    let data = serde_json::json!({"items": [{"name": "@group/vm1/mem", "id": "3", "version": "5", "fixed": true, "createdAt": 0, "creatorFork": 0}], "next": "0"});
    let (base_url, handle) = fixture_server(data, 1);
    let c = client(base_url);

    let req = DeleteVmDiskGroupRequest::new("vm1", true);
    let page = c
        .vm_disks
        .delete_group(7, "main", &req)
        .await
        .expect("delete group");
    assert_eq!(page.items[0].name, "@group/vm1/mem");

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0]
            .0
            .starts_with(&format!("POST {BASE}/groups/delete ")),
        "{}",
        seen[0].0
    );
    let body: serde_json::Value = serde_json::from_str(&seen[0].1).expect("delete body");
    assert_eq!(body, serde_json::json!({"name": "vm1", "confirm": true}));
}

#[tokio::test]
async fn vmdisk_get_checkpoint() {
    let data = serde_json::json!({"compat": "", "durability": "two_copies", "version": BIG_ID, "disk": "2", "bytes": "100", "plainBytes": "0", "parts": 1, "fullyDurable": false});
    let (base_url, handle) = fixture_server(data, 1);
    let c = client(base_url);

    let cp = c
        .vm_disks
        .get_checkpoint(7, "main", BIG_ID)
        .await
        .expect("checkpoint");
    assert_eq!(cp.version, BIG_ID);
    assert!(!cp.fully_durable);

    let seen = handle.join().expect("server thread");
    assert!(
        seen[0]
            .0
            .starts_with(&format!("GET {BASE}/versions/{BIG_ID}/checkpoint ")),
        "{}",
        seen[0].0
    );
}

/// Answers one request with a failure envelope and the given HTTP status.
fn refusal_server(status: u16, message: &str) -> (String, thread::JoinHandle<()>) {
    let listener = TcpListener::bind("127.0.0.1:0").expect("bind ephemeral port");
    let addr = listener.local_addr().expect("local addr");
    let body = serde_json::to_vec(&serde_json::json!({"status": "failure", "message": message}))
        .expect("serialize envelope");
    let handle = thread::spawn(move || {
        let (mut stream, _) = listener.accept().expect("accept");
        let mut buf = [0u8; 8192];
        let _ = stream.read(&mut buf).expect("read request");
        let head = format!(
            "HTTP/1.1 {status} X\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
            body.len()
        );
        stream.write_all(head.as_bytes()).expect("write head");
        stream.write_all(&body).expect("write body");
        stream.flush().ok();
    });
    (format!("http://{}", addr), handle)
}

#[tokio::test]
async fn vmdisk_grow_disk_refusals_flag_only_an_attached_disk() {
    let attached = "the disk is attached to a session; detach it and try again later";
    let cases: [(&str, u16, &str, bool); 5] = [
        ("attached", 409, attached, true),
        ("locked", 409, "vm_disk: disk is locked", false),
        (
            "too small",
            400,
            "vm_disk: new size is not above the size of the disk",
            false,
        ),
        ("unknown disk", 404, "vm_disk: disk not found", false),
        ("attached text, other status", 400, attached, false),
    ];
    for (name, status, message, is_attached) in cases {
        let (base_url, handle) = refusal_server(status, message);
        let c = client(base_url);
        let err = c
            .vm_disks
            .grow_disk(7, "main", "1", &GrowVmDiskDiskRequest::new("1"))
            .await
            .expect_err(name);
        handle.join().expect("server thread");
        match &err {
            Error::Api {
                status: got,
                message: msg,
                ..
            } => {
                assert_eq!(*got, status, "{name}");
                assert_eq!(msg, message, "{name}");
            }
            other => panic!("{name}: want an API error, got {other:?}"),
        }
        assert_eq!(err.is_disk_attached(), is_attached, "{name}");
    }
}
