# -*- coding: utf-8 -*-
"""A股每日报告 → 腾讯云 COS 上传（零第三方依赖，标准库签名）。

2026-12-06 起改为「最新文件 + 按日期归档 + 索引」三件套：
  * close.html / policy.html / recommend.html / weekly.html  —— 永远是最新一份（兼容旧客户端）
  * close-YYYYMMDD.html / policy-YYYYMMDD.html               —— 按日期归档，供历史查看
  * reports_index.json                                        —— 可查看的日期列表
      close   = 上周五 + 本周之内（周一~今天）的全部交易日
      policy  = 最近 5 次更新
      recommend / weekly = 只保留最新
只上传索引里列出的日期，不把更早的历史一并搬上去（用户明确要求）。
"""
import os
import json
import hmac
import hashlib
import time
import sys
import subprocess
import urllib.request

BASE = os.path.dirname(os.path.abspath(__file__))
CFG = os.path.join(BASE, 'cloud_config.json')

if BASE not in sys.path:
    sys.path.insert(0, BASE)
import report_index  # noqa: E402

POOL_JSON = os.path.join(BASE, '个股推荐诊断', '推荐池.json')
EXPORT_KB = os.path.join(BASE, '个股推荐诊断', 'export_kb.py')
KNOWLEDGE_JSON = os.path.join(BASE, 'stock_diagnose', 'assets', 'knowledge.json')

# 需要「按日期归档」的类型（其余只传最新一份）
DATED = {'close', 'policy'}
# 索引里需要出现的类型
INDEXED = ('close', 'policy', 'recommend', 'weekly')


def latest_file(subdir, prefix):
    d = os.path.join(BASE, subdir)
    if not os.path.isdir(d):
        return None
    files = [f for f in os.listdir(d)
             if f.startswith(prefix) and f.endswith('.html')]
    if not files:
        return None
    files.sort(reverse=True)
    return os.path.join(d, files[0])


def cos_put(cfg, object_key, body, content_type='text/html; charset=utf-8'):
    bucket = cfg['bucket']
    region = cfg['region']
    host = f"{bucket}.cos.{region}.myqcloud.com"
    url = f"https://{host}/{object_key}"

    now = int(time.time())
    key_time = f"{now - 60};{now + 3600}"

    sign_key = hmac.new(cfg['secret_key'].encode('utf-8'),
                        key_time.encode('utf-8'), hashlib.sha1).hexdigest()

    http_string = f"put\n/{object_key}\n\nhost={host}\n"
    sha1_http = hashlib.sha1(http_string.encode('utf-8')).hexdigest()

    string_to_sign = f"sha1\n{key_time}\n{sha1_http}\n"
    signature = hmac.new(sign_key.encode('utf-8'),
                         string_to_sign.encode('utf-8'), hashlib.sha1).hexdigest()

    authorization = (f"q-sign-algorithm=sha1&q-ak={cfg['secret_id']}"
                     f"&q-sign-time={key_time}&q-key-time={key_time}"
                     f"&q-header-list=host&q-url-param-list=&q-signature={signature}")

    req = urllib.request.Request(url, data=body, method='PUT')
    req.add_header('Host', host)
    req.add_header('Content-Type', content_type)
    req.add_header('Content-Length', str(len(body)))
    req.add_header('Authorization', authorization)
    with urllib.request.urlopen(req, timeout=30) as resp:
        return resp.status


def main():
    with open(CFG, encoding='utf-8') as f:
        cfg = json.load(f)

    pub = cfg['public_url'].rstrip('/')

    # 先重新导出 app 知识库（knowledge.json / recommend_pool.json），保证云端是最新档案
    if not os.path.exists(EXPORT_KB):
        print('[skip] export_kb.py 不在仓库内，跳过资产导出')
    else:
        try:
            subprocess.run([sys.executable, EXPORT_KB],
                           cwd=os.path.dirname(EXPORT_KB),
                           check=True, capture_output=True, timeout=120)
            print('[ok] export_kb.py 已重新导出 app 资产')
        except Exception as e:
            print(f'[warn] export_kb.py 执行失败：{e}')

    ok_all = True

    # ---------- 1) 最新一份（兼容旧客户端） ----------
    for kind in ('close', 'policy', 'recommend', 'weekly'):
        fp = report_index.resolve(BASE, kind)
        if not fp:
            print(f'[skip] {kind}: 暂无文件')
            continue
        with open(fp, 'rb') as f:
            body = f.read()
        try:
            code = cos_put(cfg, f'{kind}.html', body)
            print(f'[ok] {kind}.html <- {os.path.basename(fp)} ({len(body)} 字节, HTTP {code})')
            print(f'     {pub}/{kind}.html')
        except Exception as e:
            ok_all = False
            print(f'[fail] {kind}.html: {e}')

    # ---------- 2) 按日期归档（只传索引窗口内的） ----------
    index = report_index.build(BASE)
    for kind in DATED:
        for it in index.get(kind, []):
            fp = os.path.join(BASE, *report_index.REPORTS[kind][:1],
                              it['file'])
            if not os.path.exists(fp):
                print(f'[warn] {kind}-{it["date"]}.html 源文件不存在: {fp}')
                ok_all = False
                continue
            with open(fp, 'rb') as f:
                body = f.read()
            key = f'{kind}-{it["date"]}.html'
            try:
                code = cos_put(cfg, key, body)
                print(f'[ok] {key} ({len(body)} 字节, HTTP {code})')
            except Exception as e:
                ok_all = False
                print(f'[fail] {key}: {e}')

    # ---------- 3) 索引 ----------
    try:
        body = json.dumps({'generatedAt': time.strftime('%Y-%m-%d %H:%M:%S'),
                           'reports': {k: index.get(k, []) for k in INDEXED}},
                          ensure_ascii=False, indent=1).encode('utf-8')
        code = cos_put(cfg, 'reports_index.json', body,
                       'application/json; charset=utf-8')
        n = {k: len(index.get(k, [])) for k in INDEXED}
        print(f'[ok] reports_index.json ({len(body)} 字节, HTTP {code})  条目 {n}')
        print(f'     {pub}/reports_index.json')
    except Exception as e:
        ok_all = False
        print(f'[fail] reports_index.json: {e}')

    # ---------- 4) 推荐池 / 知识库 ----------
    if os.path.exists(POOL_JSON):
        try:
            with open(POOL_JSON, 'rb') as f:
                body = f.read()
            code = cos_put(cfg, 'recommend_pool.json', body, 'application/json; charset=utf-8')
            print(f'[ok] recommend_pool.json <- 推荐池.json ({len(body)} 字节, HTTP {code})')
        except Exception as e:
            ok_all = False
            print(f'[fail] recommend_pool.json: {e}')

    if os.path.exists(KNOWLEDGE_JSON):
        try:
            with open(KNOWLEDGE_JSON, 'rb') as f:
                body = f.read()
            code = cos_put(cfg, 'knowledge.json', body, 'application/json; charset=utf-8')
            print(f'[ok] knowledge.json <- assets/knowledge.json ({len(body)} 字节, HTTP {code})')
        except Exception as e:
            ok_all = False
            print(f'[fail] knowledge.json: {e}')

    print('ALL_OK' if ok_all else 'SOME_FAILED')


if __name__ == '__main__':
    main()
