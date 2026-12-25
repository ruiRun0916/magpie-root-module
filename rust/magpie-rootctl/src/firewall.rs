use std::env;
use std::path::Path;
use std::process::Command;

pub const CHAIN_NAME: &str = "MAGPIE_IN";

pub const HOTSPOT_IFACES: &[&str] = &[
    "ap+", "swlan+", "softap+", "sap+", "ap_br_+", "tether+", "rndis+", "usb+", "ncm+", "bt-pan",
    "wlan1", "wlan2",
];

pub const LOCAL_IFACES: &[&str] = &["wlan+", "eth+", "tailscale+"];

pub const CELLULAR_IFACES: &[&str] = &[
    "rmnet+",
    "r_rmnet+",
    "v4-rmnet+",
    "ccmni+",
    "cc2mni+",
    "ccemni+",
    "seth_lte+",
    "pdp+",
];

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct FirewallState {
    pub available: bool,
    pub active: bool,
    pub mode: &'static str,
    pub error: Option<String>,
}

impl FirewallState {
    pub fn to_json(&self) -> String {
        match &self.error {
            Some(e) => format!(
                r#"{{"available":{},"active":{},"mode":"{}","error":"{}"}}"#,
                self.available,
                self.active,
                self.mode,
                crate::config::json_escape(e)
            ),
            None => format!(
                r#"{{"available":{},"active":{},"mode":"{}"}}"#,
                self.available, self.active, self.mode
            ),
        }
    }
}

pub fn build_chain_rules(hotspot_only: bool, is_v6: bool) -> Vec<Vec<String>> {
    let mut rules: Vec<Vec<String>> = vec![vec![
        "-w".into(),
        "5".into(),
        "-A".into(),
        CHAIN_NAME.into(),
        "-i".into(),
        "lo".into(),
        "-j".into(),
        "ACCEPT".into(),
    ]];
    for iface in HOTSPOT_IFACES {
        rules.push(vec![
            "-w".into(),
            "5".into(),
            "-A".into(),
            CHAIN_NAME.into(),
            "-i".into(),
            (*iface).into(),
            "-j".into(),
            "ACCEPT".into(),
        ]);
    }
    if !hotspot_only {
        for iface in LOCAL_IFACES {
            rules.push(vec![
                "-w".into(),
                "5".into(),
                "-A".into(),
                CHAIN_NAME.into(),
                "-i".into(),
                (*iface).into(),
                "-j".into(),
                "ACCEPT".into(),
            ]);
        }
    } else if !is_v6 {
        // Allow single-radio Android hotspot subnet on wlan0 (e.g. 192.168.43.0/24).
        rules.push(vec![
            "-w".into(),
            "5".into(),
            "-A".into(),
            CHAIN_NAME.into(),
            "-i".into(),
            "wlan+".into(),
            "-s".into(),
            "192.168.43.0/24".into(),
            "-j".into(),
            "ACCEPT".into(),
        ]);
    }
    for iface in CELLULAR_IFACES {
        rules.push(vec![
            "-w".into(),
            "5".into(),
            "-A".into(),
            CHAIN_NAME.into(),
            "-i".into(),
            (*iface).into(),
            "-j".into(),
            "DROP".into(),
        ]);
    }
    if hotspot_only {
        rules.push(vec![
            "-w".into(),
            "5".into(),
            "-A".into(),
            CHAIN_NAME.into(),
            "-j".into(),
            "DROP".into(),
        ]);
    }
    rules
}

pub fn find_in_path(bin: &str) -> Option<String> {
    if bin.contains('/') {
        return Path::new(bin).is_file().then(|| bin.to_string());
    }
    let path_var = env::var_os("PATH")?;
    for dir in env::split_paths(&path_var) {
        let cand = dir.join(bin);
        if cand.is_file() {
            return Some(cand.to_string_lossy().into_owned());
        }
    }
    // Common Android system paths as fallback.
    for dir in ["/system/bin", "/system/xbin", "/vendor/bin"] {
        let cand = Path::new(dir).join(bin);
        if cand.is_file() {
            return Some(cand.to_string_lossy().into_owned());
        }
    }
    None
}

fn is_root() -> bool {
    extern "C" {
        fn geteuid() -> u32;
    }
    unsafe { geteuid() == 0 }
}

fn run_cmd(bin: &str, args: &[String]) -> Result<String, String> {
    let out = Command::new(bin)
        .args(args)
        .output()
        .map_err(|e| format!("{bin}: {e}"))?;
    let stdout = String::from_utf8_lossy(&out.stdout).into_owned();
    if out.status.success() {
        Ok(stdout)
    } else {
        let stderr = String::from_utf8_lossy(&out.stderr);
        Err(format!("{bin} {:?}: {}", args, stderr.trim()))
    }
}

fn detach_and_delete(bin: &str) {
    if let Ok(list) = run_cmd(bin, &["-w".into(), "5".into(), "-S".into(), "INPUT".into()]) {
        for line in list.lines() {
            let fields: Vec<&str> = line.split_whitespace().collect();
            if fields.len() >= 4
                && fields[0] == "-A"
                && fields[1] == "INPUT"
                && line.contains(&format!("-j {CHAIN_NAME}"))
            {
                let mut del = vec!["-w".into(), "5".into(), "-D".into()];
                del.extend(fields[1..].iter().map(|s| s.to_string()));
                let _ = run_cmd(bin, &del);
            }
        }
    }
    let _ = run_cmd(bin, &["-w".into(), "5".into(), "-F".into(), CHAIN_NAME.into()]);
    let _ = run_cmd(bin, &["-w".into(), "5".into(), "-X".into(), CHAIN_NAME.into()]);
}

