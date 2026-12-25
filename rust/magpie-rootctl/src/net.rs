use std::fs;
use std::io::{Read, Write};
use std::net::{SocketAddr, TcpStream};
use std::process::Command;
use std::time::Duration;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HotspotClient {
    pub ip: String,
    pub mac: String,
    pub interface: String,
}

impl HotspotClient {
    pub fn to_json(&self) -> String {
        format!(
            r#"{{"ip":"{}","mac":"{}","interface":"{}"}}"#,
            crate::config::json_escape(&self.ip),
            crate::config::json_escape(&self.mac),
            crate::config::json_escape(&self.interface)
        )
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct NetEndpoint {
    pub interface: String,
    pub ip: String,
    pub kind: &'static str,
    pub url: String,
}

impl NetEndpoint {
    pub fn to_json(&self) -> String {
        format!(
            r#"{{"interface":"{}","ip":"{}","kind":"{}","url":"{}"}}"#,
            crate::config::json_escape(&self.interface),
            crate::config::json_escape(&self.ip),
            self.kind,
            crate::config::json_escape(&self.url)
        )
    }
}

fn has_digits_suffix(name: &str, prefix: &str) -> bool {
    match name.strip_prefix(prefix) {
        Some(rest) if !rest.is_empty() => rest.bytes().all(|b| b.is_ascii_digit()),
        _ => false,
    }
}

pub fn is_cellular_iface(name: &str) -> bool {
    let n = name.to_ascii_lowercase();
    for p in [
        "rmnet",
        "r_rmnet",
        "v4-rmnet",
        "ccmni",
        "cc2mni",
        "ccemni",
        "seth_lte",
        "pdp",
        "umts_router",
        "svnet",
        "hisi_rmnet",
        "dummy",
        "p2p",
        "aware_data",
        "epdg",
        "iwlan",
    ] {
        if n == p || n.starts_with(p) {
            return true;
        }
    }
    false
}

pub fn is_hotspot_iface(name: &str) -> bool {
    let n = name.to_ascii_lowercase();
    if has_digits_suffix(&n, "ap") || has_digits_suffix(&n, "sap") {
        return true;
    }
    for p in ["ap_br_", "swlan", "softap", "tether"] {
        if n.starts_with(p) {
            return true;
        }
    }
    matches!(n.as_str(), "bt-pan" | "wlan1" | "wlan2")
}

pub fn is_usb_tether_iface(name: &str) -> bool {
    let n = name.to_ascii_lowercase();
    n.starts_with("rndis") || has_digits_suffix(&n, "usb") || has_digits_suffix(&n, "ncm")
}

fn classify_endpoint(name: &str, ip: &str, has_dedicated_hotspot: bool) -> &'static str {
    let n = name.to_ascii_lowercase();
    if is_hotspot_iface(&n) {
        "hotspot"
    } else if is_usb_tether_iface(&n) {
        "usb_tether"
    } else if !has_dedicated_hotspot && n.starts_with("wlan") && ip == "192.168.43.1" {
        "hotspot"
    } else if n.starts_with("tailscale") || ip.starts_with("100.") {
        "tailscale"
    } else if n.starts_with("wlan") || n.starts_with("wl") {
        "wifi"
    } else {
        "other"
    }
}

fn kind_rank(kind: &str) -> u8 {
    match kind {
        "hotspot" => 0,
        "usb_tether" => 1,
        "wifi" => 2,
        "tailscale" => 3,
        _ => 4,
    }
}

pub fn list_endpoints(gw_port: u16) -> Vec<NetEndpoint> {
    let Some(ip_bin) = crate::firewall::find_in_path("ip") else {
        return Vec::new();
    };
    let Ok(out) = Command::new(ip_bin)
        .args(["-4", "-o", "addr", "show", "up"])
        .output()
    else {
        return Vec::new();
    };
    if !out.status.success() {
        return Vec::new();
    }
    parse_ip_addr_output(&String::from_utf8_lossy(&out.stdout), gw_port)
}

pub fn parse_ip_addr_output(text: &str, gw_port: u16) -> Vec<NetEndpoint> {
    let mut raw: Vec<(String, String)> = Vec::new();
    for line in text.lines() {
        // e.g. "12: ap0    inet 192.168.43.1/24 brd ..."
        let fields: Vec<&str> = line.split_whitespace().collect();
        if fields.len() < 4 || fields[2] != "inet" {
            continue;
        }
        let iface = fields[1].split('@').next().unwrap_or(fields[1]);
        if iface == "lo" || is_cellular_iface(iface) || iface.starts_with("docker") || iface.starts_with("veth") {
            continue;
        }
        let ip = fields[3].split('/').next().unwrap_or(fields[3]);
        if ip.starts_with("127.") || ip.starts_with("169.254.") || ip.is_empty() {
            continue;
        }
        raw.push((iface.to_string(), ip.to_string()));
    }
    let has_dedicated_hotspot = raw.iter().any(|(i, _)| is_hotspot_iface(i));
    let mut eps: Vec<NetEndpoint> = raw
        .into_iter()
        .map(|(interface, ip)| {
            let kind = classify_endpoint(&interface, &ip, has_dedicated_hotspot);
            let url = format!("http://{ip}:{gw_port}");
            NetEndpoint {
                interface,
                ip,
                kind,
                url,
            }
        })
        .collect();
    eps.sort_by_key(|e| (kind_rank(e.kind), e.interface.clone()));
    eps
}

pub fn read_hotspot_clients() -> Vec<HotspotClient> {
    let Ok(table) = fs::read_to_string("/proc/net/arp") else {
        return Vec::new();
    };
    parse_arp_table(&table)
}

pub fn parse_arp_table(table: &str) -> Vec<HotspotClient> {
    let rows: Vec<Vec<&str>> = table
        .lines()
        .skip(1)
        .map(|l| l.split_whitespace().collect::<Vec<&str>>())
        .filter(|f| f.len() >= 6 && f[0] != "IP")
        .collect();
    let has_dedicated_hotspot = rows.iter().any(|f| is_hotspot_iface(f[5]));
    let mut out = Vec::new();
    for f in rows {
        let (ip, flags, mac, dev) = (f[0], f[2], f[3], f[5]);
        if flags == "0x0" || flags == "0" || mac == "00:00:00:00:00:00" {
            continue;
        }
        let mut allowed = is_hotspot_iface(dev) || is_usb_tether_iface(dev);
        if !allowed
            && !has_dedicated_hotspot
            && dev.to_ascii_lowercase().starts_with("wlan")
            && ip.starts_with("192.168.43.")
        {
            allowed = true;
        }
        if allowed {
            out.push(HotspotClient {
                ip: ip.to_string(),
                mac: mac.to_string(),
                interface: dev.to_string(),
            });
        }
    }
    out
}

pub fn tcp_port_open(port: u16) -> bool {
    let addr = SocketAddr::from(([127, 0, 0, 1], port));
    TcpStream::connect_timeout(&addr, Duration::from_secs(1)).is_ok()
}

pub fn ui_healthy(ui_port: u16) -> bool {
    let addr = SocketAddr::from(([127, 0, 0, 1], ui_port));
    let Ok(mut stream) = TcpStream::connect_timeout(&addr, Duration::from_secs(2)) else {
        return false;
    };
    let _ = stream.set_read_timeout(Some(Duration::from_secs(2)));
    let _ = stream.set_write_timeout(Some(Duration::from_secs(2)));
    let req = format!(
        "GET /manifest.json HTTP/1.1\r\nHost: 127.0.0.1:{ui_port}\r\nConnection: close\r\n\r\n"
    );
    if stream.write_all(req.as_bytes()).is_err() {
        return false;
    }
    let mut buf = [0u8; 256];
    let Ok(n) = stream.read(&mut buf) else {
        return false;
    };
    let head = String::from_utf8_lossy(&buf[..n]);
    let Some(first_line) = head.lines().next() else {
        return false;
    };
    first_line.contains(" 200 ") || first_line.contains(" 304 ")
}

pub fn fetch_models(gw_port: u16, bearer_key: Option<&str>) -> Vec<String> {
    let addr = SocketAddr::from(([127, 0, 0, 1], gw_port));
    let Ok(mut stream) = TcpStream::connect_timeout(&addr, Duration::from_secs(2)) else {
        return Vec::new();
    };
    let _ = stream.set_read_timeout(Some(Duration::from_secs(2)));
    let _ = stream.set_write_timeout(Some(Duration::from_secs(2)));
    let auth_hdr = match bearer_key {
        Some(k) if !k.is_empty() => format!("Authorization: Bearer {k}\r\n"),
        _ => String::new(),
    };
    let req = format!(
        "GET /v1/models HTTP/1.1\r\nHost: 127.0.0.1:{gw_port}\r\n{auth_hdr}Connection: close\r\n\r\n"
    );
    if stream.write_all(req.as_bytes()).is_err() {
        return Vec::new();
    }
    let mut raw = Vec::new();
    let _ = stream.take(1024 * 1024).read_to_end(&mut raw);
    let text = String::from_utf8_lossy(&raw);
    let body = text
        .split_once("\r\n\r\n")
        .map(|(_, b)| b)
        .unwrap_or(&text);
    let Some(data_pos) = body.find("\"data\"") else {
        return Vec::new();
    };
    let rest = &body[data_pos..];
    let mut ids = Vec::new();
    for obj in crate::config::split_top_level_objects(rest) {
        if let Some(id) = crate::config::json_string_field(&obj, "id") {
            if !id.is_empty() && !ids.contains(&id) {
                ids.push(id);
            }
        }
    }
    ids.sort();
    ids
}

pub fn open_url(url: &str) -> Result<String, String> {
    if !url.starts_with("http://") && !url.starts_with("https://") {
        return Err(format!("refusing non-http(s) URL: {url}"));
    }
    if let Some(am) = crate::firewall::find_in_path("am") {
        if let Ok(status) = Command::new(&am)
            .args(["start", "--user", "0", "-a", "android.intent.action.VIEW", "-d", url])
            .status()
        {
            if status.success() {
                return Ok(am);
            }
        }
    }
    if let Some(termux) = crate::firewall::find_in_path("termux-open-url") {
        if let Ok(status) = Command::new(&termux).arg(url).status() {
            if status.success() {
                return Ok(termux);
            }
        }
    }
    Err("no browser launcher (am/termux-open-url) available".to_string())
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parse_arp_filters_hotspot_and_tether() {
        let sample = "\
IP address       HW type     Flags       HW address            Mask     Device
192.168.43.10    0x1         0x2         aa:bb:cc:dd:ee:01     *        ap0
192.168.43.11    0x1         0x0         aa:bb:cc:dd:ee:02     *        ap0
192.168.43.12    0x1         0x2         00:00:00:00:00:00     *        ap0
192.168.1.20     0x1         0x2         aa:bb:cc:dd:ee:03     *        wlan0
192.168.42.55    0x1         0x2         aa:bb:cc:dd:ee:04     *        rndis0
";
        let got = parse_arp_table(sample);
        assert_eq!(got.len(), 2);
        assert_eq!(got[0].ip, "192.168.43.10");
        assert_eq!(got[1].ip, "192.168.42.55");
    }

    #[test]
    fn parse_arp_single_radio_wlan0() {
        let sample = "\
IP address       HW type     Flags       HW address            Mask     Device
192.168.43.25    0x1         0x2         aa:bb:cc:dd:ee:09     *        wlan0
";
        let got = parse_arp_table(sample);
        assert_eq!(got.len(), 1);
        assert_eq!(got[0].interface, "wlan0");
    }

    #[test]
    fn parse_ip_endpoints_skips_cellular_and_sorts_hotspot_first() {
        let sample = "\
1: lo    inet 127.0.0.1/8 scope host lo\\       valid_lft forever
2: rmnet_data0    inet 10.22.33.44/24 scope global rmnet_data0\\       valid_lft forever
3: wlan0    inet 192.168.1.50/24 brd 192.168.1.255 scope global wlan0\\       valid_lft forever
4: ap0    inet 192.168.43.1/24 brd 192.168.43.255 scope global ap0\\       valid_lft forever
5: rndis0    inet 192.168.42.129/24 brd 192.168.42.255 scope global rndis0\\       valid_lft forever
";
        let eps = parse_ip_addr_output(sample, 3425);
        assert_eq!(eps.len(), 3);
        assert_eq!(eps[0].kind, "hotspot");
        assert_eq!(eps[0].url, "http://192.168.43.1:3425");
        assert_eq!(eps[1].kind, "usb_tether");
        assert_eq!(eps[2].kind, "wifi");
    }
}
