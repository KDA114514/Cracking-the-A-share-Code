import type { Eastmoney, EastmoneyMeta } from '../datasource/eastmoney'
import type { F10 } from '../datasource/f10'
import { trim } from '../datasource/http'
import { validCode } from '../datasource/security-id'
import type { Sina } from '../datasource/sina'
import type { Tencent, TencentMetrics } from '../datasource/tencent'
import { ASOF, DISCLAIMER, MARKET_CONTEXT, STOCK_KB, sectorProfile } from '../knowledge'
import type {
  CoreClock, DiagnoseInput, Diagnosis, DiagnosisMeta, DiagnosisSuccess, MarketEnvironment,
  Quote, SectorRanking, StockKbEntry,
} from '../types'
import type { DynamicKnowledge } from './dynamic-kb'
import { classifyMv, fixed, floatText, fmtYi, peLevel, rounded } from './format'
import { DIAGNOSIS_SYMBOLS, marketEnvironment, rankSectors, sectorHit, sectorNote } from './market'
import { hkIndustryOf, type Resolver } from './resolve'

function fallbackKnowledge(code: string, name: string, industry: string): StockKbEntry {
  const prof = sectorProfile(industry)
  const tag = prof.rigid ? '稳定 / 刚需 / 逻辑相对明牌' : '弹性驱动 / 逻辑半明牌'
  return {
    name: name || code,
    tag: tag + '（行业口径推演，暂无个股级档案）',
    one_liner: '由于本地档案库尚未收录 ' + (name || code) + ' 的个股级资料，'
      + '以下判断按「' + industry + '」的行业共性推演，'
      + '不代入该公司的客户绑定、股东结构与订单细节；请以公司公告与研报为准。',
    chain: industry + ' · ' + prof.position + '。' + prof.feature + '。',
    profit: '利润空间' + prof.profit + '、稳定性' + prof.stability + '。',
    imagination: '想象力' + prof.imagination + '。',
    rigid: prof.rigid,
    anchor: '未获取该公司的客户集中度、大股东与锚定龙头信息，不做推断。',
    driver: ['行业层面：' + prof.feature, '个股层面：需以公司订单/公告/财报验证'],
    bright: '无法判断（缺少个股级资料）。',
    elasticity: '按行业口径：' + prof.feature + '。',
    index_link: '跟随 ' + industry + ' 所属板块 beta。',
    capital: '未获取该股资金结构，不做推断。',
    peer: '未获取板块内可比公司与锚定龙头，不做推断。',
    position: '见下方实时行情快照（若未获取则以行情终端为准）。',
    strategy: '行业口径下的通用基调：右侧信号确认前控制仓位，'
      + '逻辑明牌型宜波段低吸、题材弹性型宜严格止损，不以单日涨跌定方向。',
    risk: ['个股级资料缺失，本诊断不含客户/股东/订单层面的风险识别', '行业口径可能与该个股实际业务结构不符'],
    sources: ['行业产业链知识库 SECTOR_KB（口径截至 ' + ASOF + '）', '实时行情：新浪财经 / 东方财富 / 腾讯行情（见数据时点）'],
  }
}

function quoteAmount(q: Quote): number | null {
  return typeof q.amount === 'number' || typeof q.amount === 'boolean' ? Number(q.amount) : null
}

function snapshot(q: Quote | null, meta: DiagnosisMeta): string {
  if (!q) return '实时行情未获取（可能非交易时段或接口限流），'
    + '以下价格相关的短线判断请务必以行情终端为准；档案与逻辑部分不受影响。'
  const price = fixed(q.price, 2), change = fixed(q.chg_pct, 2, true), amount = fmtYi(quoteAmount(q))
  if (meta.turnover === null) return `现价 ${price} 元（${change}%），成交额 ${amount}`
  return `现价 ${price} 元（${fixed(q.chg, 2, true)} / ${change}%），`
    + `昨收 ${fixed(q.prev_close, 2)}、今开 ${fixed(q.open, 2)}，`
    + `最高/最低 ${fixed(q.high, 2)}/${fixed(q.low, 2)}，成交额 ${amount}，`
    + `换手率 ${fixed(meta.turnover, 2)}%`
}

function mainline(industry: string, name: string, sectors: SectorRanking): string {
  const hot = sectorHit(industry, sectors.hot)
  if (hot) return `${name} 所属「${hot[0]}」板块今日领涨（${fixed(hot[1], 2, true)}%），正处在资金主线方向。`
  const cold = sectorHit(industry, sectors.cold)
  if (cold) return `${name} 所属「${cold[0]}」板块今日领跌（${fixed(cold[1], 2, true)}%），短线承压，需等资金回流。`
  if (industry && industry !== '未获取' && industry !== '—') return `${name} 所属「${industry}」不在今日领涨/领跌前列，`
    + '跟随大盘与板块自身节奏，缺少板块级合力。'
  return `${name} 所属行业未获取，主线定位以板块资金流为准。`
}

