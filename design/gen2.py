#!/usr/bin/env python3
"""Stashd draft: Ember layout, neutral graphite with depth (Rune-like), dark + light."""
import sys
from pathlib import Path
sys.path.insert(0, str(Path(__file__).parent))
from gen import ITEMS, ico, esc, THUMB, SETTINGS, FONTS  # noqa

OUT = Path(__file__).parent

def body(it):
    if it["t"] == "color":
        return f'<span class="ttl mono"><span class="sw" style="background:{it["title"]}"></span>{esc(it["title"])}</span>'
    cls = " mono" if it["t"] in ("code", "path") else ""
    d = ' dir="rtl" lang="ar"' if it.get("rtl") else ""
    return f'<span class="ttl{cls}"{d}>{esc(it["title"])}</span>'

def rows():
    out, n = [], 0
    for g, its in [("Pinned", [i for i in ITEMS if i["pin"]]), ("Today", [i for i in ITEMS if not i["pin"]])]:
        out.append(f'<div class="glabel">{g}<span>{len(its)}</span></div>')
        for it in its:
            n += 1
            lead = (f'<img class="thumb" src="{THUMB}">' if it["t"] == "image"
                    else f'<span class="tile t-{it["t"]}">{ico(it["t"])}</span>')
            meta = f'{it["app"]} · {it["ago"]}' + (" · 1920×1080" if it["t"] == "image" else "")
            pin = f'<span class="pinned">{ico("pin")}</span>' if it["pin"] else ""
            out.append(f'<div class="row" data-row data-type="{it["t"]}" data-pin="{int(it["pin"])}">{lead}'
                       f'<div class="col">{body(it)}<span class="meta">{meta}</span></div>{pin}<kbd>{n if n < 10 else ""}</kbd></div>')
    return "".join(out)

def mini():
    out = []
    for i, it in enumerate([x for x in ITEMS if x["t"] != "image"][:6]):
        out.append(f'<div class="mrow{" sel" if i == 0 else ""}"><span class="tile sm t-{it["t"]}">{ico(it["t"])}</span>{body(it)}<kbd>{i+1}</kbd></div>')
    return "".join(out)

def settings():
    out = []
    for sec, opts in SETTINGS:
        out.append(f'<div class="slabel">{sec}</div><div class="card">')
        for label, on in opts:
            out.append(f'<div class="srow"><span>{esc(label)}</span><span class="tog{" on" if on else ""}"><i></i></span></div>')
        out.append("</div>")
    return "".join(out)

ACCENTS = ["#7c9cff", "#a78bfa", "#5eead4", "#f0abfc", "#fbbf24", "#f87171"]

def window(theme):
    return f"""
<div class="win {theme}"><div class="top">
  <div class="brand"><span class="logo"></span>Stashd<span class="count">2,148</span><span class="sp"></span><span class="iconbtn">{ico("gear")}</span></div>
  <div class="search">{ico("search")}<span>Search your stash…</span><kbd class="k">/</kbd></div>
  <div class="seg"><span class="on" data-chip="all">All</span><span data-chip="text">Text</span><span data-chip="url">Links</span><span data-chip="code">Code</span><span data-chip="image">Images</span><i class="ind"></i></div>
</div><div class="list">{rows()}</div>
<div class="foot"><span><kbd>1–9</kbd> paste</span><span><kbd>⇧↵</kbd> plain text</span><span><kbd>P</kbd> pin</span><span><kbd>?</kbd> help</span></div></div>"""

