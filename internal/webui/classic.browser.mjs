// No test-only UI route, mock sheet or browser package. The Go test provides
// the ephemeral origin and cookie. CDP is used only by this test.
import assert from "node:assert/strict";
import {spawn} from "node:child_process";
import {mkdtemp,readFile,rm} from "node:fs/promises";
import {tmpdir} from "node:os";
import {join} from "node:path";
import {setTimeout as delay} from "node:timers/promises";
const origin=process.env.HB_BROWSER_ORIGIN, cookie=process.env.HB_BROWSER_SESSION;
assert.ok(origin&&cookie&&process.env.HB_BROWSER_CHROME);
const dir=await mkdtemp(join(tmpdir(),"hb-chrome-"));
const chrome=spawn(process.env.HB_BROWSER_CHROME,["--headless","--no-sandbox","--disable-dev-shm-usage","--disable-background-networking","--remote-debugging-port=0","--user-data-dir="+dir,"about:blank"],{stdio:["ignore","ignore","pipe"]});
let chromeDiagnostics="", launchError=null;
chrome.stderr.on("data",chunk=>{chromeDiagnostics=(chromeDiagnostics+String(chunk)).slice(-8192);});
chrome.on("error",err=>{launchError=err;});
let socket;
try{
  let port;
  for(let i=0;i<250&&!port;i++){
    if(launchError||chrome.exitCode!==null)break;
    try{port=(await readFile(join(dir,"DevToolsActivePort"),"utf8")).split("\n")[0];}catch{await delay(100);}
  }
  assert.ok(port,"Chrome did not start: "+(launchError?.message||"exit="+chrome.exitCode)+"\n"+chromeDiagnostics);
  const targets=await (await fetch("http://127.0.0.1:"+port+"/json/list")).json();
  const page=targets.find(t=>t.type==="page");
  assert.ok(page);
  socket=new WebSocket(page.webSocketDebuggerUrl);
  await new Promise((resolve,reject)=>{socket.addEventListener("open",resolve,{once:true});socket.addEventListener("error",reject,{once:true});});
  let id=0;
  const waiting=new Map(), errors=[], assetRequests=[];
  socket.addEventListener("message",event=>{
    const data=JSON.parse(event.data);
    if(data.method==="Runtime.exceptionThrown")errors.push(data.params.exceptionDetails.text);
    if(data.method==="Network.requestWillBeSent"&&data.params.request.method==="GET"&&data.params.request.url.includes("/starter-preview/media/assets/"))assetRequests.push(data.params.request.url);
    if(data.id&&waiting.has(data.id)){
      const {resolve,reject}=waiting.get(data.id);waiting.delete(data.id);
      if(data.error)reject(new Error(data.error.message));else resolve(data.result);
    }
  });
  const call=(method,params={})=>new Promise((resolve,reject)=>{
    const n=++id;waiting.set(n,{resolve,reject});socket.send(JSON.stringify({id:n,method,params}));
  });
  const js=async expression=>{
    const r=await call("Runtime.evaluate",{expression,awaitPromise:true,returnByValue:true,userGesture:true});
    if(r.exceptionDetails)throw Error(r.exceptionDetails.exception?.description||r.exceptionDetails.text);
    return r.result.value;
  };
  const wait=async(expression,label)=>{
    for(let i=0;i<100;i++){
      try{if(await js(expression))return;}catch(err){if(!/context|navigat/i.test(String(err)))throw err;}
      await delay(75);
    }
    throw Error("Timed out: "+label+"; "+await js("document.querySelector('#feedback')?.textContent+' / '+document.querySelector('#dialog-feedback')?.textContent"));
  };
  const click=async text=>{
    await js(`(()=>{const b=[...document.querySelectorAll("button")].find(x=>x.textContent.trim()===${JSON.stringify(text)}&&!x.disabled&&x.getClientRects().length);if(!b)throw Error("button absent: "+${JSON.stringify(text)});b.click();})()`);
  };
  const fill=async(name,value)=>js(`(()=>{const x=document.querySelector('#fields [name='+${JSON.stringify(name)}+']');if(!x)throw Error("missing field "+${JSON.stringify(name)});if(x.type==="checkbox")x.checked=${JSON.stringify(value)};else x.value=${JSON.stringify(value)};})()`);
  const submit=()=>js("document.querySelector('#dialog-form [type=submit]').click()");
  const closed=()=>wait("!document.querySelector('#dialog').open","dialog closed");
  const api=async id=>js(`fetch("/api/v5/characters/"+${JSON.stringify(id)}+"/starter-preview").then(r=>r.json())`);
  await call("Runtime.enable");
  await call("Network.enable");
  await call("Page.enable");
  await call("Emulation.setDeviceMetricsOverride",{width:1440,height:1000,deviceScaleFactor:1,mobile:false});
  await call("Network.setCookie",{name:"hb_session",value:cookie,url:origin,path:"/",httpOnly:true,sameSite:"Lax"});
  await call("Page.navigate",{url:origin+"/"});
  await wait("document.querySelector('#open')&&!document.querySelector('#open').hidden","authenticated UI ready");
  await js("document.querySelector('#language').value='en';document.querySelector('#language').dispatchEvent(new Event('change'))");
  for(const edition of ["2014","2024"]){
    const hero="browser-"+edition;
    await js(`document.querySelector('#character-id').value=${JSON.stringify(hero)};document.querySelector('#open').requestSubmit()`);
    await wait("document.querySelector('#sheet h1')?.textContent.startsWith('Browser Hero')&&document.querySelector('#sheet button.primary:not(:disabled)')","draft ready");
    await click("Finish character");
    await fill("confirmed",true);await submit();await closed();
    await wait("document.querySelector('.layout')","live sheet ready");
    const start=await api(hero);
    assert.equal(start.revision,"2");
    assert.equal(start.profile.editionId,edition);
    assert.equal(start.baseSpeed,edition==="2014"?25:30);
    assert.ok(start.training.length);
    await wait("document.querySelector('.portrait:not(:disabled)')","portrait controls ready");
    const getMedia=()=>js(`fetch("/api/v5/characters/"+${JSON.stringify(hero)}+"/starter-preview/media").then(r=>r.json())`);
    const selectPortrait=async color=>{
      await js("document.querySelector('.portrait').click()");
      await js(`(async()=>{const c=document.createElement('canvas');c.width=8;c.height=6;const x=c.getContext('2d');x.fillStyle=${JSON.stringify(color)};x.fillRect(0,0,8,6);const blob=await new Promise(r=>c.toBlob(r,'image/png'));const d=new DataTransfer();d.items.add(new File([blob],"portrait.png",{type:"image/png"}));const input=document.querySelector('[name=portrait]');input.files=d.files;input.dispatchEvent(new Event('change'));})()`);
      await wait("document.querySelector('.portrait-preview')?.naturalWidth===8","local image preview");
      await submit();await closed();
      await wait("document.querySelector('.portrait img')?.naturalWidth===8","stored portrait loaded");
    };
    const beforeBinary=assetRequests.length;
    await selectPortrait("#ff0000");
    assert.equal(assetRequests.length,beforeBinary+1,"initial portrait cache miss");
    const firstMedia=await getMedia();
    assert.equal(firstMedia.revision,"1");assert.equal(firstMedia.assets.length,1);
    // A real page reload discards all in-memory URLs. The authenticated
    // manifest is fetched again, but the current binary comes from IndexedDB.
    const timeOrigin=await js("performance.timeOrigin");
    await call("Page.reload");
    await wait(`performance.timeOrigin!==${timeOrigin}&&document.querySelector('#open')&&!document.querySelector('#open').hidden`,"authenticated reload");
    const reopen=async()=>{
      await js(`document.querySelector('#character-id').value=${JSON.stringify(hero)};document.querySelector('#open').requestSubmit()`);
      await wait("document.querySelector('.portrait:not(:disabled) img')?.naturalWidth===8","stored portrait loaded after reopen");
    };
    await reopen();
    assert.equal(assetRequests.length,beforeBinary+1,"IndexedDB hit after reload");
    await js("import('/ui/media-cache.mjs').then(m=>m.createMediaCache(indexedDB).purge())");
    await reopen();
    assert.equal(assetRequests.length,beforeBinary+2,"binary miss after cache eviction");
    await selectPortrait("#0000ff");
    assert.equal(assetRequests.length,beforeBinary+3,"replacement has new immutable ID");
    const replaced=await getMedia();
    assert.equal(replaced.revision,"2");assert.notEqual(replaced.assets[0].id,firstMedia.assets[0].id);
    await js("document.querySelector('.portrait').click()");
    await click("Remove portrait");await submit();await closed();
    await wait("document.querySelector('.portrait:not(:disabled)')&&!document.querySelector('.portrait img')","portrait removed");
    assert.equal((await getMedia()).revision,"3");
    await wait("import('/ui/media-cache.mjs').then(async m=>!(await m.createMediaCache(indexedDB).get("+JSON.stringify(firstMedia.ownerId)+","+JSON.stringify(hero)+","+JSON.stringify(replaced.assets[0].id)+")))","deleted asset pruned");
    assert.equal((await api(hero)).revision,start.revision);
    await js("document.querySelector('#theme').value='dark';document.querySelector('#theme').dispatchEvent(new Event('change'))");
    assert.equal(await js("getComputedStyle(document.documentElement).getPropertyValue('--bg').trim()"),"#161b24");
    assert.equal(await js("JSON.parse(localStorage.getItem('hb.theme.v1')).id"),"dark");
    await js("document.querySelector('#theme').value='custom';document.querySelector('#theme').dispatchEvent(new Event('change'))");
    const previous=await js("getComputedStyle(document.documentElement).getPropertyValue('--text').trim()");
    await js("document.querySelector('#theme-text').value='#ffffff';document.querySelector('#theme-text').dispatchEvent(new Event('input'))");
    assert.equal(await js("getComputedStyle(document.documentElement).getPropertyValue('--text').trim()"),previous);
    assert.ok(await js("document.querySelector('#theme-feedback').textContent.includes('not applied')"));
    await js("document.querySelector('#theme-reset').click();document.querySelector('#theme').value='light';document.querySelector('#theme').dispatchEvent(new Event('change'))");
    assert.equal((await api(hero)).revision,start.revision);
    await js("document.querySelector('.metric-button').click()");
    await fill("faces","12");await submit();await closed();
    const initiative=await api(hero);
    assert.equal(initiative.rollHistory.at(-1).checkKind,"initiative");
    assert.equal(BigInt(initiative.rollHistory.at(-1).total),12n+BigInt(start.initiative.total));
    assert.deepEqual(initiative.turn,start.turn);
    if(edition==="2024"){
      await js("(()=>{const q=document.querySelector('.spell-filters input');q.value='Благословение';q.dispatchEvent(new Event('input'));})()");
      await wait("document.querySelectorAll('.spell').length===1&&document.querySelector('.spell').textContent.includes('Bless')","bilingual spell search");
      await js("(()=>{const q=document.querySelector('.spell-filters input');q.value='';q.dispatchEvent(new Event('input'));})()");
    }
    assert.ok(await js("getComputedStyle(document.querySelector('.layout')).gridTemplateAreas.includes('stats play magic')"));
    await click("Damage");await fill("amount","2");await submit();await closed();
    const hurt=await api(hero);
    assert.equal(BigInt(hurt.session.hp.current),BigInt(start.session.hp.current)-2n);
    await click("Long rest");await fill("confirmed",true);await submit();
    await wait("document.querySelector('#fields')?.textContent.includes('Nothing has been saved yet')","rest candidate");
    assert.equal((await api(hero)).revision,hurt.revision);
    await submit();await closed();
    assert.equal((await api(hero)).session.hp.current,start.session.hp.maximum);
    await click("Inventory");await click("Add item");
    await wait("document.querySelector('#fields [name=itemSearch]')!==null","acquisition dialog");
    // Select by the stable server catalog identity, not localized display text.
    const options=(await api(hero)).acquisitions;
    const dagger=options.findIndex(i=>i.catalogId==="srd-weapons"&&i.id==="dagger");
    assert.ok(dagger>=0);
    await fill("itemSearch","Dagger");
    await js("document.querySelector('#fields [name=itemSearch]').dispatchEvent(new Event('input'))");
    assert.ok(await js("document.querySelector('#fields [name=item]').options.length<10"));
    await fill("item",String(dagger));
    await fill("quantity","1");await fill("totalCp","0");await submit();await closed();
    const acquired=await api(hero);
    assert.ok(acquired.weapons.some(w=>w.weaponId==="dagger"));
    await click("Add item");
    const cloak=acquired.acquisitions.findIndex(i=>i.catalogId==="srd-magic-items"&&i.id==="cloak-of-protection");
    assert.ok(cloak>=0);
    await fill("item",String(cloak));await fill("quantity","1");await fill("totalCp","0");await submit();await closed();
    await click("Attune");await submit();await closed();
    const bound=await api(hero);
    assert.equal(bound.attunedItemIds.length,1);
    assert.equal(bound.armorClass,acquired.armorClass);
    assert.ok(BigInt(bound.inventoryWeight.unknownQuantity)>0n);
    await click("Wear / carry");await submit();await closed();
    const worn=await api(hero);
    assert.equal(worn.activeMagicItemIds.length,1);
    assert.equal(BigInt(worn.armorClass),BigInt(acquired.armorClass)+1n);
    await click("End attunement");await submit();await closed();
    assert.equal((await api(hero)).armorClass,acquired.armorClass);
    assert.equal(((await api(hero)).attunedItemIds||[]).length,0);
    const acquireItem=async(catalog,id)=>{
      await click("Add item");
      const index=(await api(hero)).acquisitions.findIndex(i=>i.catalogId===catalog&&i.id===id);
      assert.ok(index>=0);
      await fill("item",String(index));await fill("quantity","1");await fill("totalCp","0");await submit();await closed();
    };
    await acquireItem(edition==="2014"?"srd-magic-items":"srd-gear",edition==="2014"?"potion-of-healing-common":"potion-of-healing");
    await click("Damage");await fill("amount","3");await submit();await closed();
    await click("Drink healing potion");await fill("faces","2 3");await submit();await closed();
    const healed=await api(hero);
    assert.equal(healed.session.hp.current,healed.session.hp.maximum);
    assert.equal(healed.rollHistory.at(-1).total,"7");
    assert.equal((healed.healingPotions||[]).length,0);
    await acquireItem("srd-magic-items","potion-of-resistance-fire");
    await click("Drink resistance potion");await submit();await closed();
    assert.ok((await api(hero)).damageResistances.includes("fire"));
    await click("Damage");await fill("amount","3");await fill("damageType","fire");await submit();await closed();
    assert.equal(BigInt((await api(hero)).session.hp.current),BigInt(healed.session.hp.current)-1n);
    await click("Heal");await fill("amount","1");await submit();await closed();
    await acquireItem("srd-magic-items","wand-of-magic-detection");
    await click("Spend charges");await fill("amount","1");await submit();await closed();
    assert.equal((await api(hero)).itemCharges[0].remaining,2);
    await click("Recover at dawn");await fill("recover0","2");await submit();await closed();
    const recovered=await api(hero);
    assert.equal(recovered.itemCharges[0].remaining,3);
    assert.equal(recovered.itemDawnSequence,"1");
    assert.equal(recovered.rollHistory.at(-1).total,"2");
    await click("Track actions");await wait("document.querySelector('.play')?.textContent.includes('Start my turn')","tracking");
    await click("Start my turn");await fill("movement","25");await submit();await closed();
    await click("Preview attack");await fill("confirmed",true);await submit();
    await wait("document.querySelector('#fields [name=attackFaces]')!==null","weapon candidate");
    await fill("attackFaces","1");await submit();await closed();
    const attacked=await api(hero);
    assert.equal(attacked.rollHistory.at(-1).outcome,"miss");
    assert.equal(attacked.turn.mainAvailable,false);
    await click("End my turn");await wait("document.querySelector('.play')?.textContent.includes('Between turns')","end turn");
    await js("document.querySelector('#language').value='ru';document.querySelector('#language').dispatchEvent(new Event('change'))");
    await wait("document.querySelector('#sheet').textContent.includes('Хиты')","Russian view");
    assert.equal((await api(hero)).revision,String(BigInt(attacked.revision)+1n));
    await call("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:1,mobile:true});
    const geometry=await js("(()=>{const q=s=>document.querySelector(s).getBoundingClientRect().top;return {play:q('.play'),stats:q('.stats'),magic:q('.magic'),width:document.documentElement.scrollWidth,viewport:innerWidth}})()");
    assert.ok(geometry.play<geometry.stats&&geometry.stats<geometry.magic,"mobile reading order");
    assert.ok(geometry.width<=geometry.viewport+1,"horizontal overflow");
    await call("Emulation.setDeviceMetricsOverride",{width:1440,height:1000,deviceScaleFactor:1,mobile:false});
    await js("document.querySelector('#language').value='en';document.querySelector('#language').dispatchEvent(new Event('change'))");
    await click("Stop tracking");await wait("document.querySelector('.play')?.textContent.includes('Track actions')","untracked");
    const old=await api(hero);
    await click("Level up");
    assert.equal(await js("document.querySelector('.advance-workspace').dataset.stage"),"0");
    assert.ok(await js("[...document.querySelectorAll('.advance-workspace select option')].some(o=>o.value==='group:core')"),"level-up source group");
    await js("(()=>{const e=document.querySelector('.advance-workspace select');e.value='group:core';e.dispatchEvent(new Event('change',{bubbles:true}));})()");
    assert.ok(await js("document.querySelector('.advance-workspace input[name=classId]:checked')"),"level-up source filter retains class");
    assert.ok(await js("document.querySelector('.advance-card input[name=classId]:checked')!==null"));
    await submit();
    await wait("document.querySelector('#fields [name=hpMode]')!==null","level selection");
    await js("document.querySelector('.advance-back').click()");
    assert.equal(await js("document.querySelector('.advance-workspace').dataset.stage"),"0");
    await submit();await wait("document.querySelector('#fields [name=hpMode]')!==null","level selection again");
    await submit();await wait("document.querySelector('#fields [name=hpResize]')!==null","resize choices");
    assert.equal(await js("document.querySelectorAll('#fields input[name^=new-]').length"),1,"Action Surge initial pool");
    const newPoolField=await js("document.querySelector('#fields input[name^=new-]').name");
    await fill(newPoolField,"1");
    await fill("confirmed",true);await submit();
    await wait("document.querySelector('#fields')?.textContent.includes('No level has been saved yet')","advancement candidate");
    assert.equal((await api(hero)).revision,old.revision);
    await js("document.querySelector('.advance-back').click()");
    assert.equal(await js("document.querySelector('.advance-workspace').dataset.stage"),"2");
    assert.ok(await js("document.querySelector('#fields [name=confirmed]').checked"));
    await submit();
    await wait("document.querySelector('.advance-workspace')?.dataset.stage==='3'","preview again");
    assert.equal((await api(hero)).revision,old.revision);
    await call("Emulation.setDeviceMetricsOverride",{width:390,height:844,deviceScaleFactor:1,mobile:true});
    assert.ok(await js("(()=>{const d=document.querySelector('#dialog');return d.scrollWidth<=d.clientWidth+1})()"),"mobile level-up dialog overflow");
    await submit();await closed();
    await wait("!document.querySelector('#dialog').classList.contains('advance-dialog')","level-up dialog close cleanup");
    await call("Emulation.setDeviceMetricsOverride",{width:1440,height:1000,deviceScaleFactor:1,mobile:false});
    const advanced=await api(hero);
    assert.equal(advanced.level,2);
    assert.equal(advanced.session.resources.find(p=>p.pool.definition.id==="class:fighter:action-surge").pool.state.remaining,"1");
    assert.deepEqual(advanced.items,old.items);
    assert.equal(advanced.coinsCp,old.coinsCp);
    assert.equal(advanced.rollHistory.length,old.rollHistory.length);
    console.log("Classic live browser flow "+edition+" passed");
  }
  // Create new characters from a genuinely blank editor, using actual
  // pinned origin/class/spell catalogs, then reopen the unchanged Classic UI.
  const choice=async id=>{await wait(`[...document.querySelectorAll('[data-choice]')].some(b=>b.dataset.choice===${JSON.stringify(id)}&&!b.disabled)`,"choice "+id);await js(`[...document.querySelectorAll('[data-choice]')].find(b=>b.dataset.choice===${JSON.stringify(id)}&&!b.disabled).click()`);};
  const pick=async id=>{await wait(`[...document.querySelectorAll('#creator-root input[type=checkbox]')].some(b=>b.value===${JSON.stringify(id)}&&!b.disabled)`,"pick "+id);await js(`[...document.querySelectorAll('#creator-root input[type=checkbox]')].find(b=>b.value===${JSON.stringify(id)}&&!b.disabled).click()`);};
  const setField=async (label,value,tag="input")=>js(`(()=>{const l=[...document.querySelectorAll('.creator-form label.field')].find(e=>e.querySelector('span')?.textContent===${JSON.stringify(label)}&&e.querySelector(${JSON.stringify(tag)}));if(!l)throw Error('missing creator field '+${JSON.stringify(label)});const f=l.querySelector(${JSON.stringify(tag)});f.value=${JSON.stringify(value)};f.dispatchEvent(new Event(f.tagName==='SELECT'?'change':'input'));})()`);
  const next=async step=>{await wait("document.querySelector('#creator-next:not(:disabled)')","creator next");await js("document.querySelector('#creator-next').click()");await wait(`document.querySelector('#creator-root')?.dataset.step===${JSON.stringify(String(step))}&&document.querySelector('#leave:not(:disabled)')`,"creator step "+step);};
  for(const edition of ["2014","2024"]){
    await click("Create character");
    await wait("location.pathname==='/creator'&&document.querySelector('.creator-summary')?.textContent.includes('Nothing selected yet')","blank creator");
    assert.ok(await js("!document.querySelector('#creator-root input:not([type=file])')"));
    await choice(edition);await next(1);
    await setField("Character name","Created "+edition);
    await choice("dwarf");
    await setField("Content source","group:core","select");
    await setField("Content source",edition==="2014"?"source:srd-5-1":"source:srd-5-2-1","select");
    assert.ok(await js("[...document.querySelectorAll('[data-choice=dwarf]')].some(x=>x.getAttribute('aria-pressed')==='true')"),"source filter retains selected race");
    if(edition==="2014"){
      await pick("mason");await next(2);await choice("hill-dwarf");await next(3);
    }else{
      await pick("dwarvish");await pick("elvish");await next(2);
    }
    await choice("acolyte");
    if(edition==="2014"){for(const id of ["elvish","gnomish"])await pick(id);}
    else{
      await pick("gold");await setField("Intelligence","2","select");await setField("Wisdom","1","select");
      await choice("wis");await pick("sacred-flame");await pick("guidance");await choice("bless");
    }
    await next(edition==="2014"?4:3);await choice(edition==="2014"?"fighter":"wizard");
    if(edition==="2014"){
      await choice("defense");await choice("standard");await setField("Acolyte prayer item","book","select");
      await setField("Armor","chain-mail","select");await setField("Primary weapon","longsword","select");await setField("Secondary weapon or shield","shield","select");await setField("Additional weapon","two-handaxes","select");await setField("Equipment pack","dungeoneers-pack","select");
    }else{
      for(const id of ["fire-bolt","acid-splash","ray-of-frost","burning-hands","shield","thunderwave","magic-missile","mage-armor","detect-magic"])await pick(id);
      for(const id of ["burning-hands","shield","thunderwave","magic-missile"])await js("(()=>{const g=[...document.querySelectorAll('.creator-choice-list')].find(x=>x.querySelector('h3')?.textContent.startsWith('Prepared spells'));const b=[...g.querySelectorAll('input')].find(x=>x.value==="+JSON.stringify(id)+");if(!b||b.disabled)throw Error('prepared option');b.click()})()");
      await choice("a");
    }
    await next(edition==="2014"?5:4);await choice("manual");
    for(const [k,v] of [["Strength","14"],["Dexterity","12"],["Constitution","14"],["Intelligence","14"],["Wisdom","10"],["Charisma","10"]])await setField(k,v);
    if(edition==="2014"){await pick("athletics");await pick("perception");}
    else{await pick("arcana");await pick("history");}
    assert.ok(await js("[...document.querySelectorAll('[data-creator-skill] input')].every(x=>x.checked||x.disabled)"),"class skill cap");
    await next(edition==="2014"?6:5);await setField("Notes","Creator note "+edition,"textarea");
    await js(`(async()=>{const canvas=document.createElement('canvas');canvas.width=8;canvas.height=6;const blob=await new Promise(r=>canvas.toBlob(r,'image/png'));const dt=new DataTransfer();dt.items.add(new File([blob],"portrait.png",{type:"image/png"}));const f=document.querySelector('[data-section=portrait]');f.files=dt.files;f.dispatchEvent(new Event('change'));})()`);
    await next(edition==="2014"?7:6);
    await wait("document.querySelector('.creator-form')?.textContent.includes('All supported mandatory choices are complete')","server-ready creator preview");
    await click("Confirm creation");
    await wait("location.pathname==='/'&&document.querySelector('#sheet h1')?.textContent===" + JSON.stringify("Created "+edition)+"&&document.querySelector('.layout')","created Classic sheet");
    const id=await js("new URLSearchParams(location.search).get('character')");
    const created=await api(id);
    assert.equal(created.revision,"1");assert.equal(created.level,1);assert.equal(created.profile.editionId,edition);assert.equal(created.personal.notes,"Creator note "+edition);
    assert.equal(created.classes[0].id,edition==="2014"?"fighter":"wizard");
    assert.ok(created.items.some(i=>i.origin.id==="backpack"));
    assert.equal(created.coinsCp,edition==="2014"?"1500":"5500");
    assert.ok(created.items.some(i=>i.origin.id===(edition==="2014"?"rations-1-day":"spellbook")));
    assert.ok(BigInt(created.inventoryWeight.knownMilliLb)>0n);
    await wait("document.querySelector('.portrait img')?.naturalWidth===8","creation portrait saved");
    const manifest=await js(`fetch("/api/v5/characters/"+${JSON.stringify(id)}+"/starter-preview/media").then(r=>r.json())`);
    assert.equal(manifest.assets.length,1);assert.equal(manifest.revision,"1");
    assert.equal((await api(id)).revision,"1");
    assert.ok(await js("getComputedStyle(document.querySelector('.layout')).gridTemplateAreas.includes('stats play magic')"));
    if(edition==="2024"){
      await click("Inventory");
      const buyScroll=async(name)=>{
        await click("Add item");
        const index=(await api(id)).acquisitions.findIndex(i=>i.catalogId==="srd-spell-scrolls"&&i.id===name);
        assert.ok(index>=0);
        await fill("item",String(index));await fill("quantity","1");await fill("totalCp","0");await submit();await closed();
      };
      await buyScroll("magic-missile");
      const beforeScroll=await api(id);
      await click("Cast from scroll");await submit();await closed();
      const afterScroll=await api(id);
      assert.equal(afterScroll.lastScroll.success,true);
      assert.equal((afterScroll.scrolls||[]).length,0);
      assert.deepEqual(afterScroll.session.resources,beforeScroll.session.resources);
      await buyScroll("fireball");
      await click("Cast from scroll");await fill("faces","1");await submit();await closed();
      const failedScroll=await api(id);
      assert.equal(failedScroll.lastScroll.success,false);
      assert.equal((failedScroll.scrolls||[]).length,0);
      assert.deepEqual(failedScroll.session.resources,beforeScroll.session.resources);
      await buyScroll("detect-magic");
      await click("Cast from scroll");await submit();await closed();
      const concentrating=await api(id);
      assert.equal(concentrating.spellEffects[0].spellId,"detect-magic");
      assert.equal(concentrating.spellEffects[0].concentration,true);
      await wait("document.querySelector('.play')?.textContent.includes('Detect Magic')","active concentration effect");
      await click("Damage");await fill("amount","1");await fill("concentrationFaces","1");await submit();await closed();
      const broken=await api(id);
      assert.equal((broken.spellEffects||[]).length,0);
      assert.equal(broken.rollHistory.at(-1).outcome,"concentration_lost");
      assert.equal(broken.rollHistory.at(-1).concentrationDc,"10");
      await click("Change condition");await fill("id","restrained");await submit();await closed();
      const restrained=await api(id);
      assert.equal(restrained.effectiveSpeed,0);
      assert.deepEqual(restrained.personalConditions,["restrained"]);
      assert.equal(restrained.checks.find(c=>c.kind==="save"&&c.id==="dex").disadvantage,true);
      await click("Change condition");await fill("id","restrained");await submit();await closed();
      const released=await api(id);
      assert.equal(released.effectiveSpeed,broken.effectiveSpeed);
      assert.equal((released.personalConditions||[]).length,0);
      await buyScroll("false-life");
      await click("Cast from scroll");await fill("effectFaces","3,2");await submit();await closed();
      const buffed=await api(id);
      assert.equal(buffed.session.hp.temporary,"9");
      assert.equal(buffed.rollHistory.at(-1).total,"9");
      assert.deepEqual(buffed.session.resources,released.session.resources);
      await click("Create custom item");await fill("name","Test charm");await click("Add modifier");await submit();await closed();
      const withCharm=await api(id);
      const charm=withCharm.items.find(i=>i.details.name==="Test charm");
      assert.equal(withCharm.abilities.str,buffed.abilities.str);
      await click("Wear / carry");await submit();await closed();
      const activeCharm=await api(id);
      assert.equal(activeCharm.abilities.str,buffed.abilities.str+2);
      assert.equal(activeCharm.abilityItemChanges[0].sourceId,"magic-item:"+charm.id);
      await click("Edit custom item");await fill("amount0","3");await click("Add modifier");
      await js("(()=>{const e=document.querySelector('[name=target1]');e.value='spell_damage';e.dispatchEvent(new Event('change',{bubbles:true}));})()");
      await fill("damageCount1","2");await fill("damageStat1","str");await submit();await closed();
      const editedCharm=await api(id);
      assert.equal(editedCharm.abilities.str,buffed.abilities.str+3);
      assert.equal(editedCharm.customItemModifiers[charm.id][1].component.type,"fire");
      const fireBolt=editedCharm.spells.find(spell=>spell.id==="fire-bolt");
      assert.ok(fireBolt.modes[0].options[0].effects.some(e=>e.type==="fire"&&e.count===2&&e.sides===6));
      await click("Create custom item");await fill("name","Test shield");
      await js("(()=>{const e=document.querySelector('[name=kind]');e.value='shield';e.dispatchEvent(new Event('change',{bubbles:true}));})()");
      await fill("shieldAC","3");await click("Add modifier");await fill("target0","armor_class");await fill("condition0","shield");await submit();await closed();
      const shielded=await api(id), shield=shielded.items.find(i=>i.details.name==="Test shield");
      assert.equal(shield.details.shieldAc,3);assert.equal(shielded.customItemModifiers[shield.id][0].condition,"shield");
      assert.equal(shielded.armorClass,editedCharm.armorClass);
      await click("Create custom item");await fill("name","Ember dagger");
      await js("(()=>{const e=document.querySelector('[name=kind]');e.value='weapon';e.dispatchEvent(new Event('change',{bubbles:true}));})()");
      await fill("weaponBase","dagger");await click("Add modifier");await fill("target0","weapon_attack");
      await js("document.querySelector('[name=overrideWeaponDamage]').click()");
      await fill("baseDamage-0type","fire");await fill("baseDamage-0count","3");await fill("baseDamage-0sides","8");await fill("baseDamage-0flat","2");
      await click("Add attack");await fill("variant-attack-1-name","Flame sweep");
      await submit();await closed();
      const armed=await api(id), dagger=armed.items.find(i=>i.details.name==="Ember dagger");
      assert.ok(armed.weapons.some(w=>w.itemId===dagger.id&&w.weaponId==="dagger"&&w.name==="Ember dagger"&&w.baseDice.count===3&&w.baseDice.sides===8&&w.damageType==="fire"));
      assert.equal(dagger.details.attacks[0].name,"Flame sweep");assert.equal(dagger.details.damage[0].flat,2);
      await click("Create custom item");await fill("name","Test charge charm");
      await js("document.querySelector('[name=chargeEnabled]').click()");
      await fill("chargeCapacity","5");await fill("chargeMax","2");await fill("chargeCost","bonus");
      await js("(()=>{const e=document.querySelector('[name=chargeEvent]');e.value='short_rest';e.dispatchEvent(new Event('change',{bubbles:true}));})()");
      await submit();await closed();
      const charged=await api(id), charmCharge=charged.items.find(i=>i.details.name==="Test charge charm");
      assert.equal(charged.customItemCharges[charmCharge.id].cost,"bonus");assert.ok(charged.itemCharges.some(c=>c.itemId===charmCharge.id&&c.remaining===5&&c.recoveryEvent==="short_rest"));
      await click("Create custom item");await fill("name","Test tonic");
      await js("(()=>{const e=document.querySelector('[name=kind]');e.value='consumable';e.dispatchEvent(new Event('change',{bubbles:true}));})()");
      await click("Add ability");await fill("ability-ability-1-name","Vigor");await fill("ability-ability-1-seconds","60");await fill("ability-ability-1-consume",true);
      await js("[...document.querySelector('[data-custom-action-id=ability-1]').querySelectorAll('button')].find(b=>b.textContent==='Add modifier').click()");
      await js("(()=>{const e=document.querySelector('[name=ability-ability-1-roll-mode]');e.value='automatic';e.dispatchEvent(new Event('change',{bubbles:true}));})()");
      await js("document.querySelector('[name=ability-ability-1-roll-temporary-enabled]').click()");
      await fill("ability-ability-1-roll-temporary-count","0");await fill("ability-ability-1-roll-temporary-flat","4");
      await submit();await closed();
      const tonicBefore=await api(id), tonic=tonicBefore.items.find(i=>i.details.name==="Test tonic");
      assert.equal(tonicBefore.customItemActions[tonic.id][0].name,"Vigor");
      await click("Use ability");await fill("temporaryChoice","replace");await submit();await closed();
      const tonicAfter=await api(id);assert.ok(!tonicAfter.items.some(i=>i.id===tonic.id));
      assert.equal(tonicAfter.abilities.str,tonicBefore.abilities.str+2);assert.equal(tonicAfter.customEffects[0].seconds,"60");
      assert.equal(tonicAfter.session.hp.temporary,"4");assert.ok(tonicAfter.rollHistory.some(e=>e.actionName==="Vigor"&&e.actionPhase==="temporary"&&e.total==="4"));
      await click("Create custom item");await fill("name","Test extended charm");
      await click("Add modifier");await js("(()=>{const e=document.querySelector('[name=target0]');e.value='immunity';e.dispatchEvent(new Event('change',{bubbles:true}));})()");await fill("targetId0","cold");
      await click("Add modifier");await js("(()=>{const e=document.querySelector('[name=target1]');e.value='skill_bonus';e.dispatchEvent(new Event('change',{bubbles:true}));})()");await fill("targetId1","stealth");await fill("amount1","3");
      await fill("when1-unarmored","all");await fill("when1-restrained","none");
      await submit();await closed();
      const extended=await api(id), extendedItem=extended.items.find(i=>i.details.name==="Test extended charm"), rows=extended.customItemModifiers[extendedItem.id];
      assert.equal(rows[0].targetId,"cold");assert.equal(rows[1].targetId,"stealth");assert.deepEqual(rows[1].when,{all:["unarmored"],none:["restrained"]});
      await click("Create custom item");await fill("name","Test round charm");await click("Add ability");
      await fill("ability-ability-1-name","Round guard");await fill("ability-ability-1-cost","free");
      await fill("ability-ability-1-end-rounds","2");await fill("ability-ability-1-end-group","guard");
      await js("[...document.querySelector('[data-custom-action-id=ability-1]').querySelectorAll('button')].find(b=>b.textContent==='Add modifier').click()");
      await submit();await closed();
      const roundBefore=await api(id), roundCharm=roundBefore.items.find(i=>i.details.name==="Test round charm");
      assert.equal(roundBefore.customItemActions[roundCharm.id][0].expiration.rounds,2);
      await click("Use ability");await submit();await closed();
      const roundActive=await api(id);assert.ok(roundActive.customEffects.some(e=>e.name==="Round guard"&&e.triggers.some(t=>t.kind==="rounds"&&t.remaining==="2")));
      await click("Advance rounds");await fill("rounds","2");await submit();await closed();
      const roundEnded=await api(id);assert.ok(!roundEnded.customEffects.some(e=>e.name==="Round guard"));
      await click("Change condition");await fill("id","paralyzed");await submit();await closed();
      const paralyzed=await api(id);assert.equal(paralyzed.cannotAct,true);assert.equal(paralyzed.effectiveSpeed,0);assert.equal(paralyzed.checks.find(c=>c.kind==="save"&&c.id==="str").forcedFailure,"paralyzed");
      await click("Change condition");await fill("id","paralyzed");await submit();await closed();
      const unbound=await api(id);assert.equal(unbound.cannotAct,false);assert.ok(!unbound.checks.find(c=>c.kind==="save"&&c.id==="str").forcedFailure);
      await click("Create custom item");await fill("name","Test save charm");await click("Add ability");
      await fill("ability-ability-1-name","Saving guard");await fill("ability-ability-1-cost","free");
      await js("document.querySelector('[name=ability-ability-1-end-saveEnabled]').click()");await fill("ability-ability-1-end-saveDC","10");
      await js("[...document.querySelector('[data-custom-action-id=ability-1]').querySelectorAll('button')].find(b=>b.textContent==='Add modifier').click()");
      await submit();await closed();
      await js("[...document.querySelectorAll('button')].find(b=>b.textContent==='Use ability'&&b.parentElement.textContent.includes('Saving guard')).click()");await submit();await closed();
      await click("Repeat saving throw");await fill("faces","1");await fill("flat","-100");await submit();await closed();
      const saveFailed=await api(id);assert.ok(saveFailed.customEffects.some(e=>e.name==="Saving guard"));assert.equal(saveFailed.rollHistory.at(-1).effectSave.success,false);
      await click("Repeat saving throw");await fill("faces","20");await fill("flat","100");await submit();await closed();
      const savePassed=await api(id);assert.ok(!savePassed.customEffects.some(e=>e.name==="Saving guard"));assert.equal(savePassed.rollHistory.at(-1).effectSave.success,true);
      await click("Create personal ability group");await fill("name","Test personal focus");await fill("base","1");await fill("perLevel","1");await fill("levelClassId","wizard");await click("Add ability");
      await fill("ability-ability-1-name","Personal focus");await fill("ability-ability-1-cost","free");await fill("ability-ability-1-charges","1");await fill("ability-ability-1-seconds","60");
      await js("[...document.querySelector('[data-custom-action-id=ability-1]').querySelectorAll('button')].find(b=>b.textContent==='Add modifier').click()");await submit();await closed();
      const personalBefore=await api(id), personalGroup=personalBefore.personalAbilities.find(g=>g.name==="Test personal focus");assert.equal(personalGroup.levelClassId,"wizard");assert.equal(personalGroup.capacity,1+personalBefore.proficiency+personalBefore.classes.find(c=>c.id==="wizard").level);assert.equal(personalGroup.remaining,personalGroup.capacity);
      await js("[...document.querySelectorAll('button')].find(b=>b.textContent==='Use ability'&&b.parentElement.textContent.includes('Personal focus')).click()");await submit();await closed();
      const personalAfter=await api(id);assert.equal(personalAfter.personalAbilities.find(g=>g.id===personalGroup.id).remaining,personalGroup.capacity-1);assert.equal(personalAfter.items.length,personalBefore.items.length);assert.ok(personalAfter.customEffects.some(e=>e.name==="Personal focus"));
    }
    console.log("New creator browser flow "+edition+" passed");
  }
  // Monk uses real persisted fixtures, no mock combat sheet or resource balance.
  await js("document.querySelector('#language').value='en';document.querySelector('#language').dispatchEvent(new Event('change'))");
  for(const edition of ["2014","2024"]){
    const hero="browser-monk-"+edition, modern=edition==="2024";
    await call("Emulation.setDeviceMetricsOverride",modern?{width:390,height:844,deviceScaleFactor:1,mobile:true}:{width:1440,height:1000,deviceScaleFactor:1,mobile:false});
    await js(`document.querySelector('#character-id').value=${JSON.stringify(hero)};document.querySelector('#open').requestSubmit()`);
    await wait("document.querySelector('#sheet h1')?.textContent.startsWith('Browser Monk')&&document.querySelector('.play')","monk live sheet");
    const feature=async name=>{
      await js(`(()=>{const label=[...document.querySelectorAll('.play strong')].find(x=>x.textContent===${JSON.stringify(name)});const b=label?.parentElement?.parentElement?.querySelector('button');if(!b||b.disabled)throw Error('feature unavailable '+${JSON.stringify(name)});b.click();})()`);
    };
    const pool=modern?"class:monk:focus":"class:monk:ki";
    const remaining=s=>Number(s.session.resources.find(x=>x.pool.definition.id===pool).pool.state.remaining);
    const start=await api(hero);
    assert.equal(start.level,3);assert.equal(remaining(start),3);
    await click("Preview attack");await fill("confirmed",true);await fill("stat","dex");await fill("monkDamageDie","native");await submit();
    await wait("document.querySelector('#fields [name=attackFaces]')!==null","monk native die preview");
    await fill("attackFaces","1");await submit();await closed();
    await click("Track actions");await wait("document.querySelector('.play')?.textContent.includes('Start my turn')","monk tracking");
    await click("Start my turn");await submit();await closed();
    if(!modern){
      await feature("Attack: Grapple (STR)");await fill("attackFaces","15");await submit();await closed();
      assert.equal((await api(hero)).rollHistory.at(-1).checkId,"athletics");
    }
    await feature("Flurry of Blows");await submit();await closed();
    let sheet=await api(hero);
    assert.equal(remaining(sheet),2);assert.equal(sheet.turn.flurryRemaining,2);
    if(modern){
      await feature("Flurry: Grapple (DEX)");await fill("saveStat","dex");await fill("saveResult","failure");await submit();await closed();
      sheet=await api(hero);assert.equal(sheet.turn.flurryRemaining,1);assert.equal(sheet.rollHistory.at(-1).catalogAbilityId,"monk-maneuver-flurry-grapple-dex");
    }
    await feature("Flurry: Strike (DEX)");await fill("targetAc","5");await fill("attackFaces","15");await fill("damageFaces","3");await submit();await closed();
    await feature("Open Hand Technique: Topple");await fill("saveResult","failure");await submit();await closed();
    sheet=await api(hero);assert.equal(remaining(sheet),2);assert.equal(sheet.rollHistory.at(-1).catalogAbilityId,"monk-open-hand-topple");assert.equal(sheet.rollHistory.at(-1).actionOutcome,"failure");
    assert.ok(sheet.catalogAbilities.find(x=>x.id==="monk-open-hand-push").usedThisTurn);
    if(!modern){
      await feature("End Flurry of Blows");await submit();await closed();
    }
    await click("End my turn");await wait("document.querySelector('.play')?.textContent.includes('Between turns')","monk end turn");
    await click("Stop tracking");await wait("document.querySelector('.play')?.textContent.includes('Track actions')","monk stop tracking");
    assert.equal(remaining(await api(hero)),2);
    console.log("Monk browser flow "+edition+" passed");
  }
  await call("Emulation.setDeviceMetricsOverride",{width:1440,height:1000,deviceScaleFactor:1,mobile:false});
  // Exercise actual IndexedDB transactions and LRU using a tiny budget,
  // then leave one disposable cached entry to verify logout cleanup.
  await js(`(async()=>{
    const {createMediaCache}=await import('/ui/media-cache.mjs');
    const cache=createMediaCache(indexedDB,6), blob=new Blob(["abc"],{type:"image/png"});
    await cache.purge();
    await cache.put("test-owner","test-character","a",blob);
    await new Promise(r=>setTimeout(r,10));
    await cache.put("test-owner","test-character","b",blob);
    await new Promise(r=>setTimeout(r,10));
    if(!(await cache.get("test-owner","test-character","a")))throw Error("missing cache entry");
    await new Promise(r=>setTimeout(r,10));
    await cache.put("test-owner","test-character","c",blob);
    if(await cache.get("test-owner","test-character","b"))throw Error("LRU failed");
    if(!(await cache.get("test-owner","test-character","a"))||!(await cache.get("test-owner","test-character","c")))throw Error("LRU retained wrong entries");
  })()`);
  await js("document.querySelector('#logout').click()");
  await wait("!document.querySelector('#login').hidden","logout complete");
  await wait("import('/ui/media-cache.mjs').then(async m=>!(await m.createMediaCache(indexedDB).get('test-owner','test-character','a'))&&!(await m.createMediaCache(indexedDB).get('test-owner','test-character','c')))","logout cache purge");
  assert.ok(await js("!document.querySelector('.portrait img')"));
  assert.deepEqual(errors,[],"uncaught browser exceptions");
}finally{
  socket?.close();
  chrome.kill();
  await Promise.race([new Promise(resolve=>chrome.once("exit",resolve)),delay(1000)]);
  await rm(dir,{recursive:true,force:true,maxRetries:3,retryDelay:100});
}
