use std::{
    fs,
    net::{SocketAddr, TcpStream},
    path::{Path, PathBuf},
    sync::Mutex,
    time::Duration,
};

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Manager};
use tauri_plugin_shell::{
    process::{CommandChild, CommandEvent},
    ShellExt,
};

const BACKEND_HOST: &str = "127.0.0.1";
const BACKEND_PORT: u16 = 8765;
const TDX_PORT: u16 = 9010;
const CONFIG_FILE_NAME: &str = "config.json";
const SERVICE_CHECK_TIMEOUT: Duration = Duration::from_millis(300);

#[derive(Default)]
pub struct BackendState {
    child: Mutex<Option<CommandChild>>,
    tdx_child: Mutex<Option<CommandChild>>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
struct AppConfig {
    backend: BackendConfig,
}

impl Default for AppConfig {
    fn default() -> Self {
        Self {
            backend: BackendConfig::default(),
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(default, rename_all = "camelCase")]
struct BackendConfig {
    enabled: bool,
    python: Option<String>,
    #[serde(alias = "app_py")]
    app_py: Option<String>,
    #[serde(alias = "root_dir")]
    root_dir: Option<String>,
    #[serde(alias = "tdx_exe")]
    tdx_exe: Option<String>,
}

impl Default for BackendConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            python: Some("python".to_string()),
            app_py: None,
            root_dir: None,
            tdx_exe: None,
        }
    }
}

pub fn start_if_enabled(app: &AppHandle) {
    let Some((config_path, config)) = load_config(app) else {
        return;
    };

    if !config.backend.enabled {
        eprintln!(
            "[backend] 未启用 Python（配置：{}；修改后重启应用生效）",
            config_path.display()
        );
        return;
    }

    let Some(config_dir) = config_path.parent() else {
        eprintln!("[backend] 无法确定配置目录");
        return;
    };
    start_tdx(app, &config.backend, config_dir);

    if service_is_listening() {
        eprintln!(
            "[backend] {BACKEND_HOST}:{BACKEND_PORT} 已在监听，使用外部服务，不接管"
        );
        return;
    }

    let Some(app_py) = resolve_app_py(&config.backend, config_dir) else {
        return;
    };
    let Some(script_dir) = app_py.parent() else {
        eprintln!("[backend] 无法确定 app.py 的工作目录");
        return;
    };
    let python = config
        .backend
        .python
        .as_deref()
        .map(str::trim)
        .filter(|value| !value.is_empty())
        .unwrap_or("python");

    match spawn_backend(app, python, &app_py, script_dir) {
        Ok(pid) => eprintln!(
            "[backend] 已启动 Python（pid={pid}），脚本={}，工作目录={}",
            app_py.display(),
            script_dir.display()
        ),
        Err(err) => eprintln!("[backend] 启动失败：{err}"),
    }
}

fn load_config(app: &AppHandle) -> Option<(PathBuf, AppConfig)> {
    let config_dir = match app.path().app_config_dir() {
        Ok(dir) => dir,
        Err(err) => {
            eprintln!("[backend] 无法取得应用配置目录：{err}");
            return None;
        }
    };
    let config_path = config_dir.join(CONFIG_FILE_NAME);

    if !config_path.exists() {
        if let Err(err) = fs::create_dir_all(&config_dir) {
            eprintln!(
                "[backend] 创建配置目录失败（{}）：{err}",
                config_dir.display()
            );
            return None;
        }

        let default_config = AppConfig::default();
        let json = match serde_json::to_string_pretty(&default_config) {
            Ok(json) => json,
            Err(err) => {
                eprintln!("[backend] 生成默认配置失败：{err}");
                return None;
            }
        };
        if let Err(err) = fs::write(&config_path, format!("{json}\n")) {
            eprintln!(
                "[backend] 写入默认配置失败（{}）：{err}",
                config_path.display()
            );
            return None;
        }
        eprintln!("[backend] 已生成默认配置：{}", config_path.display());
    }

    let raw = match fs::read_to_string(&config_path) {
        Ok(raw) => raw,
        Err(err) => {
            eprintln!(
                "[backend] 读取配置失败（{}）：{err}",
                config_path.display()
            );
            return None;
        }
    };

    let raw = raw.trim_start_matches('\u{feff}');
    match serde_json::from_str::<AppConfig>(raw) {
        Ok(config) => Some((config_path, config)),
        Err(err) => {
            eprintln!(
                "[backend] 配置解析失败（{}）：{err}",
                config_path.display()
            );
            None
        }
    }
}

fn resolve_app_py(config: &BackendConfig, config_dir: &Path) -> Option<PathBuf> {
    let target = match non_empty(config.app_py.as_deref()) {
        Some(app_py) => PathBuf::from(app_py),
        None => match non_empty(config.root_dir.as_deref()) {
            Some(root_dir) => PathBuf::from(root_dir)
                .join("个股推荐诊断")
                .join("app.py"),
            None => {
                eprintln!(
                    "[backend] 已启用后端，但 config.json 未配置 appPy 或 rootDir；\
                     请填写 app.py 的实际路径，或填写包含“个股推荐诊断/app.py”的项目根目录"
                );
                return None;
            }
        },
    };

    let target = if target.is_absolute() {
        target
    } else {
        config_dir.join(target)
    };

    if !target.is_file() {
        eprintln!("[backend] app.py 不存在：{}", target.display());
        return None;
    }

    Some(target)
}

