import { useCallback, useEffect, useRef, useState } from 'react';
import type { Candidate, DiagnosisExtra, DiagnosisSuccess } from '../api/types';
import { htmlText } from '../components/legacyText';
import PartBlock from '../components/PartBlock';
import RefreshFab from '../components/RefreshFab';
import useActiveSection from '../hooks/useActiveSection';
import useDiagnosis from '../hooks/useDiagnosis';
import type { DiagnosisPhase } from '../hooks/useDiagnosis';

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
      <span className="k">总市值</span> {htmlText(extra.total_mv || '—')}（{htmlText(extra.mv_class || '—')}）{' '}
      &nbsp;|&nbsp; <span className="k">PE</span> {htmlText(extra.pe == null ? '—' : extra.pe)}（
      {htmlText(extra.pe_level || '—')}） &nbsp;|&nbsp; <span className="k">PB</span>{' '}
      {htmlText(extra.pb == null ? '—' : extra.pb)} &nbsp;|&nbsp; <span className="k">换手率</span>{' '}
      {htmlText(extra.turnover == null ? '—' : extra.turnover + '%')}
    </div>
  );
}

function modeText(data: DiagnosisSuccess): string {
  if (data.kb_mode === 'dynamic') {
    return '个股级画像（联网动态抓取）';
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
  // 指数没有个股那套「市场行为/炒作逻辑/交易策略」，后端会带自己的三段标题
  const titles = data.part_titles && data.part_titles.length === 3 ? data.part_titles : PART_TITLES;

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
        {PART_IDS.map((id, index) => (
          <button
            key={id}
            type="button"
            className={current === id ? 'on' : undefined}
            aria-current={current === id ? 'true' : undefined}
            onClick={() => onJump(id)}
          >
            {titles[index]}
          </button>
        ))}
      </nav>
      <PartBlock id="dpart1" title={titles[0]} lines={data.part1} open={Boolean(openParts.dpart1)} current={current === 'dpart1'} onToggle={() => onTogglePart('dpart1')} />
      <PartBlock id="dpart2" title={titles[1]} lines={data.part2} open={Boolean(openParts.dpart2)} current={current === 'dpart2'} onToggle={() => onTogglePart('dpart2')} />
      <PartBlock id="dpart3" title={titles[2]} lines={data.part3} open={Boolean(openParts.dpart3)} current={current === 'dpart3'} onToggle={() => onTogglePart('dpart3')} />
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

function CandidateChip({ candidate, onPick }: { candidate: Candidate; onPick: (candidate: Candidate) => void }) {
  return (
    <button type="button" className="cand" onClick={() => onPick(candidate)}>
      <span className={'mk ' + htmlText(candidate.market)}>
        {candidate.market === 'hk' ? '港' : candidate.market === 'idx' ? '指数' : 'A'}
      </span>
      {htmlText(candidate.name) + ' ' + htmlText(candidate.code)}
    </button>
  );
}

export default function DiagnosisPanel({ active }: { active?: boolean }) {
  const diag = useDiagnosis();
  const [openParts, setOpenParts] = useState<Record<string, boolean>>({});
  const [fieldError, setFieldError] = useState('');
  const [lastQuery, setLastQuery] = useState('');
  const inputRef = useRef<HTMLInputElement>(null);
  const phase: DiagnosisPhase = diag.phase;
  const ready = phase === 'ready' && Boolean(diag.result);
  const current = useActiveSection(PART_IDS, Boolean(active) && ready);

  useEffect(() => {
    if (fieldError) {
      inputRef.current?.focus();
    }
  }, [fieldError]);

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
          <div className="input-wrap">
            <input
              ref={inputRef}
              id="diag-input"
              type="text"
              autoComplete="off"
              placeholder="输入股票或指数，如 招商银行 / 00700 / 沪深300"
              value={diag.query}
              onChange={(event) => {
                setFieldError('');
                diag.changeQuery(event.target.value);
              }}
              onKeyDown={(event) => {
                if (event.key === 'Enter') {
                  runDiagnosis();
                }
              }}
            />
            {diag.query ? (
              <button type="button" className="clear" aria-label="清除输入" onClick={clearQuery}>×</button>
            ) : null}
          </div>
          <button type="button" disabled={phase === 'loading'} onClick={() => runDiagnosis()}>诊断</button>
        </div>
        {fieldError ? <p className="field-error" role="alert">{fieldError}</p> : null}
        {diag.candidates.length ? (
          <div className="suggest" id="suggest-box">
            {diag.candidates.map((candidate) => (
              <CandidateChip key={candidate.market + candidate.code} candidate={candidate} onPick={pickCandidate} />
            ))}
          </div>
        ) : null}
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
        <div className="lead">
          诊断不是行情字段罗列，而是先给这只票「打标签」，再按<b>产业链位置 → 利润空间与想象力 → 客户/股东绑定 → 股价驱动链条 → 逻辑明牌度 → 弹性对比 → 指数关联与资金参与方式 → 板块内位置 → 估值与位置 → 核心风险</b>展开，
          最后把前面两部分的结论推演成不同走势下的交易策略。档案库已收录的个股走本地深度档案；未收录的个股会自动联网抓取东财 F10 的真实主营构成、财务、十大股东、核心题材，生成个股级画像，而非行业泛推。
        </div>
        <ul className="explain">
          <li><b>① 市场行为影响</b>：参考当日《收盘报告》与《政策舆情雷达》，拆出主线虹吸、政策语境、风险偏好三条路径。</li>
          <li><b>② 自身炒作逻辑</b>：个股级深度画像，含一句话本质、客户绑定、锚定龙头、股性与资金参与方式。</li>
          <li><b>③ 短线交易策略</b>：判断当前交易位置，分三种情景给条件 + 动作 + 分仓 + 止盈止损 + 失效条件。</li>
        </ul>
      </div>
      <RefreshFab onClick={rerun} disabled={phase === 'loading' || !lastQuery} />
    </>
  );
}
