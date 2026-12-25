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

fn has_digits_suffix(name: &str, prefix: &str) -> bool {
    match name.strip_prefix(prefix) {
        Some(rest) if !rest.is_empty() => rest.bytes().all(|b| b.is_ascii_digit()),
        _ => false,
    }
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
}
