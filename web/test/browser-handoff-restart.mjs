import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
const {chromium}=await import(process.env.KIKO_PLAYWRIGHT_MODULE || 'playwright');
const [server,workspace,employee,phase,task]=process.argv.slice(2);
const token=(await readFile('/dev/stdin','utf8')).trim();
assert.ok(token);
const browser=await chromium.launch({channel:process.env.KIKO_PLAYWRIGHT_CHANNEL||'chrome'});
try {
  const ctx=await browser.newContext({viewport:{width:1480,height:980}});
  await ctx.addCookies([{name:'kiko_session',value:token,url:server,httpOnly:true}]);
  const page=await ctx.newPage();
  page.setDefaultTimeout(60000);
  await page.goto(server+'/#/?'+new URLSearchParams({view:'chat',ws:workspace,emp:employee}));
  const card=page.locator('[data-task-card]').filter({hasText:'核对报表'});
  if (phase==='begin') {
    const composer=page.locator('textarea').first();
    await composer.fill('PI_HANDOFF_START 核对原始报表，不回滚');
    await composer.press('Enter');
    await card.first().waitFor();
  } else {
    assert.equal(phase,'verify');
    try {
      // Reloaded chat opens with the durable card link, not necessarily its detail drawer.
      const link = page.locator('button.card-link').filter({hasText:'核对报表'}).first();
      await link.waitFor();
      await link.click();
      await card.first().waitFor();
      assert.equal(await card.count(),1);
      assert.equal(await card.getAttribute('data-task-card'),task);
      await card.locator('[data-state="completed"]').waitFor();
      await card.getByText('PI_RECIPIENT_VERIFIED_REPORT',{exact:true}).waitFor();
      await page.getByText('PI_HANDOFF_REPORTED',{exact:true}).waitFor();
    } catch(err) { console.error('visible chat:',(await page.locator('body').innerText()).slice(-3500)); throw err; }
  }
  console.log('browser cross-employee handoff',phase,'verified');
} finally { await browser.close(); }
