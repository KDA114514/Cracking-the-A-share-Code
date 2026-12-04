import type { Scalar } from '../types'

export interface HttpRequest {
  method: 'GET'
  url: string
  headers: Readonly<Record<string, string>>
  timeoutMs: number
}
export interface HttpResponse {
  status: number
  body: Uint8Array
}
export type HttpTransport = (request: HttpRequest) => Promise<HttpResponse>
export type ByteDecoder = (bytes: Uint8Array, encoding: 'utf-8' | 'gbk', errors: 'ignore' | 'strict') => string
export type Gunzip = (bytes: Uint8Array) => Uint8Array | Promise<Uint8Array>

interface ReadOptions {
  encoding?: 'utf-8' | 'gbk'
  referer?: string
  timeoutMs?: number
  gzip?: boolean
}

export const UA = 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36'
export const F10_REFERER = 'https://emweb.securities.eastmoney.com/'
const EM_REFERER = 'https://quote.eastmoney.com/'

export class HttpClient {
  constructor(
    private readonly transport: HttpTransport,
    readonly decode: ByteDecoder,
    private readonly gunzip?: Gunzip,
  ) {}

  private async request(url: string, headers: Record<string, string>, timeoutMs: number): Promise<Uint8Array> {
    const res = await this.transport({ method: 'GET', url, headers, timeoutMs })
    if (res.status < 200 || res.status >= 300) throw new Error('HTTP Error ' + res.status)
    return res.body
  }

  async text(url: string, opts: ReadOptions = {}): Promise<string> {
    let bytes = await this.request(url, {
      'User-Agent': UA,
      Referer: opts.referer ?? EM_REFERER,
    }, opts.timeoutMs ?? 9000)
    if (opts.gzip && bytes[0] === 0x1f && bytes[1] === 0x8b) {
      if (!this.gunzip) throw new Error('F10 响应为 gzip，需要宿主提供解压能力')
      bytes = await this.gunzip(bytes)
    }
    return this.decode(bytes, opts.encoding ?? 'utf-8', 'ignore')
  }

  async json(url: string, opts?: ReadOptions): Promise<unknown> {
    return parseJson(await this.text(url, opts))
  }

  reportBytes(url: string): Promise<Uint8Array> {
    return this.request(url, { 'User-Agent': 'Mozilla/5.0' }, 30_000)
  }
}

export function utf8Bytes(text: string): Uint8Array {
  const bytes: number[] = []
  for (const ch of text) {
    let n = ch.codePointAt(0) ?? 0
    if (n >= 0xd800 && n <= 0xdfff) n = 0xfffd
    if (n < 0x80) bytes.push(n)
    else if (n < 0x800) bytes.push(0xc0 | (n >> 6), 0x80 | (n & 63))
    else if (n < 0x10000) bytes.push(0xe0 | (n >> 12), 0x80 | ((n >> 6) & 63), 0x80 | (n & 63))
    else bytes.push(0xf0 | (n >> 18), 0x80 | ((n >> 12) & 63), 0x80 | ((n >> 6) & 63), 0x80 | (n & 63))
  }
  return Uint8Array.from(bytes)
}

export function parseJson(text: string): unknown {
  return JSON.parse(text)
}

export function object(value: unknown): Record<string, unknown> {
  return value !== null && typeof value === 'object' && !Array.isArray(value)
    ? value as Record<string, unknown>
    : {}
}

export function rows(value: unknown): Record<string, unknown>[] {
  return Array.isArray(value) ? value.map(object) : []
}

export function str(value: unknown): string {
  return typeof value === 'string' ? value : ''
}

export function scalar(value: unknown): Scalar {
  return typeof value === 'string' || typeof value === 'number' || typeof value === 'boolean' ? value : null
}

export function trim(value: string): string {
  return value.replace(/^[\p{White_Space}\u001c-\u001f]+|[\p{White_Space}\u001c-\u001f]+$/gu, '')
}

