mod config;
mod firewall;
mod net;
mod process;

use std::env;
use std::fs::{self, OpenOptions};
use std::io::Write;
use std::process::{Command, ExitCode, Stdio};
use std::thread;
use std::time::{Duration, Instant};

use config::{android_ssl_cert_dir, json_escape, write_atomic_0600, ModuleConfig};

const MAX_LOG_BYTES: u64 = 2 * 1024 * 1024;
const MAX_TAIL_BYTES: u64 = 64 * 1024;

fn main() -> ExitCode {
    let args: Vec<String> = env::args().skip(1).collect();
    let cmd = args.first().map(String::as_str).unwrap_or("status");
    let rest = if args.is_empty() { &[][..] } else { &args[1..] };

    let cfg = ModuleConfig::load();
    let res = match cmd {
        "supervise" => cmd_supervise(&cfg, rest),
        "start" => cmd_start(&cfg),
        "stop" => cmd_stop(&cfg),
        "restart" => cmd_restart(&cfg),
        "status" => cmd_status(&cfg, rest),
        "hotspot" => cmd_hotspot(&cfg, rest),
        "web-info" => cmd_web_info(&cfg),
        "gen-token" => cmd_gen_token(rest),
        "open" => cmd_open(&cfg),
        "open-url" => cmd_open_url(rest),
        "firewall" => cmd_firewall(&cfg, rest),
        "clients" => cmd_clients(),
        "logs" => cmd_logs(&cfg, rest),
        "-h" | "--help" | "help" => {
            print_usage();
            Ok(())
        }
        other => Err(format!("unknown command: {other}\n{}", usage_text())),
    };

    match res {
        Ok(()) => ExitCode::SUCCESS,
        Err(msg) => {
            eprintln!("magpie-ctl: {msg}");
            ExitCode::FAILURE
        }
    }
}

fn usage_text() -> &'static str {
    "usage: magpie-ctl <command>
  start | stop | restart | status [--json]
  supervise [--now]
  hotspot [on|off|status] [--hotspot-only|--lan-all]
  web-info
  gen-token --file <path>
  open | open-url <url>
  firewall [sync|clear]
  clients
  logs [N]"
}

fn print_usage() {
    println!("{}", usage_text());
}

fn wait_for_android_boot() {
    let Some(getprop) = firewall::find_in_path("getprop") else {
        return;
    };
    for _ in 0..150 {
        if let Ok(out) = Command::new(&getprop).arg("sys.boot_completed").output() {
            if String::from_utf8_lossy(&out.stdout).trim() == "1" {
                return;
            }
        }
        thread::sleep(Duration::from_secs(2));
    }
}

fn append_log(cfg: &ModuleConfig, msg: &str) {
    if let Ok(mut f) = OpenOptions::new()
        .create(true)
        .append(true)
        .open(cfg.log_file())
    {
        let _ = writeln!(f, "magpie-rootctl: {msg}");
    }
}

fn apply_common_env(cmd: &mut Command, cfg: &ModuleConfig, token: &str) {
    cmd.env("HOME", cfg.home_dir())
        .env("XDG_CONFIG_HOME", cfg.config_dir())
        .env("XDG_CACHE_HOME", cfg.cache_dir())
        .env("XDG_DATA_HOME", cfg.xdg_data_dir())
        .env("XDG_STATE_HOME", cfg.state_dir())
        .env("TMPDIR", cfg.tmp_dir())
        .env("MAGPIE_WEB_KEY", token)
        .env("GOMEMLIMIT", &cfg.go_mem_limit)
        .env("GOGC", &cfg.go_gc)
        .env("GOMAXPROCS", &cfg.go_max_procs)
        .env("GATEWAY_PORT", cfg.gateway_port.to_string());
    if let Some(certs) = android_ssl_cert_dir() {
        cmd.env("SSL_CERT_DIR", certs);
    }
}

