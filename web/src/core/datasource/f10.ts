import { F10_REFERER, HttpClient, floatOrNull, object, quoteParam, rows, str, trim } from './http'
import { secucodeOf } from './security-id'

const BASE = F10_REFERER + 'PC_HSF10/'
const TDX_BASE = 'http://127.0.0.1:9010'
const F10_OPTS = { referer: F10_REFERER, timeoutMs: 8000 } as const

export interface IndustryData {
  industry3?: string
  industry_short?: string
  csrc?: string
}

export interface Survey {
  org_name: string | null
  profile: string
  scope: string
  industry: string
  chairman: string
  legal: string
  emp_num: number | string
  list_date: string
}
export interface BusinessItem { name: string; ratio: number | null; gpm: number | null }
export interface Business { items: BusinessItem[]; review: string }
export interface Concepts { boards: string[]; topics: string[] }
export interface Finance {
  report_date: string | null
  revenue: number | null
  net_profit: number | null
  rev_yoy: number | null
  np_yoy: number | null
  gpm: number | null
  npm: number | null
  roe: number | null
  debt_ratio: number | null
  roa: number | null
  eps: number | null
  bps: number | null
}
export interface Holder { name: string; ratio: number | null; rank: number | null; change: number | null }
export interface Shareholders {
  holders: Holder[]
  org_num: number | null
  org_ratio: number | null
  holder_num: number | null
  focus: string
}

export class F10 {
  constructor(private readonly http: HttpClient) {}

  private async tdxIndustry(code: string): Promise<IndustryData> {
    const base = 'http://127.0.0.1:8770'
    const d = await this.http.json(base + '/f10?code=' + code + '&name=' + encodeURIComponent('公司概况')) as { ok?: boolean; content?: string }
    const content = d?.ok ? d.content ?? '' : ''
    const m = /通达信研究行业│([^│]+)│/.exec(content)
    if (!m) return {}
    const industry3 = m[1].trim()
    const m2 = /证监会行业│([^│]+)│/.exec(content)
    return { industry3, industry_short: industry3.split('-').at(-1)?.trim() ?? '', csrc: m2 ? m2[1].trim() : '' }
  }

  async industry(code: string): Promise<IndustryData> {
    try {
      const d = await this.http.json(TDX_BASE + '/industry?code=' + code) as { ok?: boolean; data?: IndustryData }
      if (d?.ok && d.data?.industry_short) return d.data
    } catch {}
    try {
      const tdx = await this.tdxIndustry(code)
      if (tdx.industry_short) return tdx
    } catch {}
    try {
      const prefix = /^[489]/.test(code) ? 'BJ' : code.startsWith('6') ? 'SH' : 'SZ'
      const data = object(await this.http.json(BASE + 'CompanySurvey/PageAjax?code=' + prefix + code, { referer: F10_REFERER, gzip: true }))
      const basic = rows(data.jbzl)[0] ?? {}
      const industry3 = str(basic.EM2016)
      return { industry3, industry_short: industry3.split('-').at(-1) ?? '', csrc: str(basic.INDUSTRYCSRC1) }
    } catch {
      return {}
    }
  }

  private async emweb(page: string, code: string): Promise<Record<string, unknown>> {
    try {
      return object(await this.http.json(BASE + page + '/PageAjax?code=' + secucodeOf(code), { ...F10_OPTS, gzip: true }))
    } catch {
      return {}
    }
  }

  async survey(code: string): Promise<Survey> {
    const data = await this.emweb('CompanySurvey', code)
    const basic = rows(data.jbzl)[0] ?? {}
    return {
      org_name: str(basic.ORG_NAME) || null, profile: trim(str(basic.ORG_PROFILE)),
      scope: trim(str(basic.BUSINESS_SCOPE)), industry: str(basic.EM2016),
      chairman: str(basic.CHAIRMAN), legal: str(basic.LEGAL_PERSON),
      emp_num: typeof basic.EMP_NUM === 'number' && basic.EMP_NUM ? basic.EMP_NUM : str(basic.EMP_NUM),
      list_date: str(basic.LISTING_DATE),
    }
  }

