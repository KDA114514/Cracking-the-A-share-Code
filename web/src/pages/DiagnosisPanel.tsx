import { useCallback, useEffect, useRef, useState } from 'react';
import type { Candidate, DiagnosisExtra, DiagnosisSuccess } from '../api/types';
import { htmlText } from '../components/legacyText';
import PartBlock from '../components/PartBlock';
import RefreshFab from '../components/RefreshFab';
import useActiveSection from '../hooks/useActiveSection';
import useDiagnosis from '../hooks/useDiagnosis';
import type { DiagnosisPhase } from '../hooks/useDiagnosis';
import useSearchHistory from '../hooks/useSearchHistory';

const SPINNER_TEXT = '诊断中：正在解析名称、抓取实时行情、装配个股档案并生成长文…';

const QUICK_NAMES = ['通富微电', '泛微网络', '国电南瑞', '沪深300', '恒生科技'];

const PART_IDS = ['dpart1', 'dpart2', 'dpart3'];

// 新结果默认展开第一块：三块全关时用户只看得到三行标题，而 ① 已被标成 current。
const OPEN_FIRST_PART = { dpart1: true };

const PART_TITLES = ['① 市场行为影响', '② 自身炒作逻辑', '③ 短线交易策略'];

const EMPTY_QUERY_TEXT = '请输入股票名称或 6 位 A 股代码';

function fixed2(value: number): string {
  return Number(value).toFixed(2);
}

function QuoteLine({ data }: { data: DiagnosisSuccess }) {
  const quote = data.quote;
  if (!quote) {
    return (
      <div className="kvline muted">
        实时行情未获取（非交易时段或接口限流），档案与逻辑部分不受影响。数据时点：{htmlText(data.asof)}
      </div>
    );
  }
  const cls = quote.chg_pct >= 0 ? 'up' : 'down';
  const sign = quote.chg >= 0 ? '+' : '';
  return (
    <div className="kvline">
      <span className="k">现价</span> <b className={cls}>{fixed2(quote.price)}</b>{' '}
      <span className={cls}>
        {sign + fixed2(quote.chg) + ' / ' + sign + fixed2(quote.chg_pct) + '%'}
      </span>{' '}
      &nbsp;|&nbsp; 昨收 {fixed2(quote.prev_close)} &nbsp;|&nbsp; 成交额{' '}
      {quote.amount ? fixed2(quote.amount / 1e8) + '亿' : '—'} &nbsp;|&nbsp; 数据时点 {htmlText(data.asof)}
    </div>
  );
}

function ExtraLine({ extra }: { extra: Partial<DiagnosisExtra> }) {
  return (
    <div className="kvline">
      <span className="k">行业</span> {htmlText(extra.industry || '—')} &nbsp;|&nbsp;{' '}
      <span className="k">板块</span> {htmlText(extra.board || '—')} &nbsp;|&nbsp;{' '}
      {extra.total_mv ? (
        <>
          <span className="k">总市值</span> {htmlText(extra.total_mv)}（{htmlText(extra.mv_class || '—')}）{' '}
          &nbsp;|&nbsp;{' '}
        </>
      ) : null}
      <span className="k">PE</span> {htmlText(extra.pe == null ? '—' : extra.pe)}
      {extra.pe_quantile != null
        ? `（近 ${extra.pe_window_years || 5} 年 ${(extra.pe_quantile * 100).toFixed(1)}% 分位）`
        : extra.pe_level ? `（${htmlText(extra.pe_level)}）` : ''}
      {' '}&nbsp;|&nbsp; <span className="k">PB</span>{' '}
      {htmlText(extra.pb == null ? '—' : extra.pb)} &nbsp;|&nbsp; <span className="k">换手率</span>{' '}
      {htmlText(extra.turnover == null ? '—' : extra.turnover + '%')}
      {/* 股息率只有中证系指数有；个股与港股指数不渲染这一格，不留一个空 — */}
      {extra.div != null ? (
        <>
          {' '}&nbsp;|&nbsp; <span className="k">股息率</span>{' '}
          {htmlText(extra.div + '%')}
          {extra.div_quantile != null
            ? `（${(extra.div_quantile * 100).toFixed(1)}% 分位）`
            : ''}
        </>
      ) : null}
    </div>
  );
}