fn cmd_supervise(cfg: &ModuleConfig, args: &[String]) -> Result<(), String> {
    let skip_boot = args.iter().any(|a| a == "--now");
    if !skip_boot {
        wait_for_android_boot();
    }
    if cfg.disable_file().exists() {
        return Ok(());
    }
    if !skip_boot && (!cfg.auto_start || cfg.stop_file().exists()) {
        return Ok(());
    }
    cfg.ensure_dirs().map_err(|e| format!("ensure dirs: {e}"))?;

    // Guard against duplicate supervisors.
    if let Some(old_pid) = process::read_pid(&cfg.sup_pid_file()) {
        if old_pid != std::process::id() as i32
            && process::pid_alive_with_needle(old_pid, "supervise")
        {
            return Ok(());
        }
    }
    let _ = fs::write(cfg.sup_pid_file(), format!("{}\n", std::process::id()));

    let mut backoff_secs = 2u64;
    loop {
        if cfg.disable_file().exists() || cfg.stop_file().exists() {
            break;
        }
        let token = process::ensure_token(&cfg.token_file())
            .map_err(|e| format!("ensure token: {e}"))?;
        process::rotate_log(&cfg.log_file(), MAX_LOG_BYTES);

        let lan_on = cfg.read_lan_enabled();
        let hotspot_only = cfg.read_hotspot_only();
        let gw_port = cfg.read_effective_gateway_port();
        let _ = firewall::sync(lan_on, gw_port, hotspot_only, cfg.disable_firewall);

        let log_out = OpenOptions::new()
            .create(true)
            .append(true)
            .open(cfg.log_file())
            .map_err(|e| format!("open log: {e}"))?;
        let log_err = log_out
            .try_clone()
            .map_err(|e| format!("clone log fd: {e}"))?;

        let started = Instant::now();
        let mut child = Command::new(cfg.magpie_bin());
        child
            .args([
                "web",
                "--addr",
                &cfg.ui_addr(),
                "--no-open",
                "--gateway",
            ])
            .stdin(Stdio::null())
            .stdout(Stdio::from(log_out))
            .stderr(Stdio::from(log_err));
        apply_common_env(&mut child, cfg, &token);

        let mut child = child
            .spawn()
            .map_err(|e| format!("spawn {}: {e}", cfg.magpie_bin().display()))?;
        let cpid = child.id();
        let _ = fs::write(cfg.pid_file(), format!("{cpid}\n"));
        process::set_oom_score_adj(cpid, -500);

        let status = child.wait();
        let _ = fs::remove_file(cfg.pid_file());

        if cfg.disable_file().exists() || cfg.stop_file().exists() {
            break;
        }
        if started.elapsed() >= Duration::from_secs(60) {
            backoff_secs = 2;
        }
        let code = status
            .map(|s| s.to_string())
            .unwrap_or_else(|e| e.to_string());
        append_log(cfg, &format!("magpie web exited ({code}); restarting in {backoff_secs}s"));
        thread::sleep(Duration::from_secs(backoff_secs));
        backoff_secs = match backoff_secs {
            2 => 5,
            5 => 10,
            _ => 30,
        };
    }

    let _ = fs::remove_file(cfg.pid_file());
    let _ = fs::remove_file(cfg.sup_pid_file());
    if !cfg.disable_firewall {
        let _ = firewall::clear();
    }
    Ok(())
}

fn cmd_start(cfg: &ModuleConfig) -> Result<(), String> {
    cfg.ensure_dirs().map_err(|e| format!("ensure dirs: {e}"))?;
    let _ = fs::remove_file(cfg.stop_file());
    if net::ui_healthy(cfg.ui_port) {
        println!("running ({})", cfg.ui_addr());
        return Ok(());
    }
    let self_exe = env::current_exe().map_err(|e| format!("current_exe: {e}"))?;
    Command::new(self_exe)
        .args(["supervise", "--now"])
        .env("MODDIR", &cfg.mod_dir)
        .env("DATA_DIR", &cfg.data_dir)
        .stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null())
        .spawn()
        .map_err(|e| format!("spawn supervisor: {e}"))?;

    for _ in 0..60 {
        if net::ui_healthy(cfg.ui_port) {
            println!("started ({})", cfg.ui_addr());
            return Ok(());
        }
        thread::sleep(Duration::from_millis(500));
    }
    Err(format!(
        "failed to become healthy on {}; check {}",
        cfg.ui_addr(),
        cfg.log_file().display()
    ))
}