fn non_empty(value: Option<&str>) -> Option<&str> {
    value.map(str::trim).filter(|value| !value.is_empty())
}

fn service_is_listening() -> bool {
    port_is_listening(BACKEND_PORT)
}

fn port_is_listening(port: u16) -> bool {
    let addr = SocketAddr::from(([127, 0, 0, 1], port));
    TcpStream::connect_timeout(&addr, SERVICE_CHECK_TIMEOUT).is_ok()
}

fn start_tdx(app: &AppHandle, config: &BackendConfig, config_dir: &Path) {
    if port_is_listening(TDX_PORT) {
        eprintln!("[tdx] {BACKEND_HOST}:{TDX_PORT} 已在监听，使用外部服务，不接管");
        return;
    }
    let Some(exe) = resolve_tdx_exe(config, config_dir) else {
        eprintln!("[tdx] 未配置 tdxExe，跳过启动");
        return;
    };
    let Some(work_dir) = exe.parent() else {
        eprintln!("[tdx] 无法确定 TDX 服务的工作目录");
        return;
    };
    match spawn_tdx(app, &exe, work_dir) {
        Ok(pid) => eprintln!("[tdx] 已启动 TDX 服务（pid={pid}），程序={}", exe.display()),
        Err(err) => eprintln!("[tdx] 启动失败：{err}"),
    }
}

fn resolve_tdx_exe(config: &BackendConfig, config_dir: &Path) -> Option<PathBuf> {
    if let Some(exe) = non_empty(config.tdx_exe.as_deref()) {
        let path = PathBuf::from(exe);
        if path.is_absolute() {
            return Some(path);
        }
        let joined = config_dir.join(&path);
        return joined.is_file().then_some(joined);
    }
    let root = non_empty(config.root_dir.as_deref()).map(PathBuf::from)?;
    let candidate = root.join("tdxserver").join("tdxserver.exe");
    candidate.is_file().then_some(candidate)
}

fn spawn_tdx(app: &AppHandle, exe: &Path, work_dir: &Path) -> Result<u32, String> {
    let (mut rx, child) = app
        .shell()
        .command(exe.to_string_lossy().as_ref())
        .current_dir(work_dir)
        .set_process_group(true)
        .kill_on_drop(true)
        .spawn()
        .map_err(|err| format!("无法启动 {}: {err}", exe.display()))?;

    let pid = child.pid();
    let state = app.state::<BackendState>();
    {
        let mut slot = state
            .tdx_child
            .lock()
            .map_err(|_| "TDX 进程状态锁已损坏".to_string())?;
        if let Some(previous) = slot.replace(child) {
            let previous_pid = previous.pid();
            eprintln!("[tdx] 替换旧的 TDX 进程 pid={previous_pid}");
            let _ = previous.kill();
        }
    }

    std::thread::spawn(move || {
        while let Some(event) = rx.blocking_recv() {
            match event {
                CommandEvent::Stdout(line) => {
                    eprintln!("[tdx] {}", String::from_utf8_lossy(&line).trim_end())
                }
                CommandEvent::Stderr(line) => {
                    eprintln!("[tdx] {}", String::from_utf8_lossy(&line).trim_end())
                }
                CommandEvent::Terminated(payload) => {
                    eprintln!("[tdx] 进程退出：{payload:?}");
                    break;
                }
                _ => {}
            }
        }
    });

    Ok(pid)
}

fn spawn_backend(
    app: &AppHandle,
    python: &str,
    app_py: &Path,
    script_dir: &Path,
) -> Result<u32, String> {
    let (mut rx, child) = app
        .shell()
        .command(python)
        .arg(app_py)
        .current_dir(script_dir)
        .env("PYTHONIOENCODING", "utf-8")
        .env("PYTHONUNBUFFERED", "1")
        .set_process_group(true)
        .kill_on_drop(true)
        .spawn()
        .map_err(|err| format!("无法启动 {python}: {err}"))?;

    let pid = child.pid();
    let state = app.state::<BackendState>();
    {
        let mut slot = state
            .child
            .lock()
            .map_err(|_| "后端进程状态锁已损坏".to_string())?;
        if let Some(previous) = slot.replace(child) {
            let previous_pid = previous.pid();
            eprintln!("[backend] 替换旧的后端进程 pid={previous_pid}");
            let _ = previous.kill();
        }
    }

    let label = app_py.display().to_string();
    tauri::async_runtime::spawn(async move {
        while let Some(event) = rx.recv().await {
            match event {
                CommandEvent::Stdout(line) => {
                    eprintln!("[backend {label}] {}", String::from_utf8_lossy(&line));
                }
                CommandEvent::Stderr(line) => {
                    eprintln!("[backend {label}] {}", String::from_utf8_lossy(&line));
                }
                CommandEvent::Error(err) => eprintln!("[backend {label}] {err}"),
                CommandEvent::Terminated(payload) => {
                    eprintln!("[backend {label}] 进程结束: {payload:?}");
                    break;
                }
                _ => {}
            }
        }
    });

    Ok(pid)
}

pub fn stop(app: &AppHandle) {
    let state = app.state::<BackendState>();
    let child = state.child.lock().ok().and_then(|mut slot| slot.take());

    if let Some(child) = child {
        let pid = child.pid();
        match child.kill() {
            Ok(()) => eprintln!("[backend] 已结束 Python（pid={pid}）"),
            Err(err) => eprintln!("[backend] 结束 Python（pid={pid}）失败：{err}"),
        }
    }
}
