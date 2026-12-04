/**
 * Node host adapters for web/src/core.
 *
 * core/ never calls fetch directly: every network read, byte decode, gunzip, file read
 * and clock read goes through the interfaces implemented here. This file is the Node
 * implementation; the browser and Tauri builds provide their own.
 */
import { createRequire } from 'node:module'
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs'
import { dirname, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const require = createRequire(import.meta.url)
const http = require('node:http')
const https = require('node:https')
const zlib = require('node:zlib')

const HERE = dirname(fileURLToPath(import.meta.url))
export const WEB_ROOT = resolve(HERE, '..', '..')
export const REPO_ROOT = resolve(WEB_ROOT, '..')

function requestOnce(url, headers, timeoutMs) {
  return new Promise((resolvePromise, reject) => {
    const lib = url.startsWith('https:') ? https : http
    const req = lib.request(url, { method: 'GET', headers }, res => {
      const chunks = []
      res.on('data', chunk => chunks.push(chunk))
      res.on('end', () => resolvePromise({
        status: res.statusCode ?? 0,
        headers: res.headers,
        body: Uint8Array.from(Buffer.concat(chunks)),
      }))
      res.on('error', reject)
    })
    req.setTimeout(timeoutMs, () => req.destroy(new Error('timeout')))
    req.on('error', reject)
    req.end()
  })
}

/** Follows redirects the way urllib.request does, so upstream parity is not lost to a 302. */
export const transport = async ({ url, headers, timeoutMs }) => {
  let current = url
  for (let hop = 0; hop < 5; hop++) {
    const res = await requestOnce(current, headers, timeoutMs)
    if (res.status >= 300 && res.status < 400 && res.headers.location) {
      current = new URL(res.headers.location, current).toString()
      continue
    }
    return { status: res.status, body: res.body }
  }
  throw new Error('too many redirects')
}

export const decode = (bytes, encoding, errors) =>
  new TextDecoder(encoding, { fatal: errors === 'strict' }).decode(bytes)

export const gunzip = bytes => Uint8Array.from(zlib.gunzipSync(Buffer.from(bytes)))

export const clock = {
  now: () => new Date(),
  sleep: ms => new Promise(done => setTimeout(done, ms)),
}

/**
 * Reads come from the repository; writes land in an overlay directory so a parity run
 * never mutates 个股推荐诊断/cache in the working tree.
 *
 * Paths under `isolated` are read from the overlay ONLY. Without that, the live Python
 * service writes its own cache into the repository and the TS side would silently hit it,
 * so a "dynamic profile" comparison would never exercise the dynamic assembly at all.
 */
export function makeFiles(overlayRoot, isolated = []) {
  const safe = path => {
    const full = resolve(REPO_ROOT, path)
    if (!full.startsWith(REPO_ROOT)) throw new Error('path escapes the repository: ' + path)
    return full
  }
  const overlaid = path => join(overlayRoot, path)
  const isIsolated = path => isolated.some(prefix => path.startsWith(prefix))
  return {
    async readBytes(path) {
      const mine = overlaid(path)
      if (existsSync(mine)) return Uint8Array.from(readFileSync(mine))
      if (isIsolated(path)) return null
      const real = safe(path)
      return existsSync(real) ? Uint8Array.from(readFileSync(real)) : null
    },
    async listDirectory(path) {
      const real = safe(path)
      if (!existsSync(real)) return null
      return require('node:fs').readdirSync(real)
    },
    async writeBytes(path, bytes) {
      const target = overlaid(path)
      mkdirSync(dirname(target), { recursive: true })
      writeFileSync(target, Buffer.from(bytes))
    },
    async makeDirectory(path) {
      mkdirSync(overlaid(path), { recursive: true })
    },
  }
}

/** The suggestion token lives in app.py; read it instead of duplicating a credential here. */
export function suggestToken() {
  const source = readFileSync(join(REPO_ROOT, '个股推荐诊断', 'app.py'), 'utf8')
  const match = /type=14&token=([^&']+)/.exec(source)
  return match?.[1] ?? undefined
}
