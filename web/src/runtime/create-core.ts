import { createCore, type StockMarketCore, type HttpTransport } from '../core'
import type { ByteDecoder, Gunzip } from '../core/datasource/http'

const decodeBytes: ByteDecoder = (bytes, encoding, errors) => {
  const fatal = errors === 'strict'
  const label = encoding === 'gbk' ? 'gbk' : 'utf-8'
  try {
    return new TextDecoder(label, { fatal }).decode(bytes)
  } catch {
    return new TextDecoder('utf-8', { fatal: false }).decode(bytes)
  }
}

const gunzipBytes: Gunzip = async (bytes) => {
  const ds = new DecompressionStream('gzip')
  const stream = new Blob([bytes.buffer as ArrayBuffer]).stream().pipeThrough(ds)
  const buf = await new Response(stream).arrayBuffer()
  return new Uint8Array(buf)
}

async function detectTransport(): Promise<HttpTransport> {
  const isTauri = '__TAURI_INTERNALS__' in window
  if (isTauri) {
    const { invoke } = await import('@tauri-apps/api/core')
    return async (request) => {
      const headers: Record<string, string> = {}
      for (const [k, v] of Object.entries(request.headers)) headers[k] = v
      const res = await invoke<{ status: number; body: number[] }>('http_request', {
        req: { url: request.url, headers, timeoutMs: request.timeoutMs },
      })
      return { status: res.status, body: Uint8Array.from(res.body) }
    }
  }
  return async (request) => {
    const res = await fetch(request.url, {
      method: 'GET',
      headers: request.headers,
      signal: AbortSignal.timeout(request.timeoutMs),
    })
    return { status: res.status, body: new Uint8Array(await res.arrayBuffer()) }
  }
}

export async function buildCore(): Promise<StockMarketCore> {
  const transport = await detectTransport()
  return createCore({
    transport,
    decode: decodeBytes,
    clock: { now: () => new Date(), sleep: ms => new Promise(r => setTimeout(r, ms)) },
    gunzip: gunzipBytes,
  })
}