/** Python urllib's quote defaults to keeping slash and escapes !'()*. */
export function quoteParam(value: string): string {
  return encodeURIComponent(value)
    .replace(/[!'()*]/g, (c) => '%' + c.charCodeAt(0).toString(16).toUpperCase())
    .replace(/%2F/g, '/')
}

/**
 * Python's float() is what every upstream parser in app.py ultimately calls, so the accepted
 * grammar has to match it, not `Number()`: fullwidth digits and underscores-with-digits are
 * accepted there, while any comma ("1,234.5") raises ValueError. Decimal(), not Number(),
 * keeps the conversion exact.
 */
/** `.5` / `5.` / `1_0.2_5` / `5` / `1_000`, with an optional exponent. A lone `.` does not count. */
const PY_FLOAT_RE = new RegExp(
  '^[+-]?(?:'
  + '(?=[\\p{Nd}.]*\\p{Nd})(?:\\p{Nd}(?:\\p{Nd}|_)*)?\\.(?:\\p{Nd}(?:\\p{Nd}|_)*)?'
  + '|\\p{Nd}(?:\\p{Nd}|_)*'
  + ')(?:[eE][+-]?(?:\\p{Nd}|_)+)?$',
  'u',
)
/** float('inf') / float('nan') are real Python results and reach the response as Infinity / NaN. */
const PY_SPECIAL_RE = /^[+-]?(?:inf|infinity|nan)$/iu

/** Underscores are only legal between digits in Python: 1_000 yes, _1 / 1_ / 1__0 no. */
const underscoreBad = (text: string): boolean =>
  Array.from(text).some((ch, i) => ch === '_'
    && !(/^[0-9]$/.test(text[i - 1] ?? '') && /^[0-9]$/.test(text[i + 1] ?? '')))

/**
 * Unicode decimal digits (`\p{Nd}`) are what `\d` and float() accept in Python. Map each to its
 * ASCII counterpart via the digit-value table instead of Number(), which is NaN for "１".
 * @see https://www.unicode.org/Public/UCD/latest/ucd/extracted/DerivedNumericType.txt
 */
const DIGIT_ZEROS = [
  0x30, 0x660, 0x6f0, 0x7c0, 0x966, 0x9e6, 0xa66, 0xae6, 0xb66, 0xbe6, 0xc66, 0xce6, 0xd66,
  0xe50, 0xed0, 0xf20, 0x1040, 0x1090, 0x17e0, 0x1810, 0x1946, 0x19d0, 0x1a80, 0x1a90, 0x1b50,
  0x1bb0, 0x1c40, 0x1c50, 0xa620, 0xa8d0, 0xa900, 0xa9d0, 0xa9f0, 0xaa50, 0xabf0, 0xff10,
  0x104a0, 0x10d30, 0x11066, 0x110f0, 0x11136, 0x111d0, 0x112f0, 0x11450, 0x114d0, 0x11650,
  0x116c0, 0x11730, 0x118e0, 0x11950, 0x11c50, 0x11d50, 0x11da0, 0x16a60, 0x16ac0, 0x16b50,
  0x1d7ce, 0x1d7d8, 0x1d7e2, 0x1d7ec, 0x1d7f6, 0x1e140, 0x1e2f0, 0x1e950, 0x1fbf0,
]
function digitValue(codePoint: number): number | null {
  for (let i = DIGIT_ZEROS.length - 1; i >= 0; i--) {
    const delta = codePoint - DIGIT_ZEROS[i]
    if (delta >= 0 && delta <= 9) return delta
  }
  return null
}
function asciiDigits(text: string): string {
  let out = ''
  for (const ch of text) {
    const value = digitValue(ch.codePointAt(0) ?? 0)
    out += value === null ? ch : String(value)
  }
  return out
}

export function floatOrNull(value: unknown): number | null {
  if (typeof value === 'number') return Number.isFinite(value) ? value : null
  if (typeof value === 'boolean') return Number(value)
  if (typeof value !== 'string') return null
  const text = trim(value)
  if (PY_SPECIAL_RE.test(text)) {
    const lower = text.toLowerCase()
    const magnitude = lower.endsWith('nan') ? NaN : Infinity
    return lower.startsWith('-') ? -magnitude : magnitude
  }
  if (!PY_FLOAT_RE.test(text) || underscoreBad(text)) return null
  const number = Number(asciiDigits(text.replace(/_/g, '')))
  return Number.isFinite(number) ? number : null
}

/** Python raises out of the parser when float() fails, so callers that must not tolerate gaps use this. */
export function requireFloat(value: unknown): number {
  const number = floatOrNull(value)
  if (number === null) throw new Error('Invalid numeric field')
  return number
}

export function quotedFields(text: string, separator: string): string[] {
  return /="([^"]*)"/.exec(text)?.[1].split(separator) ?? []
}
