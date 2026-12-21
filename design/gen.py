#!/usr/bin/env python3
"""Generate 3 clipse-gui redesign sketches. Each page shows: main window, at-cursor popup, settings."""
import html, json
from pathlib import Path

OUT = Path(__file__).parent

ITEMS = [
    dict(t="text", title="اتفقنا نتقابل بكرة الساعة ٨ عند المكتب، هات اللابتوب معاك", app="WhatsApp", ago="now", pin=False, rtl=True),
    dict(t="url", title="github.com/d7omdev/clipse-gui/releases/tag/v0.10.0", app="Zen", ago="2m", pin=False),
    dict(t="code", title="hyprctl dispatch exec '[float; size 420 520] clipse-gui'", app="Kitty", ago="6m", pin=True),
    dict(t="image", title="screenshot-2026-12-20-1832.png", app="grim", ago="11m", pin=False, img=True),
    dict(t="color", title="#8B5CF6", app="Figma", ago="24m", pin=False),
    dict(t="path", title="~/workspace/apps/clipse-gui/clipse_gui/ui/list_row.py", app="Nautilus", ago="40m", pin=False),
    dict(t="text", title="Thanks for the quick reply. I can start on the 4th of January, happy to do a call this week.", app="Thunderbird", ago="1h", pin=True),
    dict(t="code", title="SELECT id, title, created_at FROM clips WHERE pinned = 1 ORDER BY created_at DESC;", app="Zed", ago="2h", pin=False),
    dict(t="url", title="open.spotify.com/playlist/1H56B9MsX96TgnlVNHpjTE", app="Zen", ago="3h", pin=False),
    dict(t="text", title="ssh d7om@ssh.d7om.dev -o ProxyCommand='cloudflared access ssh --hostname %h'", app="Kitty", ago="5h", pin=False),
]

ICONS = {  # simple inline SVG glyphs (lucide-like)
    "text": '<path d="M4 6h16M4 12h10M4 18h13"/>',
    "url": '<path d="M10 14a4 4 0 0 0 5.66 0l3-3a4 4 0 0 0-5.66-5.66l-1 1"/><path d="M14 10a4 4 0 0 0-5.66 0l-3 3a4 4 0 0 0 5.66 5.66l1-1"/>',
    "code": '<path d="m8 8-4 4 4 4M16 8l4 4-4 4"/>',
    "image": '<rect x="3" y="4" width="18" height="16" rx="3"/><circle cx="9" cy="10" r="2"/><path d="m21 16-5-5-9 9"/>',
    "color": '<circle cx="12" cy="12" r="8"/><path d="M12 4a8 8 0 0 0 0 16z" fill="currentColor"/>',
    "path": '<path d="M4 7a2 2 0 0 1 2-2h4l2 2h6a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2z"/>',
    "pin": '<path d="M12 17v5M9 3h6l-1 6 4 4H6l4-4z"/>',
    "search": '<circle cx="11" cy="11" r="7"/><path d="m20 20-4-4"/>',
    "gear": '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.7 1.7 0 0 0-1.8-.3 1.7 1.7 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.7 1.7 0 0 0-1.1-1.5 1.7 1.7 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.7 1.7 0 0 0 .3-1.8 1.7 1.7 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.7 1.7 0 0 0 1.5-1.1 1.7 1.7 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.7 1.7 0 0 0 1.8.3H9a1.7 1.7 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.7 1.7 0 0 0 1 1.5 1.7 1.7 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.7 1.7 0 0 0-.3 1.8V9a1.7 1.7 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.7 1.7 0 0 0-1.5 1z"/>',
    "shield": '<path d="M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6z"/>',
    "cursor": '<path d="m4 4 7 17 2.5-7.5L21 11z"/>',
}

def ico(name, cls="ic"):
    return f'<svg class="{cls}" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">{ICONS[name]}</svg>'

def esc(s): return html.escape(s)

THUMB = ("data:image/svg+xml;utf8," +
         "<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 160 100'><defs><linearGradient id='g' x1='0' x2='1' y1='0' y2='1'>"
         "<stop offset='0' stop-color='%232b2140'/><stop offset='1' stop-color='%23131a2e'/></linearGradient></defs>"
         "<rect width='160' height='100' fill='url(%23g)'/><rect x='12' y='14' width='70' height='8' rx='4' fill='%238b5cf6'/>"
         "<rect x='12' y='30' width='120' height='6' rx='3' fill='%23ffffff30'/><rect x='12' y='42' width='96' height='6' rx='3' fill='%23ffffff22'/>"
         "<rect x='12' y='62' width='54' height='24' rx='6' fill='%2322d3ee55'/><rect x='72' y='62' width='54' height='24' rx='6' fill='%23ffffff18'/></svg>")

