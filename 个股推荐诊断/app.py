# -*- coding: utf-8 -*-
"""玩转A股 · 个股推荐 / 诊断服务（入口）。

只做路径引导与启动；业务代码按层拆在：
    core/       配置、网络、代码规则
    data/       东财 / 新浪 / 腾讯 / 通达信桥
    services/   名称解析、市场环境、档案、诊断
    api/        路由与响应

启动：双击「启动.bat」，或在本目录执行 `python app.py`。
"""
import os
import sys

BASE = os.path.dirname(os.path.abspath(__file__))
if BASE not in sys.path:
    sys.path.insert(0, BASE)

from server import main  # noqa: E402

if __name__ == '__main__':
    main()
