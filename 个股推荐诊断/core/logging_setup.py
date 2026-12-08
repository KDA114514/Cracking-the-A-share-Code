# -*- coding: utf-8 -*-
"""运行期日志：启动、访问、异常都落盘。

默认写到「个股推荐诊断/logs/server.log」，按天滚动为 server.log.YYYYMMDD。
LOG_LEVEL=off 可整体关闭；LOG_DIR 可改落盘目录。
"""
import logging
import os
import re
import sys
from logging.handlers import TimedRotatingFileHandler

from core.config import BASE

LEVELS = {'debug': logging.DEBUG, 'info': logging.INFO,
          'warning': logging.WARNING, 'error': logging.ERROR}
LOG_DIR = os.environ.get('LOG_DIR') or os.path.join(BASE, 'logs')
LOG_NAME = 'server'

_configured = False


def _resolve_level():
    raw = (os.environ.get('LOG_LEVEL') or 'info').strip().lower()
    if raw in ('off', 'none', '0', 'false'):
        return None
    return LEVELS.get(raw, logging.INFO)


def setup():
    """幂等：重复调用只生效一次。返回该 logger。"""
    global _configured
    logger = logging.getLogger(LOG_NAME)
    if _configured or logger.handlers:
        _configured = True
        return logger

    level = _resolve_level()
    if level is None:
        logger.disabled = True
        _configured = True
        return logger

    logger.setLevel(level)
    logger.propagate = False
    fmt = logging.Formatter('%(asctime)s %(levelname)-5s %(message)s',
                            datefmt='%Y-%m-%d %H:%M:%S')

    try:
        os.makedirs(LOG_DIR, exist_ok=True)
        handler = TimedRotatingFileHandler(
            os.path.join(LOG_DIR, '%s.log' % LOG_NAME),
            when='midnight', backupCount=14, encoding='utf-8')
        handler.suffix = '%Y%m%d'
        handler.extMatch = re.compile(r'\A[0-9]{8}\Z')
    except OSError as exc:
        # 目录不可写时退回到 stdout，不要让日志把服务拖死
        print('[日志] 无法写文件（%s），改用标准输出' % exc, file=sys.stderr)
        handler = logging.StreamHandler(sys.stdout)

    handler.setFormatter(fmt)
    logger.addHandler(handler)
    _configured = True
    return logger


def get():
    return setup()


def log_startup(host, port, version, pid):
    get().info('启动 service=%s version=%s pid=%s listen=%s:%s',
               '玩转A股', version, pid, host, port)


def log_access(method, path, code, elapsed_ms, note=''):
    msg = '%s %s -> %s %.1fms' % (method, path, code, elapsed_ms)
    log = get()
    if code >= 500:
        log.error(msg + (' ' + note if note else ''))
    elif code >= 400:
        log.warning(msg + (' ' + note if note else ''))
    else:
        log.info(msg + (' ' + note if note else ''))


def log_exception(path, exc):
    get().exception('未捕获异常 path=%s err=%s: %s', path, type(exc).__name__, exc)
