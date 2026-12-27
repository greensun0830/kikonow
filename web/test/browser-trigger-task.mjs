import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
const {chromium}=await import(process.env.KIKO_PLAYWRIGHT_MODULE || 'playwright');
const [server,workspace,task,expected]=process.argv.slice(2);
const token=(await readFile('/dev/stdin','utf8')).trim();
assert.ok(token);
const browser=await chromium.launch({channel:process.env.KIKO_PLAYWRIGHT_CHANNEL||'chrome'});
try {
  const ctx=await browser.newContext({viewport:{width:1480,height:980}});
  await ctx.addCookies([{name:'kiko_session',value:token,url:server,httpOnly:true}]);
  const page=await ctx.newPage();
  page.setDefaultTimeout(45000);
  const invalidShapes=[];
  page.on('response', async r => {
    if (!r.url().includes('/events?')) return;
    try {
      const data=await r.json();
      const types=['task.card_created','task.card_updated','task.progress_updated','work_item.notice','user.message','agent.message','agent.thinking','agent.tool_use','agent.tool_result','input.updated','turn.updated','session.created','session.updated','session.requires_action','session.error'];
      const invalid=(data.items||[]).filter(e=> !types.includes(e.type) || typeof e.seq!=='string' || (e.content!=null && (!Array.isArray(e.content)||e.content.some(p=>!p||typeof p.type!=='string'||(p.type==='text'&&typeof p.text!=='string')))));
      if(invalid.length) invalidShapes.push(...invalid.map(e=>({type:e.type,seq:e.seq})));
    } catch {}
  });
  await page.goto(server+'/#/?'+new URLSearchParams({view:'tasks',ws:workspace,task}));
  const card=page.locator('[data-task-card="'+task+'"]').last();
  try {
    await card.waitFor();
    // The UI exposes the business state; the DB assertion separately verifies edition=delivered.
    await card.locator('[data-state="completed"]').waitFor();
    await card.getByText(expected,{exact:false}).filter({visible:true}).first().waitFor();
  } catch(err) { console.error('visible task:',(await page.locator('body').innerText()).slice(-3500)); throw err; }
  assert.deepEqual(invalidShapes, []);
  const protocolError=page.getByText('事件格式错误',{exact:true});
  if(await protocolError.isVisible()) throw Error('browser displayed an event protocol error');
  console.log('browser trigger card delivered and result visible',task);
} finally { await browser.close(); }
