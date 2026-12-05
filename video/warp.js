// Time-travel transition: time circuits, 88 MPH, light streaks, flash, fire trails.
const YEARS = ['1991', '1996', '2001', '2013', '2026'];
const INTRO_B = 2.4;
const WARP = {
  init(stage) {
    const st = document.createElement('style'); st.textContent = `
#warp { position:absolute; inset:0; z-index:100; pointer-events:none; }
#warp canvas { position:absolute; inset:0; }
#wblack { position:absolute; inset:0; background:#000; }
#tc { position:absolute; left:250px; top:400px; width:780px; padding:14px 18px 6px; border-radius:10px;
  background:linear-gradient(#5b5e63,#2c2e31 60%,#1d1e20); box-shadow:0 0 0 3px #111, 0 20px 60px #000c, inset 0 1px 0 #999; }
#tc .row { display:flex; gap:10px; align-items:flex-end; margin-bottom:8px; }
#tc .cell { position:relative; background:#090909; border:2px solid #000; border-radius:4px; padding:4px 8px 2px;
  box-shadow: inset 0 0 12px #000; }
#tc .cell i { position:absolute; left:50%; top:-15px; transform:translateX(-50%); font:bold 10px/1 Exo2, 'Exo 2', sans-serif;
  color:#fff; background:#a01818; padding:1px 4px; letter-spacing:1px; font-style:normal; }
#tc .g, #tc .v { font-size:36px; line-height:1; }
#tc .g { position:absolute; left:8px; top:4px; opacity:.12; }
#tc .m { font-family:DSEG14; } #tc .n { font-family:DSEG7; }
#tc .lab { flex:1; align-self:center; font:800 13px 'Orbitron'; color:#fff; text-align:center; padding:6px 4px;
  background:#1a1a1a; border:2px solid #777; border-radius:3px; letter-spacing:2px; }
#tc .r0 .v,#tc .r0 .g { color:#ff3a1c; text-shadow:0 0 8px #ff3a1c, 0 0 22px #ff3a1c88; }
#tc .r1 .v,#tc .r1 .g { color:#3dff5a; text-shadow:0 0 8px #3dff5a, 0 0 22px #3dff5a88; }
#tc .r2 .v,#tc .r2 .g { color:#ffb400; text-shadow:0 0 8px #ffb400, 0 0 22px #ffb40088; }
#tc .lamp { width:12px; height:12px; border-radius:50%; background:#331; margin:0 0 10px; }
#mph { position:absolute; left:1040px; top:420px; font-family:DSEG7; font-size:64px; color:#ff7a1c;
  text-shadow:0 0 10px #ff7a1c, 0 0 30px #ff4a00; background:#0a0a0a; padding:10px 14px; border-radius:8px; border:3px solid #333; }
#mph small { font:800 14px Orbitron; display:block; text-align:right; color:#ffb070; }
#wflux { position:absolute; left:40px; top:380px; width:200px; }
#flash { position:absolute; inset:0; background:#fff; }`;
    document.head.appendChild(st);
    const cells = (r) => `<div class="row r${r}">
      <div class="cell"><i>MONTH</i><span class="g m">~~~</span><span class="v m">---</span></div>
      <div class="cell"><i>DAY</i><span class="g n">88</span><span class="v n">--</span></div>
      <div class="cell"><i>YEAR</i><span class="g n">8888</span><span class="v n">----</span></div>
      <div><div class="lamp"></div><div class="lamp"></div></div>
      <div class="cell"><i>HOUR</i><span class="g n">88</span><span class="v n">--</span></div>
      <div class="cell"><i>MIN</i><span class="g n">88</span><span class="v n">--</span></div>
      <div class="lab">${['DESTINATION TIME', 'PRESENT TIME', 'LAST TIME DEPARTED'][r]}</div></div>`;
    const w = document.createElement('div'); w.id = 'warp';
    w.innerHTML = `<div id="wblack"></div><canvas id="streaks" width="1280" height="720"></canvas>
      <img id="wflux" src="img/flux.png"><div id="tc">${cells(0)}${cells(1)}${cells(2)}</div>
      <div id="mph"><span>88</span><small>MPH</small></div>
      <canvas id="fire" width="1280" height="720"></canvas><div id="flash"></div>`;
    stage.appendChild(w);
    this.el = w; this.sg = w.querySelector('#streaks').getContext('2d'); this.fg = w.querySelector('#fire').getContext('2d');
    this.B = [INTRO_B, ...TL.scenes.slice(1).map(s => s.start)];
    this.B.forEach((b, k) => { SFX.push({ t: +(b - (k ? 1.7 : 2.2)).toFixed(3), name: 'warp' }); SFX.push({ t: +b.toFixed(3), name: 'boom' }); });
  },
  setRow(r, mon, day, yr, hh, mm) {
    const v = this.el.querySelectorAll(`.r${r} .v`); [mon, day, yr, hh, mm].forEach((x, i) => { if (v[i].textContent !== x) v[i].textContent = x; });
  },
  upd(t) {
    const W_ = this.el, q = (s) => W_.querySelector(s);
    let k = -1, u = 0;
    this.B.forEach((b, i) => { if (t >= b - (i ? 1.75 : 2.4) && t < b + .9) { k = i; u = t - b; } });
    const intro = k === 0, pre = intro ? -2.4 : -1.7;
    W_.style.display = k < 0 ? 'none' : 'block';
    q('#wblack').style.opacity = intro && u < 0 ? 1 : 0;
    for (const id of ORDER) ROOTS[id].style.translate = '';
    if (k < 0) return;
    // panel in/out
    const pin = E.out(clamp((u - pre) / .35)), show = u < -.02;
    const tc = q('#tc'), mph = q('#mph'), fx = q('#wflux');
    [tc, mph, fx].forEach(e => { e.style.display = show ? 'block' : 'none'; e.style.translate = `0 ${(1 - pin) * 360}px`; });
    const r = rng(Math.floor(t * 30));
    const settle = intro ? -1.4 : -1.05;
    const dest = u < settle ? String(1000 + Math.floor(r() * 9000)) : YEARS[k];
    this.setRow(0, u < settle ? ['JAN', 'MAR', 'JUL', 'NOV'][Math.floor(r() * 4)] : 'DEC', '04', dest, '10', '28');
    this.setRow(1, 'DEC', '04', intro ? '2026' : YEARS[k - 1], '09', '41');
    this.setRow(2, 'OCT', '26', k >= 2 ? YEARS[k - 2] : '1985', '01', '21');
    const sp = Math.round(lerp(intro ? 0 : 42, 88, E.inout(clamp((u - (intro ? -1.6 : -1.3)) / .9))));
    mph.firstChild.textContent = String(sp).padStart(2, ' ');
    const kk = clamp((u - (intro ? -1.3 : -1.2)) / 1.0);
    fx.style.filter = `brightness(${1 + kk * 1.5 + (r() < kk * .5 ? 1 : 0)}) drop-shadow(0 0 ${10 + kk * 30}px #5ff)`;
    // shake the outgoing scene
    const sc = TL.scenes[k ? k - 1 : 0];
    if (u < 0 && !intro) ROOTS[sc.id].style.translate = `${(r() - .5) * kk * 14}px ${(r() - .5) * kk * 10}px`;
    // streaks
    const g = this.sg; g.clearRect(0, 0, W, H);
    if (u < .1 && kk > 0) {
      const rr = rng(42); g.lineCap = 'round';
      for (let i = 0; i < 160; i++) {
        const a = rr() * Math.PI * 2, sp2 = .6 + rr(), off = rr();
        const f = (t * 1.6 * sp2 + off) % 1, rad = 40 + f * f * 900, len = 10 + 300 * kk * f;
        g.strokeStyle = `rgba(${i % 3 ? '200,240,255' : '255,255,255'},${kk * .85 * f})`; g.lineWidth = 1 + 3 * f * kk;
        g.beginPath(); g.moveTo(640 + Math.cos(a) * rad, 360 + Math.sin(a) * rad);
        g.lineTo(640 + Math.cos(a) * (rad + len), 360 + Math.sin(a) * (rad + len)); g.stroke();
      }
    }
    // flash
    q('#flash').style.opacity = u < -.25 ? 0 : u < 0 ? E.inout((u + .25) / .25) : 1 - E.out(clamp(u / .55));
    // fire trails
    const fg = this.fg; fg.clearRect(0, 0, W, H);
    if (u >= 0 && u < .9) {
      const o = 1 - u / .9; fg.globalCompositeOperation = 'lighter';
      const fr = rng(Math.floor(t * 30) + 7);
      for (const [x0, x1] of [[470, 610], [810, 670]]) {
        for (let j = 0; j < 60; j++) {
          const p = j / 60, x = lerp(x0, x1, p), y = lerp(730, 400, p), s = (1 - p) * 26 + 3;
          const gr = fg.createRadialGradient(x, y, 0, x, y, s * (1 + fr() * .6));
          gr.addColorStop(0, `rgba(255,240,180,${o})`); gr.addColorStop(.4, `rgba(255,120,20,${o * .8})`); gr.addColorStop(1, 'rgba(255,40,0,0)');
          fg.fillStyle = gr; fg.beginPath(); fg.arc(x + (fr() - .5) * 6, y - fr() * s * .8, s * 1.6, 0, 7); fg.fill();
        }
      }
      fg.globalCompositeOperation = 'source-over';
    }
  },
};
