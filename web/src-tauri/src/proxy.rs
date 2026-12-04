use std::{
    io::{BufRead, BufReader, Read, Write},
    net::{SocketAddr, TcpStream},
    thread,
    time::Duration,
};

use tauri::{
    http::{
        header::{
            HeaderName, HeaderValue, ACCESS_CONTROL_ALLOW_ORIGIN, CACHE_CONTROL, CONTENT_LENGTH,
            CONTENT_SECURITY_POLICY, CONTENT_TYPE,
        },
        Request, Response, StatusCode,
    },
    Runtime, UriSchemeContext, UriSchemeResponder,
};

const UPSTREAM_ADDR: &str = "127.0.0.1:8765";
const CONNECT_TIMEOUT: Duration = Duration::from_secs(3);
const IO_TIMEOUT: Duration = Duration::from_secs(300);
const MAX_BODY_BYTES: usize = 256 * 1024 * 1024;

pub fn handle<R: Runtime>(
    ctx: UriSchemeContext<'_, R>,
    request: Request<Vec<u8>>,
    responder: UriSchemeResponder,
) {
    let path = request.uri().path().to_string();

    if is_backend_path(&path) {
        thread::spawn(move || responder.respond(forward(request)));
        return;
    }

    match ctx.app_handle().asset_resolver().get(path) {
        Some(asset) => {
            let mut response = Response::new(asset.bytes);
            *response.status_mut() = StatusCode::OK;

            let mime = HeaderValue::from_str(&asset.mime_type)
                .unwrap_or_else(|_| HeaderValue::from_static("application/octet-stream"));
            response.headers_mut().insert(CONTENT_TYPE, mime);
            // Vite 产物的 module script/link 带 crossorigin；WebView2 上文档 origin
            // 可能是 tauri://localhost，而资源请求落在 http://tauri.localhost。
            response
                .headers_mut()
                .insert(ACCESS_CONTROL_ALLOW_ORIGIN, HeaderValue::from_static("*"));

            if let Some(csp) = asset.csp_header {
                if let Ok(value) = HeaderValue::from_str(&csp) {
                    response
                        .headers_mut()
                        .insert(CONTENT_SECURITY_POLICY, value);
                }
            }

            responder.respond(response);
        }
        None => responder.respond(error_response(
            StatusCode::NOT_FOUND,
            "资源不存在".to_string(),
        )),
    }
}

fn is_backend_path(path: &str) -> bool {
    path == "/api"
        || path.starts_with("/api/")
        || path == "/report"
        || path.starts_with("/report/")
}

fn forward(request: Request<Vec<u8>>) -> Response<Vec<u8>> {
    match forward_inner(request) {
        Ok(response) => response,
        Err(err) => error_response(
            StatusCode::BAD_GATEWAY,
            format!("本地后端请求失败：{err}"),
        ),
    }
}

fn forward_inner(request: Request<Vec<u8>>) -> Result<Response<Vec<u8>>, String> {
    let addr: SocketAddr = UPSTREAM_ADDR
        .parse()
        .map_err(|err| format!("上游地址无效: {err}"))?;

    let mut stream = TcpStream::connect_timeout(&addr, CONNECT_TIMEOUT)
        .map_err(|err| format!("连接 {UPSTREAM_ADDR} 失败: {err}"))?;
    stream
        .set_read_timeout(Some(IO_TIMEOUT))
        .map_err(|err| format!("设置读取超时失败: {err}"))?;
    stream
        .set_write_timeout(Some(IO_TIMEOUT))
        .map_err(|err| format!("设置写入超时失败: {err}"))?;

    let method = request.method().clone();
    let path_and_query = request
        .uri()
        .path_and_query()
        .map(|value| value.as_str())
        .unwrap_or("/");
    let body = request.body();
    if body.len() > MAX_BODY_BYTES {
        return Err("请求体超过大小限制".to_string());
    }

    let mut head = format!(
        "{method} {path_and_query} HTTP/1.1\r\nHost: {UPSTREAM_ADDR}\r\nConnection: close\r\n"
    );

    for (name, value) in request.headers() {
        if should_skip_header(name.as_str()) {
            continue;
        }

        if let Ok(value) = value.to_str() {
            head.push_str(name.as_str());
            head.push_str(": ");
            head.push_str(value);
            head.push_str("\r\n");
        }
    }

    if !body.is_empty() || matches!(method.as_str(), "POST" | "PUT" | "PATCH" | "DELETE") {
        head.push_str(&format!("Content-Length: {}\r\n", body.len()));
    }
    head.push_str("\r\n");

    stream
        .write_all(head.as_bytes())
        .map_err(|err| format!("写入请求头失败: {err}"))?;
    stream
        .write_all(body)
        .map_err(|err| format!("写入请求体失败: {err}"))?;
    stream
        .flush()
        .map_err(|err| format!("刷新请求失败: {err}"))?;

    let mut reader = BufReader::new(stream);

    let mut status_line = String::new();
    reader
        .read_line(&mut status_line)
        .map_err(|err| format!("读取状态行失败: {err}"))?;
    if status_line.is_empty() {
        return Err("上游未返回状态行".to_string());
    }

    let status_line = status_line.trim_end_matches(&['\r', '\n'][..]);
    let mut parts = status_line.splitn(3, ' ');
    let version = parts.next().unwrap_or("");
    if !version.starts_with("HTTP/") {
        return Err(format!("上游状态行无效: {status_line}"));
    }
    let status_code = parts
        .next()
        .ok_or_else(|| format!("上游状态行无效: {status_line}"))?
        .parse::<u16>()
        .map_err(|err| format!("上游状态码无效: {err}"))?;
    let status =
        StatusCode::from_u16(status_code).map_err(|err| format!("上游状态码无效: {err}"))?;

    let mut headers: Vec<(String, String)> = Vec::new();
    let mut content_length: Option<usize> = None;
    let mut chunked = false;

    loop {
        let mut line = String::new();
        let read = reader
            .read_line(&mut line)
            .map_err(|err| format!("读取响应头失败: {err}"))?;
        if read == 0 {
            return Err("上游在响应头结束前断开".to_string());
        }

        let line = line.trim_end_matches(&['\r', '\n'][..]);
        if line.is_empty() {
            break;
        }

        let Some((name, value)) = line.split_once(':') else {
            return Err(format!("上游响应头无效: {line}"));
        };
        let name = name.trim();
        let value = value.trim();

        if name.eq_ignore_ascii_case("content-length") {
            let length = value
                .parse::<usize>()
                .map_err(|err| format!("上游 Content-Length 无效: {err}"))?;
            if length > MAX_BODY_BYTES {
                return Err("上游响应体超过大小限制".to_string());
            }
            content_length = Some(length);
        } else if name.eq_ignore_ascii_case("transfer-encoding") {
            chunked = value
                .split(',')
                .any(|part| part.trim().eq_ignore_ascii_case("chunked"));
        }

        if !should_skip_header(name) {
            headers.push((name.to_string(), value.to_string()));
        }
    }

    let body_forbidden = status.is_informational()
        || status == StatusCode::NO_CONTENT
        || status == StatusCode::NOT_MODIFIED;
    let body = if body_forbidden {
        Vec::new()
    } else if chunked {
        read_chunked(&mut reader)?
    } else if let Some(length) = content_length {
        read_exact_body(&mut reader, length)?
    } else {
        let mut body = Vec::new();
        reader
            .by_ref()
            .take(MAX_BODY_BYTES as u64 + 1)
            .read_to_end(&mut body)
            .map_err(|err| format!("读取响应体失败: {err}"))?;
        body
    };

    if body.len() > MAX_BODY_BYTES {
        return Err("上游响应体超过大小限制".to_string());
    }

    let body_length = body.len();
    let mut response = Response::new(body);
    *response.status_mut() = status;

    for (name, value) in headers {
        let (Ok(name), Ok(value)) = (
            HeaderName::from_bytes(name.as_bytes()),
            HeaderValue::from_str(&value),
        ) else {
            continue;
        };
        response.headers_mut().append(name, value);
    }

    response.headers_mut().insert(
        CONTENT_LENGTH,
        HeaderValue::from_str(&body_length.to_string())
            .unwrap_or_else(|_| HeaderValue::from_static("0")),
    );

    Ok(response)
}

