// 1996 · 32-BIT — PS1 menus: skills as portable cartridges, check/converge, opinions, levels.
SCENES.s2 = {
  css: `
#s2 { background:radial-gradient(ellipse at 50% 30%, #3a1d7a 0%, #160a3c 55%, #05020f 100%); color:#fff; font-family:'Exo 2'; }
#s2 .floor { position:absolute; left:-600px; top:430px; width:2480px; height:600px; perspective:420px; perspective-origin:50% 0; }
#s2 .plane { position:absolute; inset:0; transform:rotateX(62deg); transform-origin:50% 0;
  background-image:linear-gradient(#ff3cf0 2px, transparent 2px), linear-gradient(90deg, #22e0ff 2px, transparent 2px); background-size:80px 80px;
  opacity:.55; -webkit-mask-image:linear-gradient(transparent, #000 40%); }
#s2 .star { position:absolute; width:3px; height:3px; background:#fff; }
#s2 .ff { position:absolute; background:linear-gradient(180deg,#2c4ac8 0%,#0a1466 100%); border:3px solid #e8e8f0; border-radius:10px;
  box-shadow: inset 0 0 0 2px #5068b8, 0 6px 0 #000a, 0 0 24px #0008; padding:14px 18px; text-shadow:2px 2px 0 #000; }
#s2 .ff h3 { margin:0 0 10px; font:400 22px 'Russo One'; color:#ffe14a; letter-spacing:1px; }
#s2 .agent { font:400 26px 'Russo One'; padding:10px 22px; }
#s2 .chunky { font:400 56px 'Russo One'; color:#ffd21f; letter-spacing:2px; -webkit-text-stroke:2px #3a1000;
  text-shadow:1px 1px 0 #f09000,2px 2px 0 #e08000,3px 3px 0 #c86a00,4px 4px 0 #b05800,5px 5px 0 #904400,6px 6px 0 #703000,7px 7px 0 #502000,10px 12px 12px #000c; }
#s2 .badge { font:400 22px 'Russo One'; color:#7fffd4; text-shadow:2px 2px 0 #000; }
#s2 .cube { position:absolute; left:540px; top:210px; width:200px; height:200px; perspective:700px; }
#s2 .cubei { position:absolute; inset:0; transform-style:preserve-3d; }
#s2 .face { position:absolute; width:200px; height:200px; box-sizing:border-box; border:4px solid #111;
  background:linear-gradient(135deg,#f4f4f8 0%,#b8c0e0 60%,#7880b0 100%); color:#141a40; text-align:center; font:400 30px 'Russo One'; }
#s2 .face b { display:block; font-size:64px; line-height:1; margin-top:32px; }
#s2 .row { font-size:24px; line-height:40px; font-weight:700; }
#s2 .dot { display:inline-block; width:18px; height:18px; border-radius:50%; margin-right:14px; vertical-align:-1px; box-shadow:inset -3px -3px 0 #0006, 0 0 10px currentColor; background:currentColor; }
#s2 .menu div { font:400 26px 'Russo One'; line-height:52px; padding-left:44px; }
#s2 .hand { position:absolute; left:20px; font-size:28px; color:#fff; }
#s2 code { font:700 22px 'JetBrains Mono'; }
#s2 .stamp { position:absolute; font:400 40px 'Russo One'; padding:6px 18px; border:6px solid; border-radius:8px; rotate:-8deg; background:#0008; }
#s2 .blk { position:absolute; width:240px; }
#s2 .blk .top { height:46px; transform:skewX(-40deg); transform-origin:0 100%; margin-left:0; }
#s2 .blk .front { position:relative; display:flex; align-items:center; justify-content:center; font:400 24px 'Russo One'; text-shadow:2px 2px 0 #000; }
#s2 .blk .side { position:absolute; right:-38px; top:0; width:38px; bottom:0; transform:skewY(-50deg); transform-origin:0 0; }
#s2 .capbox { left:40px; top:612px; width:1200px; height:84px; box-sizing:border-box; }
#s2 .cap { position:static; font:700 22px/30px 'Exo 2'; }
#s2 .dim { background:rgba(4,2,16,.86); }
`,
  html: `
<div class="stars"></div>
<div class="floor"><div class="plane"></div></div>
<div class="badge">1996 · 32-BIT</div>

<div class="full" data-at="s2" data-out="2b -0.15" data-fx="none">
  <svg class="full" width="1280" height="720">
    ${[[220, 182], [1080, 182], [210, 412], [1130, 412], [640, 118]].map(([x, y], i) =>
      `<path d="M640 310 L${x} ${y}" stroke="#22e0ff" stroke-width="3" stroke-dasharray="4 6" fill="none" data-at="2a@whatever +${(i * .22).toFixed(2)}" data-fx="draw" data-d="0.3"/>`).join('')}
  </svg>
  <div class="cube" data-at="2a -0.4" data-fx="spin" data-d="0.8" data-sfx="whoosh"><div class="cubei">
    ${['', 'rotateY(90deg)', 'rotateY(180deg)', 'rotateY(-90deg)', 'rotateX(90deg)', 'rotateX(-90deg)'].map(r =>
      `<div class="face" style="transform:${r} translateZ(100px)"><b>M↓</b>SKILL.md</div>`).join('')}
  </div></div>
  ${[['pi', 140, 150], ['Claude Code', 960, 150], ['Copilot', 100, 380], ['Cursor', 1040, 380], ['Gemini CLI', 545, 86]].map(([n, x, y], i) =>
    `<div class="ff agent" style="left:${x}px;top:${y}px" data-at="2a@whatever +${(i * .22).toFixed(2)}" data-fx="pop" data-d="0.35" data-sfx="menu">${n}</div>`).join('')}
  <div class="abs c" style="left:0;width:1280px;top:452px"><code style="font-size:24px;color:#ffe14a;text-shadow:2px 2px 0 #000" data-at="2a@Markdown" data-fx="up">.agents/skills/ensure-*/SKILL.md</code></div>
  <div class="abs c chunky" style="left:0;width:1280px;top:500px;font-size:36px" data-at="2a@spec -0.2" data-fx="zoom">OPEN SPEC · agentskills.io</div>
</div>

<div class="full" data-at="2b -0.15" data-out="2d -0.15" data-fx="none">
  <div class="ff menu" style="left:60px;top:100px;width:330px;height:270px" data-at="2b -0.15" data-fx="left">
    <h3>ensure-renovate</h3><div>CHECK</div><div>CONVERGE</div><div>RUN AGAIN</div><span class="hand">▶</span>
  </div>
  <div class="ff" style="left:430px;top:100px;width:790px;height:188px" data-at="2b@checks" data-fx="right">
    <h3>CHECK · read-only</h3>
    <div class="row" data-at="2b@read +0.1" data-fx="fade"><span class="dot" style="color:#30e070"></span>renovate.json found</div>
    <div class="row" data-at="2b@read +0.35" data-fx="fade"><span class="dot" style="color:#ffd21f"></span>updates merged with no 7-day soak</div>
    <div class="row" data-at="2b@read +0.6" data-fx="fade"><span class="dot" style="color:#ff4040"></span>automerge not gated on CI</div>
  </div>
  <div class="ff" style="left:430px;top:318px;width:790px;height:120px" data-at="2b@yes +0.35" data-fx="wipe" data-d="0.6">
    <h3>CONVERGE · minimal diff</h3>
    <code style="color:#7fff9a">+ "minimumReleaseAge": "7 days",</code><br><code style="color:#7fff9a">+ "automergeType": "pr"  // gated on checks</code>
  </div>
  <div class="ff c" style="left:470px;top:200px;width:340px" data-at="2b@only" data-out="2b@yes +0.5" data-fx="pop" data-sfx="menu">
    <h3>Apply 2 fixes?</h3><div style="font:400 30px 'Russo One'"><span class="yes">▶ YES</span> &nbsp; &nbsp; NO</div>
  </div>
  <div class="full dim" data-at="2c@Nothing -0.1" data-fx="fade" data-d="0.2"></div>
  <div class="abs c" style="left:0;width:1280px;top:150px" data-at="2c@Nothing -0.1" data-fx="spin" data-d="0.7" data-sfx="fanfare">
    <div class="ff" style="position:relative;display:inline-block;font:400 26px 'Russo One';padding:8px 26px;margin-bottom:36px">RUN #2</div>
    <div class="chunky" style="font-size:96px">0 CHANGES</div>
    <div class="chunky" style="font-size:40px;color:#7fffd4;margin-top:18px">IDEMPOTENT!</div>
  </div>
</div>

<div class="full" data-at="2d -0.15" data-out="2e -0.15" data-fx="none">
  <div class="abs c chunky" style="left:0;width:1280px;top:84px;font-size:50px" data-at="2d -0.1" data-fx="zoom">OPINIONS, NOT IMPOSITIONS</div>
  <div class="ff" style="left:90px;top:200px;width:480px;height:300px" data-at="2d@CircleCI -0.4" data-fx="left" data-sfx="menu">
    <h3>ALREADY WORKS?</h3><code>.circleci/config.yml</code><br><br><div class="row"><span class="dot" style="color:#30e070"></span>pipeline passing</div>
    <div class="stamp" style="left:120px;top:190px;color:#30e070" data-at="2d@alone" data-fx="stamp" data-d="0.25" data-sfx="stamp">LEFT ALONE</div>
  </div>
  <div class="ff" style="left:670px;top:200px;width:480px;height:300px" data-at="2d@Starting -0.2" data-fx="right" data-sfx="menu">
    <h3>STARTING FROM ZERO?</h3><div class="row" style="color:#99a">(nothing here)</div>
    <div data-at="2d@sensible" data-fx="wipe" data-d="0.5"><code style="color:#7fff9a">+ .github/workflows/ci.yml</code><br><code style="color:#aab">  # custom: &lt;reason&gt;</code></div>
    <div class="stamp" style="left:70px;top:190px;color:#ffd21f" data-at="2d@default" data-fx="stamp" data-d="0.25" data-sfx="stamp">DEFAULT OFFERED</div>
  </div>
</div>

<div class="full" data-at="2e -0.15" data-fx="none">
  <div class="abs c chunky" style="left:0;width:1280px;top:70px;font-size:50px" data-at="2e -0.15" data-fx="zoom">LEVEL SELECT</div>
  ${[['ESSENTIAL', 180, 440, '#30e070', 'essential'], ['RECOMMENDED', 510, 340, '#22e0ff', 'recommended'], ['ADVANCED', 840, 240, '#ff3cf0', 'advanced']].map(([n, x, y, c, w]) => `
  <div class="blk" style="left:${x}px;top:${y}px" data-col="${c}" data-cue="2e@${w}">
    <div class="top"></div><div class="front" style="height:${580 - y}px">${n}<div class="side"></div></div></div>`).join('')}
  <img class="abs cow" src="img/cow32.png" style="width:150px;left:0;top:0">
</div>

<div class="ff capbox abs"><div class="cap"></div></div>`,

  init(root) {
    const r = rng(9), st = root.querySelector('.stars');
    for (let i = 0; i < 70; i++) st.insertAdjacentHTML('beforeend', `<div class="star" style="left:${Math.floor(r() * 1280)}px;top:${Math.floor(r() * 420)}px;opacity:${.3 + r() * .7}"></div>`);
    this.menu = [['2b', 0], ['2b@smallest', 1], ['2c -0.2', 2]].map(([c, i]) => [T(c), i]);
    this.menu.forEach(([t]) => SFX.push({ t, name: 'menu' }));
    SFX.push({ t: T('2b@yes'), name: 'ok' });
    this.blks = [...root.querySelectorAll('.blk')].map(b => ({ b, t: T(b.dataset.cue) }));
    this.blks.forEach(x => SFX.push({ t: x.t - .1, name: 'jump' }));
  },

  upd(t, lt, root) {
    root.querySelector('.plane').style.backgroundPosition = `0 ${(lt * 60) % 80}px`;
    // PS1 wobble: no sub-pixel precision
    const q = (v, s) => Math.round(v / s) * s;
    root.querySelector('.cubei').style.transform = `rotateX(${q(-18 + Math.sin(lt * .9) * 10, 2)}deg) rotateY(${q(lt * 50, 2)}deg) translate(${q(Math.sin(lt * 7), 1)}px,0)`;
    let mi = 0; for (const [tt, i] of this.menu) if (t >= tt) mi = i;
    root.querySelector('.hand').style.top = (52 + mi * 52 + 8) + 'px';
    root.querySelector('.yes').style.visibility = t > T('2b@yes') && Math.floor(t * 12) % 2 ? 'hidden' : 'visible';
    // levels light up; cow hops step to step
    this.blks.forEach(({ b, t: tt }) => {
      const on = t >= tt, c = b.dataset.col;
      b.querySelector('.front').style.background = on ? `linear-gradient(${c}, #102040)` : 'linear-gradient(#5a6080,#20243a)';
      b.querySelector('.top').style.background = on ? c : '#8088a8';
      b.querySelector('.side').style.background = on ? '#0a1030' : '#15182a';
      b.style.filter = on ? `drop-shadow(0 0 18px ${c})` : '';
    });
    const P = [[60, 580], ...this.blks.map(({ b }) => [parseInt(b.style.left) + 120, parseInt(b.style.top)])];
    let k = 0, h = 0; this.blks.forEach(({ t: tt }, i) => { if (t >= tt - .1) { k = i + 1; h = clamp((t - tt + .1) / .45); } });
    const a = P[Math.max(0, k - 1)], b2 = P[k], p = k ? E.inout(h) : 1;
    const x = lerp(a[0], b2[0], p), y = lerp(a[1], b2[1], p) - Math.sin(Math.PI * p) * 120;
    const cow = root.querySelector('.cow'); cow.style.left = Math.round(x - 75) + 'px'; cow.style.top = Math.round(y - 124) + 'px';
  },
};
