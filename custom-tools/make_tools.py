import json, urllib.request

import os
BASE = os.environ.get("ARTEX_URL", "http://127.0.0.1:8797")
def post(path, body, tok=None):
    req = urllib.request.Request(BASE+path, data=json.dumps(body).encode(), method="POST")
    req.add_header("Content-Type","application/json")
    if tok: req.add_header("Authorization","Bearer "+tok)
    try:
        with urllib.request.urlopen(req, timeout=30) as r: return r.status, r.read().decode()
    except urllib.error.HTTPError as e: return e.code, e.read().decode()

tok = json.loads(post("/api/auth/login", {"username":"ARTEX","password":__import__("os").environ.get("ARTEX_PASSWORD","")})[1])["token"]

def S(props, required): return {"type":"object","properties":props,"required":required,"additionalProperties":True}

HTTP_PROBE = r'''
import json, sys, ssl, urllib.request, urllib.error
p = json.load(sys.stdin)
url = p.get("url") or p.get("target")
if not url: print("ERROR: falta url"); sys.exit(1)
method = (p.get("method") or "GET").upper()
hdrs = p.get("headers") or {}
hdrs.setdefault("User-Agent", p.get("user_agent") or "Mozilla/5.0 (compatible; ARTEX)")
data = p.get("data")
if isinstance(data, (dict, list)): data = json.dumps(data).encode(); hdrs.setdefault("Content-Type","application/json")
elif isinstance(data, str): data = data.encode()
ctx = ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
req = urllib.request.Request(url, data=data, method=method, headers=hdrs)
try:
    with urllib.request.urlopen(req, timeout=int(p.get("timeout",15)), context=ctx) as r:
        body = r.read(2_000_000); code = r.status; h = dict(r.headers)
except urllib.error.HTTPError as e:
    body = e.read(2_000_000); code = e.code; h = dict(e.headers)
except Exception as e:
    print("ERROR:", e); sys.exit(1)
import hashlib
h2 = {k: v for k, v in h.items() if k.lower() not in ("set-cookie",)}
print(json.dumps({"status": code, "headers": h2, "length": len(body),
                  "sha256": hashlib.sha256(body).hexdigest()[:16],
                  "body": body[:4000].decode("utf-8","replace")}, indent=1))
'''

SUBDOMAIN = r'''
import json, sys, re, ssl, socket, urllib.request
p = json.load(sys.stdin); d = (p.get("domain") or "").strip().lower()
if not d: print("ERROR: falta domain"); sys.exit(1)
names = set(); out = {}
def get(u):
    try:
        req = urllib.request.Request(u, headers={"User-Agent":"Mozilla/5.0"})
        return urllib.request.urlopen(req, timeout=int(p.get("timeout",20))).read().decode("utf-8","replace")
    except Exception: return ""
try:
    data = json.loads(get("https://crt.sh/?q=%25."+d+"&output=json"))
    for e in data:
        for n in (e.get("name_value") or "").split("\n"):
            n = n.strip().lower().lstrip("*.")
            if n.endswith("."+d) or n == d: names.add(n)
except Exception: pass
for line in get("https://rapiddns.io/subdomain/"+d+"?full=1").split("\n"):
    for m in re.findall(r"([a-z0-9_.-]+\."+re.escape(d)+r")", line.lower()): names.add(m.lstrip("*."))
for line in get("https://api.hackertarget.com/hostsearch/?q="+d).split("\n"):
    m = re.search(r"([a-z0-9_.-]+\."+re.escape(d)+r")", line.lower())
    if m: names.add(m.group(1))
for n in sorted(names):
    try: ip = socket.gethostbyname(n)
    except Exception: ip = ""
    if ip: out[n] = ip
print(json.dumps({"domain": d, "count": len(out), "subdomains": out}, indent=1))
'''

S3 = r'''
import json, sys, ssl, urllib.request, urllib.error
p = json.load(sys.stdin); b = (p.get("bucket") or "").strip()
if not b: print("ERROR: falta bucket"); sys.exit(1)
ctx = ssl.create_default_context(); ctx.check_hostname=False; ctx.verify_mode=ssl.CERT_NONE
res = {}
for proto in ("https",):
    for ep in ("s3.amazonaws.com", "s3.us-east-1.amazonaws.com", "s3.eu-west-1.amazonaws.com"):
        u = proto+"://"+b+"."+ep+"/"
        try:
            r = urllib.request.urlopen(urllib.request.Request(u, headers={"User-Agent":"Mozilla/5.0"}), timeout=12, context=ctx)
            body = r.read(4000).decode("utf-8","replace"); res[u] = {"status": r.status, "body": body[:800]}
        except urllib.error.HTTPError as e:
            body = e.read(2000).decode("utf-8","replace"); res[u] = {"status": e.code, "body": body[:400]}
        except Exception as e: res[u] = {"error": str(e)}
w = "http://"+b+".s3-website-us-east-1.amazonaws.com/"
try:
    r = urllib.request.urlopen(w, timeout=12); res[w] = {"status": r.status}
except Exception as e: res[w] = {"error": str(e)}
print(json.dumps(res, indent=1)[:6000])
'''