SETTINGS = [
    ("General", [("Paste into the previous app on Enter", True), ("Open at cursor position", True), ("Close when focus is lost", True), ("Start the clipboard service on login", True)]),
    ("Privacy", [("Ignore password managers (Bitwarden, KeePassXC, 1Password)", True), ("Ignore copies from incognito windows", True), ("Pause history", False)]),
    ("Storage", [("Keep pinned items forever", True), ("Store images", True)]),
]

COMMON_JS = """
const rows=[...document.querySelectorAll('[data-row]')];let sel=0;
function paint(){rows.forEach((r,i)=>r.classList.toggle('sel',i===sel));}
document.addEventListener('keydown',e=>{if(e.key==='ArrowDown'){sel=Math.min(rows.length-1,sel+1);paint();e.preventDefault()}if(e.key==='ArrowUp'){sel=Math.max(0,sel-1);paint();e.preventDefault()}});
rows.forEach((r,i)=>r.addEventListener('mouseenter',()=>{sel=i;paint()}));
document.querySelectorAll('[data-chip]').forEach(c=>c.addEventListener('click',()=>{document.querySelectorAll('[data-chip]').forEach(x=>x.classList.remove('on'));c.classList.add('on');const f=c.dataset.chip;document.querySelectorAll('[data-type]').forEach(r=>r.style.display=(f==='all'||r.dataset.type===f||(f==='pin'&&r.dataset.pin==='1'))?'':'none')}));
document.querySelectorAll('.tog').forEach(t=>t.addEventListener('click',()=>t.classList.toggle('on')));
paint();
"""

FONTS = '<link rel="preconnect" href="https://fonts.googleapis.com"><link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&family=JetBrains+Mono:wght@400;500&family=Noto+Sans+Arabic:wght@400;500;600&display=swap" rel="stylesheet">'

def body_of(it):
    if it["t"] == "color":
        return f'<span class="sw" style="background:{it["title"]}"></span><span class="mono">{esc(it["title"])}</span>'
    cls = "mono" if it["t"] in ("code", "path") else ""
    d = ' dir="rtl" lang="ar"' if it.get("rtl") else ""
    return f'<span class="ttl {cls}"{d}>{esc(it["title"])}</span>'

def toggles(prefix=""):
    out = []
    for sec, opts in SETTINGS:
        out.append(f'<div class="sgroup"><div class="slabel">{sec}</div>')
        for label, on in opts:
            out.append(f'<div class="srow"><span>{esc(label)}</span><span class="tog{" on" if on else ""}"><i></i></span></div>')
        out.append('</div>')
    return "".join(out)