fn should_skip_header(name: &str) -> bool {
    matches!(
        name.to_ascii_lowercase().as_str(),
        "connection"
            | "keep-alive"
            | "proxy-authenticate"
            | "proxy-authorization"
            | "proxy-connection"
            | "te"
            | "trailer"
            | "transfer-encoding"
            | "upgrade"
            | "host"
            | "content-length"
            | "expect"
    )
}

fn read_exact_body<R: Read>(reader: &mut R, length: usize) -> Result<Vec<u8>, String> {
    if length > MAX_BODY_BYTES {
        return Err("上游响应体超过大小限制".to_string());
    }

    let mut body = vec![0u8; length];
    reader
        .read_exact(&mut body)
        .map_err(|err| format!("读取响应体失败: {err}"))?;
    Ok(body)
}

fn read_chunked<R: BufRead>(reader: &mut R) -> Result<Vec<u8>, String> {
    let mut body = Vec::new();

    loop {
        let mut size_line = String::new();
        let read = reader
            .read_line(&mut size_line)
            .map_err(|err| format!("读取 chunk 大小失败: {err}"))?;
        if read == 0 {
            return Err("chunked 响应提前结束".to_string());
        }

        let size_text = size_line
            .trim_end_matches(&['\r', '\n'][..])
            .split(';')
            .next()
            .unwrap_or("")
            .trim();
        let size = usize::from_str_radix(size_text, 16)
            .map_err(|err| format!("chunk 大小无效: {err}"))?;

        if size == 0 {
            loop {
                let mut trailer = String::new();
                let read = reader
                    .read_line(&mut trailer)
                    .map_err(|err| format!("读取 chunk trailer 失败: {err}"))?;
                if read == 0 {
                    break;
                }
                if trailer.trim_end_matches(&['\r', '\n'][..]).is_empty() {
                    break;
                }
            }
            break;
        }

        if body.len().saturating_add(size) > MAX_BODY_BYTES {
            return Err("上游响应体超过大小限制".to_string());
        }

        let mut chunk = vec![0u8; size];
        reader
            .read_exact(&mut chunk)
            .map_err(|err| format!("读取 chunk 失败: {err}"))?;
        body.extend_from_slice(&chunk);

        let mut crlf = [0u8; 2];
        reader
            .read_exact(&mut crlf)
            .map_err(|err| format!("读取 chunk 结尾失败: {err}"))?;
        if crlf != *b"\r\n" {
            return Err("chunked 响应缺少 CRLF".to_string());
        }
    }

    Ok(body)
}

fn error_response(status: StatusCode, message: String) -> Response<Vec<u8>> {
    let mut response = Response::new(message.into_bytes());
    *response.status_mut() = status;
    response
        .headers_mut()
        .insert(CONTENT_TYPE, HeaderValue::from_static("text/plain; charset=utf-8"));
    response
        .headers_mut()
        .insert(ACCESS_CONTROL_ALLOW_ORIGIN, HeaderValue::from_static("*"));
    response
        .headers_mut()
        .insert(CACHE_CONTROL, HeaderValue::from_static("no-store"));
    response
}
