import type { F10, Finance } from '../datasource/f10'
import { object, parseJson, utf8Bytes, type ByteDecoder } from '../datasource/http'
import { LEADER_MAP } from '../knowledge'
import type { CoreFiles, DiagnosisMeta, StockKbEntry } from '../types'
import { classifyMv, fixed, fmtYi, peLevel } from './format'

const pct = (value: number | null | undefined) => value == null ? '—' : fixed(value, 2) + '%'
const ratio = (value: number | null) => pct(value === null ? null : value * 100)
const compact = (s: string) => s.replace(/[\p{White_Space}\u001c-\u001f]+/gu, '')
const contains = (s: string, words: readonly string[]) => words.some(w => s.includes(w))
const short = (s: string, n: number) => {
  const chars = Array.from(s)
  return chars.length <= n ? s : chars.slice(0, n).join('') + '…'
}

function tagOf({ pe, pb, total_mv: mv }: DiagnosisMeta, f: Finance | null, industry: string): string {
  const np = f?.np_yoy, rev = f?.rev_yoy, roe = f?.roe
  if (pe !== null && pe <= 0) return '困境反转 / 题材驱动（当前亏损或微利）'
  if (np != null && np >= 30) return '高增长 / 预期驱动'
  if (roe != null && roe >= 15 && np != null && np >= 0) return '稳定 / 高ROE / 机构重仓'
  if (pb !== null && pb < 1.5 && contains(industry, ['银行', '保险', '证券', '公用', '电力', '高速', '港口', '煤炭', '钢铁', '石油', '石化', '建筑'])) {
    return '低估值 / 高股息 / 防御型'
  }
  if (np != null && np >= 10 && rev != null && rev >= 0) return '稳健成长 / 机构关注'
  if (mv !== null && mv < 100e8) return '小盘 / 弹性驱动（题材属性）'
  return '弹性驱动 / 逻辑半明牌'
}

function strategyOf(tag: string): string {
  if (contains(tag, ['稳定', '防御', '高股息'])) return '以估值安全边际与股息率为锚的左侧低吸为主：回调至关键均线 / 前平台分批，'
    + '放量突破前不追高；作为底仓型配置，用时间换空间的思路，不因单日涨跌频繁换手。'
  if (contains(tag, ['高增长', '预期驱动'])) return '右侧趋势确认后参与，业绩验证窗口（财报 / 订单 / 政策落地）前控制仓位，'
    + '逻辑证伪或增速不及预期即离场，不恋战、不补仓摊薄。'
  if (contains(tag, ['小盘', '题材', '困境'])) return '严格止损、快进快出的题材博弈思路：只做有催化、有量能的阶段，'
    + '题材退潮 / 放量滞涨立即离场，不把短线票当长线拿。'
  return '右侧信号确认前控制仓位：逻辑明牌型波段低吸、题材弹性型严格止损，'
    + '以量价与板块资金确认方向，不以单日涨跌定多空。'
}

function indexLink(mv: number | null): string {
  if (mv === null) return '市值口径未获取，指数归属无法判断'
  if (mv >= 1000e8) return '沪深300 / 上证50 等大盘权重指数成分（市值口径）'
  if (mv >= 200e8) return '中证500 / 沪深300 交界，机构与量化均可能参与'
  if (mv >= 50e8) return '中证1000 / 中证500 等中小盘指数成分'
  return '小盘，指数容量有限，走势与中证1000 / 题材板块高度相关'
}

const CACHE_DIR = '个股推荐诊断/cache'
const KB_TEXT_KEYS = [
  'name', 'tag', 'one_liner', 'chain', 'profit', 'imagination', 'anchor', 'bright', 'elasticity',
  'index_link', 'capital', 'peer', 'position', 'strategy',
] as const

function isKbEntry(value: unknown): value is StockKbEntry {
  const entry = object(value)
  return typeof entry.rigid === 'boolean'
    && KB_TEXT_KEYS.every(k => typeof entry[k] === 'string')
    && (['driver', 'risk', 'sources'] as const).every(k => {
      const array = entry[k]
      return Array.isArray(array) && array.every((v: unknown) => typeof v === 'string')
    })
}

export class DynamicKnowledge {
  constructor(
    private readonly f10: F10,
    private readonly today: string,
    private readonly decode: ByteDecoder,
    private readonly files?: CoreFiles,
  ) {}

