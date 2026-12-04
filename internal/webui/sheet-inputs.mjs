import {APIError, decimal, integer, parseFaces, nextSequence} from "./controller.mjs";

const invalid=()=>{throw new APIError("invalid_request",400);};
const list=value=>Array.isArray(value)?value:[];
const nat=value=>BigInt(decimal(String(value)));
const get=(form,name)=>String(form.get(name)??"");
export const canBookkeep=s=>s.turn.mode==="untracked"&&s.conditions.status==="active";
export function acquisitionPayload(s,index,quantity,totalCp) {
  const item=list(s.acquisitions)[integer(index,0,list(s.acquisitions).length-1)];
  if(!item||!canBookkeep(s))invalid();
  const n=nat(quantity), price=nat(totalCp);
  if(n<1n||(!item.stackable&&n!==1n)||price>nat(s.coinsCp))invalid();
  return {confirmed:true,catalogId:item.catalogId,itemId:item.id,quantity:String(n),totalCp:String(price)};
}
export function removalPayload(s,id,quantity) {
  const item=list(s.items).find(i=>i.id===id), n=nat(quantity);
  if(!canBookkeep(s)||!item||n<1n||n>nat(item.quantity))invalid();
  return {confirmed:true,instanceId:id,quantity:String(n)};
}
export function equipmentPayload(s,armorId,shieldId) {
  if(!canBookkeep(s))invalid();
  if(armorId&&!list(s.items).some(i=>i.id===armorId&&i.details.kind==="armor"))invalid();
  if(shieldId&&!list(s.items).some(i=>i.id===shieldId&&i.details.kind==="shield"))invalid();
  return {confirmed:true,armorId,shieldId};
}
export function sorcerousRestorationAmount(s,event){
  if(event!=="short_rest"||s.profile.editionId!=="2024")return 0;
  const pools=list(s.session.resources);
  const daily=pools.find(x=>x.pool.definition.id==="class:sorcerer:sorcerous-restoration")?.pool.state;
  const points=pools.find(x=>x.pool.definition.id==="class:sorcerer:sorcery-points")?.pool.state;
  const level=Number(list(s.classes).find(c=>c.id==="sorcerer")?.level||0);
  if(level<5||!daily||nat(daily.remaining)===0n||!points)return 0;
  return Math.min(Math.floor(level/2),Number(nat(points.capacity)-nat(points.remaining)));
}
export function restFields(s,event) {
  if(!["short_rest","long_rest"].includes(event)||!canBookkeep(s))invalid();
  const dice=list(s.session.hitDice), result={dice:[],recovery:[],allocation:[]};
  if(event==="short_rest")result.dice=dice.filter(d=>nat(d.pool.state.remaining)>0n);
  if(event==="long_rest"&&s.profile.editionId==="2014"){
    result.allocation=dice.filter(d=>nat(d.pool.state.remaining)<nat(d.pool.state.capacity));
  }
  for(const entry of list(s.session.resources)){
    if(nat(entry.pool.state.remaining)===nat(entry.pool.state.capacity))continue;
    const rule=list(entry.rules).find(r=>r.event===event);
    if(rule&&["rolled","choice"].includes(rule.mode))result.recovery.push({pool:entry.pool,rule});
  }
  return result;
}
export function restPayload(s,event,form) {
  const fields=restFields(s,event);
  if(!form.has("confirmed"))invalid();
  const seconds=nat(get(form,"seconds"));
  if(seconds<(event==="short_rest"?3600n:28800n))invalid();
  const hitDice=[], recoveryInputs=[], allocation=[];
  fields.dice.forEach((entry,i)=>{
    const faces=parseFaces(get(form,"die-"+i),entry.sides)||[];
    if(BigInt(faces.length)>nat(entry.pool.state.remaining)||hitDice.length+faces.length>128)invalid();
    for(const face of faces)hitDice.push({poolId:entry.pool.definition.id,face});
  });
  fields.recovery.forEach(({pool,rule},i)=>{
    const poolId=pool.definition.id, raw=get(form,"recovery-"+i);
    if(rule.mode==="rolled"){
      const faces=parseFaces(raw,rule.dice.sides);
      if(!faces||faces.length!==rule.dice.count)invalid();
      recoveryInputs.push({poolId,faces});
    }else{
      const n=nat(raw);
      if(n>nat(rule.amount))invalid();
      recoveryInputs.push({poolId,choice:String(n)});
    }
  });
  fields.allocation.forEach((entry,i)=>{
    const n=nat(get(form,"allocation-"+i)||"0");
    if(n>nat(entry.pool.state.capacity)-nat(entry.pool.state.remaining))invalid();
    if(n>0n)allocation.push({poolId:entry.pool.definition.id,value:String(n)});
  });
  const choices=restChoicePayload(s,event,form);
  if(form.has("ate")||form.has("drank")){
    if(event!=="long_rest")invalid();
    choices.ate=form.has("ate");
    choices.drank=form.has("drank");
  }
  if(form.has("sorcerous-restoration")){
    if(!sorcerousRestorationAmount(s,event))invalid();
    choices.sorcerousRestoration=true;
  }
  // The actual recovery budget and final balances are server decisions.
  return {confirmed:true,event,sequence:nextSequence(s.lifecycle.sequence),seconds:String(seconds),...choices,
    ...(hitDice.length?{hitDice}:{}),...(recoveryInputs.length?{recoveryInputs}:{}),...(allocation.length?{allocation}:{})};
}
export function weaponDicePayload(context,view,form) {
  if(!view.available)invalid();
  const attack=parseFaces(get(form,"attackFaces"));
  const damage=parseFaces(get(form,"damageFaces"),view.diceSides);
  const rerolls=parseFaces(get(form,"rerolls"),view.diceSides);
  const extra=parseFaces(get(form,"extraDamageFaces"),100);
  if(!attack){
    if(damage||rerolls||extra)invalid();
    return context;
  }
  const count=Boolean(view.advantage)!==Boolean(view.disadvantage)?2:1;
  if(attack.length!==count||(rerolls||extra)&&!damage)invalid();
  // Do not infer hit/miss or critical resolution. The server verifies all
  // manual damage evidence against the exact attack outcome and dice rule.
  return {...context,attackFaces:attack,...(damage?{damageFaces:damage}:{}),...(rerolls?{rerolls}:{}),...(extra?{extraDamageFaces:extra}:{})};
}

