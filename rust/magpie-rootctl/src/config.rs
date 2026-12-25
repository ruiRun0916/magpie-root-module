use std::env;
use std::fs::{self, OpenOptions};
use std::io::Write;
use std::os::unix::fs::PermissionsExt;
use std::path::{Path, PathBuf};

pub const DEFAULT_MODDIR: &str = "/data/adb/modules/magpie_gateway";
pub const DEFAULT_DATA_DIR: &str = "/data/adb/magpie";

#[derive(Debug, Clone)]
pub struct ModuleConfig {
    pub mod_dir: PathBuf,
    pub data_dir: PathBuf,
    pub gateway_port: u16,
    pub ui_port: u16,
    pub go_mem_limit: String,
    pub go_gc: String,
    pub go_max_procs: String,
    pub auto_start: bool,
    pub disable_firewall: bool,
}

impl Default for ModuleConfig {
    fn default() -> Self {
        Self {
            mod_dir: PathBuf::from(DEFAULT_MODDIR),
            data_dir: PathBuf::from(DEFAULT_DATA_DIR),
            gateway_port: 3425,
            ui_port: 3430,
            go_mem_limit: "128MiB".to_string(),
            go_gc: "50".to_string(),
            go_max_procs: "2".to_string(),
            auto_start: true,
            disable_firewall: false,
        }
    }
}

impl ModuleConfig {
    pub fn load() -> Self {
        let mut cfg = Self::default();
        if let Ok(v) = env::var("MODDIR") {
            let trimmed = v.trim();
            if !trimmed.is_empty() {
                cfg.mod_dir = PathBuf::from(trimmed);
            }
        }
        if let Ok(v) = env::var("DATA_DIR") {
            let trimmed = v.trim();
            if !trimmed.is_empty() {
                cfg.data_dir = PathBuf::from(trimmed);
            }
        }
        let conf_path = cfg.conf_file();
        if let Ok(text) = fs::read_to_string(&conf_path) {
            cfg.apply_conf_text(&text);
        }
        cfg
    }

    pub fn apply_conf_text(&mut self, text: &str) {
        for raw_line in text.lines() {
            let line = raw_line.trim();
            if line.is_empty() || line.starts_with('#') {
                continue;
            }
            let Some((k, v_raw)) = line.split_once('=') else {
                continue;
            };
            let key = k.trim();
            let mut val = v_raw.trim().trim_end_matches('\r');
            if val.len() >= 2
                && ((val.starts_with('"') && val.ends_with('"'))
                    || (val.starts_with('\'') && val.ends_with('\'')))
            {
                val = &val[1..val.len() - 1];
            }
            match key {
                "GATEWAY_PORT" => {
                    if let Ok(p) = val.parse::<u16>() {
                        if p >= 1024 {
                            self.gateway_port = p;
                        }
                    }
                }
                "UI_PORT" => {
                    if let Ok(p) = val.parse::<u16>() {
                        if p >= 1024 {
                            self.ui_port = p;
                        }
                    }
                }
                "GOMEMLIMIT" if !val.is_empty() => self.go_mem_limit = val.to_string(),
                "GOGC" if !val.is_empty() => self.go_gc = val.to_string(),
                "GOMAXPROCS" if !val.is_empty() => self.go_max_procs = val.to_string(),
                "AUTO_START" => self.auto_start = val == "1" || val.eq_ignore_ascii_case("true"),
                "DISABLE_FIREWALL" => {
                    self.disable_firewall = val == "1" || val.eq_ignore_ascii_case("true")
                }
                _ => {}
            }
        }
    }

