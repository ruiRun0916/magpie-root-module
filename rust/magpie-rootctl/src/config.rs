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

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct CallerKey {
    pub id: String,
    pub name: String,
    pub secret: String,
    pub lan: bool,
    pub off: bool,
}

impl CallerKey {
    pub fn masked(&self) -> String {
        let s = self.secret.trim();
        if s.len() <= 10 {
            return "••••".to_string();
        }
        let end = &s[s.len().saturating_sub(6)..];
        if let Some(_) = s.strip_prefix("sk-magpie-key-") {
            format!("sk-magpie-key-…{end}")
        } else if s.len() > 12 {
            format!("{}…{}", &s[..6], &s[s.len() - 4..])
        } else {
            format!("…{}", &s[s.len() - 4..])
        }
    }

    pub fn to_json(&self) -> String {
        format!(
            r#"{{"id":"{}","name":"{}","secret":"{}","masked":"{}","lan":{},"off":{}}}"#,
            json_escape(&self.id),
            json_escape(&self.name),
            json_escape(&self.secret),
            json_escape(&self.masked()),
            self.lan,
            self.off
        )
    }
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
    pub fn module_prop_file(&self) -> PathBuf {
        self.mod_dir.join("module.prop")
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
    pub fn caller_keys_file(&self) -> PathBuf {
        self.config_dir().join("magpie").join("caller-keys.json")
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
        let tok: String = raw.chars().filter(|c| !c.is_whitespace()).collect();
        if tok.is_empty() {
            None
        } else {
            Some(tok)
        }
    }

    pub fn read_module_prop(&self) -> (String, u32) {
        let Ok(text) = fs::read_to_string(self.module_prop_file()) else {
            return (env!("CARGO_PKG_VERSION").to_string(), 0);
        };
        let mut ver = env!("CARGO_PKG_VERSION").to_string();
        let mut vc = 0u32;
        for line in text.lines() {
            if let Some(v) = line.strip_prefix("version=") {
                let t = v.trim();
                if !t.is_empty() {
                    ver = t.to_string();
                }
            } else if let Some(v) = line.strip_prefix("versionCode=") {
                if let Ok(n) = v.trim().parse::<u32>() {
                    vc = n;
                }
            }
        }
        (ver, vc)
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

    pub fn read_local_key_required(&self) -> bool {
        let Ok(text) = fs::read_to_string(self.settings_file()) else {
            return false;
        };
        json_bool_field(&text, "localKey").unwrap_or(false)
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

    pub fn read_caller_keys(&self) -> Vec<CallerKey> {
        let Ok(text) = fs::read_to_string(self.caller_keys_file()) else {
            return Vec::new();
        };
        parse_caller_keys(&text)
    }

    /// Returns true if the user explicitly ran `magpie-ctl stop` during the
    /// CURRENT boot session. After a phone reboot, boot_id changes so stale
    /// stop markers are automatically cleared and the gateway always starts.
    pub fn stopped_in_current_boot(&self) -> bool {
        let Ok(content) = fs::read_to_string(self.stop_file()) else {
            return false;
        };
        let saved = content.trim();
        let cur = crate::process::read_boot_id();
        if saved.is_empty() || cur.is_empty() {
            return false;
        }
        if saved == cur {
            true
        } else {
            let _ = fs::remove_file(self.stop_file());
            false
        }
    }

    pub fn mark_stopped_current_boot(&self) {
        let _ = fs::create_dir_all(self.run_dir());
        let bid = crate::process::read_boot_id();
        let content = if bid.is_empty() {
            "1\n".to_string()
        } else {
            format!("{bid}\n")
        };
        let _ = fs::write(self.stop_file(), content);
    }
}

pub fn parse_caller_keys(json: &str) -> Vec<CallerKey> {
    let mut keys = Vec::new();
    for obj in split_top_level_objects(json) {
        let secret = json_string_field(&obj, "secret").unwrap_or_default();
        if secret.is_empty() {
            continue;
        }
        let id = json_string_field(&obj, "id").unwrap_or_default();
        let name = json_string_field(&obj, "name").unwrap_or_else(|| "Magpie".to_string());
        let lan = json_bool_field(&obj, "lan").unwrap_or(false);
        let off = json_bool_field(&obj, "off").unwrap_or(false);
        keys.push(CallerKey {
            id,
            name,
            secret,
            lan,
            off,
        });
    }
    keys
}

pub fn split_top_level_objects(json: &str) -> Vec<String> {
    let mut objs = Vec::new();
    let mut depth = 0i32;
    let mut in_str = false;
    let mut escape = false;
    let mut start: Option<usize> = None;
    for (idx, ch) in json.char_indices() {
        if in_str {
            if escape {
                escape = false;
            } else if ch == '\\' {
                escape = true;
            } else if ch == '"' {
                in_str = false;
            }
            continue;
        }
        match ch {
            '"' => in_str = true,
            '{' => {
                if depth == 0 {
                    start = Some(idx);
                }
                depth += 1;
            }
            '}' => {
                depth -= 1;
                if depth == 0 {
                    if let Some(s) = start.take() {
                        objs.push(json[s..=idx].to_string());
                    }
                }
            }
            _ => {}
        }
    }
    objs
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

pub fn json_string_field(json: &str, key: &str) -> Option<String> {
    let needle = format!("\"{key}\"");
    let mut start = 0;
    while let Some(pos) = json[start..].find(&needle) {
        let after = json[start + pos + needle.len()..].trim_start();
        if let Some(rest) = after.strip_prefix(':') {
            let val = rest.trim_start();
            if let Some(inner) = val.strip_prefix('"') {
                let mut out = String::new();
                let mut chars = inner.chars();
                while let Some(c) = chars.next() {
                    match c {
                        '"' => return Some(out),
                        '\\' => match chars.next()? {
                            '"' => out.push('"'),
                            '\\' => out.push('\\'),
                            '/' => out.push('/'),
                            'n' => out.push('\n'),
                            'r' => out.push('\r'),
                            't' => out.push('\t'),
                            'u' => {
                                let hex: String = chars.by_ref().take(4).collect();
                                if let Ok(code) = u32::from_str_radix(&hex, 16) {
                                    if let Some(u) = char::from_u32(code) {
                                        out.push(u);
                                    }
                                }
                            }
                            other => out.push(other),
                        },
                        other => out.push(other),
                    }
                }
            }
            return None;
        }
        start += pos + needle.len();
    }
    None
}

pub fn json_bool_field(json: &str, key: &str) -> Option<bool> {
    let needle = format!("\"{key}\"");
    let mut start = 0;
    while let Some(pos) = json[start..].find(&needle) {
        let after = json[start + pos + needle.len()..].trim_start();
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
        let after = json[start + pos + needle.len()..].trim_start();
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
        assert_eq!(
            json_bool_field(r#"{"lan": true, "port": 3425}"#, "lan"),
            Some(true)
        );
        assert_eq!(
            json_bool_field(r#"{"hotspotOnly":false}"#, "hotspotOnly"),
            Some(false)
        );
        assert_eq!(json_u16_field(r#"{"port": 4321}"#, "port"), Some(4321));
        assert_eq!(json_u16_field(r#"{"port": 0}"#, "port"), Some(0));
    }

    #[test]
    fn parse_caller_keys_array() {
        let raw = r#"[
          {"id":"k1","name":"Magpie","lan":true,"secret":"sk-magpie-key-abcdef123456"},
          {"id":"k2","name":"Phone","off":true,"secret":"sk-magpie-key-999999888888","models":["openai/gpt-4o"]}
        ]"#;
        let keys = parse_caller_keys(raw);
        assert_eq!(keys.len(), 2);
        assert_eq!(keys[0].id, "k1");
        assert!(keys[0].lan);
        assert!(!keys[0].off);
        assert_eq!(keys[0].secret, "sk-magpie-key-abcdef123456");
        assert!(keys[1].off);
        assert_eq!(keys[0].masked(), "sk-magpie-key-…123456");
    }
}