fn cmd_stop(cfg: &ModuleConfig) -> Result<(), String> {
    let _ = fs::create_dir_all(cfg.run_dir());
    let _ = fs::write(cfg.stop_file(), b"1\n");
    process::kill_pid_file(&cfg.sup_pid_file(), "supervise");
    process::kill_pid_file(&cfg.pid_file(), "web");
    if !cfg.disable_firewall {
        let _ = firewall::clear();
    }
    println!("stopped");
    Ok(())
}

fn cmd_restart(cfg: &ModuleConfig) -> Result<(), String> {
    cmd_stop(cfg)?;
    cmd_start(cfg)
}

fn cmd_status(cfg: &ModuleConfig, args: &[String]) -> Result<(), String> {
    let want_json = args.iter().any(|a| a == "--json");
    let running = net::ui_healthy(cfg.ui_port);
    let pid = process::read_pid(&cfg.pid_file()).unwrap_or(0);
    let lan = cfg.read_lan_enabled();
    let hotspot_only = cfg.read_hotspot_only();
    let gw_port = cfg.read_effective_gateway_port();
    let clients = net::read_hotspot_clients();

    if want_json {
        let clients_json: Vec<String> = clients.iter().map(|c| c.to_json()).collect();
        println!(
            r#"{{"running":{},"pid":{},"uiAddr":"{}","gatewayPort":{},"lan":{},"hotspotOnly":{},"clients":[{}]}}"#,
            running,
            pid,
            json_escape(&cfg.ui_addr()),
            gw_port,
            lan,
            hotspot_only,
            clients_json.join(",")
        );
    } else if running {
        println!(
            "running pid={} ui=http://{} gateway=http://127.0.0.1:{} lan={} hotspotOnly={} clients={}",
            if pid > 0 { pid.to_string() } else { "unknown".into() },
            cfg.ui_addr(),
            gw_port,
            if lan { "on" } else { "off" },
            if hotspot_only { "on" } else { "off" },
            clients.len()
        );
    } else {
        println!("stopped ui=http://{}", cfg.ui_addr());
        return Err("not running".into());
    }
    Ok(())
}

fn cmd_hotspot(cfg: &ModuleConfig, args: &[String]) -> Result<(), String> {
    let action = args
        .first()
        .map(String::as_str)
        .filter(|s| !s.starts_with('-'))
        .unwrap_or("status");

    let mut hotspot_only_flag: Option<bool> = None;
    for a in args {
        match a.as_str() {
            "--hotspot-only" => hotspot_only_flag = Some(true),
            "--lan-all" => hotspot_only_flag = Some(false),
            _ => {}
        }
    }
    if let Some(ho) = hotspot_only_flag {
        cfg.save_hotspot_only(ho)
            .map_err(|e| format!("save android-gateway.json: {e}"))?;
    }

    let token = cfg.read_token().unwrap_or_default();
    let target_lan = match action {
        "on" => Some(true),
        "off" => Some(false),
        "status" => None,
        other => return Err(format!("unknown hotspot subcommand: {other}")),
    };

    if let Some(on) = target_lan {
        let mut cmd = Command::new(cfg.magpie_bin());
        cmd.args(["lan", if on { "on" } else { "off" }]);
        apply_common_env(&mut cmd, cfg, &token);
        let out = cmd
            .output()
            .map_err(|e| format!("run magpie lan: {e}"))?;
        if !out.status.success() {
            return Err(format!(
                "magpie lan failed: {}",
                String::from_utf8_lossy(&out.stderr).trim()
            ));
        }
    }

    let lan = cfg.read_lan_enabled();
    let hotspot_only = cfg.read_hotspot_only();
    let gw_port = cfg.read_effective_gateway_port();
    let fw = firewall::sync(lan, gw_port, hotspot_only, cfg.disable_firewall);
    let clients = net::read_hotspot_clients();
    let clients_json: Vec<String> = clients.iter().map(|c| c.to_json()).collect();

    println!(
        r#"{{"lan":{},"hotspotOnly":{},"gatewayPort":{},"firewall":{},"clients":[{}]}}"#,
        lan,
        hotspot_only,
        gw_port,
        fw.to_json(),
        clients_json.join(",")
    );
    Ok(())
}

