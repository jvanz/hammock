// 1991 · 16-BIT — title screen, the maintainer tax, item get, chill.
SCENES.s1 = {
  css: `
#s1 { font-family:'Press Start 2P'; color:#fff; background:#5c94fc; }
#s1 .bg { position:absolute; inset:0; width:1280px; height:720px; image-rendering:pixelated; }
#s1 .o2 { text-shadow: 2px 0 #000,-2px 0 #000,0 2px #000,0 -2px #000,2px 2px #000,4px 4px #000; }
#s1 .o4 { text-shadow: 4px 0 #000,-4px 0 #000,0 4px #000,0 -4px #000,4px 4px #000,-4px 4px #000,4px -4px #000,8px 8px #a01010; }
#s1 .scan { position:absolute; inset:0; z-index:90; background:repeating-linear-gradient(transparent 0 2px, rgba(0,0,0,.18) 2px 4px); }
#s1 .badge { font-size:16px; color:#f8d800; }
#s1 .capbox { left:40px; top:608px; width:1184px; height:88px; padding:0; background:linear-gradient(#2038b8,#081070);
  border:4px solid #f8f8f8; outline:4px solid #000; border-radius:8px; box-shadow:0 0 0 8px #000; }
#s1 .cap { position:absolute; left:20px; top:16px; right:20px; font-size:16px; line-height:28px; }
#s1 .ttl { left:0; width:1280px; text-align:center; }
#s1 .hammock span { display:inline-block; }
#s1 .box { position:absolute; width:80px; height:32px; background:#f8b800; box-shadow: inset -4px -4px 0 #a86000, inset 4px 4px 0 #fff8a0, 0 0 0 4px #000;
  color:#000; font-size:16px; line-height:32px; text-align:center; }
#s1 .win { position:absolute; background:#181818; border:4px solid #f83838; box-shadow:0 0 0 4px #000; padding:12px 14px; font-size:16px; line-height:24px; }
#s1 .hp { left:40px; top:64px; font-size:16px; }
#s1 .hpbar { display:inline-block; vertical-align:middle; width:256px; height:20px; background:#000; border:4px solid #fff; margin-left:12px; }
#s1 .hpbar div { height:100%; }
#s1 .slot { position:absolute; top:248px; width:296px; height:232px; background:linear-gradient(#2038b8,#081070); border:4px solid #f8f8f8;
  box-shadow:0 0 0 4px #000; border-radius:8px; text-align:center; }
#s1 .slot canvas { margin-top:28px; }
#s1 .slot b { display:block; font-weight:normal; font-size:16px; margin-top:20px; color:#f8d800; }
#s1 .slot small { display:block; font-size:16px; margin-top:16px; color:#a8d8f8; }
#s1 .bubble { background:#fff; color:#000; padding:8px 12px; border:4px solid #000; font-size:16px; }
`,
  html: `
<canvas class="bg" width="320" height="180"></canvas>
<div class="badge o2">1991 · 16-BIT</div>

<div class="full" data-at="2.4" data-out="1a@Maintaining -0.1" data-fx="none" data-od="0.2" data-steps="2">
  <div class="abs ttl o2" style="top:56px;font-size:24px;color:#f8f8f8">PROJECT</div>
  <div class="abs ttl o4 hammock" style="top:96px;font-size:64px;color:#f8d800"></div>
  <div class="abs ttl o2" style="top:192px;font-size:16px;line-height:28px;color:#fff" data-at="3.4" data-fx="none">LEAVE THE GRUNTWORK TO AGENTS<br>SO MAINTAINERS CAN CHILL</div>
  <img class="abs pix" src="img/cow16.png" style="left:448px;top:256px;width:384px" data-at="2.6" data-fx="up" data-steps="4">
  <div class="abs ttl o2" style="top:600px;font-size:16px" data-at="3.6" data-out="1a -0.2" data-fx="none" data-od="0.05"><span class="blink">PUSH START BUTTON</span></div>
  <div class="abs ttl o2" style="top:640px;font-size:16px;color:#f8d800" data-at="3.6" data-out="1a -0.2" data-fx="none" data-od="0.05">© 1991 SUSE HACK WEEK 26</div>
</div>

<div class="full battle" data-at="1a@Maintaining -0.1" data-out="1c -0.1" data-fx="none" data-od="0.2" data-steps="2">
  <div class="abs hp o2">HP<span class="hpbar"><div></div></span> <span class="low" style="color:#f83838">LOW HP!</span></div>
  <div class="abs o2 bumps" style="right:40px;top:64px;font-size:16px;color:#f8d800">BUMPS ×00</div>
  <div class="abs ttl o4" style="top:180px;font-size:32px;color:#fff" data-at="1a@Maintaining" data-out="1a@thousand" data-fx="left" data-steps="6">STAGE 1-1</div>
  <div class="abs ttl o2" style="top:232px;font-size:16px;color:#f8d800" data-at="1a@Maintaining +0.3" data-out="1a@thousand" data-fx="right" data-steps="6">THE MAINTAINER TAX</div>
  <div class="abs dev" style="left:608px;top:496px"></div>
  <div class="pile"></div>
  <div class="abs bubble" style="left:568px;top:372px" data-at="1b -0.2" data-fx="pop" data-steps="4" data-sfx="blip">HELP!</div>
  <div class="win" style="left:780px;top:120px;width:420px" data-at="1b@Rotting" data-fx="right" data-steps="5" data-sfx="hit">! STALE CONTRIBUTING.md</div>
  <div class="win" style="left:780px;top:196px;width:420px" data-at="1b@Broken" data-fx="right" data-steps="5" data-sfx="hit">! CI FAILED ON BUMP #17</div>
  <div class="win" style="left:780px;top:272px;width:420px" data-at="1b@release" data-fx="right" data-steps="5" data-sfx="hit">! RELEASE OVERDUE: 412 DAYS</div>
</div>

<div class="full" data-at="1c -0.1" data-out="1d -0.1" data-fx="none" data-od="0.2" data-steps="2">
  <div class="abs ttl o2" style="top:96px;font-size:24px;color:#f8d800" data-at="1c" data-fx="pop" data-steps="4">★ NEW ITEMS! ★</div>
  <div class="abs ttl o4" style="top:148px;font-size:40px" data-at="1c@Hammock" data-fx="pop" data-steps="4" data-sfx="oneup">PROJECT HAMMOCK</div>
  <div class="slot" style="left:128px" data-at="1c@methodology" data-fx="pop" data-steps="4" data-sfx="coin"><canvas data-icon="scroll"></canvas><b>METHODOLOGY</b><small>THE PLAYBOOK</small></div>
  <div class="slot" style="left:492px" data-at="1c@portable" data-fx="pop" data-steps="4" data-sfx="coin"><canvas data-icon="cart"></canvas><b>AGENT SKILLS</b><small>ensure-*</small></div>
  <div class="slot" style="left:856px" data-at="1c@Sherpa" data-fx="pop" data-steps="4" data-sfx="coin"><canvas data-icon="peak"></canvas><b>SHERPA</b><small>GO HARNESS</small></div>
</div>

<div class="full" data-at="1d -0.1" data-fx="none" data-steps="2">
  <div class="abs ttl o2" style="top:44px;font-size:24px" data-at="1d" data-fx="down" data-steps="4">AGENTS DO THE GRUNTWORK</div>
  <div class="abs ttl o4" style="top:88px;font-size:40px;color:#f8d800" data-at="1d@chill -0.15" data-fx="pop" data-steps="4" data-sfx="oneup">MAINTAINERS CHILL</div>
  <img class="abs pix cow" src="img/cow16.png" style="left:384px;top:152px;width:512px;transform-origin:50% 0" data-at="1d" data-fx="up" data-steps="4">
  <div class="sparks"></div>
</div>

<div class="abs capbox"><div class="cap" data-mode="words"></div></div>
<div class="scan"></div>`,

  init(root) {
    const PAL = { K: '#000', W: '#f8f8f8', H: '#683818', S: '#f8c890', M: '#c03838', G: '#30ba78', B: '#2848b8', Y: '#f8d800',
      R: '#e03030', P: '#f0d8a0', D: '#a87838', N: '#787878', L: '#b8b8b8', A: '#a8d8f8', F: '#885020' };
    root.querySelector('.dev').appendChild(sprite(`
....HHHH....
...HHHHHH...
...HSSSSH...
...KKSSKK...
...SSSSSS...
....SMMS....
.....SS.....
...GGGGGG...
..GGGGGGGG..
.SGGGGGGGGS.
.S.GGGGGG.S.
...GGGGGG...
...BBBBBB...
...BB..BB...
...BB..BB...
..KKK..KKK..`, PAL, 4));
    const ICONS = {
      scroll: `
.KKKKKKKKKKKKK..
KPPPPPPPPPPPPPK.
KPDDDDPDDDDPPPK.
.KPPPPPPPPPPPPK.
.KPDDDDDPDDDDPK.
.KPPPPPPPPPPPPK.
.KPDDPDDDDDPPPK.
.KPPPPPPPPPPPPK.
.KPDDDDDDPDDPPK.
.KPPPPPPPPPPPPK.
.KPDDDPDDDDDPPK.
.KPPPPPPPPPPPPPK
..KKKKKKKKKKKKKK`,
      cart: `
.KKKKKKKKKKKKKK.
.KLLLLLLLLLLLLK.
.KLKKKKKKKKKKLK.
.KLKRRRRRRRRKLK.
.KLKRWWWWWWRKLK.
.KLKRWKKKKWRKLK.
.KLKRWWWWWWRKLK.
.KLKRRRRRRRRKLK.
.KLKKKKKKKKKKLK.
.KLLLLLLLLLLLLK.
.KLNLNLNLNLNLLK.
.KLLLLLLLLLLLLK.
..KYKYKYKYKYKK..`,
      peak: `
.......F........
.......FRRR.....
.......FRRRRR...
.......FRR......
.......F........
......KWK.......
.....KWWWK......
....KWWWWWK.....
...KGWWGWWGK....
..KGGGGGGGGGK...
.KGGGGGGGGGGGK..
KGGGGGGGGGGGGGK.
KKKKKKKKKKKKKKK.`,
    };
    root.querySelectorAll('[data-icon]').forEach(c => c.replaceWith(Object.assign(sprite(ICONS[c.dataset.icon], PAL, 6), { style: 'margin-top:24px' })));
    const ham = root.querySelector('.hammock');
    [...'HAMMOCK'].forEach((ch, i) => ham.insertAdjacentHTML('beforeend',
      `<span data-at="${(2.5 + i * .09).toFixed(2)}" data-fx="fall" data-d="0.45" data-steps="6" data-sfx="${i === 6 ? 'land' : ''}">${ch}</span>`));
    // pile of dependency bumps raining on the maintainer
    const rows = [[6, 528], [5, 496], [4, 464], [2, 432]], pile = root.querySelector('.pile');
    const t0 = T('1a@death'), t1 = T('1a$') + .4; let i = 0; this.boxes = [];
    for (const [n, y] of rows) for (let j = 0; j < n; j++, i++) {
      const x = 632 - n * 40 + j * 80, tin = t0 + (t1 - t0) * (i / 16);
      pile.insertAdjacentHTML('beforeend', `<div class="box" style="left:${x}px;top:${y}px" data-at="${tin.toFixed(3)}" data-fx="fall" data-d="0.35" data-steps="5" data-sfx="bump">BUMP</div>`);
      this.boxes.push(tin + .35);
    }
    this.hits = ['1b@Rotting', '1b@Broken', '1b@release'].map(T);
    const sp = root.querySelector('.sparks'), r = rng(5);
    for (let k = 0; k < 14; k++) sp.insertAdjacentHTML('beforeend', `<div class="abs" style="left:${Math.round(260 + r() * 760)}px;top:${Math.round(150 + r() * 380)}px;font-size:16px;color:#fff8a0">✦</div>`);
    this.g = root.querySelector('.bg').getContext('2d');
  },

  upd(t, lt, root, sc) {
    const g = this.g;
    // sky bands
    const sky = ['#3050d0', '#3860d8', '#4070e0', '#4c80e8', '#5890f0', '#68a0f0', '#78b0f8', '#90c8f8'];
    sky.forEach((c, i) => { g.fillStyle = c; g.fillRect(0, i * 12, 320, 12); });
    g.fillStyle = '#a8d8f8'; g.fillRect(0, 96, 320, 44);
    // clouds
    const cl = (x, y) => { g.fillStyle = '#fff'; g.fillRect(x, y + 4, 28, 8); g.fillRect(x + 4, y, 12, 4); g.fillRect(x + 14, y + 1, 8, 3);
      g.fillStyle = '#d0e8f8'; g.fillRect(x, y + 10, 28, 2); };
    [[20, 18, 3], [130, 34, 2], [230, 12, 4], [300, 50, 2], [80, 60, 3]].forEach(([x, y, v]) => cl(((x - Math.floor(lt * v)) % 360 + 360) % 360 - 30, y));
    // hills
    for (let x = 0; x < 320; x += 4) {
      const h1 = 30 + Math.round((Math.sin(x * .021) * 14 + Math.sin(x * .053 + 1) * 6) / 4) * 4;
      g.fillStyle = '#7088d8'; g.fillRect(x, 140 - h1, 4, h1);
      const h2 = 14 + Math.round((Math.sin(x * .035 + 2) * 10 + Math.sin(x * .09) * 4) / 4) * 4;
      g.fillStyle = '#38a838'; g.fillRect(x, 140 - h2, 4, h2); g.fillStyle = '#58c858'; g.fillRect(x, 140 - h2, 4, 3);
    }
    // ground
    g.fillStyle = '#58d858'; g.fillRect(0, 140, 320, 4); g.fillStyle = '#209020'; g.fillRect(0, 144, 320, 2);
    g.fillStyle = '#c87828'; g.fillRect(0, 146, 320, 34);
    g.fillStyle = '#904810';
    for (let y = 146; y < 180; y += 8) { g.fillRect(0, y, 320, 1); for (let x = (y / 8 % 2) * 8; x < 320; x += 16) g.fillRect(x, y, 1, 8); }
    // title blink
    root.querySelector('.blink').style.visibility = Math.floor(lt * 2) % 2 ? 'hidden' : 'visible';
    // battle HUD
    const landed = this.boxes.filter(x => x <= t).length, hits = this.hits.filter(x => x <= t).length;
    const hp = clamp(1 - landed * .042 - hits * .09, .04, 1);
    const bar = root.querySelector('.hpbar div');
    bar.style.width = (Math.floor(hp * 32) / 32 * 100) + '%';
    bar.style.background = hp > .5 ? '#30d830' : hp > .25 ? '#f8d800' : '#f83838';
    root.querySelector('.low').style.visibility = hp < .3 && Math.floor(lt * 4) % 2 ? 'visible' : 'hidden';
    root.querySelector('.bumps').textContent = 'BUMPS ×' + String(landed).padStart(2, '0');
    const recent = this.boxes.some(x => t >= x && t < x + .3);
    root.querySelector('.dev').style.visibility = recent && Math.floor(t * 15) % 2 ? 'hidden' : '';
    // chill: stepped hammock swing + twinkles
    root.querySelector('.cow').style.transform = `rotate(${Math.round(Math.sin(lt * 1.6) * 3) / 2}deg)`;
    root.querySelectorAll('.sparks div').forEach((d, k) => { d.style.visibility = t > T('1d@chill') && Math.floor(lt * 3 + k * .7) % 3 === 0 ? 'visible' : 'hidden'; });
  },
};
