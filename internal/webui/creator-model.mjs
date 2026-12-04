import {APIError,integer,request,validID,decimal} from "./controller.mjs";

export const STATS=["str","dex","con","int","wis","cha"];
export const ARRAY=[15,14,13,12,10,8];
export const POINTS={8:0,9:1,10:2,11:3,12:4,13:5,14:7,15:9};
const invalid=()=>new APIError("invalid_request",400);
const list=v=>Array.isArray(v)?v:[];
export const blankCreator=()=>({
  edition:"",name:"",species:"",variant:"",background:"",originChoices:{},asi:{},
  classID:"",subclassID:"",method:"",scores:Object.fromEntries(STATS.map(k=>[k,""])),skills:[],expertise:[],toolExpertise:[],toolGrants:[],rogueLanguage:"",languages:[],originSkilled:[],
  style:"",mastery:[],spellPackages:[],cantrips:[],book:[],prepared:[],initiateAbility:"",initiateCantrips:[],initiateSpell:"",humanInitiateAbility:"",humanInitiateCantrips:[],humanInitiateSpell:"",
  equipment:"",goldFaces:"",gearChoice:"",legacyPicks:{},legacyPrayer:"",personal:{biography:"",appearance:"",notes:""}
});
export const selectedOrigins=(catalog,d)=>[d.species,d.variant,d.background].filter(Boolean).map(id=>catalog?.origins.find(o=>o.id===id)).filter(Boolean);
export const selectedClass=(catalog,d)=>catalog?.classes.find(c=>c.id===d.classID);
export function creatorSpellOptions(c,d){return [...list(c?.spells),...list(c?.spellPackages).filter(p=>list(d.spellPackages).includes(p.id)).flatMap(p=>list(p.spells))];}
export function originGrants(catalog,d){
  return selectedOrigins(catalog,d).flatMap(o=>[
    ...list(o.grants),
    ...list(o.choices).flatMap(g=>list(g.options).filter(p=>list(d.originChoices[o.id]?.[g.id]).includes(p.id)))
  ].map(grant=>({origin:o,grant})));
}
// Exclude languages already supplied by other choices or fixed origin grants.
export function originChoiceOptions(catalog,d,origin,group){
  const unique=g=>g.kind==="skill"||d.edition==="2014"&&g.kind==="language";
  const key=g=>g.kind+":"+g.target;
  const known=new Set();
  for(const o of selectedOrigins(catalog,d)){
    for(const g of list(o.grants))if(unique(g))known.add(key(g));
    for(const other of list(o.choices)){
      if(o.id===origin.id&&other.id===group.id)continue;
      for(const g of list(other.options))if(unique(g)&&list(d.originChoices[o.id]?.[other.id]).includes(g.id))known.add(key(g));
    }
  }
  return list(group.options).filter(g=>!unique(g)||!known.has(key(g)));
}
export function pruneOriginLanguages(catalog,d){
  const unique=g=>g.kind==="skill"||d.edition==="2014"&&g.kind==="language";
  const key=g=>g.kind+":"+g.target;
  const known=new Set(selectedOrigins(catalog,d).flatMap(o=>list(o.grants)).filter(unique).map(key));
  for(const o of selectedOrigins(catalog,d))for(const group of list(o.choices)){
    const picks=d.originChoices[o.id]?.[group.id];if(!Array.isArray(picks))continue;
    d.originChoices[o.id][group.id]=picks.filter(id=>{
      const g=list(group.options).find(x=>x.id===id);
      if(!g||!unique(g))return true;
      if(known.has(key(g)))return false;
      known.add(key(g));return true;
    });
  }
}
export const originSkilledCount=(catalog,d)=>d.edition==="2024"?3*originGrants(catalog,d).filter(x=>x.grant.kind==="feat"&&x.grant.target==="skilled").length:0;
const originSkillIDs=(catalog,d)=>originGrants(catalog,d).filter(x=>x.grant.kind==="skill").map(x=>x.grant.target);
export const fixedSkills=(catalog,d)=>[...new Set([...originSkillIDs(catalog,d),...(originSkilledCount(catalog,d)?list(d.originSkilled).filter(x=>x.startsWith("skill:")).map(x=>x.slice(6)):[])])];
export function originSkilledOptions(catalog,d){
  if(!originSkilledCount(catalog,d))return [];
  const alias={"smith-tools":"smiths-tools","brewer-supplies":"brewers-supplies","mason-tools":"masons-tools","calligrapher-supplies":"calligraphers-supplies","tinker-tools":"tinkers-tools"};
  const owned=new Set([...originSkillIDs(catalog,d),...list(d.skills)].map(id=>"skill:"+id));
  for(const {grant:g} of originGrants(catalog,d))if(g.kind==="tool")owned.add("tool:"+(alias[g.target]||g.target));
  for(const id of [...list(selectedClass(catalog,d)?.fixedTools),...list(d.toolGrants)])owned.add("tool:"+id);
  return list(catalog?.skilledTraining).filter(id=>!owned.has(id));
}
export function abilitySources(catalog,d,stat){
  return selectedOrigins(catalog,d).flatMap(o=>{
    const fixed=list(o.fixedAsi).filter(x=>x.stat===stat).map(x=>({origin:o,amount:x.amount}));
    for(const g of list(o.choices))for(const p of list(g.options))if(p.kind==="ability-increase"&&p.target===stat&&list(d.originChoices[o.id]?.[g.id]).includes(p.id))fixed.push({origin:o,amount:p.value});
    if(o.kind==="background"&&list(o.allowedAsi).includes(stat)&&Number(d.asi[stat]))fixed.push({origin:o,amount:Number(d.asi[stat])});
    return fixed;
  });
}
export function abilityTotal(catalog,d,stat){
  const base=d.scores[stat];if(base===""||base==null)return null;
  try{return integer(base,1,30)+abilitySources(catalog,d,stat).reduce((n,x)=>n+x.amount,0);}catch{return null;}
}
export function filterBySource(items,sourceID="",world="",catalog=null){
  const sources=new Map(list(catalog?.sources).map(source=>[source.id,source]));
  return list(items).filter(item=>(!sourceID||item.sourceId===sourceID)&&(!world||sources.get(item.sourceId)?.world===world));
}
export function catalogSources(catalog,items){
  const ids=new Set(list(items).map(item=>item.sourceId));
  return list(catalog?.sources).filter(source=>ids.has(source.id));
}
// UI grouping is separate from the website/provider and the rules profile.
// Multiple books in one source family can be selected as one pool.
export function catalogSourceGroups(catalog,items){
  const groups=new Map();
  for(const source of catalogSources(catalog,items)){
    const id=source.group||source.id;
    if(!groups.has(id))groups.set(id,{id,name:source.groupName||source.name,sources:[]});
    groups.get(id).sources.push(source);
  }
  return [...groups.values()];
}
export function filterByCatalogSelection(catalog,items,selection=""){
  if(!selection)return list(items);
  if(selection.startsWith("source:"))return filterBySource(items,selection.slice(7));
  if(selection.startsWith("group:")){
    const group=catalogSourceGroups(catalog,items).find(g=>g.id===selection.slice(6));
    const ids=new Set(list(group?.sources).map(s=>s.id));
    return list(items).filter(item=>ids.has(item.sourceId));
  }
  return [];
}
export function creatorStages(catalog,d){
  return ["creator.rules","builder.species",...(catalog?.origins.some(o=>o.kind==="variant"&&o.parent===d.species)?["builder.variant"]:[]),"builder.background","builder.class",...(list(selectedClass(catalog,d)?.firstSubclasses).length?["builder.subclass"]:[]),"creator.scores","creator.personal","creator.review"];
}
export function classMagicLimits(catalog,d){
  const m=selectedClass(catalog,d)?.classMagic;
  if(!m)return null;
  const total=abilityTotal(catalog,d,m.ability),values=Object.values(m.spellsByScore||{});
  return {cantrips:m.cantripLimit,spells:total===null?(values.length&&values.every(x=>x===values[0])?values[0]:null):m.spellsByScore[total]??null,known:m.known};
}
export function wizardLimits(catalog,d){
  const w=selectedClass(catalog,d)?.wizard;
  if(!w)return null;
  const total=abilityTotal(catalog,d,"int");
  const values=Object.values(w.preparedByIntelligence||{});
  return {cantrips:w.cantripLimit,book:w.bookLimit,prepared:total===null?(values.length&&values.every(x=>x===values[0])?values[0]:null):w.preparedByIntelligence[total]??null};
}
export const humanMagicList=(catalog,d)=>originGrants(catalog,d).find(x=>x.grant.kind==="feat"&&x.grant.target.startsWith("human-magic-initiate-"))?.grant.target.slice("human-magic-initiate-".length)||"";
export const magicList=(catalog,d)=>selectedOrigins(catalog,d).flatMap(o=>list(o.grants)).find(g=>g.kind==="feat"&&g.target.startsWith("magic-initiate-"))?.target.slice("magic-initiate-".length)||"";
export const pointCost=d=>STATS.reduce((n,k)=>n+(POINTS[d.scores[k]]??0),0);
export function scoresValid(d){
  try{
    if(!["manual","array","points","roll"].includes(d.method))return false;
    const scores=STATS.map(k=>integer(d.scores[k],1,30));
    if(d.method==="array"&&scores.slice().sort((a,b)=>a-b).join()!==ARRAY.slice().sort((a,b)=>a-b).join())return false;
    if(d.method==="points"&&(scores.some(v=>!Object.hasOwn(POINTS,v))||pointCost(d)>27))return false;
    if(d.method==="roll"&&scores.some(v=>v<3||v>18))return false;
    return true;
  }catch{return false;}
}
export function originValid(c,d){
  if(!c||!d.name.trim()||new TextEncoder().encode(d.name).length>512)return false;
  const species=c.origins.find(o=>o.id===d.species&&o.kind==="species");
  const variant=c.origins.find(o=>o.id===d.variant&&o.kind==="variant"&&o.parent===d.species);
  if(!species||species.requiresVariant&&!variant||d.variant&&!variant||!c.origins.some(o=>o.id===d.background&&o.kind==="background"))return false;
  for(const o of selectedOrigins(c,d))for(const g of list(o.choices)){
    const picks=list(d.originChoices[o.id]?.[g.id]);
    if(picks.length!==g.count||new Set(picks).size!==g.count||picks.some(x=>!originChoiceOptions(c,d,o,g).some(y=>y.id===x)))return false;
  }
  if(humanMagicList(c,d)&&humanMagicList(c,d)===magicList(c,d))return false;
  return true;
}
export function asiValid(c,d){
  const allowed=list(c?.origins.find(o=>o.id===d.background)?.allowedAsi);
  const a=Object.entries(d.asi).filter(([,v])=>Number(v)!==0);
  return allowed.length?a.every(([k,v])=>allowed.includes(k)&&[1,2].includes(Number(v)))&&a.reduce((n,[,v])=>n+Number(v),0)===3&&a.length>=2:a.length===0;
}
export function coreValid(c,d){
  const klass=selectedClass(c,d),subs=list(klass?.firstSubclasses);return originValid(c,d)&&!!klass&&(!subs.length?!d.subclassID:subs.includes(d.subclassID))&&scoresValid(d)&&asiValid(c,d);
}
export function creatorPayload(c,d,id){
  if(!validID(id)||!coreValid(c,d))throw invalid();
  const klass=selectedClass(c,d),profile=c.profile;
  if(d.skills.length>klass.skillCount||new Set(d.skills).size!==d.skills.length||d.skills.some(x=>!klass.skills.includes(x)||fixedSkills(c,d).includes(x)))throw invalid();
  const expertise=list(d.expertise),toolExpertise=list(d.toolExpertise),trained=[...fixedSkills(c,d),...d.skills];
  if(expertise.length+toolExpertise.length>(klass.expertiseCount||0)||new Set(expertise).size!==expertise.length||expertise.some(id=>!trained.includes(id))||new Set(toolExpertise).size!==toolExpertise.length||toolExpertise.some(id=>!list(klass.toolExpertiseOptions).includes(id)))throw invalid();
  const toolGrants=list(d.toolGrants);
  if(toolGrants.length>(klass.toolGrantCount||0)||new Set(toolGrants).size!==toolGrants.length||toolGrants.some(id=>!list(klass.toolGrantOptions).includes(id)))throw invalid();
  const packages=list(d.spellPackages);
  if(new Set(packages).size!==packages.length||packages.some(id=>!list(c.spellPackages).some(p=>p.id===id))||packages.length&&profile.editionId!=="2014")throw invalid();
  const choices={skills:d.skills.length?d.skills.slice():null,wizard:null};
  if(packages.length)choices.spellPackages=packages.slice();
  if(klass.classMagic||d.classID==="wizard"){
    const options=creatorSpellOptions(c,d).filter(s=>list(s.classes).includes(klass.id));
    if([...d.cantrips,...d.prepared,...d.book].some(id=>!options.some(s=>s.id===id)))throw invalid();
  }
  const skilled=list(d.originSkilled),limit=originSkilledCount(c,d),options=originSkilledOptions(c,d);
  if(skilled.length>limit||new Set(skilled).size!==skilled.length||skilled.some(id=>!options.includes(id)))throw invalid();
  if(skilled.length)choices.originSkilled=skilled.slice();
  if(d.languages.length)choices.languages=d.languages.slice();
  if(klass.classMagic)choices.classSpells=[{classId:klass.id,cantrips:d.cantrips.slice(),spells:d.prepared.slice()}];
  if(d.classID==="wizard")choices.wizard={catalogId:packages.length?"srd-stds-spells":"srd-spells",version:packages.length?"v1":c.wizardSpellVersion,cantrips:d.cantrips.length?d.cantrips.slice():null,
    book:d.book.length?d.book.map(spellId=>({spellId,classLevel:1})):null,prepared:d.prepared.length?d.prepared.slice():null};
  if(magicList(c,d)&&d.initiateAbility&&d.initiateCantrips.length===2&&d.initiateSpell)choices.magicInitiate={ability:d.initiateAbility,cantrips:d.initiateCantrips.slice(),spell:d.initiateSpell};
  if(humanMagicList(c,d)&&d.humanInitiateAbility&&list(d.humanInitiateCantrips).length===2&&d.humanInitiateSpell)choices.humanMagicInitiate={ability:d.humanInitiateAbility,cantrips:d.humanInitiateCantrips.slice(),spell:d.humanInitiateSpell};
  if(d.edition==="2014"&&d.equipment==="gold"){
    const faces=d.goldFaces.trim().split(/[ ,]+/);
    const count=klass.goldDice??(d.classID==="fighter"?5:4);
    if(faces.length===count&&faces.every(x=>/^[1-4]$/.test(x)))choices.equipment={classPackage:"gold",goldRolls:faces.map(Number)};
  }else if(d.edition==="2014"&&d.equipment==="standard"&&klass.legacyPackage){
    const picks={};
    for(const group of list(klass.legacyPackage.groups)){
      const value=d.legacyPicks[group.id];if(!value)continue;
      if(!list(group.options).some(o=>o.id===value&&(!o.requirement||o.requirement==="dwarf"&&d.species==="dwarf"||o.requirement==="life-domain"&&d.subclassID==="life-domain")))continue;
      picks[group.id]=value;
    }
    choices.equipment={classPackage:"standard",acolytePrayer:d.legacyPrayer,legacyPicks:picks};
  }else if(d.edition==="2024"){
    const pkg=list(klass.equipmentPackages).find(p=>p.id===d.equipment);
    if(pkg){const gearChoice=pkg.choiceKind==="monk-tool"?toolGrants[0]:d.gearChoice;if(gearChoice&&!list(pkg.options).some(o=>o.id===gearChoice))throw invalid();choices.equipment={classPackage:pkg.id,...(gearChoice?{gearChoice}:{})};}
    else if(d.equipment===(klass.goldPackage??(klass.id==="fighter"?"c":"b")))choices.equipment={classPackage:d.equipment};
  }
  const step={classId:d.classID,subclassId:d.subclassID||"",hpMode:"first",hpRaw:0,asi:null,featId:""};
  if(expertise.length)step.expertise=expertise.slice();
  if(toolExpertise.length)step.toolExpertise=toolExpertise.slice();
  if(d.rogueLanguage&&list(klass.rogueLanguageOptions).includes(d.rogueLanguage)&&!list(d.languages).includes(d.rogueLanguage))step.rogueLanguage=d.rogueLanguage;
  if(toolGrants.length)step.toolGrants=toolGrants.slice();
  if(d.style)step.fightingStyle=d.style;
  if(d.mastery.length)step.weaponMastery=d.mastery.slice();
  const originChoices={};
  for(const o of selectedOrigins(c,d))for(const g of list(o.choices)){
    if(!originChoices[o.id])originChoices[o.id]={};
    originChoices[o.id][g.id]=d.originChoices[o.id][g.id].slice();
  }
  const asi=Object.entries(d.asi).filter(([,v])=>Number(v)!==0).map(([stat,amount])=>({stat,amount:Number(amount)}));
  const personal={...d.personal};
  if(new TextEncoder().encode(Object.values(personal).join("")).length>8192)throw invalid();
  return {version:1,id,name:d.name.trim(),draft:{version:1,base:Object.fromEntries(STATS.map(k=>[k,integer(d.scores[k],1,30)])),
    origin:{version:1,selection:{catalogId:"srd-origin",catalogVersion:c.originVersion,profile,speciesId:d.species,variantId:d.variant,backgroundId:d.background,backgroundAsi:asi.length?asi:null,choices:originChoices}},
    progression:{profile,catalogId:"srd-progression",version:"v1",allowMulticlass:true,steps:[step]},choices},personal};
}
function catalogOK(c,edition){
  return c?.version===1&&c.profile?.systemId==="dnd5e"&&c.profile.editionId===edition&&c.profile.rulesetVersion==="v1"&&c.coverage==="starter_partial"&&
    ["origins","classes","skills","spells"].every(k=>Array.isArray(c[k]));
}
function checkCandidate(sheet,id,profile){
  if(sheet?.version!==1||sheet.id!==id||sheet.coverage!=="starter_partial"||sheet.profile?.editionId!==profile.editionId||sheet.profile?.systemId!==profile.systemId||
      sheet.profile?.rulesetVersion!==profile.rulesetVersion||!sheet.session?.hp||sheet.revision!=="1")throw new APIError("service_unavailable");
  return sheet;
}
export function createCreatorSession({fetcher,operationID=()=>crypto.randomUUID(),characterID=()=>crypto.randomUUID()}){
  const state={catalog:null,draft:blankCreator(),id:"",review:null,reviewBody:"",busy:false,pending:null,created:null};
  function idle(){if(state.busy||state.pending||state.created)throw new APIError(state.pending?"pending":"busy");}
  function invalidate(){state.review=null;state.reviewBody="";}
  async function chooseRules(edition){
    idle();if(!["2014","2024"].includes(edition))throw invalid();
    state.busy=true;invalidate();
    try{
      const c=await request(fetcher,"/api/v5/creator/catalog/"+edition);
      if(!catalogOK(c,edition))throw new APIError("service_unavailable");
      state.catalog=c;state.draft={...blankCreator(),edition};state.id="";
    }finally{state.busy=false;}
  }
  function change(fn){idle();fn(state.draft);invalidate();}
  async function preview(){
    idle();
    if(!state.id)state.id=characterID();
    const payload=creatorPayload(state.catalog,state.draft,state.id),body=JSON.stringify(payload);
    state.busy=true;invalidate();
    try{
      const v=await request(fetcher,"/api/v5/creator/preview",body);
      if(v?.version!==1||typeof v.ready!=="boolean"||!Array.isArray(v.gaps)||v.ready!==(v.gaps.length===0))throw new APIError("service_unavailable");
      decimal(v.maximumHp);
      if(v.ready)checkCandidate(v.candidate,state.id,state.catalog.profile);
      else if(v.candidate)throw new APIError("service_unavailable");
      state.review=v;state.reviewBody=body;
      return v;
    }finally{state.busy=false;}
  }
  async function send(){
    if(state.busy||!state.pending)throw invalid();
    state.busy=true;
    const p=state.pending;
    try{
      const sheet=checkCandidate(await request(fetcher,"/api/v5/creator/confirm",p.body),p.id,p.profile);
      state.created=sheet;state.pending=null;return sheet;
    }catch(error){
      // Authentication failure on a replay does not settle a previously
      // unknown outcome. Keep exact bytes until an authorized receipt arrives.
      if(!p.ambiguous&&error.status>=400&&error.status<500)state.pending=null;
      else p.ambiguous=true;
      throw error;
    }finally{state.busy=false;}
  }
  function confirm(){
    idle();
    const body=JSON.stringify(creatorPayload(state.catalog,state.draft,state.id));
    if(!state.review?.ready||state.reviewBody!==body)throw invalid();
    state.pending={id:state.id,profile:state.catalog.profile,body:JSON.stringify({...JSON.parse(body),operationId:operationID(),confirmed:true}),ambiguous:false};
    return send();
  }
  return {state,chooseRules,change,preview,confirm,retry:send};
}