fn cmd_web_info(cfg: &ModuleConfig) -> Result<(), String> {
    let running = net::ui_healthy(cfg.ui_port);
    let token = cfg.read_token().unwrap_or_default();
    let url = if token.is_empty() {
        format!("http://{}", cfg.ui_addr())
    } else {
        format!("http://{}/?k={}", cfg.ui_addr(), token)
    };
    println!(
        r#"{{"running":{},"uiAddr":"{}","gatewayPort":{},"token":"{}","url":"{}"}}"#,
        running,
        json_escape(&cfg.ui_addr()),
        cfg.read_effective_gateway_port(),
        json_escape(&token),
        json_escape(&url)
    );
    Ok(())
}

fn cmd_gen_token(args: &[String]) -> Result<(), String> {
    let mut path: Option<String> = None;
    let mut i = 0;
    while i < args.len() {
        if args[i] == "--file" {
            i += 1;
            path = args.get(i).cloned();
        } else if let Some(v) = args[i].strip_prefix("--file=") {
            path = Some(v.to_string());
        }
        i += 1;
    }
    let Some(file) = path else {
        return Err("gen-token requires --file <path>".into());
    };
    let tok = process::gen_token_hex().map_err(|e| format!("generate token: {e}"))?;
    write_atomic_0600(std::path::Path::new(&file), format!("{tok}\n").as_bytes())
        .map_err(|e| format!("write {file}: {e}"))?;
    Ok(())
}

fn cmd_open(cfg: &ModuleConfig) -> Result<(), String> {
    let token = cfg
        .read_token()
        .ok_or_else(|| format!("missing access token at {}", cfg.token_file().display()))?;
    let url = format!("http://{}/?k={}", cfg.ui_addr(), token);
    match net::open_url(&url) {
        Ok(_) => {
            println!("opened http://{}", cfg.ui_addr());
            Ok(())
        }
        Err(_) => {
            println!("Open this URL on the phone browser: {url}");
            Ok(())
        }
    }
}

fn cmd_open_url(args: &[String]) -> Result<(), String> {
    let Some(url) = args.first() else {
        return Err("open-url requires <url>".into());
    };
    net::open_url(url).map(|_| ())
}

fn cmd_firewall(cfg: &ModuleConfig, args: &[String]) -> Result<(), String> {
    match args.first().map(String::as_str).unwrap_or("sync") {
        "clear" => {
            let st = firewall::clear();
            println!("{}", st.to_json());
            Ok(())
        }
        "sync" => {
            let st = firewall::sync(
                cfg.read_lan_enabled(),
                cfg.read_effective_gateway_port(),
                cfg.read_hotspot_only(),
                cfg.disable_firewall,
            );
            println!("{}", st.to_json());
            Ok(())
        }
        other => Err(format!("usage: magpie-ctl firewall [sync|clear] (got {other})")),
    }
}

fn cmd_clients() -> Result<(), String> {
    let clients = net::read_hotspot_clients();
    let json: Vec<String> = clients.iter().map(|c| c.to_json()).collect();
    println!("[{}]", json.join(","));
    Ok(())
}

fn cmd_logs(cfg: &ModuleConfig, args: &[String]) -> Result<(), String> {
    let max_lines: usize = args
        .first()
        .and_then(|s| s.parse::<usize>().ok())
        .filter(|&n| n > 0)
        .unwrap_or(100);
    let lines = process::tail_lines(&cfg.log_file(), MAX_TAIL_BYTES, max_lines);
    if lines.is_empty() {
        println!("no log entries at {}", cfg.log_file().display());
    } else {
        for l in lines {
            println!("{l}");
        }
    }
    Ok(())
}
