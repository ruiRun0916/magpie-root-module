use std::fs::{self, File};
use std::io::{Read, Seek, SeekFrom};
use std::path::Path;
use std::thread;
use std::time::{Duration, Instant};

use crate::config::write_atomic_0600;

extern "C" {
    fn kill(pid: i32, sig: i32) -> i32;
}

pub const SIGTERM: i32 = 15;
pub const SIGKILL: i32 = 9;

pub fn signal_pid(pid: i32, sig: i32) -> bool {
    if pid <= 0 {
        return false;
    }
    unsafe { kill(pid, sig) == 0 }
}

pub fn pid_alive_with_needle(pid: i32, needle: &str) -> bool {
    if !signal_pid(pid, 0) {
        return false;
    }
    let cmdline_path = format!("/proc/{pid}/cmdline");
    match fs::read(&cmdline_path) {
        Ok(bytes) => {
            let text = String::from_utf8_lossy(&bytes).replace('\0', " ");
            text.contains(needle)
        }
        Err(_) => true,
    }
}

pub fn read_pid(path: &Path) -> Option<i32> {
    fs::read_to_string(path).ok()?.trim().parse::<i32>().ok()
}

pub fn read_boot_id() -> String {
    fs::read_to_string("/proc/sys/kernel/random/boot_id")
        .unwrap_or_default()
        .trim()
        .to_string()
}

pub fn read_rss_bytes(pid: i32) -> u64 {
    if pid <= 0 {
        return 0;
    }
    let Ok(text) = fs::read_to_string(format!("/proc/{pid}/statm")) else {
        return 0;
    };
    let Some(pages_str) = text.split_whitespace().nth(1) else {
        return 0;
    };
    let Ok(pages) = pages_str.parse::<u64>() else {
        return 0;
    };
    pages.saturating_mul(4096)
}

pub fn kill_pid_file(path: &Path, needle: &str) {
    if let Some(pid) = read_pid(path) {
        if pid_alive_with_needle(pid, needle) {
            let _ = signal_pid(pid, SIGTERM);
            let deadline = Instant::now() + Duration::from_secs(10);
            while Instant::now() < deadline && signal_pid(pid, 0) {
                thread::sleep(Duration::from_millis(200));
            }
            if signal_pid(pid, 0) {
                let _ = signal_pid(pid, SIGKILL);
            }
        }
    }
    let _ = fs::remove_file(path);
}

pub fn set_oom_score_adj(pid: u32, score: i32) {
    let p = format!("/proc/{pid}/oom_score_adj");
    let _ = fs::write(p, format!("{score}\n"));
}

pub fn rotate_log(log_path: &Path, max_bytes: u64) {
    let Ok(meta) = fs::metadata(log_path) else {
        return;
    };
    if meta.len() > max_bytes {
        let mut old = log_path.as_os_str().to_os_string();
        old.push(".old");
        let _ = fs::rename(log_path, Path::new(&old));
    }
}

pub fn gen_token_hex() -> std::io::Result<String> {
    let mut f = File::open("/dev/urandom")?;
    let mut buf = [0u8; 16];
    f.read_exact(&mut buf)?;
    let mut hex = String::with_capacity(32);
    for b in buf {
        hex.push_str(&format!("{b:02x}"));
    }
    Ok(hex)
}

pub fn ensure_token(token_file: &Path) -> std::io::Result<String> {
    if let Ok(raw) = fs::read_to_string(token_file) {
        let clean: String = raw.chars().filter(|c| !c.is_whitespace()).collect();
        if clean.len() >= 16 {
            return Ok(clean);
        }
    }
    let tok = gen_token_hex()?;
    write_atomic_0600(token_file, format!("{tok}\n").as_bytes())?;
    Ok(tok)
}

pub fn tail_lines(path: &Path, max_bytes: u64, max_lines: usize) -> Vec<String> {
    let Ok(mut f) = File::open(path) else {
        return Vec::new();
    };
    let Ok(meta) = f.metadata() else {
        return Vec::new();
    };
    let size = meta.len();
    let start = size.saturating_sub(max_bytes);
    if start > 0 && f.seek(SeekFrom::Start(start)).is_err() {
        return Vec::new();
    }
    let mut buf = Vec::new();
    if f.take(max_bytes).read_to_end(&mut buf).is_err() {
        return Vec::new();
    }
    let mut text = String::from_utf8_lossy(&buf).into_owned();
    if start > 0 {
        if let Some(idx) = text.find('\n') {
            text = text[idx + 1..].to_string();
        }
    }
    let lines: Vec<String> = text.lines().map(|l| l.to_string()).collect();
    if lines.len() > max_lines {
        lines[lines.len() - max_lines..].to_vec()
    } else {
        lines
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn token_is_32_hex_chars() {
        let tok = gen_token_hex().expect("urandom");
        assert_eq!(tok.len(), 32);
        assert!(tok.bytes().all(|b| b.is_ascii_hexdigit()));
    }
}
