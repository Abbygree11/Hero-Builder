import {createLocalizer,loadBundles} from "/api/i18n/v1/client.mjs";
import {paletteFor,readTheme} from "./theme.mjs";
import {request,APIError,integer} from "./controller.mjs";
import {creatorSpellOptions,STATS,ARRAY,POINTS,pointCost,blankCreator,selectedOrigins,selectedClass,fixedSkills,originSkilledCount,originSkilledOptions,originGrants,originChoiceOptions,pruneOriginLanguages,abilitySources,abilityTotal,creatorStages,catalogSourceGroups,filterByCatalogSelection,wizardLimits,classMagicLimits,magicList,humanMagicList,originValid,coreValid,createCreatorSession} from "./creator-model.mjs";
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
const spellName=(s,origin=false)=>s.id.startsWith("stds-")?localized("stds-spells","v1","spell",s.id,s.name)+" · STDS":localized("srd-spells",origin?"v3":c().wizardSpellVersion,"spell",s.id,s.name);
const spellChoices=(klass,level,origin=false)=>list(origin?c().originSpells:creatorSpellOptions(c(),d())).filter(s=>s.level===level&&s.classes.includes(klass));
const stages=()=>creatorStages(c(),d());
let scrollStage=false;
const sourceFilters=new Map();
function b(text,fn,disabled=false,selected=false){const e=n("button",text);e.type="button";e.disabled=disabled;e.setAttribute("aria-pressed",String(selected));e.onclick=()=>run(fn);return e;}
function errorText(e){const key=e?.code||"service_unavailable";return t(key.startsWith("auth.")?key:["pending","busy","stale"].includes(key)?"ui."+key:"error."+key,{revision:e?.revision||"?"});}
async function run(fn){
  if(dispatching)return;
  dispatching=true;error=null;
  try{const result=fn();if(result&&typeof result.then==="function"){render();await result;}}
  catch(e){error=e;}
  finally{dispatching=false;render();if(scrollStage){scrollStage=false;document.querySelector(".creator-form")?.scrollIntoView({block:"start"});}}
}
async function assertOwner(){const me=await request(fetch,"/auth/me");if(!owner||me.id!==owner){revoke();throw new APIError("auth.required",401);}}
function edit(fn){session.change(fn);}
function refresh(){updateStats();const summary=summaryPanel();for(const e of document.querySelectorAll(".creator-summary-body"))e.replaceChildren(summary.cloneNode(true));const next=$("creator-next");if(next)next.disabled=blocked()||!stageValid(step);}
function input(title,value,onInput,type="text"){const e=n("input");e.type=type;e.value=value;e.disabled=blocked();e.oninput=()=>{try{edit(x=>onInput(x,e.value));refresh();}catch(err){error=err;}};return label(title,e);}
function select(title,value,options,fn){const e=n("select");e.disabled=blocked();for(const [id,text] of [["",t("creator.choose")],...options]){const o=n("option",text);o.value=id;e.append(o);}e.value=value;e.onchange=()=>run(()=>edit(x=>fn(x,e.value)));return label(title,e);}
function sourcePicker(parent,key,items,selectedID){
  const groups=catalogSourceGroups(c(),items),choices=new Set([""]);
  const picker=n("select");picker.disabled=blocked();picker.setAttribute("aria-label",t("creator.source"));
  function option(container,value,title){const o=n("option",title);o.value=value;choices.add(value);container.append(o);}
  option(picker,"",t("creator.source_all"));
  for(const group of groups){
    const name=group.id==="core"?t("creator.source_core"):group.name;
    option(picker,"group:"+group.id,name);
    const section=n("optgroup");section.label=name;
    for(const s of group.sources)option(section,"source:"+s.id,s.name);
    picker.append(section);
  }
  const old=sourceFilters.get(key)||"",current=choices.has(old)?old:"";
  picker.value=current;picker.onchange=()=>run(()=>sourceFilters.set(key,picker.value));
  parent.append(label(t("creator.source"),picker));
  const visible=filterByCatalogSelection(c(),items,current);
  if(!visible.length)parent.append(n("p",t("creator.source_empty"),"muted"));
  if(selectedID&&!visible.some(o=>o.id===selectedID))parent.append(n("p",t("creator.source_selection_retained"),"muted"));
  return visible;
}
function sourceName(item){return list(c()?.sources).find(s=>s.id===item.sourceId)?.name||"";}
function cards(title,items,value,fn){const g=n("div","","creator-options");for(const [id,text,desc] of items){const button=b("",()=>fn(id),blocked(),value===id);button.dataset.choice=id;button.append(n("strong",text));if(desc)button.append(n("small",desc));g.append(button);}return a(n("div","","stack"),n("h3",title),g);}
function checks(title,items,selected,limit,fn){const g=n("div","","creator-choice-list");g.append(n("h3",title+" · "+selected.length+"/"+limit));for(const [id,text] of items){const box=n("input");box.type="checkbox";box.value=id;box.checked=selected.includes(id);box.disabled=blocked()||(!box.checked&&selected.length>=limit);box.onchange=()=>run(()=>edit(x=>fn(x,box.checked?[...selected,id]:selected.filter(v=>v!==id))));g.append(a(n("label"),box,n("span",text)));}return g;}
function resetClass(x){Object.assign(x,{subclassID:"",skills:[],expertise:[],toolExpertise:[],toolGrants:[],rogueLanguage:"",originSkilled:[],style:"",mastery:[],cantrips:[],book:[],prepared:[],equipment:"",goldFaces:"",gearChoice:"",legacyPicks:{},legacyPrayer:""});wizard=null;}
function selectOrigin(key,id){edit(x=>{
  if(x[key]===id)return;
  delete x.originChoices[x[key]];
  x[key]=id;x.originSkilled=[];
  if(key==="species"){delete x.originChoices[x.variant];x.variant="";x.humanInitiateAbility="";x.humanInitiateCantrips=[];x.humanInitiateSpell="";}
  if(key==="background"){x.asi={};x.initiateAbility="";x.initiateCantrips=[];x.initiateSpell="";}
  pruneOriginLanguages(c(),x);
  x.skills=x.skills.filter(skill=>!fixedSkills(c(),x).includes(skill));x.expertise=list(x.expertise).filter(id=>fixedSkills(c(),x).includes(id)||x.skills.includes(id));
  x.prepared=[];wizard=null;
});}
function stageValid(i){return i===0?!!c():!!c();}
async function go(i){
  const keys=stages();if(i<0||i>=keys.length||!c()&&i>0)return;
  step=i;scrollStage=true;
  if(keys[step]==="creator.review"&&coreValid(c(),d())){await assertOwner();await session.preview();}
}
const signed=v=>(v>=0?"+":"")+v;
function grantTitle(g){return g.kind==="ability-increase"?term("ability",g.target)+" "+signed(g.value):term(g.kind,g.target,g.target);}
function grantDetail(g){const detail=loc.content(c().profile,"hb-sheet-terms","v1",g.kind,g.target,"description","");return [t("creator.grant_"+g.kind),g.kind==="spell"?t("creator.manual_origin_spell"):"",g.value&&g.kind!=="ability-increase"?String(g.value):"",detail].filter(Boolean).join(" · ");}
function gainCard(title,description=""){return a(n("div","","creator-gain"),n("strong",title),n("small",description));}
function originGains(o){
  return [...list(o.fixedAsi).map(x=>gainCard(term("ability",x.stat),signed(x.amount))),
    ...list(o.grants).map(g=>gainCard(grantTitle(g),grantDetail(g)))];
}
function summaryPanel(){const p=n("div","","stack");let count=0;function line(title,v){if(v===""||v==null||Array.isArray(v)&&!v.length)return;p.append(a(n("div","","creator-line"),n("small",title),n("strong",Array.isArray(v)?v.join(", "):v)));count++;}
  line(t("creator.rules"),d().edition?"D&D 5e · "+d().edition:"");line(t("builder.name"),d().name.trim());
  for(const o of selectedOrigins(c(),d()))line(t("builder."+o.kind),originName(o));
  line(t("builder.class"),className(d().classID));
  for(const k of STATS){const total=abilityTotal(c(),d(),k);line(term("ability",k),total===null?"":String(total));}
  for(const {origin,grant} of originGrants(c(),d()))line(originName(origin),grantTitle(grant));
  for(const id of list(selectedClass(c(),d())?.features))line(className(d().classID),localized("srd-progression","v1","feature",id));
  line(t("sheet.skills"),[...new Set([...fixedSkills(c(),d()),...d().skills])].map(x=>term("skill",x)));
  if(!count)p.append(n("p",t("creator.empty"),"muted"));return p;
}
function createSilhouette(){const s=document.createElementNS("http://www.w3.org/2000/svg","svg");s.setAttribute("viewBox","0 0 160 210");s.setAttribute("aria-hidden","true");for(const [tag,attrs] of [["circle",{cx:80,cy:48,r:30}],["path",{d:"M36 110Q80 82 124 110L146 199H14Z"}]]){const e=document.createElementNS(s.namespaceURI,tag);for(const [k,v] of Object.entries(attrs))e.setAttribute(k,String(v));e.setAttribute("fill","currentColor");e.setAttribute("opacity",".45");s.append(e);}return s;}
function acceptFiles(section,files){let max=section==="portrait"?1:4;for(const f of files){if(f.size<1||f.size>MAX_IMAGE_BYTES||!["image/png","image/jpeg"].includes(f.type)){error=new APIError("invalid_request",400);continue;}if(section==="portrait"&&photos.portrait.length){URL.revokeObjectURL(photos.portrait[0].url);photos.portrait=[];}if(photos[section].length>=max)break;photos[section].push({file:f,url:URL.createObjectURL(f)});}}
function uploader(section){const f=n("input");f.type="file";f.dataset.section=section;f.accept="image/png,image/jpeg";f.multiple=section!=="portrait";f.disabled=blocked()||section!=="portrait"&&photos[section].length>=4;f.onchange=()=>{acceptFiles(section,f.files);render();};return label(t("creator.add_images"),f);}
function removePhoto(section,index){URL.revokeObjectURL(photos[section][index].url);photos[section].splice(index,1);}
function image(section,entry,index){const img=n("img");img.src=entry.url;img.alt=t("creator.image",{count:index+1});const remove=b("×",()=>removePhoto(section,index),blocked());remove.setAttribute("aria-label",t("creator.remove_image",{count:index+1}));return a(n("div","","creator-image"),img,remove);}
function figure(){const p=panel(t("creator.appearance"));p.classList.add("creator-figure");const frame=n("div","","creator-silhouette");if(photos.portrait.length){const img=n("img");img.src=photos.portrait[0].url;img.alt=t("creator.appearance");frame.append(img);}else frame.append(createSilhouette());p.append(frame,uploader("portrait"));if(photos.portrait.length)p.append(b(t("ui.remove_portrait"),()=>removePhoto("portrait",0),blocked()));return p;}
function rules(){return cards(t("creator.rules"),["2014","2024"].map(e=>[e,"D&D 5e · "+e,t("creator.rules_hint")]),d().edition,async e=>{await assertOwner();if(d().edition!==e){await session.chooseRules(e);wizard=null;sourceFilters.clear();}});}
function originStage(kind){
  const p=n("div","","stack"),defs=c().origins;
  const key={species:"species",variant:"variant",background:"background"}[kind];
  const options=defs.filter(o=>o.kind===kind&&(kind!=="variant"||o.parent===d().species));
  if(kind==="species")p.append(input(t("builder.name"),d().name,(x,v)=>x.name=v));
  const visible=sourcePicker(p,kind,options,d()[key]);
  p.append(cards(t("builder."+kind),visible.map(o=>[o.id,originName(o),[sourceName(o),...list(o.fixedAsi).map(x=>term("ability",x.stat)+" "+signed(x.amount)).concat(list(o.grants).map(grantTitle))].flat().filter(Boolean).join(" · ")]),d()[key],id=>selectOrigin(key,id)));
  const o=options.find(o=>o.id===d()[key]);
  if(o){
    p.append(n("h3",t("creator.received")),...originGains(o));
    for(const group of list(o.choices)){
      const names=originChoiceOptions(c(),d(),o,group).map(g=>[g.id,g.kind==="feature"&&group.id==="equipment"?t("creator.origin_equipment_"+g.id):grantTitle(g)]);
      p.append(checks(originName(o)+" · "+t("creator.group_"+group.id),names,list(d().originChoices[o.id]?.[group.id]),group.count,(x,v)=>{
        x.originChoices[o.id]??={};x.originChoices[o.id][group.id]=v;x.originSkilled=[];if(group.id==="origin-feat"){x.humanInitiateAbility="";x.humanInitiateCantrips=[];x.humanInitiateSpell="";}pruneOriginLanguages(c(),x);x.skills=x.skills.filter(skill=>!fixedSkills(c(),x).includes(skill));x.expertise=list(x.expertise).filter(id=>fixedSkills(c(),x).includes(id)||x.skills.includes(id));x.prepared=[];
      }));
      for(const g of list(group.options).filter(g=>list(d().originChoices[o.id]?.[group.id]).includes(g.id)))p.append(gainCard(grantTitle(g),grantDetail(g)));
    }
    const allowed=list(o.allowedAsi);
    if(allowed.length){
      p.append(n("h3",t("creator.origin_asi")));
      for(const k of allowed)p.append(select(term("ability",k),String(d().asi[k]??""),[["1","+1"],["2","+2"]],(x,v)=>{x.asi[k]=v;x.prepared=[];}));
    }
    if(kind==="species"&&humanMagicList(c(),d())){
      const magic=humanMagicList(c(),d());
      p.append(n("h3",t("creator.magic_initiate")),cards(t("creator.spell_ability"),["int","wis","cha"].map(k=>[k,term("ability",k),""]),d().humanInitiateAbility,k=>edit(x=>x.humanInitiateAbility=k)),spellPicks(t("creator.cantrips"),"humanInitiateCantrips",spellChoices(magic,0),2),cards(t("creator.first_spell"),spellChoices(magic,1).map(s=>[s.id,spellName(s),""]),d().humanInitiateSpell,id=>edit(x=>x.humanInitiateSpell=id)));
    }
    if(kind==="background"){
      const magic=magicList(c(),d());
      if(magic)p.append(n("h3",t("creator.magic_initiate")),cards(t("creator.spell_ability"),["int","wis","cha"].map(k=>[k,term("ability",k),""]),d().initiateAbility,k=>edit(x=>x.initiateAbility=k)),spellPicks(t("creator.cantrips"),"initiateCantrips",spellChoices(magic,0,true),2,true),cards(t("creator.first_spell"),spellChoices(magic,1,true).map(s=>[s.id,spellName(s,true),""]),d().initiateSpell,id=>edit(x=>x.initiateSpell=id)));
    }
  }
  if(kind==="species"&&d().edition==="2024")p.append(checks(t("ui.language_group"),list(c().languages).map(id=>[id,term("language",id)]),d().languages,2,(x,v)=>x.languages=v));
  return p;
}
function updateStats(){
  if(!c())return;
  for(const card of document.querySelectorAll("[data-creator-stat]")){
    const k=card.dataset.creatorStat,total=abilityTotal(c(),d(),k),mod=total===null?null:Math.floor((total-10)/2);
    card.querySelector(".creator-stat-total").textContent=total===null?"—":String(total);
    card.querySelector(".creator-stat-mod").textContent=mod===null?"—":signed(mod);
    for(const line of card.querySelectorAll("[data-creator-skill]")){
      const id=line.dataset.creatorSkill,trained=fixedSkills(c(),d()).includes(id)||d().skills.includes(id),eligible=list(selectedClass(c(),d())?.skills).includes(id);
      line.querySelector(".creator-skill-value").textContent=mod===null?"—":trained?signed(mod+(list(d().expertise).includes(id)?4:2)):eligible&&d().skills.length<(selectedClass(c(),d())?.skillCount??0)?signed(mod)+" → "+signed(mod+2):signed(mod);
    }
  }
}
function stats(){
  const p=n("div","","stack"),klass=selectedClass(c(),d());
  p.append(cards(t("creator.score_method"),["manual","array","points","roll"].map(x=>[x,t("creator.method_"+x),""]),d().method,id=>edit(x=>{x.method=id;x.scores=Object.fromEntries(STATS.map(k=>[k,""]));if(x.edition==="2014")x.prepared=[];wizard=null;})));
  if(d().method==="points")p.append(n("p",t("creator.point_budget",{value:pointCost(d())})));
  if(d().method==="roll")p.append(n("p",t("creator.roll_hint"),"muted"));
  if(d().method){
    const skilled=originSkilledCount(c(),d());
    if(skilled)p.append(checks(t("ui.feat_training"),originSkilledOptions(c(),d()).map(key=>{const [kind,id]=key.split(":");return [key,term(kind,id,id)];}),list(d().originSkilled),skilled,(x,v)=>{x.originSkilled=v;x.expertise=list(x.expertise).filter(id=>fixedSkills(c(),x).includes(id)||x.skills.includes(id));}));
    const grid=n("div","","creator-stat-grid"),fixed=fixedSkills(c(),d());
    for(const k of STATS){
      let field;
      if(d().method==="array"||d().method==="points"){
        const nums=d().method==="array"?ARRAY:Object.keys(POINTS).map(Number);
        field=select(term("ability",k),String(d().scores[k]),nums.filter(v=>d().method!=="array"||!STATS.some(other=>other!==k&&Number(d().scores[other])===v)).map(v=>[String(v),String(v)]),(x,v)=>{x.scores[k]=v;if(x.edition==="2014")x.prepared=[];wizard=null;});
      }else field=input(term("ability",k),d().scores[k],(x,v)=>{x.scores[k]=v;if(x.edition==="2014")x.prepared=[];wizard=null;},"number");
      const card=a(n("section","","creator-stat"),a(n("div","","creator-stat-head"),field,a(n("div","","creator-stat-result"),n("small",t("creator.total")),n("strong","—","creator-stat-total")),a(n("div","","creator-stat-bubble"),n("strong","—","creator-stat-mod"))));
      card.dataset.creatorStat=k;
      for(const source of abilitySources(c(),d(),k))card.append(n("small",originName(source.origin)+" "+signed(source.amount)));
      const skills=a(n("div","","creator-stat-skills"),n("small",t("sheet.skills")));
      for(const skill of c().skills.filter(s=>s.stat===k)){
        const check=n("input"),given=fixed.includes(skill.id),eligible=list(klass?.skills).includes(skill.id),chosen=d().skills.includes(skill.id);
        check.type="checkbox";check.value=skill.id;check.checked=given||chosen;check.disabled=blocked()||given||!eligible||(!chosen&&d().skills.length>=klass.skillCount);
        check.onchange=()=>run(()=>edit(x=>{if(check.checked&&x.skills.length>=klass.skillCount)return;x.skills=check.checked?[...x.skills,skill.id]:x.skills.filter(v=>v!==skill.id);x.expertise=list(x.expertise).filter(id=>fixedSkills(c(),x).includes(id)||x.skills.includes(id));}));
        const sources=originGrants(c(),d()).filter(x=>x.grant.kind==="skill"&&x.grant.target===skill.id).map(x=>originName(x.origin));
        const text=given?(sources.join(", ")||t("ui.feat_training")):chosen?className(d().classID):!eligible?t("creator.skill_unavailable"):d().skills.length>=klass.skillCount?t("creator.skill_limit"):t("creator.skill_available");
        const line=a(n("label","","creator-skill-line"),check,a(n("span"),n("strong",term("skill",skill.id)),n("small",text)),n("strong","—","creator-skill-value"));
        line.dataset.creatorSkill=skill.id;skills.append(line);
      }
      card.append(skills);grid.append(card);
    }
    p.append(n("h3",t("sheet.skills")+" · "+d().skills.length+"/"+(klass?.skillCount??0)),grid);
    if(list(klass?.rogueLanguageOptions).length)p.append(select(t("ui.rogue_language"),d().rogueLanguage||"",list(klass.rogueLanguageOptions).filter(id=>id!=="common"&&!list(d().languages).includes(id)).map(id=>[id,term("language",id,id)]),(x,v)=>x.rogueLanguage=v));
    if(klass?.expertiseCount){const options=[...new Set([...fixed,...d().skills])].map(id=>[id,term("skill",id)]);for(const id of list(klass.toolExpertiseOptions))options.push(["tool:"+id,term("tool",id,id)]);p.append(checks(t("ui.expertise"),options,[...list(d().expertise),...list(d().toolExpertise).map(id=>"tool:"+id)],klass.expertiseCount,(x,v)=>{x.expertise=v.filter(id=>!id.startsWith("tool:"));x.toolExpertise=v.filter(id=>id.startsWith("tool:")).map(id=>id.slice(5));}));}
  }
  if(d().edition==="2014"&&(d().classID==="wizard"||selectedClass(c(),d())?.classMagic&&!selectedClass(c(),d()).classMagic.known))p.append(n("p",t("creator.preparation_hint"),"muted"));
  return p;
}
function spellPicks(title,key,options,limit,origin=false){return checks(title,options.map(s=>[s.id,spellName(s,origin)]),d()[key],limit,(x,v)=>{x[key]=v;if(key==="book")x.prepared=x.prepared.filter(id=>v.includes(id));});}
function nodePackageChoices(packages){
  const p=n("div","","stack");
  p.append(n("p",t("creator.spell_package_hint"),"muted"),checks(t("creator.spell_packages"),packages.map(pkg=>[pkg.id,pkg.source.name+" · "+pkg.source.license]),list(d().spellPackages),packages.length,(x,v)=>{x.spellPackages=v;const ids=new Set(creatorSpellOptions(c(),x).map(s=>s.id));for(const key of ["cantrips","book","prepared"])x[key]=list(x[key]).filter(id=>ids.has(id));}));
  return p;
}
function classOptions(){
  const p=n("div","","stack"),klass=selectedClass(c(),d());
  const visible=sourcePicker(p,"class",c().classes,d().classID);
  p.append(cards(t("builder.class"),visible.map(k=>[k.id,className(k.id),["d"+k.hitDie,sourceName(k)].filter(Boolean).join(" · ")]),d().classID,id=>edit(x=>{if(x.classID!==id){x.classID=id;resetClass(x);}})));
  if(!klass)return p;
  const spellPackages=list(c().spellPackages);
  if(spellPackages.length)p.append(nodePackageChoices(spellPackages));
  if(klass.toolGrantCount)p.append(checks(t("ui.class_tool_training"),list(klass.toolGrantOptions).map(id=>[id,term("tool",id,id)]),list(d().toolGrants),klass.toolGrantCount,(x,v)=>{x.toolGrants=v;x.originSkilled=list(x.originSkilled).filter(id=>!v.some(tool=>id==="tool:"+tool));if(x.classID==="monk")x.gearChoice=v[0]||"";}));
  if(klass.manual)p.append(n("p",t("creator.manual_class"),"muted"));
  p.append(n("h3",t("creator.received")),gainCard(t("sheet.hit_points"),"d"+klass.hitDie),...list(klass.features).map(id=>gainCard(localized("srd-progression","v1","feature",id),t("creator.first_level"))));
  if(list(klass.styles).length)p.append(gainCard(t("creator.style"),t("creator.choose")),cards(t("creator.style"),klass.styles.map(id=>[id,localized("srd-progression","v1","style",id),""]),d().style,id=>edit(x=>x.style=id)));
  if(klass.masteryCount)p.append(gainCard(t("creator.mastery"),String(klass.masteryCount)),checks(t("creator.mastery"),list(c().masteryWeapons).filter(w=>list(klass.masteryOptions).includes(w.id)).map(w=>[w.id,localized("srd-weapons","v1","weapon",w.id,w.name)+" · "+term("mastery",w.mastery)]),d().mastery,klass.masteryCount,(x,v)=>x.mastery=v));
  const limits=wizardLimits(c(),d());
  if(limits){
    p.append(spellPicks(t("creator.cantrips"),"cantrips",spellChoices("wizard",0),limits.cantrips),spellPicks(t("creator.spellbook"),"book",spellChoices("wizard",1),limits.book));
    if(limits.prepared===null)p.append(n("p",t("creator.preparation_hint"),"muted"));
    else p.append(spellPicks(t("creator.prepared"),"prepared",spellChoices("wizard",1).filter(s=>d().book.includes(s.id)),limits.prepared));
  }
  const ordinary=classMagicLimits(c(),d());
  if(ordinary){
    if(ordinary.cantrips)p.append(spellPicks(t("creator.cantrips"),"cantrips",spellChoices(klass.id,0),ordinary.cantrips));
    if(ordinary.spells===null)p.append(n("p",t("creator.preparation_hint"),"muted"));
    else p.append(spellPicks(t(ordinary.known?"creator.known_spells":"creator.prepared"),"prepared",spellChoices(klass.id,1),ordinary.spells));
  }
  const goldID=klass.goldPackage??(d().edition==="2014"?"gold":d().classID==="fighter"?"c":"b");
  const packages=list(klass.equipmentPackages),legacy=klass.legacyPackage;
  const packageLabel=item=>localized(item.catalogId,"v1",item.catalogId==="srd-weapons"?"weapon":"item",item.id,item.name)+(item.quantity>1?" × "+item.quantity:"");
  p.append(cards(t("creator.equipment"),[...(legacy&&d().background==="acolyte"?[["standard",t("creator.standard_equipment"),list(legacy.fixed).map(packageLabel).join(" · ")]]:[]),...packages.map(pkg=>[pkg.id,t("creator.equipment_package",{id:pkg.id.toUpperCase()}),[...list(pkg.items).map(packageLabel),pkg.options?.length?t("creator.equipment_choice"):"",String(pkg.goldGp)+" GP"].filter(Boolean).join(" · ")]),[goldID,t("creator.start_gold"),d().edition==="2024"?String(klass.goldGp??0)+" GP":t("creator.gold_note")]],d().equipment,id=>edit(x=>{x.equipment=id;x.gearChoice="";x.legacyPicks={};x.legacyPrayer="";})));
  const selectedPackage=packages.find(pkg=>pkg.id===d().equipment);
  if(selectedPackage?.choiceKind==="monk-tool")p.append(gainCard(t("creator.monk_tool_choice"),list(d().toolGrants).map(id=>term("tool",id,id)).join(", ")||t("creator.choose")));else if(selectedPackage?.options?.length)p.append(select(t("creator.equipment_choice"),d().gearChoice,selectedPackage.options.map(item=>[item.id,packageLabel(item)]),(x,v)=>x.gearChoice=v));
  if(legacy&&d().equipment==="standard"){
    p.append(select(t("creator.prayer_choice"),d().legacyPrayer,[["book",t("creator.prayer_book")],["wheel",t("creator.prayer_wheel")]],(x,v)=>x.legacyPrayer=v));
    for(const group of list(legacy.groups)){
      const opts=list(group.options).filter(o=>!o.requirement||o.requirement==="dwarf"&&d().species==="dwarf"||o.requirement==="life-domain"&&d().subclassID==="life-domain");
      p.append(select(t("creator.equipment_group_"+group.id),d().legacyPicks[group.id]||"",opts.map(o=>[o.id,list(o.items).map(packageLabel).join(" + ")]),(x,v)=>{if(v)x.legacyPicks[group.id]=v;else delete x.legacyPicks[group.id];}));
    }
  }
  if(d().edition==="2014"&&d().equipment==="gold")p.append(input(t("creator.gold_faces",{count:klass.goldDice??(d().classID==="fighter"?5:4)}),d().goldFaces,(x,v)=>x.goldFaces=v));
  return p;
}
function subclassStage(){
  const p=n("div","","stack"),klass=selectedClass(c(),d());
  const items=list(klass?.firstSubclasses).map(id=>({id,sourceId:klass.sourceId}));
  const visible=sourcePicker(p,"subclass",items,d().subclassID);
  p.append(cards(t("builder.subclass"),visible.map(x=>[x.id,localized("srd-progression","v1","subclass",x.id),sourceName(x)]),d().subclassID,id=>edit(x=>x.subclassID=id)));
  if(d().subclassID)p.append(...list(klass?.firstSubclassFeatures?.[d().subclassID]).map(id=>gainCard(localized("srd-progression","v1","feature",id),t("creator.first_level"))));
  if(klass?.manual)p.append(n("p",t("creator.manual_class"),"muted"));
  return p;
}
function personal(){const p=n("div","","stack");p.append(n("p",t("creator.optional"),"muted"));for(const field of ["biography","appearance","notes"]){const text=n("textarea");text.value=d().personal[field];text.disabled=blocked();text.oninput=()=>{edit(x=>x.personal[field]=text.value);refresh();};const gallery=a(n("div","","creator-gallery"),...photos[field].map((e,i)=>image(field,e,i)));p.append(label(t("creator."+field),text),gallery,uploader(field));}return p;}
function review(){const v=session.state.review,p=n("div","","stack");
  p.append(b(t("creator.preview"),async()=>{await assertOwner();await session.preview();},blocked()||!coreValid(c(),d())));
  if(!coreValid(c(),d()))p.append(n("p",t("creator.incomplete_core"),"muted"));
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
  const keys=stages(),key=keys[step];
  const nav=n("nav","","creator-steps");keys.forEach((k,i)=>nav.append(b(t(k),()=>go(i),blocked()||!c()&&i>0,step===i)));
  const body=key==="creator.rules"?rules():key==="builder.species"?originStage("species"):key==="builder.variant"?originStage("variant"):key==="builder.background"?originStage("background"):key==="builder.class"?classOptions():key==="builder.subclass"?subclassStage():key==="creator.scores"?stats():key==="creator.personal"?personal():review();
  const back=b(t("app.back"),()=>go(step-1),blocked()||step===0),next=b(t("creator.next"),()=>go(step+1),blocked()||!stageValid(step)||step===keys.length-1);next.id="creator-next";next.className="primary";
  const form=panel(t(key),body,row(back,n("small",(step+1)+"/"+keys.length),next));
  const sum=a(n("section","","panel creator-summary"),n("h2",t("creator.draft")),a(n("div","","creator-summary-body"),summaryPanel()));
  const mobile=a(n("details","","panel creator-mobile-summary"),n("summary",t("creator.draft")),a(n("div","","creator-summary-body"),summaryPanel()));
  root.append(nav,mobile,a(n("div","","creator-layout"),form,figure(),sum));updateStats();
}
function revoke(){epoch++;owner="";for(const entries of Object.values(photos))for(const item of entries)URL.revokeObjectURL(item.url);for(const key of Object.keys(photos))photos[key]=[];session=createCreatorSession({fetcher:fetch.bind(window)});media=createMediaController({fetcher:fetch.bind(window)});step=0;wizard=null;sourceFilters.clear();uploadQueue=null;uploadIndex=0;render();}
$("leave").onclick=()=>{if(!$("leave").disabled)location.assign("/");};
$("creator-language").onchange=()=>{loc.setLocale($("creator-language").value);render();};
window.addEventListener("beforeunload",e=>{if(!leaving&&(session.state.pending||media.state.pending||session.state.created&&uploadQueue&&uploadIndex<uploadQueue.length)){e.preventDefault();e.returnValue="";}});
window.addEventListener("storage",e=>{if(e.key==="hb.media.session-change.v1")revoke();});
let channel;try{channel=new BroadcastChannel("hb.media.session-change.v1");channel.onmessage=revoke;}catch{}
document.addEventListener("visibilitychange",()=>{if(owner&&document.visibilityState==="visible")assertOwner().catch(()=>{});});
async function boot(){try{loc=createLocalizer(await loadBundles(fetch.bind(window),storage),{storage,languages:navigator.languages});const palette=paletteFor(readTheme(storage).id,readTheme(storage).custom);if(palette.valid){for(const [key,val] of Object.entries(palette.colors))document.documentElement.style.setProperty("--"+key,val);document.documentElement.dataset.theme=palette.dark?"dark":"light";}const me=await request(fetch,"/auth/me");owner=me.id||"";render();}catch(e){error=e;if(loc)render();else $("creator-feedback").textContent="Language resources unavailable / Языковые ресурсы недоступны";}}
boot();