# ---------------------------------------------------------------- Variant A: Palette (Raycast-like split)
def variant_a():
    rows = []
    for i, it in enumerate(ITEMS):
        rows.append(f'''<div class="row" data-row data-type="{it["t"]}" data-pin="{int(it["pin"])}">
  <span class="tico t-{it["t"]}">{ico(it["t"])}</span>{body_of(it)}
  {'<span class="pinb">'+ico("pin")+'</span>' if it["pin"] else ''}<span class="meta">{it["ago"]}</span></div>''')
    mini = []
    for i, it in enumerate(ITEMS[:7]):
        mini.append(f'''<div class="mrow{' sel' if i==0 else ''}"><span class="tico t-{it["t"]}">{ico(it["t"])}</span>{body_of(it)}<kbd>{i+1}</kbd></div>''')
    return f"""<!doctype html><html><head><meta charset="utf-8"><title>A · Palette</title>{FONTS}<style>
:root{{--bg:#0c0c10;--panel:#15151b;--panel2:#1b1b23;--line:#ffffff12;--fg:#ececf1;--mut:#8a8a99;--acc:#8b5cf6;--acc2:#a78bfa}}
*{{box-sizing:border-box;margin:0}}body{{font:14px/1.45 Inter,'Noto Sans Arabic',system-ui;color:var(--fg);background:radial-gradient(1200px 700px at 20% 10%,#2a1d4a 0,#0b0b10 60%);min-height:100vh;padding:36px 40px}}
h1{{font-size:13px;font-weight:600;letter-spacing:.08em;text-transform:uppercase;color:var(--mut);margin-bottom:6px}}h2{{font-size:22px;margin-bottom:22px}}
.stage{{display:grid;grid-template-columns:780px 1fr;gap:28px;align-items:start}}
.cap{{font-size:12px;color:var(--mut);margin:10px 2px 0}}
.win{{background:color-mix(in oklab,var(--panel) 92%,transparent);border:1px solid var(--line);border-radius:16px;box-shadow:0 30px 80px #0009,inset 0 1px #ffffff0d;overflow:hidden;backdrop-filter:blur(20px)}}
.search{{display:flex;align-items:center;gap:12px;padding:16px 18px;border-bottom:1px solid var(--line)}}.search input{{flex:1;background:none;border:0;color:var(--fg);font:inherit;font-size:16px;outline:0}}
.ic{{width:18px;height:18px;flex:none}}.search .ic{{color:var(--mut)}}
.chips{{display:flex;gap:6px;padding:10px 14px;border-bottom:1px solid var(--line)}}.chip{{padding:4px 10px;border-radius:999px;font-size:12px;color:var(--mut);cursor:pointer;border:1px solid transparent}}.chip.on{{background:#8b5cf622;color:var(--acc2);border-color:#8b5cf644}}.chip:hover{{color:var(--fg)}}
.split{{display:grid;grid-template-columns:1fr 300px;height:400px}}.list{{overflow:auto;padding:6px}}
.row{{display:flex;align-items:center;gap:10px;height:40px;padding:0 10px;border-radius:9px;cursor:default}}.row.sel{{background:#8b5cf61f;box-shadow:inset 0 0 0 1px #8b5cf655}}
.ttl{{flex:1;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}}.ttl[dir=rtl]{{text-align:right;font-family:'Noto Sans Arabic',Inter}}
.mono{{font-family:'JetBrains Mono',monospace;font-size:12.5px}}.meta{{color:var(--mut);font-size:12px;width:30px;text-align:right}}
.tico{{width:26px;height:26px;border-radius:7px;display:grid;place-items:center;flex:none;background:#ffffff0a}}.tico .ic{{width:15px;height:15px}}
.t-url{{color:#60a5fa}}.t-code{{color:#34d399}}.t-image{{color:#f472b6}}.t-color{{color:#c4b5fd}}.t-path{{color:#fbbf24}}.t-text{{color:#cbd5e1}}
.pinb{{color:var(--acc2)}}.pinb .ic{{width:14px;height:14px}}.sw{{width:16px;height:16px;border-radius:5px;box-shadow:inset 0 0 0 1px #fff3}}
.row:has(.sw) .mono{{flex:1}}
.prev{{border-left:1px solid var(--line);padding:16px;display:flex;flex-direction:column;gap:12px;background:#0000001a}}
.prev .big{{font-size:14px;line-height:1.6;background:var(--panel2);border-radius:10px;padding:12px;font-family:'Noto Sans Arabic',Inter}}
.kv{{display:grid;grid-template-columns:80px 1fr;gap:6px 10px;font-size:12px}}.kv b{{color:var(--mut);font-weight:500}}
.bar{{display:flex;justify-content:space-between;align-items:center;padding:10px 14px;border-top:1px solid var(--line);font-size:12px;color:var(--mut)}}.acts{{display:flex;gap:14px}}
kbd{{font:500 11px Inter;padding:2px 6px;border-radius:5px;background:#ffffff12;border:1px solid #ffffff1a;color:var(--fg);margin-right:4px}}
/* desktop for cursor popup */
.desk{{position:relative;height:380px;border-radius:16px;border:1px solid var(--line);background:linear-gradient(135deg,#1a1430,#0e1220);overflow:hidden}}
.fakeapp{{position:absolute;inset:18px 18px auto 18px;height:140px;border-radius:10px;background:#0f0f14;border:1px solid var(--line);padding:14px;font-size:13px;color:#cfcfe0}}
.caret{{display:inline-block;width:2px;height:16px;background:var(--acc2);vertical-align:-3px;animation:b 1s steps(1) infinite}}@keyframes b{{50%{{opacity:0}}}}
.pop{{position:absolute;left:190px;top:70px;width:340px;padding:6px;border-radius:14px;background:#16161dee;border:1px solid #ffffff1a;box-shadow:0 24px 60px #000b;backdrop-filter:blur(18px);transform-origin:top left;animation:pop .18s cubic-bezier(.2,.9,.3,1.2)}}
@keyframes pop{{from{{opacity:0;transform:scale(.94) translateY(-4px)}}}}
.pop .s{{display:flex;gap:8px;align-items:center;padding:8px 10px;color:var(--mut);font-size:13px;border-bottom:1px solid var(--line);margin-bottom:4px}}
.mrow{{display:flex;align-items:center;gap:8px;height:32px;padding:0 8px;border-radius:8px;font-size:13px}}.mrow .tico{{width:22px;height:22px}}.mrow.sel{{background:#8b5cf62a}}.mrow kbd{{margin:0;opacity:.7}}
.cur{{position:absolute;left:182px;top:60px;color:#fff;filter:drop-shadow(0 2px 3px #000)}}.cur .ic{{width:20px;height:20px;fill:#fff}}
/* settings */
.set{{display:grid;grid-template-columns:170px 1fr;height:330px;margin-top:22px}}.nav{{border-right:1px solid var(--line);padding:12px 8px;display:flex;flex-direction:column;gap:2px}}
.nav a{{display:flex;gap:10px;align-items:center;padding:8px 10px;border-radius:8px;color:var(--mut);font-size:13px}}.nav a.on{{background:#ffffff0d;color:var(--fg)}}.nav .ic{{width:16px;height:16px}}
.spane{{padding:16px 20px;overflow:auto}}.sgroup{{margin-bottom:16px}}.slabel{{font-size:11px;text-transform:uppercase;letter-spacing:.08em;color:var(--mut);margin-bottom:6px}}
.srow{{display:flex;justify-content:space-between;align-items:center;gap:16px;padding:10px 12px;background:var(--panel2);font-size:13px}}.srow:first-of-type{{border-radius:10px 10px 0 0}}.srow:last-child{{border-radius:0 0 10px 10px}}.srow+.srow{{border-top:1px solid var(--line)}}
.tog{{width:34px;height:20px;border-radius:99px;background:#ffffff1f;position:relative;flex:none;cursor:pointer;transition:.2s}}.tog i{{position:absolute;top:3px;left:3px;width:14px;height:14px;border-radius:50%;background:#fff;transition:.2s}}.tog.on{{background:var(--acc)}}.tog.on i{{left:17px}}
</style></head><body>
<h1>Draft A</h1><h2>Palette: search first, live preview pane, like Raycast</h2>
<div class="stage"><div>
<div class="win"><div class="search">{ico("search")}<input placeholder="Search 2,148 clips…  try  type:link  or  from:kitty"><kbd>Tab</kbd>pinned</div>
<div class="chips"><span class="chip on" data-chip="all">All</span><span class="chip" data-chip="pin">Pinned</span><span class="chip" data-chip="text">Text</span><span class="chip" data-chip="url">Links</span><span class="chip" data-chip="code">Code</span><span class="chip" data-chip="image">Images</span><span class="chip" data-chip="color">Colors</span></div>
<div class="split"><div class="list">{''.join(rows)}</div>
<div class="prev"><div class="big" dir="rtl">اتفقنا نتقابل بكرة الساعة ٨ عند المكتب، هات اللابتوب معاك</div>
<div class="kv"><b>Type</b><span>Text · Arabic</span><b>From</b><span>WhatsApp</span><b>Copied</b><span>Today, 18:41</span><b>Size</b><span>52 characters</span></div></div></div>
<div class="bar"><span>2,148 clips · 3 pinned</span><span class="acts"><span><kbd>↵</kbd>Paste</span><span><kbd>⇧↵</kbd>Plain text</span><span><kbd>P</kbd>Pin</span><span><kbd>⌫</kbd>Delete</span></span></div></div>
<p class="cap">Main window. ↑↓ moves the selection; chips filter. One accent colour means selected, nothing else competes.</p>
<div class="win set"><div class="nav"><a class="on">{ico("gear")}General</a><a>{ico("shield")}Privacy</a><a>{ico("image")}Appearance</a><a>{ico("path")}Storage</a><a>{ico("code")}Shortcuts</a></div><div class="spane">{toggles()}</div></div>
<p class="cap">Settings: sidebar sections, grouped switches, plain sentences instead of config keys.</p>
</div><div>
<div class="desk"><div class="fakeapp">Hey Ahmed, the link is <span class="caret"></span></div><span class="cur">{ico("cursor")}</span>
<div class="pop"><div class="s">{ico("search")}Type to filter</div>{''.join(mini)}</div></div>
<p class="cap">At cursor: a 340px popover anchored at the pointer, springs open, 1–9 to paste instantly, Esc or click outside closes. Same rows as the main window, no tiny cards.</p>
</div></div><script>{COMMON_JS}</script></body></html>"""