function selected(form,prefix,options){
  return options.filter((_,index)=>form.has(prefix+index)).map(x=>typeof x==="string"?x:x.id);
}
export function restChoicePayload(s,event,form){
  const out={}, d=s.development||{};
  const ordinary=list(d.classPreparation).filter((_,i)=>form.has("class-prepare-"+i));
  const masteryChanges=[];
  for(const [i,m] of list(d.masteryClasses).entries()){
    const fromSeen=new Set(),toSeen=new Set();
    for(let j=0;j<m.maxReplacements;j++){
      const from=get(form,"mastery-from-"+i+"-"+j),to=get(form,"mastery-to-"+i+"-"+j);
      if(!from&&!to)continue;
      if(!list(m.mastered).includes(from)||!list(m.options).includes(to)||fromSeen.has(from)||toSeen.has(to)||from===to)invalid();
      fromSeen.add(from);toSeen.add(to);masteryChanges.push({classId:m.classId,from,to});
    }
  }
  if(masteryChanges.length){if(s.profile.editionId!=="2024"||form.has("change-mastery"))invalid();out.masteryChanges=masteryChanges;}
  if(!form.has("change-prepared")&&!form.has("change-mastery")&&!ordinary.length&&!masteryChanges.length)return out;
  if(event!=="long_rest")invalid();
  if(form.has("change-prepared")){
    const w=d.wizard;
    if(!w)invalid();
    const prepared=selected(form,"prepared-",list(w.book));
    if(prepared.length!==w.preparedLimit)invalid();
    const studyMinutes=s.profile.editionId==="2014"?integer(get(form,"studyMinutes"),0,1000000):0;
    out.preparation={prepared,studyMinutes};
  }
  const classPreparation=[];
  list(d.classPreparation).forEach((m,i)=>{
    if(!form.has("class-prepare-"+i))return;
    const spells=selected(form,"class-prepared-"+i+"-",list(m.options));
    if(spells.length!==m.limit)invalid();
    const previous=list(m.prepared);
    if(m.maxReplacements>0&&(spells.filter(id=>!previous.includes(id)).length>m.maxReplacements||previous.filter(id=>!spells.includes(id)).length>m.maxReplacements))invalid();
    const studyMinutes=s.profile.editionId==="2014"?integer(get(form,"class-study-"+i),0,1000000):0;
    classPreparation.push({classId:m.classId,spells,studyMinutes});
  });
  if(classPreparation.length)out.classPreparation=classPreparation;
  if(form.has("change-mastery")){
    if(s.profile.editionId!=="2024")invalid();
    const from=get(form,"masteryFrom"),to=get(form,"masteryTo");
    if(!list(d.mastered).includes(from)||!list(d.masteryOptions).includes(to)||from===to)invalid();
    out.mastery={from,to};
  }
  return out;
}
export function advancementLevel(s,option,form){
  if(!canBookkeep(s)||!option||option.blocked||!list(s.development?.nextClasses).includes(option))invalid();
  const hpMode=get(form,"hpMode");
  if(!["fixed","rolled"].includes(hpMode))invalid();
  const level={classId:option.classId,hpMode,hpRaw:hpMode==="fixed"?0:integer(get(form,"hpRaw"),1,option.hitDie)};
  const choose=(key,choices,required=false)=>{
    const value=get(form,key);
    if(value&&!list(choices).includes(value)||required&&!value)invalid();
    if(value)level[key]=value;
  };
  choose("subclassId",option.subclasses,list(option.subclasses).length>0);
  choose("fightingStyle",option.styleOptions,option.styleRequired);
  choose("replaceFightingStyle",option.replaceStyleOptions);
  choose("scholar",option.scholarOptions,option.scholarRequired);
  choose("rogueLanguage",option.rogueLanguageOptions,list(option.rogueLanguageOptions).length>0);
  const tools=selected(form,"tool-grant-",list(option.toolGrantOptions));
  if(tools.length!==(option.toolGrantCount||0))invalid();
  if(tools.length)level.toolGrants=tools;
  const skills=selected(form,"skill-grant-",list(option.skillGrantOptions));
  const expertiseIDs=selected(form,"expertise-",[...list(option.expertiseOptions),...list(option.toolExpertiseOptions).map(id=>"tool:"+id)]);
  const expertise=expertiseIDs.filter(id=>!id.startsWith("tool:")),toolExpertise=expertiseIDs.filter(id=>id.startsWith("tool:")).map(id=>id.slice(5));
  if(skills.length!==(option.skillGrantCount||0)||expertiseIDs.length!==(option.expertiseCount||0)||expertise.some(id=>!list(option.expertiseTrained).includes(id)&&!skills.includes(id)))invalid();
  if(skills.length)level.skillGrants=skills;
  if(expertise.length)level.expertise=expertise;
  if(toolExpertise.length)level.toolExpertise=toolExpertise;
  if(level.fightingStyle&&level.fightingStyle===level.replaceFightingStyle)invalid();
  if(option.requiresAsi){
    const value=get(form,"improvement");
    if(value.startsWith("feat:")){
      const parts=value.slice(5).split(":"),[feat,stat]=parts,stats=list(option.featIncreases?.[feat]);
      if(!list(option.feats).includes(feat)||parts.length!==(stats.length?2:1)||stats.length&&!stats.includes(stat))invalid();
      level.featId=feat;
      if(stats.length)level.asi=[{stat,amount:1}];
    }else{
      const pick=list(option.improvements)[integer(value,0,list(option.improvements).length-1)];
      if(!pick)invalid();
      level.asi=pick;
    }
  }
  if(level.featId?.startsWith("magic-initiate-")){
    const spells=list(s.development?.featMagicOptions?.[level.featId]),prefix="feat-magic-"+level.featId+"-";
    const ability=get(form,prefix+"ability"),spell=get(form,prefix+"spell"),cantrips=selected(form,prefix+"cantrip-",spells.filter(x=>x.level===0));
    if(!["int","wis","cha"].includes(ability)||cantrips.length!==2||!spells.some(x=>x.level===1&&x.id===spell))invalid();
    level.featMagic={ability,cantrips,spell};
  }
  const featTraining=selected(form,"feat-training-",list(option.featTrainingOptions));
  if(featTraining.length!==(level.featId==="skilled"?3:0)||featTraining.some(id=>skills.some(skill=>id==="skill:"+skill)))invalid();
  if(featTraining.length)level.featTraining=featTraining;
  const masteries=selected(form,"mastery-",list(option.weaponMasteryOptions));
  if(masteries.length!==option.weaponMasteryRequired)invalid();
  if(masteries.length)level.weaponMastery=masteries;
  const metamagic=selected(form,"metamagic-",list(option.metamagicOptions));
  if(metamagic.length!==(option.metamagicRequired||0))invalid();
  if(metamagic.length)level.metamagic=metamagic;
  const replace=get(form,"replaceMetamagic"),replacement=get(form,"newMetamagic");
  if(replace||replacement){
    if(!list(option.metamagicKnown).includes(replace)||!list(option.metamagicOptions).includes(replacement)||metamagic.includes(replacement))invalid();
    level.replaceMetamagic=replace;level.newMetamagic=replacement;
  }
  const exchanges=[];
  for(const [i,m] of list(s.development?.magicExchanges).entries()){
    const from=get(form,"magic-from-"+i),to=get(form,"magic-to-"+i);
    if(!from&&!to)continue;
    const a=list(m.known).find(x=>x.id===from),b=list(m.options).find(x=>x.id===to);
    if(!a||!b||a.level!==b.level)invalid();
    exchanges.push({poolId:m.poolId,from,to});
  }
  if(exchanges.length)level.magicExchanges=exchanges;
  return {confirmed:true,level};
}
export function advancementPayload(step,plan,form){
  const out={...step},resourceResize=[],newRemaining=[];
  if(nat(plan.hpBefore)!==nat(plan.hpAfter)){
    const hpResize=get(form,"hpResize");
    if(!["clamp_current","preserve_missing"].includes(hpResize))invalid();
    out.hpResize=hpResize;
  }
  list(plan.pools).forEach((pool,index)=>{
    if(pool.removed)return;
    if(pool.before===undefined){
      const value=nat(get(form,"new-"+index));
      if(value>nat(pool.after))invalid();
      newRemaining.push({poolId:pool.id,value:String(value)});
    }else{
      const mode=get(form,"resize-"+index);
      if(!["preserve_spent","preserve_remaining"].includes(mode))invalid();
      resourceResize.push({poolId:pool.id,mode});
    }
  });
  if(resourceResize.length)out.resourceResize=resourceResize;
  if(newRemaining.length)out.newRemaining=newRemaining;
  if(plan.wizard){
    const w=plan.wizard;
    const cantrips=selected(form,"learn-cantrip-",list(w.cantripOptions)),book=selected(form,"learn-book-",list(w.bookOptions));
    const prepared=selected(form,"learn-prepared-",[...list(w.knownBook),...list(w.bookOptions)]);
    if(cantrips.length!==w.cantripCount||book.length!==w.bookCount||prepared.length!==w.preparedCount)invalid();
    if(prepared.some(id=>!book.includes(id)&&!list(w.knownBook).some(spell=>spell.id===id)))invalid();
    if(w.newCatalog||cantrips.length||book.length)out.wizard={...(w.newCatalog?{catalogVersion:w.catalogVersion}:{}),...(cantrips.length?{cantrips}:{}),...(book.length?{book}:{})};
    if(prepared.length)out.preparedAdditions=prepared;
  }
  if(plan.classMagic){
    const m=plan.classMagic,cantrips=selected(form,"class-cantrip-",list(m.cantripOptions)),spells=selected(form,"class-spell-",list(m.spellOptions));
    if(cantrips.length!==m.cantripCount||spells.length!==m.spellCount)invalid();
    out.classMagic={classId:m.classId,cantrips,spells};
  }
  if(!form.has("confirmed"))invalid();
  return out;
}

