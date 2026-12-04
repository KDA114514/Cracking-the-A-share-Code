mod backend;
mod http_command;
mod proxy;

use tauri::{Manager, PhysicalPosition, RunEvent};

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    let mut builder = tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .manage(backend::BackendState::default())
        .invoke_handler(tauri::generate_handler![http_command::http_request]);

    if !tauri::is_dev() {
        builder = builder.register_asynchronous_uri_scheme_protocol("tauri", proxy::handle);
    }

    builder
        .setup(|app| {
            show_main_window(app.handle());
            backend::start_if_enabled(app.handle());
            Ok(())
        })
        .build(tauri::generate_context!())
        .expect("error while building tauri application")
        .run(|app_handle, event| {
            if let RunEvent::Exit = event {
                backend::stop(app_handle);
            }
        });
}

fn show_main_window<R: tauri::Runtime>(app: &tauri::AppHandle<R>) {
    let Some(window) = app.get_webview_window("main") else {
        eprintln!("[window] 未找到 main 窗口");
        return;
    };

    #[cfg(desktop)]
    #[cfg(desktop)]
    if std::env::args().any(|arg| arg == "--secondary-monitor") {
        match window.primary_monitor() {
            Ok(Some(primary)) => {
                let primary_position = primary.position();
                match window.available_monitors() {
                    Ok(monitors) => {
                        let secondary = monitors.iter().find(|monitor| {
                            let position = monitor.position();
                            position.x != primary_position.x || position.y != primary_position.y
                        });

                        if let Some(monitor) = secondary {
                            let position = monitor.position();
                            match window
                                .set_position(PhysicalPosition::new(position.x, position.y))
                            {
                                Ok(()) => {
                                    if let Err(err) = window.maximize() {
                                        eprintln!("[window] 副屏最大化失败: {err}");
                                    }
                                }
                                Err(err) => {
                                    eprintln!("[window] 移动到副屏失败: {err}");
                                }
                            }
                        } else {
                            eprintln!("[window] 未检测到副屏，按默认尺寸显示");
                        }
                    }
                    Err(err) => eprintln!("[window] 枚举显示器失败: {err}"),
                }
            }
            Ok(None) => eprintln!("[window] 未检测到主显示器，按默认位置显示"),
            Err(err) => eprintln!("[window] 读取主显示器失败: {err}"),
        }
    }

    if let Err(err) = window.show() {
        eprintln!("[window] 显示窗口失败: {err}");
    }
}
