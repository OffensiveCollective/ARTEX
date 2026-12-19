#!/usr/bin/env python3
"""Exporta las custom tools del panel a JSON en este directorio.

Usa ARTEX_URL (por defecto http://127.0.0.1:8797; en el stack panel-artx es http://127.0.0.1:8799) y
ARTEX_PASSWORD (password del admin) para autenticarse."""
import json, sys, urllib.request, os

BASE = os.environ.get("ARTEX_URL", "http://127.0.0.1:8797")
PW = os.environ.get("ARTEX_PASSWORD", "")

def req(path, method="GET", body=None, tok=None):
    r = urllib.request.Request(BASE+path, data=json.dumps(body).encode() if body is not None else None, method=method)
    r.add_header("Content-Type","application/json")
    if tok: r.add_header("Authorization","Bearer "+tok)
    with urllib.request.urlopen(r, timeout=30) as x: return json.loads(x.read().decode())

tok = req("/api/auth/login", "POST", {"username":"ARTEX","password":PW})["token"]
tools = req("/api/tools", tok=tok)["tools"]
n = 0
for t in tools:
    if t.get("kind") in (None, "builtin") or t.get("system"): continue
    out = {k: t.get(k) for k in ("key","description","kind","schema","exec","agents","enabled","deferred") if t.get(k) is not None}
    with open(os.path.join(os.path.dirname(__file__), t["key"]+".json"), "w") as f:
        json.dump(out, f, indent=2, ensure_ascii=False); f.write("\n")
    n += 1
print(f"exportadas {n} herramientas")