function modeText(data: DiagnosisSuccess): string {
  // 指数没有「个股级资料」这个概念，落到下面那句会把指数说成「暂无个股级资料」，
  // 语义不对。指数走的是点位/估值/相对大盘那套，单列一条。
  if (data.kb_mode === '指数') {
    return '指数口径（点位/估值/相对大盘）';
  }
  if (data.kb_mode === 'dynamic') {
    return '个股级画像（联网动态抓取）';
  }
  if (data.kb_mode === 'f10') {
    return '个股级资料（东财港股 F10）';
  }
  return data.deep ? '个股级深度档案（本地知识库）' : '行业口径推演（暂无个股级资料）';
}

interface DiagnosisResultProps {
  data: DiagnosisSuccess;
  openParts: Record<string, boolean>;
  current: string;
  onTogglePart: (id: string) => void;
  onJump: (id: string) => void;
}

function DiagnosisResult({ data, openParts, current, onTogglePart, onJump }: DiagnosisResultProps) {
  const extra: Partial<DiagnosisExtra> = data.extra || {};
  const sources = data.kb_sources || [];
  // 段数由后端决定：个股三段，指数四段（多点位时是估值分位那段）。
  const titles = data.part_titles && data.part_titles.length ? data.part_titles : PART_TITLES;
  const lines = [data.part1, data.part2, data.part3, data.part4 || []];
  const blocks = titles.map((_, i) => ({ id: `dpart${i + 1}`, lines: lines[i] || [] }))
    .filter((b) => b.lines.length > 0);

  return (
    <>
      <div className="card tight">
        <h2>{htmlText(data.name)}（{htmlText(data.code)}）</h2>
        <QuoteLine data={data} />
        <ExtraLine extra={extra} />
        <div className="kvline muted">
          识别方式：{htmlText(data.resolve || '—')}　|　档案：{modeText(data)}
        </div>
      </div>
      <nav className="secnav" aria-label="诊断目录">
        {blocks.map((block, index) => (
          <button
            key={block.id}
            type="button"
            className={current === block.id ? 'on' : undefined}
            aria-current={current === block.id ? 'true' : undefined}
            onClick={() => onJump(block.id)}
          >
            {titles[index]}
          </button>
        ))}
      </nav>
      {blocks.map((block, index) => (
        <PartBlock
          key={block.id}
          id={block.id}
          title={titles[index]}
          lines={block.lines}
          open={Boolean(openParts[block.id])}
          current={current === block.id}
          onToggle={() => onTogglePart(block.id)}
        />
      ))}
      {sources.length ? (
        <div className="card tight">
          <h3>本股档案资料来源</h3>
          <ul className="srclist">
            {sources.map((source, index) => <li key={index}>{htmlText(source)}</li>)}
          </ul>
        </div>
      ) : null}
    </>
  );
}

const MARKET_LABEL: Record<string, string> = { a: 'A股', hk: '港股', idx: '指数' };
const MARKET_SHORT: Record<string, string> = { a: 'A', hk: '港', idx: '指数' };

function MarketTag({ market }: { market: string }) {
  return <span className={'mk ' + htmlText(market)}>{MARKET_SHORT[market] || 'A'}</span>;
}

function CandidateChip({ candidate, active, onPick }: {
  candidate: Candidate; active: boolean; onPick: (candidate: Candidate) => void;
}) {
  return (
    <button
      type="button"
      className={active ? 'cand active' : 'cand'}
      // mousedown 而不是 click：避免输入框先 blur 导致列表在点击生效前就被关掉
      onMouseDown={(event) => { event.preventDefault(); onPick(candidate); }}
      role="option"
      aria-selected={active}
    >
      <MarketTag market={candidate.market} />
      {htmlText(candidate.name) + ' ' + htmlText(candidate.code)}
    </button>
  );
}

