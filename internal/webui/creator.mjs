import {createLocalizer,loadBundles} from "/api/i18n/v1/client.mjs";
import {paletteFor,readTheme} from "./theme.mjs";
import {request,APIError,integer} from "./controller.mjs";
import {STATS,ARRAY,POINTS,pointCost,blankCreator,selectedOrigins,selectedClass,fixedSkills,magicList,originValid,coreValid,createCreatorSession} from "./creator-model.mjs";
import {createMediaController,MAX_IMAGE_BYTES} from "./media-controller.mjs";
const $=id=>document.getElementById(id);
let storage;try{storage=localStorage;}catch{}
let loc,owner="",session=createCreatorSession({fetcher:fetch.bind(window)}),step=0,error=null,wizard=null,bookLimit=0,working=false,dispatching=false,leaving=false,epoch=0;
const photos={portrait:[],biography:[],appearance:[],notes:[]};
let media=createMediaController({fetcher:fetch.bind(window)}),uploadIndex=0,uploadQueue=null;
const t=(key,args)=>loc.t(key,args), list=v=>Array.isArray(v)?v:[];
const n=(tag,text="",cls="")=>{const e=document.createElement(tag);e.className=cls;if(text!=="")e.textContent=String(text);return e;};
const a=(p,...xs)=>{p.append(...xs);return p;}, row=(...xs)=>a(n("div","","row"),...xs), label=(text,e)=>a(n("label","","field"),n("span",text),e);
const panel=(title,...xs)=>a(n("section","","panel creator-form"),n("h2",title),...xs);
const d=()=>session.state.draft,c=()=>session.state.catalog;
const blocked=()=>dispatching||working||session.state.busy||!!session.state.pending||!!session.state.created;
const localized=(cat,ver,kind,id,fallback=id)=>id&&c()?loc.content(c().profile,cat,ver,kind,id,"name",fallback):"";
const term=(kind,id,fallback=id)=>localized("hb-sheet-terms","v1",kind,id,fallback);
const className=id=>localized("srd-progression","v1","class",id);
const originName=o=>localized("srd-origin",c().originVersion,o.kind,o.id,o.name);
const spellName=(s,origin=false)=>localized("srd-spells",origin?"v3":c().wizardSpellVersion,"spell",s.id,s.name);
const spellChoices=(klass,level,origin=false)=>list(origin?c().originSpells:c().spells).filter(s=>s.level===level&&s.classes.includes(klass));
const stages=["creator.rules","creator.identity","builder.class","creator.scores","creator.options","creator.personal","creator.review"];
function b(text,fn,disabled=false,selected=false){const e=n("button",text);e.type="button";e.disabled=disabled;e.setAttribute("aria-pressed",String(selected));e.onclick=()=>run(fn);return e;}
function errorText(e){const key=e?.code||"service_unavailable";return t(key.startsWith("auth.")?key:["pending","busy","stale"].includes(key)?"ui."+key:"error."+key,{revision:e?.revision||"?"});}
async function run(fn){
  if(dispatching)return;
  dispatching=true;error=null;
  try{const result=fn();if(result&&typeof result.then==="function"){render();await result;}}
  catch(e){error=e;}
  finally{dispatching=false;render();}
}
async function assertOwner(){const me=await request(fetch,"/auth/me");if(!owner||me.id!==owner){revoke();throw new APIError("auth.required",401);}}
function edit(fn){session.change(fn);}
function refresh(){const summary=summaryPanel();for(const e of document.querySelectorAll(".creator-summary-body"))e.replaceChildren(summary.cloneNode(true));const next=$("creator-next");if(next)next.disabled=blocked()||!stageValid(step);}
function input(title,value,onInput,type="text"){const e=n("input");e.type=type;e.value=value;e.disabled=blocked();e.oninput=()=>{try{edit(x=>onInput(x,e.value));refresh();}catch(err){error=err;}};return label(title,e);}
function select(title,value,options,fn){const e=n("select");e.disabled=blocked();for(const [id,text] of [["",t("creator.choose")],...options]){const o=n("option",text);o.value=id;e.append(o);}e.value=value;e.onchange=()=>run(()=>edit(x=>fn(x,e.value)));return label(title,e);}
function cards(title,items,value,fn){const g=n("div","","creator-options");for(const [id,text,desc] of items){const button=b("",()=>fn(id),blocked(),value===id);button.dataset.choice=id;button.append(n("strong",text));if(desc)button.append(n("small",desc));g.append(button);}return a(n("div","","stack"),n("h3",title),g);}
function checks(title,items,selected,limit,fn){const g=n("div","","creator-choice-list");g.append(n("h3",title+" · "+selected.length+"/"+limit));for(const [id,text] of items){const box=n("input");box.type="checkbox";box.value=id;box.checked=selected.includes(id);box.disabled=blocked()||(!box.checked&&selected.length>=limit);box.onchange=()=>run(()=>edit(x=>fn(x,box.checked?[...selected,id]:selected.filter(v=>v!==id))));g.append(a(n("label"),box,n("span",text)));}return g;}
function resetClass(x){Object.assign(x,{skills:[],style:"",mastery:[],cantrips:[],book:[],prepared:[],equipment:"",goldFaces:""});wizard=null;}
function selectOrigin(key,id){edit(x=>{x[key]=id;if(key==="species")x.variant="";x.originChoices={};x.asi={};x.skills=[];x.initiateAbility="";x.initiateCantrips=[];x.initiateSpell="";wizard=null;});}
function stageValid(i){
  if(i===0)return !!c();
  if(i===1)return originValid(c(),d());
  if(i===2)return !!selectedClass(c(),d());
  if(i===3)return coreValid(c(),d())&&d().skills.length===selectedClass(c(),d()).skillCount&&(d().edition!=="2024"||d().languages.length===2);
  return i===4||i===5;
}
async function go(i){if(i<0||i>=stages.length)return;if(i>step&&!Array.from({length:i},(_,j)=>j).every(stageValid))return;step=i;if(step===4&&d().classID==="wizard"){await assertOwner();const v=await session.preview();wizard=v.wizard;bookLimit=d().book.length+Number(list(wizard?.missing).find(x=>(x.Kind||x.kind)==="spellbook")?.Count??0);if(!bookLimit)bookLimit=d().book.length;}if(step===6){await assertOwner();await session.preview();}}
function summaryPanel(){const p=n("div","","stack");let count=0;function line(title,v){if(v===""||v==null||Array.isArray(v)&&!v.length)return;p.append(a(n("div","","creator-line"),n("small",title),n("strong",Array.isArray(v)?v.join(", "):v)));count++;}
  line(t("creator.rules"),d().edition?"D&D 5e · "+d().edition:"");line(t("builder.name"),d().name.trim());
  for(const o of selectedOrigins(c(),d()))line(t("builder."+o.kind),originName(o));
  line(t("builder.class"),className(d().classID));
  for(const k of STATS)line(term("ability",k),d().scores[k]);
  line(t("sheet.skills"),[...new Set([...fixedSkills(c(),d()),...d().skills])].map(x=>term("skill",x)));
  if(!count)p.append(n("p",t("creator.empty"),"muted"));return p;
}
function createSilhouette(){const s=document.createElementNS("http://www.w3.org/2000/svg","svg");s.setAttribute("viewBox","0 0 160 210");s.setAttribute("aria-hidden","true");for(const [tag,attrs] of [["circle",{cx:80,cy:48,r:30}],["path",{d:"M36 110Q80 82 124 110L146 199H14Z"}]]){const e=document.createElementNS(s.namespaceURI,tag);for(const [k,v] of Object.entries(attrs))e.setAttribute(k,String(v));e.setAttribute("fill","currentColor");e.setAttribute("opacity",".45");s.append(e);}return s;}
function acceptFiles(section,files){let max=section==="portrait"?1:4;for(const f of files){if(f.size<1||f.size>MAX_IMAGE_BYTES||!["image/png","image/jpeg"].includes(f.type)){error=new APIError("invalid_request",400);continue;}if(section==="portrait"&&photos.portrait.length){URL.revokeObjectURL(photos.portrait[0].url);photos.portrait=[];}if(photos[section].length>=max)break;photos[section].push({file:f,url:URL.createObjectURL(f)});}}
function uploader(section){const f=n("input");f.type="file";f.dataset.section=section;f.accept="image/png,image/jpeg";f.multiple=section!=="portrait";f.disabled=blocked()||section!=="portrait"&&photos[section].length>=4;f.onchange=()=>{acceptFiles(section,f.files);render();};return label(t("creator.add_images"),f);}
function removePhoto(section,index){URL.revokeObjectURL(photos[section][index].url);photos[section].splice(index,1);}
function image(section,entry,index){const img=n("img");img.src=entry.url;img.alt=t("creator.image",{count:index+1});const remove=b("×",()=>removePhoto(section,index),blocked());remove.setAttribute("aria-label",t("creator.remove_image",{count:index+1}));return a(n("div","","creator-image"),img,remove);}
function figure(){const p=panel(t("creator.appearance"));p.classList.add("creator-figure");const frame=n("div","","creator-silhouette");if(photos.portrait.length){const img=n("img");img.src=photos.portrait[0].url;img.alt=t("creator.appearance");frame.append(img);}else frame.append(createSilhouette());p.append(frame,uploader("portrait"));if(photos.portrait.length)p.append(b(t("ui.remove_portrait"),()=>removePhoto("portrait",0),blocked()));return p;}
function rules(){return cards(t("creator.rules"),["2014","2024"].map(e=>[e,"D&D 5e · "+e,t("creator.rules_hint")]),d().edition,async e=>{await assertOwner();if(d().edition!==e){await session.chooseRules(e);wizard=null;}});}
function identity(){
  const p=n("div","","stack"),defs=c().origins;
  p.append(input(t("builder.name"),d().name,(x,v)=>x.name=v),cards(t("builder.species"),defs.filter(o=>o.kind==="species").map(o=>[o.id,originName(o),""]),d().species,id=>selectOrigin("species",id)));
  const variants=defs.filter(o=>o.kind==="variant"&&o.parent===d().species);
  if(variants.length)p.append(cards(t("builder.variant"),variants.map(o=>[o.id,originName(o),""]),d().variant,id=>selectOrigin("variant",id)));
  p.append(cards(t("builder.background"),defs.filter(o=>o.kind==="background").map(o=>[o.id,originName(o),list(o.grants).filter(g=>g.kind==="skill").map(g=>term("skill",g.target)).join(", ")]),d().background,id=>selectOrigin("background",id)));
  for(const o of selectedOrigins(c(),d()))for(const group of list(o.choices)){
    const names=group.options.map(g=>[g.id,g.kind==="feature"&&group.id==="equipment"?t("creator.origin_equipment_"+g.id):term(g.kind,g.target,g.target)]);
    p.append(checks(originName(o)+" · "+t("creator.group_"+group.id),names,list(d().originChoices[o.id]?.[group.id]),group.count,(x,v)=>{x.originChoices[o.id]??={};x.originChoices[o.id][group.id]=v;}));
  }
  return p;
}
function stats(){
  const p=n("div","","stack");
  p.append(cards(t("creator.score_method"),["manual","array","points","roll"].map(x=>[x,t("creator.method_"+x),""]),d().method,id=>edit(x=>{x.method=id;x.scores=Object.fromEntries(STATS.map(k=>[k,""]));x.prepared=[];wizard=null;})));
  if(d().method==="points")p.append(n("p",t("creator.point_budget",{value:pointCost(d())})));
  if(d().method==="roll")p.append(n("p",t("creator.roll_hint"),"muted"));
  if(d().method){
    const grid=n("div","","creator-stat-grid"),fixed=fixedSkills(c(),d()),klass=selectedClass(c(),d());
    for(const k of STATS){let field;
      if(d().method==="array"||d().method==="points"){const nums=d().method==="array"?ARRAY:Object.keys(POINTS).map(Number);field=select(term("ability",k),String(d().scores[k]),nums.filter(v=>d().method!=="array"||!STATS.some(other=>other!==k&&Number(d().scores[other])===v)).map(v=>[String(v),String(v)]),(x,v)=>{x.scores[k]=v;x.prepared=[];wizard=null;});}
      else field=input(term("ability",k),d().scores[k],(x,v)=>{x.scores[k]=v;x.prepared=[];wizard=null;},"number");
      const card=a(n("section","","creator-stat"),field);
      for(const skill of c().skills.filter(s=>s.stat===k)){const check=n("input"),given=fixed.includes(skill.id);check.type="checkbox";check.value=skill.id;check.checked=given||d().skills.includes(skill.id);check.disabled=blocked()||given||!klass.skills.includes(skill.id)||(!check.checked&&d().skills.length>=klass.skillCount);check.onchange=()=>run(()=>edit(x=>x.skills=check.checked?[...x.skills,skill.id]:x.skills.filter(v=>v!==skill.id)));card.append(a(n("label","","creator-choice-list"),row(check,n("span",term("skill",skill.id)+(given?" · "+t("builder.background"):"")))));}
      grid.append(card);
    }
    p.append(n("h3",t("sheet.skills")+" · "+d().skills.length+"/"+klass.skillCount),grid);
  }
  const allowed=list(c().origins.find(o=>o.id===d().background)?.allowedAsi);
  if(allowed.length){p.append(n("h3",t("creator.origin_asi")));for(const k of allowed)p.append(select(term("ability",k),String(d().asi[k]??""),[["1","+1"],["2","+2"]],(x,v)=>{x.asi[k]=v;x.prepared=[];wizard=null;}));}
  if(d().edition==="2024")p.append(checks(t("ui.language_group"),list(c().languages).map(id=>[id,term("language",id)]),d().languages,2,(x,v)=>x.languages=v));
  return p;
}
function spellPicks(title,key,options,limit,origin=false){return checks(title,options.map(s=>[s.id,spellName(s,origin)]),d()[key],limit,(x,v)=>{x[key]=v;if(key==="book")x.prepared=x.prepared.filter(id=>v.includes(id));});}
function classOptions(){
  const p=n("div","","stack"),klass=selectedClass(c(),d());
  if(list(klass.styles).length)p.append(cards(t("creator.style"),klass.styles.map(id=>[id,localized("srd-progression","v1","style",id),""]),d().style,id=>edit(x=>x.style=id)));
  if(klass.masteryCount)p.append(checks(t("creator.mastery"),list(c().masteryWeapons).map(w=>[w.id,localized("srd-weapons","v1","weapon",w.id,w.name)]),d().mastery,klass.masteryCount,(x,v)=>x.mastery=v));
  if(d().classID==="wizard"){
    if(!wizard)p.append(b(t("creator.load_quotas"),async()=>{await assertOwner();const v=await session.preview();wizard=v.wizard;bookLimit=d().book.length+Number(list(wizard?.missing).find(x=>(x.Kind||x.kind)==="spellbook")?.Count??0);},blocked()));
    else p.append(spellPicks(t("creator.cantrips"),"cantrips",spellChoices("wizard",0),wizard.cantripLimit),spellPicks(t("creator.spellbook"),"book",spellChoices("wizard",1),bookLimit),spellPicks(t("creator.prepared"),"prepared",spellChoices("wizard",1).filter(s=>d().book.includes(s.id)),wizard.preparedLimit));
  }
  const magic=magicList(c(),d());
  if(magic)p.append(n("h3",t("creator.magic_initiate")),cards(t("creator.spell_ability"),["int","wis","cha"].map(k=>[k,term("ability",k),""]),d().initiateAbility,k=>edit(x=>x.initiateAbility=k)),spellPicks(t("creator.cantrips"),"initiateCantrips",spellChoices(magic,0,true),2,true),cards(t("creator.first_spell"),spellChoices(magic,1,true).map(s=>[s.id,spellName(s,true),""]),d().initiateSpell,id=>edit(x=>x.initiateSpell=id)));
  const goldID=d().edition==="2014"?"gold":d().classID==="fighter"?"c":"b";
  p.append(cards(t("creator.equipment"),[[goldID,t("creator.start_gold"),t("creator.gold_note")]],d().equipment,id=>edit(x=>x.equipment=id)));
  if(d().edition==="2014"&&d().equipment==="gold")p.append(input(t("creator.gold_faces",{count:d().classID==="fighter"?5:4}),d().goldFaces,(x,v)=>x.goldFaces=v));
  p.append(n("p",t("creator.equipment_limit"),"muted"));return p;
}
function personal(){const p=n("div","","stack");p.append(n("p",t("creator.optional"),"muted"));for(const field of ["biography","appearance","notes"]){const text=n("textarea");text.value=d().personal[field];text.disabled=blocked();text.oninput=()=>{edit(x=>x.personal[field]=text.value);refresh();};const gallery=a(n("div","","creator-gallery"),...photos[field].map((e,i)=>image(field,e,i)));p.append(label(t("creator."+field),text),gallery,uploader(field));}return p;}
function review(){const v=session.state.review,p=n("div","","stack");
  p.append(b(t("creator.preview"),async()=>{await assertOwner();await session.preview();},blocked()));
  if(v){p.append(row(n("span",t("sheet.hit_points")),n("strong",v.maximumHp)),n("h3",t("sheet.abilities")),n("p",STATS.map(k=>term("ability",k)+": "+v.abilities[k]).join(" · ")));
    if(v.ready){p.append(n("p",t("creator.ready")),b(t("creator.confirm"),async()=>{await assertOwner();await session.confirm();await uploadAll();},blocked()));}
    else{p.append(n("h3",t("creator.gaps")));for(const gap of v.gaps)p.append(n("p",gap.startsWith("equipment:")||gap.startsWith("equipment-pending:")?t("creator.gap_equipment"):t("creator.gap_"+gap.replaceAll("-","_"))));}
  }
  return p;
}
async function uploadAll(){
  const sheet=session.state.created;if(!sheet)return;
  if(!uploadQueue)uploadQueue=Object.entries(photos).flatMap(([section,entries])=>entries.map((entry,position)=>({section,position,...entry})));
  if(!uploadQueue.length){openSheet();return;}
  working=true;const e=epoch,activeMedia=media;try{
    await assertOwner();if(e!==epoch)return;
    if(activeMedia.state.pending){
      try{await activeMedia.retry();}catch(err){if(e===epoch&&activeMedia.state.lastReceipt)uploadIndex++;throw err;}
      if(e!==epoch)return;uploadIndex++;
    }
    if(activeMedia.state.id!==sheet.id||activeMedia.state.stale||!activeMedia.state.manifest)await activeMedia.load(sheet.id);
    for(;uploadIndex<uploadQueue.length;uploadIndex++){
      if(e!==epoch)return;
      const item=uploadQueue[uploadIndex];
      // Never replace a slot that another tab has filled after creation.
      if(activeMedia.state.manifest.assets.some(a=>a.section===item.section&&a.position===item.position))throw new APIError("stale");
      try{await activeMedia.put(item.section,item.position,item.file);}catch(err){if(e===epoch&&activeMedia.state.lastReceipt?.section===item.section&&activeMedia.state.lastReceipt?.position===item.position)uploadIndex++;throw err;}
    }
    if(e===epoch)openSheet();
  }finally{working=false;}
}
function openSheet(){leaving=true;const id=session.state.created.id;for(const section of Object.keys(photos))for(const e of photos[section])URL.revokeObjectURL(e.url);location.assign("/?character="+encodeURIComponent(id));}
function finished(){const p=panel(t("creator.created"),n("p",t("creator.photos_pending",{count:Math.max(0,(uploadQueue?.length??0)-uploadIndex)})));
  p.append(b(t("app.retry"),uploadAll,dispatching||working||media.state.busy));
  if(!media.state.pending&&!working&&!dispatching)p.append(b(t("creator.open_without_photos"),openSheet,false));return p;}
