import type { ByteDecoder } from '../datasource/http'
import { parseJson } from '../datasource/http'
import type { CategoryId, CoreFiles, FileResult, JsonValue, RecommendationCategory, RecommendationResult } from '../types'

export const POOL_PATH = '个股推荐诊断/推荐池.json'
const CATEGORY_ORDER: readonly CategoryId[] = ['1', '2', '3', '4']

const jsonObject = (value: JsonValue | undefined): Record<string, JsonValue> | null =>
  value !== null && typeof value === 'object' && !Array.isArray(value) ? value : null

export function recommendationCategories(pool: JsonValue): RecommendationCategory[] {
  const categories = jsonObject(jsonObject(pool)?.categories)
  if (!categories) return []
  return CATEGORY_ORDER.flatMap(id => {
    const data = jsonObject(categories[id])
    return data ? [{ id, data, stocks: Array.isArray(data.stocks) ? data.stocks : [] }] : []
  })
}

export function errorMessage(error: unknown): string {
  return error instanceof Error ? error.message : String(error)
}

export async function readPool(files?: CoreFiles): Promise<FileResult> {
  const bytes = await files?.readBytes(POOL_PATH)
  return bytes
    ? { ok: true, bytes, contentType: 'application/json; charset=utf-8' }
    : { ok: false, status: 404, msg: 'not found' }
}

// V8, SpiderMonkey and WebKit report different offsets and messages for bad JSON.
function poolSyntaxError(input: string): string | null {
  let pos = 0
  const fail = (message: string, at = pos): never => {
    const lines = input.slice(0, at).split('\n')
    const column = Array.from(lines.at(-1) ?? '').length + 1
    const char = Array.from(input.slice(0, at)).length
    throw new Error(message + ': line ' + lines.length + ' column ' + column + ' (char ' + char + ')')
  }
  if (input.startsWith('\ufeff')) {
    return 'Unexpected UTF-8 BOM (decode using utf-8-sig): line 1 column 1 (char 0)'
  }

  const ws = () => {
    while (pos < input.length && /[ \t\n\r]/.test(input[pos])) pos++
  }
  const string = () => {
    const start = pos++
    while (pos < input.length) {
      const ch = input[pos++]
      if (ch === '"') return
      if (ch.charCodeAt(0) < 32) fail('Invalid control character at', pos - 1)
      if (ch === '\\') {
        const esc = input[pos++]
        if (esc === undefined) break
        if (esc === 'u') {
          if (!/^[\da-fA-F]{4}/.test(input.slice(pos, pos + 4))) fail('Invalid \\uXXXX escape', pos - 1)
          pos += 4
        } else if (!'"\\/bfnrt'.includes(esc)) fail('Invalid \\escape', pos - 2)
      }
    }
    fail('Unterminated string starting at', start)
  }

  const number = /-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?/y
  const value = (): void => {
    ws()
    if (input[pos] === '"') { string(); return }
    if (input[pos] === '{') {
      pos++
      ws()
      if (input[pos] === '}') { pos++; return }
      for (;;) {
        if (input[pos] !== '"') fail('Expecting property name enclosed in double quotes')
        string()
        ws()
        if (input[pos] !== ':') fail("Expecting ':' delimiter")
        pos++
        value()
        ws()
        if (input[pos] === '}') { pos++; return }
        if (input[pos] !== ',') fail("Expecting ',' delimiter")
        pos++
        ws()
      }
    }
    if (input[pos] === '[') {
      pos++
      ws()
      if (input[pos] === ']') { pos++; return }
      for (;;) {
        value()
        ws()
        if (input[pos] === ']') { pos++; return }
        if (input[pos] !== ',') fail("Expecting ',' delimiter")
        pos++
      }
    }
    const literal = ['null', 'true', 'false', 'NaN', 'Infinity', '-Infinity']
      .find(word => input.startsWith(word, pos))
    if (literal) { pos += literal.length; return }
    number.lastIndex = pos
    if (number.test(input)) { pos = number.lastIndex; return }
    fail('Expecting value')
  }

  try {
    value()
    ws()
    if (pos < input.length) fail('Extra data')
    return null
  } catch (error) {
    return error instanceof RangeError ? null : errorMessage(error)
  }
}

export async function readRecommendation(decode: ByteDecoder, files?: CoreFiles): Promise<RecommendationResult> {
  try {
    const bytes = await files?.readBytes(POOL_PATH)
    if (!bytes) return { ok: true, pool: null, msg: '推荐池尚未生成' }
    // Python's json.load rejects a UTF-8 BOM, but TextDecoder strips it by default, so the
    // BOM has to be seen in the raw bytes or the divergence disappears silently.
    const hasBom = bytes[0] === 0xef && bytes[1] === 0xbb && bytes[2] === 0xbf
    const text = decode(bytes, 'utf-8', 'strict').replace(/\r\n?/g, '\n')
    try {
      if (hasBom) throw new Error('Unexpected UTF-8 BOM (decode using utf-8-sig): line 1 column 1 (char 0)')
      // JSON.parse admits every JSON type; the envelope must not project the file structure.
      return { ok: true, pool: parseJson(text) as JsonValue }
    } catch (error) {
      return { ok: false, msg: '推荐池读取失败：' + (poolSyntaxError(text) ?? errorMessage(error)) }
    }
  } catch (error) {
    return { ok: false, msg: '推荐池读取失败：' + errorMessage(error) }
  }
}