JWT = r'''
import json, sys, base64, hmac, hashlib
p = json.load(sys.stdin)
def b64d(s): return base64.urlsafe_b64decode(s + "="*(-len(s)%4))
def b64e(b): return base64.urlsafe_b64encode(b).rstrip(b"=")
def parts(t):
    a = t.split("."); return a
mode = p.get("mode") or "decode"
tok = p.get("token") or ""
if mode == "decode":
    a = parts(tok)
    out = {"header": json.loads(b64d(a[0])) if len(a)>0 else None, "payload": json.loads(b64d(a[1])) if len(a)>1 else None}
    print(json.dumps(out, indent=1)); sys.exit(0)
header = {"alg": "none", "typ":"JWT"} if mode=="forge_none" else {"alg":"HS256","typ":"JWT"}
payload = p.get("payload") or {}
h = b64e(json.dumps(header,separators=(",",":")).encode()); b = b64e(json.dumps(payload,separators=(",",":")).encode())
if mode == "forge_none": print(h.decode()+"."+b.decode()+".")
elif mode == "forge_hs256":
    sig = hmac.new((p.get("secret") or "").encode(), (h.decode()+"."+b.decode()).encode(), hashlib.sha256).digest()
    print(h.decode()+"."+b.decode()+"."+b64e(sig).decode())
else: print("ERROR: mode desconocido")
'''

CORS = r'''
import json, sys, urllib.request, urllib.error
p = json.load(sys.stdin); u = p.get("url"); o = p.get("origin") or "https://evil.example"
if not u: print("ERROR: falta url"); sys.exit(1)
res = {}
def call(method, headers):
    req = urllib.request.Request(u, method=method, headers=headers)
    try:
        r = urllib.request.urlopen(req, timeout=12); return r.status, dict(r.headers)
    except urllib.error.HTTPError as e: return e.code, dict(e.headers)
    except Exception as e: return None, {"error": str(e)}
s1, h1 = call("OPTIONS", {"Origin": o, "Access-Control-Request-Method": p.get("method","GET"), "Access-Control-Request-Headers": "authorization,content-type"})
res["preflight"] = {"status": s1, "acao": h1.get("Access-Control-Allow-Origin"), "acac": h1.get("Access-Control-Allow-Credentials"), "acam": h1.get("Access-Control-Allow-Methods")}
s2, h2 = call(p.get("method","GET"), {"Origin": o})
res["actual"] = {"status": s2, "acao": h2.get("Access-Control-Allow-Origin"), "acac": h2.get("Access-Control-Allow-Credentials")}
res["reflected"] = (h1.get("Access-Control-Allow-Origin")==o or h2.get("Access-Control-Allow-Origin")==o)
print(json.dumps(res, indent=1))
'''

CSRF = r'''
import json, sys, re, urllib.request
p = json.load(sys.stdin); u = p.get("url")
if not u: print("ERROR: falta url"); sys.exit(1)
try:
    html = urllib.request.urlopen(urllib.request.Request(u, headers={"User-Agent":"Mozilla/5.0"}), timeout=15).read().decode("utf-8","replace")
except Exception as e: print("ERROR:", e); sys.exit(1)
tokens = {}
for m in re.finditer(r'name=["\']([^"\']*(?:csrf|token|nonce|authenticity)[^"\']*)["\'][^>]*value=["\']([^"\']+)["\']', html, re.I):
    tokens[m.group(1)] = m.group(2)
for m in re.finditer(r'value=["\']([^"\']+)["\'][^>]*name=["\']([^"\']*(?:csrf|token|nonce|authenticity)[^"\']*)["\']', html, re.I):
    tokens[m.group(2)] = m.group(1)
for m in re.finditer(r'<meta[^>]+(?:name|property)=["\']([^"\']*(?:csrf|token)[^"\']*)["\'][^>]+content=["\']([^"\']+)["\']', html, re.I):
    tokens[m.group(1)] = m.group(2)
print(json.dumps({"url": u, "tokens": tokens}, indent=1))
'''

AUTH0 = r'''
import json, sys, urllib.request, urllib.error
p = json.load(sys.stdin); base = p.get("base") or p.get("domain")
if not base: print("ERROR: falta base"); sys.exit(1)
if not base.startswith("http"): base = "https://" + base
eps = ["/.well-known/openid-configuration", "/co/authenticate", "/oauth/token", "/u/login", "/authorize"]
out = {}
for e in eps:
    u = base.rstrip("/")+e
    try:
        r = urllib.request.urlopen(urllib.request.Request(u, headers={"User-Agent":"Mozilla/5.0"}), timeout=12)
        out[e] = {"status": r.status, "body": r.read(1500).decode("utf-8","replace")}
    except urllib.error.HTTPError as e2:
        out[e] = {"status": e2.code, "body": e2.read(600).decode("utf-8","replace")}
    except Exception as e2: out[e] = {"error": str(e2)}
print(json.dumps(out, indent=1)[:6000])
'''

