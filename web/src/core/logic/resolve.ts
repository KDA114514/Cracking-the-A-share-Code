import type { Candidate, ResolvedStock, SuggestionResult } from '../types'
import type { Eastmoney, UpstreamCandidate } from '../datasource/eastmoney'
import type { Sina } from '../datasource/sina'
import { trim } from '../datasource/http'
import { hkCode, validCode } from '../datasource/security-id'
import { HK_INDUSTRIES, HK_NAME_MAP, NAME_MAP } from '../knowledge/name-map'

const cnOnly = (input: string) => input.replace(/[^\u4e00-\u9fff]/g, '')
/** Mirrors `re.sub(r'[\s\*（(].*$', '', text).strip()` from app.py. */
const fuzzyKey = (input: string) => cnOnly(input.replace(/[\p{White_Space}\u001c-\u001f*（(].*$/su, ''))

export function hkIndustryOf(name: string): string {
  return HK_INDUSTRIES.find(([words]) => words.some(word => name.includes(word)))?.[1] ?? '港股'
}

const ownName = (map: Readonly<Record<string, string>>, key: string): string | undefined =>
  Object.hasOwn(map, key) ? map[key] : undefined

type OnlineSource = '东方财富' | '新浪财经'

export class Resolver {
  constructor(
    private readonly eastmoney: Eastmoney,
    private readonly sina: Sina,
    private readonly useSinaFallback = false,
  ) {}

  private async online(text: string): Promise<{ candidates: UpstreamCandidate[]; provider: OnlineSource }> {
    const candidates: UpstreamCandidate[] = await this.eastmoney.suggest(text)
    if (candidates.length || !this.useSinaFallback) return { candidates, provider: '东方财富' }
    return { candidates: await this.sina.suggest(text), provider: '新浪财经' }
  }

  async suggest(input = '', limit = 10): Promise<SuggestionResult> {
    const text = trim(input)
    if (!text) return { ok: true, candidates: [], names: [] }
    const keyCn = fuzzyKey(text)
    const candidates: Candidate[] = []
    const seen = new Set<string>()
    const add = (name: string, code: string, market: Candidate['market'], src: Candidate['src'], exact: boolean) => {
      const id = market + ':' + code
      if (seen.has(id)) return
      seen.add(id)
      candidates.push({ name, code, market, src, exact })
    }
    for (const [market, map, src] of [
      ['a', NAME_MAP, '本地名称库'], ['hk', HK_NAME_MAP, '港股名称库'],
    ] as const) {
      const code = ownName(map, text)
      if (code) add(text, code, market, src, true)
    }
    if (keyCn) {
      for (const [market, map, src] of [
        ['a', NAME_MAP, '本地名称库'], ['hk', HK_NAME_MAP, '港股名称库'],
      ] as const) {
        for (const [name, code] of Object.entries(map)) {
          const nameCn = cnOnly(name)
          if (nameCn && (nameCn === keyCn || (keyCn.length >= 2 && nameCn.includes(keyCn)))) {
            add(name, code, market, src, name === text)
          }
        }
      }
    }
    const online = await this.online(text)
    for (const item of online.candidates) {
      add(item.name, item.code, item.market, online.provider === '东方财富' ? '东方财富在线联想' : '新浪财经在线联想', false)
    }
    const sorted = candidates.sort((a, b) =>
      Number(b.exact) - Number(a.exact) || Number(a.market === 'hk') - Number(b.market === 'hk'))
    const limited = sorted.slice(0, limit)
    return { ok: true, candidates: limited, names: limited.map(item => item.name) }
  }

  async resolve(input: string): Promise<ResolvedStock | null> {
    const text = trim(input)
    if (!text) return null
    const directHk = /^(?:hk[.\p{White_Space}\u001c-\u001f]*)?(\p{Nd}{1,5})$/iu.exec(text)
    if (directHk) return { code: hkCode(directHk[1]), matched: '', source: '港股代码直输', market: 'hk' }
    if (validCode(text)) return { code: text, matched: '', source: '代码直输', market: 'a' }
    const embedded = /(?<!\p{Nd})(\p{Nd}{6})(?!\p{Nd})/u.exec(text)
    if (embedded) return { code: embedded[1], matched: text, source: '文本内代码解析', market: 'a' }

    const keyCn = fuzzyKey(text)
    const aExact = ownName(NAME_MAP, text)
    if (aExact) return { code: aExact, matched: text, source: '本地名称库', market: 'a' }
    const firstFuzzy = (map: Readonly<Record<string, string>>) =>
      keyCn.length >= 2 ? Object.entries(map).find(([name]) => cnOnly(name).includes(keyCn)) : undefined
    const aFuzzy = firstFuzzy(NAME_MAP)
    if (aFuzzy) return { code: aFuzzy[1], matched: aFuzzy[0], source: '本地名称库（汉字模糊）', market: 'a' }
    const hkExact = ownName(HK_NAME_MAP, text)
    if (hkExact) return { code: hkExact, matched: text, source: '港股名称库', market: 'hk' }
    const hkFuzzy = firstFuzzy(HK_NAME_MAP)
    if (hkFuzzy) return { code: hkFuzzy[1], matched: hkFuzzy[0], source: '港股名称库（汉字模糊）', market: 'hk' }

    const { candidates, provider } = await this.online(text)
    // app.py walks the upstream list three times: exact name first, then any A share, then any HK.
    const tCn = cnOnly(text)
    const hit = candidates.find(item => item.name && cnOnly(item.name) === tCn)
      ?? candidates.find(item => item.market === 'a')
      ?? candidates.find(item => item.market === 'hk')
    if (!hit) return null
    return {
      code: hit.code, matched: hit.name, market: hit.market,
      source: provider === '东方财富' ? '东方财富在线检索' : '新浪财经在线检索',
    }
  }
}
