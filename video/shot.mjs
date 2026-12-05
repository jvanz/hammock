import puppeteer from 'puppeteer-core';
const b = await puppeteer.launch({executablePath:'/Applications/Google Chrome.app/Contents/MacOS/Google Chrome', headless:'new', userDataDir: process.cwd()+'/.chrome', args:['--hide-scrollbars','--no-sandbox','--disable-gpu']});
const p = await b.newPage(); await p.setViewport({width:1200,height:760,deviceScaleFactor:1});
for (const [u,o] of [['introduction.html','docs_intro.png'],['reference/skills/index.html','docs_skills.png'],['explanations/automatic-renovate-fixes/how-a-run-works.html','docs_run.png']]) {
  await p.goto('file:///tmp/hbook/'+u); await new Promise(r=>setTimeout(r,400)); await p.screenshot({path:'img/'+o});
}
await b.close();