function part1(kb: StockKbEntry, q: Quote | null, meta: DiagnosisMeta, env: MarketEnvironment): string[] {
  return [
    `【市场环境】${env.date || MARKET_CONTEXT.date} ${env.note}；${env.style || MARKET_CONTEXT.style}。`,
    `【板块温度】${sectorNote(env)}。`,
    `【主线定位】${mainline(meta.industry, kb.name, env)}`,
    `【个股当日】${snapshot(q, meta)}。行业 ${meta.industry}，`
      + `总市值 ${fmtYi(meta.total_mv)}（${meta.mv_class}）、PE ${floatText(meta.pe)}（${meta.pe_level}水位）。`,
  ]
}

const numbered = (items: readonly string[], separator: string) => items.map((s, i) => `（${i + 1}）${s}${separator}`).join('')

function part2(kb: StockKbEntry, q: Quote | null, meta: DiagnosisMeta): string[] {
  return [
    '【一句话本质】' + kb.one_liner,
    '【标签】' + kb.tag,
    '【产业链】' + kb.chain,
    '【利润空间】' + kb.profit,
    '【想象力】' + kb.imagination,
    '【客户/股东】' + kb.anchor,
    '【驱动】' + numbered(kb.driver, '。'),
    '【明牌度】' + kb.bright,
    '【弹性】' + kb.elasticity,
    '【指数关联】' + kb.index_link,
    '【资金参与】' + kb.capital,
    '【板块位置】' + kb.peer,
    '【估值位置】' + kb.position + (q ? ' 实时：' + snapshot(q, meta) + '。' : ''),
    '【风险】' + numbered(kb.risk, '。'),
    '【来源】' + kb.sources.join('；') + '（数据截止 ' + ASOF + '）',
  ]
}

function tradingPosition(chg: number | undefined): string {
  if (chg === undefined) return '无法判定（实时行情未获取）。请以行情终端确认位置后再套用下方情景。'
  if (chg >= 6) return '强势启动 / 接近高位加速。远离 5 日线且放量，追高赔率变差，重点是次日承接。'
  if (chg >= 2) return '偏强启动（趋势中继或右侧确认）。需确认放量突破与板块资金同步净流入。'
  if (chg > -2) return '震荡整固 / 方向未明。正常换手，不宜无信号加仓。'
  return '走弱 / 下跌反抽待验证。5 日线下方无量的反弹通常是反抽而非反转。'
}

function part3(kb: StockKbEntry, q: Quote | null, meta: DiagnosisMeta): string[] {
  const hi = q ? fixed(q.high, 2) : '今日高点', lo = q ? fixed(q.low, 2) : '今日低点'
  return [
    '【当前位置】' + tradingPosition(q?.chg_pct),
    '【策略基调】' + kb.strategy,
    `【估值约束】PE ${floatText(meta.pe)}（${meta.pe_level}）、总市值 ${fmtYi(meta.total_mv)}（${meta.mv_class}）、行业 ${meta.industry}。`,
    `【强势延续】放量站稳 ${hi} 上方且板块资金续净流入 → 持仓续持，空仓只用 10-20% 试错仓参与，`
      + `止损放 ${lo} 或 5 日线；换手 >15% 且放量滞涨先减一半。`,
    `【震荡整固】缩量横盘、不破 ${lo} → 维持底仓，以 5/10 日线为生命线；`
      + '连续 3-5 日不涨（时间止损）则降仓换主线。',
    `【走弱破位】放量跌破 ${lo}，或催化证伪 / 板块转弱 / 锚定龙头负反馈 → `
      + '短线离场，等回踩 MA20/MA60 再评估；不补仓摊薄。',
    '【分仓】试错 10-20% → 确认 +20-30% → 加仓 +20-30%；重仓 >70% 仅「极强势 + 大盘支持」同时成立才考虑。',
    '【失效】' + numbered(kb.risk.slice(0, 3), '；') + '或板块资金持续净流出、锚定龙头负反馈。任一触发按走弱破位处理。',
    DISCLAIMER,
  ]
}

export interface DiagnosisDependencies {
  resolver: Resolver
  eastmoney: Eastmoney
  sina: Sina
  tencent: Tencent
  f10: F10
  dynamic: DynamicKnowledge
  clock: CoreClock
}