  async business(code: string): Promise<Business> {
    const data = await this.emweb('BusinessAnalysis', code)
    const review = trim(str((rows(data.jyps)[0] ?? {}).BUSINESS_REVIEW))
    const operations = rows(data.zygcfx)
    const latest = operations.reduce((date, row) => str(row.REPORT_DATE) > date ? str(row.REPORT_DATE) : date, '')
    const current = latest ? operations.filter(row => row.REPORT_DATE === latest) : operations
    const ofType = (type: 1 | 2) => current.filter(row => row.MAINOP_TYPE === type || row.MAINOP_TYPE === String(type))
    const products = ofType(2), industries = ofType(1)
    const items = new Map<string, BusinessItem>()
    for (const row of products.length ? products : industries.length ? industries : current) {
      const name = str(row.ITEM_NAME)
      if (name && !items.has(name)) items.set(name, {
        name, ratio: floatOrNull(row.MBI_RATIO), gpm: floatOrNull(row.GROSS_RPOFIT_RATIO),
      })
    }
    return { items: [...items.values()].sort((a, b) => (b.ratio ?? 0) - (a.ratio ?? 0)).slice(0, 5), review }
  }

  async concepts(code: string): Promise<Concepts> {
    const data = await this.emweb('CoreConception', code)
    return {
      boards: rows(data.ssbk).map(row => str(row.BOARD_NAME)).filter(Boolean),
      topics: rows(data.hxtc).map(row => str(row.KEYWORD)).filter(t => t && t !== '经营范围'),
    }
  }

  async finance(code: string): Promise<Finance | null> {
    const filter = quoteParam('(SECUCODE="' + secucodeOf(code) + '")')
    const url = 'https://datacenter.eastmoney.com/securities/api/data/v1/get?'
      + 'reportName=RPT_F10_FINANCE_MAINFINADATA&columns=ALL&filter=' + filter
      + '&pageNumber=1&pageSize=2&source=HSF10&client=PC&sortTypes=-1&sortColumns=REPORT_DATE'
    try {
      const data = object(await this.http.json(url, F10_OPTS))
      const r = rows(object(data.result).data)[0]
      if (!r) return null
      return {
        report_date: str(r.REPORT_DATE_NAME) || null,
        revenue: floatOrNull(r.TOTALOPERATEREVE), net_profit: floatOrNull(r.PARENTNETPROFIT),
        rev_yoy: floatOrNull(r.TOTALOPERATEREVETZ), np_yoy: floatOrNull(r.PARENTNETPROFITTZ),
        gpm: floatOrNull(r.XSMLL), npm: floatOrNull(r.XSJLL), roe: floatOrNull(r.ROEJQ),
        debt_ratio: floatOrNull(r.ZCFZL), roa: floatOrNull(r.ZZCJLL), eps: floatOrNull(r.EPSJB), bps: floatOrNull(r.BPS),
      }
    } catch {
      return null
    }
  }

  async shareholders(code: string): Promise<Shareholders> {
    const data = await this.emweb('ShareholderResearch', code)
    const holders: Holder[] = []
    for (const r of rows(data.sdgd)) {
      const name = str(r.HOLDER_NAME)
      if (name.includes('香港中央结算') || name.toUpperCase().includes('HKSCC')) continue
      holders.push({ name, ratio: floatOrNull(r.HOLD_NUM_RATIO), rank: floatOrNull(r.HOLDER_RANK), change: floatOrNull(r.CHANGE_RATIO) })
      if (holders.length === 5) break
    }
    const org = rows(data.jgcc).find(r => r.ORG_TYPE === '00')
    const total = rows(data.gdrs)[0] ?? {}
    return {
      holders, org_num: floatOrNull(org?.TOTAL_ORG_NUM), org_ratio: floatOrNull(org?.TOTAL_SHARES_RATIO),
      holder_num: floatOrNull(total.HOLDER_TOTAL_NUM), focus: str(total.HOLD_FOCUS),
    }
  }
}
