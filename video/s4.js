// 2013 · HD — console home screen: real repos as game tiles, trophies, docs and the book.
const REPOS = [
  ['moio/hammock', '🐄', '#2d7ff9', 'Dogfooding', 'Hammock maintains Hammock: skills, Sherpa, docs, releases.', 'Eat Your Own Dog Food', '4a@Hammock'],
  ['delve-debugger', '🐞', '#e8553c', 'rancherlabs/delve-debugger', 'Bump auto-merged in 3 minutes, then its first unattended release.', 'Speedrunner', '4a@delve'],
  ['db-cache-dump', '🗄️', '#8e44ad', 'rancherlabs/db-cache-dump', 'Full readiness sweep in 9 pull requests.', 'Clean Sweep', '4a@cache'],
  ['Kubewarden', '🛡️', '#16a085', 'kubewarden: policies · gateway-protector · runtime-enforcer', 'Agentic CI-fix draft PRs on broken Renovate bumps.', 'Bot Whisperer', '4a@Kubewarden'],
  ['Open Build Service', '🏗️', '#73ba25', 'open-build-service · obs_deploy', 'In a fork: Renovate plus a hermetic CI testsuite, in Ruby too.', 'Legacy Tamer', '4a@Open'],
];
SCENES.s4 = {
  css: `
#s4 { background:linear-gradient(160deg,#06204f 0%,#0d4a9e 45%,#0a2c6a 100%); color:#fff; font-family:'Titillium Web'; }
#s4 canvas.waves { position:absolute; inset:0; }
#s4 .badge { font:700 22px 'Titillium Web'; letter-spacing:3px; opacity:.9; }
#s4 .top { position:absolute; right:30px; top:18px; display:flex; align-items:center; gap:14px; font:400 20px 'Titillium Web'; }
#s4 .top img { width:40px; height:40px; border-radius:50%; border:2px solid #fff; }
#s4 .tile { position:absolute; top:236px; width:200px; height:200px; border-radius:4px; overflow:hidden; transform-origin:50% 100%;
  box-shadow:0 10px 30px #0006; }
#s4 .tile .ic { font-size:86px; text-align:center; margin-top:30px; filter:drop-shadow(0 6px 10px #0005); }
#s4 .tile .nm { position:absolute; left:0; right:0; bottom:0; padding:8px 12px; font:700 18px 'Titillium Web'; background:linear-gradient(transparent,#0008); }
#s4 .det { position:absolute; left:92px; top:486px; width:1096px; }
#s4 .det h2 { margin:0; font:700 32px 'Titillium Web'; }
#s4 .det p { margin:6px 0 0; font:400 24px 'Titillium Web'; opacity:.9; }
#s4 .toast { position:absolute; left:870px; width:380px; height:68px; display:flex; align-items:center; gap:14px; padding:0 16px; box-sizing:border-box;
  background:rgba(10,14,22,.88); border-radius:6px; box-shadow:0 8px 24px #0008; border-left:4px solid #ffd34d; }
#s4 .toast .cup { width:44px; height:44px; border-radius:50%; background:radial-gradient(circle at 35% 30%,#fff3b0,#f5b400 55%,#9a6a00); display:flex;
  align-items:center; justify-content:center; font-size:24px; }
#s4 .toast small { display:block; font:400 14px 'Titillium Web'; opacity:.75; }
#s4 .toast b { font:700 19px 'Titillium Web'; }
#s4 .browser { position:absolute; left:70px; top:150px; width:720px; height:450px; border-radius:8px; overflow:hidden; background:#fff; box-shadow:0 30px 60px #0009; }
#s4 .browser .bar { height:34px; background:#e8eaee; display:flex; align-items:center; gap:8px; padding:0 12px; color:#333; font:400 15px 'Titillium Web'; }
#s4 .browser .bar i { width:12px; height:12px; border-radius:50%; background:#ccc; }
#s4 .browser img { width:720px; }
#s4 .cover { position:absolute; left:880px; top:170px; width:290px; box-shadow:0 30px 60px #000a; }
#s4 .soon { position:absolute; left:862px; top:470px; padding:8px 18px; border:5px solid #e8202a; color:#e8202a; background:#fffe; font:700 34px 'Titillium Web';
  letter-spacing:2px; rotate:-12deg; }
#s4 .cap { left:80px; width:1120px; top:628px; text-align:center; font:600 24px/32px 'Titillium Web'; text-shadow:0 0 3px #000,0 2px 10px #000,0 0 24px #0008; }
`,
  html: `
<canvas class="waves" width="1280" height="720"></canvas>
<div class="badge">2013 · HD</div>
<div class="top"><img src="img/logo.jpg"><span>moio</span><span class="clock">11:58</span></div>

<div class="full" data-at="s4" data-out="4b -0.15" data-fx="none" data-od="0.25">
  ${REPOS.map(([n, ic, c], i) => `<div class="tile" style="left:${92 + i * 224}px;background:linear-gradient(150deg,${c},#0004)" data-at="4a -0.6 +${(i * .1).toFixed(1)}" data-fx="up" data-d="0.45">
    <div class="ic">${ic}</div><div class="nm">${n}</div></div>`).join('')}
  ${REPOS.map(([, , , h, p, , cue], i) => `<div class="det" data-at="${cue}" data-out="${REPOS[i + 1] ? REPOS[i + 1][6] : '4b -0.15'}" data-fx="up" data-od="0.12"><h2>${h}</h2><p>${p}</p></div>`).join('')}
</div>

<div class="full" data-at="4b -0.15" data-fx="none" style="perspective:1400px">
  <div class="browser" style="transform:rotateY(14deg)" data-at="4b -0.1" data-fx="left" data-d="0.6">
    <div class="bar"><i></i><i></i><i></i>&nbsp; Hammock docs · tutorials · how-tos · explanations · reference</div><img class="shot" src="img/docs_skills.png"></div>
  <img class="cover" src="img/orly.jpg" style="transform:rotateY(-16deg)" data-at="4b@book -0.1" data-fx="right" data-d="0.6" data-sfx="whoosh">
  <div class="soon" data-at="4b@Coming" data-fx="stamp" data-d="0.25" data-sfx="stamp">COMING SOON™</div>
</div>
<div class="toasts"></div>
<div class="cap"></div>`,

  init(root) {
    const tw = root.querySelector('.toasts');
    this.toasts = [...REPOS.map(r => [r[5], r[6]]), ['Platinum: Documented', '4b@docs']].map(([name, cue]) => {
      tw.insertAdjacentHTML('beforeend', `<div class="toast"><div class="cup">🏆</div><div><small>Trophy unlocked</small><b>${name}</b></div></div>`);
      const t = T(cue) + .15; SFX.push({ t, name: 'trophy' }); return { el: tw.lastElementChild, t };
    });
    this.sel = REPOS.map(r => T(r[6]));
    this.g = root.querySelector('.waves').getContext('2d');
  },

  upd(t, lt, root) {
    const g = this.g; g.clearRect(0, 0, W, H);
    for (let k = 0; k < 5; k++) {
      g.beginPath();
      for (let x = 0; x <= W; x += 16) {
        const y = 470 + k * 26 + Math.sin(x * .004 + lt * (.5 + k * .12) + k) * (50 + k * 10) + Math.sin(x * .011 - lt * .7) * 14;
        x ? g.lineTo(x, y) : g.moveTo(x, y);
      }
      g.strokeStyle = `rgba(160,220,255,${.22 - k * .03})`; g.lineWidth = 2; g.stroke();
      g.lineTo(W, H); g.lineTo(0, H); g.closePath(); g.fillStyle = `rgba(120,190,255,${.035})`; g.fill();
    }
    const r = rng(77);
    for (let i = 0; i < 40; i++) { const x = (r() * W + lt * (10 + r() * 20)) % W, y = 300 + r() * 400 - Math.sin(lt + i) * 10;
      g.fillStyle = `rgba(255,255,255,${.15 + r() * .35})`; g.beginPath(); g.arc(x, y, 1 + r() * 2, 0, 7); g.fill(); }
    root.querySelector('.clock').textContent = lt < 7 ? '11:58' : '11:59';
    // selected tile
    let s = -1; this.sel.forEach((tt, i) => { if (t >= tt) s = i; });
    root.querySelectorAll('.tile').forEach((el, i) => {
      const on = i === s, p = on ? E.out(clamp((t - this.sel[i]) / .25)) : 0;
      el.style.transform = `scale(${1 + .14 * p})`; el.style.outline = on ? '4px solid #fff' : 'none';
      el.style.boxShadow = on ? '0 0 40px rgba(255,255,255,.45), 0 10px 30px #0006' : '0 10px 30px #0006'; el.style.zIndex = on ? 2 : 1;
    });
    // trophy toasts stack newest-on-top
    this.toasts.forEach(({ el, t: t0 }) => {
      const age = t - t0, vis = age >= 0 && age < 2.8; el.style.display = vis ? 'flex' : 'none'; if (!vis) return;
      const idx = this.toasts.reduce((a, o) => a + (o.t > t0 && o.t <= t ? E.out(clamp((t - o.t) / .3)) : 0), 0);
      el.style.top = (78 + idx * 78) + 'px';
      el.style.translate = `${(1 - E.out(clamp(age / .35))) * 420}px 0`; el.style.opacity = (1 - clamp((age - 2.4) / .4)) * (1 - clamp(idx - 1));
    });
    root.querySelector('.shot').style.translate = `0 ${-Math.max(0, lt - (T('4b') - T('s4')) - .4) * 40}px`;
  },
};
