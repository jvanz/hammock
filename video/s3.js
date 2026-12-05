// 2001 · 128-BIT — chrome & cyan HUD: what Hammock covers, the alert, Sherpa's pipeline.
SCENES.s3 = {
  css: `
#s3 { background:linear-gradient(#000510,#00203f 55%,#000510); color:#e8f6ff; font-family:'Exo 2'; }
#s3 .hex { position:absolute; inset:-60px; opacity:.5; background-size:56px 97px;
  background-image:url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='56' height='97'%3E%3Cpath d='M28 0L56 16V48L28 64L0 48V16Z M28 64V97' fill='none' stroke='%2333bbff' stroke-opacity='.22' stroke-width='1.5'/%3E%3C/svg%3E"); }
#s3 .beam { position:absolute; top:-300px; width:260px; height:1400px; background:linear-gradient(90deg,transparent,rgba(90,210,255,.16),transparent); filter:blur(18px); }
#s3 .flare { position:absolute; border-radius:50%; }
#s3 .brk { position:absolute; width:40px; height:40px; border:3px solid #5cf; opacity:.7; }
#s3 .hdr { position:absolute; left:0; width:1280px; top:24px; text-align:center; font:500 15px Orbitron; letter-spacing:6px; color:#7df; }
#s3 .badge { font:800 20px Orbitron; letter-spacing:2px; background:linear-gradient(#fff,#9ab 50%,#567 51%,#cde); -webkit-background-clip:text; color:transparent; }
#s3 .pan { position:absolute; background:linear-gradient(180deg,rgba(30,70,110,.72),rgba(4,16,32,.88)); border:1px solid rgba(120,220,255,.65);
  box-shadow:0 0 24px rgba(60,200,255,.25), inset 0 1px 0 rgba(255,255,255,.35); border-radius:4px; }
#s3 .tag { position:absolute; left:0; top:0; bottom:0; width:230px; display:flex; align-items:center; justify-content:center; flex-direction:column;
  background:linear-gradient(#eef4fa,#9aabbf 48%,#5d6f86 52%,#c3d0de); color:#0a1a2c; font:800 20px Orbitron; letter-spacing:1px; }
#s3 .tag i { font:500 12px Orbitron; font-style:normal; letter-spacing:3px; margin-top:6px; }
#s3 .chips { position:absolute; left:252px; right:14px; top:0; bottom:0; display:flex; flex-wrap:wrap; align-content:center; gap:10px; }
#s3 .chip { padding:7px 14px; border:1px solid rgba(120,220,255,.7); background:rgba(0,40,70,.85); font:700 19px 'Exo 2'; border-radius:3px;
  box-shadow: inset 0 0 10px rgba(60,200,255,.2); }
#s3 .chip b { margin-right:8px; }
#s3 .node { position:absolute; top:250px; width:200px; height:170px; margin-left:-100px; }
#s3 .node h4 { margin:0; padding:9px 0; text-align:center; font:800 17px Orbitron; background:linear-gradient(#eef4fa,#9aabbf 48%,#5d6f86 52%,#c3d0de); color:#0a1a2c; }
#s3 .node p { margin:12px 14px; font:600 17px/23px 'Exo 2'; text-align:center; color:#cfefff; }
#s3 .node .num { position:absolute; top:-46px; left:50%; transform:translateX(-50%); width:36px; height:36px; border-radius:50%; background:#001428; border:2px solid #5cf;
  font:800 17px/36px Orbitron; text-align:center; color:#7df; box-shadow:0 0 12px #3bf; z-index:2; }
#s3 .shield { position:absolute; top:452px; padding:8px 18px; font:800 16px Orbitron; letter-spacing:2px; color:#7fffb0; border:2px solid #7fffb0;
  background:rgba(0,40,20,.7); border-radius:20px; box-shadow:0 0 14px rgba(120,255,170,.4); }
#s3 .bang { position:absolute; left:0; width:1280px; top:110px; text-align:center; font:800 220px/1 Orbitron; color:#ff2a2a;
  -webkit-text-stroke:6px #fff; text-shadow:0 0 40px #f00, 0 0 80px #f00; }
#s3 .haz { position:absolute; left:0; width:1280px; height:34px; background:repeating-linear-gradient(-45deg,#ffcc00 0 26px,#111 26px 52px); }
#s3 .alertban { position:absolute; left:140px; width:1000px; top:380px; text-align:center; padding:16px 0; background:linear-gradient(90deg,transparent,rgba(160,0,0,.85) 15%,rgba(160,0,0,.85) 85%,transparent);
  font:800 34px Orbitron; letter-spacing:3px; color:#fff; text-shadow:0 0 14px #f44; }
#s3 .cap { left:80px; width:1120px; top:640px; text-align:center; font:700 25px/32px 'Exo 2'; color:#fff;
  text-shadow:2px 0 #000,-2px 0 #000,0 2px #000,0 -2px #000,0 0 10px #000; }
#s3 .lock { position:absolute; left:150px; top:470px; width:330px; height:100px; }
#s3 .merge { position:absolute; left:700px; top:478px; padding:18px 30px; font:800 22px Orbitron; color:#fff; border-radius:6px;
  background:linear-gradient(#3ad86a,#1a8a3a); box-shadow:0 0 0 2px #0f5, 0 0 24px rgba(40,255,120,.5); }
#s3 .cursor { position:absolute; width:0; height:0; border-left:14px solid transparent; border-right:14px solid transparent; border-bottom:34px solid #fff;
  transform:rotate(-30deg); filter:drop-shadow(0 2px 3px #000); }
#s3 .fornow { position:absolute; left:1000px; top:560px; font:800 26px Orbitron; color:#ff3b3b; letter-spacing:3px; text-shadow:0 0 12px #f00; }
`,
  html: `
<div class="hex"></div>
<div class="beam" style="left:150px;rotate:20deg"></div><div class="beam" style="left:700px;rotate:-15deg"></div><div class="beam" style="left:1050px;rotate:25deg"></div>
<div class="flares"></div>
<div class="brk" style="left:16px;top:60px;border-right:0;border-bottom:0"></div><div class="brk" style="right:16px;top:60px;border-left:0;border-bottom:0"></div>
<div class="brk" style="left:16px;bottom:16px;border-right:0;border-top:0"></div><div class="brk" style="right:16px;bottom:16px;border-left:0;border-top:0"></div>
<div class="badge">2001 · 128-BIT</div>
<div class="hdr">HAMMOCK OS 2.0 · <span class="mode">SYSTEM STATUS</span></div>

<div class="full" data-at="s3" data-out="3b -0.1" data-fx="none" data-od="0.15">
  ${[['ESSENTIAL', '#30e070', 120, '3a +0.1', ['README', 'SPDX LICENSE', 'AGENTS.md', 'CONTRIBUTING.md', 'issue & PR templates']],
     ['RECOMMENDED', '#22e0ff', 280, '3a@scanned -0.3', ['zizmor workflow scans', 'hermetic testsuites', 'golangci-lint', 'Conventional Commits', 'git-cliff notes', 'Renovate · 7-day soak', 'gated automerge', 'unattended releases']],
     ['ADVANCED', '#ff5cf0', 440, '3a@unattended -0.1', ['golden lint config', 'renovate-autofix']]].map(([n, c, y, cue, chips]) => `
  <div class="pan" style="left:100px;top:${y}px;width:1080px;height:140px" data-at="${cue}" data-fx="left" data-d="0.35" data-sfx="node">
    <div class="tag" style="box-shadow:inset -6px 0 0 ${c}">${n}<i>LEVEL</i></div>
    <div class="chips">${chips.map((ch, i) => `<div class="chip" data-at="${cue} +${(.25 + i * .12).toFixed(2)}" data-fx="pop" data-d="0.25"><b style="color:${c}">✓</b>${ch}</div>`).join('')}</div>
  </div>`).join('')}
</div>

<div class="full" data-at="3b -0.1" data-out="3c -0.1" data-fx="none" data-od="0.15">
  <div class="full redwash" style="background:radial-gradient(ellipse at center, rgba(255,0,0,.45), rgba(80,0,0,.8))"></div>
  <div class="haz" style="top:70px"></div><div class="haz" style="top:580px"></div>
  <div class="bang" data-at="3b -0.1" data-fx="stamp" data-d="0.2" data-sfx="alert">!</div>
  <div class="alertban" data-at="3b +0.25" data-fx="wipe" data-d="0.3">RENOVATE PR #42 · CI FAILED</div>
  <div class="abs c" style="left:0;width:1280px;top:470px;font:600 22px 'JetBrains Mono';color:#ffd0d0" data-at="3b +0.5" data-fx="fade">golang.org/x/net v0.38.0 → v0.40.0 &nbsp; ✗ go test ./...</div>
</div>

<div class="full" data-at="3c -0.1" data-fx="none">
  <svg class="full" width="1280" height="720" style="overflow:visible">
    <defs><linearGradient id="wire" gradientUnits="userSpaceOnUse" x1="140" y1="0" x2="1140" y2="0"><stop offset="0" stop-color="#ff4040"/><stop offset=".2" stop-color="#3bf"/><stop offset=".8" stop-color="#3bf"/><stop offset="1" stop-color="#3f8"/></linearGradient></defs>
    <path d="M140 335 H1140" stroke="url(#wire)" stroke-width="4" fill="none" data-at="3c" data-fx="draw" data-d="1.2" style="filter:drop-shadow(0 0 6px #3bf)"/>
    <path d="M300 222 V206 H980 V222" stroke="#7df" stroke-width="2" fill="none" data-at="3c@Sherpa" data-fx="draw" data-d="0.5"/>
  </svg>
  <div class="abs c" style="left:300px;width:680px;top:168px;font:800 26px Orbitron;letter-spacing:10px;color:#7df;text-shadow:0 0 14px #3bf" data-at="3c@Sherpa" data-fx="zoom" data-sfx="node">SHERPA</div>
  <div class="packet abs" style="z-index:5;width:22px;height:22px;border-radius:50%;background:#fff;box-shadow:0 0 12px #fff,0 0 30px #3bf,0 0 60px #3bf"></div>
  ${[[140, '', 'RENOVATE PR', '✗ CI failed after a bump', '3c -0.05', '#ff5050'],
     [395, '1', 'collect-logs', 'failure logs only, no secrets', '3c@collects', '#3bf'],
     [640, '2', 'run', 'pi agent in a nono sandbox, read-only repo, proxied network', '3c@runs', '#3bf'],
     [885, '3', 'open-pr', 'isolated App token, runs zero repo code', '3c@opens', '#3bf'],
     [1140, '', 'DRAFT PR', 'on the Renovate branch, for a human', '3c@Renovate -0.2', '#3f8']].map(([x, n, h, p, cue, c]) => `
  <div class="node pan" style="left:${x}px;border-color:${c};box-shadow:0 0 26px ${c}66" data-at="${cue}" data-fx="pop" data-d="0.35" data-sfx="node">
    ${n ? `<div class="num">${n}</div>` : ''}<h4>${h}</h4><p>${p}</p></div>`).join('')}
  <div data-at="3c" data-out="3d -0.1" data-fx="none">
    <div class="shield" style="left:440px" data-at="3c@write -0.1" data-fx="pop">⛨ NO WRITE TOKEN</div>
    <div class="shield" style="left:690px" data-at="3c@API -0.1" data-fx="pop">⛨ NO API KEYS</div>
  </div>
  <div data-at="3d -0.1" data-fx="none">
    <svg class="lock" viewBox="0 0 330 100" data-at="3d -0.1" data-fx="up">
      <rect x="2" y="20" width="326" height="66" rx="8" fill="rgba(0,30,60,.85)" stroke="#7df" stroke-width="2"/>
      <path d="M30 70 V48 A14 14 0 0 1 58 48 V70" stroke="#7df" stroke-width="5" fill="none"/><rect x="22" y="56" width="44" height="30" rx="4" fill="#7df"/>
      <text x="90" y="66" font-family="JetBrains Mono" font-weight="700" font-size="30" fill="#fff">branch: main</text>
    </svg>
    <div class="abs" style="left:500px;top:482px;padding:6px 16px;border:5px solid #ff3b3b;color:#ff3b3b;font:800 36px Orbitron;rotate:-10deg;background:#200a" data-at="3d@Never" data-fx="stamp" data-d="0.22" data-sfx="stamp">NEVER</div>
    <div class="merge" data-at="3d@human -0.3" data-fx="up">MERGE PULL REQUEST</div>
    <div class="cursor" data-at="3d@human -0.2" data-fx="none"></div>
    <div class="fornow" data-at="3d@For" data-fx="none" data-cps="14" data-sfx="glitch">FOR NOW.</div>
  </div>
</div>

<div class="cap"></div>`,

  init(root) {
    const f = root.querySelector('.flares');
    [[0, 120, 'rgba(255,255,255,.9)', 40], [1, 60, 'rgba(80,200,255,.25)', 0], [2, 26, 'rgba(255,180,80,.3)', 0], [3, 90, 'rgba(120,255,200,.12)', 0], [4, 14, 'rgba(255,255,255,.4)', 0]]
      .forEach(([i, s, c, gl]) => f.insertAdjacentHTML('beforeend', `<div class="flare" data-i="${i}" style="width:${s}px;height:${s}px;margin:-${s / 2}px 0 0 -${s / 2}px;background:radial-gradient(${c}, transparent 70%)"></div>`));
    this.stops = [['3c -0.05', 140], ['3c@collects', 395], ['3c@runs', 640], ['3c@opens', 885], ['3c@Renovate -0.2', 1140]].map(([c, x]) => [T(c), x]);
    this.click = T('3d@clicks');
    SFX.push({ t: this.click, name: 'click' });
  },

  upd(t, lt, root) {
    root.querySelector('.hex').style.translate = `${-(lt * 6) % 56}px ${-(lt * 10) % 97}px`;
    root.querySelectorAll('.beam').forEach((b, i) => b.style.translate = `${Math.sin(lt * .4 + i * 2) * 80}px 0`);
    const fx = 1040 + Math.sin(lt * .3) * 60, fy = 110 + Math.cos(lt * .25) * 20;
    root.querySelectorAll('.flare').forEach(d => { const i = +d.dataset.i, k = i * .45;
      d.style.left = lerp(fx, 640, k) + 'px'; d.style.top = lerp(fy, 360, k) + 'px'; });
    const alert = t >= T('3b -0.1') && t < T('3c -0.1');
    root.querySelector('.mode').textContent = alert ? '⚠ ALERT' : t >= T('3c') ? 'SHERPA · CI-FIX' : 'SYSTEM STATUS';
    root.querySelector('.redwash').style.opacity = .55 + .45 * Math.abs(Math.sin(lt * 5));
    // packet travels to the latest lit node
    let x0 = 140, x1 = 140, p = 1;
    this.stops.forEach(([tt, x], i) => { if (t >= tt) { x0 = this.stops[Math.max(0, i - 1)][1]; x1 = x; p = E.inout(clamp((t - tt) / .6)); } });
    const pk = root.querySelector('.packet'); pk.style.left = (lerp(x0, x1, p) - 11) + 'px'; pk.style.top = '324px';
    pk.style.display = t >= this.stops[0][0] ? 'block' : 'none';
    // cursor moves to the merge button and clicks
    const c = root.querySelector('.cursor'), m = E.inout(clamp((t - (this.click - .9)) / .8));
    c.style.left = lerp(1180, 860, m) + 'px'; c.style.top = lerp(700, 500, m) + 'px';
    const pressed = t >= this.click && t < this.click + .25;
    root.querySelector('.merge').style.filter = pressed ? 'brightness(1.6)' : '';
    root.querySelector('.merge').style.transform = pressed ? 'scale(.94)' : '';
    const fn = root.querySelector('.fornow'), g = rng(Math.floor(t * 30));
    fn.style.transform = t > T('3d@For') && g() < .3 ? `translate(${(g() - .5) * 12}px,${(g() - .5) * 4}px)` : '';
    fn.style.textShadow = g() < .3 ? '3px 0 #0ff, -3px 0 #f0f' : '0 0 12px #f00';
  },
};
