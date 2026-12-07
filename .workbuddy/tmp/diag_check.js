
var CATS = {
  '1':{label:'类型1 · 错杀·尚处左侧配置区间', cls:'c1'},
  '2':{label:'类型2 · 炒作逻辑与预期未充分兑现', cls:'c2'},
  '3':{label:'类型3 · 右侧趋势启动/放量启动', cls:'c3'},
  '4':{label:'类型4 · 短线高胜率/盈亏比尚可', cls:'c4'}
};

function esc(s){
  return (s === null || s === undefined ? '' : String(s))
    .replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
}

function chgCls(c){ return String(c||'').trim().indexOf('-') === 0 ? 'down' : 'up'; }

function switchTab(t){
  var tabs = document.querySelectorAll('.tab');
  for(var i=0;i<tabs.length;i++){
    tabs[i].classList.toggle('active', (t==='rec' && i===0) || (t==='diag' && i===1));
  }
  document.getElementById('page-rec').classList.toggle('active', t==='rec');
  document.getElementById('page-diag').classList.toggle('active', t==='diag');
  if(t==='rec' && !window._recLoaded){ loadRec(); }
}

function loadRec(){
  fetch('/api/recommend').then(function(r){ return r.json(); }).then(function(d){
    window._recLoaded = true;
    var body = document.getElementById('rec-body');
    var upd = document.getElementById('rec-updated');
    var bas = document.getElementById('rec-basis');
    if(!d.ok){ body.innerHTML = '<p class="muted">'+esc(d.msg)+'</p>'; return; }
    var pool = d.pool;
    if(!pool || !pool.categories){
      body.innerHTML = '<p class="muted">推荐池尚未生成（等周日/交易日定时任务生成后自动展示）。</p>';
      return;
    }
    upd.textContent = '最近更新：' + (pool.updatedAt || '—') + '　|　数据截至：' + (pool.asof || '—');
    if(pool.basis){
      var b = pool.basis;
      bas.innerHTML = '<div class="lead">依据：<b>'+esc(b.closeReport)+'</b> + <b>'+esc(b.policyRadar)+'</b>。'
        + esc(b.note) + '<br>行情：'+esc(b.quoteSource)+'。外部检索：'+esc(b.research)+'。</div>';
    }
    var html = '';
    var keys = ['1','2','3','4'];
    for(var ki=0;ki<keys.length;ki++){
      var k = keys[ki];
      var c = pool.categories[k];
      if(!c){ continue; }
      html += '<div class="cat"><div class="h"><div><span class="badge '+CATS[k].cls+'">'+k+'</span> <b>'+esc(CATS[k].label)+'</b></div>'
            + '<span class="t">更新于 '+esc(c.updatedAt||'—')+' · '+esc(c.rule||'')+'</span></div>'
            + '<div class="muted">'+esc(c.definition||'')+'</div>';
      var stocks = c.stocks || [];
      if(!stocks.length){ html += '<div class="muted">本类暂无标的</div></div>'; continue; }
      for(var si=0;si<stocks.length;si++){
        var s = stocks[si];
        var cls = chgCls(s.chg);
        html += '<div class="stock"><span class="sname">'+esc(s.name)+'</span>'
              + '<span class="scode">（'+esc(s.code)+'）</span>'
              + (s.price ? '<span class="'+cls+' scode">'+esc(s.price)+' 元 / '+esc(s.chg)+'</span>' : '')
              + '<div class="tag2">'+esc(s.tag||'')+'</div>'
              + '<div class="row"><span class="k">推荐理由</span>'+esc(s.logic)+'</div>'
              + (s.catalyst ? '<div class="row"><span class="k">催化 / 验证</span>'+esc(s.catalyst)+'</div>' : '')
              + (s.risk ? '<div class="row"><span class="k">风险</span>'+esc(s.risk)+'</div>' : '')
              + '<div class="src">来源：'+esc(s.source||'')+'</div></div>';
      }
      html += '</div>';
    }
    body.innerHTML = html;
  }).catch(function(e){ document.getElementById('rec-body').innerHTML = '<p class="muted">加载失败：'+esc(e)+'</p>'; });
}

function loadSuggest(){
  fetch('/api/suggest').then(function(r){ return r.json(); }).then(function(d){
    if(!d.ok){ return; }
    var dl = document.getElementById('stocklist');
    var h = '';
    for(var i=0;i<d.names.length;i++){ h += '<option value="'+esc(d.names[i])+'"></option>'; }
    dl.innerHTML = h;
  }).catch(function(){});
}

