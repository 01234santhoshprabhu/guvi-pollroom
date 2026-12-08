import assert from 'node:assert/strict';
import {chromium} from 'playwright';
import {mkdir} from 'node:fs/promises';

const base = process.env.BASE_URL || 'http://localhost:8080';
await mkdir('demo', {recursive:true});
const browser = await chromium.launch();
const context = await browser.newContext({viewport:{width:1280,height:820}, recordVideo:{dir:'demo/raw',size:{width:1280,height:820}}});
const viewer = await browser.newContext();
const page = await context.newPage();
const guest = await viewer.newPage();
const video = page.video();
const wait = ms => new Promise(ok=>setTimeout(ok,ms));
async function caption(title, body, seconds) {
  await page.evaluate(([title,body])=>{
    let box=document.getElementById('walkthrough');
    if(!box){box=document.createElement('aside');box.id='walkthrough';document.body.append(box)}
    Object.assign(box.style,{position:'fixed',bottom:'0',left:'0',right:'0',padding:'16px 36px',background:'#102e29',color:'white',font:'20px/1.45 system-ui',zIndex:9999,pointerEvents:'none'});
    const h=document.createElement('strong');h.textContent=title;h.style.color='#9fe5bc';
    box.replaceChildren(h,document.createElement('br'),document.createTextNode(body));
  },[title,body]);
  await wait(seconds*1000);
}
try {
  const denied=await viewer.request.post(base+'/api/polls',{data:{question:'Test',options:['A','B']}});
  assert.equal(denied.status(),401);
  await page.goto(base);
  await caption('Pollroom • Create, share, vote','This walkthrough runs the actual Docker stack. A signed-out creation request returned HTTP 401. Audience members can vote using a shared link.',20);
  const email='demo-'+Date.now()+'@example.org';
  await page.getByLabel('Email',{exact:true}).fill(email);
  await page.getByLabel('Password').fill('Pollroom-demo-passphrase');
  await page.getByRole('button',{name:'Create account',exact:true}).click();
  await page.getByLabel('Question').fill('Which workshop should we run next?');
  await page.getByLabel('Option 1').fill('React interfaces');
  await page.getByLabel('Option 2').fill('Live data with Redis');
  await caption('01 • Create the poll','Go validates the question and distinct options. MongoDB stores the poll, and Redis holds the signed-in creator’s expiring session.',24);
  await page.getByRole('button',{name:'Create poll',exact:true}).click();
  await page.waitForURL('**/p/*');
  await page.getByText(/Live results/).waitFor();
  const url=page.url();
  await guest.goto(url);
  await guest.getByText(/Live results/).waitFor();
  await caption('02 • Share the link','A second browser profile has opened this exact URL. The creator is watching this screen while the audience votes in the other browser.',24);
  await guest.getByRole('radio').nth(1).check();
  await guest.getByRole('button',{name:'Submit vote'}).click();
  await page.getByText(/Live results.*1 vote$/).waitFor();
  await caption('03 • A vote arrived','The second option gained one vote without refreshing this screen. Redis published the change. A server-sent event delivered the updated counts.',24);
  await page.getByRole('radio').first().check();
  await page.getByRole('button',{name:'Submit vote'}).click();
  await page.getByText(/Live results.*2 votes/).waitFor();
  await caption('04 • Two independent browsers','Each browser cast one ballot. MongoDB enforces a unique vote document for each poll and browser cookie, including concurrent submissions.',24);
  const repeat=await viewer.request.post(url.replace('/p/','/api/polls/')+'/votes',{data:{choice:0}});
  assert.equal(repeat.status(),409);
  await guest.reload();
  await guest.getByRole('heading',{name:'Results'}).waitFor();
  await caption('05 • Duplicate vote check','A repeated submission from the audience browser returned HTTP 409. After reloading, that browser still showed its recorded ballot.',23);
  await caption('Engineering challenge • Recovering live counts','A notification can be lost after a vote is saved. MongoDB owns the counts. The stream subscribes before reading its snapshot and rechecks every 15 seconds.',24);
  await caption('AI disclosure • OpenAI Codex','OpenAI Codex generated the initial application, configuration, and these browser checks. This recording shows the running application and assertions from this test run.',23);
  await context.close();
  await video.saveAs('demo/Pollroom.webm');
  console.log('PASS: protected creation, registration, poll creation, voting, live updates, duplicate rejection, reload persistence.');
} finally {await browser.close()}