pub fn clear() -> FirewallState {
    sync(false, 0, false, false)
}

pub fn sync(enabled: bool, port: u16, hotspot_only: bool, disabled: bool) -> FirewallState {
    if disabled {
        return FirewallState {
            available: false,
            active: false,
            mode: "disabled",
            error: None,
        };
    }
    if !is_root() {
        return FirewallState {
            available: false,
            active: false,
            mode: "off",
            error: None,
        };
    }
    let Some(ipt) = find_in_path("iptables") else {
        return FirewallState {
            available: false,
            active: false,
            mode: "off",
            error: None,
        };
    };
    let mut bins = vec![(ipt, false)];
    if let Some(ipt6) = find_in_path("ip6tables") {
        bins.push((ipt6, true));
    }

    if !enabled {
        for (bin, _) in &bins {
            detach_and_delete(bin);
        }
        return FirewallState {
            available: true,
            active: false,
            mode: "off",
            error: None,
        };
    }
    if port < 1024 {
        return FirewallState {
            available: true,
            active: false,
            mode: "off",
            error: Some(format!("invalid port {port}")),
        };
    }

    let port_str = port.to_string();
    let mode = if hotspot_only { "hotspot" } else { "local" };
    let mut errs = Vec::new();

    for (bin, is_v6) in bins {
        // Remove stale jump rules for other ports first.
        if let Ok(list) = run_cmd(&bin, &["-w".into(), "5".into(), "-S".into(), "INPUT".into()]) {
            for line in list.lines() {
                let fields: Vec<&str> = line.split_whitespace().collect();
                if fields.len() >= 4
                    && fields[0] == "-A"
                    && fields[1] == "INPUT"
                    && line.contains(&format!("-j {CHAIN_NAME}"))
                    && !line.contains(&format!("--dport {port_str}"))
                {
                    let mut del = vec!["-w".into(), "5".into(), "-D".into()];
                    del.extend(fields[1..].iter().map(|s| s.to_string()));
                    let _ = run_cmd(&bin, &del);
                }
            }
        }
        let _ = run_cmd(&bin, &["-w".into(), "5".into(), "-N".into(), CHAIN_NAME.into()]);
        if let Err(e) = run_cmd(&bin, &["-w".into(), "5".into(), "-F".into(), CHAIN_NAME.into()]) {
            errs.push(e);
            continue;
        }
        for rule in build_chain_rules(hotspot_only, is_v6) {
            if let Err(e) = run_cmd(&bin, &rule) {
                errs.push(e);
                break;
            }
        }
        let check = vec![
            "-w".into(),
            "5".into(),
            "-C".into(),
            "INPUT".into(),
            "-p".into(),
            "tcp".into(),
            "--dport".into(),
            port_str.clone(),
            "-j".into(),
            CHAIN_NAME.into(),
        ];
        if run_cmd(&bin, &check).is_err() {
            let ins = vec![
                "-w".into(),
                "5".into(),
                "-I".into(),
                "INPUT".into(),
                "1".into(),
                "-p".into(),
                "tcp".into(),
                "--dport".into(),
                port_str.clone(),
                "-j".into(),
                CHAIN_NAME.into(),
            ];
            if let Err(e) = run_cmd(&bin, &ins) {
                errs.push(e);
            }
        }
    }

    FirewallState {
        available: true,
        active: errs.is_empty(),
        mode,
        error: (!errs.is_empty()).then(|| errs.join("; ")),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn hotspot_only_v4_vs_v6_rules() {
        let v4 = build_chain_rules(true, false);
        let v6 = build_chain_rules(true, true);
        let joined_v4: Vec<String> = v4.iter().map(|r| r.join(" ")).collect();
        let joined_v6: Vec<String> = v6.iter().map(|r| r.join(" ")).collect();
        assert!(joined_v4.iter().any(|s| s == "-w 5 -A MAGPIE_IN -i wlan+ -s 192.168.43.0/24 -j ACCEPT"));
        assert!(!joined_v6.iter().any(|s| s.contains("192.168.43.0/24")));
        assert!(joined_v4.iter().any(|s| s == "-w 5 -A MAGPIE_IN -i rmnet+ -j DROP"));
        assert!(joined_v4.iter().any(|s| s == "-w 5 -A MAGPIE_IN -j DROP"));
        assert!(!joined_v4.iter().any(|s| s == "-w 5 -A MAGPIE_IN -i wlan+ -j ACCEPT"));
    }

    #[test]
    fn local_mode_rules() {
        let rules = build_chain_rules(false, false);
        let joined: Vec<String> = rules.iter().map(|r| r.join(" ")).collect();
        assert!(joined.iter().any(|s| s == "-w 5 -A MAGPIE_IN -i wlan+ -j ACCEPT"));
        assert!(joined.iter().any(|s| s == "-w 5 -A MAGPIE_IN -i rmnet+ -j DROP"));
        assert!(!joined.iter().any(|s| s == "-w 5 -A MAGPIE_IN -j DROP"));
    }
}
