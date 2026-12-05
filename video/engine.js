// Deterministic timeline engine: everything on screen is a pure function of t (seconds).
const W = 1280, H = 720;
const SCENES = {};          // id -> {css, html, init(root), upd(t, lt, root)}
const ORDER = ['s1', 's2', 's3', 's4', 's5'];
let TL, ANIMS = [], SFX = [], ROOTS = {};

const clamp = (x, a = 0, b = 1) => Math.max(a, Math.min(b, x));
const lerp = (a, b, p) => a + (b - a) * p;
const E = {
  lin: p => p,
  out: p => 1 - Math.pow(1 - p, 3),
  inout: p => p < .5 ? 4 * p * p * p : 1 - Math.pow(-2 * p + 2, 3) / 2,
  back: p => { const c = 1.9; return 1 + (c + 1) * Math.pow(p - 1, 3) + c * Math.pow(p - 1, 2); },
  bounce: p => { const n = 7.5625, d = 2.75;
    if (p < 1 / d) return n * p * p; if (p < 2 / d) return n * (p -= 1.5 / d) * p + .75;
    if (p < 2.5 / d) return n * (p -= 2.25 / d) * p + .9375; return n * (p -= 2.625 / d) * p + .984375; },
};
function rng(seed) { return () => { seed |= 0; seed = seed + 0x6D2B79F5 | 0; let t = Math.imul(seed ^ seed >>> 15, 1 | seed);
  t = t + Math.imul(t ^ t >>> 7, 61 | t) ^ t; return ((t ^ t >>> 14) >>> 0) / 4294967296; }; }
const hash = (n) => { const r = rng(n * 7919 + 13); return r(); };

// ---- cues: "s2" scene start, "s2$" scene end, "2b" line start, "2b$" line end, "2b@word" word, "+0.3" offset
function line(id) { for (const s of TL.scenes) for (const l of s.lines) if (l.id === id) return l; throw Error('no line ' + id); }
function scene(id) { return TL.scenes.find(s => s.id === id); }
function T(spec) {
  spec = String(spec).trim();
  if (/^-?[\d.]+$/.test(spec)) return +spec;
  let off = 0, m;
  while ((m = spec.match(/\s*([+-]\d*\.?\d+)$/))) { off += +m[1]; spec = spec.slice(0, m.index); }
  let t;
  if (/^s\d\$?$/.test(spec)) { const s = scene(spec.replace('$', '')); t = spec.endsWith('$') ? s.end : s.start; }
  else if (spec.includes('@')) {
    const [id, w] = spec.split('@'); const l = line(id);
    const hit = l.words.find(x => x.w.toLowerCase().startsWith(w.toLowerCase()));
    if (!hit) throw Error('no word ' + spec); t = hit.t;
  } else { const l = line(spec.replace('$', '')); t = spec.endsWith('$') ? l.end : l.start; }
  return t + off;
}

// ---- element animations (data-at, data-out, data-fx, data-d, data-steps, data-sfx)
const FX = {
  none: p => ({ o: 1 }),
  fade: p => ({ o: p }),
  up: p => ({ o: p, y: (1 - E.out(p)) * 40 }),
  down: p => ({ o: p, y: -(1 - E.out(p)) * 40 }),
  left: p => ({ o: p, x: -(1 - E.out(p)) * 120 }),
  right: p => ({ o: p, x: (1 - E.out(p)) * 120 }),
  pop: p => ({ o: clamp(p * 3), s: .3 + .7 * E.back(p) }),
  drop: p => ({ o: 1, y: -(1 - E.bounce(p)) * 520 }),
  fall: p => ({ o: 1, y: -(1 - p * p) * 600 }),
  stamp: p => ({ o: clamp(p * 2), s: 2.6 - 1.6 * E.out(p) }),
  zoom: p => ({ o: p, s: 1.25 - .25 * E.out(p), b: (1 - p) * 12 }),
  wipe: p => ({ o: 1, clip: `inset(0 ${(1 - E.out(p)) * 100}% 0 0)` }),
  spin: p => ({ o: clamp(p * 2), s: .2 + .8 * E.back(p), r: (1 - E.out(p)) * -540 }),
  draw: p => ({ o: 1, dash: 1 - E.inout(p) }),
};
function collect(root) {
  root.querySelectorAll('[data-at]').forEach(el => {
    const a = { el, tin: T(el.dataset.at), tout: el.dataset.out ? T(el.dataset.out) : null,
      fx: el.dataset.fx || 'fade', d: +(el.dataset.d || .4), od: +(el.dataset.od || .3),
      steps: +(el.dataset.steps || 0), cps: +(el.dataset.cps || 0) };
    if (a.cps) { a.text = el.textContent; el.textContent = ''; }
    if (a.fx === 'draw') { a.len = el.getTotalLength(); el.style.strokeDasharray = a.len; }
    if (el.dataset.sfx) SFX.push({ t: +a.tin.toFixed(3), name: el.dataset.sfx });
    ANIMS.push(a);
  });
}
function apply(t) {
  for (const a of ANIMS) {
    const vis = t >= a.tin && (a.tout == null || t < a.tout + a.od);
    if (!vis) { if (a.shown !== false) { a.el.style.visibility = 'hidden'; a.el.style.opacity = 0; a.shown = false; } continue; }
    if (a.shown !== true) { a.el.style.visibility = 'visible'; a.shown = true; }
    let p = clamp((t - a.tin) / a.d), q = a.tout == null ? 0 : clamp((t - a.tout) / a.od);
    if (a.steps) { p = Math.floor(p * a.steps) / a.steps; q = Math.ceil(q * a.steps) / a.steps; }
    const f = FX[a.fx](p), s = a.el.style;
    s.opacity = (f.o ?? 1) * (1 - q);
    s.translate = `${(f.x || 0)}px ${(f.y || 0) - q * (a.el.dataset.outy ? 30 : 0)}px`;
    s.scale = (f.s ?? 1);
    s.rotate = (f.r || 0) + 'deg';
    if (f.b !== undefined) s.filter = f.b > .05 ? `blur(${f.b}px)` : '';
    if (f.clip) s.clipPath = f.clip;
    if (f.dash !== undefined) s.strokeDashoffset = f.dash * a.len;
    if (a.cps) { const n = Math.floor((t - a.tin) * a.cps); const txt = a.text.slice(0, n);
      if (a.el.textContent !== txt) a.el.textContent = txt; }
  }
}