    pub fn conf_file(&self) -> PathBuf {
        self.data_dir.join("module.conf")
    }
    pub fn home_dir(&self) -> PathBuf {
        self.data_dir.join("home")
    }
    pub fn config_dir(&self) -> PathBuf {
        self.data_dir.join("config")
    }
    pub fn cache_dir(&self) -> PathBuf {
        self.data_dir.join("cache")
    }
    pub fn xdg_data_dir(&self) -> PathBuf {
        self.data_dir.join("data")
    }
    pub fn state_dir(&self) -> PathBuf {
        self.data_dir.join("state")
    }
    pub fn tmp_dir(&self) -> PathBuf {
        self.data_dir.join("tmp")
    }
    pub fn logs_dir(&self) -> PathBuf {
        self.data_dir.join("logs")
    }
    pub fn run_dir(&self) -> PathBuf {
        self.data_dir.join("run")
    }
    pub fn log_file(&self) -> PathBuf {
        self.logs_dir().join("gateway.log")
    }
    pub fn token_file(&self) -> PathBuf {
        self.data_dir.join("web.token")
    }
    pub fn pid_file(&self) -> PathBuf {
        self.run_dir().join("gateway.pid")
    }
    pub fn sup_pid_file(&self) -> PathBuf {
        self.run_dir().join("supervisor.pid")
    }
    pub fn stop_file(&self) -> PathBuf {
        self.run_dir().join("stopped")
    }
    pub fn disable_file(&self) -> PathBuf {
        self.mod_dir.join("disable")
    }
    pub fn magpie_bin(&self) -> PathBuf {
        if let Ok(v) = env::var("MAGPIE_BIN") {
            let t = v.trim();
            if !t.is_empty() {
                return PathBuf::from(t);
            }
        }
        self.mod_dir.join("bin").join("magpie")
    }
    pub fn ui_addr(&self) -> String {
        format!("127.0.0.1:{}", self.ui_port)
    }
    pub fn android_gw_config_file(&self) -> PathBuf {
        self.config_dir().join("magpie").join("android-gateway.json")
    }
    pub fn settings_file(&self) -> PathBuf {
        self.config_dir().join("magpie").join("settings.json")
    }

    pub fn ensure_dirs(&self) -> std::io::Result<()> {
        let dirs = [
            self.data_dir.clone(),
            self.home_dir(),
            self.config_dir(),
            self.cache_dir(),
            self.xdg_data_dir(),
            self.state_dir(),
            self.tmp_dir(),
            self.logs_dir(),
            self.run_dir(),
        ];
        for d in dirs {
            fs::create_dir_all(&d)?;
            let _ = fs::set_permissions(&d, fs::Permissions::from_mode(0o700));
        }
        Ok(())
    }

    pub fn read_token(&self) -> Option<String> {
        let raw = fs::read_to_string(self.token_file()).ok()?;
        let tok: String = raw
            .chars()
            .filter(|c| !c.is_whitespace())
            .collect();
        if tok.is_empty() {
            None
        } else {
            Some(tok)
        }
    }

    pub fn read_hotspot_only(&self) -> bool {
        let path = self.android_gw_config_file();
        let Ok(text) = fs::read_to_string(&path) else {
            return false;
        };
        if let Some(v) = json_bool_field(&text, "hotspotOnly") {
            return v;
        }
        // Fail closed when the file exists but cannot be understood.
        let trimmed = text.trim();
        !trimmed.is_empty() && trimmed != "{}"
    }

    pub fn save_hotspot_only(&self, hotspot_only: bool) -> std::io::Result<()> {
        let path = self.android_gw_config_file();
        let content = if hotspot_only {
            "{\n  \"hotspotOnly\": true\n}\n"
        } else {
            "{\n  \"hotspotOnly\": false\n}\n"
        };
        write_atomic_0600(&path, content.as_bytes())
    }

    pub fn read_lan_enabled(&self) -> bool {
        let Ok(text) = fs::read_to_string(self.settings_file()) else {
            return false;
        };
        json_bool_field(&text, "lan").unwrap_or(false)
    }

    pub fn read_effective_gateway_port(&self) -> u16 {
        if let Ok(text) = fs::read_to_string(self.settings_file()) {
            if let Some(p) = json_u16_field(&text, "port") {
                if p >= 1024 {
                    return p;
                }
            }
        }
        self.gateway_port
    }
}

