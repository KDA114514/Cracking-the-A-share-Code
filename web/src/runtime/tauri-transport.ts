import { invoke } from '@tauri-apps/api/core'
import type { HttpRequest, HttpResponse } from '../core/datasource/http'

interface RustHttpRes {
  status: number
  body: number[]
}

export async function tauriTransport(request: HttpRequest): Promise<HttpResponse> {
  const headers: Record<string, string> = {}
  for (const [k, v] of Object.entries(request.headers)) headers[k] = v
  const res = await invoke<RustHttpRes>('http_request', {
    req: { url: request.url, headers, timeoutMs: request.timeoutMs },
  })
  return { status: res.status, body: Uint8Array.from(res.body) }
}