# ---------------------------------------------------------------- Variant B: Ember (warm, grouped, numbered)
def variant_b():
    groups = [("Pinned", [it for it in ITEMS if it["pin"]]), ("Today", [it for it in ITEMS if not it["pin"]])]
    out, n = [], 0
    for g, its in groups:
        out.append(f'<div class="glabel">{g}</div>')
        for it in its:
            n += 1
            if it["t"] == "image":
                out.append(f'''<div class="row img" data-row data-type="image" data-pin="0"><img src="{THUMB}"><div class="col"><span class="ttl">{esc(it["title"])}</span><span class="meta">{it["app"]} · {it["ago"]} · 1920×1080</span></div><kbd>{n if n<10 else ""}</kbd></div>''')
                continue
            out.append(f'''<div class="row" data-row data-type="{it["t"]}" data-pin="{int(it["pin"])}"><span class="dot t-{it["t"]}">{ico(it["t"])}</span><div class="col">{body_of(it)}<span class="meta">{it["app"]} · {it["ago"]}</span></div><kbd>{n if n<10 else ""}</kbd></div>''')
    mini = []
    for i, it in enumerate([x for x in ITEMS if x["t"] != "image"][:6]):
        mini.append(f'<div class="mrow{" sel" if i==0 else ""}"><span class="num">{i+1}</span>{body_of(it)}</div>')
    return f"""<!doctype html><html><head><meta charset="utf-8"><title>B · Ember</title>{FONTS}<style>
:root{{--bg:#1a1614;--panel:#221d1a;--panel2:#2b2521;--line:#ffffff10;--fg:#f3ece6;--mut:#a3968c;--acc:#f59e5b;--acc2:#ffb27a}}
*{{box-sizing:border-box;margin:0}}body{{font:14px/1.45 Inter,'Noto Sans Arabic',system-ui;color:var(--fg);background:radial-gradient(900px 600px at 80% 0,#3b2417,#120f0e 65%);min-height:100vh;padding:36px 40px}}
h1{{font-size:13px;font-weight:600;letter-spacing:.08em;text-transform:uppercase;color:var(--mut);margin-bottom:6px}}h2{{font-size:22px;margin-bottom:22px}}
.stage{{display:grid;grid-template-columns:440px 1fr;gap:32px;align-items:start}}.cap{{font-size:12px;color:var(--mut);margin:10px 2px 0}}
.win{{background:var(--panel);border:1px solid var(--line);border-radius:22px;box-shadow:0 30px 80px #0009;overflow:hidden}}
.top{{padding:16px 16px 10px}}.search{{display:flex;align-items:center;gap:10px;background:var(--panel2);border-radius:14px;padding:11px 14px;color:var(--mut)}}.ic{{width:18px;height:18px;flex:none}}
.chips{{display:flex;gap:6px;margin-top:10px;flex-wrap:wrap}}.chip{{padding:5px 11px;border-radius:10px;font-size:12px;background:#ffffff08;color:var(--mut);cursor:pointer}}.chip.on{{background:var(--acc);color:#1a1210;font-weight:600}}
.list{{height:470px;overflow:auto;padding:0 10px 10px}}.glabel{{font-size:11px;font-weight:600;color:var(--mut);letter-spacing:.06em;text-transform:uppercase;padding:12px 8px 6px}}
.row{{display:flex;align-items:center;gap:12px;padding:9px 10px;border-radius:14px;transition:background .12s}}.row.sel{{background:#f59e5b1c}}.row.sel kbd{{background:var(--acc);color:#1a1210;border-color:transparent}}
.col{{flex:1;min-width:0;display:flex;flex-direction:column;gap:1px}}.ttl{{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}}.ttl[dir=rtl]{{text-align:right;font-family:'Noto Sans Arabic'}}
.mono{{font-family:'JetBrains Mono',monospace;font-size:12.5px}}.meta{{font-size:11.5px;color:var(--mut)}}
.dot{{width:32px;height:32px;border-radius:10px;display:grid;place-items:center;background:#ffffff0a;flex:none}}.dot .ic{{width:16px;height:16px}}
.t-url{{color:#7dd3fc}}.t-code{{color:#86efac}}.t-color{{color:#d8b4fe}}.t-path{{color:#fcd34d}}.t-text{{color:#e7d9cf}}
.row.img img{{width:64px;height:40px;border-radius:8px;object-fit:cover;box-shadow:0 0 0 1px #ffffff1a}}
.sw{{width:14px;height:14px;border-radius:4px;display:inline-block;vertical-align:-2px;margin-right:6px}}
kbd{{font:600 11px Inter;width:22px;height:22px;display:grid;place-items:center;border-radius:7px;background:#ffffff0d;border:1px solid #ffffff14;color:var(--mut);flex:none}}
.foot{{display:flex;justify-content:space-between;padding:10px 18px;border-top:1px solid var(--line);font-size:12px;color:var(--mut)}}
.desk{{position:relative;height:300px;border-radius:22px;background:linear-gradient(160deg,#2a1d16,#151110);border:1px solid var(--line);overflow:hidden}}
.fakeapp{{position:absolute;inset:20px 20px auto 20px;height:120px;border-radius:12px;background:#0f0c0b;border:1px solid var(--line);padding:14px;font-size:13px;color:#e8dcd2}}
.caret{{display:inline-block;width:2px;height:16px;background:var(--acc);vertical-align:-3px;animation:b 1s steps(1) infinite}}@keyframes b{{50%{{opacity:0}}}}
.pop{{position:absolute;left:236px;top:78px;width:300px;padding:8px;border-radius:18px;background:#2a231fee;border:1px solid #ffffff1c;box-shadow:0 20px 50px #000c;backdrop-filter:blur(16px);animation:pop .2s cubic-bezier(.2,.9,.3,1.25);transform-origin:top left}}
.pop:before{{content:"";position:absolute;left:14px;top:-6px;width:12px;height:12px;background:#2a231f;border-left:1px solid #ffffff1c;border-top:1px solid #ffffff1c;transform:rotate(45deg)}}
@keyframes pop{{from{{opacity:0;transform:scale(.9)}}}}
.mrow{{display:flex;align-items:center;gap:10px;padding:7px 8px;border-radius:11px;font-size:13px}}.mrow .ttl{{flex:1}}.mrow.sel{{background:#f59e5b24}}
.num{{width:20px;height:20px;border-radius:6px;display:grid;place-items:center;font-size:11px;font-weight:700;background:#ffffff10;color:var(--mut)}}.mrow.sel .num{{background:var(--acc);color:#1a1210}}
.cur{{position:absolute;left:226px;top:66px}}.cur .ic{{width:20px;height:20px;fill:#fff;color:#fff}}
.set{{margin-top:22px;padding:18px}}.seth{{display:flex;gap:8px;margin-bottom:14px}}.tab{{padding:6px 12px;border-radius:10px;font-size:13px;color:var(--mut)}}.tab.on{{background:var(--panel2);color:var(--fg)}}
.sgroup{{margin-bottom:14px}}.slabel{{font-size:11px;font-weight:600;color:var(--mut);letter-spacing:.06em;text-transform:uppercase;margin:0 4px 6px}}
.srow{{display:flex;justify-content:space-between;align-items:center;gap:14px;padding:11px 14px;background:var(--panel2);border-radius:12px;margin-bottom:4px;font-size:13px}}
.tog{{width:36px;height:22px;border-radius:99px;background:#ffffff1c;position:relative;flex:none;cursor:pointer;transition:.2s}}.tog i{{position:absolute;top:3px;left:3px;width:16px;height:16px;border-radius:50%;background:#fff;transition:.2s}}.tog.on{{background:var(--acc)}}.tog.on i{{left:17px}}
.themes{{display:flex;gap:8px;margin-top:6px}}.th{{width:56px;height:38px;border-radius:10px;border:2px solid transparent}}.th.on{{border-color:var(--acc)}}
</style></head><body>
<h1>Draft B</h1><h2>Ember: warm and soft, grouped by Pinned / Today, number keys everywhere</h2>
<div class="stage"><div>
<div class="win"><div class="top"><div class="search">{ico("search")}Search clipboard…</div>
<div class="chips"><span class="chip on" data-chip="all">All</span><span class="chip" data-chip="text">Text</span><span class="chip" data-chip="url">Links</span><span class="chip" data-chip="code">Code</span><span class="chip" data-chip="image">Images</span></div></div>
<div class="list">{''.join(out)}</div><div class="foot"><span>2,148 clips</span><span>1–9 paste · P pin · ? help</span></div></div>
<p class="cap">Main window: two-line rows (content + where it came from), real image thumbnails at row height, never giant cards.</p>
</div><div>
<div class="desk"><div class="fakeapp">Meeting notes: <span class="caret"></span></div><span class="cur">{ico("cursor")}</span><div class="pop">{''.join(mini)}</div></div>
<p class="cap">At cursor: speech-bubble popover with a notch pointing at the pointer. Six recent clips, press a number and it pastes. Typing filters.</p>
<div class="win set"><div class="seth"><span class="tab on">General</span><span class="tab">Privacy</span><span class="tab">Look</span><span class="tab">Keys</span></div>{toggles()}
<div class="slabel" style="margin-top:6px">Theme</div><div class="themes"><span class="th on" style="background:linear-gradient(135deg,#221d1a,#f59e5b)"></span><span class="th" style="background:linear-gradient(135deg,#1e1e2e,#cba6f7)"></span><span class="th" style="background:linear-gradient(135deg,#2e3440,#88c0d0)"></span><span class="th" style="background:linear-gradient(135deg,#282828,#fabd2f)"></span><span class="th" style="background:linear-gradient(135deg,#fdf6e3,#268bd2)"></span></div></div>
<p class="cap">Settings: tabs on top, card rows, theme picker shows real swatches instead of a dropdown of names.</p>
</div></div><script>{COMMON_JS}</script></body></html>"""

