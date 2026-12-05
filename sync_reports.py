import os
import re
import datetime
import urllib.request

BASE = os.path.dirname(os.path.abspath(__file__))
CLOUD = 'https://stockdiagnose-1343929157.cos.ap-guangzhou.myqcloud.com'

REPORTS = [
    ('close.html',     '收盘报告',   '收盘简报'),
    ('policy.html',    '政策舆情报告', '政策舆情雷达'),
    ('recommend.html', '个股推荐',   '推荐池'),
]


def fetch(url):
    req = urllib.request.Request(url, headers={'User-Agent': 'Mozilla/5.0'})
    with urllib.request.urlopen(req, timeout=30) as r:
        return r.read()


def date_of(html_text):
    m = re.search(r'20\d{2}-\d{2}-\d{2}', html_text)
    if m:
        return m.group(0).replace('-', '')
    return datetime.date.today().strftime('%Y%m%d')


def main():
    ok = True
    for name, subdir, prefix in REPORTS:
        try:
            body = fetch(f'{CLOUD}/{name}')
            text = body.decode('utf-8', 'ignore')
            d = date_of(text)
            outdir = os.path.join(BASE, subdir)
            os.makedirs(outdir, exist_ok=True)
            fp = os.path.join(outdir, f'{prefix}-{d}.html')
            with open(fp, 'wb') as f:
                f.write(body)
            print(f'[ok] {prefix}-{d}.html <- {name}')
        except Exception as e:
            ok = False
            print(f'[fail] {name}: {e}')
    try:
        body = fetch(f'{CLOUD}/recommend_pool.json')
        out = os.path.join(BASE, '个股推荐诊断', '推荐池.json')
        os.makedirs(os.path.dirname(out), exist_ok=True)
        with open(out, 'wb') as f:
            f.write(body)
        print('[ok] 推荐池.json <- recommend_pool.json')
    except Exception as e:
        ok = False
        print(f'[fail] recommend_pool.json: {e}')
    print('ALL_OK' if ok else 'SOME_FAILED')


if __name__ == '__main__':
    main()
