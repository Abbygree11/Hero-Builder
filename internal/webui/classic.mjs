import {createLocalizer,loadBundles} from "/api/i18n/v1/client.mjs";
import {paletteFor,readTheme,saveTheme,defaultCustom} from "./theme.mjs";
import {createMediaController,MAX_IMAGE_BYTES} from "./media-controller.mjs";
import {createMediaCache,createCachedImages} from "./media-cache.mjs";
import {createController,request,APIError,decimal,integer,parseFaces,nextSequence,validID} from "./controller.mjs";
import {canBookkeep,acquisitionPayload,removalPayload,equipmentPayload,sorcerousRestorationAmount,restFields,restPayload,weaponDicePayload,advancementLevel,advancementPayload,cunningStrikeOptions,cunningStrikePayload} from "./sheet-inputs.mjs";

import {catalogSourceGroups,filterByCatalogSelection} from "./creator-model.mjs";

const $ = id => document.getElementById(id);
let storage;
try { storage = localStorage; } catch { storage = undefined; }
let sessionOwner="", authEpoch=0;
let loc, signedIn = false, message = null, dialogAction = null, activeTab = "features", spellQuery = "", spellFilter = "all", searchCharacter = "";
let theme=readTheme(storage);
const list = value => Array.isArray(value) ? value : [];
const t = (key,args) => loc.t(key,args);
const number = value => loc.number(value);
const sign = value => (BigInt(value)>=0n?"+":"") + number(value);
const node = (tag,text="",className="") => {
  const e=document.createElement(tag);
  if(text!=="") e.textContent=String(text);
  if(className) e.className=className;
  return e;
};
const append = (parent,...children) => {parent.append(...children);return parent;};
const panel = (key,...children) => append(node("section","","panel"),node("h2",t(key)),...children);
const row = (...children) => append(node("div","","row"),...children);
const button = (key,fn,disabled=false,cls="") => {
  const b=node("button",t(key),cls);
  b.type="button"; b.disabled=disabled;
  b.addEventListener("click",()=>perform(fn));
  return b;
};
const errorText = err => {
  const code=err?.code || "service_unavailable";
  if(code.startsWith("auth.")) return t(code);
  if(["pending","stale","busy"].includes(code)) return t("ui."+code);
  return t("error."+code,{revision:err?.revision||"?"});
};
async function perform(fn) {
  message=null;
  try { await fn(); } catch (err) { message=err; }
  render();
}
let idb;try{idb=window.indexedDB;}catch{}
const imageCache=createCachedImages({cache:createMediaCache(idb),fetcher:fetch.bind(window),changed:()=>render()});
const mediaController=createMediaController({fetcher:fetch.bind(window),changed:()=>{syncImages();render();}});
let mediaNeedsRefresh=true,portraitPreviewURL="";
const controller=createController({fetcher:fetch.bind(window),changed:()=>{syncMedia();syncImages();render();}});
function syncImages(){
  const game=controller.state,m=mediaController.state;
  if(!signedIn||!game.sheet||m.stale||m.id!==game.sheet.id||m.manifest?.ownerId!==sessionOwner){imageCache.reset();return;}
  imageCache.activate(sessionOwner,m.id,m.manifest);
  const asset=m.manifest.assets.find(a=>a.section==="portrait"&&a.position===0);
  if(asset)imageCache.load(asset.id);
}
function syncMedia(){
  const game=controller.state,m=mediaController.state;
  if(!game.sheet||!signedIn){
    mediaNeedsRefresh=true;
    if(!game.busy&&m.id&&!m.busy&&!m.pending)mediaController.clear();
    return;
  }
  if(!game.busy&&!m.busy&&!m.pending&&(mediaNeedsRefresh||m.id!==game.sheet.id)){
    mediaNeedsRefresh=false;
    mediaController.load(game.sheet.id).catch(()=>{});
  }
}
const mediaBlocked=()=>mediaController.state.busy||Boolean(mediaController.state.pending);
function releasePortraitPreview(){if(portraitPreviewURL){URL.revokeObjectURL(portraitPreviewURL);portraitPreviewURL="";}}
const blocked=()=>controller.state.busy||Boolean(controller.state.pending)||controller.state.stale;
const command=(kind,payload)=>controller.command(kind,payload);
const confirmed=(kind,payload={})=>command(kind,{confirmed:true,...payload});
function content(s,cat,version,kind,id,original="") {
  return id?loc.content(s.profile,cat,version,kind,id,"name",original):"";
}
const term=(s,kind,id,original="")=>content(s,"hb-sheet-terms","v1",kind,id,original);
const feature=(s,id)=>content(s,"srd-progression","v1","feature",id,id);
function resourceName(s,pool){
  const d=pool.definition;
  if(d.kind==="spell_slot"||d.kind==="pact_slot"){
    const match=d.id.match(/:(\d+)$/);
    return match?t("spell.level",{level:number(match[1])}):d.name;
  }
  if(d.kind==="hit_die")return term(s,"resource","hit-dice")+" · "+content(s,"srd-progression","v1","class",d.id.split(":").at(-1),d.name);
  if(d.id.includes("second-wind"))return term(s,"resource","second-wind",d.name);
  if(d.id==="class:fighter:indomitable")return t("catalog.reroll_fighter-indomitable");
  if(d.id==="class:monk:uncanny-metabolism")return t("catalog.ability.monk-uncanny-metabolism");
  if(d.id==="class:sorcerer:sorcerous-restoration")return t("catalog.sorcerous_restoration");
  if(d.id==="class:barbarian:persistent-rage")return t("catalog.persistent_rage");
  if(d.id==="class:barbarian:intimidating-presence")return t("catalog.ability.barbarian-intimidating-presence-2024");
  if(d.id==="class:ranger:tireless")return t("catalog.ability.ranger-tireless");
  if(d.id==="class:paladin:divine-sense")return t("catalog.ability.paladin-divine-sense-2014");
  if(d.id==="class:druid:wild-shape")return t("shape.title");
  if(d.id==="class:druid:wild-resurgence")return t("catalog.ability.druid-shape-to-slot");
  if(d.id==="class:warlock:pact-recovery")return t("catalog.ability."+(s.profile.editionId==="2024"?"warlock-magical-cunning":"warlock-eldritch-master"));
  if(d.id.includes("stonecunning"))return term(s,"feature","stonecunning",d.name);
  if(d.id.endsWith(":relentless-endurance"))return term(s,"feature","relentless-endurance-"+s.profile.editionId,d.name);
  if(d.id==="origin:dragonborn:breath")return term(s,"feature","breath-weapon-"+s.profile.editionId,d.name);
  if(d.id.startsWith("origin:goliath:")||d.id==="origin:orc:adrenaline-rush"||d.id==="origin:dragonborn:draconic-flight")return term(s,"feature",d.id.split(":").at(-1),d.name);
  if(d.id==="origin:gnome:speak-with-animals")return term(s,"spell","speak-with-animals",d.name);
  if(d.id.startsWith("origin:human-magic-initiate-"))return term(s,"feat",d.id.slice(7),d.name);
  if(d.id.startsWith("feat:magic-initiate-"))return term(s,"feat",d.id.slice(5),d.name);
  if(d.id.includes("magic-initiate"))return term(s,"resource","magic-initiate",d.name);
  if(d.id.startsWith("class:"))return term(s,"resource",d.id.split(":").at(-1),d.name);
  return d.name;
}
function itemName(s,item){
  const o=item.origin;
  if(!o||item.customized||o.origin!=="official")return item.details.name;
  const prefix=[s.profile.systemId,s.profile.editionId,s.profile.rulesetVersion].join(":")+":";
  if(!o.sourceId.startsWith(prefix))return item.details.name;
  const catalog=o.sourceId.slice(prefix.length);
  if(catalog==="srd-spell-scrolls")return t("inventory.scroll_name",{name:content(s,"srd-spells","v4","spell",o.id,item.details.name.replace(/^Spell Scroll: /,""))});
  return content(s,catalog,o.version,catalog==="srd-weapons"?"weapon":"item",o.id,item.details.name);
}
function inputField(key,name,value="",options={}){
  const label=node("label","","field"+(options.type==="checkbox"?" check":""));
  const text=node("span",options.label??t(key));
  const e=options.choices?node("select"):node("input");
  e.name=name;
  if(options.choices){
    for(const choice of options.choices){const o=node("option",choice.label);o.value=choice.value;e.append(o);}
    e.value=value;
  }else{
    e.type=options.type||"text";
    if(e.type==="checkbox")e.checked=Boolean(value);
    else { e.value=String(value);if(options.numeric)e.inputMode="numeric"; }
    e.required=options.required===true;
  }
  label.append(text,e);return label;
}
const numField=(key,name,value="0")=>inputField(key,name,value,{numeric:true,required:true});
const checkField=(key,name,checked=false)=>inputField(key,name,checked,{type:"checkbox"});
function openDialog(key,fields,action) {
  if(blocked())throw new APIError("stale");
  $("dialog-title").textContent=t(key);
  $("fields").replaceChildren(...fields);
  $("dialog-feedback").textContent="";
  dialogAction=action;
  $("dialog").showModal();
}
const formValue=(form,name)=>form.get(name)??"";
const checked=(form,name)=>form.has(name);
const dec=(form,name,signed=false)=>decimal(String(formValue(form,name)),signed);
const small=(form,name,min,max)=>integer(formValue(form,name),min,max);
function askAmount(key,kind,field,value,extra=[],map=()=>({})) {
  openDialog(key,[numField("ui.amount",field,value),...extra],f=>confirmed(kind,{[field]:dec(f,field),...map(f)}));
}
function rollFields(key="ui.roll_faces") {
  return [checkField("roll.advantage","advantage"),checkField("roll.disadvantage","disadvantage"),numField("roll.situational_modifier","flat"),inputField(key,"faces")];
}
function rollPayload(f){
  const faces=parseFaces(String(formValue(f,"faces")));
  return {advantage:checked(f,"advantage"),disadvantage:checked(f,"disadvantage"),flat:dec(f,"flat",true),...(faces?{faces}:{})};
}
function checkLabel(s,c){
  if(c.kind==="initiative")return t("sheet.initiative");
  if(c.kind==="skill")return term(s,"skill",c.id,c.id);
  return term(s,"ability",c.stat||c.id,c.id)+" · "+t(c.kind==="save"?"sheet.saves":"ui.ability_mode");
}
function contributionName(s,c){
  if(c.id==="class:fighter:tactical-mind")return t("catalog.reroll_fighter-tactical-mind");
  if(c.id==="exhaustion")return t("ui.exhaustion_penalty");
  if(c.id==="ability")return term(s,"ability",c.name,c.name);
  if(c.id==="proficiency")return t("sheet.proficiency");
  if(c.id?.startsWith("tool:"))return term(s,"tool",c.id.slice(5),c.name||c.id);
  if(c.id==="origin:alert")return term(s,"feat","alert",c.name);
  if(c.id==="class:paladin:aura-of-protection")return t("catalog.aura_of_protection");
  if(c.id==="class:bard:jack-of-all-trades")return t("catalog.jack_of_all_trades");
  if(c.id==="subclass:champion:remarkable-athlete")return t("catalog.remarkable_athlete");
  if(c.id?.startsWith("spell:"))return content(s,"srd-spells","v4","spell",c.id.slice(6),c.name||c.id);
  if(c.id?.startsWith("magic-item:")){
    const item=list(s.items).find(i=>i.id===c.id.slice("magic-item:".length));
    if(item)return itemName(s,item);
  }
  if(c.id==="situational-modifier"||c.id==="manual-modifier")return t("roll.situational_modifier");
  return c.name||c.id;
}
function openCheck(c){
  const s=controller.state.sheet, label=checkLabel(s,c), supremeSneak=s.thiefSupremeSneak&&c.kind==="skill"&&c.id==="stealth";
  const explanation=append(node("section","","calculation"),row(node("strong",label),node("strong",sign(c.total))));
  for(const termRow of list(c.contributions))explanation.append(row(node("span",contributionName(s,termRow)),node("span",sign(termRow.value))));
  if(c.passive!==undefined&&c.passive!==null)explanation.append(row(node("span",t("ui.passive_check")),node("strong",number(c.passive))));
  if(c.advantage||c.disadvantage)explanation.append(node("p",t(c.advantage?"ui.inherent_advantage":"ui.inherent_disadvantage"),"muted"));
  if(c.minimumD20)explanation.append(node("p",t("roll.reliable_talent_minimum",{value:number(c.minimumD20)}),"muted"));
  if(c.minimumTotal)explanation.append(node("p",t("roll.indomitable_might_minimum",{value:number(c.minimumTotal)}),"muted"));
  const identity={checkKind:c.kind,checkId:c.id};
  if(c.forcedFailure){
    explanation.append(node("p",t("ui.automatic_failure_reason",{condition:t("condition."+c.forcedFailure)})));
    return openDialog("ui.roll_mode",[explanation],()=>command("check_roll",{...identity,advantage:false,disadvantage:false,flat:"0"}));
  }
  const context=[];
  if(c.kind==="initiative"&&s.profile.editionId==="2014"&&list(s.classes).some(x=>x.id==="barbarian"&&Number(x.level)>=7))context.push(node("p",t("catalog.feral_instinct_2014"),"muted"));
  if(c.kind==="ability"||c.kind==="skill"){
    const tools=list(s.trainedTools);
    if(tools.length)context.push(inputField("ui.check_tool","toolId","",{choices:[{value:"",label:t("app.none")},...tools.map(x=>({value:x.id,label:term(s,"tool",x.id,x.name)+(x.expertise?" · "+t("ui.expertise"):"")}))]}),node("small",t("ui.check_tool_hint"),"muted"));
  }
  const primal=c.kind==="skill"&&["acrobatics","intimidation","perception","stealth","survival"].includes(c.id)&&s.profile.editionId==="2024"&&list(s.classes).some(x=>x.id==="barbarian"&&Number(x.level)>=3)&&list(s.customEffects).some(x=>x.group==="barbarian-rage");
  if(primal)context.push(checkField("catalog.primal_knowledge","primalKnowledge"),node("small",t("catalog.primal_knowledge_hint"),"muted"));
  const dangerSense=c.kind==="save"&&c.id==="dex"&&s.profile.editionId==="2014"&&list(s.classes).some(x=>x.id==="barbarian"&&Number(x.level)>=2);
  if(dangerSense)context.push(checkField("catalog.danger_sense_visible","visibleDexThreat"),node("small",t("catalog.danger_sense_hint"),"muted"));
  const persistentRage=c.kind==="initiative"&&s.profile.editionId==="2024"&&BigInt(list(s.session.resources).find(x=>x.pool.definition.id==="class:barbarian:persistent-rage")?.pool.state.remaining||0)>0n;
  if(persistentRage)context.push(checkField("catalog.persistent_rage","persistentRage"),node("small",t("catalog.persistent_rage_hint"),"muted"));
  const metabolism=c.kind==="initiative"&&s.profile.editionId==="2024"&&BigInt(list(s.session.resources).find(x=>x.pool.definition.id==="class:monk:uncanny-metabolism")?.pool.state.remaining||0)>0n;
  if(metabolism)context.push(checkField("catalog.ability.monk-uncanny-metabolism","uncannyMetabolism"),node("small",t("catalog.metabolism_hint"),"muted"),inputField("catalog.metabolism_face","metabolismFaces"));
  if(c.kind==="save")context.push(inputField("ui.save_against_condition","againstCondition","",{choices:[{value:"",label:t("app.none")},...["incapacitated",...personalConditionIDs].map(value=>({value,label:t("condition."+value)}))]}));
  if(c.kind!=="save"&&c.kind!=="initiative")context.push(inputField("ui.check_sense","sense","",{choices:["","sight","hearing"].map(value=>({value,label:t("ui.sense_"+(value||"none"))}))}));
  openDialog(c.kind==="initiative"?"sheet.initiative":"ui.roll_mode",[explanation,...context,...(supremeSneak?[checkField("catalog.thief_supreme_sneak","supremeSneak"),node("p",t("catalog.thief_supreme_sneak_hint"),"muted")]:[]),...rollFields()],f=>{const sense=formValue(f,"sense"),againstCondition=formValue(f,"againstCondition"),toolId=formValue(f,"toolId");const useMetabolism=metabolism&&checked(f,"uncannyMetabolism"),metabolismFaces=metabolism?parseFaces(String(formValue(f,"metabolismFaces")),12):null;if(metabolismFaces&&!useMetabolism)throw new APIError("invalid_request",400);return command("check_roll",{...identity,...rollPayload(f),...(sense?{sense}:{}),...(toolId?{toolId}:{}),...(primal&&checked(f,"primalKnowledge")?{primalKnowledge:true}:{}),...(againstCondition?{againstCondition}:{}),...(useMetabolism?{uncannyMetabolism:true}:{}),...(persistentRage&&checked(f,"persistentRage")?{persistentRage:true}:{}),...(dangerSense&&checked(f,"visibleDexThreat")?{visibleDexThreat:true}:{}),...(supremeSneak&&checked(f,"supremeSneak")?{supremeSneak:true}:{}),...(metabolismFaces?{metabolismFaces}:{})});});

}
function freeRoll(){
  openDialog("roll.free",[checkField("ui.d20","d20",true),...rollFields("ui.d20_faces"),numField("ui.dice_count","count"),numField("ui.dice_sides","sides"),inputField("ui.extra_dice_faces","extra")],f=>{
    const d20=checked(f,"d20"), count=small(f,"count",0,1000), sides=small(f,"sides",0,1000);
    const faces=parseFaces(String(formValue(f,"faces"))), extra=parseFaces(String(formValue(f,"extra")),sides||1000);
    return command("free_roll",{d20,advantage:checked(f,"advantage"),disadvantage:checked(f,"disadvantage"),count,sides,flat:dec(f,"flat",true),...(faces?{d20Faces:faces}:{}),...(extra?{diceFaces:extra}:{})});
  });
}
function poolRow(s,pool){
  const {remaining,capacity}=pool.state;
  const dots=node("div","","dots");
  if(BigInt(capacity)<=20n)for(let i=0n;i<BigInt(capacity);i++)dots.append(node("span","",i<BigInt(remaining)?"dot full":"dot"));
  dots.setAttribute("aria-hidden","true");
  return append(node("div","",pool.definition.kind==="pact_slot"?"item pact":"item"),
    row(node("strong",resourceName(s,pool)),node("span",number(remaining)+" / "+number(capacity),"num")),
    row(dots,button("sheet.correct_resource",()=>openDialog("sheet.correct_resource",[numField("ui.manual_resource","remaining",remaining)],f=>confirmed("correct_resource",{poolId:pool.definition.id,remaining:dec(f,"remaining")})),blocked())));
}
function healthPanel(s){
  const legacy=s.profile.editionId==="2014"&&s.wildShape?.active;
  const h=legacy?{...s.session.hp,current:String(s.wildShape.legacyHp),maximum:String(s.wildShape.active.hp)}:s.session.hp,c=s.conditions;
  const meter=node("progress","","bar");meter.max=Number(h.maximum);meter.value=Number(h.current);meter.setAttribute("aria-label",t("sheet.hit_points"));
  const endurance=list(s.session.resources).find(x=>x.pool.definition.id.endsWith(":relentless-endurance"));
  const damageFields=[checkField("ui.critical_damage","critical"),inputField("inventory.damage_type","damageType","",{choices:[{value:"",label:t("inventory.damage_final")},...["acid","bludgeoning","cold","fire","force","lightning","necrotic","piercing","poison","psychic","radiant","slashing","thunder"].map(id=>({value:id,label:term(s,"damage",id,id)}))]}),checkField("inventory.magic_missile","magicMissile")];
  const rogueLevel=Number(list(s.classes).find(x=>x.id==="rogue")?.level||0),monkLevel=Number(list(s.classes).find(x=>x.id==="monk")?.level||0);
  const canReact=!s.cannotAct&&(s.turn.mode==="untracked"||s.turn.reactionAvailable);
  const canDodge=rogueLevel>=5&&canReact&&!list(s.personalConditions).includes("blinded");
  const modern=s.profile.editionId==="2024";
  const monkPool=list(s.session.resources).find(x=>x.pool.definition.id===(modern?"class:monk:focus":"class:monk:ki"));
  const canReturn=monkLevel>=3&&canReact&&monkPool&&BigInt(monkPool.pool.state.remaining)>0n;
  if(monkLevel>=3&&canReact){
    damageFields.push(inputField("catalog.monk_defense","monkDefense","",{choices:[{value:"",label:t("app.none")},{value:"deflect",label:t(modern?monkLevel>=13?"catalog.deflect_energy":"catalog.deflect_attacks":"catalog.deflect_missiles")},...(monkLevel>=4?[{value:"slow-fall",label:t("catalog.ability.monk-slow-fall")}]:[])]}),node("small",t(modern?"catalog.deflect_hint_2024":"catalog.deflect_hint_2014"),"muted"),inputField("catalog.deflect_face","monkDefenseFaces"));
  }
  if(canReturn){
    const choices=[{value:"",label:t("app.none")},...(modern?
      [{value:"melee",label:t("catalog.monk_return_melee")},{value:"ranged",label:t("catalog.monk_return_ranged")}]:
      [{value:"missile",label:t("catalog.ability.monk-return-missile")}])];
    damageFields.push(
      inputField("catalog.monk_return","monkReturn","",{choices}),
      node("small",t(modern?"catalog.monk_return_hint_2024":"catalog.monk_return_hint_2014"),"muted"),
      node("small",t("catalog.monk_return_typed_damage"),"muted"),
      inputField("catalog.monk_return_distance","monkReturnDistance","",{numeric:true}),
      inputField("catalog.monk_return_damage_faces","monkReturnDamageFaces")
    );
    if(modern)damageFields.push(inputField("inventory.effect_save","monkReturnSave","",{choices:[
      {value:"",label:t("inventory.action_outcome_unresolved")},
      {value:"success",label:t("inventory.action_outcome_success")},
      {value:"failure",label:t("inventory.action_outcome_failure")}
    ]}));
    else damageFields.push(
      inputField("catalog.monk_return_projectile_die","monkReturnDie","",{numeric:true}),
      inputField("inventory.action_target_ac","monkReturnAC","",{numeric:true}),
      inputField("catalog.monk_return_attack_faces","monkReturnAttackFaces")
    );
  }
  if(canDodge)damageFields.push(checkField("catalog.uncanny_dodge","uncannyDodge"),node("small",t("catalog.uncanny_dodge_hint"),"muted"));
  damageFields.push(inputField("catalog.dex_save_half","dexSaveHalf","",{choices:[{value:"",label:t("app.none")},{value:"success",label:t("inventory.action_outcome_success")},{value:"failure",label:t("inventory.action_outcome_failure")}]}));
  if(rogueLevel>=7||monkLevel>=7)damageFields.push(node("small",t("catalog.evasion_hint"),"muted"));
  const canEndure=endurance&&BigInt(endurance.pool.state.remaining)>0n&&c.status==="active";
  if(canEndure)damageFields.push(checkField("ui.use_relentless_endurance","endure"));
  const canRelentlessRage=Number(s.relentlessRageDc)>0&&c.status==="active";
  if(canRelentlessRage){
    damageFields.push(node("small",t("roll.concentration_dc",{dc:number(s.relentlessRageDc)}),"muted"),checkField("ui.use_relentless_rage","relentlessRage"),inputField("ui.d20_faces","relentlessRageFaces"),checkField("roll.advantage","relentlessRageAdvantage"),checkField("roll.disadvantage","relentlessRageDisadvantage"));
    const options=saveRerollOptions(s);
    if(options.length)damageFields.push(inputField("catalog.concentration_reroll","relentlessRageRerollFeature","",{choices:[{value:"",label:t("app.none")},...options.map(value=>({value,label:t("catalog.reroll_"+value)}))]}),inputField("ui.d20_faces","relentlessRageRerollFaces"));
  }
  const spellEffects=list(s.spellEffects);
  const concentrating=spellEffects.some(effect=>effect.concentration)||list(s.customEffects).some(effect=>list(effect.triggers).some(tr=>tr.kind==="concentration_lost"));
  const concentrationRerolls=concentrating?saveRerollOptions(s):[];
  if(concentrating)damageFields.push(
    inputField("ui.concentration_faces","concentrationFaces"),
    checkField("roll.advantage","concentrationAdvantage",s.profile.editionId==="2024"&&list(s.spellEffects).some(e=>e.concentration&&e.extended)),
    checkField("roll.disadvantage","concentrationDisadvantage")
  );
  if(concentrationRerolls.length)damageFields.push(
    inputField("catalog.concentration_reroll","concentrationRerollFeature","",{choices:[
      {value:"",label:t("app.none")},...concentrationRerolls.map(value=>({value,label:t("catalog.reroll_"+value)}))
    ]}),
    inputField("catalog.concentration_reroll_faces","concentrationRerollFaces")
  );
  const buttons=row(
    button("ui.set_hp",()=>askAmount("ui.set_hp","set_current_hp","value",h.current),blocked()),
    button("sheet.damage",()=>askAmount("sheet.damage","damage","amount","0",damageFields,f=>{
      const rage=canRelentlessRage&&checked(f,"relentlessRage");
      const rageFaces=rage?parseFaces(String(formValue(f,"relentlessRageFaces")),20):null;
      const rageReroll=rage?String(formValue(f,"relentlessRageRerollFeature")||""):"";
      const rageRerollFaces=rageReroll?parseFaces(String(formValue(f,"relentlessRageRerollFaces")),20):null;
      const faces=concentrating?parseFaces(String(formValue(f,"concentrationFaces")),20):null;
      const rerollFeature=String(formValue(f,"concentrationRerollFeature"));
      const rerollFaces=parseFaces(String(formValue(f,"concentrationRerollFaces")),20);
      if(rerollFaces&&!rerollFeature)throw new APIError("invalid_request",400);
      const redirect={};
      const trigger=canReturn?formValue(f,"monkReturn"):"";
      if(trigger){
        if(formValue(f,"monkDefense")!=="deflect"||!formValue(f,"damageType"))throw new APIError("invalid_request",400);
        redirect.monkReturn=trigger;
        redirect.monkReturnDistance=small(f,"monkReturnDistance",0,trigger==="melee"?5:60);
        const damageFaces=parseFaces(String(formValue(f,"monkReturnDamageFaces")),20);
        if(damageFaces)redirect.monkReturnDamageFaces=damageFaces;
        if(modern){
          const save=formValue(f,"monkReturnSave");
          if(save)redirect.monkReturnSave=save;
        }else{
          const ac=String(formValue(f,"monkReturnAC")).trim(),die=String(formValue(f,"monkReturnDie")).trim();
          if(ac)redirect.monkReturnAC=integer(ac,0,100);
          if(die)redirect.monkReturnDie=integer(die,4,20);
          const attackFaces=parseFaces(String(formValue(f,"monkReturnAttackFaces")),20);
          if(attackFaces)redirect.monkReturnAttackFaces=attackFaces;
        }
      }
      return {
        ...redirect,
        critical:checked(f,"critical"),
        ...(canDodge&&checked(f,"uncannyDodge")?{uncannyDodge:true}:{}),
        ...(formValue(f,"monkDefense")?{monkDefense:formValue(f,"monkDefense")}:{}),
        ...(formValue(f,"monkDefenseFaces")?{monkDefenseFaces:parseFaces(String(formValue(f,"monkDefenseFaces")),10)}:{}),
        ...(formValue(f,"dexSaveHalf")?{dexSaveHalf:formValue(f,"dexSaveHalf")}:{}),
        ...(formValue(f,"damageType")?{damageType:formValue(f,"damageType")}:{}),
        ...(checked(f,"magicMissile")?{magicMissile:true}:{}),
        ...(canEndure?{useRelentlessEndurance:checked(f,"endure")}:{}),
        ...(rage?{relentlessRage:true,relentlessRageAdvantage:checked(f,"relentlessRageAdvantage"),relentlessRageDisadvantage:checked(f,"relentlessRageDisadvantage"),...(rageFaces?{relentlessRageFaces:rageFaces}:{}),...(rageReroll?{relentlessRageRerollFeature:rageReroll}:{}),...(rageRerollFaces?{relentlessRageRerollFaces:rageRerollFaces}:{})}:{}),
        ...(faces?{concentrationFaces:faces}:{}),
        ...(rerollFeature?{concentrationRerollFeature:rerollFeature}:{}),
        ...(rerollFaces?{concentrationRerollFaces:rerollFaces}:{}),
        ...(concentrating?{concentrationAdvantage:checked(f,"concentrationAdvantage"),concentrationDisadvantage:checked(f,"concentrationDisadvantage")}:{})
      };
    }),blocked()),
    button("sheet.heal",()=>askAmount("sheet.heal","heal","amount","0"),blocked()),
    button("sheet.temporary_hp",()=>askAmount("sheet.temporary_hp","temporary_hp","amount",h.temporary,[checkField("ui.replace_temporary","replace")],f=>({replace:checked(f,"replace")})),blocked())
  );
  const status=panel("sheet.conditions",row(node("span",term(s,"condition",c.status,c.status),"tag"),node("span",t("ui.exhaustion",{value:number(c.exhaustion)}))));
  if(c.status!=="terminal")status.append(button("ui.set_exhaustion",()=>openDialog("ui.set_exhaustion",[numField("ui.exhaustion_level","level",String(c.exhaustion)),node("p",t("ui.exhaustion_terminal_warning"))],f=>confirmed("set_exhaustion",{level:small(f,"level",0,6)})),blocked()));
  const personalConditions=list(s.personalConditions);
  for(const id of personalConditions)status.append(node("span",list(s.suppressedConditions).includes(id)?t("catalog.condition_suppressed",{name:t("condition."+id)}):t("condition."+id),"tag"));
  if(c.status!=="terminal"){
    const choices=personalConditionIDs.filter(id=>personalConditions.includes(id)||!list(s.conditionImmunities).includes(id)).map(id=>({
      value:id,label:t(personalConditions.includes(id)?"ui.remove_condition":"ui.add_condition",{name:t("condition."+id)})
    }));
    if(choices.length)status.append(button("ui.personal_conditions",()=>openDialog("ui.personal_conditions",[
      inputField("ui.personal_conditions","id",choices[0].value,{choices})
    ],f=>{
      const id=formValue(f,"id");
      return confirmed("set_personal_condition",{id,enabled:!personalConditions.includes(id)});
    }),blocked()));
  }
  if(s.cannotAct&&!s.incapacitated&&c.status==="active")status.append(node("p",t("ui.condition_cannot_act"),"muted"));
  if(c.status==="active"||s.incapacitated){
    const key=s.incapacitated?"ui.clear_incapacitated":"ui.set_incapacitated";
    status.append(row(node("span",s.incapacitated?t("ui.incapacitated"):""),
      button(key,()=>openDialog(key,[node("p",t("ui.incapacitated_help"))],()=>confirmed("set_incapacitated",{enabled:!s.incapacitated})),blocked()||!s.incapacitated&&list(s.conditionImmunities).includes("incapacitated"))));
  }
  if(list(s.conditionImmunities).length)status.append(node("p",t("inventory.condition_immunities",{types:list(s.conditionImmunities).map(id=>t("condition."+id)).join(", ")})));
  if(list(s.conditionSaveAdvantages).length)status.append(node("p",t("inventory.condition_save_advantages",{types:list(s.conditionSaveAdvantages).map(id=>t("condition."+id)).join(", ")})));
  for(const id of personalConditions){if(["blinded","charmed","deafened","frightened","grappled","invisible","paralyzed","petrified","prone","stunned","unconscious"].includes(id))status.append(node("small",t("condition.note_"+id),"muted"));}
  if(list(s.damageResistances).length)status.append(node("p",t("inventory.resistances",{types:list(s.damageResistances).map(id=>term(s,"damage",id,id)).join(", ")})));
  if(list(s.damageImmunities).length)status.append(node("p",t("inventory.immunities",{types:list(s.damageImmunities).map(id=>term(s,"damage",id,id)).join(", ")})));
  if(list(s.damageVulnerabilities).length)status.append(node("p",t("inventory.vulnerabilities",{types:list(s.damageVulnerabilities).map(id=>term(s,"damage",id,id)).join(", ")})));
  if(s.magicMissileImmune)status.append(node("p",t("inventory.magic_missile_immune")));
  if(spellEffects.length)status.append(node("h3",t("ui.active_spells")));
  for(const effect of spellEffects){
    const name=effect.id==="class-effect:sorcerer:innate-sorcery"?t("catalog.ability.sorcerer-innate"):effect.spellId.startsWith("stds-")?content(s,"stds-spells","v1","spell",effect.spellId,effect.spellId)+" · STDS":content(s,"srd-spells","v4","spell",effect.spellId,effect.spellId);
    const details=[
      effect.concentration?t("ui.spell_concentration"):"",
      effect.seconds?t("ui.effect_seconds",{seconds:number(effect.seconds)}):"",
      effect.untilDispelled?t("ui.until_dispelled"):""
    ].filter(Boolean);
    const end=button("ui.end_spell_effect",()=>openDialog("ui.end_spell_effect",[node("p",name)],()=>confirmed("end_spell_effect",{effectId:effect.id})),blocked());
    status.append(row(append(node("div"),node("strong",name),node("p",details.join(" · "),"muted")),end));
  }
  for(const effect of list(s.customEffects)){
    const catalogEffect=effect.id.match(/^custom-effect:catalog:(barbarian-rage|monk-empty-body|monk-superior-defense|monk-patient-defense):/);const effectName=catalogEffect?t("catalog.ability."+catalogEffect[1]):effect.name;
    const end=button("ui.end_spell_effect",()=>openDialog("ui.end_spell_effect",[node("p",effectName)],()=>confirmed("end_custom_item_effect",{effectId:effect.id})),blocked());
    const details=list(effect.triggers).map(tr=>t("inventory.expiration_trigger_"+tr.kind,{count:number(tr.remaining),condition:tr.kind==="condition_ended"?customConditionLabel(tr.key):""}));
    const controls=row(end);
    if(effect.save){
      const label=term(s,"ability",effect.save.stat,effect.save.stat)+" · "+t("inventory.action_dc")+": "+effect.save.dc;
      details.push(t("inventory.expiration_save")+" · "+label);
      const check=list(s.checks).find(c=>c.kind==="save"&&c.id===effect.save.stat);
      controls.append(button("inventory.effect_save",()=>openDialog("inventory.effect_save",[node("strong",effect.name),node("p",label),node("p",t("inventory.effect_save_confirm")), ...(check?.forcedFailure?[node("p",t("ui.automatic_failure_reason",{condition:t("condition."+check.forcedFailure)}))]:rollFields())],f=>confirmed("effect_save",{effectId:effect.id,...(check?.forcedFailure?{advantage:false,disadvantage:false,flat:"0"}:rollPayload(f))})),blocked()||c.status==="terminal"));
    }
    status.append(row(append(node("div"),node("strong",effectName),node("p",details.join(" · ")||t("inventory.expiration_manual"),"muted")),controls));
  }
  if(c.status==="unstable"){
    status.append(row(node("span",t("ui.successes")+": "+number(c.successes)),node("span",t("ui.failures")+": "+number(c.failures))),
      row(button("roll.death_save",()=>{const defy=s.profile.editionId==="2024"&&list(s.classes).some(x=>x.id==="fighter"&&x.subclassId==="champion"&&Number(x.level)>=18);openDialog("roll.death_save",[...(defy?[node("p",t("catalog.defy_death_hint"))]:[]),...rollFields()],f=>confirmed("death_save",{...rollPayload(f),...(defy?{advantage:true}:{})}));},blocked()),
      button("ui.stabilize",()=>openDialog("ui.stabilize",[checkField("ui.confirm_external","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("stabilize");}),blocked())));
  }
  return [panel("sheet.hit_points",node("div",number(h.current)+" / "+number(h.maximum),"hpbig"),meter,node("p",t("sheet.temporary_hp")+": "+number(h.temporary)),buttons),status];
}
function turnPanel(s){
  const q=s.turn, tracking=q.mode==="tracked";
  const p=panel("ui.turn_counts",row(node("strong",term(s,"phase",q.phase,q.phase)),button(tracking?"sheet.untrack":"sheet.track",()=>confirmed("tracking",{mode:tracking?"untracked":"tracked"}),blocked())));
  if(s.profile.editionId==="2024")p.append(row(node("span",t(s.heroicInspiration?"catalog.heroic_held":"catalog.heroic_empty")),button(s.heroicInspiration?"catalog.heroic_spend":"catalog.heroic_grant",()=>openDialog("catalog.heroic_title",[node("p",t(s.heroicInspiration?"catalog.heroic_external_hint":"catalog.heroic_grant_hint"),"muted"),checkField("ui.confirm_external","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("heroic_inspiration",{operation:s.heroicInspiration?"spend":"grant"});}),blocked())));
  if(s.rogueElusive)p.append(node("p",t("catalog.rogue_elusive"),"muted"));
  if(s.rogueBlindsense)p.append(node("p",t("catalog.rogue_blindsense",{distance:s.rogueBlindsense}),"muted"));
  if(s.thiefLegacyClimb)p.append(node("p",t("catalog.thief_legacy_climb",{bonus:sign(s.thiefJumpBonus||0)}),"muted"));
  if(s.thiefDexJump)p.append(node("p",t("catalog.thief_modern_climb",{distance:s.thiefClimbSpeed??0}),"muted"));
  if(s.thiefReflexes)p.append(node("p",t(s.profile.editionId==="2014"?"catalog.thief_reflexes_legacy":"catalog.thief_reflexes"),"muted"));
  if(s.championLongJumpBonus)p.append(node("p",t("catalog.champion_jump",{bonus:sign(s.championLongJumpBonus)}),"muted"));
  if(s.championCriticalMoveLimit)p.append(button("catalog.ability.fighter-remarkable-athlete",()=>openDialog("catalog.ability.fighter-remarkable-athlete",[node("p",t("catalog.champion_move_hint",{distance:s.championCriticalMoveLimit})),numField("catalog.tactical_shift_distance","distance","1")],f=>confirmed("champion_critical_move",{sequence:s.championCriticalSequence,distance:small(f,"distance",1,s.championCriticalMoveLimit)})),blocked()));
  if(s.heroicWarrior)p.append(node("p",t("catalog.heroic_warrior_hint"),"muted"));
  if(s.recklessActive)p.append(node("p",t("catalog.reckless_active"),"muted"));
  if(s.legacyFrenzyActive)p.append(node("p",t("catalog.legacy_frenzy_active"),"muted"));
  if(s.frenzyReady)p.append(node("p",t("catalog.frenzy_ready",{dice:s.frenzyDice}),"muted"));
  if(!tracking)return p;
  const own=q.phase==="own_turn";
  const restoration=s.profile.editionId==="2024"&&list(s.classes).some(x=>x.id==="monk"&&Number(x.level)>=10)?list(s.personalConditions).filter(id=>["charmed","frightened","poisoned"].includes(id)):[];
  const endTurn=()=>{
    const fields=[];
    if(restoration.length)fields.push(node("p",t("catalog.self_restoration_hint")),inputField("catalog.self_restoration","selfRestoration","",{choices:[{value:"",label:t("app.none")},...restoration.map(id=>({value:id,label:t("condition."+id)}))]}));
    if(s.legacyRageNeedsActivity)fields.push(node("p",t("catalog.legacy_rage_activity_hint"),"muted"),checkField("catalog.legacy_rage_activity","rageActivity"));
    if(!fields.length)return confirmed("end_turn");
    return openDialog("sheet.end_turn",fields,f=>{const id=formValue(f,"selfRestoration");return confirmed("end_turn",{...(id?{selfRestoration:id}:{}),...(s.legacyRageNeedsActivity&&checked(f,"rageActivity")?{rageActivity:true}:{})});});
  };
  p.append(row(button("sheet.start_turn",()=>openDialog("sheet.start_turn",[numField("ui.movement_before_exhaustion","movement",String(s.movementBeforeExhaustion??s.effectiveSpeed??s.baseSpeed??0))],f=>confirmed("start_turn",{sequence:nextSequence(q.sequence),movement:small(f,"movement",0,1000000)})),blocked()||own),
    button("sheet.end_turn",endTurn,blocked()||!own)));
  const counts=node("div","","counts");
  for(const [cost,available] of [["action",q.mainAvailable||q.surgeAvailable&&q.attacksRemaining===0],["bonus",q.bonusAvailable],["reaction",q.reactionAvailable]]){
    const b=node("button",term(s,"action",cost)+" · "+t(available?"sheet.available":"sheet.spent"));
    b.type="button"; b.disabled=blocked()||!available;b.addEventListener("click",()=>perform(()=>openDialog("ui.manual_confirm",[checkField("ui.confirm_external","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("spend_action",{cost,distance:0});})));counts.append(b);
  }
  if(q.surgeAvailable)p.append(node("p",t("catalog.surge_available"),"muted"));
  if(q.flurryRemaining)p.append(node("p",t("catalog.flurry_remaining",{amount:number(q.flurryRemaining)}),"muted"));
  p.append(counts,row(node("span",t("ui.remaining_attacks")+": "+number(q.attacksRemaining)+" / "+number(q.attacksPerAction)),button("roll.weapon",()=>confirmed("spend_action",{cost:"attack_part",distance:0}),blocked()||!own||(!q.mainAvailable&&!q.surgeAvailable&&q.attacksRemaining===0))),
    row(node("span",term(s,"action","movement")+": "+number(q.movementRemaining)),button("ui.distance",()=>openDialog("ui.distance",[numField("ui.distance","distance")],f=>confirmed("spend_action",{cost:"movement",distance:small(f,"distance",1,q.movementRemaining)})),blocked()||!own||q.movementRemaining===0)));
  return p;
}
function statsPanel(s){
  const p=panel("sheet.abilities");
  for(const stat of ["str","dex","con","int","wis","cha"]){
    const checks=list(s.checks).filter(c=>c.stat===stat);
    const ability=checks.find(c=>c.kind==="ability");
    const box=node("div","","ability");
    box.append(row(node("strong",term(s,"ability",stat),"abilityhead"),node("strong",number(s.abilities[stat])+" · "+sign(s.modifiers[stat.toUpperCase()]??s.modifiers[stat]??ability.total))));
    for(const change of list(s.abilityItemChanges).filter(change=>change.stat===stat)){
      const source=contributionName(s,{id:change.sourceId,name:change.sourceName});
      box.append(node("p",t("ui.ability_item_change",{source,base:number(change.before)}),"muted"));
    }
    for(const c of checks){
      const label=c.kind==="ability"?t("ui.ability_mode"):c.kind==="save"?t("sheet.saves"):term(s,"skill",c.id,c.id);
      const proficiency=list(c.contributions).find(x=>x.id==="proficiency");
      const rank=proficiency&&BigInt(proficiency.value)>0n?(BigInt(proficiency.value)===2n*BigInt(s.proficiency)?"ui.expertise":"ui.trained"):"";
      const b=node("button",sign(c.total));b.type="button";b.disabled=blocked();b.setAttribute("aria-label",label+" "+sign(c.total));b.addEventListener("click",()=>perform(()=>openCheck(c)));
      box.append(row(append(node("span"),node("span",label),...(rank?[node("small"," · "+t(rank),"muted")]:[])),b));
    }
    p.append(box);
  }
  return p;
}
function ownedWeaponName(s,w){
  const item=list(s.items).find(i=>i.id===w.itemId);
  return item?itemName(s,item):content(s,w.catalogId,w.catalogVersion,"weapon",w.weaponId,w.name);
}
function cunningStrikeText(s,c){
  const details=[t("catalog.cunning_"+c.id),t("catalog.cunning_cost",{dice:number(c.diceCost)})];
  if(c.saveStat)details.push(term(s,"ability",c.saveStat)+" · "+t("inventory.action_dc")+": "+number(c.saveDc));
  details.push(t("catalog.cunning_detail_"+c.id));
  return details.join(" · ");
}
function brutalStrikeFields(s){
  if(!list(s.brutalStrikeOptions).length)return [];
  return [node("p",t("catalog.brutal_strike_hint",{dice:s.brutalStrikeDice,count:s.brutalStrikeDice}),"muted"),...s.brutalStrikeOptions.flatMap(id=>[checkField("catalog.brutal_"+id,"brutal-"+id),node("small",t("catalog.brutal_detail_"+id),"muted")])];
}
function brutalStrikeChoices(s,f){return list(s.brutalStrikeOptions).filter(id=>checked(f,"brutal-"+id));}
function weaponDialog(s,w){
  const ammo=list(s.items).filter(i=>i.origin?.id===w.ammunitionId);
  const properties=list(w.properties), has=x=>properties.includes(x);
  const modeChoices=[{value:w.kind,label:term(s,"weapon_kind",w.kind,w.kind)}];
  if(w.kind==="melee"&&has("thrown"))modeChoices.push({value:"ranged",label:t("ui.thrown")});
  const handChoices=has("two-handed")?[{value:"2",label:t("ui.two_hands")}]:[{value:"1",label:t("ui.one_hand")},...(has("versatile")?[{value:"2",label:t("ui.two_hands")}]:[])];
  const fields=[
    inputField("ui.attack_mode","mode",w.kind,{choices:modeChoices}),
    numField("ui.distance","distance",w.kind==="ranged"?String(w.normalRange||30):"5"),
    inputField("ui.hands","hands",handChoices[0].value,{choices:handChoices}),
    checkField("roll.advantage","advantage"),checkField("roll.disadvantage","disadvantage"),
    checkField("ui.close_enemy","closeEnemy"),
    inputField("roll.target_ac_optional","targetAc"),checkField("ui.confirm_external","confirmed")];
  if(s.recklessAvailable)fields.push(checkField("catalog.reckless_attack","reckless"),node("p",t("catalog.reckless_hint"),"muted"));
  if(s.studiedAttacksAvailable)fields.push(checkField("catalog.studied_attack","studiedAttack"),node("p",t("catalog.studied_attack_hint"),"muted"));
  if(s.legacyFrenzyAvailable&&w.kind==="melee")fields.push(checkField("catalog.legacy_frenzy_attack","legacyFrenzyAttack"));
  if(s.retaliationAvailable&&w.kind==="melee")fields.push(checkField("catalog.retaliation_attack","retaliation"),node("p",t("catalog.retaliation_attack_hint"),"muted"));
  if(s.frenzyDice){fields.push(node("p",t("catalog.frenzy_hint",{dice:s.frenzyDice}),"muted"));if(s.turn.mode==="untracked")fields.push(checkField("catalog.frenzy_confirm","frenzy"));}
  fields.push(...brutalStrikeFields(s));
  const rogue=list(s.classes).find(c=>c.id==="rogue");
  if(rogue&&(s.turn.mode==="untracked"||s.turn.reactionAvailable))fields.push(checkField("catalog.rogue_reaction_attack","reactionAttack"),node("p",t("catalog.rogue_reaction_attack_hint"),"muted"));
  if(rogue&&(has("finesse")||w.kind==="ranged")){
    if(s.turn.sneakAttackUsed)fields.push(node("p",t("catalog.sneak_attack_used"),"muted"));
    else{
      fields.push(checkField("catalog.sneak_attack","sneakAttack"),checkField(s.profile.editionId==="2024"?"catalog.sneak_attack_ally_2024":"catalog.sneak_attack_ally","sneakAttackAlly"),node("p",t("catalog.sneak_attack_hint",{dice:Math.ceil(Number(rogue.level)/2)}),"muted"));
      const options=cunningStrikeOptions(s.profile,Number(rogue.level),rogue.subclassId==="thief");
      if(options.length){
        const section=node("fieldset","","advance-section");
        section.append(node("legend",t("catalog.cunning_strike")),node("p",t("catalog.cunning_hint",{count:Number(rogue.level)>=11?2:1,dice:Math.ceil(Number(rogue.level)/2)}),"muted"));
        for(const x of options){
          section.append(checkField("catalog.cunning_"+x.id,"cunning-"+x.id),node("small",t("catalog.cunning_cost",{dice:number(x.cost)})+" · "+t("catalog.cunning_detail_"+x.id),"muted"));
        }
        section.append(checkField("catalog.cunning_kit","cunningPoisonKit"),checkField("catalog.cunning_size","cunningTripEligible"));
        fields.push(section);
      }
    }
  }
  const variants=list(list(s.items).find(i=>i.id===w.itemId)?.details.attacks);
  if(variants.length)fields.unshift(inputField("inventory.custom_attack_select","attackId","",{choices:[{value:"",label:t("inventory.custom_attack_default")},...variants.map(a=>({value:a.id,label:a.name}))]}));
  if(has("finesse")||w.martialArts)fields.push(inputField("ui.attack_ability","stat","",{choices:[{value:"",label:t("ui.default_ability")},{value:"str",label:term(s,"ability","str")},{value:"dex",label:term(s,"ability","dex")}]}));
  if(w.martialArts&&w.catalogId==="srd-weapons"&&list(s.items).find(i=>i.id===w.itemId)?.origin)fields.push(inputField("catalog.monk_damage_die","monkDamageDie","",{choices:[{value:"",label:t("catalog.monk_die_auto")},{value:"native",label:t("catalog.monk_die_native")},{value:"martial",label:t("catalog.monk_die_martial")}]}));
  if(has("light")){
    const other=list(s.weapons).filter(i=>i.itemId!==w.itemId&&list(i.properties).includes("light"));
    fields.push(inputField("ui.other_weapon","otherItemId","",{choices:[{value:"",label:t("app.none")},...other.map(i=>({value:i.itemId,label:ownedWeaponName(s,i)}))]}),checkField("ui.light_extra","lightExtra"));
    if(w.mastery==="nick")fields.push(checkField("ui.use_nick","useNick"));
  }
  if(w.mastery)fields.push(checkField("ui.use_mastery","useMastery"));
  if(w.ammunitionId)fields.push(inputField("ui.ammunition","ammo",ammo[0]?.id||"",{choices:[{value:"",label:t("app.none")},...ammo.map(i=>({value:i.id,label:itemName(s,i)+" × "+number(i.quantity)}))]}));
  openDialog("ui.preview_attack",fields,async f=>{
    if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);
    const target=String(formValue(f,"targetAc")).trim();
    const payload={confirmed:true,itemId:w.itemId,mode:formValue(f,"mode"),hands:small(f,"hands",1,2),distance:small(f,"distance",0,1000000),advantage:checked(f,"advantage"),disadvantage:checked(f,"disadvantage"),
      ...(target?{targetAc:decimal(target)}:{}),...(formValue(f,"ammo")?{ammunitionItemId:formValue(f,"ammo")}:{})};
    for(const key of ["stat","otherItemId","attackId","monkDamageDie"])if(formValue(f,key))payload[key]=formValue(f,key);
    for(const key of ["closeEnemy","lightExtra","useNick","useMastery","sneakAttack","sneakAttackAlly","reckless","frenzy","legacyFrenzyAttack","retaliation","reactionAttack","studiedAttack"])if(checked(f,key))payload[key]=true;
    const brutal=brutalStrikeChoices(s,f);if(brutal.length)payload.brutalStrikes=brutal;
    if(rogue)Object.assign(payload,cunningStrikePayload(s.profile,Number(rogue.level),f,rogue.subclassId==="thief"));
    const v=await controller.preview(payload);
    const notes=[...(v.attackName?[node("h3",v.attackName)]:[]),node("p",t("ui.attack_bonus")+": "+sign(v.attackBonus)),
      ...list(v.damage).slice(0,1).map(c=>node("p",damagePropertyText(s,c))),
      node("p",t("ui.attack_dice")+": "+number(v.normalDiceCount)+"d"+number(v.diceSides)+" / "+number(v.criticalDiceCount)+"d"+number(v.diceSides)),
      node("p",t("ui.critical_threshold",{value:number(v.criticalThreshold)})),
      node("p",v.available?t("sheet.available"):t("block."+v.reason)),node("p",t("ui.no_auto_effects"),"muted")];
    if(v.cost)notes.push(node("p",term(s,"action",v.cost,v.cost)));
    if(v.available&&!target)notes.push(node("p",t("roll.unknown_target_hint"),"muted"));
    if(v.available)notes.push(node("p",t("ui.manual_attack_help"),"muted"),inputField("ui.d20_faces","attackFaces"),inputField("ui.damage_faces","damageFaces"),inputField("ui.reroll_faces","rerolls"));
    const additional=list(v.damage).slice(1);
    for(const c of additional)notes.push(node("p",damagePropertyText(s,c)));
    for(const c of list(v.cunningStrikes))notes.push(node("p",cunningStrikeText(s,c)));
    if(v.available&&additional.some(c=>c.dice))notes.push(inputField("inventory.extra_damage_faces","extraDamageFaces"));
    $("fields").replaceChildren(...notes);
    dialogAction=f=>command("weapon_attack",weaponDicePayload(payload,v,f));
    const submit=$("dialog-form").querySelector('[type=submit]');
    submit.disabled=!v.available;
    submit.dataset.i18n="ui.attack_roll";submit.textContent=t("ui.attack_roll");
    return "keep";
  });
}
function personalAbilityDialog(s,group){
  const key=group?"inventory.personal_edit":"inventory.personal_create",id=group?.id||crypto.randomUUID();
  const editor=customActionEditor(s,null,list(group?.actions));
  openDialog(key,[inputField("inventory.personal_name","name",group?.name||""),
    numField("inventory.personal_base","base",String(group?.base??0)),
    numField("inventory.personal_level","perLevel",String(group?.perLevel??0)),
    inputField("inventory.personal_level_source","levelClassId",group?.levelClassId||"",{choices:[{value:"",label:t("inventory.personal_character_level")},...list(s.classes).map(c=>({value:c.id,label:className(s,c.id)}))]}),
    numField("inventory.personal_proficiency","perProficiency",String(group?.perProficiency??1)),
    inputField("inventory.custom_charge_recovery","recovery",group?.recovery||"long_rest",{choices:["short_rest","long_rest","none"].map(value=>({value,label:t("inventory.custom_charge_event_"+value)}))}),
    node("p",t("inventory.personal_capacity_hint"),"muted"),editor.root],f=>confirmed("save_personal_abilities",{groupId:id,name:String(formValue(f,"name")).trim(),base:small(f,"base",0,100),perLevel:small(f,"perLevel",0,5),levelClassId:formValue(f,"levelClassId"),perProficiency:small(f,"perProficiency",0,5),recovery:formValue(f,"recovery"),actions:editor.read(f)}));
}
function personalAbilityPanel(s){
  const p=panel("inventory.personal_abilities",button("inventory.personal_create",()=>personalAbilityDialog(s),blocked()||!canBookkeep(s)));
  for(const group of list(s.personalAbilities)){
    const controls=row(button("inventory.personal_edit",()=>personalAbilityDialog(s,group),blocked()||!canBookkeep(s)),
      button("inventory.personal_remove",()=>openDialog("inventory.personal_remove",[node("p",group.name)],()=>confirmed("remove_personal_abilities",{groupId:group.id})),blocked()||!canBookkeep(s)));
    const block=append(node("section","","stack"),row(node("strong",group.name),node("span",number(group.remaining)+" / "+number(group.capacity)),controls),node("small",t("inventory.custom_charge_event_"+group.recovery),"muted"));
    for(const ability of list(group.actions)){
      block.append(row(node("span",ability.name+" · "+t("inventory.custom_charge_cost_"+ability.cost)+" · "+number(ability.charges)),button("inventory.custom_ability_use",()=>customActionUseDialog(s,group,ability,true),blocked()||s.cannotAct||ability.charges>group.remaining||!customChargeAvailable(s,ability))));
    }
    p.append(block);
  }
  return p;
}
function beastName(b){return t("shape.beast."+b.id);}
function wildShapePanel(s){
  const w=s.wildShape;if(!w)return null;
  const p=panel("shape.title"),known=list(w.known),forms=list(w.forms),modern=s.profile.editionId==="2024",disabled=blocked()||s.cannotAct;
  const name=id=>{const b=forms.find(x=>x.id===id);return b?beastName(b):id;};
  p.append(node("p",w.unlimited?t("shape.unlimited"):t("catalog.remaining",{amount:number(w.remaining)})));
  if(modern){
    p.append(node("p",t("shape.known",{count:known.length,max:w.knownLimit})+": "+known.map(name).join(", ")));
    const available=forms.filter(b=>!known.includes(b.id)),choices=available.map(b=>({value:b.id,label:beastName(b)+" · CR "+(b.crQuarter/4)}));
    if(available.length&&known.length<w.knownLimit)p.append(button("shape.learn",()=>openDialog("shape.learn",[inputField("shape.form","formId",choices[0].value,{choices}),node("p",t("shape.confirm_seen"),"muted")],f=>confirmed("wild_shape",{operation:"learn",formId:formValue(f,"formId")})),disabled||Boolean(w.active)||s.turn.mode!=="untracked"));
    if(available.length&&known.length&&w.replaceAllowed)p.append(button("shape.replace",()=>openDialog("shape.replace",[inputField("shape.old_form","replaceId",known[0],{choices:known.map(id=>({value:id,label:name(id)}))}),inputField("shape.form","formId",choices[0].value,{choices}),node("p",t("shape.confirm_seen"),"muted")],f=>confirmed("wild_shape",{operation:"learn",formId:formValue(f,"formId"),replaceId:formValue(f,"replaceId")})),disabled||Boolean(w.active)||s.turn.mode!=="untracked"));
  }
  const eligible=forms.filter(b=>!modern||known.includes(b.id)),options=eligible.map(b=>({value:b.id,label:beastName(b)+" · CR "+(b.crQuarter/4)+" · AC "+b.ac}));
  if(options.length)p.append(button("shape.enter",()=>openDialog("shape.enter",[inputField("shape.form","formId",options[0].value,{choices:options}),node("p",t("shape.confirm_seen"),"muted"),node("p",t("shape.limitations"),"muted")],f=>confirmed("wild_shape",{operation:"enter",formId:formValue(f,"formId")})),disabled||!w.unlimited&&BigInt(w.remaining)<=0n||s.turn.mode==="tracked"&&!(modern?s.turn.bonusAvailable:s.turn.mainAvailable)));
  if(w.active){
    const b=w.active;p.append(node("h3",beastName(b)),node("p",t("shape.duration",{seconds:number(w.seconds)})+" · AC "+b.ac+" · "+Object.entries(b.speeds).map(([id,value])=>t("shape.speed."+id)+": "+number(value)).join(", ")),button("shape.revert",()=>confirmed("wild_shape",{operation:"revert"}),disabled||s.turn.mode==="tracked"&&!s.turn.bonusAvailable));
    if(!modern)p.append(node("p",t("shape.original_hp",{current:number(s.session.hp.current),maximum:number(s.session.hp.maximum)}),"muted"));
    for(const a of list(b.actions)){
      const card=append(node("div"),node("strong",a.name),node("p",a.text,"muted"));
      if(a.timing==="ACTION"&&a.damage&&a.attackBonus!==undefined)card.append(button("shape.attack",()=>openDialog("shape.attack",[node("strong",a.name+" · "+sign(a.attackBonus)),node("p",a.text),inputField("inventory.action_target_ac","targetAc"),checkField("roll.advantage","advantage"),checkField("roll.disadvantage","disadvantage"),inputField("ui.d20_faces","attackFaces"),inputField("inventory.action_damage_faces","damageFaces"),node("p",t("shape.attack_hint"),"muted")],f=>{const roll={advantage:checked(f,"advantage"),disadvantage:checked(f,"disadvantage")},ac=String(formValue(f,"targetAc")).trim();if(ac)roll.targetAc=integer(ac,0,100);for(const [k,max] of [["attackFaces",20],["damageFaces",100]]){const faces=parseFaces(String(formValue(f,k)),max);if(faces)roll[k]=faces;}return confirmed("wild_shape",{operation:"attack",attackId:a.id,roll});}),disabled||s.turn.mode==="tracked"&&!s.turn.mainAvailable));
      const cost={ACTION:"action",BONUS_ACTION:"bonus",REACTION:"reaction"}[a.timing];
      if(cost)card.append(button("shape.use_action",()=>openDialog("shape.use_action",[node("strong",a.name),node("p",a.text),node("p",t("inventory.custom_charge_cost_"+cost)),node("p",t("shape.manual_confirm"),"muted")],()=>confirmed("wild_shape",{operation:"use_action",attackId:a.id})),disabled||!customChargeAvailable(s,{cost})));
      p.append(card);
    }
    for(const trait of list(b.traits))p.append(append(node("div"),node("strong",trait.name),node("p",trait.text,"muted")));
    p.append(node("p",t("shape.limitations"),"muted"));
  }
  return p;
}
function actionPanel(s){
  const p=panel("sheet.attacks",button("roll.free",freeRoll,blocked()));
  const shape=wildShapePanel(s);if(shape)p.append(shape);
  if(s.monkTranquilityDc)p.append(node("p",t("catalog.monk_tranquility_active",{dc:s.monkTranquilityDc}),"muted"));
  for(const entry of list(s.catalogAbilities)){
    const a=entry.action,details=[t("inventory.custom_charge_cost_"+a.cost),entry.poolId?t("catalog.remaining",{amount:number(entry.remaining)}):"",entry.dieSides?"d"+entry.dieSides:"",entry.magicalDamage?t("catalog.monk_magical_strike"):""].filter(Boolean);
    const label=append(node("div"),node("strong",t("catalog.ability."+entry.id)),node("small",details.join(" · "),"muted"));
    p.append(row(label,button("catalog.use",()=>customActionUseDialog(s,null,a,false,entry),blocked()||s.cannotAct||entry.usedThisTurn||Number(entry.remaining)<a.charges||!customChargeAvailable(s,a))));
  }
  const pendingWeapon=weaponConfirmationControls(s);if(pendingWeapon)p.append(pendingWeapon);
  for(const w of list(s.weapons)){
    p.append(row(node("span",ownedWeaponName(s,w)+" · "+w.baseDice.count+"d"+w.baseDice.sides),button("ui.preview_attack",()=>weaponDialog(s,w),blocked())));
  }
  if(!list(s.weapons).length)p.append(node("p",t("ui.no_weapons"),"muted"));
  for(const f of list(s.features))if(f.id==="second-wind")p.append(row(node("span",feature(s,f.id)),button("ui.feature_second_wind",()=>openDialog("ui.feature_second_wind",[numField("ui.face","face","1"),...(s.tacticalShiftLimit?[node("p",t("catalog.tactical_shift_hint",{distance:s.tacticalShiftLimit})),numField("catalog.tactical_shift_distance","shiftDistance","0")]:[])],x=>confirmed("second_wind",{face:small(x,"face",1,10),...(s.tacticalShiftLimit?{shiftDistance:small(x,"shiftDistance",0,s.tacticalShiftLimit)}:{})})),blocked())));
  if(list(s.session.resources).some(x=>x.pool.definition.id==="origin:dwarf:stonecunning"))p.append(button("ui.stonecunning",()=>openDialog("ui.stonecunning",[checkField("ui.confirm_external","confirmed")],x=>{if(!checked(x,"confirmed"))throw new APIError("invalid_request",400);return confirmed("stonecunning");}),blocked()));
  return p;
}
function temporarySpellFields(formula){
  if(!formula)return [];
  return [
    node("p",t("ui.spell_temporary_formula",{formula:formula.count+"d4 + "+formula.flat})),
    inputField("ui.spell_effect_faces","effectFaces"),
    inputField("ui.spell_temporary_choice","temporaryChoice","higher",{choices:[
      {value:"higher",label:t("ui.spell_keep_higher")},
      {value:"keep",label:t("ui.spell_keep_current")},
      {value:"replace",label:t("ui.replace_temporary")}
    ]})
  ];
}
function temporarySpellPayload(f, formula){
  if(!formula)return {};
  const faces=parseFaces(String(formValue(f,"effectFaces")),4);
  const choice=formValue(f,"temporaryChoice");
  return {...(faces?{effectFaces:faces}:{}),...(choice==="higher"?{}:{temporaryChoice:choice})};
}
function spellMetamagicFields(s,o){
  const ids=list(o.metamagic);
  if(!ids.length)return [];
  const fields=[node("h3",t("ui.cast_metamagic")),...ids.map(id=>inputField("metamagic."+id,"meta-"+id,"",{type:"checkbox",label:t("metamagic."+id)+" · "+number(o.metamagicCosts[id])+" · "+t("metamagic.hint."+id+"."+s.profile.editionId)}))];
  if(o.freeMetamagic)fields.push(inputField("ui.metamagic_free","freeMetamagic","",{choices:[{value:"",label:t("app.none")},...ids.map(id=>({value:id,label:t("metamagic."+id)}))]}));
  if(ids.some(id=>!["quickened","extended"].includes(id)))fields.push(node("p",t("ui.metamagic_external"),"muted"),checkField("ui.metamagic_confirm","confirmMetamagic"));
  if(ids.includes("transmuted")){
    const choices=[{value:"",label:t("app.none")},...["acid","cold","fire","lightning","poison","thunder"].map(value=>({value,label:term(s,"damage",value,value)}))];
    fields.push(inputField("ui.metamagic_from","damageFrom","",{choices}),inputField("ui.metamagic_to","damageTo","",{choices}));
  }
  return fields;
}
function spellMetamagicPayload(o,f){
  const ids=list(o.metamagic).filter(id=>checked(f,"meta-"+id));
  if(!ids.length)return {};
  const free=formValue(f,"freeMetamagic");
  return {additionalMetamagic:ids,...(free?{freeMetamagic:free}:{}),...(ids.some(id=>!["quickened","extended"].includes(id))?{confirmMetamagic:checked(f,"confirmMetamagic")}:{}),...(ids.includes("transmuted")?{damageFrom:formValue(f,"damageFrom"),damageTo:formValue(f,"damageTo")}:{})};
}
function spellPanel(s){
  const p=panel("nav.spells"), search=node("input"), filter=node("select"), results=node("div");
  if(s.lastMetamagic){const m=s.lastMetamagic;p.append(node("p",t("ui.metamagic_last",{name:content(s,"srd-spells","v4","spell",m.spellId,m.spellId),choice:list(m.choices).map(id=>t("metamagic."+id)).join(", "),cost:number(m.cost),level:number(m.effectiveLevel)})+(m.damageTo?" · "+term(s,"damage",m.damageFrom,m.damageFrom)+" → "+term(s,"damage",m.damageTo,m.damageTo):""),"muted"));}
  search.type="search";search.value=spellQuery;search.placeholder=t("ui.search_spells");search.setAttribute("aria-label",t("ui.search_spells"));
  filter.setAttribute("aria-label",t("ui.spell_filter"));
  for(const [id,label] of [["all","ui.all_spells"],["cantrip","spell.cantrip"],["available","ui.has_uses"]]){
    const option=node("option",t(label));option.value=id;filter.append(option);
  }
  filter.value=spellFilter;
  for(const slot of list(s.createdSpellSlots))p.append(node("p",t("catalog.created_slot_count",{level:number(slot.level),count:number(slot.count)}),"muted"));
  p.append(append(node("div","","spell-filters"),search,filter),results);
  function show(){
  results.replaceChildren();
  const groups=new Map(), namespaces=new Map();
  for(const spell of list(s.spells)){
    const key=spell.catalogId+"/"+spell.catalogVersion;
    if(spellQuery.trim()){
      if(!namespaces.has(key))namespaces.set(key,new Set(loc.search(s.profile,spell.catalogId,spell.catalogVersion,"spell",spellQuery).map(x=>x.id)));
      if(!namespaces.get(key).has(spell.id)&&!spell.name.toLocaleLowerCase().includes(spellQuery.trim().toLocaleLowerCase()))continue;
    }
    if(spellFilter==="cantrip"&&spell.level!==0)continue;
    if(spellFilter==="available"&&!list(spell.modes).some(mode=>list(mode.options).some(o=>!o.poolId||BigInt(o.remaining)>0n)))continue;
    if(!groups.has(spell.level))groups.set(spell.level,[]);groups.get(spell.level).push(spell);
  }
  for(const [level,spells] of [...groups].sort(([a],[b])=>a-b)){
    results.append(node("h3",level===0?t("spell.cantrip"):t("spell.level",{level:number(level)})));
    for(const spell of spells){
      const name=content(s,spell.catalogId,spell.catalogVersion,"spell",spell.id,spell.name)+(spell.catalogId==="stds-spells"?" · STDS":"");
      const box=append(node("div","","spell"),node("strong",name),node("p",term(s,"action",spell.timing,spell.timing)+" · "+term(s,"school",spell.school,spell.school),"muted"));
      if(spell.castingTime||spell.duration)box.append(node("p",[spell.castingTime,spell.range,spell.components,spell.duration,spell.concentration?t("ui.spell_concentration"):"",spell.ritual?t("ui.spell_ritual"):""].filter(Boolean).join(" · "),"muted"));
      if(spell.catalogId==="stds-spells"&&spell.description){
        const has=field=>loc.hasContent(s.profile,spell.catalogId,spell.catalogVersion,"spell",spell.id,field);
        const rules=(field,original)=>has(field)?loc.content(s.profile,spell.catalogId,spell.catalogVersion,"spell",spell.id,field,original):original;
        const translated=loc.locale==="ru"&&has("description")&&(!spell.higherLevel||has("higher-level"));
        const body=node("p",rules("description",spell.description));body.style.whiteSpace="pre-wrap";
        const detail=append(node("details","","calculation"),node("summary",t(translated?"ui.stds_rules_translated":"ui.stds_rules_text")),body);
        if(spell.higherLevel){const higher=node("p",rules("higher-level",spell.higherLevel));higher.style.whiteSpace="pre-wrap";detail.append(node("strong",t("ui.stds_higher_level")),higher);}
        detail.append(node("small",t("ui.stds_attribution"),"muted"));box.append(detail);
      }
      for(const mode of list(spell.modes)){
        const modes=list(mode.options);
        const info=[term(s,"ability",mode.ability,mode.ability),t("ui.source")+": "+(mode.source==="class"?className(s,mode.sourceId):term(s,"source",mode.source,mode.source))];
        if(mode.attackBonus!==undefined)info.push(t("spell.attack_bonus")+" "+sign(mode.attackBonus));
        if(mode.attackAdvantage)info.push(t("roll.advantage"));
        if(mode.saveDc!==undefined)info.push(t("spell.save_dc")+" "+number(mode.saveDc)+(spell.saveStat?" · "+term(s,"ability",spell.saveStat,spell.saveStat):""));
        box.append(node("p",info.join(" · "),"muted"));
        for(const o of modes){
          const label=o.poolId?t(o.poolId.startsWith("magic:created-slot:")?"catalog.created_slot_level":"ui.cast_level",{level:number(o.level)})+" · "+number(o.remaining):t("ui.no_slot");
          const duration=o.durationOverride;
          if(duration){
            const text=duration.untilDispelled?t("ui.until_dispelled"):t("ui.duration_seconds",{seconds:number(duration.seconds)});
            box.append(node("p",[label,text,duration.concentration?t("ui.spell_concentration"):""].filter(Boolean).join(" · "),"muted"));
          }
          const effects=list(o.effects).filter(e=>e.kind!=="manual").map(e=>{
            const formula=(e.count?e.count+"d"+e.sides:"")+(e.flat?(e.flat>0?"+":"")+e.flat:"")+(e.type?" "+term(s,"damage",e.type,e.type):"");
            const refs=["stds-periodic","stds-periodic-half","stds-initial-hit","stds-initial-half","stds-per-hit","stds-damage-unconditional","stds-pool-healing","stds-half-on-miss","stds-use-half","stds-repeat-action-half"];
            return formula+(refs.includes(e.ruleRef)?" ("+t("spell.rule."+e.ruleRef)+")":"");
          }).filter(Boolean).join(" · ");
          box.append(row(node("span",label+" "+effects),button("spell.cast",()=>openDialog("spell.cast",[node("p",name+" · "+label),node("p",t("ui.spell_cast_effects")),checkField("ui.confirm_external","confirmed"),checkField("ui.reaction_confirmed","reaction"),...(spell.selectSelf?[checkField("ui.spell_self","self")]:[]),...temporarySpellFields(o.temporaryHp),...spellMetamagicFields(s,o)],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("cast",{accessId:mode.accessId,poolId:o.poolId,reactionConfirmed:checked(f,"reaction"),...(spell.selectSelf?{self:checked(f,"self")}:{}),...temporarySpellPayload(f,o.temporaryHp),...spellMetamagicPayload(o,f)});}),blocked()||s.armorConsequences?.spellcastingBlocked||spell.timing==="other"&&s.turn.mode==="tracked"||Boolean(o.poolId)&&BigInt(o.remaining)<=0n)));
        }
      }
      results.append(box);
    }
  }
  if(!groups.size)results.append(node("p",t(list(s.spells).length?"ui.no_spell_matches":"ui.no_spells"),"muted"));
  }
  search.addEventListener("input",()=>{spellQuery=search.value;show();});
  filter.addEventListener("change",()=>{spellFilter=filter.value;show();});
  show();
  return p;
}
const className=(s,id)=>content(s,"srd-progression","v1","class",id,id);
const weaponName=(s,id)=>content(s,"srd-weapons","v1","weapon",id,id);
const spellName=(s,book,spell)=>spell.id.startsWith("stds-")?content(s,"stds-spells","v1","spell",spell.id,spell.name)+" · STDS":content(s,book.catalogId==="srd-stds-spells"?"srd-spells":book.catalogId,book.catalogId==="srd-stds-spells"?"v4":book.catalogVersion,"spell",spell.id,spell.name);
function namedCheck(name,label,checked=false){
  const field=checkField("app.confirm",name,checked);
  field.querySelector("span").textContent=label;
  return field;
}
function stage(fields,key,action){
  $("fields").replaceChildren(...fields);
  const submit=$("dialog-form").querySelector('[type=submit]');
  submit.dataset.i18n=key;submit.textContent=t(key);submit.disabled=false;
  dialogAction=action;
  return "keep";
}
function poolChangeName(s,pool){
  const old=[...list(s.session.hitDice),...list(s.session.resources)].find(x=>x.pool.definition.id===pool.id);
  if(old)return resourceName(s,old.pool);
  if(pool.id.startsWith("hit-dice:"))return term(s,"resource","hit-dice")+" · "+className(s,pool.id.split(":").at(-1));
  if(pool.id.startsWith("magic:slot:"))return t("spell.level",{level:number(pool.id.split(":").at(-1))});
  if(pool.id.includes("second-wind"))return term(s,"resource","second-wind",pool.name);
  return pool.name;
}
function advancementSummary(s,next){
  const rows=[node("p",t("ui.advancement_preview_notice"),"muted"),row(node("span",t("sheet.level",{level:""}).trim()),node("strong",number(s.level)+" → "+number(next.level))),
    row(node("span",t("sheet.hit_points")),node("strong",number(s.session.hp.current)+"/"+number(s.session.hp.maximum)+" → "+number(next.session.hp.current)+"/"+number(next.session.hp.maximum))),
    row(node("span",t("sheet.armor_class")),node("strong",number(s.armorClass)+" → "+number(next.armorClass))),
    row(node("span",t("sheet.proficiency")),node("strong",sign(s.proficiency)+" → "+sign(next.proficiency)))];
  for(const stat of ["str","dex","con","int","wis","cha"])if(s.abilities[stat]!==next.abilities[stat])rows.push(row(node("span",term(s,"ability",stat)),node("strong",number(s.abilities[stat])+" → "+number(next.abilities[stat]))));
  const before=[...list(s.session.hitDice),...list(s.session.resources)];
  for(const e of [...list(next.session.hitDice),...list(next.session.resources)]){
    const p=e.pool,b=before.find(x=>x.pool.definition.id===p.definition.id)?.pool;
    if(!b||b.state.capacity!==p.state.capacity||b.state.remaining!==p.state.remaining)rows.push(row(node("span",resourceName(next,p)),node("strong",(b?number(b.state.remaining)+"/"+number(b.state.capacity):"—")+" → "+number(p.state.remaining)+"/"+number(p.state.capacity))));
  }
  const added=list(next.features).filter(f=>!list(s.features).some(old=>old.id===f.id));
  if(added.length)rows.push(append(node("section","","advance-section"),node("h3",t("nav.features")),...added.map(f=>node("p",feature(next,f.id)))));
  return rows;
}
// These controls retain native form semantics: the existing validated payload
// builders and server previews remain the single source of advancement rules.
function advanceCards(title,name,options,value=""){
  const group=node("fieldset","","advance-section"),grid=node("div","","advance-cards");
  group.append(node("legend",title),grid);
  for(const o of options){
    const radio=node("input");radio.type="radio";radio.name=name;radio.value=o.value;
    radio.checked=o.value===value;radio.disabled=!!o.disabled;radio.required=true;
    const label=append(node("label","","advance-card"),radio,append(node("span"),node("strong",o.label)));
    if(o.detail)label.lastChild.append(node("small",o.detail));
    grid.append(label);
  }
  return group;
}
// Filters native cards only. Hidden selected radios remain selected and
// server payload validation is unchanged. Every choice section owns its filter.
function advanceSourceCards(s,title,name,options,value=""){
  const group=advanceCards(title,name,options,value);
  const items=options.map(o=>({id:o.value,sourceId:o.sourceId}));
  const catalog={sources:list(s.development?.sources)},groups=catalogSourceGroups(catalog,items);
  const picker=node("select");picker.setAttribute("aria-label",t("creator.source"));
  const add=(parent,id,label)=>{const o=node("option",label);o.value=id;parent.append(o);};
  add(picker,"",t("creator.source_all"));
  for(const g of groups){
    const label=g.id==="core"?t("creator.source_core"):g.name;
    add(picker,"group:"+g.id,label);
    const section=node("optgroup");section.label=label;
    for(const source of g.sources)add(section,"source:"+source.id,source.name);
    picker.append(section);
  }
  const note=node("p","","muted");
  group.querySelector("legend").after(append(node("label","","field"),node("span",t("creator.source")),picker),note);
  const cards=[...group.querySelectorAll(".advance-card")];
  const refresh=()=>{
    const visible=new Set(filterByCatalogSelection(catalog,items,picker.value).map(o=>o.id));
    let retained=false;
    for(const card of cards){
      const radio=card.querySelector("input");
      card.hidden=!visible.has(radio.value);
      if(card.hidden&&radio.checked)retained=true;
    }
    note.textContent=retained?t("creator.source_selection_retained"):visible.size===0?t("creator.source_empty"):"";
    note.hidden=!note.textContent;
  };
  picker.addEventListener("change",refresh);group.addEventListener("change",refresh);refresh();
  return group;
}
function advanceChecks(title,options,prefix,limit,label,available=()=>true){
  const group=node("fieldset","","advance-section"),legend=node("legend"),grid=node("div","","advance-cards");
  group.append(legend,grid);
  const items=options.map((o,i)=>{
    const input=node("input");input.type="checkbox";input.name=prefix+i;
    const card=append(node("label","","advance-card"),input,node("span",label(o)));
    grid.append(card);return {o,input,card};
  });
  const refresh=()=>{
    for(const {o,input,card} of items){const allowed=available(o);if(!allowed)input.checked=false;card.hidden=!allowed;}
    const count=items.filter(x=>x.input.checked).length;
    legend.textContent=title+" · "+number(count)+"/"+number(limit);
    for(const {o,input} of items)input.disabled=!available(o)||(!input.checked&&count>=limit);
  };
  group.addEventListener("change",refresh);refresh();
  return {group,refresh,chosen:()=>items.filter(x=>x.input.checked).map(x=>x.o.id)};
}
const advancementStages=["builder.class","levelup.choices","levelup.resources","levelup.review"];
function advancementStage(s,index,fields,action,back=null,option=null){
  const steps=node("ol","","advance-steps");
  advancementStages.forEach((key,i)=>{
    const li=node("li",number(i+1)+". "+t(key));if(i===index)li.setAttribute("aria-current","step");
    steps.append(li);
  });
  const heading=node("h3",t(advancementStages[index]));heading.tabIndex=-1;
  const form=append(node("section","","advance-form"),heading,...fields);
  const aside=append(node("aside","","advance-context"),node("strong",s.name),
    node("p",t("sheet.profile",{edition:s.profile.editionId}),"muted"),
    node("p",number(s.level)+" → "+number(Number(s.level)+1),"advance-level"),
    node("small",t("sheet.level",{level:""}).trim()));
  for(const c of list(s.classes))aside.append(node("p",className(s,c.id)+" · "+number(c.level)));
  if(option)aside.append(node("strong",className(s,option.classId)+" · "+t("sheet.level",{level:number(option.classLevel)})));
  aside.append(node("p",t("levelup.unsaved"),"muted"));
  const layout=append(node("div","","advance-layout"),form,aside);
  const root=append(node("div","","advance-workspace"),steps,layout);
  root.dataset.stage=String(index);
  if(back){
    const previous=node("button",t("app.back"));previous.type="button";previous.className="advance-back";
    previous.addEventListener("click",()=>{if(blocked()||$("dialog-form").querySelector('[type=submit]').disabled)return;back();});
    root.append(previous);
  }
  $("dialog-feedback").textContent="";
  const result=stage([root],index===3?"sheet.advance_level":index===2?"ui.preview_level":"creator.next",action);
  if($("dialog").open)heading.focus();
  return result;
}
function advancementPolicies(s,step,plan,option,back){
  const fields=[node("p",t("ui.choose_balances"),"muted")];
  const choices=[{value:"preserve_spent",label:t("ui.preserve_spent")},{value:"preserve_remaining",label:t("ui.preserve_remaining")}];
  if(plan.hpBefore!==plan.hpAfter)fields.push(advanceCards(t("sheet.hit_points")+" · "+number(plan.hpBefore)+" → "+number(plan.hpAfter),"hpResize",[{value:"preserve_missing",label:t("ui.preserve_missing")},{value:"clamp_current",label:t("ui.clamp_current")}],"preserve_missing"));
  for(const [index,pool] of list(plan.pools).entries()){
    const name=poolChangeName(s,pool);
    if(pool.removed){fields.push(node("p",name+" · "+number(pool.before)+" → "+t("catalog.unlimited")));continue;}
    if(pool.before===undefined)fields.push(inputField("ui.new_balance","new-"+index,"",{label:name+" · "+t("ui.new_balance")+" (0–"+number(pool.after)+")",numeric:true,required:true}));
    else fields.push(advanceCards(name+" · "+number(pool.before)+" → "+number(pool.after),"resize-"+index,choices,"preserve_spent"));
  }
  for(const pool of list(plan.personalPools))fields.push(node("p",pool.name+" · "+number(pool.remainingBefore)+" / "+number(pool.capacityBefore)+" → "+number(pool.remainingAfter)+" / "+number(pool.capacityAfter)+" · "+t("ui.preserve_spent")));
  const w=plan.wizard;
  if(w){
    const known=list(w.knownBook),book=list(w.bookOptions);
    const add=(key,count,options,prefix,available)=>{
      if(!count)return null;
      const title=t(key,{count:number(count)});
      if(count>options.length)fields.push(node("p",t("ui.catalog_incomplete"),"muted"));
      const group=advanceChecks(title,options,prefix,count,spell=>spellName(s,w,spell),available);
      fields.push(group.group);return group;
    };
    add("ui.learn_cantrips",w.cantripCount,list(w.cantripOptions),"learn-cantrip-");
    const learned=add("ui.learn_book",w.bookCount,book,"learn-book-");
    const prepared=add("ui.prepare_additions",w.preparedCount,[...known,...book],"learn-prepared-",spell=>known.some(o=>o.id===spell.id)||!!learned?.chosen().includes(spell.id));
    if(learned&&prepared)learned.group.addEventListener("change",prepared.refresh);
  }
  const ordinary=plan.classMagic;
  if(ordinary){
    if(ordinary.cantripCount)fields.push(advanceChecks(t("ui.learn_cantrips",{count:number(ordinary.cantripCount)}),list(ordinary.cantripOptions),"class-cantrip-",ordinary.cantripCount,spell=>spellName(s,ordinary,spell)).group);
    if(ordinary.spellCount)fields.push(advanceChecks(t("ui.prepare_additions",{count:number(ordinary.spellCount)}),list(ordinary.spellOptions),"class-spell-",ordinary.spellCount,spell=>spellName(s,ordinary,spell)).group);
  }
  fields.push(checkField("ui.confirm_external","confirmed"));
  const show=()=>advancementStage(s,2,fields,async f=>{
    const payload=advancementPayload(step,plan,f),view=await controller.preview(payload,"advancement");
    const result=advancementSummary(s,view.candidate);
    if(w){
      for(const [key,ids,options] of [["spell.cantrip",payload.wizard?.cantrips,list(w.cantripOptions)],["spell.book",payload.wizard?.book,list(w.bookOptions)],["spell.prepared",payload.preparedAdditions,[...list(w.knownBook),...list(w.bookOptions)]]]){
        if(list(ids).length)result.push(append(node("section","","advance-section"),node("h3",t(key)),...ids.map(id=>node("p",spellName(s,w,options.find(o=>o.id===id)||{id,name:id})))));
      }
    }
    if(ordinary&&payload.classMagic){
      for(const [key,ids,options] of [["spell.cantrip",payload.classMagic.cantrips,ordinary.cantripOptions],["nav.spells",payload.classMagic.spells,ordinary.spellOptions]])if(list(ids).length)result.push(append(node("section","","advance-section"),node("h3",t(key)),...ids.map(id=>node("p",spellName(s,ordinary,list(options).find(o=>o.id===id)||{id,name:id})))));
    }
    return advancementStage(s,3,result,()=>command("advance_level",payload),show,option);
  },back,option);
  return show();
}
function advancementOptions(s,option,back){
  if(!option||option.blocked)throw new APIError("invalid_request",400);
  const hp=advanceCards(t("ui.hp_mode"),"hpMode",[{value:"fixed",label:t("ui.hp_fixed")},{value:"rolled",label:t("ui.hp_rolled"),detail:"d"+number(option.hitDie)}],"fixed");
  const raw=numField("ui.hp_raw","hpRaw","0"),rawInput=raw.querySelector("input");
  const syncHP=()=>{const rolled=hp.querySelector('[value=rolled]').checked;raw.hidden=!rolled;rawInput.disabled=!rolled;};
  hp.addEventListener("change",syncHP);syncHP();
  const fields=[hp,raw];
  const select=(key,name,ids,kind,optional=false)=>{
    if(!list(ids).length)return;
    const label=id=>content(s,"srd-progression","v1",kind,id,id);
    fields.push(advanceCards(t(key),name,[...(optional?[{value:"",label:t("app.none")}]:[]),...ids.map(id=>({value:id,label:label(id)}))],optional?"":"__unselected__"));
  };
  if(list(option.subclasses).length)fields.push(advanceSourceCards(s,t("builder.subclass"),"subclassId",option.subclasses.map(id=>({value:id,label:content(s,"srd-progression","v1","subclass",id,id),sourceId:option.subclassSources?.[id]})),"__unselected__"));
  select("ui.fighting_style","fightingStyle",option.styleOptions,"style",!option.styleRequired);
  select("ui.replace_style","replaceFightingStyle",option.replaceStyleOptions,"style",true);
  if(option.scholarRequired&&list(option.scholarOptions).length)fields.push(advanceCards(t("ui.scholar"),"scholar",option.scholarOptions.map(id=>({value:id,label:term(s,"skill",id,id)})),"__unselected__"));
  if(list(option.rogueLanguageOptions).length)fields.push(advanceCards(t("ui.rogue_language"),"rogueLanguage",option.rogueLanguageOptions.map(id=>({value:id,label:term(s,"language",id,id)})),"__unselected__"));
  if(option.toolGrantCount)fields.push(advanceChecks(t("ui.class_tool_training"),list(option.toolGrantOptions).map(id=>({id})),"tool-grant-",option.toolGrantCount,x=>term(s,"tool",x.id,x.id)).group);
  let skillGrantGroup=null;
  if(option.skillGrantCount){skillGrantGroup=advanceChecks(t("ui.additional_skills"),list(option.skillGrantOptions).map(id=>({id})),"skill-grant-",option.skillGrantCount,x=>term(s,"skill",x.id));fields.push(skillGrantGroup.group);}
  if(option.expertiseCount){const ids=[...list(option.expertiseOptions),...list(option.toolExpertiseOptions).map(id=>"tool:"+id)];const group=advanceChecks(t("ui.expertise"),ids.map(id=>({id})),"expertise-",option.expertiseCount,x=>x.id.startsWith("tool:")?term(s,"tool",x.id.slice(5),x.id.slice(5)):term(s,"skill",x.id),x=>x.id.startsWith("tool:")||list(option.expertiseTrained).includes(x.id)||skillGrantGroup?.chosen().includes(x.id));fields.push(group.group);skillGrantGroup?.group.addEventListener("change",group.refresh);}
  if(option.requiresAsi){
    const choices=list(option.improvements).map((changes,i)=>({value:String(i),label:changes.map(a=>term(s,"ability",a.stat)+" +"+number(a.amount)).join(", ")}));
    for(const id of list(option.feats)){
      const name=content(s,"srd-progression","v1","feat",id,id),stats=list(option.featIncreases?.[id]);
      if(stats.length)for(const stat of stats)choices.push({value:"feat:"+id+":"+stat,label:name+" · "+term(s,"ability",stat)+" +1"});
      else choices.push({value:"feat:"+id,label:name});
    }
    const improvement=advanceCards(t("ui.ability_improvement"),"improvement",choices,"__unselected__");
    fields.push(improvement);
    for(const id of list(option.feats).filter(id=>id.startsWith("magic-initiate-"))){
      const spells=list(s.development?.featMagicOptions?.[id]),prefix="feat-magic-"+id+"-",active=()=>improvement.querySelector('input:checked')?.value==="feat:"+id;
      const label=x=>content(s,"srd-spells","v4","spell",x.id,x.name);
      const ability=advanceCards(t("creator.spell_ability"),prefix+"ability",["int","wis","cha"].map(value=>({value,label:term(s,"ability",value)})),"__unselected__");
      const cantrips=advanceChecks(t("creator.cantrips"),spells.filter(x=>x.level===0),prefix+"cantrip-",2,label,active);
      const spell=advanceCards(t("creator.first_spell"),prefix+"spell",spells.filter(x=>x.level===1).map(x=>({value:x.id,label:label(x)})),"__unselected__");
      const refresh=()=>{for(const group of [ability,spell]){group.hidden=!active();for(const input of group.querySelectorAll("input")){input.disabled=!active();if(!active())input.checked=false;}}cantrips.group.hidden=!active();cantrips.refresh();};
      improvement.addEventListener("change",refresh);refresh();fields.push(ability,cantrips.group,spell);
    }
    if(list(option.featTrainingOptions).length){
      const selected=()=>improvement.querySelector('input:checked')?.value==="feat:skilled";
      const training=advanceChecks(t("ui.feat_training"),option.featTrainingOptions.map(id=>({id})),"feat-training-",3,x=>{const [kind,id]=x.id.split(":");return term(s,kind,id,id);},x=>selected()&&!skillGrantGroup?.chosen().some(id=>x.id==="skill:"+id));
      const refresh=()=>{training.group.hidden=!selected();training.refresh();};
      improvement.addEventListener("change",refresh);skillGrantGroup?.group.addEventListener("change",refresh);refresh();fields.push(training.group);
    }
  }
  for(const [i,m] of list(s.development?.magicExchanges).entries()){
    const label=x=>content(s,"srd-spells",m.catalogVersion,"spell",x.id,x.name);
    const from=inputField("ui.magic_exchange_from","magic-from-"+i,"",{choices:[{value:"",label:t("app.none")},...list(m.known).map(x=>({value:x.id,label:label(x)}))]});
    const to=inputField("ui.magic_exchange_to","magic-to-"+i,"",{choices:[{value:"",label:t("app.none")}]});
    const source=from.querySelector("select"),target=to.querySelector("select");
    const refresh=()=>{const old=target.value,chosen=list(m.known).find(x=>x.id===source.value);target.replaceChildren();for(const x of [{id:"",name:t("app.none")},...list(m.options).filter(x=>chosen&&x.level===chosen.level)]){const o=node("option",x.id?label(x):x.name);o.value=x.id;target.append(o);}if([...target.options].some(o=>o.value===old))target.value=old;};
    source.addEventListener("change",refresh);refresh();
    fields.push(node("h3",term(s,"feat",m.featId,m.featId)),from,to);
  }
  if(option.metamagicRequired)fields.push(advanceChecks(t("ui.metamagic_choose",{count:number(option.metamagicRequired)}),list(option.metamagicOptions),"metamagic-",option.metamagicRequired,id=>t("metamagic."+id)).group);
  if(list(option.metamagicKnown).length&&list(option.metamagicOptions).length){
    fields.push(inputField("ui.metamagic_replace","replaceMetamagic","",{choices:[{value:"",label:t("app.none")},...option.metamagicKnown.map(id=>({value:id,label:t("metamagic."+id)}))]}),inputField("ui.metamagic_replacement","newMetamagic","",{choices:[{value:"",label:t("app.none")},...option.metamagicOptions.map(id=>({value:id,label:t("metamagic."+id)}))]}));
  }
  if(option.weaponMasteryRequired)fields.push(advanceChecks(t("ui.choose_mastery",{count:number(option.weaponMasteryRequired)}),list(option.weaponMasteryOptions),"mastery-",option.weaponMasteryRequired,id=>weaponName(s,id)).group);
  const show=()=>advancementStage(s,1,fields,async f=>{
    const step=advancementLevel(s,option,f);
    const view=await controller.preview(step,"advancement-plan");
    return advancementPolicies(s,step,view.plan,option,show);
  },back,option);
  return show();
}
function advancementDialog(s){
  if(blocked())throw new APIError("stale");
  const options=list(s.development?.nextClasses),available=options.filter(o=>!o.blocked);
  if(!available.length)throw new APIError("invalid_request",400);
  const fields=[advanceSourceCards(s,t("builder.class"),"classId",options.map(o=>({value:o.classId,label:className(s,o.classId),sourceId:o.sourceId,detail:o.blocked?t("block."+o.blocked):t("sheet.level",{level:number(o.classLevel)}),disabled:!!o.blocked})),available[0].classId)];
  const show=()=>advancementStage(s,0,fields,f=>advancementOptions(s,available.find(o=>o.classId===formValue(f,"classId")),show));
  $("dialog-title").textContent=t("sheet.advance_level");
  $("dialog").classList.add("advance-dialog");show();$("dialog").showModal();
}
function restDialog(s,event,key,seconds){
  const spec=restFields(s,event);
  const fields=[numField("ui.rest_seconds","seconds",seconds)];
  if(event==="long_rest"&&s.profile.editionId==="2014"&&(Number(s.conditions.exhaustion)>0||s.legacyFrenzyActive))fields.push(checkField("ui.rest_ate","ate"),checkField("ui.rest_drank","drank"));
  const restoration=sorcerousRestorationAmount(s,event);
  if(restoration>0)fields.push(namedCheck("sorcerous-restoration",t("catalog.sorcerous_restoration_choice",{count:number(String(restoration))})));
  for(const [i,d] of spec.dice.entries()){
    fields.push(inputField("ui.hit_die_faces","die-"+i,"",{label:resourceName(s,d.pool)+" · d"+d.sides+" · "+t("ui.hit_die_faces")+" ("+number(d.pool.state.remaining)+")"}));
  }
  for(const [i,{pool,rule}] of spec.recovery.entries()){
    const label=resourceName(s,pool)+" · "+(rule.mode==="rolled"?rule.dice.count+"d"+rule.dice.sides+" · "+t("ui.hit_die_faces"):t("ui.recovery_choice")+" (0–"+number(rule.amount)+")");
    fields.push(inputField("ui.recovery_choice","recovery-"+i,rule.mode==="choice"?"0":"",{label,required:true}));
  }
  if(spec.allocation.length){
    fields.push(node("p",t("ui.allocate_hit_dice"),"muted"));
    for(const [i,d] of spec.allocation.entries()){
      const missing=BigInt(d.pool.state.capacity)-BigInt(d.pool.state.remaining);
      fields.push(inputField("ui.recovery_choice","allocation-"+i,"0",{label:resourceName(s,d.pool)+" · "+t("ui.recovery_choice")+" (0–"+number(String(missing))+")",numeric:true,required:true}));
    }
  }
  if(event==="long_rest"){
    const d=s.development||{}, w=d.wizard;
    if(w&&list(w.book).length){
      fields.push(node("h3",t("ui.wizard_preparation")),checkField("ui.change_prepared","change-prepared"),node("p",t("ui.prepared_quota",{count:number(w.preparedLimit)}),"muted"));
      for(const [index,spell] of list(w.book).entries())fields.push(namedCheck("prepared-"+index,spellName(s,w,spell),list(w.prepared).includes(spell.id)));
      if(s.profile.editionId==="2014")fields.push(numField("ui.study_minutes","studyMinutes","0"));
    }
    for(const [i,m] of list(d.classPreparation).entries()){
      fields.push(node("h3",className(s,m.classId)+" · "+t("spell.prepared")),checkField("ui.change_prepared","class-prepare-"+i),node("p",t("ui.prepared_quota",{count:number(m.limit)}),"muted"));
      if(m.maxReplacements===1)fields.push(node("p",t("ui.one_spell_replacement"),"muted"));
      for(const [index,spell] of list(m.options).entries())fields.push(namedCheck("class-prepared-"+i+"-"+index,spellName(s,m,spell),list(m.prepared).includes(spell.id)));
      if(s.profile.editionId==="2014")fields.push(numField("ui.study_minutes","class-study-"+i,"0"));
    }
    if(s.profile.editionId==="2024")for(const [i,m] of list(d.masteryClasses).entries()){
      if(!list(m.mastered).length||!list(m.options).length)continue;
      fields.push(node("h3",className(s,m.classId)+" · "+t("ui.weapon_mastery")),node("p",t("ui.mastery_rest_limit",{count:number(m.maxReplacements)}),"muted"));
      const choices=ids=>[{value:"",label:t("app.none")},...ids.map(id=>({value:id,label:weaponName(s,id)}))];
      for(let j=0;j<Math.min(m.maxReplacements,m.mastered.length);j++){
        fields.push(inputField("ui.mastery_from","mastery-from-"+i+"-"+j,"",{choices:choices(m.mastered)}),
          inputField("ui.mastery_to","mastery-to-"+i+"-"+j,"",{choices:choices(m.options)}));
      }
    }
  }
  fields.push(checkField("rest.confirmed","confirmed"));
  openDialog(key,fields,async f=>{
    const payload=restPayload(s,event,f), view=await controller.preview(payload,"rest");
    const next=view.candidate, oldHP=s.session.hp, hp=next.session.hp;
    const rows=[node("p",t("ui.rest_preview_notice"),"muted"),row(node("strong",t("sheet.hit_points")),node("span",number(oldHP.current)+" → "+number(hp.current))),row(node("span",t("sheet.temporary_hp")),node("span",number(oldHP.temporary)+" → "+number(hp.temporary)))];
    const before=[...list(s.session.hitDice),...list(s.session.resources)];
    for(const entry of [...list(next.session.hitDice),...list(next.session.resources)]){
      const pool=entry.pool, prior=before.find(x=>x.pool.definition.id===pool.definition.id)?.pool;
      if(prior&&prior.state.remaining!==pool.state.remaining)rows.push(row(node("span",resourceName(s,pool)),node("strong",number(prior.state.remaining)+" → "+number(pool.state.remaining))));
    }
    for(const slot of list(s.createdSpellSlots)){
      const remaining=list(next.createdSpellSlots).find(after=>after.level===slot.level)?.count||"0";
      if(remaining!==slot.count)rows.push(row(node("span",t("catalog.created_slot_level",{level:number(slot.level)})),node("strong",number(slot.count)+" → "+number(remaining))));
    }
    if(payload.preparation)rows.push(node("h3",t("ui.wizard_preparation")),node("p",list(next.development?.wizard?.book).filter(spell=>list(next.development?.wizard?.prepared).includes(spell.id)).map(spell=>spellName(s,next.development.wizard,spell)).join(", ")));
    for(const change of list(payload.classPreparation)){
      const m=list(next.development?.classPreparation).find(x=>x.classId===change.classId);
      if(m)rows.push(node("h3",className(s,m.classId)+" · "+t("spell.prepared")),node("p",list(m.options).filter(spell=>list(m.prepared).includes(spell.id)).map(spell=>spellName(s,m,spell)).join(", ")));
    }
    for(const change of list(payload.masteryChanges))rows.push(row(node("span",className(s,change.classId)+" · "+t("ui.weapon_mastery")),node("strong",weaponName(s,change.from)+" → "+weaponName(s,change.to))));
    $("fields").replaceChildren(...rows);
    dialogAction=()=>command("rest",payload);
    const submit=$("dialog-form").querySelector('[type=submit]');
    submit.dataset.i18n="rest.confirmed";submit.textContent=t("rest.confirmed");submit.disabled=false;
    return "keep";
  });
}
function restPanel(s){
  const p=panel("rest.recovery");
  for(const [key,event,seconds] of [["sheet.short_rest","short_rest","3600"],["sheet.long_rest","long_rest","28800"]])p.append(button(key,()=>restDialog(s,event,key,seconds),blocked()||!canBookkeep(s)));
  p.append(button("sheet.advance_level",()=>advancementDialog(s),blocked()||!canBookkeep(s)||!list(s.development?.nextClasses).some(o=>!o.blocked)));
  p.append(button("ui.time",()=>openDialog("ui.time",[numField("ui.rest_seconds","seconds","600")],f=>confirmed("advance_time",{sequence:nextSequence(s.lifecycle.sequence),seconds:dec(f,"seconds")})),blocked()));
  p.append(button("inventory.advance_rounds",()=>openDialog("inventory.advance_rounds",[numField("inventory.expiration_rounds","rounds","1")],f=>confirmed("advance_rounds",{sequence:nextSequence(s.lifecycle.sequence),rounds:dec(f,"rounds")})),blocked()));
  return p;
}
function weaponConfirmationControls(s){
  if(!s.pendingWeaponConfirmation||s.pendingWeaponConfirmation==="0")return null;
  const e=list(s.rollHistory).find(x=>x.sequence===s.pendingWeaponConfirmation);
  if(!e)return null;
  return append(node("section","","stack"),node("p",t("roll.confirm_weapon_hint",{total:number(e.total)})),row(button("roll.confirm_hit",()=>confirmed("confirm_weapon_attack",{sequence:e.sequence,hit:true}),blocked()),button("roll.confirm_miss",()=>confirmed("confirm_weapon_attack",{sequence:e.sequence,hit:false}),blocked())));
}
function saveRerollOptions(s){
  const level=id=>Number(list(s.classes).find(c=>c.id===id)?.level||0);
  const remaining=id=>BigInt(list(s.session.resources).find(x=>x.pool.definition.id===id)?.pool.state.remaining||0);
  const options=[];
  if(level("fighter")>=9&&remaining("class:fighter:indomitable")>0n)options.push("fighter-indomitable");
  if(level("monk")>=14&&remaining(s.profile.editionId==="2024"?"class:monk:focus":"class:monk:ki")>0n)options.push("monk-save-reroll");
  return options;
}
function saveRerollControls(s){
  const e=list(s.rollHistory).at(-1);
  if(!e||e.kind!=="check"||e.checkKind!=="save"||e.conditionReason||e.effectSave||e.rerollFeature)return null;
  const options=saveRerollOptions(s);
  if(!options.length)return null;
  return row(...options.map(id=>button("catalog.reroll_"+id,()=>openDialog("catalog.reroll_"+id,[node("p",t("catalog.reroll_hint",{total:number(e.total)})),checkField("catalog.reroll_failed","failed"),inputField("ui.d20_faces","faces")],f=>{
    if(!checked(f,"failed"))throw new APIError("invalid_request",400);
    const faces=parseFaces(String(formValue(f,"faces")),20);
    return confirmed("reroll_save",{sequence:e.sequence,feature:id,...(faces?{faces}:{})});
  }),blocked())));
}
function tacticalMindControls(s){
  const e=list(s.rollHistory).at(-1);
  if(!s.tacticalMindAvailable||!e||e.kind!=="check"||!["ability","skill"].includes(e.checkKind)||e.conditionReason||e.rerollFeature)return null;
  return button("catalog.reroll_fighter-tactical-mind",()=>openDialog("catalog.reroll_fighter-tactical-mind",[node("p",t("catalog.tactical_mind_hint",{total:number(e.total)})),numField("inventory.action_dc","dc","10"),inputField("catalog.tactical_mind_face","face")],f=>{
    const dc=small(f,"dc",1,100),face=String(formValue(f,"face")).trim();
    return confirmed("tactical_mind",{sequence:e.sequence,dc,...(face?{face:integer(face,1,10)}:{})});
  }),blocked());
}
function heroicRerollControls(s){
  const e=list(s.rollHistory).at(-1);
  if(!s.heroicInspiration||!e||!["check","free"].includes(e.kind)||e.actionPhase||e.conditionReason||e.effectSave||e.rerollFeature)return null;
  const choices=[...list(e.d20).map((face,index)=>({value:"d20:"+index,label:"d20 · "+number(index+1)+": "+number(face),termId:"",index,sides:20})),...list(e.terms).flatMap(term=>list(term.faces).map((face,index)=>({value:term.id+":"+index,label:contributionName(s,term)+" · d"+term.sides+" · "+number(index+1)+": "+number(face),termId:term.id,index,sides:Number(term.sides)})))];
  if(!choices.length)return null;
  return button("catalog.reroll_heroic-inspiration",()=>openDialog("catalog.reroll_heroic-inspiration",[node("p",t("catalog.heroic_reroll_hint")),inputField("catalog.heroic_die","die",choices[0].value,{choices}),inputField("catalog.heroic_face","face")],f=>{
    const die=choices.find(x=>x.value===formValue(f,"die"));if(!die)throw new APIError("invalid_request",400);
    const face=String(formValue(f,"face")).trim();return confirmed("heroic_inspiration",{operation:"reroll",sequence:e.sequence,termId:die.termId,index:die.index,...(face?{face:integer(face,1,die.sides)}:{})});
  }),blocked());
}
function historyPanel(s){
  const p=panel("nav.history");
  const pending=weaponConfirmationControls(s);if(pending)p.append(pending);
  const reroll=saveRerollControls(s);if(reroll)p.append(reroll);
  const tacticalMind=tacticalMindControls(s);if(tacticalMind)p.append(tacticalMind);
  const heroic=heroicRerollControls(s);if(heroic)p.append(heroic);
  const superseded=new Set(list(s.rollHistory).filter(x=>x.rerollFeature).map(x=>x.rerollOf));
  for(const e of [...list(s.rollHistory)].reverse()){
    const label=e.effectSave?e.effectSave.name+" · "+t("inventory.effect_save"):e.actionName?(e.catalogAbilityId?t("catalog.ability."+e.catalogAbilityId):e.actionName)+" · "+t("inventory.action_phase_"+e.actionPhase):e.kind==="check"?checkLabel(s,{kind:e.checkKind,id:e.checkId}):e.kind==="weapon"?((e.weaponName||weaponName(s,e.weaponId))+(e.attackName?" · "+e.attackName:"")):t("roll."+e.kind);
    const desc=[list(e.d20).join(", "),e.effectiveD20?t("roll.reliable_talent_applied",{from:number(e.natural),to:number(e.effectiveD20)}):"",Number(e.minimumTotalAdjustment)>0?t("roll.indomitable_might_applied",{value:number(e.minimumTotalAdjustment)}):"",(e.relentlessRageDc||e.concentrationDc)?t("roll.concentration_dc",{dc:number(e.relentlessRageDc||e.concentrationDc)}):"",...list(e.terms).map(x=>contributionName(s,x)+" "+sign(x.value))].filter(Boolean).join(" · ");
    const damage=e.damage?.byType?Object.entries(e.damage.byType).map(([type,value])=>number(value)+" "+term(s,"damage",type,type)).join(" · "):
      e.damage?number(e.damage.total)+" "+term(s,"damage",e.damage.type,e.damage.type):"";
    p.append(append(node("div","","history"),row(node("strong",label),node("strong",e.conditionReason?t("roll.automatic_failure"):number(e.total))),node("small",e.conditionReason?t("condition."+e.conditionReason):desc),...(e.outcome?[node("p",t("roll."+e.outcome))]:[]),...(e.effectSave?[node("p",t("inventory.action_dc")+": "+e.effectSave.rule.dc+" · "+t(e.effectSave.success?"inventory.effect_save_success":"inventory.effect_save_failure"))]:[]),...(e.actionOutcome?[node("p",t("inventory.action_outcome_"+e.actionOutcome))]:[]),...(damage?[node("p",t("sheet.damage")+": "+damage)]:[]),...list(e.cunningStrikes).map(c=>node("p",cunningStrikeText(s,c))),...list(e.brutalStrikes).map(id=>node("p",t("catalog.brutal_"+id)+" · "+t("catalog.brutal_detail_"+id))),...(e.magicalDamage?[node("p",t("catalog.monk_magical_strike"))]:[]),...(e.studiedAttack?[node("p",t("catalog.studied_attack"))]:[]),...(e.rerollFeature?[node("p",t("catalog.reroll_"+e.rerollFeature))]:[]),...(e.tacticalMindDc?[node("p",t("catalog.tactical_mind_result",{dc:e.tacticalMindDc,outcome:t(Number(e.total)>=e.tacticalMindDc?"inventory.effect_save_success":"inventory.effect_save_failure")}))]:[]),...(e.defyDeath&&Number(e.natural)>=18?[node("p",t("catalog.defy_death_applied"))]:[]),...(superseded.has(e.sequence)?[node("small",t("catalog.reroll_replaced"),"muted")]:[])));
  }
  if(!list(s.rollHistory).length)p.append(node("p",t("ui.no_history"),"muted"));
  return p;
}
function acquisitionDialog(s){
  const items=list(s.acquisitions);
  const choices=items.map((item,i)=>({value:String(i),label:[item.catalogId==="srd-spell-scrolls"?t("inventory.scroll_name",{name:content(s,"srd-spells","v4","spell",item.id,item.name.replace(/^Spell Scroll: /,""))}):content(s,item.catalogId,item.catalogVersion,item.catalogId==="srd-weapons"?"weapon":"item",item.id,item.name),item.valueCp!=null?number(item.valueCp)+" CP":null,item.rarity||null,item.requiresAttunement?t("inventory.attunement_required"):null,item.pack?" · "+t("inventory.pack_expands"):item.manual?t("inventory.manual_effect"):null].filter(Boolean).join(" · ")}));
  const search=inputField("inventory.search","itemSearch","");
  const picker=inputField("inventory.acquire","item","0",{choices});
  const select=picker.querySelector("select");
  search.querySelector("input").addEventListener("input",e=>{
    const query=e.target.value.trim().toLocaleLowerCase(),previous=select.value;
    const matches=choices.filter(c=>c.label.toLocaleLowerCase().includes(query));
    select.replaceChildren(...matches.map(c=>{const option=node("option",c.label);option.value=c.value;return option;}));
    if(matches.some(c=>c.value===previous))select.value=previous;
  });
  openDialog("inventory.acquire",[search,picker,numField("inventory.quantity","quantity","1"),numField("ui.total_price_cp","totalCp","0"),node("p",t("ui.price_confirm"),"muted")],
    f=>command("acquire_item",acquisitionPayload(s,formValue(f,"item"),formValue(f,"quantity"),formValue(f,"totalCp"))));
}
const customAbilityTargets=["str","dex","con","int","wis","cha"];
const customNumericTargets=["maximum_hp","armor_class","weapon_attack","weapon_damage","spell_attack","spell_save_dc","spell_damage","walking_speed","skill_bonus","save_bonus","ability_check_bonus","initiative"];
const customDefenseTargets=["resistance","immunity","vulnerability"];
const customRollTargets=["skill_bonus","save_bonus","ability_check_bonus","initiative","weapon_attack"];
const customDamageTargets=["weapon_damage","spell_damage"];
const damageTypes=["acid","bludgeoning","cold","fire","force","lightning","necrotic","piercing","poison","psychic","radiant","slashing","thunder"];
function damagePropertyText(s,c){
  const parts=[c.dice?c.dice.count+"d"+c.dice.sides:"",c.flat?sign(c.flat):"",c.ability?"+ "+term(s,"ability",c.ability.stat):""];
  return parts.filter(Boolean).join(" ")+" "+term(s,"damage",c.type,c.type);
}
function customTargetLabel(s,id){
  if(customAbilityTargets.includes(id))return term(s,"ability",id);
  return t(id==="armor_class"?"sheet.armor_class":"inventory.custom_"+id);
}
const customItemKinds=["accessory","weapon","armor","shield","tool","consumable","container","other"];
const personalConditionIDs=["blinded","charmed","deafened","frightened","grappled","invisible","paralyzed","petrified","poisoned","prone","restrained","stunned","unconscious"];
const customItemConditions=["","unarmored","armored","shield","no_shield","incapacitated",...personalConditionIDs];
const customConditionTargets=["condition_immunity","condition_save_advantage"];
function customConditionLabel(id){return t("inventory.custom_condition_"+(id||"always"));}
// Independent typed damage rows, shared by the primary formula and named variants.
function customWeaponFormulaEditor(s,prefix,formula,allowAttackAbility=false,defaultAttackAbility=false,requirePrimaryDice=true){
  const root=node("div","","stack"),rows=node("div","","stack");
  let next=0;
  const add=button("inventory.custom_damage_add",()=>addRow({type:"fire",flat:1}));
  function addRow(c){
    const first=!rows.children.length,id=prefix+String(next++);
    const types=damageTypes.map(value=>({value,label:term(s,"damage",value,value)}));
    const stats=[{value:"",label:t("app.none")},...(first&&allowAttackAbility?[{value:"attack",label:t("inventory.custom_damage_attack_ability")}]:[]),...customAbilityTargets.map(value=>({value,label:term(s,"ability",value,value)}))];
    const entry=append(node("div","","stack"),
      inputField("inventory.property_damage_type",id+"type",c.type||"slashing",{choices:types}),
      numField("inventory.property_dice_count",id+"count",String(c.dice?.count??(first&&requirePrimaryDice?1:0))),
      inputField("inventory.property_die",id+"sides",String(c.dice?.sides||6),{choices:[4,6,8,10,12,20,100].map(n=>({value:String(n),label:"d"+n}))}),
      numField("inventory.custom_amount",id+"flat",String(c.flat??0)),
      inputField("inventory.damage_ability",id+"stat",first&&defaultAttackAbility?"attack":c.ability?.stat||"",{choices:stats}));
    entry.dataset.formulaRow=id;
    if(!first)entry.append(button("inventory.custom_remove",()=>{entry.remove();add.disabled=false;}));
    rows.append(entry);add.disabled=rows.children.length>=8;
  }
  for(const c of formula.length?formula:[{type:"slashing",dice:{count:1,sides:6},flat:0}])addRow(c);
  root.append(rows,add);
  return {root,read:f=>{
    let useAttackAbility=false;
    const damage=[...rows.children].map((row,i)=>{
      const id=row.dataset.formulaRow,stat=formValue(f,id+"stat"),count=small(f,id+"count",i===0&&requirePrimaryDice?1:0,10);
      if(stat==="attack")useAttackAbility=true;
      return {type:formValue(f,id+"type"),flat:small(f,id+"flat",-100,100),...(count?{dice:{count,sides:small(f,id+"sides",4,100)}}:{}),...(stat&&stat!=="attack"?{ability:{stat,coefficient:1}}:{})};
    });
    return {damage,useAttackAbility};
  }};
}
function customWeaponEditor(s,item){
  const root=node("fieldset","","stack");
  const mode=list(item?.details.tags).find(tag=>tag.startsWith("custom-weapon-damage:"))?.slice("custom-weapon-damage:".length);
  const override=checkField("inventory.custom_override_damage","overrideWeaponDamage",Boolean(mode));
  const base=customWeaponFormulaEditor(s,"baseDamage-",list(item?.details.damage),true,mode!=="explicit");
  const baseFields=node("fieldset","","stack");baseFields.append(base.root);
  const syncBase=()=>{baseFields.hidden=!override.querySelector("input").checked;baseFields.disabled=baseFields.hidden;};
  override.addEventListener("change",syncBase);syncBase();
  const attacks=node("div","","stack"),used=new Set(list(item?.details.attacks).map(a=>a.id));
  let next=0;
  const add=button("inventory.custom_attack_add",()=>addAttack());
  const editors=new Map();
  function addAttack(a){
    if(attacks.children.length>=8)return;
    let id=a?.id;
    if(!id){do{id="attack-"+String(++next);}while(used.has(id));used.add(id);}
    const prefix="variant-"+id+"-",name=inputField("inventory.custom_attack_name",prefix+"name",a?.name||"");
    const inherit=checkField("inventory.custom_attack_inherit",prefix+"inherit",a?.damageMode!=="override");
    const formula=customWeaponFormulaEditor(s,prefix,list(a?.damage));
    const fields=node("fieldset","","stack");fields.append(formula.root);
    const sync=()=>{fields.hidden=inherit.querySelector("input").checked;fields.disabled=fields.hidden;};
    inherit.addEventListener("change",sync);sync();
    const entry=append(node("div","","stack"),name,inherit,fields,button("inventory.custom_attack_remove",()=>{entry.remove();editors.delete(id);add.disabled=false;}));
    entry.dataset.attackId=id;editors.set(id,formula);attacks.append(entry);add.disabled=attacks.children.length>=8;
  }
  for(const attack of list(item?.details.attacks))addAttack(attack);
  root.append(override,baseFields,node("h3",t("inventory.custom_attacks")),attacks,add);
  return {root,read:f=>{
    const formula=checked(f,"overrideWeaponDamage")?base.read(f):null;
    const weaponAttacks=[...attacks.children].map(entry=>{
      const id=entry.dataset.attackId,prefix="variant-"+id+"-",inherit=checked(f,prefix+"inherit");
      return {id,name:String(formValue(f,prefix+"name")).trim(),damageMode:inherit?"inherit":"override",...(inherit?{}:{damage:editors.get(id).read(f).damage})};
    });
    return {...(formula?{weaponDamage:formula.damage,useAttackAbility:formula.useAttackAbility}:{}),weaponAttacks};
  }};
}
function customChargeEditor(s,item){
  const c=s.customItemCharges?.[item?.id],root=node("fieldset","","stack");
  const enabled=checkField("inventory.custom_charges_enable","chargeEnabled",Boolean(c));
  const capacity=numField("inventory.custom_charge_capacity","chargeCapacity",String(c?.capacity??3));
  const maxSpend=numField("inventory.custom_charge_max","chargeMax",String(c?.maxSpend??1));
  const cost=inputField("inventory.custom_charge_cost","chargeCost",c?.cost||"action",{choices:["action","bonus","reaction","free"].map(value=>({value,label:t("inventory.custom_charge_cost_"+value)}))});
  const event=inputField("inventory.custom_charge_recovery","chargeEvent",c?.recoveryEvent||"dawn",{choices:["dawn","short_rest","long_rest","none"].map(value=>({value,label:t("inventory.custom_charge_event_"+value)}))});
  const sides=inputField("inventory.property_die","chargeSides",String(c?.recoverySides??6),{choices:[{value:"0",label:t("app.none")},...[4,6,8,10,12,20,100].map(n=>({value:String(n),label:"d"+n}))]});
  const flat=numField("inventory.custom_amount","chargeFlat",String(c?.recoveryFlat??1));
  const fields=node("fieldset","","stack");fields.append(capacity,maxSpend,cost,event,sides,flat);
  const sync=()=>{
    fields.hidden=!enabled.querySelector("input").checked;fields.disabled=fields.hidden;
    for(const field of [sides,flat]){field.hidden=event.querySelector("select").value!=="dawn";field.querySelector("input,select").disabled=field.hidden;}
  };
  enabled.addEventListener("change",sync);event.addEventListener("change",sync);sync();
  root.append(enabled,fields);
  return {root,read:f=>{
    if(!checked(f,"chargeEnabled"))return {};
    const recoveryEvent=formValue(f,"chargeEvent");
    return {charges:{capacity:small(f,"chargeCapacity",1,100),maxSpend:small(f,"chargeMax",1,100),cost:formValue(f,"chargeCost"),recoveryEvent,recoverySides:recoveryEvent==="dawn"?small(f,"chargeSides",0,100):0,recoveryFlat:recoveryEvent==="dawn"?small(f,"chargeFlat",0,100):0}};
  }};
}
function customChargeAvailable(s,c){
  if(s.turn.mode!=="tracked")return true;
  if(c.cost==="reaction")return s.turn.reactionAvailable;
  if(c.cost==="free")return true;
  if(c.cost==="attack_part")return s.turn.phase==="own_turn"&&(s.turn.mainAvailable||s.turn.surgeAvailable||s.turn.attacksRemaining>0);
  return s.turn.phase==="own_turn"&&(c.cost==="bonus"?s.turn.bonusAvailable:s.turn.mainAvailable||s.turn.surgeAvailable&&s.turn.attacksRemaining===0);
}
function customPropertyTargetChoices(s,target){
  const values=target==="skill_bonus"?list(s.checks).filter(c=>c.kind==="skill").map(c=>c.id):target==="save_bonus"||target==="ability_check_bonus"?customAbilityTargets:customDefenseTargets.includes(target)?damageTypes:customConditionTargets.includes(target)?["incapacitated",...personalConditionIDs]:[];
  return [...new Set(values)].map(value=>({value,label:customConditionTargets.includes(target)?t("condition."+value):term(s,target==="skill_bonus"?"skill":customDefenseTargets.includes(target)?"damage":"ability",value,value)}));
}
function customPropertyOperationChoices(target){
  const values=customAbilityTargets.includes(target)?["","minimum","maximum"]:customRollTargets.includes(target)?["","advantage","disadvantage"]:[];
  return values.map(value=>({value,label:t("inventory.custom_operation_"+(value||"add"))}));
}
function customPropertyWhenEditor(id,when){
  const root=node("details","","stack");
  root.append(node("summary",t("inventory.custom_when")));
  for(const fact of customItemConditions.slice(1)){
    const selected=["all","any","none"].find(key=>list(when?.[key]).includes(fact))||"";
    const field=inputField("inventory.custom_fact","when"+id+"-"+fact,selected,{choices:["","all","any","none"].map(value=>({value,label:t("inventory.custom_when_"+(value||"ignore"))}))});
    field.firstChild.textContent=customConditionLabel(fact);
    root.append(field);
  }
  if(when)root.open=true;
  return root;
}
function customModifierEditor(s,definitions,prefix=""){
  const choices=[...customAbilityTargets,...customNumericTargets,...customDefenseTargets,...customConditionTargets].map(value=>({value,label:customTargetLabel(s,value)}));
  const rows=node("div","","stack");
  let next=0;
  const add=button("inventory.custom_add",()=>addRow({target:"str",amount:2}));
  function addRow(modifier){
    if(rows.children.length>=16)return;
    const id=prefix+String(next++);
    const target=inputField("inventory.custom_effect","target"+id,modifier.target,{choices});
    const condition=inputField("inventory.custom_condition","condition"+id,modifier.condition||"",{choices:customItemConditions.map(value=>({value,label:customConditionLabel(value)}))});
    const when=customPropertyWhenEditor(id,modifier.when);
    const subtarget=inputField("inventory.custom_target_detail","targetId"+id,modifier.targetId||"",{choices:customPropertyTargetChoices(s,modifier.target)});
    const operation=inputField("inventory.custom_operation","operation"+id,modifier.operation||"",{choices:customPropertyOperationChoices(modifier.target)});
    const amount=numField("inventory.custom_amount","amount"+id,String(modifier.component?.flat??modifier.amount??0));
    const c=modifier.component;
    const type=inputField("inventory.property_damage_type","damageType"+id,c?.type||(customDamageTargets.includes(modifier.target)?"":"fire"),{choices:[
      {value:"",label:t("inventory.base_damage_type")},...damageTypes.map(value=>({value,label:term(s,"damage",value,value)}))
    ]});
    const count=numField("inventory.property_dice_count","damageCount"+id,String(c?.dice?.count||0));
    const sides=inputField("inventory.property_die","damageSides"+id,String(c?.dice?.sides||6),{choices:[4,6,8,10,12,20,100].map(n=>({value:String(n),label:"d"+n}))});
    const stat=inputField("inventory.damage_ability","damageStat"+id,c?.ability?.stat||"",{choices:[
      {value:"",label:t("app.none")},...["str","dex","con","int","wis","cha"].map(value=>({value,label:term(s,"ability",value,value)}))
    ]});
    const selectChoices=(field,choices,desired)=>{const select=field.querySelector("select");select.replaceChildren(...choices.map(c=>{const o=node("option",c.label);o.value=c.value;return o;}));if(choices.some(c=>c.value===desired))select.value=desired;field.hidden=!choices.length;select.disabled=field.hidden;};
    const sync=()=>{
      const value=target.querySelector("select").value;
      const op=operation.querySelector("select").value;
      amount.hidden=customDefenseTargets.includes(value)||customConditionTargets.includes(value)||op==="advantage"||op==="disadvantage";amount.querySelector("input").disabled=amount.hidden;
      const isDamage=customDamageTargets.includes(value);
      const typed=isDamage&&Boolean(type.querySelector("select").value);
      for(const field of [type,count,sides,stat]){
        field.hidden=field===type?!isDamage:!typed;
        field.querySelector("input,select").disabled=field.hidden;
      }
    };
    const syncTarget=(initial=false)=>{const value=target.querySelector("select").value;selectChoices(subtarget,customPropertyTargetChoices(s,value),initial?modifier.targetId:undefined);selectChoices(operation,customPropertyOperationChoices(value),initial?modifier.operation:undefined);sync();};
    target.addEventListener("change",()=>syncTarget());
    operation.addEventListener("change",sync);type.addEventListener("change",sync);
    syncTarget(true);
    const remove=button("inventory.custom_remove",()=>{entry.remove();add.disabled=false;});
    const entry=append(node("div","","stack"),target,subtarget,operation,amount,condition,when,type,count,sides,stat,remove);
    entry.dataset.modifierIndex=id;
    if(modifier.perLevel){
      entry.dataset.legacyTarget=modifier.target;
      entry.dataset.legacyPerLevel=String(modifier.perLevel);
      entry.append(node("small",t("inventory.legacy_per_level",{amount:sign(modifier.perLevel)}),"muted"));
    }
    rows.append(entry);
    add.disabled=rows.children.length>=16;
  }
  for(const modifier of list(definitions))addRow(modifier);
  return {root:append(node("div","","stack"),rows,add),read:f=>[...rows.children].map(entry=>{
      const i=entry.dataset.modifierIndex,target=formValue(f,"target"+i),operation=formValue(f,"operation"+i)||"",targetId=formValue(f,"targetId"+i)||"";
      const noAmount=customDefenseTargets.includes(target)||customConditionTargets.includes(target)||["advantage","disadvantage"].includes(operation),bound=["minimum","maximum"].includes(operation);
      const amount=noAmount?0:small(f,"amount"+i,bound?1:target==="walking_speed"?-100:-20,bound?30:target==="walking_speed"?100:20);
      const condition=formValue(f,"condition"+i),when={};
      for(const fact of customItemConditions.slice(1)){const key=formValue(f,"when"+i+"-"+fact);if(key)(when[key]??=[]).push(fact);}
      const common={target,...(targetId?{targetId}:{}),...(operation?{operation}:{}),...(condition?{condition}:{}),...(Object.keys(when).length?{when}:{})};
      const type=customDamageTargets.includes(target)?formValue(f,"damageType"+i):"";
      if(!type)return {...common,amount,...(!operation&&target===entry.dataset.legacyTarget?{perLevel:Number(entry.dataset.legacyPerLevel)}:{})};
      const count=small(f,"damageCount"+i,0,10),stat=formValue(f,"damageStat"+i);
      return {...common,component:{type,flat:amount,...(count?{dice:{count,sides:small(f,"damageSides"+i,4,100)}}:{}),...(stat?{ability:{stat,coefficient:1}}:{})}};
    })};
}
function actionAmountEditor(s,prefix,amount,key){
  const enabled=checkField(key,prefix+"enabled",Boolean(amount));
  const fields=node("fieldset","","stack");
  fields.append(numField("inventory.property_dice_count",prefix+"count",String(amount?amount.dice?.count??0:1)),
    inputField("inventory.property_die",prefix+"sides",String(amount?.dice?.sides??8),{choices:[4,6,8,10,12,20,100].map(n=>({value:String(n),label:"d"+n}))}),
    numField("inventory.custom_amount",prefix+"flat",String(amount?.flat??0)),
    inputField("inventory.damage_ability",prefix+"stat",amount?.ability?.stat||"",{choices:[{value:"",label:t("app.none")},...customAbilityTargets.map(value=>({value,label:term(s,"ability",value,value)}))]}));
  const sync=()=>{fields.hidden=!enabled.querySelector("input").checked;fields.disabled=fields.hidden;};
  enabled.addEventListener("change",sync);sync();
  return {root:append(node("div","","stack"),enabled,fields),read:f=>{
    if(!checked(f,prefix+"enabled"))return null;
    const count=small(f,prefix+"count",0,10),stat=formValue(f,prefix+"stat");
    return {flat:small(f,prefix+"flat",-100,100),...(count?{dice:{count,sides:small(f,prefix+"sides",4,100)}}:{}),...(stat?{ability:{stat,coefficient:1}}:{})};
  }};
}
function actionResolutionEditor(s,prefix,a){
  const root=node("div","","stack");
  const mode=inputField("inventory.action_resolution",prefix+"mode",a?.mode||"",{choices:["","automatic","attack","save"].map(value=>({value,label:t("inventory.action_mode_"+(value||"manual"))}))});
  const stats=customAbilityTargets.map(value=>({value,label:term(s,"ability",value,value)}));
  const stat=inputField("inventory.damage_ability",prefix+"stat",a?.ability||"",{choices:[{value:"",label:t("app.none")},...stats]});
  const pb=checkField("inventory.action_proficiency",prefix+"pb",Boolean(a?.proficiency));
  const flat=numField("inventory.custom_amount",prefix+"flat",String(a?.flat??0));
  const save=inputField("inventory.action_save_stat",prefix+"save",a?.saveStat||"dex",{choices:stats});
  const half=checkField("inventory.action_half",prefix+"half",Boolean(a?.halfOnSave));
  const damageEnabled=checkField("inventory.action_damage",prefix+"damage",Boolean(a?.damage?.length));
  const damage=customWeaponFormulaEditor(s,prefix+"damage-",list(a?.damage),false,false,false);
  const damageFields=append(node("fieldset","","stack"),damage.root);
  const healing=actionAmountEditor(s,prefix+"healing-",a?.healing,"inventory.action_healing");
  const temporary=actionAmountEditor(s,prefix+"temporary-",a?.temporary,"inventory.action_temporary");
  const automatic=append(node("fieldset","","stack"),healing.root,temporary.root);
  const gate=append(node("fieldset","","stack"),stat,pb,flat),saveFields=append(node("fieldset","","stack"),save,half);
  const details=append(node("fieldset","","stack"),gate,saveFields,damageEnabled,damageFields,automatic);
  const visible=(field,yes)=>{field.hidden=!yes;field.disabled=!yes;};
  const sync=()=>{const m=mode.querySelector("select").value;visible(details,Boolean(m));visible(gate,m==="attack"||m==="save");visible(saveFields,m==="save");visible(automatic,m==="automatic");visible(damageFields,damageEnabled.querySelector("input").checked);};
  mode.addEventListener("change",sync);damageEnabled.addEventListener("change",sync);sync();
  root.append(mode,details);
  return {root,read:f=>{
    const mode=formValue(f,prefix+"mode");if(!mode)return null;
    const gate=mode!=="automatic",ability=gate?formValue(f,prefix+"stat"):"";
    const heal=mode==="automatic"?healing.read(f):null,temp=mode==="automatic"?temporary.read(f):null;
    return {mode,flat:gate?small(f,prefix+"flat",-100,100):0,proficiency:gate&&checked(f,prefix+"pb"),halfOnSave:mode==="save"&&checked(f,prefix+"half"),...(ability?{ability}:{}),...(mode==="save"?{saveStat:formValue(f,prefix+"save")}:{}),...(checked(f,prefix+"damage")?{damage:damage.read(f).damage}:{}),...(heal?{healing:heal}:{}),...(temp?{temporary:temp}:{})};
  }};
}
function customExpirationEditor(s,prefix,a){
  const root=node("details","","stack"),e=a?.expiration;
  root.append(node("summary",t("inventory.expiration_options")));
  for(const key of ["rounds","turnStarts","turnEnds"])root.append(numField("inventory.expiration_"+key,prefix+key,String(e?.[key]??0)));
  for(const key of ["shortRest","longRest","concentration","manual"])root.append(checkField("inventory.expiration_"+key,prefix+key,Boolean(e?.[key])));
  root.append(inputField("inventory.expiration_conditionEnded",prefix+"conditionEnded",e?.conditionEnded||"",{choices:[{value:"",label:t("app.none")},...personalConditionIDs.map(value=>({value,label:customConditionLabel(value)}))]}),
    inputField("inventory.expiration_group",prefix+"group",a?.effectGroup||""));
  const saveEnabled=checkField("inventory.expiration_save",prefix+"saveEnabled",Boolean(e?.save));
  const saveFields=append(node("fieldset","","stack"),inputField("inventory.action_save_stat",prefix+"saveStat",e?.save?.stat||"wis",{choices:customAbilityTargets.map(value=>({value,label:term(s,"ability",value,value)}))}),numField("inventory.action_dc",prefix+"saveDC",String(e?.save?.dc??15)),inputField("ui.save_against_condition",prefix+"saveCondition",e?.save?.againstCondition||"",{choices:[{value:"",label:t("app.none")},...["incapacitated",...personalConditionIDs].map(value=>({value,label:t("condition."+value)}))]}));
  const sync=()=>{saveFields.hidden=!saveEnabled.querySelector("input").checked;saveFields.disabled=saveFields.hidden;};
  saveEnabled.addEventListener("change",sync);sync();root.append(saveEnabled,saveFields);
  if(e||a?.effectGroup)root.open=true;
  return {root,read:f=>{
    const expiration={};for(const key of ["rounds","turnStarts","turnEnds"])expiration[key]=small(f,prefix+key,0,10000);
    for(const key of ["shortRest","longRest","concentration","manual"])expiration[key]=checked(f,prefix+key);
    const condition=formValue(f,prefix+"conditionEnded");if(condition)expiration.conditionEnded=condition;
    if(checked(f,prefix+"saveEnabled")){const againstCondition=formValue(f,prefix+"saveCondition");expiration.save={stat:formValue(f,prefix+"saveStat"),dc:small(f,prefix+"saveDC",1,100),...(againstCondition?{againstCondition}:{})};}
    const effectGroup=String(formValue(f,prefix+"group")).trim();
    return {...(Object.values(expiration).some(Boolean)?{expiration}:{}),...(effectGroup?{effectGroup}:{})};
  }};
}
function customActionEditor(s,item,personalDefinitions=null){
  const root=node("div","","stack"),rows=node("div","","stack"),editors=new Map();
  let next=0;
  const definitions=personalDefinitions??list(s.customItemActions?.[item?.id]);
  const used=new Set(definitions.map(a=>a.id));
  const add=button("inventory.custom_ability_add",()=>addRow());
  function addRow(a){
    if(rows.children.length>=8)return;
    let id=a?.id;
    if(!id){do{id="ability-"+String(++next);}while(used.has(id));used.add(id);}
    const prefix="ability-"+id+"-";
    const modifiers=customModifierEditor(s,a?.modifiers,prefix);
    const resolution=actionResolutionEditor(s,prefix+"roll-",a?.resolution);
    const expiration=customExpirationEditor(s,prefix+"end-",a);
    const entry=append(node("div","","stack"),
      inputField("inventory.custom_ability_name",prefix+"name",a?.name||""),
      inputField("inventory.custom_charge_cost",prefix+"cost",a?.cost||"action",{choices:["action","bonus","reaction","free"].map(value=>({value,label:t("inventory.custom_charge_cost_"+value)}))}),
      numField("inventory.custom_ability_charges",prefix+"charges",String(a?.charges??0)),
      ...(personalDefinitions===null?[checkField("inventory.custom_ability_consume",prefix+"consume",Boolean(a?.consume))]:[]),
      numField("inventory.custom_ability_duration",prefix+"seconds",String(a?.durationSeconds??0)),
      expiration.root,modifiers.root,resolution.root,
      button("inventory.custom_ability_remove",()=>{entry.remove();editors.delete(id);add.disabled=false;}));
    entry.dataset.customActionId=id;editors.set(id,{modifiers,resolution,expiration});rows.append(entry);add.disabled=rows.children.length>=8;
  }
  for(const a of definitions)addRow(a);
  root.append(node("h3",t("inventory.custom_abilities")),rows,add);
  return {root,read:f=>[...rows.children].map(entry=>{
    const id=entry.dataset.customActionId,prefix="ability-"+id+"-",editor=editors.get(id),resolution=editor.resolution.read(f);
    return {id,name:String(formValue(f,prefix+"name")).trim(),cost:formValue(f,prefix+"cost"),charges:small(f,prefix+"charges",0,100),consume:personalDefinitions===null&&checked(f,prefix+"consume"),durationSeconds:small(f,prefix+"seconds",0,31536000),...editor.expiration.read(f),modifiers:editor.modifiers.read(f),...(resolution?{resolution}:{})};
  })};
}
function customItemDialog(s,item){
  const key=item?"inventory.custom_edit":"inventory.custom_create";
  const modifiers=customModifierEditor(s,s.customItemModifiers?.[item?.id]);
  const actions=customActionEditor(s,item);
  const kind=inputField("inventory.custom_kind","kind",item?.details.kind||"accessory",{choices:customItemKinds.map(value=>({value,label:t("inventory.custom_kind_"+value)}))});
  const weaponBases=list(s.acquisitions).filter(a=>a.catalogId==="srd-weapons");
  const existingBase=list(item?.details.tags).find(tag=>tag.startsWith("custom-weapon-base:"))?.slice("custom-weapon-base:".length);
  const weaponBase=inputField("inventory.custom_weapon_base","weaponBase",existingBase||weaponBases[0]?.id||"",{choices:weaponBases.map(a=>({value:a.id,label:content(s,a.catalogId,a.catalogVersion,"weapon",a.id,a.name)}))});
  const weaponHint=node("p",t("inventory.custom_weapon_scope"),"muted");
  const weaponEditor=customWeaponEditor(s,item?.details.kind==="weapon"?item:null);
  const chargeEditor=customChargeEditor(s,item);
  const category=inputField("inventory.custom_armor_category","armorCategory",item?.details.armor?.category||"light",{choices:["light","medium","heavy"].map(value=>({value,label:t("inventory.custom_armor_"+value)}))});
  const base=numField("inventory.custom_armor_base","armorBase",String(item?.details.armor?.formula?.base??12));
  const shield=numField("inventory.custom_shield_bonus","shieldAC",String(item?.details.shieldAc??2));
  const syncKind=()=>{
    const value=kind.querySelector("select").value;
    weaponHint.hidden=value!=="weapon";
    weaponEditor.root.hidden=value!=="weapon";weaponEditor.root.disabled=weaponEditor.root.hidden;
    for(const field of [category,base,shield,weaponBase]){
      field.hidden=value!==(field===weaponBase?"weapon":field===shield?"shield":"armor");
      field.querySelector("input,select").disabled=field.hidden;
    }
  };
  if(item)kind.querySelector("select").disabled=true;
  kind.addEventListener("change",syncKind);
  syncKind();
  openDialog(key,[
    inputField("inventory.custom_name","name",item?.details.name||""),
    kind,weaponBase,weaponHint,weaponEditor.root,category,base,shield,
    inputField("inventory.custom_description","description",item?.details.description||""),
    checkField("inventory.custom_attunement","requiresAttunement",Boolean(item?.details.requiresAttunement)),
    chargeEditor.root,modifiers.root,actions.root
  ],f=>{
    const selectedKind=item?.details.kind||formValue(f,"kind");
    return confirmed("save_custom_item",{
    ...(item?{instanceId:item.id}:{}),
    kind:selectedKind,
    ...chargeEditor.read(f),
    ...(selectedKind==="weapon"?{weaponBase:formValue(f,"weaponBase"),...weaponEditor.read(f)}:{}),
    ...(selectedKind==="armor"?{armorCategory:formValue(f,"armorCategory"),armorBase:small(f,"armorBase",0,30)}:{}),
    ...(selectedKind==="shield"?{shieldAC:small(f,"shieldAC",0,20)}:{}),
    name:String(formValue(f,"name")).trim(),
    description:String(formValue(f,"description")),
    requiresAttunement:checked(f,"requiresAttunement"),
    modifiers:modifiers.read(f),actions:actions.read(f)
  });
  });
}
function customActionUseDialog(s,item,ability,personal=false,catalog=null){
  const kind=catalog?"use_catalog_ability":personal?"use_personal_ability":"use_custom_item_action",identity=catalog?{abilityId:catalog.id}:personal?{groupId:item.id,actionId:ability.id}:{instanceId:item.id,actionId:ability.id};
  const a=ability.resolution,fields=[node("strong",catalog?t("catalog.ability."+catalog.id):ability.name),node("p",t("inventory.custom_charge_cost_"+ability.cost)),node("p",t("inventory.custom_ability_confirm")),...(ability.consume?[node("p",t("inventory.custom_ability_consume"))]:[])];
  const cleanse=catalog?list(catalog.cleanse).filter(id=>catalog.id!=="paladin-lay-on-hands-self"||id==="disease"||list(s.personalConditions).includes(id)):[];
  if(catalog){
    fields.push(node("p",t("catalog.hint."+catalog.id),"muted"));
    if(catalog.magicalDamage)fields.push(node("p",t("catalog.monk_magical_strike"),"muted"));
    if(catalog.skillCheck)fields.push(checkField("roll.advantage","advantage"),checkField("roll.disadvantage","disadvantage"),inputField("ui.d20_faces","attackFaces"));
    if(catalog.athleticsContest)fields.push(node("p",t("catalog.monk_athletics_contest"),"muted"),checkField("roll.advantage","advantage"),checkField("roll.disadvantage","disadvantage"),inputField("ui.d20_faces","attackFaces"));
    if(catalog.id==="barbarian-rage"&&s.profile.editionId==="2014"&&list(s.classes).some(x=>x.id==="barbarian"&&Number(x.level)>=7))fields.push(node("p",t("catalog.feral_instinct_2014"),"muted"));
    const slots=list(catalog.slotOptions);
    if(slots.length)fields.push(inputField("catalog.conversion_slot","slotPoolId",slots[0].poolId,{choices:slots.map(slot=>({
      value:slot.poolId,label:t(slot.poolId.startsWith("magic:created-slot:")?"catalog.created_slot_level":slot.kind==="pact_slot"?"catalog.conversion_pact_slot":"spell.level",{level:number(slot.level)})
    }))}));
    const creation=list(catalog.slotCreation);
    if(creation.length)fields.push(inputField("catalog.created_slot_choice","slotLevel",String(creation[0].level),{choices:creation.map(slot=>({
      value:String(slot.level),label:t("catalog.created_slot_cost",{level:number(slot.level),cost:number(slot.cost)})
    }))}));
    if(catalog.id==="barbarian-rage"&&s.profile.editionId==="2014"&&list(s.classes).some(c=>c.id==="barbarian"&&c.subclassId==="berserker"&&Number(c.level)>=3))fields.push(checkField("catalog.legacy_frenzy_start","legacyFrenzy"),node("p",t("catalog.legacy_frenzy_hint"),"muted"));
    if(catalog.pounceLimit>0)fields.push(node("p",t("catalog.pounce_hint",{distance:number(catalog.pounceLimit)}),"muted"),numField("catalog.pounce_distance","pounceDistance","0"));
    if(catalog.dieSides)fields.push(node("p",(catalog.dieCount||1)+"d"+catalog.dieSides));
    if(catalog.rollDie)fields.push(inputField("ui.extra_dice_faces","featureFaces"));
    if(catalog.variable)fields.push(numField("catalog.healing_amount","amount","1"),node("p",t("catalog.remaining",{amount:number(catalog.remaining)})));
    if(catalog.allocationLimit)fields.push(node("p",t("catalog.preserve_limit",{amount:number(catalog.allocationLimit)})),numField("catalog.preserve_self","amount","0"),numField("catalog.preserve_other","otherAmount","0"));
    if(cleanse.length)fields.push(node("p",t("catalog.cleanse_hint"),"muted"),...cleanse.map(id=>checkField(id==="disease"?"catalog.disease":"condition."+id,"cleanse-"+id)));
  }
  if(a){
    const bonus=a.flat+(a.ability?Number(s.modifiers[a.ability.toUpperCase()]??s.modifiers[a.ability]??0):0)+(a.proficiency?Number(s.proficiency):0);
    if(a.mode==="attack")fields.push(node("p",t("ui.attack_bonus")+": "+sign(bonus)),inputField("inventory.action_target_ac","targetAc"),checkField("roll.advantage","advantage"),checkField("roll.disadvantage","disadvantage"),inputField("ui.d20_faces","attackFaces"));
    if(a.mode==="attack"&&s.studiedAttacksAvailable)fields.push(checkField("catalog.studied_attack","studiedAttack"),node("p",t("catalog.studied_attack_hint"),"muted"));
    if(a.mode==="attack"&&s.recklessAvailable)fields.push(checkField("catalog.reckless_attack","reckless"),node("p",t("catalog.reckless_hint"),"muted"));
    if(a.mode==="attack"&&a.ability==="str"&&s.frenzyDice){fields.push(node("p",t("catalog.frenzy_hint",{dice:s.frenzyDice}),"muted"));if(s.turn.mode==="untracked")fields.push(checkField("catalog.frenzy_confirm","frenzy"));}
    if(a.mode==="attack"&&a.ability==="str")fields.push(...brutalStrikeFields(s));
    if(a.mode==="save"){
      const maneuver=catalog?.id.startsWith("monk-maneuver-");
      fields.push(node("p",(maneuver?[term(s,"ability","str"),term(s,"ability","dex")].join(" / "):term(s,"ability",a.saveStat,a.saveStat))+" · "+t("inventory.action_dc")+": "+(8+bonus)));
      if(maneuver)fields.push(inputField("catalog.monk_target_save","saveStat","str",{choices:["str","dex"].map(value=>({value,label:term(s,"ability",value,value)}))}));
      const outcomes=maneuver?["failure","success"]:["unresolved","failure","success"];
      fields.push(inputField("inventory.action_save_outcome","saveResult",outcomes[0],{choices:outcomes.map(value=>({value,label:t("inventory.action_outcome_"+value)}))}));
    }
    if(a.damage?.length)fields.push(node("p",a.damage.map(c=>damagePropertyText(s,c)).join(" + ")),inputField("inventory.action_damage_faces","damageFaces"));
    for(const [key,def] of [["healing",a.healing],["temporary",a.temporary]])if(def)fields.push(node("p",t("inventory.action_"+key)+": "+(def.dice?def.dice.count+"d"+def.dice.sides+" + ":"")+def.flat+(def.ability?" + "+term(s,"ability",def.ability.stat,def.ability.stat):"")),inputField("inventory.action_"+key+"_faces",key+"Faces"));
    if(a.temporary)fields.push(inputField("inventory.action_temporary_choice","temporaryChoice","",{choices:[{value:"",label:t("inventory.action_keep_highest")},{value:"keep",label:t("inventory.action_keep")},{value:"replace",label:t("inventory.action_replace")}]}));
    fields.push(node("p",t("inventory.action_manual_hint"),"muted"));
  }
  openDialog("inventory.custom_ability_use",fields,f=>{
    const extra={};
    if(checked(f,"legacyFrenzy"))extra.legacyFrenzy=true;
    if(catalog?.pounceLimit>0)extra.pounceDistance=small(f,"pounceDistance",0,Number(catalog.pounceLimit));
    if(list(catalog?.slotOptions).length)extra.slotPoolId=formValue(f,"slotPoolId");
    if(list(catalog?.slotCreation).length)extra.slotLevel=small(f,"slotLevel",1,5);
    if(catalog?.variable)extra.amount=small(f,"amount",cleanse.length?0:1,Number(catalog.remaining));
    if(catalog?.allocationLimit){const limit=Number(catalog.allocationLimit);extra.amount=small(f,"amount",0,limit);extra.otherAmount=small(f,"otherAmount",0,limit-extra.amount);if(extra.amount+extra.otherAmount===0)throw new APIError("invalid_request",400);}
    if(cleanse.length){const selected=cleanse.filter(id=>checked(f,"cleanse-"+id));if(selected.length)extra.cleanse=selected;}
    if(catalog?.rollDie){const faces=parseFaces(String(formValue(f,"featureFaces")),catalog.dieSides);if(faces)extra.featureFaces=faces;}
    if(catalog?.athleticsContest||catalog?.skillCheck){const faces=parseFaces(String(formValue(f,"attackFaces")),20);return confirmed(kind,{...identity,...extra,roll:{advantage:checked(f,"advantage"),disadvantage:checked(f,"disadvantage"),...(faces?{attackFaces:faces}:{})}});}
    if(!a)return confirmed(kind,{...identity,...extra});
    const roll={};
    if(a.mode==="attack"&&s.studiedAttacksAvailable&&checked(f,"studiedAttack"))roll.studiedAttack=true;
    if(a.mode==="attack"&&s.recklessAvailable&&checked(f,"reckless"))roll.reckless=true;
    if(a.mode==="attack"&&checked(f,"frenzy"))roll.frenzy=true;
    if(a.mode==="attack"&&a.ability==="str"){const brutal=brutalStrikeChoices(s,f);if(brutal.length)roll.brutalStrikes=brutal;}
    if(a.mode==="attack"){const ac=String(formValue(f,"targetAc")).trim();if(ac)roll.targetAc=integer(ac,0,100);roll.advantage=checked(f,"advantage");roll.disadvantage=checked(f,"disadvantage");}
    if(a.mode==="save"){roll.saveResult=formValue(f,"saveResult");if(catalog?.id.startsWith("monk-maneuver-"))roll.saveStat=formValue(f,"saveStat");}
    for(const [key,present,max] of [["attackFaces",a.mode==="attack",20],["damageFaces",a.damage?.length,100],["healingFaces",a.healing,100],["temporaryFaces",a.temporary,100]])if(present){const faces=parseFaces(String(formValue(f,key)),max);if(faces)roll[key]=faces;}
    if(a.temporary){const choice=formValue(f,"temporaryChoice");if(choice)roll.temporaryChoice=choice;}
    return confirmed(kind,{...identity,...extra,roll});
  });
}
function inventoryPanel(s){
  const disabled=blocked()||!canBookkeep(s);
  const p=panel("nav.inventory",node("p",t("inventory.coins")+": "+number(s.coinsCp)+" CP"));
  const attuned=list(s.attunedItemIds);
  if(s.lastScroll){const result=s.lastScroll;p.append(node("p",t(result.success?"inventory.scroll_success":"inventory.scroll_failure",{name:content(s,"srd-spells","v4","spell",result.spellId,result.name),check:result.checkTotal==null?"":number(result.checkTotal)+" / "+result.checkDc})));}
  if(s.armorConsequences?.untrained)p.append(node("p",t("inventory.armor_untrained"),"muted"));
  if(s.armorConsequences?.stealthDisadvantage)p.append(node("p",t("inventory.armor_stealth"),"muted"));
  if(s.armorConsequences?.speedPenalty)p.append(node("p",t("inventory.armor_speed",{amount:number(s.armorConsequences.speedPenalty)}),"muted"));
  p.append(node("p",t("inventory.attuned_count",{count:number(attuned.length),limit:number(s.attunementLimit)})));
  if(s.inventoryWeight){
    const weight=new Intl.NumberFormat(document.documentElement.lang||"en",{maximumFractionDigits:3}).format(Number(s.inventoryWeight.knownMilliLb)/1000);
    const capacity=new Intl.NumberFormat(document.documentElement.lang||"en",{maximumFractionDigits:3}).format(Number(s.inventoryWeight.capacityMilliLb)/1000);
    p.append(node("p",t("inventory.weight_capacity",{weight,capacity})+(BigInt(s.inventoryWeight.unknownQuantity)>0n?" · "+t("inventory.unknown_weight",{count:number(s.inventoryWeight.unknownQuantity)}):"")));
    p.append(node("p",t(s.inventoryWeight.knownOverloaded?"inventory.overloaded":"inventory.coin_weight_unknown"),"muted"));
  }
  if(!canBookkeep(s))p.append(node("p",t("ui.bookkeeping_blocked"),"muted"));
  p.append(button("inventory.custom_create",()=>customItemDialog(s),disabled));
  p.append(row(button("inventory.acquire",()=>acquisitionDialog(s),disabled||!list(s.acquisitions).length),
    button("inventory.equip",()=>openDialog("inventory.equip",[
      inputField("ui.armor","armorId",s.equipment.armorId||"",{choices:[{value:"",label:t("app.none")},...list(s.items).filter(i=>i.details.kind==="armor").map(i=>({value:i.id,label:itemName(s,i)}))]}),
      inputField("ui.shield","shieldId",s.equipment.shieldId||"",{choices:[{value:"",label:t("app.none")},...list(s.items).filter(i=>i.details.kind==="shield").map(i=>({value:i.id,label:itemName(s,i)}))]})
    ],f=>command("equip",equipmentPayload(s,formValue(f,"armorId"),formValue(f,"shieldId")))),disabled)));
  const depleted=list(s.itemCharges).filter(c=>c.remaining<c.capacity&&c.recoveryEvent==="dawn");
  if(depleted.length)p.append(button("inventory.item_dawn",()=>openDialog("inventory.item_dawn",[node("p",t("inventory.item_dawn_confirm")),...depleted.map((c,i)=>c.recoverySides?inputField("inventory.recovery_face","recover"+i,"",{label:itemName(s,list(s.items).find(item=>item.id===c.itemId))+" · d"+c.recoverySides+" + "+c.recoveryFlat+" · "+t("inventory.optional_face")}):node("p",itemName(s,list(s.items).find(item=>item.id===c.itemId))+" · +"+c.recoveryFlat))],f=>confirmed("item_dawn",{sequence:nextSequence(s.itemDawnSequence),recoveryFaces:depleted.flatMap((c,i)=>{if(!c.recoverySides)return [];const value=String(formValue(f,"recover"+i)).trim();return value?[{instanceId:c.itemId,face:integer(value,1,c.recoverySides)}]:[];})})),blocked()||s.turn.mode!=="untracked"));
  for(const item of list(s.items)){
    const equipped=[s.equipment.armorId,s.equipment.shieldId].includes(item.id);
    const bound=attuned.includes(item.id),active=list(s.activeMagicItemIds).includes(item.id),activatable=list(s.activatableMagicItemIds).includes(item.id),potion=list(s.healingPotions).find(p=>p.itemId===item.id),resistancePotion=list(s.resistancePotions).find(p=>p.itemId===item.id),charges=list(s.itemCharges).find(c=>c.itemId===item.id);
    const itemRow=row(node("span",itemName(s,item)+(equipped?" · "+t("ui.equipped"):"")+(bound?" · "+t("inventory.attuned"):"")+(active?" · "+t("inventory.magic_active"):"")+(list(item.details.tags).includes("manual-effect")&&!activatable&&!potion&&!resistancePotion?" · "+t("inventory.manual_effect"):"")),node("strong","× "+number(item.quantity)),
      button("inventory.remove",()=>openDialog("inventory.remove",[node("p",itemName(s,item)),numField("inventory.quantity","quantity","1")],f=>command("remove_item",removalPayload(s,item.id,formValue(f,"quantity")))),disabled));
    itemRow.dataset.instanceId=item.id;
    if(Object.hasOwn(s.customItemModifiers||{},item.id)){
      const modifiers=list(s.customItemModifiers[item.id]);
      const summary=modifiers.map(m=>customTargetLabel(s,m.target)+(m.targetId?" · "+(customPropertyTargetChoices(s,m.target).find(c=>c.value===m.targetId)?.label||m.targetId):"")+(m.operation?" · "+t("inventory.custom_operation_"+m.operation):"")+" "+(m.component?damagePropertyText(s,m.component):customDefenseTargets.includes(m.target)||customConditionTargets.includes(m.target)||["advantage","disadvantage"].includes(m.operation)?"":sign(m.amount)+(m.perLevel?" "+sign(m.perLevel)+" × "+t("ui.level_unit"):""))+(m.condition?" ("+customConditionLabel(m.condition)+")":"")+(m.when?" · "+t("inventory.custom_when"):""));
      if(summary.length)itemRow.append(node("small",summary.join(" · "),"muted"));
      itemRow.append(button("inventory.custom_edit",()=>customItemDialog(s,item),disabled));
    }
    const container=list(s.containers).find(c=>c.itemId===item.id),parent=s.itemContainers?.[item.id];
    const byId=id=>list(s.items).find(i=>i.id===id);
    const weightFmt=v=>new Intl.NumberFormat(document.documentElement.lang||"en",{maximumFractionDigits:3}).format(Number(v)/1000);
    if(parent&&byId(parent))itemRow.append(node("small",t("inventory.inside",{name:itemName(s,byId(parent))})));
    if(container)itemRow.append(node("small",t("inventory.container_load",{weight:weightFmt(container.knownMilliLb),capacity:container.limitMilliLb==null?t("inventory.capacity_unknown"):weightFmt(container.limitMilliLb)})+(BigInt(container.unknownQuantity)>0n?" · "+t("inventory.unknown_weight",{count:number(container.unknownQuantity)}):"")));
    const destinations=list(s.containers).filter(c=>{
      let id=c.itemId;
      while(id){if(id===item.id)return false;id=s.itemContainers?.[id];}
      return true;
    });
    if(!equipped&&!active&&(parent||destinations.length))itemRow.append(button("inventory.move",()=>openDialog("inventory.move",[node("p",itemName(s,item)),node("p",t("inventory.container_note")),inputField("inventory.container","containerId",parent||"",{choices:[{value:"",label:t("inventory.carried_loose")},...destinations.map(c=>({value:c.itemId,label:itemName(s,byId(c.itemId))}))]})],f=>confirmed("move_item",{instanceId:item.id,containerId:formValue(f,"containerId")})),disabled));
    if(item.details.requiresAttunement){
      const key=bound?"inventory.unattune":"inventory.attune";
      itemRow.append(button(key,()=>openDialog(key,[node("p",itemName(s,item)),node("p",t("inventory.attune_confirm"))],()=>confirmed(bound?"unattune_item":"attune_item",{instanceId:item.id})),disabled||(!bound&&attuned.length>=Number(s.attunementLimit))));
    }
    if(activatable){
      const key=active?"inventory.magic_deactivate":"inventory.magic_activate";
      itemRow.append(button(key,()=>openDialog(key,[node("p",itemName(s,item)),node("p",t("inventory.magic_confirm"))],()=>confirmed(active?"deactivate_magic_item":"activate_magic_item",{instanceId:item.id})),disabled||item.details.requiresAttunement&&!bound));
    }
    const scroll=list(s.scrolls).find(c=>c.itemId===item.id);
    if(scroll){
      itemRow.append(node("small",t("inventory.scroll_stats",{level:scroll.level,dc:scroll.saveDc,attack:scroll.attackBonus})));
      if(!list(scroll.modes).length)itemRow.append(node("small",t("inventory.scroll_unreadable")));
      else{
        const available=s.turn.mode==="untracked"||scroll.timing==="reaction"&&s.turn.reactionAvailable||s.turn.phase==="own_turn"&&(scroll.timing==="bonus"?s.turn.bonusAvailable:scroll.timing==="action"&&s.turn.mainAvailable);
        itemRow.append(button("inventory.cast_scroll",()=>openDialog("inventory.cast_scroll",[node("p",itemName(s,item)),node("p",t("inventory.scroll_confirm")),node("small",scroll.castingTime||scroll.timing),inputField("builder.class","classId",scroll.modes[0].classId,{choices:scroll.modes.map(m=>({value:m.classId,label:content(s,"srd-progression","v1","class",m.classId,m.classId)+(m.checkDc?" · "+t("inventory.scroll_check",{dc:m.checkDc,modifier:m.checkModifier}):"")}))}),inputField("inventory.scroll_faces","faces"),...(scroll.selectSelf?[checkField("ui.spell_self","self")]:[]),...temporarySpellFields(scroll.temporaryHp)],f=>{const classId=formValue(f,"classId"),faces=parseFaces(String(formValue(f,"faces")),20);return confirmed("cast_scroll",{instanceId:item.id,classId,...(faces?{faces}:{}),...(scroll.selectSelf?{self:checked(f,"self")}:{}),...temporarySpellPayload(f,scroll.temporaryHp)});}),blocked()||s.conditions.status!=="active"||!available||s.armorConsequences?.spellcastingBlocked));
      }
    }
    if(resistancePotion){
      const available=s.turn.mode==="untracked"||s.turn.phase==="own_turn"&&(resistancePotion.cost==="bonus"?s.turn.bonusAvailable:s.turn.mainAvailable||s.turn.surgeAvailable&&s.turn.attacksRemaining===0);
      itemRow.append(button("inventory.drink_resistance",()=>openDialog("inventory.drink_resistance",[node("p",itemName(s,item)),node("p",t("inventory.resistance_confirm",{type:term(s,"damage",resistancePotion.type,resistancePotion.type)}))],()=>confirmed("drink_potion",{instanceId:item.id})),blocked()||s.conditions.status!=="active"||!available));
    }
    if(potion){
      const available=s.turn.mode==="untracked"||s.turn.phase==="own_turn"&&(potion.cost==="bonus"?s.turn.bonusAvailable:s.turn.mainAvailable||s.turn.surgeAvailable&&s.turn.attacksRemaining===0);
      itemRow.append(button("inventory.drink_potion",()=>openDialog("inventory.drink_potion",[node("p",itemName(s,item)+" · "+potion.count+"d4 + "+potion.flat),node("p",t("inventory.potion_confirm")),inputField("inventory.potion_faces","faces")],f=>{const faces=parseFaces(String(formValue(f,"faces")),4);return confirmed("drink_potion",{instanceId:item.id,...(faces?{faces}:{})});}),blocked()||s.conditions.status!=="active"||!available));
    }
    for(const ability of list(s.customItemActions?.[item.id])){
      const available=(!item.details.requiresAttunement||bound)&&ability.charges<=(charges?.remaining??0)&&customChargeAvailable(s,ability)&&!s.cannotAct;
      itemRow.append(row(node("span",ability.name),button("inventory.custom_ability_use",()=>customActionUseDialog(s,item,ability),blocked()||!available)));
    }
    if(charges){
      itemRow.append(node("span",t("inventory.charges",{remaining:number(charges.remaining),capacity:number(charges.capacity)})));
      if(s.customItemCharges?.[item.id])itemRow.append(node("small",t("inventory.custom_charge_cost_"+charges.cost)+" · "+t("inventory.custom_charge_event_"+charges.recoveryEvent),"muted"));
      if(charges.slotRestorer){
        const options=list(charges.restoreSlots);
        itemRow.append(button("inventory.restore_slot",()=>openDialog("inventory.restore_slot",[node("p",itemName(s,item)),node("p",t("inventory.restore_slot_confirm")),inputField("inventory.restore_slot","poolId",options[0].poolId,{choices:options.map(o=>({value:o.poolId,label:t("inventory.slot_choice",{level:o.level,kind:t(o.kind==="pact_slot"?"inventory.pact_slot":"inventory.ordinary_slot")})}))}),...thiefChargeFields(s,item),...fastHandsFields(s,item,charges)],f=>confirmed("restore_item_slot",{instanceId:item.id,poolId:formValue(f,"poolId"),...thiefChargePayload(f)})),blocked()||s.conditions.status!=="active"||charges.remaining===0||!bound||!options.length||s.turn.mode==="tracked"&&!(s.turn.phase==="own_turn"&&(s.turn.mainAvailable||fastHandsAvailable(s,item,charges)))));
      }else itemRow.append(button("inventory.spend_charges",()=>openDialog("inventory.spend_charges",[node("p",itemName(s,item)),node("p",t("inventory.spend_charges_confirm")),numField("inventory.charge_amount","amount","1"),...(charges.destroyOnEmpty?[inputField("inventory.last_charge_face","lastFace")]:[]),...thiefChargeFields(s,item),...fastHandsFields(s,item,charges)],f=>{const amount=small(f,"amount",1,Math.min(charges.remaining,charges.maxSpend)),face=String(formValue(f,"lastFace")).trim();return confirmed("spend_item_charges",{instanceId:item.id,amount,...thiefChargePayload(f),...(face?{lastFace:integer(face,1,20)}:{})});}),blocked()||s.conditions.status!=="active"||charges.remaining===0||item.details.requiresAttunement&&!bound||!customChargeAvailable(s,charges)&&!fastHandsAvailable(s,item,charges)));
    }
    p.append(itemRow);
  }
  if(!list(s.items).length)p.append(node("p",t("ui.no_items")));
  return p;
}
function secondary(s){
  const box=node("div","","secondary"), tabs=node("nav","","tabs");
  for(const [id,key] of [["features","nav.features"],["training","ui.training"],["inventory","nav.inventory"],["history","nav.history"]]){
    const b=button(key,()=>{activeTab=id;render();});b.setAttribute("aria-pressed",String(activeTab===id));tabs.append(b);
  }
  box.append(tabs);
  if(activeTab==="history"){box.append(historyPanel(s));return box;}
  if(activeTab==="training"){
    const p=panel("ui.training"), seen=new Set();
    for(const g of list(s.training)){
      const key=g.kind+"/"+g.target;
      if(seen.has(key))continue;
      seen.add(key);
      const name=g.kind==="weapon"?weaponName(s,g.target):term(s,g.kind,g.target,g.target);
      p.append(row(node("span",name),node("small",t("ui.training_"+g.kind))));
    }
    p.append(node("h3",t("ui.skill_training")));
    for(const c of list(s.checks).filter(c=>c.kind==="skill"||c.kind==="save")){
      const value=list(c.contributions).find(x=>x.id==="proficiency")?.value;
      if(value&&BigInt(value)>0n)p.append(row(node("span",checkLabel(s,c)),node("small",t(BigInt(value)===2n*BigInt(s.proficiency)?"ui.expertise":"ui.trained"))));
    }
    const originTraits=list(s.origin?.grants).filter(g=>["feature","feat","size","sense","resistance","spell"].includes(g.kind));
  if(originTraits.length){
    p.append(node("h3",t("creator.origin_traits")));
    for(const g of originTraits){
      const detail=g.kind==="spell"?t("creator.manual_origin_spell"):loc.content(s.profile,"hb-sheet-terms","v1",g.kind,g.target,"description","");
      p.append(append(node("div","","stack"),row(node("span",term(s,g.kind,g.target,g.target)),node("small",g.value?number(g.value):"")),detail?node("small",detail,"muted"):node("small","")));
    }
  }
  p.append(node("h3",t("ui.language_group")),node("p",list(s.languages).map(id=>term(s,"language",id,id)).join(", ")));
    box.append(p);return box;
  }
  if(activeTab==="inventory"){
    box.append(inventoryPanel(s));return box;
  }
  const p=panel("nav.features");
  for(const f of list(s.features)){
    const header=row(node("span",feature(s,f.id)),node("small",t("sheet.level",{level:number(f.characterLevel)})));
    if(f.classId==="barbarian"&&(f.id.startsWith("manual-barbarian-")||f.id.startsWith("manual-path-of-the-berserker-"))||f.classId==="fighter"&&(f.id.startsWith("manual-fighter-")||f.id.startsWith("manual-champion-"))||f.classId==="monk"&&(f.id.startsWith("manual-monk-")||f.id.startsWith("manual-way-of-the-open-hand-"))||f.classId==="rogue"&&(f.id.startsWith("manual-rogue-")||f.id.startsWith("manual-thief-"))){
      p.append(append(node("div","","stack"),header,node("small",loc.content(s.profile,"srd-progression","v1","feature",f.id,"description"),"muted")));
    }else p.append(header);
  }
  if(list(s.feats).length){
    p.append(node("h3",t("ui.feats")));
    for(const id of s.feats){
      const name=content(s,"srd-progression","v1","feat",id,term(s,"feat",id,id));
      const detail=loc.content(s.profile,"hb-sheet-terms","v1","feat",id,"description","");
      p.append(append(node("div","","stack"),node("strong",name),...(detail?[node("small",detail,"muted")]:[])));
    }
  }
  if(!list(s.features).length&&!list(s.feats).length)p.append(node("p",t("ui.no_features")));
  p.append(node("h3",t("ui.language_group")),node("p",list(s.languages).map(id=>term(s,"language",id,id)).join(", ")));
  box.append(p);return box;
}
function updateTheme(persist=false){
  const palette=paletteFor(theme.id,theme.custom);
  $("theme").value=theme.id;
  $("custom-theme").hidden=theme.id!=="custom";
  if(palette.valid){
    for(const [key,value] of Object.entries(palette.colors))document.documentElement.style.setProperty("--"+key,value);
    document.documentElement.dataset.theme=palette.dark?"dark":"light";
    if(persist)saveTheme(storage,theme.id,theme.custom);
  }
  if(loc){
    const fmt=value=>loc.number(value,{minimumFractionDigits:1,maximumFractionDigits:1});
    $("theme-feedback").textContent=t(palette.valid?"ui.theme_valid":"ui.theme_invalid",{text:fmt(palette.text),graphic:fmt(palette.graphic)});
  }
}
function setThemeInputs(){
  for(const key of ["bg","surface","text","accent"])$("theme-"+key).value=theme.custom[key];
}
setThemeInputs();
updateTheme();
$("theme").addEventListener("change",()=>{theme.id=$("theme").value;updateTheme(true);});
for(const key of ["bg","surface","text","accent"])$("theme-"+key).addEventListener("input",()=>{theme.custom[key]=$("theme-"+key).value;updateTheme(true);});
$("theme-reset").addEventListener("click",()=>{theme.custom=defaultCustom();setThemeInputs();updateTheme(true);});
function portraitAsset(s){
  const m=mediaController.state;
  return signedIn&&!m.stale&&m.id===s.id&&m.manifest?.ownerId===sessionOwner?list(m.manifest.assets).find(a=>a.section==="portrait"&&a.position===0):null;
}
function portraitDialog(s){
  const m=mediaController.state;
  if(m.id!==s.id||m.busy||m.pending||m.stale||m.manifest?.ownerId!==sessionOwner)throw new APIError("stale");
  const input=node("input");input.type="file";input.name="portrait";input.accept="image/png,image/jpeg";
  const label=append(node("label","","field"),node("span",t("ui.choose_portrait")),input);
  const preview=node("img","","portrait-preview");preview.alt=t("ui.portrait_preview");preview.hidden=true;
  const hint=node("p",t("ui.portrait_limits"),"muted");
  input.addEventListener("change",()=>{
    releasePortraitPreview();preview.hidden=true;preview.removeAttribute("src");
    const file=input.files?.[0];
    if(!file)return;
    if(file.size<1||file.size>MAX_IMAGE_BYTES||!["image/png","image/jpeg"].includes(file.type)){
      $("dialog-feedback").textContent=t("error.invalid_request");return;
    }
    $("dialog-feedback").textContent="";
    portraitPreviewURL=URL.createObjectURL(file);preview.src=portraitPreviewURL;preview.hidden=false;
  });
  const fields=[label,preview,hint];
  if(portraitAsset(s))fields.push(button("ui.remove_portrait",()=>{
    releasePortraitPreview();
    return stage([node("p",t("ui.remove_portrait_confirm"))],"ui.remove_portrait",()=>mediaController.remove("portrait",0));
  }));
  openDialog("ui.edit_portrait",fields,f=>{
    const file=f.get("portrait");
    return mediaController.put("portrait",0,file);
  });
}
function portraitControl(s){
  const m=mediaController.state,asset=portraitAsset(s);
  const b=node("button","","portrait");b.type="button";b.setAttribute("aria-label",t("ui.edit_portrait"));
  b.disabled=blocked()||m.busy||!!m.pending||m.stale||m.id!==s.id||m.manifest?.ownerId!==sessionOwner;
  const url=asset&&imageCache.url(asset.id);
  if(url){
    const img=node("img");img.src=url;img.alt=t("ui.character_portrait",{name:s.name});
    img.addEventListener("error",()=>{b.replaceChildren(node("span",s.name.slice(0,1)));},{once:true});
    b.append(img);
  }else b.append(node("span",s.name.slice(0,1)));
  b.addEventListener("click",()=>perform(()=>portraitDialog(s)));
  return b;
}
function portraitStatus(s){
  const m=mediaController.state, status=node("div","","portrait-status");
  if(m.id!==s.id)return status;
  if(m.pending)status.append(node("p",t("ui.media_pending"),"muted"));
  else if(m.error)status.append(node("p",errorText(m.error),"muted"));
  const asset=portraitAsset(s), imageError=asset&&imageCache.error(asset.id);
  if(imageError)status.append(node("p",errorText(imageError),"muted"));
  if(!m.busy&&m.pending)status.append(button("ui.retry_operation",()=>mediaController.retry(),false));
  else if(!m.busy&&(m.stale||imageError))status.append(button("ui.refresh_portrait",()=>mediaController.load(s.id),false));
  return status;
}
function render(){
  if(!loc)return;
  document.documentElement.lang=loc.locale;
  for(const e of document.querySelectorAll("[data-i18n]"))e.textContent=t(e.dataset.i18n);
  $("language").value=loc.locale;
  updateTheme();
  $("cancel").disabled=controller.state.busy||mediaController.state.busy;
  const st=controller.state;
  $("login").hidden=signedIn;
  $("create-character").hidden=!signedIn;$("create-character").disabled=st.busy||!!st.pending||mediaBlocked();
  $("logout").hidden=!signedIn;$("logout").disabled=st.busy||!!st.pending||mediaBlocked();
  $("open").hidden=!signedIn;$("character-id").disabled=st.busy||!!st.pending||mediaBlocked();
  $("open").querySelector("button").disabled=st.busy||!!st.pending||mediaBlocked();
  $("feedback").textContent=message?errorText(message):st.pending?t("ui.pending"):st.stale?t("ui.stale"):st.busy?t("ui.busy"):"";
  $("recovery").replaceChildren();
  if(st.pending&&!st.busy)$("recovery").append(button("ui.retry_operation",()=>controller.retry(),false,"primary"));
  if(st.stale&&!st.pending&&!st.busy)$("recovery").append(button("ui.refresh",()=>controller.load(st.id),mediaBlocked(),"primary"));
  const root=$("sheet");
  root.replaceChildren();
  if(!signedIn){root.append(node("p",t("ui.no_owner")));return;}
  if(!st.sheet){
    if(st.draft)root.append(panel("builder.finalize",node("h1",st.draft.document.name),button("builder.finalize",()=>openDialog("builder.finalize",[checkField("ui.confirm_external","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("initialize");}),blocked(),"primary")));
    else root.append(node("p",t("ui.no_full_creation")));
    return;
  }
  const s=st.sheet,o=s.origin;
  if(searchCharacter!==s.id){searchCharacter=s.id;spellQuery="";spellFilter="all";}
  const classes=list(s.classes).map(c=>content(s,"srd-progression","v1","class",c.id,c.id)+" "+number(c.level)+(c.subclassId?" · "+content(s,"srd-progression","v1","subclass",c.subclassId,c.subclassId):"")).join(" / ");
  const origin=[["species",o.speciesId],["variant",o.variantId],["background",o.backgroundId]].map(([k,id])=>content(s,o.catalogId,o.catalogVersion,k,id,id)).filter(Boolean).join(" · ");
  root.append(append(node("header","","identity panel"),portraitControl(s),append(node("div"),node("h1",s.name),node("p",origin),node("strong",classes),node("p",t("sheet.profile",{edition:s.profile.editionId})+" · "+t("ui.revision",{revision:s.revision}),"muted"),portraitStatus(s))));
  const perception=list(s.checks).find(c=>c.id==="perception");
  const metrics=node("div","","metrics");
  for(const [key,value] of [["sheet.level",s.level],["sheet.armor_class",s.armorClass],["sheet.proficiency",sign(s.proficiency)],["sheet.passive_perception",perception?.passive]]){
    metrics.append(append(node("div","","metric"),node("b",value==null?"—":typeof value==="string"&&value.startsWith("+")?value:number(value)),node("span",key==="sheet.level"?t("sheet.level",{level:""}).trim():t(key))));
  }
  const initiative=button("sheet.initiative",()=>openCheck(s.initiative),blocked(),"metric metric-button");
  initiative.prepend(node("b",sign(s.initiative.total)));
  initiative.setAttribute("aria-label",t("sheet.initiative")+" "+sign(s.initiative.total));
  const lastInitiative=[...list(s.rollHistory)].reverse().find(x=>x.checkKind==="initiative");
  if(lastInitiative)initiative.append(node("small",t("ui.last_roll",{value:number(lastInitiative.total)})));
  const speed=append(node("div","","metric"),node("b",s.baseSpeed==null?"-":number(s.effectiveSpeed??s.baseSpeed)),node("span",t(s.effectiveSpeed!==s.baseSpeed?"ui.effective_speed":"ui.base_speed")));
  metrics.append(initiative,speed);
  const ac=append(node("details","","calculation panel"),node("summary",t("ui.ac_details")));
  for(const detail of list(s.acDetails)){
    if(detail.id.startsWith("spell:")){
      ac.append(row(node("span",contributionName(s,detail)),node("strong",sign(detail.value))));
      continue;
    }
    const label=detail.id.startsWith("magic-item:")?t("inventory.magic_bonus")+": "+itemName(s,list(s.items).find(i=>i.id===detail.id.slice("magic-item:".length))):detail.id==="shield"?t("ui.shield"):detail.id==="progression:fighting-style:defense"?t("ui.defense_style"):detail.id==="equipment:unarmored"?t("ui.unarmored"):t("ui.ac_component");
    ac.append(row(node("span",label),node("strong",sign(detail.value))));
  }
  root.append(metrics,ac);
  const play=append(node("div","","play stack"),...healthPanel(s),turnPanel(s),actionPanel(s),personalAbilityPanel(s),restPanel(s));
  const resources=panel("sheet.resources"),slots=panel("sheet.spell_slots");
  for(const r of [...list(s.session.hitDice),...list(s.session.resources)]){
    (["spell_slot","pact_slot"].includes(r.pool.definition.kind)?slots:resources).append(poolRow(s,r.pool));
  }
  if(resources.children.length===1)resources.append(node("p",t("ui.no_resources")));
  if(slots.children.length===1)slots.append(node("p",t("ui.no_resources")));
  play.append(resources);
  root.append(append(node("div","","layout"),append(node("div","","stats stack"),statsPanel(s)),play,append(node("div","","magic stack"),slots,spellPanel(s))),secondary(s));
}
$("cancel").addEventListener("click",()=>{if(!controller.state.busy&&!mediaController.state.busy)$("dialog").close();});
$("dialog").addEventListener("cancel",e=>{if(controller.state.busy||mediaController.state.busy)e.preventDefault();});
$("dialog").addEventListener("close",()=>{releasePortraitPreview();$("dialog").classList.remove("advance-dialog");dialogAction=null;const submit=$("dialog-form").querySelector('[type=submit]');submit.disabled=false;submit.dataset.i18n="app.confirm";submit.textContent=t("app.confirm");});
$("dialog-form").addEventListener("submit",async e=>{
  e.preventDefault();
  if(!dialogAction)return;
  const submit=e.currentTarget.querySelector('[type=submit]');
  submit.disabled=true;
  const action=dialogAction;
  try{const result=await action(new FormData(e.currentTarget));if(result!=="keep")$("dialog").close();else return;}
  catch(err){if(controller.state.pending||controller.state.stale||mediaController.state.pending||mediaController.state.stale){message=err;$("dialog").close();render();}else $("dialog-feedback").textContent=errorText(err);}
  submit.disabled=false;
});
$("language").addEventListener("change",()=>{loc.setLocale($("language").value);render();});
$("create-character").addEventListener("click",()=>{if(!$("create-character").disabled)location.assign("/creator");});
$("open").addEventListener("submit",e=>{e.preventDefault();if(!mediaBlocked())perform(()=>controller.load($("character-id").value.trim()));});
$("login").addEventListener("click",()=>perform(async()=>{const result=await request(fetch,"/auth/login","{}");const url=new URL(result.url);if(url.protocol!=="https:")throw new APIError("service_unavailable");location.assign(url);}));
$("logout").addEventListener("click",()=>perform(async()=>{if(mediaBlocked())throw new APIError("pending");await request(fetch,"/auth/logout","{}");await revokeSession(true);controller.clear();message=null;}));
window.addEventListener("beforeunload",e=>{if(controller.state.pending||mediaController.state.pending){e.preventDefault();e.returnValue="";}});
const SESSION_SIGNAL="hb.media.session-change.v1";
let sessionChannel;
try{sessionChannel=new BroadcastChannel(SESSION_SIGNAL);}catch{}
async function revokeSession(notify){
  authEpoch++;signedIn=false;sessionOwner="";imageCache.reset();releasePortraitPreview();
  if($("dialog").open)$("dialog").close();
  $("fields").replaceChildren();$("dialog-feedback").textContent="";
  render();
  if(notify){try{storage?.setItem(SESSION_SIGNAL,crypto.randomUUID());}catch{}try{sessionChannel?.postMessage("changed");}catch{}}
  await imageCache.purge();
}
window.addEventListener("storage",e=>{if(e.key===SESSION_SIGNAL)revokeSession(false);});
if(sessionChannel)sessionChannel.onmessage=()=>revokeSession(false);
let checkingSession=false;
async function recheckSession(){
  if(!signedIn||checkingSession||mediaBlocked()||controller.state.busy)return;
  checkingSession=true;
  const epoch=authEpoch;
  imageCache.reset();render();
  try{
    const me=await request(fetch,"/auth/me");
    if(epoch!==authEpoch)return;
    if(me.id!==sessionOwner){await revokeSession(true);return;}
    const sheet=controller.state.sheet;
    if(sheet&&!mediaBlocked())await mediaController.load(sheet.id);
  }catch(err){if(epoch===authEpoch&&(err.status===401||err.status===403))await revokeSession(true);}
  finally{checkingSession=false;}
}
document.addEventListener("visibilitychange",()=>{if(document.visibilityState==="visible")recheckSession();});
async function boot(){
  try{
    loc=createLocalizer(await loadBundles(fetch.bind(window),storage),{storage,languages:navigator.languages,onMissing:({key})=>console.warn("Missing localization:",key)});
    try{const epoch=authEpoch,me=await request(fetch,"/auth/me");if(epoch===authEpoch&&typeof me.id==="string"&&me.id){sessionOwner=me.id;await imageCache.retainOwner(me.id);if(epoch===authEpoch)signedIn=true;}}catch(err){if(err.status!==401)message=err;else await imageCache.purge();}
    render();
    const id=new URLSearchParams(location.search).get("character");
    if(signedIn&&validID(id)){$("character-id").value=id;await perform(()=>controller.load(id));}
  }catch{ $("feedback").textContent="Language resources unavailable / Языковые ресурсы недоступны"; }
}
boot();

function thiefChargeFields(s,item){
  return s.profile.editionId==="2024"&&item.origin&&list(s.classes).some(c=>c.id==="rogue"&&c.subclassId==="thief"&&Number(c.level)>=13)?[node("p",t("catalog.thief_charge_hint"),"muted"),inputField("catalog.thief_charge_face","thiefFace")]:[];
}
function thiefChargePayload(f){
  const face=String(formValue(f,"thiefFace")||"").trim();
  return {...(face?{thiefFace:integer(face,1,6)}:{}),...(checked(f,"fastHands")?{fastHands:true}:{})};
}

function fastHandsAvailable(s,item,charges){
  return s.profile.editionId==="2024"&&!!item.origin&&charges.cost==="action"&&list(s.classes).some(c=>c.id==="rogue"&&c.subclassId==="thief"&&Number(c.level)>=3)&&(s.turn.mode==="untracked"||s.turn.phase==="own_turn"&&s.turn.bonusAvailable);
}
function fastHandsFields(s,item,charges){
  return fastHandsAvailable(s,item,charges)?[checkField("catalog.fast_hands_magic","fastHands")]:[];
}