export default function DiagnosisPanel({ active }: { active?: boolean }) {
  const diag = useDiagnosis();
  const history = useSearchHistory();
  const [openParts, setOpenParts] = useState<Record<string, boolean>>({});
  const [fieldError, setFieldError] = useState('');
  const [lastQuery, setLastQuery] = useState('');
  const [panelOpen, setPanelOpen] = useState(false);
  const [cursor, setCursor] = useState(0);
  const inputRef = useRef<HTMLInputElement>(null);
  const wrapRef = useRef<HTMLDivElement>(null);
  const pendingRef = useRef<{ name: string; code: string; market: 'a' | 'hk' | 'idx' } | null>(null);
  // 键盘光标走的是「打平后的候选序列」，与分组渲染顺序一致
  const flat: Candidate[] = diag.candidates;
  const phase: DiagnosisPhase = diag.phase;
  const ready = phase === 'ready' && Boolean(diag.result);
  // 指数是四段（含估值分位），个股三段；按后端返回的段数生成 id，别写死。
  const sectionIds = (diag.result?.part_titles?.length
    ? diag.result.part_titles.map((_, i) => `dpart${i + 1}`)
    : PART_IDS);
  const current = useActiveSection(sectionIds, Boolean(active) && ready);

  useEffect(() => {
    if (fieldError) {
      inputRef.current?.focus();
    }
  }, [fieldError]);

  // 诊断成功才记历史：pendingRef 由点选候选时写入，失败的分支不会走到这里
  useEffect(() => {
    if (phase !== 'ready' || !diag.result) {
      return;
    }
    const pending = pendingRef.current;
    if (!pending) {
      return;
    }
    pendingRef.current = null;
    history.push(pending);
    // history.push 是稳定的 useCallback，不进依赖以免每次渲染重跑
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [phase, diag.result]);

  const togglePart = useCallback((id: string) => {
    setOpenParts((prev) => ({ ...prev, [id]: !prev[id] }));
  }, []);

  const jumpTo = useCallback((id: string) => {
    setOpenParts((prev) => ({ ...prev, [id]: true }));
    requestAnimationFrame(() => {
      const el = document.getElementById(id);
      if (el) {
        el.scrollIntoView({ behavior: 'smooth', block: 'start' });
      }
    });
  }, []);

  const runDiagnosis = useCallback((explicit?: string) => {
    const q = (explicit || diag.query).trim();
    if (!q) {
      setFieldError(EMPTY_QUERY_TEXT);
      return;
    }
    setFieldError('');
    setOpenParts(OPEN_FIRST_PART);
    setLastQuery(q);
    diag.diagnose(q);
  }, [diag]);

  const rerun = useCallback(() => {
    if (lastQuery) {
      runDiagnosis(lastQuery);
    }
  }, [lastQuery, runDiagnosis]);

  const pickCandidate = useCallback((candidate: Candidate) => {
    diag.fill(candidate.name);
    diag.hideCandidates();
    setFieldError('');
    setOpenParts(OPEN_FIRST_PART);
    setLastQuery(candidate.code);
    // 历史只在诊断成功后写入（见下方 effect），失败的查询不留痕
    pendingRef.current = { name: candidate.name, code: candidate.code, market: candidate.market };
    diag.diagnose(candidate.code);
  }, [diag]);

  const quickDiag = useCallback((name: string) => {
    diag.fill(name);
    diag.hideCandidates();
    setFieldError('');
    setOpenParts(OPEN_FIRST_PART);
    setLastQuery(name);
    diag.diagnose(name);
  }, [diag]);

  const clearQuery = useCallback(() => {
    diag.changeQuery('');
    setFieldError('');
    inputRef.current?.focus();
  }, [diag]);

  return (
    <>
      <div className="card">
        <h2>个股 / 指数诊断（支持名称或代码）</h2>
        <div className="searchbox">
          <div className="input-wrap" ref={wrapRef}>
            <input
              ref={inputRef}
              id="diag-input"
              type="text"
              autoComplete="off"
              role="combobox"
              aria-expanded={panelOpen}
              aria-autocomplete="list"
              aria-controls="suggest-box"
              aria-activedescendant={flat.length && panelOpen ? `cand-${cursor}` : undefined}
              placeholder="输入股票或指数，如 招商银行 / 00700 / 沪深300"
              value={diag.query}
              onFocus={() => { setPanelOpen(true); setCursor(0); }}
              onBlur={() => window.setTimeout(() => setPanelOpen(false), 120)}
              onChange={(event) => {
                setFieldError('');
                setCursor(0);
                setPanelOpen(true);
                diag.changeQuery(event.target.value);
              }}
              onKeyDown={(event) => {
                if (event.key === 'ArrowDown') {
                  if (!flat.length) return;
                  event.preventDefault();
                  setPanelOpen(true);
                  setCursor((i) => (i + 1) % flat.length);
                  return;
                }
                if (event.key === 'ArrowUp') {
                  if (!flat.length) return;
                  event.preventDefault();
                  setPanelOpen(true);
                  setCursor((i) => (i - 1 + flat.length) % flat.length);
                  return;
                }
                if (event.key === 'Escape') {
                  setPanelOpen(false);
                  return;
                }
                if (event.key === 'Enter') {
                  // 有高亮候选就把它的名字填进去再诊断，而不是拿半截输入去查
                  if (panelOpen && flat[cursor]) {
                    event.preventDefault();
                    pickCandidate(flat[cursor]);
                    setPanelOpen(false);
                    return;
                  }
                  setPanelOpen(false);
                  runDiagnosis();
                }
              }}
            />
            {diag.query ? (
              <button type="button" className="clear" aria-label="清除输入" onClick={clearQuery}>×</button>
            ) : null}
            {panelOpen ? (
              <div className="suggest" id="suggest-box" role="listbox" aria-label="候选">
                {/* 聚焦且没输入：最近搜索历史 */}
                {!diag.query.trim() && history.items.length ? (
                  <>
                    <div className="suggest-group">
                      <span>最近搜索</span>
                      <button type="button" className="suggest-clear" onMouseDown={(e) => { e.preventDefault(); history.clear(); }}>
                        清空
                      </button>
                    </div>
                    {history.items.map((item) => (
                      <button
                        key={'h' + item.market + item.code}
                        type="button"
                        className="cand history"
                        onMouseDown={(event) => {
                          event.preventDefault();
                          diag.fill(item.name);
                          setLastQuery(item.code);
                          setFieldError('');
                          setOpenParts(OPEN_FIRST_PART);
                          diag.diagnose(item.code);
                          setPanelOpen(false);
                        }}
                      >
                        <MarketTag market={item.market} />
                        {htmlText(item.name) + ' ' + htmlText(item.code)}
                        <span
                          className="hist-del"
                          role="button"
                          aria-label={'删除 ' + item.name}
                          onMouseDown={(event) => { event.stopPropagation(); event.preventDefault(); history.remove(item); }}
                        >×</span>
                      </button>
                    ))}
                  </>
                ) : null}

                {/* 有输入：按市场分组的联想候选 */}
                {diag.query.trim() ? (
                  diag.candidates.length ? (
                    Object.entries(
                      diag.candidates.reduce<Record<string, Candidate[]>>((acc, item) => {
                        (acc[item.market] = acc[item.market] || []).push(item);
                        return acc;
                      }, {}),
                    ).map(([market, list]) => (
                      <div key={market}>
                        <div className="suggest-group">{MARKET_LABEL[market] || market}</div>
                        {list.map((candidate) => {
                          const index = flat.findIndex((f) => f.market === candidate.market && f.code === candidate.code);
                          return (
                            <span key={candidate.market + candidate.code} id={`cand-${index}`}>
                              <CandidateChip
                                candidate={candidate}
                                active={index === cursor}
                                onPick={(picked) => { pickCandidate(picked); setPanelOpen(false); }}
                              />
                            </span>
                          );
                        })}
                      </div>
                    ))
                  ) : (
                    <div className="suggest-empty">没有匹配的股票或指数，试试代码或全名。</div>
                  )
                ) : null}

                {!diag.query.trim() && !history.items.length ? (
                  <div className="suggest-empty">输名称、代码或拼音首字母，如 贵州茅台 / 600519 / gzmt</div>
                ) : null}
              </div>
            ) : null}
          </div>
          <button type="button" disabled={phase === 'loading'} onClick={() => { setPanelOpen(false); runDiagnosis(); }}>诊断</button>
        </div>
        {fieldError ? <p className="field-error" role="alert">{fieldError}</p> : null}
        <div className="quick">
          快捷：
          {QUICK_NAMES.map((name) => (
            <button key={name} type="button" className="quickitem" onClick={() => quickDiag(name)}>{name}</button>
          ))}
        </div>
        <div className={phase === 'loading' ? 'spinner show' : 'spinner'} id="diag-spinner">
          {SPINNER_TEXT}
        </div>
        <div className={phase === 'loading' && diag.result ? 'result busy' : 'result'} id="diag-result">
          {phase === 'failed' ? <p className="muted">{diag.failure}</p> : null}
          {diag.result ? (
            <DiagnosisResult data={diag.result} openParts={openParts} current={current} onTogglePart={togglePart} onJump={jumpTo} />
          ) : null}
        </div>
      </div>
      <div className="card">
        <h2>诊断输出说明</h2>
        {diag.result?.part_titles?.length === 4 ? (
          <>
            <div className="lead">
              指数没有个股的 PE/PB、行业与股东结构，走的是一套独立口径：<b>点位与成交 → 区间位置（日内/均线/回撤）→ 估值分位 → 相对大盘</b>。
              均线与年高回撤取自通达信桥的日线，估值分位来自中证指数官网的滚动市盈率；不在中证体系内的指数（深证系列、港股指数）会明确说明暂无免费源，而不是留空。
            </div>
            <ul className="explain">
              <li><b>① 点位与成交</b>：现价、昨收、涨跌、振幅与成交额，附数据时点与来源。</li>
              <li><b>② 区间位置</b>：日内高低区间，加上 20/60/120 日均线位置与近 250 日高点回撤。</li>
              <li><b>③ 估值分位</b>：滚动 PE 在近 5 年样本中的分位，判断当前估值处在历史哪一档。</li>
              <li><b>④ 相对大盘</b>：与上证指数的涨跌幅差，看这只指数今天是跑赢还是跑输。</li>
            </ul>
          </>
        ) : (
          <>
            <div className="lead">
              诊断不是行情字段罗列，而是先给这只票「打标签」，再按<b>产业链位置 → 利润空间与想象力 → 客户/股东绑定 → 股价驱动链条 → 逻辑明牌度 → 弹性对比 → 指数关联与资金参与方式 → 板块内位置 → 估值与位置 → 核心风险</b>展开，
              最后把前面两部分的结论推演成不同走势下的交易策略。档案库已收录的个股走本地深度档案；未收录的个股会自动联网抓取东财 F10 的真实主营构成、财务、十大股东、核心题材，生成个股级画像，而非行业泛推。
            </div>
            <ul className="explain">
              <li><b>① 市场行为影响</b>：参考当日《收盘报告》与《政策舆情雷达》，拆出主线虹吸、政策语境、风险偏好三条路径。</li>
              <li><b>② 自身炒作逻辑</b>：个股级深度画像，含一句话本质、客户绑定、锚定龙头、股性与资金参与方式。</li>
              <li><b>③ 短线交易策略</b>：判断当前交易位置，分三种情景给条件 + 动作 + 分仓 + 止盈止损 + 失效条件。</li>
            </ul>
          </>
        )}
      </div>
      <RefreshFab onClick={rerun} disabled={phase === 'loading' || !lastQuery} />
    </>
  );
}
