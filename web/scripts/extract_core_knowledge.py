import ast
import json
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
PY_ROOT = ROOT / "个股推荐诊断"
TARGET = ROOT / "web" / "src" / "core" / "knowledge"


def module(filename):
    return ast.parse((PY_ROOT / filename).read_text(encoding="utf-8"), filename=filename)


def assignment(nodes, name):
    return next(
        node.value for node in nodes
        if isinstance(node, ast.Assign)
        and any(isinstance(t, ast.Name) and t.id == name for t in node.targets)
    )


def literal(nodes, name):
    return ast.literal_eval(assignment(nodes, name))


def name_map(nodes, stocks):
    expr = assignment(nodes, "NAME_MAP")
    expected = ast.parse("{v['name']: k for k, v in STOCK_KB.items()}", mode="eval").body
    if ast.dump(expr) != ast.dump(expected):
        raise ValueError("NAME_MAP comprehension changed; update the extractor")
    names = {record["name"]: code for code, record in stocks.items()}
    updates = [
        node.value for node in nodes
        if isinstance(node, ast.Expr)
        and isinstance(node.value, ast.Call)
        and isinstance(node.value.func, ast.Attribute)
        and isinstance(node.value.func.value, ast.Name)
        and node.value.func.value.id == "NAME_MAP"
        and node.value.func.attr == "update"
    ]
    if not updates:
        raise ValueError("NAME_MAP.update() not found")
    for call in updates:
        if len(call.args) != 1 or call.keywords:
            raise ValueError("NAME_MAP.update() shape changed")
        names.update(ast.literal_eval(call.args[0]))
    return names


def emit(filename, source, imports, bindings):
    header = ""
    if imports:
        header = "import type { " + ", ".join(imports) + " } from '../types'\n"
    content = "\n\n".join(
        f"export const {name}{': ' + annotation if annotation else ''} = "
        + json.dumps(value, ensure_ascii=False, indent=2, allow_nan=False)
        for name, annotation, value in bindings
    )
    (TARGET / filename).write_text(header + "\n" + content + "\n", encoding="utf-8", newline="\n")


def main():
    kb = module("stock_kb.py").body
    app = module("app.py").body
    f10 = module("f10_dynamic.py").body
    stocks = literal(kb, "STOCK_KB")
    raw_sectors = literal(kb, "SECTOR_KB")
    fields = ("position", "profit", "imagination", "stability", "rigid", "feature")
    sectors = {name: dict(zip(fields, row, strict=True)) for name, row in raw_sectors.items()}
    names = name_map(kb, stocks)
    hk = literal(kb, "HK_NAME_MAP")
    leaders = literal(f10, "LEADER_MAP")
    asof = literal(kb, "ASOF")
    market = literal(kb, "MARKET_CONTEXT")
    TARGET.mkdir(parents=True, exist_ok=True)
    emit("stock-kb.ts", "个股推荐诊断/stock_kb.py and app.py.", ["StockKbEntry", "MarketContext"], [
        ("ASOF", "", asof),
        ("MARKET_CONTEXT", "MarketContext", market),
        ("STOCK_KB", "Readonly<Partial<Record<string, StockKbEntry>>>", stocks),
    ])
    emit("sector-kb.ts", "个股推荐诊断/stock_kb.py and f10_dynamic.py.", ["SectorProfile", "LeaderPair"], [
        ("SECTOR_KB", "Readonly<Record<string, SectorProfile>>", sectors),
        ("LEADER_MAP", "readonly LeaderPair[]", leaders),
    ])
    emit("name-map.ts", "个股推荐诊断/stock_kb.py and app.py.", [], [
        ("NAME_MAP", "Readonly<Record<string, string>>", names),
        ("HK_NAME_MAP", "Readonly<Record<string, string>>", hk),
        ("HK_INDUSTRIES", "readonly (readonly [readonly string[], string])[]", literal(kb, "HK_INDUSTRIES")),
    ])
    print(json.dumps({
        "asof": asof, "stocks": len(stocks), "sectors": len(sectors),
        "a_names": len(names), "hk_names": len(hk), "leader_pairs": len(leaders),
        "market_context_keys": len(market), "stock_codes_in_source_order": list(stocks),
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
