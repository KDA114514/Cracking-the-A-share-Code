# -*- coding: utf-8 -*-
"""A 股代码工具：市场判断、东财 secid、代码段校验、汉字提取。

这是唯一的「代码规则」来源：接口层、数据源层、诊断层都从这里取，
不要在别处再写一份前缀表。
"""
import re


def market_of(code):
    """6 位代码 → sh / sz / bj。"""
    c0 = code[0]
    if c0 in ('4', '8', '9'):
        return 'bj'
    if c0 == '6':
        return 'sh'
    return 'sz'


def secid_of(code):
    """东财 secid：沪市 1.xxxxxx，其余 0.xxxxxx。"""
    if code[0] == '6':
        return '1.' + code
    return '0.' + code


def valid_code(c):
    return bool(re.fullmatch(r'\d{6}', c or ''))


_STOCK_PREFIX3 = {'600', '601', '603', '605', '688', '689',   # 沪市主板 / 科创板
                  '000', '001', '002', '003', '300', '301',   # 深市主板 / 创业板
                  '920'}                                     # 北交所新代码
_STOCK_PREFIX2 = {'43', '83', '87', '88'}                    # 北交所 430/83x/87x/88x


def is_stock_code(c):
    """是不是 A 股个股（按真实代码段判断）。

    只放行沪深主板/科创板/创业板/北交所个股；ETF/LOF/基金/债券
    （如 487001 港股50R、510300、100700）一律 False。
    """
    c = (c or '').strip()
    if not re.fullmatch(r'\d{6}', c):
        return False
    return c[:3] in _STOCK_PREFIX3 or c[:2] in _STOCK_PREFIX2


def cn_only(s):
    """只保留汉字，去掉字母/数字/标点及 -W/-S/-B 等后缀。"""
    return re.sub(r'[^\u4e00-\u9fff]', '', s or '')