function quickDiag(name){
  document.getElementById('diag-input').value = name;
  runDiag();
}

function runDiag(){
  var q = document.getElementById('diag-input').value.trim();
  if(!q){ alert('请输入股票名称或 6 位 A 股代码'); return; }
  document.getElementById('diag-spinner').classList.add('show');
  document.getElementById('diag-result').innerHTML = '';
  fetch('/api/diagnose?q='+encodeURIComponent(q)).then(function(r){ return r.json(); }).then(function(d){
    document.getElementById('diag-spinner').classList.remove('show');
    if(!d.ok){ document.getElementById('diag-result').innerHTML = '<p class="muted">'+esc(d.msg)+'</p>'; return; }
    renderDiag(d);
  }).catch(function(e){
    document.getElementById('diag-spinner').classList.remove('show');
    document.getElementById('diag-result').innerHTML = '<p class="muted">请求失败：'+esc(e)+'</p>';
  });
}

function renderDiag(d){
  var q = d.quote, x = d.extra || {};
  var html = '<div class="card" style="margin-bottom:14px"><h2>'+esc(d.name)+'（'+esc(d.code)+'）</h2>';
  if(q){
    var cls = q.chg_pct >= 0 ? 'up' : 'down';
    html += '<div class="kvline"><span class="k">现价</span> <b class="'+cls+'">'+q.price.toFixed(2)+'</b> '
          + '<span class="'+cls+'">'+(q.chg>=0?'+':'')+q.chg.toFixed(2)+' / '+(q.chg>=0?'+':'')+q.chg_pct.toFixed(2)+'%</span>'
          + ' &nbsp;|&nbsp; 昨收 '+q.prev_close.toFixed(2)+' &nbsp;|&nbsp; 成交额 '+(q.amount/1e8).toFixed(2)+'亿'
          + ' &nbsp;|&nbsp; 数据时点 '+esc(d.asof)+'</div>';
  }else{
    html += '<div class="kvline muted">实时行情未获取（非交易时段或接口限流），档案与逻辑部分不受影响。数据时点：'+esc(d.asof)+'</div>';
  }
  html += '<div class="kvline"><span class="k">行业</span> '+esc(x.industry||'—')+' &nbsp;|&nbsp; <span class="k">板块</span> '+esc(x.board||'—')
        + ' &nbsp;|&nbsp; <span class="k">总市值</span> '+esc(x.total_mv||'—')+'（'+esc(x.mv_class||'—')+'）'
        + ' &nbsp;|&nbsp; <span class="k">PE</span> '+esc(x.pe==null?'—':x.pe)+'（'+esc(x.pe_level||'—')+'）'
        + ' &nbsp;|&nbsp; <span class="k">PB</span> '+esc(x.pb==null?'—':x.pb)
        + ' &nbsp;|&nbsp; <span class="k">换手率</span> '+esc(x.turnover==null?'—':x.turnover+'%')+'</div>';
  var modeText = d.kb_mode === 'dynamic' ? '个股级画像（联网动态抓取）' : (d.deep ? '个股级深度档案（本地知识库）' : '行业口径推演（暂无个股级资料）');
  html += '<div class="kvline muted">识别方式：'+esc(d.resolve||'—')+'　|　档案：'+modeText+'</div>';
  html += '</div>';

  html += partBlock('① 市场行为影响', d.part1);
  html += partBlock('② 自身炒作逻辑', d.part2);
  html += partBlock('③ 短线交易策略', d.part3);

  if(d.kb_sources && d.kb_sources.length){
    var sl = '';
    for(var i=0;i<d.kb_sources.length;i++){ sl += '<li>'+esc(d.kb_sources[i])+'</li>'; }
    html += '<div class="card"><h3>本股档案资料来源</h3><ul style="padding-left:18px;font-size:12px;line-height:1.9">'+sl+'</ul></div>';
  }
  document.getElementById('diag-result').innerHTML = html;
}

function partBlock(title, lines){
  var h = '<div class="part"><h3>'+esc(title)+'</h3>';
  if(!lines || !lines.length){ return h + '<p class="muted">暂无内容</p></div>'; }
  for(var i=0;i<lines.length;i++){ h += '<p>'+esc(lines[i])+'</p>'; }
  return h + '</div>';
}

loadRec();
loadSuggest();
