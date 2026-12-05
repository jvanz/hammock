// 2026 · NEXT-GEN — cinematic: flux capacitor, the CTA terminal, the hero card.
SCENES.s5 = {
  css: `
#s5 { background:#000; color:#fff; font-family:'Inter'; }
#s5 canvas.fx { position:absolute; inset:0; }
#s5 .bar { position:absolute; left:0; width:1280px; background:#000; z-index:40; }
#s5 .badge { font:200 18px Inter; letter-spacing:8px; z-index:45; color:#cfe; }
#s5 .flux { position:absolute; left:450px; top:60px; width:380px; transform-origin:50% 50%; }
#s5 .l1 { position:absolute; left:0; width:1280px; top:452px; text-align:center; font:200 64px Inter; letter-spacing:.42em; text-indent:.42em; }
#s5 .l2 { position:absolute; left:0; width:1280px; top:548px; text-align:center; font:400 26px Inter; letter-spacing:.32em; text-indent:.32em; color:#cfe; }
#s5 .l2 b { font-weight:700; color:#fff; }
#s5 .term { position:absolute; left:200px; top:120px; width:880px; height:410px; border-radius:18px; overflow:hidden;
  background:rgba(14,18,28,.62); border:1px solid rgba(255,255,255,.16); box-shadow:0 40px 120px #000c, 0 0 80px rgba(60,200,255,.12), inset 0 1px 0 rgba(255,255,255,.15);
  backdrop-filter:blur(18px); }
#s5 .term .tb { height:40px; display:flex; align-items:center; gap:9px; padding:0 16px; background:rgba(255,255,255,.05); font:400 14px Inter; color:#9ab; }
#s5 .term .tb i { width:13px; height:13px; border-radius:50%; }
#s5 .term pre { margin:0; padding:22px 28px; font:400 24px/40px 'JetBrains Mono'; white-space:pre; }
#s5 .term .ln { min-height:40px; }
#s5 .hero { position:absolute; inset:0; }
#s5 .cow { position:absolute; left:710px; top:110px; width:550px; filter:contrast(1.08) drop-shadow(0 0 30px rgba(80,200,255,.25)); }
#s5 .h1 { position:absolute; left:78px; top:146px; font:700 108px/1 Inter; letter-spacing:-2px;
  background:linear-gradient(100deg,#8a96a8 0%,#fff 40%,#9fb 50%,#fff 60%,#8a96a8 100%); background-size:300% 100%; -webkit-background-clip:text; color:transparent; }
#s5 .kick { position:absolute; left:84px; top:112px; font:400 22px Inter; letter-spacing:.6em; color:#8cf; }
#s5 .tag { position:absolute; left:84px; top:280px; font:200 30px/42px Inter; color:#dde; }
#s5 .pills { position:absolute; left:84px; top:390px; display:flex; gap:12px; }
#s5 .pills span { padding:9px 18px; border-radius:30px; border:1px solid rgba(140,220,255,.5); background:rgba(40,120,180,.18); font:400 19px Inter; }
#s5 .url { position:absolute; left:84px; top:458px; font:700 32px 'JetBrains Mono'; color:#7df; text-shadow:0 0 18px rgba(60,200,255,.6); }
#s5 .hw { position:absolute; left:84px; top:508px; font:400 13px 'JetBrains Mono'; color:#8a9ab0; }
#s5 .who { position:absolute; left:84px; top:544px; font:400 20px Inter; color:#cdd; letter-spacing:.04em; }
#s5 .glint { position:absolute; width:160px; height:160px; margin:-80px 0 0 -80px; z-index:30;
  background:linear-gradient(90deg,transparent 0,#fff 50%,transparent 100%) center/100% 3px no-repeat, linear-gradient(0deg,transparent 0,#fff 50%,transparent 100%) center/3px 100% no-repeat,
  radial-gradient(circle,#fff 0,rgba(160,230,255,.6) 8%,transparent 30%); }
#s5 .cap { left:0; width:1280px; top:652px; text-align:center; z-index:45; font:400 21px/30px Inter; letter-spacing:.03em; color:#e8eef5; text-shadow:0 2px 8px #000; }
#s5 .black { position:absolute; inset:0; background:#000; z-index:80; }
`,
  html: `
<canvas class="fx" width="1280" height="720"></canvas>
<div class="badge">2026 · NEXT-GEN</div>
<img class="flux" src="img/flux.png">
<div data-at="5a -0.1" data-out="5b -0.3" data-fx="none" data-od="0.4">
  <div class="l1" data-at="5a -0.05" data-fx="zoom" data-d="0.7" data-sfx="braam">CHORES?</div>
  <div class="l2"><span data-at="5a@Where -0.1" data-fx="fade" data-d="0.5">WHERE WE'RE GOING, </span><b data-at="5a@don -0.25" data-fx="fade" data-d="0.5">WE DON'T NEED CHORES.</b></div>
</div>
<div class="term" data-at="5b -0.4" data-out="5c +0.7" data-fx="zoom" data-d="0.6" data-od="0.5" data-sfx="whoosh">
  <div class="tb"><i style="background:#ff5f57"></i><i style="background:#febc2e"></i><i style="background:#28c840"></i>&nbsp; ~/your-repo — zsh</div>
  <pre><div class="ln"><span style="color:#7c8">$ </span><span data-at="5b@N" data-fx="none" data-cps="24" data-sfx="typing">npx skills add moio/hammock</span></div><div class="ln" data-at="5b@and -0.3" data-fx="fade" data-d="0.2" style="color:#8a9"> ✓ Hammock skills added to .agents/skills</div><div class="ln"><span style="color:#7df" data-at="5b@ask -0.1" data-fx="fade" data-d="0.1">❯ </span><span style="color:#7df" data-at="5b@ask" data-fx="none" data-cps="26" data-sfx="typing">Is this project hammock ready?</span></div><div class="ln" data-at="5b@ready +0.35" data-fx="fade" data-d="0.2"><span style="color:#3e8">● essential    </span> ✓ 5/5 ready</div><div class="ln" data-at="5b@ready +0.6" data-fx="fade" data-d="0.2"><span style="color:#fc4">● recommended  </span> ◐ 5/7 · 2 fixes proposed</div><div class="ln" data-at="5b@ready +0.85" data-fx="fade" data-d="0.2"><span style="color:#89a">● advanced     </span> ○ when you are</div></pre>
</div>
<div class="hero" data-at="5c +0.6" data-fx="none">
  <img class="cow" src="img/cow_cut.png" data-at="5c +0.6" data-fx="zoom" data-d="1.4" data-sfx="braam">
  <div class="kick" data-at="5c +0.9" data-fx="fade" data-d="0.8">PROJECT</div>
  <div class="h1" data-at="5c +0.9" data-fx="up" data-d="0.9">HAMMOCK</div>
  <div class="tag" data-at="5c +1.3" data-fx="up" data-d="0.8">Leave the gruntwork to agents.<br>Maintainers chill.</div>
  <div class="pills"><span data-at="5c@Steal +0.2" data-fx="up">try one skill</span><span data-at="5c@wire" data-fx="up">wire up Sherpa</span><span data-at="5c@send" data-fx="up">contribute your own</span></div>
  <div class="url" data-at="5c@Happy -0.4" data-fx="fade" data-d="0.6">github.com/moio/hammock</div>
  <div class="hw" data-at="5c@Happy -0.2" data-fx="fade" data-d="0.6">hackweek.opensuse.org/projects/project-hammock-llm-powered-oss-maintenance</div>
  <div class="who" data-at="5c@Happy" data-fx="fade" data-d="0.6">Flavio Castelli · Silvio Moioli · Dario Leidi &nbsp;·&nbsp; SUSE Hack Week 26</div>
  <div class="glint" style="left:1169px;top:282px"></div>
</div>
<div class="bar top" style="top:0"></div><div class="bar bot" style="bottom:0"></div>
<div class="cap"></div>
<div class="black"></div>`,

  init(root, sc) {
    this.end = sc.end; this.tb = T('5b -0.4'); this.tg = T('5c@chilling');
    SFX.push({ t: this.tg, name: 'glint' });
    this.g = root.querySelector('.fx').getContext('2d');
  },

  upd(t, lt, root) {
    const g = this.g; g.clearRect(0, 0, W, H);
    // volumetric rays from above
    g.globalCompositeOperation = 'lighter';
    for (let i = 0; i < 9; i++) {
      const a = Math.PI / 2 + (i - 4) * .16 + Math.sin(lt * .2 + i) * .03, w = .035 + (i % 3) * .015;
      const gr = g.createRadialGradient(640, -120, 0, 640, -120, 900); gr.addColorStop(0, `rgba(120,200,255,${.09 + (i % 2) * .05})`); gr.addColorStop(1, 'rgba(120,200,255,0)');
      g.fillStyle = gr; g.beginPath(); g.moveTo(640, -120); g.arc(640, -120, 1000, a - w, a + w); g.closePath(); g.fill();
    }
    // bokeh particles with depth
    const r = rng(1234);
    for (let i = 0; i < 90; i++) {
      const z = r(), x = (r() * 1400 + lt * (6 + z * 30)) % 1400 - 60, y = (r() * 800 - lt * (4 + z * 16) + 800) % 800 - 40;
      const s = 1 + z * z * 16, al = (.08 + (1 - Math.abs(z - .5) * 2) * .25) * (.6 + .4 * Math.sin(lt * 2 + i));
      const gr = g.createRadialGradient(x, y, 0, x, y, s); const c = i % 4 ? '120,210,255' : '255,190,120';
      gr.addColorStop(0, `rgba(${c},${al})`); gr.addColorStop(z > .7 ? .8 : .3, `rgba(${c},${al * .6})`); gr.addColorStop(1, `rgba(${c},0)`);
      g.fillStyle = gr; g.beginPath(); g.arc(x, y, s, 0, 7); g.fill();
    }
    // flux capacitor: dolly in, then pushed back behind the terminal
    const fl = root.querySelector('.flux'), back = E.inout(clamp((t - this.tb) / .9));
    const s0 = lerp(1.35, 1, E.out(clamp(lt / 3.5))), pulse = .5 + .5 * Math.sin(lt * 9) * Math.sin(lt * 2.3);
    fl.style.transform = `translate(${back * 0}px, ${back * 60}px) scale(${s0 * lerp(1, 1.8, back)})`;
    fl.style.opacity = lerp(1, .18, back) * clamp(lt / .8);
    fl.style.filter = `brightness(${1.05 + pulse * .35}) drop-shadow(0 0 ${24 + pulse * 30}px rgba(60,220,255,.8))${back > .02 ? ` blur(${back * 8}px)` : ''}`;
    // lightning in the tubes
    if (back < .5) {
      const sc = 380 / 512 * s0, cx = 640, cy = 60 + 190, lr = rng(Math.floor(t * 30));
      g.shadowColor = '#6ff'; g.shadowBlur = 16; g.strokeStyle = `rgba(200,255,255,${.85 * (1 - back * 2)})`; g.lineWidth = 2;
      for (const [ax, ay] of [[-130, -78], [130, -78], [-8, 120]]) {
        if (lr() < .35) continue;
        g.beginPath(); g.moveTo(cx + ax * .25 * sc, cy + ay * .25 * sc);
        for (let k = 1; k <= 6; k++) { const p = .25 + k * .1; g.lineTo(cx + ax * p * sc + (lr() - .5) * 12, cy + ay * p * sc + (lr() - .5) * 12); }
        g.stroke();
      }
      g.shadowBlur = 0;
    }
    g.globalCompositeOperation = 'source-over';
    // letterbox opens for the terminal
    const lb = 86 * (1 - E.inout(clamp((t - this.tb) / .8)));
    root.querySelector('.bar.top').style.height = lb + 'px'; root.querySelector('.bar.bot').style.height = lb + 'px';
    // metallic sheen and sunglasses glint
    root.querySelector('.h1').style.backgroundPosition = `${100 - ((lt * 18) % 200)}% 0`;
    const gp = clamp((t - this.tg) / .7), gl = root.querySelector('.glint');
    gl.style.transform = `scale(${Math.sin(Math.PI * gp) * 1.2}) rotate(${gp * 90}deg)`; gl.style.opacity = gp > 0 && gp < 1 ? 1 : 0;
    root.querySelector('.black').style.opacity = clamp((t - (this.end - 1)) / .9);
  },
};
