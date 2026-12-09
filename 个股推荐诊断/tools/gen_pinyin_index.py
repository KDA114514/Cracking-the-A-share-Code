# -*- coding: utf-8 -*-
"""重新生成 core/pinyin_index.py：把 NAME_MAP / HK_NAME_MAP 的汉字名转成全拼 + 首字母。

只在开发时手动跑一次，产物是静态表，运行时不需要 pypinyin。

用法：
    pip install pypinyin --target=<临时目录>
    python tools/gen_pinyin_index.py

扩充 stock_kb 的名称库后重跑一次，拼音覆盖会自动跟上。
"""
import io
import os
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, ROOT)

try:
    from pypinyin import lazy_pinyin, Style
except ImportError:
    raise SystemExit('需要 pypinyin：pip install pypinyin --target=<目录>，并把该目录加进 sys.path')

from stock_kb import HK_NAME_MAP, NAME_MAP  # noqa: E402

TARGET = os.path.join(ROOT, 'core', 'pinyin_index.py')


def initials(name):
    return ''.join(lazy_pinyin(name, style=Style.FIRST_LETTER, errors='ignore')).lower()


def full(name):
    return ''.join(lazy_pinyin(name, errors='ignore')).lower()


rows = []
for name, code in sorted(NAME_MAP.items()):
    rows.append(('a', code, name, full(name), initials(name)))
for name, code in sorted(HK_NAME_MAP.items()):
    rows.append(('hk', code, name, full(name), initials(name)))

with io.open(TARGET, 'w', encoding='utf-8', newline='\n') as fh:
    fh.write('# -*- coding: utf-8 -*-\n')
    fh.write('"""名称 -> 全拼 / 首字母索引（静态表，由 tools/gen_pinyin_index.py 生成）。\n\n')
    fh.write('东财联想只认首字母（input=maotai 返回 0 条），全拼必须本地解决。\n')
    fh.write('这张表覆盖本地名称库里的 A 股与港股，运行时不需要 pypinyin。\n"""\n\n')
    fh.write('PY_INDEX = [\n')
    for market, code, name, py, ini in rows:
        fh.write("    (%r, %r, %r, %r, %r),\n" % (market, code, name, py, ini))
    fh.write(']\n')

print('wrote %d rows -> %s' % (len(rows), TARGET))