pub fn android_ssl_cert_dir() -> Option<String> {
    if let Ok(existing) = env::var("SSL_CERT_DIR") {
        if !existing.trim().is_empty() {
            return Some(existing);
        }
    }
    let candidates = [
        "/apex/com.android.conscrypt/cacerts",
        "/system/etc/security/cacerts",
        "/data/misc/keychain/certs-added",
    ];
    let present: Vec<&str> = candidates
        .iter()
        .copied()
        .filter(|d| Path::new(d).is_dir())
        .collect();
    if present.is_empty() {
        None
    } else {
        Some(present.join(":"))
    }
}

pub fn write_atomic_0600(path: &Path, data: &[u8]) -> std::io::Result<()> {
    if let Some(parent) = path.parent() {
        fs::create_dir_all(parent)?;
    }
    let pid = std::process::id();
    let tmp = path.with_extension(format!("tmp.{pid}"));
    let mut f = OpenOptions::new()
        .write(true)
        .create(true)
        .truncate(true)
        .open(&tmp)?;
    f.write_all(data)?;
    f.sync_all()?;
    drop(f);
    fs::set_permissions(&tmp, fs::Permissions::from_mode(0o600))?;
    fs::rename(&tmp, path)?;
    Ok(())
}

pub fn json_escape(s: &str) -> String {
    let mut out = String::with_capacity(s.len());
    for ch in s.chars() {
        match ch {
            '"' => out.push_str("\\\""),
            '\\' => out.push_str("\\\\"),
            '\n' => out.push_str("\\n"),
            '\r' => out.push_str("\\r"),
            '\t' => out.push_str("\\t"),
            c if c.is_control() => out.push_str(&format!("\\u{:04x}", c as u32)),
            c => out.push(c),
        }
    }
    out
}

pub fn json_bool_field(json: &str, key: &str) -> Option<bool> {
    let needle = format!("\"{key}\"");
    let mut start = 0;
    while let Some(pos) = json[start..].find(&needle) {
        let after = &json[start + pos + needle.len()..];
        let after = after.trim_start();
        if let Some(rest) = after.strip_prefix(':') {
            let val = rest.trim_start();
            if val.starts_with("true") {
                return Some(true);
            }
            if val.starts_with("false") {
                return Some(false);
            }
            return None;
        }
        start += pos + needle.len();
    }
    None
}

pub fn json_u16_field(json: &str, key: &str) -> Option<u16> {
    let needle = format!("\"{key}\"");
    let mut start = 0;
    while let Some(pos) = json[start..].find(&needle) {
        let after = &json[start + pos + needle.len()..];
        let after = after.trim_start();
        if let Some(rest) = after.strip_prefix(':') {
            let digits: String = rest
                .trim_start()
                .chars()
                .take_while(|c| c.is_ascii_digit())
                .collect();
            return digits.parse::<u16>().ok();
        }
        start += pos + needle.len();
    }
    None
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parse_module_conf() {
        let mut cfg = ModuleConfig::default();
        cfg.apply_conf_text(
            r#"
            # comment
            GATEWAY_PORT=4000
            UI_PORT="4001"
            GOMEMLIMIT='256MiB'
            GOGC=80
            GOMAXPROCS=4
            AUTO_START=0
            DISABLE_FIREWALL=1
            "#,
        );
        assert_eq!(cfg.gateway_port, 4000);
        assert_eq!(cfg.ui_port, 4001);
        assert_eq!(cfg.go_mem_limit, "256MiB");
        assert_eq!(cfg.go_gc, "80");
        assert_eq!(cfg.go_max_procs, "4");
        assert!(!cfg.auto_start);
        assert!(cfg.disable_firewall);
    }

    #[test]
    fn parse_json_fields() {
        assert_eq!(json_bool_field(r#"{"lan": true, "port": 3425}"#, "lan"), Some(true));
        assert_eq!(json_bool_field(r#"{"hotspotOnly":false}"#, "hotspotOnly"), Some(false));
        assert_eq!(json_u16_field(r#"{"port": 4321}"#, "port"), Some(4321));
        assert_eq!(json_u16_field(r#"{"port": 0}"#, "port"), Some(0));
    }
}