AURA = r'''
import json, sys, urllib.request
p = json.load(sys.stdin); host = p.get("host"); action = p.get("action") or "aura"
if not host: print("ERROR: falta host"); sys.exit(1)
url = host.rstrip("/") + "/s/sfsites/aura"
msg = {"actions":[{"id":"1;a","descriptor":action,"callingDescriptor":"UNKNOWN","params":p.get("params") or {}}]}
body = json.dumps({"message":json.dumps(msg),"aura.context":json.dumps({"mode":"PROD","fwuid":p.get("fwuid","")}),"aura.token":p.get("token","")}).encode()
req = urllib.request.Request(url, data=body, headers={"Content-Type":"application/x-www-form-urlencoded","User-Agent":"Mozilla/5.0"})
try:
    r = urllib.request.urlopen(req, timeout=20); print(r.status); print(r.read(4000).decode("utf-8","replace"))
except Exception as e: print("ERROR:", e); sys.exit(1)
'''

BROWSER = r'''
import json, sys
p = json.load(sys.stdin); u = p.get("url")
if not u: print("ERROR: falta url"); sys.exit(1)
from playwright.sync_api import sync_playwright
with sync_playwright() as pw:
    b = pw.chromium.launch(args=["--no-sandbox"])
    pg = b.new_page(user_agent=p.get("user_agent") or None)
    resp = pg.goto(u, timeout=int(p.get("timeout_ms",30000)), wait_until="domcontentloaded")
    out = {"url": pg.url, "status": resp.status if resp else None, "title": pg.title()}
    if p.get("screenshot_path"):
        pg.screenshot(path=p["screenshot_path"], full_page=True); out["screenshot"] = p["screenshot_path"]
    out["dom"] = pg.content()[:5000]
    b.close()
print(json.dumps(out, indent=1)[:8000])
'''

TOOLS = [
 ("http_probe","Peticion HTTP controlada (metodo, cabeceras, body, UA, TLS permisivo). Devuelve status, cabeceras, tamano, hash y cuerpo.",HTTP_PROBE,S({"url":{"type":"string"},"method":{"type":"string"},"headers":{"type":"object"},"data":{},"user_agent":{"type":"string"},"timeout":{"type":"number"}},["url"])),
 ("subdomain_enum","Enumera subdominios via crt.sh + rapiddns + hackertarget y resuelve DNS.",SUBDOMAIN,S({"domain":{"type":"string"},"timeout":{"type":"number"}},["domain"])),
 ("s3_probe","Prueba un bucket S3: endpoints, website y errores de acceso.",S3,S({"bucket":{"type":"string"}},["bucket"])),
 ("jwt_toolkit","Decodifica y forja JWT (alg none / HS256).",JWT,S({"mode":{"type":"string","enum":["decode","forge_none","forge_hs256"]},"token":{"type":"string"},"secret":{"type":"string"},"payload":{"type":"object"}},["mode"])),
 ("cors_test","Prueba CORS: preflight y peticion real, reflexion de origen y credenciales.",CORS,S({"url":{"type":"string"},"origin":{"type":"string"},"method":{"type":"string"}},["url"])),
 ("csrf_nonce","Extrae tokens CSRF/nonce de un HTML (inputs y metas).",CSRF,S({"url":{"type":"string"}},["url"])),
 ("auth0_probe","Sondea endpoints de un realm Auth0 (openid-configuration, /co/authenticate, /oauth/token).",AUTH0,S({"base":{"type":"string"},"domain":{"type":"string"}},["base"])),
 ("aura_caller","Construye y envia el sobre de Salesforce Aura (/s/sfsites/aura).",AURA,S({"host":{"type":"string"},"action":{"type":"string"},"params":{"type":"object"},"fwuid":{"type":"string"},"token":{"type":"string"}},["host"])),
 ("browser_capture","Abre una URL con Chromium/Playwright y devuelve estado, titulo, DOM y captura opcional.",BROWSER,S({"url":{"type":"string"},"screenshot_path":{"type":"string"},"timeout_ms":{"type":"number"},"user_agent":{"type":"string"}},["url"])),
]
for key, desc, code, schema in TOOLS:
    st, body = post("/api/tools/custom", {"key":key,"description":desc,"kind":"script","schema":schema,"exec":{"code":code,"timeout_ms":180000},"agents":["mainagent","planner","worker"],"enabled":True}, tok)
    print(key, "->", st, body[:120])
