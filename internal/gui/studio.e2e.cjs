/* Run against an explicitly started --dev-ui preview with an isolated test DB. */
const assert = require('node:assert/strict');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');

(async()=>{
 const browser=await chromium.launch({headless:true,...(process.env.NOVACORD_TEST_BROWSER?{executablePath:process.env.NOVACORD_TEST_BROWSER}:{})});
 try {
  const page=await browser.newPage({viewport:{width:1360,height:900}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.goto(process.env.NOVACORD_TEST_URL,{waitUntil:'networkidle'});
  await page.locator('#saveDraft').waitFor({state:'visible'});
  await page.waitForFunction(()=>!document.getElementById('saveDraft').disabled);
  const geometry=await page.evaluate(()=>({scroll:document.documentElement.scrollHeight,height:innerHeight,width:document.documentElement.scrollWidth,view:innerWidth,top:document.querySelector('.topbar').getBoundingClientRect().top}));
  console.log('desktop geometry',geometry);
  await page.getByRole('button',{name:'mod-logs bearbeiten',exact:true}).filter({visible:true}).click();
  await page.getByLabel('Name',{exact:true}).fill('qa-audit-log');
  await page.getByRole('button',{name:'Im Entwurf übernehmen'}).click();
  await page.getByRole('button',{name:'Eigenschaften schließen'}).click();
  await page.getByRole('button',{name:'Speichern',exact:true}).click();
  await page.getByText('Entwurf lokal gespeichert.',{exact:true}).waitFor();
  await page.reload({waitUntil:'networkidle'});
  assert.equal(await page.getByRole('button',{name:'qa-audit-log bearbeiten',exact:true}).filter({visible:true}).count(),1);
  await page.getByRole('button',{name:'Hinzufügen',exact:true}).click();
  await page.getByRole('button',{name:'Rolle Zugriff auf Kanäle festlegen'}).click();
  await page.getByLabel('Name',{exact:true}).fill('QA role');
  await page.getByRole('button',{name:'Im Entwurf übernehmen'}).click();
  await page.getByRole('button',{name:'Eigenschaften schließen'}).click();
  await page.getByRole('button',{name:'Rückgängig',exact:true}).click();
  assert.equal(await page.getByRole('button',{name:'QA role',exact:true}).count(),0);
  await page.getByRole('button',{name:'Wiederholen',exact:true}).click();
  assert.equal(await page.getByRole('button',{name:'QA role',exact:true}).filter({visible:true}).count(),1);
  await page.getByRole('button',{name:'Vorschau',exact:true}).click();
  assert.equal(await page.getByRole('dialog').count(),1);
  await page.keyboard.press('Escape');
  assert.equal(await page.locator('dialog[open]').count(),0);

  // Simulate a guild-load failure. The local document must remain in the local scope.
  await page.route('**/api/guilds',route=>route.fulfill({json:{guilds:[{id:'123456789',name:'QA test guild'}]}}));
  await page.getByRole('button',{name:'Status aktualisieren',exact:true}).click();
  await page.getByRole('button',{name:'Speichern',exact:true}).click();
  await page.getByText('Entwurf lokal gespeichert.',{exact:true}).last().waitFor();
  await page.route('**/api/studio/draft?scope=123456789',route=>route.fulfill({status:500,json:{error:'Injected QA load error'}}));
  await page.getByLabel('Arbeitsbereich',{exact:true}).selectOption('123456789');
  await page.getByText(/Injected QA load error/).waitFor();
  assert.equal(await page.locator('#guildPicker').inputValue(),'local');
  const [saveRequest]=await Promise.all([page.waitForRequest(r=>r.method()==='PUT'),page.getByRole('button',{name:'Speichern',exact:true}).click()]);
  assert.match(saveRequest.url(),/scope=local$/);
  await page.waitForFunction(()=>!document.getElementById('saveDraft').disabled);

  // While saving, an accidental workspace change must be impossible.
  await page.route('**/api/studio/draft?scope=local',async route=>{if(route.request().method()==='PUT')await new Promise(r=>setTimeout(r,350));await route.continue();});
  await page.getByRole('button',{name:'Speichern',exact:true}).click();
  assert.equal(await page.locator('#guildPicker').isDisabled(),true);
  await page.waitForFunction(()=>!document.getElementById('saveDraft').disabled);
  for(const viewport of [{width:1024,height:768},{width:390,height:844}]) {
   await page.setViewportSize(viewport);
   await page.getByRole('button',{name:'Liste',exact:true}).click();
   const overflow=await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth);
   assert.equal(overflow,false,'horizontal overflow at '+viewport.width);
   assert.equal(await page.getByRole('button',{name:'qa-audit-log bearbeiten',exact:true}).filter({visible:true}).count(),1);
   console.log('viewport passed',viewport);
  }
  assert.deepEqual(errors,[]);
  console.log('PASS: persistence, inspector, undo/redo, dialogs, scope failure, busy guard, responsive layout, no JS exceptions');
 } finally {await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1;});
