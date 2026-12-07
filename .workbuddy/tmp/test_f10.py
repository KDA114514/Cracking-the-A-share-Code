# -*- coding: utf-8 -*-
import json, urllib.request

UA = {"User-Agent": "Mozilla/5.0", "Referer": "https://emweb.securities.eastmoney.com/"}

def get(url):
    req = urllib.request.Request(url, headers=UA)
    return json.loads(urllib.request.urlopen(req, timeout=12).read().decode("utf-8", "ignore"))

d = get("https://datacenter.eastmoney.com/securities/api/data/v1/get?reportName=RPT_F10_FINANCE_MAINFINADATA&columns=ALL&filter=(SECUCODE%3D%22600036.SH%22)&pageNumber=1&pageSize=2&sortTypes=-1&sortColumns=REPORT_DATE&source=HSF10&client=PC")
rows = d["result"]["data"]
for r in rows:
    print("报告期:", r["REPORT_DATE_NAME"])
    for k in ["TOTALOPERATEREVE","PARENTNETPROFIT","TOTALOPERATEREVETZ","PARENTNETPROFITTZ","XSMLL","XSJLL","ROEJQ","ROEKCJQ","ZCFZL","EPSJB","BPS","ZZCJLL","MGJYXJJE","YSTZ","SJLTZ","KFJLRGDHBZC"]:
        if k in r:
            print("  %s = %s" % (k, r[k]))
