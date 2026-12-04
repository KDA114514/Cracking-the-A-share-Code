import type { HttpClient } from '../datasource/http'
import type { CoreFiles, FileResult, ReportKind, ReportSyncResult } from '../types'
import { localDate } from './format'
import { errorMessage, POOL_PATH } from './recommend'

const REPORTS: Readonly<Record<ReportKind, { directory: string; prefix: string }>> = {
  close: { directory: '收盘报告', prefix: '收盘简报' },
  policy: { directory: '政策舆情报告', prefix: '政策舆情雷达' },
  recommend: { directory: '个股推荐', prefix: '推荐池' },
}
const ORDER: readonly ReportKind[] = ['close', 'policy', 'recommend']

function greaterName(a: string, b: string): boolean {
  const ca = Array.from(a)
  const cb = Array.from(b)
  for (let i = 0; i < Math.min(ca.length, cb.length); i++) {
    if (ca[i] !== cb[i]) return (ca[i].codePointAt(0) ?? 0) > (cb[i].codePointAt(0) ?? 0)
  }
  return ca.length > cb.length
}

function isReportKind(kind: string): kind is ReportKind {
  return Object.hasOwn(REPORTS, kind)
}

export async function readReport(kind: string, files?: CoreFiles): Promise<FileResult> {
  if (!isReportKind(kind)) return { ok: false, status: 404, msg: '未知报告类型' }
  const { directory, prefix } = REPORTS[kind]
  const names = await files?.listDirectory(directory)
  if (!names) return { ok: false, status: 404, msg: '报告目录不存在' }
  let latest: string | undefined
  for (const name of names) {
    if (name.startsWith(prefix) && name.endsWith('.html') && (!latest || greaterName(name, latest))) latest = name
  }
  if (!latest) return { ok: false, status: 404, msg: '报告尚未生成' }
  const bytes = await files?.readBytes(directory + '/' + latest)
  return bytes
    ? { ok: true, bytes, contentType: 'text/html; charset=utf-8' }
    : { ok: false, status: 404, msg: 'not found' }
}

function reportDate(html: string, now: () => Date): string {
  const match = /20\p{Nd}{2}-\p{Nd}{2}-\p{Nd}{2}/u.exec(html)
  return (match?.[0] ?? localDate(now())).replace(/-/g, '')
}

export async function syncReports(
  cloudBaseUrl: string, http: HttpClient, now: () => Date, files?: CoreFiles,
): Promise<ReportSyncResult> {
  const base = cloudBaseUrl.replace(/\/+$/, '')
  const messages: string[] = []
  let ok = true
  const write = async (path: string, bytes: Uint8Array) => {
    if (!files?.writeBytes) throw new Error('宿主未提供文件写入能力')
    await files.makeDirectory?.(path.slice(0, path.lastIndexOf('/')))
    await files.writeBytes(path, bytes)
  }
  const download = (remote: string) => {
    if (!base) throw new Error('未提供报告同步地址')
    return http.reportBytes(base + '/' + remote)
  }
  for (const kind of ORDER) {
    const remote = kind + '.html'
    const { directory, prefix } = REPORTS[kind]
    try {
      const bytes = await download(remote)
      const date = reportDate(http.decode(bytes, 'utf-8', 'ignore'), now)
      const filename = prefix + '-' + date + '.html'
      await write(directory + '/' + filename, bytes)
      messages.push('[ok] ' + filename + ' <- ' + remote)
    } catch (error) {
      ok = false
      messages.push('[fail] ' + remote + ': ' + errorMessage(error))
    }
  }
  const remote = 'recommend_pool.json'
  try {
    await write(POOL_PATH, await download(remote))
    messages.push('[ok] 推荐池.json <- ' + remote)
  } catch (error) {
    ok = false
    messages.push('[fail] ' + remote + ': ' + errorMessage(error))
  }
  return { ok, messages, status: ok ? 'ALL_OK' : 'SOME_FAILED' }
}