# ---------------------------------------------------------------- Variant C: Shelf (visual grid)
def variant_c():
    cards = []
    for it in ITEMS:
        t = it["t"]
        if t == "image":
            inner = f'<img src="{THUMB}">'
        elif t == "color":
            inner = f'<div class="swbig" style="background:{it["title"]}"></div><div class="cap2 mono">{it["title"]}</div>'
        elif t == "url":
            dom = it["title"].split("/")[0]
            inner = f'<div class="dom">{esc(dom)}</div><div class="cap2">{esc("/".join(it["title"].split("/")[1:]))}</div>'
        else:
            cls = "mono" if t in ("code", "path") else ""
            d = ' dir="rtl"' if it.get("rtl") else ""
            inner = f'<div class="txt {cls}"{d}>{esc(it["title"])}</div>'
        cards.append(f'''<div class="card c-{t}" data-row data-type="{t}" data-pin="{int(it["pin"])}"><div class="body">{inner}</div><div class="cf"><span class="t-{t}">{ico(t)}</span>{it["app"]} · {it["ago"]}{'<span class="pin">'+ico("pin")+'</span>' if it["pin"] else ''}</div></div>''')
    strip = []
    for i, it in enumerate(ITEMS[:5]):
        t = it["t"]
        if t == "image": inner = f'<img src="{THUMB}">'
        elif t == "color": inner = f'<div class="swbig" style="background:{it["title"]}"></div>'
        else:
            d = ' dir="rtl"' if it.get("rtl") else ""
            inner = f'<div class="txt{" mono" if t in ("code","path") else ""}"{d}>{esc(it["title"])}</div>'
        strip.append(f'<div class="sc{" sel" if i==0 else ""}"><div class="body">{inner}</div><span class="k">{i+1}</span></div>')
    return f"""<!doctype html><html><head><meta charset="utf-8"><title>C · Shelf</title>{FONTS}<style>
:root{{--bg:#0b0f12;--panel:#11171b;--panel2:#172027;--line:#ffffff10;--fg:#e6f0f2;--mut:#7f9299;--acc:#2dd4bf}}
*{{box-sizing:border-box;margin:0}}body{{font:14px/1.45 Inter,'Noto Sans Arabic',system-ui;color:var(--fg);background:radial-gradient(900px 600px at 10% 100%,#0f3a3a,#080b0d 65%);min-height:100vh;padding:36px 40px}}
h1{{font-size:13px;font-weight:600;letter-spacing:.08em;text-transform:uppercase;color:var(--mut);margin-bottom:6px}}h2{{font-size:22px;margin-bottom:22px}}
.cap{{font-size:12px;color:var(--mut);margin:10px 2px 0}}.ic{{width:16px;height:16px;flex:none}}
.win{{background:var(--panel);border:1px solid var(--line);border-radius:18px;box-shadow:0 30px 80px #0009;overflow:hidden}}
.head{{display:flex;gap:10px;align-items:center;padding:14px 16px;border-bottom:1px solid var(--line)}}.search{{flex:1;display:flex;gap:10px;align-items:center;color:var(--mut);font-size:15px}}.search .ic{{width:18px;height:18px}}
.chip{{padding:5px 10px;border-radius:8px;font-size:12px;color:var(--mut);cursor:pointer}}.chip.on{{background:#2dd4bf22;color:var(--acc)}}
.grid{{display:grid;grid-template-columns:repeat(5,1fr);gap:10px;padding:14px;height:310px;overflow:auto;align-content:start}}
.card{{background:var(--panel2);border-radius:14px;border:1px solid var(--line);display:flex;flex-direction:column;overflow:hidden;height:136px;transition:transform .12s,box-shadow .12s}}
.card.sel{{box-shadow:0 0 0 2px var(--acc),0 10px 30px #2dd4bf22;transform:translateY(-2px)}}
.body{{flex:1;padding:12px;overflow:hidden;position:relative}}.card img,.sc img{{width:100%;height:100%;object-fit:cover;display:block}}.c-image .body{{padding:0}}
.txt{{font-size:13px;display:-webkit-box;-webkit-line-clamp:4;-webkit-box-orient:vertical;overflow:hidden}}.txt[dir=rtl]{{font-family:'Noto Sans Arabic';text-align:right}}.mono{{font-family:'JetBrains Mono',monospace;font-size:11.5px}}
.swbig{{height:58px;border-radius:10px;box-shadow:inset 0 0 0 1px #fff2}}.cap2{{font-size:12px;color:var(--mut);margin-top:8px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}}
.dom{{font-weight:600;font-size:15px}}.cf{{display:flex;align-items:center;gap:6px;padding:7px 12px;font-size:11px;color:var(--mut);border-top:1px solid var(--line)}}.cf .pin{{margin-left:auto;color:var(--acc)}}
.t-url{{color:#60a5fa}}.t-code{{color:#34d399}}.t-image{{color:#f472b6}}.t-color{{color:#c4b5fd}}.t-path{{color:#fbbf24}}.t-text{{color:#cbd5e1}}
.lower{{display:grid;grid-template-columns:1fr 420px;gap:28px;margin-top:24px;align-items:start}}
.desk{{position:relative;height:210px;border-radius:18px;background:linear-gradient(150deg,#10282a,#0b0f12);border:1px solid var(--line);overflow:hidden}}
.fakeapp{{position:absolute;inset:18px 18px auto 18px;height:90px;border-radius:12px;background:#080b0d;border:1px solid var(--line);padding:14px;font-size:13px}}
.caret{{display:inline-block;width:2px;height:16px;background:var(--acc);vertical-align:-3px;animation:b 1s steps(1) infinite}}@keyframes b{{50%{{opacity:0}}}}
.strip{{position:absolute;left:120px;top:76px;display:flex;gap:8px;padding:8px;border-radius:16px;background:#121a1fee;border:1px solid #ffffff1c;box-shadow:0 20px 50px #000c;animation:pop .2s cubic-bezier(.2,.9,.3,1.2)}}@keyframes pop{{from{{opacity:0;transform:translateY(6px) scale(.96)}}}}
.sc{{width:108px;height:96px;border-radius:11px;background:var(--panel2);overflow:hidden;position:relative;border:1px solid var(--line)}}.sc .body{{padding:9px}}.sc .txt{{font-size:11.5px;-webkit-line-clamp:4}}.sc.sel{{box-shadow:0 0 0 2px var(--acc)}}
.sc .swbig{{height:100%}}.sc:has(img) .body,.sc:has(.swbig) .body{{padding:0}}
.k{{position:absolute;right:6px;bottom:6px;font:700 10px Inter;background:#000a;padding:1px 6px;border-radius:5px;color:var(--fg)}}.sc.sel .k{{background:var(--acc);color:#04201d}}
.cur{{position:absolute;left:110px;top:64px}}.cur .ic{{width:20px;height:20px;fill:#fff;color:#fff}}
.set{{padding:16px}}.sgroup{{margin-bottom:12px}}.slabel{{font-size:11px;color:var(--mut);letter-spacing:.08em;text-transform:uppercase;margin-bottom:6px}}
.srow{{display:flex;justify-content:space-between;gap:12px;align-items:center;padding:9px 0;border-bottom:1px solid var(--line);font-size:13px}}
.tog{{width:34px;height:20px;border-radius:99px;background:#ffffff1c;position:relative;flex:none;cursor:pointer;transition:.2s}}.tog i{{position:absolute;top:3px;left:3px;width:14px;height:14px;border-radius:50%;background:#fff;transition:.2s}}.tog.on{{background:var(--acc)}}.tog.on i{{left:17px}}
</style></head><body>
<h1>Draft C</h1><h2>Shelf: a visual grid, each clip rendered as what it is</h2>
<div class="win"><div class="head"><div class="search">{ico("search")}Search…</div><span class="chip on" data-chip="all">All</span><span class="chip" data-chip="pin">Pinned</span><span class="chip" data-chip="url">Links</span><span class="chip" data-chip="image">Images</span><span class="chip" data-chip="code">Code</span><span class="chip" data-chip="color">Colors</span></div>
<div class="grid">{''.join(cards)}</div></div>
<p class="cap">Main window: colours show as swatches, links as domain + path, images fill their card, code in mono. Great for images and links, weaker for long text lists.</p>
<div class="lower"><div><div class="desk"><div class="fakeapp">Paste the mockup here → <span class="caret"></span></div><span class="cur">{ico("cursor")}</span><div class="strip">{''.join(strip)}</div></div>
<p class="cap">At cursor: a horizontal strip of the last 5 clips, ←→ and 1–5. Feels like a dock rather than a menu.</p></div>
<div><div class="win set">{toggles()}</div><p class="cap">Settings: one calm scrolling page, hairline separators, no boxes.</p></div></div>
<script>{COMMON_JS.replace("ArrowDown","ArrowRight").replace("ArrowUp","ArrowLeft")}</script></body></html>"""

for name, fn in [("a-palette", variant_a), ("b-ember", variant_b), ("c-shelf", variant_c)]:
    (OUT / f"{name}.html").write_text(fn())
print("ok")