  private async cached(code: string): Promise<StockKbEntry | null> {
    try {
      const bytes = await this.files?.readBytes(CACHE_DIR + '/' + code + '.json')
      if (!bytes) return null
      const payload = object(parseJson(this.decode(bytes, 'utf-8', 'strict')))
      return payload.date === this.today && isKbEntry(payload.kb) ? payload.kb : null
    } catch {
      return null
    }
  }

  private async cache(code: string, kb: StockKbEntry): Promise<void> {
    try {
      if (!this.files?.writeBytes) return
      await this.files.makeDirectory?.(CACHE_DIR)
      await this.files.writeBytes(CACHE_DIR + '/' + code + '.json', utf8Bytes(JSON.stringify({ date: this.today, kb })))
    } catch {
      // Cache storage failure does not affect a live diagnosis.
    }
  }

  async build(code: string, name: string, industry: string, meta: DiagnosisMeta): Promise<StockKbEntry | null> {
    const hit = await this.cached(code)
    if (hit) return hit

    const s = await this.f10.survey(code)
    const b = await this.f10.business(code)
    const c = await this.f10.concepts(code)
    const f = await this.f10.finance(code)
    const sh = await this.f10.shareholders(code)
    if (!s.profile && !s.scope && !b.items.length && !f) return null

    const ind = s.industry || industry
    const indShort = ind.split('-').at(-1) ?? ''
    const rev = fmtYi(f?.revenue ?? null), np = fmtYi(f?.net_profit ?? null)
    const revYoy = pct(f?.rev_yoy), npYoy = pct(f?.np_yoy), roe = pct(f?.roe)
    const report = f?.report_date || '最新报告期'
    const items = b.items, top = items.slice(0, 3)
    // app.py joins `items[:3]` but skips entries without a name at join time, not at slice time.
    const itemText = top.filter(it => it.name).map(it => it.name + '（占比' + ratio(it.ratio) + '）').join('、')
      || '未获取主营构成'
    const intro = compact(s.profile).split(/[。；]/).filter(Boolean).slice(0, 2).join('。')
    const boards = c.boards.slice(0, 6)
    const segments = ind.split('-')
    const topics = [...new Set(c.topics.filter(t => t !== '经营范围' && !segments.includes(t)))].slice(0, 6)
    const topicText = topics.join('、')
    const holders = sh.holders.slice(0, 3)
    const tag = tagOf(meta, f, ind)
    const finances = '营收' + rev + '（同比' + revYoy + '）、归母净利' + np + '（同比' + npYoy + '）'

    let one_liner = intro ? intro + '。' : ''
    if (items.length) one_liner += '收入结构：' + itemText + '。'
    if (f) one_liner += report + finances + (f.roe === null ? '' : '、加权ROE ' + roe) + '。'
    one_liner ||= '公司基本面数据未获取，以下仅基于行情与行业口径。'

    let chain = (ind || '行业未获取') + ' · 主营构成：' + itemText + '。'
    if (indShort && items.length) chain += '从收入结构看，其产业链位置与盈利重心在「'
      + top.slice(0, 2).map(it => it.name).join(' + ') + '」。'

    const profits: string[] = []
    if (f?.gpm != null) profits.push('销售毛利率 ' + pct(f.gpm))
    if (f?.npm != null) profits.push('销售净利率 ' + pct(f.npm))
    if (f?.roe != null) profits.push('加权ROE ' + roe + '（' + report + '累计）')
    const first = items.at(0)
    if (first?.gpm != null) profits.push('第一大主营「' + first.name + '」毛利率 ' + ratio(first.gpm))
    const profit = profits.join('；') || '财务指标未获取。'

    const signals: string[] = []
    if (topics.length) signals.push('题材标签：' + topicText)
    if (f?.rev_yoy != null && f.np_yoy != null) signals.push('增长：营收同比' + revYoy + '、净利同比' + npYoy)
    const imagination = signals.join('；') || '题材与增长信号未获取。'

    const anchor = holders.length
      ? '前十大股东中：' + holders.map(h => short(h.name, 12) + '（持股' + pct(h.ratio) + '）').join('、') + '。'
      : '十大股东数据未获取，客户与股东绑定关系需以公司公告为准。'

    const driver: string[] = []
    if (topics.length) driver.push('题材驱动：' + topicText)
    if (f?.np_yoy != null || f?.rev_yoy != null) driver.push('业绩驱动：' + report + '营收同比' + revYoy + '、归母净利同比' + npYoy)
    if (b.review) driver.push('经营驱动：' + short(compact(b.review), 60))
    if (!driver.length) driver.push('驱动信号未获取，需以公告 / 题材事件进一步验证')

    const topRatio = first?.ratio || 0
    const bright = !first ? '主营构成未获取，明牌度无法判断'
      : topRatio >= 0.5 ? '主营高度集中（第一大业务占比' + ratio(topRatio) + '），逻辑相对明牌'
        : topRatio >= 0.3 ? '主营较集中（第一大业务占比' + ratio(topRatio) + '），明牌度中等'
          : '主营分散，明牌度较低、想象与验证并存'

    const { pe, pb, total_mv: mv, turnover: turn, amp } = meta
    const large = mv !== null && mv >= 1000e8
    const el: string[] = []
    if (mv !== null) el.push('总市值' + fmtYi(mv) + '（' + classifyMv(mv) + '）')
    if (turn !== null) el.push('换手' + pct(turn))
    if (amp !== null) el.push('振幅' + pct(amp))
    const elasticity = (el.join('；') || '弹性数据未获取。') + (large ? '。大盘权重属性，弹性天然弱于同题材小盘票。' : '')

    let capital = turn !== null && turn >= 5
      ? '换手率' + pct(turn) + ' 偏高，叠加题材属性，游资 / 量化参与概率高'
      : sh.org_num !== null && sh.org_ratio !== null
        ? '机构持仓 ' + Math.trunc(sh.org_num) + ' 家、合计持股 ' + pct(sh.org_ratio) + '，机构定价权较高'
        : large ? '大盘权重（总市值' + fmtYi(mv) + '），机构定价为主，北向 / 公募参与度高'
          : '资金结构需结合龙虎榜与机构持仓进一步确认'
    if (sh.focus) capital += '；股东户数口径 ' + sh.focus

    const leader = LEADER_MAP.find(([key]) => ind.includes(key))?.[1]
    const peer = '所属板块：' + (boards.length ? boards.join('、') : indShort || '未获取') + '。'
      + (leader ? '板块内锚定：' + leader + '。' : '')

    const positionParts: string[] = []
    if (pe !== null) positionParts.push(pe > 0 ? 'PE-TTM ' + fixed(pe, 2) + '（' + peLevel(pe) + '水位）' : '当前亏损（PE 为负）')
    if (pb !== null) positionParts.push('PB ' + fixed(pb, 2) + (pb < 1 ? '（破净）' : ''))
    if (f) positionParts.push(report + '：' + finances)
    const position = positionParts.join('；') || '估值数据未获取。'

    const risk: string[] = []
    if (f?.debt_ratio != null && f.debt_ratio > 80 && !contains(ind, ['银行', '保险', '证券', '地产'])) {
      risk.push('资产负债率' + pct(f.debt_ratio) + '，杠杆偏高（对非金融行业需警惕）')
    }
    if (f?.np_yoy != null && f.np_yoy < 0) {
      risk.push(report + '归母净利同比' + npYoy + '，增长失速')
      if (f.rev_yoy != null && f.rev_yoy > 0) risk.push('增收不增利（营收增长但净利下滑），盈利质量需关注')
    }
    if (pe !== null && pe <= 0) risk.push('当前亏损，估值无法用 PE 衡量，风险收益比依赖题材催化')
    if (!risk.length) risk.push('暂未从公开财务指标识别到明显财务风险，但仍需结合公告 / 减持 / 订单进一步验证')
    risk.push('动态抓取口径可能与该股实际业务结构存在偏差，关键结论请以公告 / 年报为准')

    const kb: StockKbEntry = {
      name: name || s.org_name || code, tag: tag + '（联网动态画像）', one_liner, chain, profit, imagination,
      rigid: contains(ind, ['银行', '公用', '电力', '食品', '医药', '高速']),
      anchor, driver, bright, elasticity, index_link: indexLink(mv), capital, peer, position,
      strategy: strategyOf(tag), risk, sources: [
        '东方财富 F10：公司资料 / 主营构成 / 核心题材 / 财务主指标 / 十大股东（联网动态抓取，时点 ' + this.today + '）',
        '财务数据报告期：' + report + '（数据来源：东财 F10 主要财务指标接口）',
        '实时行情：新浪财经 / 东方财富 / 腾讯行情（见数据时点）',
      ],
    }
    await this.cache(code, kb)
    return kb
  }
}