function render(){
  if(!loc)return;document.documentElement.lang=loc.locale;for(const e of document.querySelectorAll("[data-i18n]"))e.textContent=t(e.dataset.i18n);$("creator-language").value=loc.locale;
  $("leave").disabled=dispatching||working||session.state.busy||!!session.state.pending||!!media.state.pending;
  $("creator-feedback").textContent=error?errorText(error):working||session.state.busy?t("ui.busy"):session.state.pending?t("ui.pending"):"";
  const root=$("creator-root");root.replaceChildren();root.className="creator-root";root.dataset.step=String(step);
  if(!owner){root.append(n("p",t("ui.no_owner")));return;}
  if(session.state.created){root.append(finished());return;}
  if(session.state.pending){root.append(panel(t("ui.pending"),b(t("ui.retry_operation"),async()=>{await assertOwner();await session.retry();await uploadAll();},dispatching||session.state.busy)));return;}
  const nav=n("nav","","creator-steps");stages.forEach((key,i)=>nav.append(b(t(key),()=>go(i),blocked()||i>step&&!Array.from({length:i},(_,j)=>j).every(stageValid),step===i)));
  const body=[rules,identity,()=>cards(t("builder.class"),c().classes.map(k=>[k.id,className(k.id),"d"+k.hitDie]),d().classID,id=>edit(x=>{x.classID=id;resetClass(x);})),stats,classOptions,personal,review][step]();
  const back=b(t("app.back"),()=>go(step-1),blocked()||step===0),next=b(t("creator.next"),()=>go(step+1),blocked()||!stageValid(step)||step===6);next.id="creator-next";next.className="primary";
  const form=panel(t(stages[step]),body,row(back,n("small",(step+1)+"/7"),next));
  const sum=a(n("section","","panel creator-summary"),n("h2",t("creator.draft")),a(n("div","","creator-summary-body"),summaryPanel()));
  const mobile=a(n("details","","panel creator-mobile-summary"),n("summary",t("creator.draft")),a(n("div","","creator-summary-body"),summaryPanel()));
  root.append(nav,mobile,a(n("div","","creator-layout"),form,figure(),sum));
}
function revoke(){epoch++;owner="";for(const entries of Object.values(photos))for(const item of entries)URL.revokeObjectURL(item.url);for(const key of Object.keys(photos))photos[key]=[];session=createCreatorSession({fetcher:fetch.bind(window)});media=createMediaController({fetcher:fetch.bind(window)});step=0;wizard=null;uploadQueue=null;uploadIndex=0;render();}
$("leave").onclick=()=>{if(!$("leave").disabled)location.assign("/");};
$("creator-language").onchange=()=>{loc.setLocale($("creator-language").value);render();};
window.addEventListener("beforeunload",e=>{if(!leaving&&(session.state.pending||media.state.pending||session.state.created&&uploadQueue&&uploadIndex<uploadQueue.length)){e.preventDefault();e.returnValue="";}});
window.addEventListener("storage",e=>{if(e.key==="hb.media.session-change.v1")revoke();});
let channel;try{channel=new BroadcastChannel("hb.media.session-change.v1");channel.onmessage=revoke;}catch{}
document.addEventListener("visibilitychange",()=>{if(owner&&document.visibilityState==="visible")assertOwner().catch(()=>{});});
async function boot(){try{loc=createLocalizer(await loadBundles(fetch.bind(window),storage),{storage,languages:navigator.languages});const palette=paletteFor(readTheme(storage).id,readTheme(storage).custom);if(palette.valid){for(const [key,val] of Object.entries(palette.colors))document.documentElement.style.setProperty("--"+key,val);document.documentElement.dataset.theme=palette.dark?"dark":"light";}const me=await request(fetch,"/auth/me");owner=me.id||"";render();}catch(e){error=e;if(loc)render();else $("creator-feedback").textContent="Language resources unavailable / Языковые ресурсы недоступны";}}
boot();