// ---- captions: each scene has a .cap; words appear as spoken (data-mode="words") or line at once
function captions(t) {
  for (const s of TL.scenes) {
    const cap = ROOTS[s.id].querySelector('.cap'); if (!cap) continue;
    let cur = null;
    s.lines.forEach((l, i) => { const nx = s.lines[i + 1]; const until = nx && nx.start - l.end < 1.2 ? nx.start : l.end + .6;
      if (t >= l.start - .05 && t < until) cur = l; });
    const box = cap.parentElement.classList.contains('capbox') ? cap.parentElement : cap;
    box.style.visibility = cur ? 'visible' : 'hidden';
    if (!cur) continue;
    let txt = cur.text.replace(/C\.I\.(?=\s+[A-Z])/g, 'CI.').replace(/C\.I\./g, 'CI').replace(/\bP\.R\./g, 'PR').replace(/N\.P\.X\. skills add, moio slash hammock/, 'npx skills add moio/hammock').replace(/D\.B\. cache dump/, 'db-cache-dump');
    if (cap.dataset.mode === 'words') {
      const said = cur.words.filter(w => w.t <= t + .05).length;
      const toks = txt.split(/(\s+)/); let n = 0, out = '';
      for (const k of toks) { if (/\S/.test(k)) n++; if (n > said && t < cur.end) break; out += k; }
      txt = out;
    }
    if (cap.textContent !== txt) cap.textContent = txt;
  }
}

// ---- pixel sprites from char maps
function sprite(map, pal, scale = 4) {
  const rows = map.trim().split('\n').map(r => r.trim()); const w = Math.max(...rows.map(r => r.length));
  const c = document.createElement('canvas'); c.width = w * scale; c.height = rows.length * scale; c.className = 'pix';
  const g = c.getContext('2d');
  rows.forEach((r, y) => [...r].forEach((ch, x) => { if (pal[ch]) { g.fillStyle = pal[ch]; g.fillRect(x * scale, y * scale, scale, scale); } }));
  return c;
}

// ---- boot / seek
window.boot = (timeline) => {
  TL = timeline;
  const stage = document.getElementById('stage');
  for (const id of ORDER) {
    const S = SCENES[id];
    const st = document.createElement('style'); st.textContent = S.css; document.head.appendChild(st);
    const root = document.createElement('div'); root.className = 'scene'; root.id = id; root.innerHTML = S.html;
    stage.appendChild(root); ROOTS[id] = root;
    S.init && S.init(root, scene(id));
  }
  WARP.init(stage);
  for (const id of ORDER) collect(ROOTS[id]);
  SFX.sort((a, b) => a.t - b.t);
  return { total: TL.total, scenes: TL.scenes.map(s => ({ id: s.id, start: s.start, end: s.end })) };
};
window.seek = (t) => {
  for (const s of TL.scenes) {
    const on = t >= s.start && t < s.end; const r = ROOTS[s.id];
    r.style.display = on ? 'block' : 'none';
    if (on) SCENES[s.id].upd(t, t - s.start, r, s);
  }
  apply(t); captions(t); WARP.upd(t);
};
window.sfxList = () => SFX;
