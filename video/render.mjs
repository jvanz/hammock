// Render index.html frame by frame with headless Chrome, piping PNGs into ffmpeg with a per-era look.
// node render.mjs                       full render -> build/<scene>.mp4 + build/sfx.json
// node render.mjs --scenes s1,s3        only some scenes
// node render.mjs --still 3,12.5,40     preview stills -> preview/<t>.png (era filter applied)
import puppeteer from 'puppeteer-core';
import { spawn, execFileSync } from 'node:child_process';
import fs from 'node:fs';

const FPS = 30;
const arg = (k) => { const i = process.argv.indexOf(k); return i > 0 ? process.argv[i + 1] : null; };
const bloom = (s, o) => `format=gbrp,split[a][b];[b]gblur=sigma=${s}[bb];[a][bb]blend=all_mode=screen:all_opacity=${o}`;
const FILTER = {
  s1: 'scale=640:360:flags=neighbor,scale=1280:720:flags=neighbor',
  s2: "scale=640:360:flags=bilinear,lutrgb=r='bitand(val,248)':g='bitand(val,248)':b='bitand(val,248)',scale=1280:720:flags=neighbor",
  s3: `scale=854:480:flags=bicubic,scale=1280:720:flags=bilinear,${bloom(10, .32)}`,
  s4: bloom(14, .18),
  s5: `${bloom(18, .28)},vignette=PI/5,rgbashift=rh=-1:bh=1,noise=alls=6:allf=t`,
};
const TLJSON = JSON.parse(fs.readFileSync('timeline.json', 'utf8'));
fs.mkdirSync('build', { recursive: true }); fs.mkdirSync('preview', { recursive: true });

const browsers = [];
async function open(tag = 'main') {
  const b = await puppeteer.launch({
    executablePath: '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', headless: 'new', protocolTimeout: 600000,
    userDataDir: `${process.cwd()}/.chrome/${tag}`, args: ['--hide-scrollbars', '--no-sandbox', '--disable-gpu', '--allow-file-access-from-files'],
  });
  browsers.push(b);
  const p = (await b.pages())[0] || await b.newPage(); await p.setViewport({ width: 1280, height: 720 });
  p.on('pageerror', e => console.error('PAGE', e.message)); p.on('console', m => m.type() === 'error' && console.error('CONSOLE', m.text()));
  await p.goto('file://' + process.cwd() + '/index.html');
  const info = await p.evaluate(tl => boot(tl), TLJSON);
  await p.evaluate(async () => {
    for (const f of ['Press Start 2P', 'Russo One', 'Orbitron', 'Exo 2', 'Titillium Web', 'Inter', 'JetBrains Mono', 'DSEG7', 'DSEG14'])
      for (const w of ['400', '700', '200', '500', '800']) await document.fonts.load(`${w} 20px "${f}"`).catch(() => {});
    await Promise.all([...document.images].map(i => i.decode().catch(() => {})));
  });
  return [p, info];
}
const cap = (p) => p.screenshot({ type: 'png', optimizeForSpeed: true });
// Under load Chrome now and then returns a half-rastered frame (a tiled, garbled image): accept a frame only once two captures agree.
const shot = async (p) => { let a = await cap(p), b; while (Buffer.compare(a, b = await cap(p))) a = b; return a; };

const still = arg('--still');
if (still) {
  const [p, info] = await open();
  for (const t of still.split(',').map(Number)) {
    await p.evaluate(t => seek(t), t); const buf = await shot(p);
    const sc = info.scenes.find(s => t >= s.start && t < s.end) || info.scenes[0];
    const out = `preview/${t.toFixed(2)}.png`;
    execFileSync('ffmpeg', ['-v', 'error', '-y', '-i', '-', '-vf', FILTER[sc.id], '-frames:v', '1', out], { input: buf });
    console.log(out, sc.id);
  }
} else {
  const only = arg('--scenes')?.split(',');
  const [p0, info] = await open();
  fs.writeFileSync('build/sfx.json', JSON.stringify(await p0.evaluate(() => sfxList()), null, 1));
  fs.writeFileSync('build/scenes.json', JSON.stringify(info.scenes, null, 1));
  const jobs = info.scenes.filter(s => !only || only.includes(s.id));
  await Promise.all(jobs.map(async (s, i) => {
    const [p] = i === 0 ? [p0] : await open(s.id);
    const f0 = Math.round(s.start * FPS), f1 = Math.round(s.end * FPS);
    const ff = spawn('ffmpeg', ['-v', 'error', '-y', '-f', 'image2pipe', '-framerate', String(FPS), '-i', '-',
      '-vf', FILTER[s.id] + ',format=yuv420p', '-c:v', 'libx264', '-preset', 'medium', '-crf', '14', '-r', String(FPS), `build/${s.id}.mp4`],
      { stdio: ['pipe', 'inherit', 'inherit'] });
    const t0 = Date.now();
    for (let f = f0; f < f1; f++) {
      await p.evaluate(t => seek(t), f / FPS);
      const buf = await shot(p);
      if (!ff.stdin.write(buf)) await new Promise(r => ff.stdin.once('drain', r));
      if ((f - f0) % 150 === 0) console.log(s.id, `${f - f0}/${f1 - f0}`, ((Date.now() - t0) / 1000).toFixed(0) + 's');
    }
    ff.stdin.end(); await new Promise(r => ff.on('close', r));
    console.log(s.id, 'done', f1 - f0, 'frames');
  }));
}
await Promise.all(browsers.map(b => b.close()));