HTML = f"""<!doctype html><html><head><meta charset="utf-8"><title>Stashd draft</title>{FONTS}<style>
:root{{--acc:#7c9cff}}
*{{box-sizing:border-box;margin:0}}
body{{font:14px/1.45 Inter,'Noto Sans Arabic',system-ui;color:#e9e9ee;background:#08080a;min-height:100vh;padding:40px 44px;
  background-image:radial-gradient(1100px 700px at 75% -10%,#1d2233 0,transparent 60%),radial-gradient(800px 600px at -10% 110%,#161a24 0,transparent 60%)}}
h1{{font-size:12px;font-weight:600;letter-spacing:.1em;text-transform:uppercase;color:#7d7d8a}}h2{{font-size:24px;font-weight:600;margin:4px 0 26px;letter-spacing:-.01em}}
.stage{{display:grid;grid-template-columns:420px 420px 1fr;gap:30px;align-items:start}}.cap{{font-size:12px;color:#7d7d8a;margin:12px 4px 0;max-width:420px}}
.ic{{width:17px;height:17px;flex:none}}

/* ---------- depth system: 3 elevation levels ---------- */
.win{{--s0:#121216;--s1:#1a1a20;--s2:#23232b;--fg:#ececf2;--mut:#8b8b98;--line:rgba(255,255,255,.06);--hi:rgba(255,255,255,.07);
  position:relative;border-radius:20px;background:linear-gradient(180deg,#17171c,#111115);color:var(--fg);overflow:hidden;
  box-shadow:0 0 0 1px rgba(255,255,255,.07),inset 0 1px 0 var(--hi),0 2px 4px rgba(0,0,0,.3),0 12px 24px rgba(0,0,0,.35),0 40px 80px -10px rgba(0,0,0,.6)}}
.win.light{{--s0:#f6f6f8;--s1:#ffffff;--s2:#eeeef2;--fg:#17171c;--mut:#55555f;--line:rgba(0,0,0,.09);--hi:rgba(255,255,255,.9);
  background:linear-gradient(180deg,#fbfbfc,#f2f2f5);box-shadow:0 0 0 1px rgba(0,0,0,.07),inset 0 1px 0 #fff,0 2px 4px rgba(0,0,0,.05),0 14px 30px rgba(0,0,0,.10),0 40px 80px -20px rgba(0,0,0,.25)}}
.top{{padding:14px 14px 10px;position:relative;z-index:2;background:linear-gradient(180deg,var(--s0),transparent)}}
.brand{{display:flex;align-items:center;gap:9px;font-weight:600;font-size:13px;padding:2px 4px 12px}}.sp{{flex:1}}
.logo{{width:18px;height:18px;border-radius:6px;background:linear-gradient(145deg,var(--acc),color-mix(in oklab,var(--acc) 40%,#000));box-shadow:inset 0 1px 0 rgba(255,255,255,.35),0 2px 6px color-mix(in oklab,var(--acc) 45%,transparent)}}
.count{{font-weight:500;font-size:11px;color:var(--mut);background:var(--s2);padding:1px 7px;border-radius:99px}}
.iconbtn{{width:28px;height:28px;border-radius:8px;display:grid;place-items:center;color:var(--mut)}}.iconbtn:hover{{background:var(--s2);color:var(--fg)}}
.search{{display:flex;align-items:center;gap:10px;height:42px;padding:0 12px;border-radius:12px;background:var(--s1);color:var(--mut);
  box-shadow:inset 0 0 0 1px var(--line),inset 0 1px 2px rgba(0,0,0,.25)}}.search span{{flex:1}}
.light .search{{box-shadow:inset 0 0 0 1px var(--line),inset 0 1px 2px rgba(0,0,0,.05)}}
.seg{{position:relative;display:flex;gap:2px;margin-top:10px;padding:3px;border-radius:11px;background:var(--s1);box-shadow:inset 0 0 0 1px var(--line)}}
.seg span{{position:relative;z-index:1;flex:1;text-align:center;font-size:12px;font-weight:500;padding:5px 0;border-radius:8px;color:var(--mut);cursor:pointer;transition:color .2s}}
.seg span.on{{color:var(--fg)}}
.ind{{position:absolute;top:3px;bottom:3px;left:3px;border-radius:8px;background:var(--s2);box-shadow:inset 0 1px 0 var(--hi),0 1px 3px rgba(0,0,0,.3);transition:transform .35s cubic-bezier(.3,1.4,.5,1),width .35s}}
.light .seg{{background:#e9e9ee}}.light .ind{{background:#fff;box-shadow:0 1px 3px rgba(0,0,0,.16),0 0 0 1px rgba(0,0,0,.06)}}
.list{{height:470px;overflow:auto;padding:0 8px 18px;scrollbar-width:none}}
.glabel{{display:flex;justify-content:space-between;font-size:11px;font-weight:600;color:var(--mut);letter-spacing:.06em;text-transform:uppercase;padding:12px 10px 6px}}.glabel span{{font-weight:500;opacity:.7}}
.row{{position:relative;display:flex;align-items:center;gap:12px;height:54px;padding:0 10px;border-radius:13px;transition:background .15s}}
.row:after{{content:"";position:absolute;inset:0;border-radius:13px;pointer-events:none;transition:box-shadow .2s,background .2s}}
.row.sel{{background:var(--s1)}}
.row.sel:after{{box-shadow:inset 0 0 0 1px color-mix(in oklab,var(--acc) 55%,transparent),inset 0 1px 0 var(--hi),0 6px 18px -6px color-mix(in oklab,var(--acc) 35%,transparent)}}
.light .row.sel{{background:#fff}}.light .row.sel:after{{box-shadow:inset 0 0 0 1.5px var(--acc),0 6px 16px -6px color-mix(in oklab,var(--acc) 45%,transparent)}}
.col{{flex:1;min-width:0;display:flex;flex-direction:column;gap:2px}}
.ttl{{unicode-bidi:isolate;white-space:nowrap;overflow:hidden;text-overflow:ellipsis;font-size:13.5px}}.ttl[dir=rtl]{{text-align:right;font-family:'Noto Sans Arabic'}}
.mono{{font-family:'JetBrains Mono',monospace;font-size:12.5px}}.meta{{font-size:11.5px;color:var(--mut)}}
.tile{{width:34px;height:34px;border-radius:10px;display:grid;place-items:center;flex:none;background:var(--s2);
  box-shadow:inset 0 1px 0 var(--hi),0 1px 2px rgba(0,0,0,.35)}}.tile .ic{{width:16px;height:16px}}
.light .tile{{background:#fff;box-shadow:0 0 0 1px rgba(0,0,0,.06),0 1px 2px rgba(0,0,0,.06)}}
.tile.sm{{width:26px;height:26px;border-radius:8px}}.tile.sm .ic{{width:14px;height:14px}}
.t-url{{color:#7cb7ff}}.t-code{{color:#6ee7b7}}.t-color{{color:#c4b5fd}}.t-path{{color:#fcd34d}}.t-text{{color:var(--mut)}}
.light .t-url{{color:#2563eb}}.light .t-code{{color:#059669}}.light .t-path{{color:#b45309}}.light .t-color{{color:#7c3aed}}
.thumb{{width:34px;height:34px;border-radius:10px;object-fit:cover;box-shadow:0 0 0 1px rgba(255,255,255,.1),0 2px 6px rgba(0,0,0,.4)}}
.sw{{display:inline-block;width:12px;height:12px;border-radius:4px;margin-right:7px;vertical-align:-1px;box-shadow:inset 0 0 0 1px rgba(255,255,255,.25)}}
.pinned{{color:var(--acc)}}.pinned .ic{{width:14px;height:14px;fill:currentColor}}
kbd{{font:600 10.5px Inter;min-width:22px;height:22px;padding:0 5px;display:inline-grid;place-items:center;border-radius:7px;color:var(--mut);background:var(--s1);
  box-shadow:inset 0 0 0 1px var(--line),0 1px 0 rgba(0,0,0,.4)}}
.light kbd{{background:#fff;box-shadow:0 0 0 1px rgba(0,0,0,.08),0 1px 0 rgba(0,0,0,.08)}}
.row.sel kbd{{color:#fff;background:var(--acc);box-shadow:0 2px 8px -2px var(--acc)}}
.foot{{display:flex;justify-content:space-between;padding:10px 16px;border-top:1px solid var(--line);font-size:11.5px;color:var(--mut)}}.foot kbd{{margin-right:5px;height:20px;min-width:20px}}
.k{{height:20px}}

/* ---------- cursor popup ---------- */
.desk{{position:relative;height:392px;border-radius:20px;overflow:hidden;background:linear-gradient(160deg,#1a1e2b,#0d0e12);box-shadow:0 0 0 1px rgba(255,255,255,.06)}}
.desk:before{{content:"";position:absolute;inset:0;background:radial-gradient(400px 220px at 30% 20%,rgba(124,156,255,.18),transparent 70%)}}
.fakeapp{{position:absolute;inset:20px 20px auto 20px;height:120px;border-radius:12px;background:#0b0b0e;box-shadow:0 0 0 1px rgba(255,255,255,.06);padding:14px 16px;font-size:13px;color:#cfd0da}}
.caret{{display:inline-block;width:2px;height:16px;background:var(--acc);vertical-align:-3px;animation:b 1s steps(1) infinite}}@keyframes b{{50%{{opacity:0}}}}
.cur{{position:absolute;left:146px;top:60px;z-index:3}}.cur .ic{{width:20px;height:20px;fill:#fff;color:#111;filter:drop-shadow(0 2px 3px #000)}}
.pop{{position:absolute;left:131px;top:92px;width:316px;padding:6px;border-radius:16px;color:#ececf2;
  background:rgba(28,28,34,.78);backdrop-filter:blur(24px) saturate(1.4);
  box-shadow:0 0 0 1px rgba(255,255,255,.09),inset 0 1px 0 rgba(255,255,255,.08),0 10px 30px rgba(0,0,0,.45),0 30px 60px -10px rgba(0,0,0,.6);
  transform-origin:12px -8px;animation:pop .42s cubic-bezier(.25,1.5,.45,1)}}
.pop:before{{content:"";position:absolute;left:12px;top:-6px;width:12px;height:12px;transform:rotate(45deg);background:rgba(34,34,41,.95);
  box-shadow:-1px -1px 0 rgba(255,255,255,.09);border-radius:3px 0 0 0}}
@keyframes pop{{from{{opacity:0;transform:scale(.86) translateY(-6px)}}}}
.pop .ps{{display:flex;align-items:center;gap:8px;height:34px;padding:0 10px;font-size:12.5px;color:#8b8b98;border-bottom:1px solid rgba(255,255,255,.06);margin-bottom:4px}}
.mrow{{--s1:#26262e;--s2:#2c2c35;--hi:rgba(255,255,255,.07);--line:rgba(255,255,255,.06);--mut:#8b8b98;
  display:flex;align-items:center;gap:10px;height:38px;padding:0 8px;border-radius:10px;font-size:13px}}
.mrow .ttl{{flex:1;font-size:13px}}.mrow.sel{{background:rgba(255,255,255,.07);box-shadow:inset 0 0 0 1px color-mix(in oklab,var(--acc) 50%,transparent)}}
.mrow.sel kbd{{color:#fff;background:var(--acc)}}

/* ---------- settings ---------- */
.set{{padding:16px}}.set .head{{display:flex;align-items:center;gap:10px;margin-bottom:6px}}.set h3{{font-size:15px;font-weight:600}}
.slabel{{font-size:11px;font-weight:600;color:var(--mut);letter-spacing:.06em;text-transform:uppercase;margin:14px 6px 6px}}
.card{{border-radius:12px;background:var(--s1);box-shadow:0 0 0 1px var(--line),inset 0 1px 0 var(--hi);overflow:hidden}}
.srow{{display:flex;justify-content:space-between;align-items:center;gap:16px;padding:10px 14px;font-size:13px}}.srow span:first-child{{min-width:0}}.srow+.srow{{border-top:1px solid var(--line)}}
.tog{{width:38px;height:22px;border-radius:99px;flex:none;cursor:pointer;position:relative;background:var(--s2);box-shadow:inset 0 1px 3px rgba(0,0,0,.4),inset 0 0 0 1px var(--line);transition:background .25s}}
.tog i{{position:absolute;top:2px;left:2px;width:18px;height:18px;border-radius:50%;background:linear-gradient(#fff,#e6e6ea);box-shadow:0 1px 3px rgba(0,0,0,.4);transition:transform .35s cubic-bezier(.3,1.5,.5,1)}}
.tog.on{{background:var(--acc);box-shadow:inset 0 1px 2px rgba(0,0,0,.25),0 0 12px -2px var(--acc)}}.tog.on i{{transform:translateX(16px)}}
.acc{{display:flex;gap:10px;padding:12px 14px}}.acc span{{width:26px;height:26px;border-radius:50%;cursor:pointer;box-shadow:inset 0 1px 0 rgba(255,255,255,.35),0 2px 6px rgba(0,0,0,.4)}}
.acc span.on{{outline:2px solid var(--fg);outline-offset:3px}}
.modes{{display:grid;grid-template-columns:1fr 1fr 1fr;gap:8px;padding:12px 14px}}.mode{{height:54px;border-radius:10px;box-shadow:0 0 0 1px var(--line);display:grid;place-items:end start;padding:6px 8px;font-size:11px;color:var(--mut)}}
.mode.on{{box-shadow:0 0 0 2px var(--acc)}}
</style></head><body>
<h1>Draft · Ember layout, native depth</h1><h2>Stashd</h2>
<div class="stage">
 <div id="dark">{window("dark")}<p class="cap">Dark. Three elevation levels: window, raised tiles and selected row, floating popups. The selected row lifts with an accent edge and soft glow; the number key lights up.</p></div>
 <div id="light">{window("light")}<p class="cap">Light, same structure. Follows the system theme automatically.</p></div>
 <div>
  <div class="desk"><div class="fakeapp">Hey Ahmed, the release link is <span class="caret"></span></div><span class="cur">{ico("cursor")}</span>
   <div class="pop"><div class="ps">{ico("search")}Type to filter</div>{mini()}</div></div>
  <p class="cap">At the cursor: a frosted 316px popover that springs out of the pointer, notch pointing at it. 1–6 pastes instantly, typing filters, Esc or click outside closes.</p>
  <div class="win set" style="margin-top:26px"><div class="head"><span class="logo"></span><h3>Settings</h3></div>
   {settings()}
   <div class="slabel">Appearance</div><div class="card">
    <div class="modes"><div class="mode on" style="background:linear-gradient(135deg,#1a1a20,#0e0e11)">Dark</div><div class="mode" style="background:linear-gradient(135deg,#fff,#ececf0)">Light</div><div class="mode" style="background:linear-gradient(90deg,#1a1a20 50%,#f2f2f5 50%)">System</div></div>
    <div class="acc">{''.join(f'<span class="{"on" if i==0 else ""}" data-acc="{c}" style="background:{c}"></span>' for i,c in enumerate(ACCENTS))}</div></div>
  </div><p class="cap">Settings: grouped cards in plain sentences. Accent colour picker updates the whole app live; try clicking one.</p>
 </div>
</div>
<script>
document.querySelectorAll('.win:not(.set)').forEach(w=>{{
  const rows=[...w.querySelectorAll('[data-row]')];let sel=0;const paint=()=>rows.forEach((r,i)=>r.classList.toggle('sel',i===sel));
  rows.forEach((r,i)=>r.addEventListener('mouseenter',()=>{{sel=i;paint()}}));paint();
  w.addEventListener('mouseenter',()=>window._w={{rows,get sel(){{return sel}},set sel(v){{sel=v;paint()}}}});
  const seg=w.querySelector('.seg'),ind=seg.querySelector('.ind');
  const place=el=>{{ind.style.width=el.offsetWidth+'px';ind.style.transform=`translateX(${{el.offsetLeft-3}}px)`}};
  requestAnimationFrame(()=>place(seg.querySelector('.on')));
  seg.querySelectorAll('span').forEach(s=>s.addEventListener('click',()=>{{seg.querySelectorAll('span').forEach(x=>x.classList.remove('on'));s.classList.add('on');place(s);
    const f=s.dataset.chip;w.querySelectorAll('[data-type]').forEach(r=>r.style.display=(f==='all'||r.dataset.type===f)?'':'none')}}));
}});
document.addEventListener('keydown',e=>{{const w=window._w;if(!w)return;if(e.key==='ArrowDown'){{w.sel=Math.min(w.rows.length-1,w.sel+1);e.preventDefault()}}if(e.key==='ArrowUp'){{w.sel=Math.max(0,w.sel-1);e.preventDefault()}}}});
document.querySelectorAll('.tog').forEach(t=>t.addEventListener('click',()=>t.classList.toggle('on')));
document.querySelectorAll('[data-acc]').forEach(a=>a.addEventListener('click',()=>{{document.documentElement.style.setProperty('--acc',a.dataset.acc);document.querySelectorAll('[data-acc]').forEach(x=>x.classList.remove('on'));a.classList.add('on')}}));
</script></body></html>"""

(OUT / "stashd.html").write_text(HTML)
print("ok")
