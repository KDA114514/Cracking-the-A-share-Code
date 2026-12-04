import type { RecommendationBasis, RecommendationCategoryId, RecommendationStock, RemovedStock } from '../api/types';
import { htmlText } from '../components/legacyText';
import { useRecommendation } from '../hooks/useRecommendation';
import type { RecommendationBody, RecommendationCategoryView } from '../hooks/useRecommendation';

const CATEGORY_META: Record<RecommendationCategoryId, { label: string; cls: string }> = {
  '1': { label: '类型1 · 错杀·尚处左侧配置区间', cls: 'c1' },
  '2': { label: '类型2 · 炒作逻辑与预期未充分兑现', cls: 'c2' },
  '3': { label: '类型3 · 右侧趋势启动/放量启动', cls: 'c3' },
  '4': { label: '类型4 · 短线高胜率/盈亏比尚可', cls: 'c4' },
};

interface RecommendPanelProps {
  loadToken: number;
}

function changeClass(value: unknown): 'up' | 'down' {
  const text = value ? String(value) : '';
  return text.trim().indexOf('-') === 0 ? 'down' : 'up';
}

// 旧实现按下标遍历，非数组真值（字符串等）也能渲染；保持同一行为而不抛错。
function toItems<T>(items: T[]): T[] {
  const list: T[] = [];
  for (let i = 0; i < items.length; i += 1) {
    list.push(items[i]);
  }
  return list;
}

function BasisLead({ basis }: { basis: RecommendationBasis }) {
  return (
    <div className="lead">
      依据：<b>{htmlText(basis.closeReport)}</b> + <b>{htmlText(basis.policyRadar)}</b>。{htmlText(basis.note)}<br />行情：{htmlText(basis.quoteSource)}。外部检索：{htmlText(basis.research)}。
    </div>
  );
}

function StockBlock({ stock }: { stock: RecommendationStock }) {
  return (
    <div className="stock">
      <span className="sname">{htmlText(stock.name)}</span>
      <span className="scode">{'（' + htmlText(stock.code) + '）'}</span>
      {stock.price ? (
        <span className={changeClass(stock.chg) + ' scode'}>{htmlText(stock.price) + ' 元 / ' + htmlText(stock.chg)}</span>
      ) : null}
      <div className="tag2">{htmlText(stock.tag || '')}</div>
      <div className="row"><span className="k">推荐理由</span>{htmlText(stock.logic)}</div>
      {stock.catalyst ? (
        <div className="row"><span className="k">催化 / 验证</span>{htmlText(stock.catalyst)}</div>
      ) : null}
      {stock.risk ? <div className="row"><span className="k">风险</span>{htmlText(stock.risk)}</div> : null}
      <div className="src">{'来源：' + htmlText(stock.source || '')}</div>
    </div>
  );
}

function CategoryBlock({ category }: { category: RecommendationCategoryView }) {
  const meta = CATEGORY_META[category.id];
  const stocks = toItems(category.stocks);
  return (
    <div className="cat">
      <div className="h">
        <div>
          <span className={'badge ' + meta.cls}>{category.id}</span>{' '}
          <b>{meta.label}</b>
        </div>
        <span className="t">{'更新于 ' + htmlText(category.updatedAt) + ' · ' + htmlText(category.rule)}</span>
      </div>
      <div className="muted">{htmlText(category.definition)}</div>
      {stocks.length ? (
        stocks.map((stock, index) => <StockBlock key={index} stock={stock} />)
      ) : (
        <div className="muted">本类暂无标的</div>
      )}
    </div>
  );
}

function RemovedBlock({ removed }: { removed: RemovedStock[] }) {
  return (
    <div className="cat" style={{ borderColor: '#d6e4f5', background: '#fbfcfe' }}>
      <div className="h">
        <div>
          <span className="badge c4">已调出</span>{' '}
          <b>调出提醒</b>
        </div>
        <span className="t">这些标的已移出推荐区，仅供追踪参考，不代表继续推荐</span>
      </div>
      {toItems(removed).map((item, index) => (
        <div className="stock" key={index}>
          <span className="sname">{htmlText(item.name)}</span>
          <span className="scode">{'（' + htmlText(item.code) + '）'}</span>
          <div className="row"><span className="k">调出原因</span>{htmlText(item.reason || '')}</div>
          {item.note ? <div className="row"><span className="k">说明</span>{htmlText(item.note)}</div> : null}
          <div className="src">{'调出于 ' + htmlText(item.removedAt || '—') + ' · 原类型 ' + htmlText(item.cat || '')}</div>
        </div>
      ))}
    </div>
  );
}

function PoolBody({ body }: { body: RecommendationBody | null }) {
  if (!body) {
    return null;
  }
  if (body.kind === 'message') {
    return <p className="muted">{body.text}</p>;
  }
  return (
    <>
      {body.categories.map((category) => (
        <CategoryBlock key={category.id} category={category} />
      ))}
      {body.removed.length ? <RemovedBlock removed={body.removed} /> : null}
    </>
  );
}

export default function RecommendPanel({ loadToken }: RecommendPanelProps) {
  const view = useRecommendation(loadToken);

  return (
    <>
      <div className="card">
        <h2>推荐标的池（四类）</h2>
        <div className="muted" id="rec-updated">{view.updatedText}</div>
        <div id="rec-basis">{view.basis ? <BasisLead basis={view.basis} /> : null}</div>
        <div id="rec-body"><PoolBody body={view.body} /></div>
      </div>
      <div className="card">
        <h2>类型定义与更新频率</h2>
        <table>
          <tbody>
            <tr><th>类型</th><th>判断重心</th><th>例行更新</th></tr>
            <tr><td>类型1 错杀·左侧配置</td><td>不追求确定性，重点是资金尚未为「错杀 + 潜在预期」买单</td><td>仅每周日晚</td></tr>
            <tr><td>类型2 预期未充分兑现</td><td>重点是不确定性——预期未结束、逻辑未完全明牌</td><td>仅每周日晚</td></tr>
            <tr><td>类型3 右侧趋势启动</td><td>政策/舆情/资金/消息共振，能走中长期主升即可</td><td>周一~周四 + 周日</td></tr>
            <tr><td>类型4 短线高胜率</td><td>更明确的确定性：情绪 / 资金轮动 / 政策导向 / 补涨超跌反弹</td><td>周一~周四 + 周日</td></tr>
          </tbody>
        </table>
        <div className="note">与《政策与预期舆情雷达》同步：周一~周四 + 周日 21:30，周五/周六不运行，法定节假日跳过。</div>
      </div>
    </>
  );
}