// Derive the available options from the sheet; authoritative validation and
// damage dice calculation are still performed on the server.
export function cunningStrikeOptions(profile,level,thief=false){
  if(profile?.editionId!=="2024"||!Number.isInteger(level)||level<5||level>20)return [];
  return [{id:"poison",cost:1},{id:"trip",cost:1},{id:"withdraw",cost:1},...(thief&&level>=9?[{id:"stealth-attack",cost:1}]:[]),...(level>=14?[{id:"daze",cost:2},{id:"knock-out",cost:6},{id:"obscure",cost:3}]:[])];
}
export function cunningStrikePayload(profile,level,form,thief=false){
  const options=cunningStrikeOptions(profile,level,thief),ids=options.filter(x=>form.has("cunning-"+x.id)).map(x=>x.id);
  if(ids.length>(level>=11?2:1)||options.filter(x=>ids.includes(x.id)).reduce((n,x)=>n+x.cost,0)>Math.ceil(level/2))invalid();
  if(!ids.length)return {};
  if(!form.has("sneakAttack")||ids.includes("poison")&&!form.has("cunningPoisonKit")||ids.includes("trip")&&!form.has("cunningTripEligible"))invalid();
  return {cunningStrikes:ids,...(ids.includes("poison")?{cunningPoisonKit:true}:{}),...(ids.includes("trip")?{cunningTripEligible:true}:{})};
}