export async function diagnose(input: string | DiagnoseInput, deps: DiagnosisDependencies): Promise<Diagnosis> {
  const text = trim(typeof input === 'string' ? input : input.q || input.code || '')
  if (!text) return { ok: false, msg: '请输入股票名称或 6 位 A 股代码' }
  const resolved = await deps.resolver.resolve(text)
  if (!resolved) return {
    ok: false,
    msg: `未能识别「${text}」。可输入股票名称、6 位 A 股代码或 5 位港股代码（如 腾讯控股 / 00700）。`,
  }
  let { code, matched } = resolved
  let source: string = resolved.source
  const isHk = resolved.market === 'hk'
  let q: Quote | null, e: EastmoneyMeta, t: TencentMetrics, industry: string
  if (isHk) {
    q = await deps.tencent.hkStock(code)
    e = await deps.eastmoney.stock(code, true)
    t = { turnover: e.turnover }
    industry = hkIndustryOf(q?.name || matched || code) || e.industry || '港股'
    if (q && e.amount != null) q.amount = e.amount
    if (!e.pe && q?.pe) e.pe = q.pe
    if (!e.total_mv && q?.total_mv) e.total_mv = q.total_mv
  } else {
    if (!validCode(code)) return { ok: false, msg: `解析到的代码 ${code} 不是有效的 6 位 A 股代码。` }
    q = await deps.sina.stock(code)
    if (!q || (q.price || 0) <= 0) {
      const legacyName = q?.name || ''
      if (legacyName) {
        const moved = await deps.resolver.resolve(legacyName)
        if (moved && moved.market === 'a' && moved.code !== code) {
          code = moved.code
          matched = moved.matched || matched
          source = `${source}（${moved.source}）`
          q = await deps.sina.stock(code)
        }
      }
    }
    if (!q || (q.price || 0) <= 0) q = await deps.eastmoney.quote(code)
    e = await deps.eastmoney.stock(code)
    t = await deps.tencent.stock(code)
    industry = e.industry || ''
    if (!industry) {
      const industryF10 = await deps.f10.industry(code)
      industry = industryF10.industry3 || industryF10.industry_short || '（未获取）'
    }
  }

  const local = STOCK_KB[code]
  if (!q || (q.price || 0) <= 0) {
    return { ok: false, msg: `${code} 未查到有效行情。请确认是 A 股个股代码（6 位；688 科创板、4/8/9 北交所），ETF/基金/债券不支持诊断。` }
  }
  const rawName = q?.name || matched || e.name || local?.name || code
  const name = trim(rawName.replace(/[（(](?:已迁移|已切换|已退市|退市|已转板)[）)]$/, '')) || rawName
  const total_mv = (e.total_mv || t.total_mv) ?? null
  const float_mv = (e.float_mv || t.float_mv) ?? null
  const pe = e.pe ?? t.pe ?? null, pb = e.pb ?? t.pb ?? null
  let turnover = t.turnover ?? null
  if (turnover === null && float_mv && q) turnover = (quoteAmount(q) || 0) / float_mv * 100
  let amp = t.amp ?? null
  if (amp === null && q?.prev_close && q.high && q.low) amp = (q.high - q.low) / q.prev_close * 100
  const meta: DiagnosisMeta = {
    pe, pb, total_mv, float_mv, industry, board: e.board || '—', pe_level: peLevel(pe),
    mv_class: classifyMv(total_mv), turnover, amp,
  }

  let kb_mode: DiagnosisSuccess['kb_mode'] = 'fallback'
  let kb: StockKbEntry | null = null
  if (!isHk) {
    kb = local ?? null
    if (kb) kb_mode = 'local'
    else {
      kb = await deps.dynamic.build(code, name, industry, meta)
      if (kb) kb_mode = 'dynamic'
    }
  }
  kb ??= fallbackKnowledge(code, name, industry)

  const market = await deps.sina.indices(DIAGNOSIS_SYMBOLS)
  const env = marketEnvironment(market, q, deps.clock.now())
  const sectors = await rankSectors(deps.eastmoney, deps.sina, ms => deps.clock.sleep(ms))
  const market_env = { ...env, ...sectors }

  return {
    ok: true, code, name, deep: kb_mode !== 'fallback', kb_mode, resolve: source, matched, quote: q,
    extra: {
      industry, board: meta.board, total_mv: fmtYi(total_mv), float_mv: fmtYi(float_mv),
      pe, pb, pe_level: meta.pe_level, turnover: turnover ? rounded(turnover, 2) : null,
      mv_class: meta.mv_class, amp: amp ? rounded(amp, 2) : null,
    },
    part1: part1(kb, q, meta, market_env), part2: part2(kb, q, meta), part3: part3(kb, q, meta),
    market, market_env,
    asof: q?.date ? q.date + ' ' + q.time : isHk ? '港股实时行情（最新）' : '档案资料截至 ' + ASOF,
    kb_sources: kb.sources,
  }
}
