use std::collections::HashMap;
use std::time::Duration;

#[derive(serde::Deserialize)]
pub struct HttpReq {
    pub url: String,
    #[serde(default)]
    pub headers: HashMap<String, String>,
    #[serde(default)]
    pub timeout_ms: u64,
}

#[derive(serde::Serialize)]
pub struct HttpRes {
    pub status: u16,
    pub body: Vec<u8>,
}

#[tauri::command]
pub async fn http_request(req: HttpReq) -> Result<HttpRes, String> {
    let client = reqwest::Client::builder()
        .timeout(Duration::from_millis(if req.timeout_ms == 0 { 15000 } else { req.timeout_ms }))
        .build()
        .map_err(|e| e.to_string())?;

    let mut builder = client.get(&req.url);
    for (k, v) in &req.headers {
        builder = builder.header(k.as_str(), v.as_str());
    }

    let resp = builder.send().await.map_err(|e| e.to_string())?;
    let status = resp.status().as_u16();
    let body = resp.bytes().await.map_err(|e| e.to_string())?;

    Ok(HttpRes {
        status,
        body: body.to_vec(),
    })
}
