import {createLocalizer,loadBundles} from "/api/i18n/v1/client.mjs";
import {createController,request,APIError,decimal,integer,parseFaces,nextSequence} from "./controller.mjs";

const $ = id => document.getElementById(id);
let storage;
try { storage = localStorage; } catch { storage = undefined; }
let loc, signedIn = false, message = null, dialogAction = null, activeTab = "features";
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
const controller=createController({fetcher:fetch.bind(window),changed:()=>render()});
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
  if(d.id.includes("stonecunning"))return term(s,"feature","stonecunning",d.name);
  if(d.id.includes("magic-initiate"))return term(s,"resource","magic-initiate",d.name);
  return d.name;
}
function itemName(s,item){
  const o=item.origin;
  if(!o||item.customized||o.origin!=="official")return item.details.name;
  const prefix=[s.profile.systemId,s.profile.editionId,s.profile.rulesetVersion].join(":")+":";
  if(!o.sourceId.startsWith(prefix))return item.details.name;
  const catalog=o.sourceId.slice(prefix.length);
  return content(s,catalog,o.version,catalog==="srd-weapons"?"weapon":"item",o.id,item.details.name);
}
function inputField(key,name,value="",options={}){
  const label=node("label","","field"+(options.type==="checkbox"?" check":""));
  const text=node("span",t(key));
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
function openCheck(c){
  openDialog("ui.roll_mode",rollFields(),f=>command("check_roll",{checkKind:c.kind,checkId:c.id,...rollPayload(f)}));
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
  const h=s.session.hp,c=s.conditions;
  const meter=node("progress","","bar");meter.max=Number(h.maximum);meter.value=Number(h.current);meter.setAttribute("aria-label",t("sheet.hit_points"));
  const buttons=row(
    button("ui.set_hp",()=>askAmount("ui.set_hp","set_current_hp","value",h.current),blocked()),
    button("sheet.damage",()=>askAmount("sheet.damage","damage","amount","0",[checkField("ui.critical_damage","critical")],f=>({critical:checked(f,"critical")})),blocked()),
    button("sheet.heal",()=>askAmount("sheet.heal","heal","amount","0"),blocked()),
    button("sheet.temporary_hp",()=>askAmount("sheet.temporary_hp","temporary_hp","amount",h.temporary,[checkField("ui.replace_temporary","replace")],f=>({replace:checked(f,"replace")})),blocked())
  );
  const status=panel("sheet.conditions",row(node("span",term(s,"condition",c.status,c.status),"tag"),node("span",t("ui.exhaustion",{value:number(c.exhaustion)}))));
  if(c.status==="unstable"){
    status.append(row(node("span",t("ui.successes")+": "+number(c.successes)),node("span",t("ui.failures")+": "+number(c.failures))),
      row(button("roll.death_save",()=>openDialog("roll.death_save",rollFields(),f=>confirmed("death_save",rollPayload(f))),blocked()),
      button("ui.stabilize",()=>openDialog("ui.stabilize",[checkField("ui.confirm_external","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("stabilize");}),blocked())));
  }
  return [panel("sheet.hit_points",node("div",number(h.current)+" / "+number(h.maximum),"hpbig"),meter,node("p",t("sheet.temporary_hp")+": "+number(h.temporary)),buttons),status];
}
function turnPanel(s){
  const q=s.turn, tracking=q.mode==="tracked";
  const p=panel("ui.turn_counts",row(node("strong",term(s,"phase",q.phase,q.phase)),button(tracking?"sheet.untrack":"sheet.track",()=>confirmed("tracking",{mode:tracking?"untracked":"tracked"}),blocked())));
  if(!tracking)return p;
  const own=q.phase==="own_turn";
  p.append(row(button("sheet.start_turn",()=>openDialog("sheet.start_turn",[numField("ui.movement_allowance","movement","0")],f=>confirmed("start_turn",{sequence:nextSequence(q.sequence),movement:small(f,"movement",0,1000000)})),blocked()||own),
    button("sheet.end_turn",()=>confirmed("end_turn"),blocked()||!own)));
  const counts=node("div","","counts");
  for(const [cost,available] of [["action",q.mainAvailable],["bonus",q.bonusAvailable],["reaction",q.reactionAvailable]]){
    const b=node("button",term(s,"action",cost)+" · "+t(available?"sheet.available":"sheet.spent"));
    b.type="button"; b.disabled=blocked()||!available;b.addEventListener("click",()=>perform(()=>openDialog("ui.manual_confirm",[checkField("ui.confirm_external","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("spend_action",{cost,distance:0});})));counts.append(b);
  }
  p.append(counts,row(node("span",t("ui.remaining_attacks")+": "+number(q.attacksRemaining)+" / "+number(q.attacksPerAction)),button("roll.weapon",()=>confirmed("spend_action",{cost:"attack_part",distance:0}),blocked()||!own||(!q.mainAvailable&&q.attacksRemaining===0))),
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
    for(const c of checks){
      const label=c.kind==="ability"?t("ui.ability_mode"):c.kind==="save"?t("sheet.saves"):term(s,"skill",c.id,c.id);
      const b=node("button",sign(c.total));b.type="button";b.disabled=blocked();b.setAttribute("aria-label",label+" "+sign(c.total));b.addEventListener("click",()=>perform(()=>openCheck(c)));
      box.append(row(node("span",label),b));
    }
    p.append(box);
  }
  return p;
}
function weaponDialog(s,w){
  const ammo=list(s.items).filter(i=>i.origin?.id===w.ammunitionId);
  const fields=[inputField("ui.distance","distance",w.kind==="ranged"?"30":"5",{numeric:true,required:true}),inputField("ui.hands","hands",w.kind==="ranged"?"2":"1",{choices:[{value:"1",label:t("ui.one_hand")},{value:"2",label:t("ui.two_hands")}]}),checkField("roll.advantage","advantage"),checkField("roll.disadvantage","disadvantage"),inputField("roll.target_ac","targetAc"),checkField("ui.confirm_external","confirmed")];
  if(w.ammunitionId)fields.push(inputField("ui.ammunition","ammo",ammo[0]?.id||"",{choices:ammo.map(i=>({value:i.id,label:itemName(s,i)+" × "+number(i.quantity)}))}));
  openDialog("ui.preview_attack",fields,async f=>{
    if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);
    const target=String(formValue(f,"targetAc")).trim();
    const payload={confirmed:true,itemId:w.itemId,mode:w.kind,hands:small(f,"hands",1,2),distance:small(f,"distance",0,1000000),advantage:checked(f,"advantage"),disadvantage:checked(f,"disadvantage"),...(target?{targetAc:decimal(target)}:{}),...(w.ammunitionId&&formValue(f,"ammo")?{ammunitionItemId:formValue(f,"ammo")}:{})};
    const v=await controller.preview(payload);
    // Keep the exact confirmed context. Preview itself never spends.
    $("fields").replaceChildren(node("p",t("ui.attack_bonus")+": "+sign(v.attackBonus)),node("p",t("ui.attack_dice")+": "+number(v.normalDiceCount)+"d"+number(v.diceSides)+" / "+number(v.criticalDiceCount)+"d"+number(v.diceSides)),node("p",v.available?t("sheet.available"):t("block."+v.reason)),node("p",t("ui.no_auto_effects"),"muted"));
    dialogAction=()=>confirmed("weapon_attack",payload);
    $("dialog-form").querySelector('[type=submit]').disabled=!v.available;
    return "keep";
  });
}
function actionPanel(s){
  const p=panel("sheet.attacks",button("roll.free",freeRoll,blocked()));
  for(const w of list(s.weapons)){
    p.append(row(node("span",content(s,w.catalogId,w.catalogVersion,"weapon",w.weaponId,w.name)+" · "+w.baseDice.count+"d"+w.baseDice.sides),button("ui.preview_attack",()=>weaponDialog(s,w),blocked())));
  }
  if(!list(s.weapons).length)p.append(node("p",t("ui.no_weapons"),"muted"));
  for(const f of list(s.features))if(f.id==="second-wind")p.append(row(node("span",feature(s,f.id)),button("ui.feature_second_wind",()=>openDialog("ui.feature_second_wind",[numField("ui.face","face","1")],x=>confirmed("second_wind",{face:small(x,"face",1,10)})),blocked())));
  if(list(s.session.resources).some(x=>x.pool.definition.id==="origin:dwarf:stonecunning"))p.append(button("ui.stonecunning",()=>openDialog("ui.stonecunning",[checkField("ui.confirm_external","confirmed")],x=>{if(!checked(x,"confirmed"))throw new APIError("invalid_request",400);return confirmed("stonecunning");}),blocked()));
  return p;
}
function spellPanel(s){
  const p=panel("nav.spells");
  const groups=new Map();
  for(const spell of list(s.spells)){if(!groups.has(spell.level))groups.set(spell.level,[]);groups.get(spell.level).push(spell);}
  for(const [level,spells] of [...groups].sort(([a],[b])=>a-b)){
    p.append(node("h3",level===0?t("spell.cantrip"):t("spell.level",{level:number(level)})));
    for(const spell of spells){
      const name=content(s,spell.catalogId,spell.catalogVersion,"spell",spell.id,spell.name);
      const box=append(node("div","","spell"),node("strong",name),node("p",term(s,"action",spell.timing,spell.timing)+" · "+term(s,"school",spell.school,spell.school),"muted"));
      for(const mode of list(spell.modes)){
        const modes=list(mode.options);
        const info=[term(s,"ability",mode.ability,mode.ability)];
        if(mode.attackBonus!==undefined)info.push(t("spell.attack_bonus")+" "+sign(mode.attackBonus));
        if(mode.saveDc!==undefined)info.push(t("spell.save_dc")+" "+number(mode.saveDc));
        box.append(node("p",info.join(" · "),"muted"));
        for(const o of modes){
          const label=o.poolId?t("ui.cast_level",{level:number(o.level)})+" · "+number(o.remaining):t("ui.no_slot");
          const effects=list(o.effects).map(e=>(e.count?e.count+"d"+e.sides:"")+(e.flat?(e.flat>0?"+":"")+e.flat:"")+(e.type?" "+term(s,"damage",e.type,e.type):"")).filter(Boolean).join(" · ");
          box.append(row(node("span",label+" "+effects),button("spell.cast",()=>openDialog("spell.cast",[node("p",name+" · "+label),node("p",t("ui.no_auto_effects")),checkField("ui.confirm_external","confirmed"),checkField("ui.reaction_confirmed","reaction")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("cast",{accessId:mode.accessId,poolId:o.poolId,reactionConfirmed:checked(f,"reaction")});}),blocked()||Boolean(o.poolId)&&BigInt(o.remaining)<=0n)));
        }
      }
      p.append(box);
    }
  }
  if(!groups.size)p.append(node("p",t("ui.no_spells"),"muted"));
  return p;
}
function restPanel(s){
  const p=panel("rest.recovery");
  for(const [key,event,seconds] of [["sheet.short_rest","short_rest","3600"],["sheet.long_rest","long_rest","28800"]])p.append(button(key,()=>openDialog(key,[node("p",t("ui.rest_simple")),numField("ui.rest_seconds","seconds",seconds),checkField("rest.confirmed","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("rest",{event,sequence:nextSequence(s.lifecycle.sequence),seconds:dec(f,"seconds")});}),blocked()||s.turn.mode==="tracked"));
  p.append(button("ui.time",()=>openDialog("ui.time",[numField("ui.rest_seconds","seconds","600")],f=>confirmed("advance_time",{sequence:nextSequence(s.lifecycle.sequence),seconds:dec(f,"seconds")})),blocked()));
  return p;
}
function historyPanel(s){
  const p=panel("nav.history");
  for(const e of [...list(s.rollHistory)].reverse()){
    const label=e.kind==="check"?term(s,e.checkKind==="skill"?"skill":"ability",e.checkId,e.checkId):t("roll."+e.kind);
    const desc=[list(e.d20).join(", "),...list(e.terms).map(x=>x.id==="situational-modifier"?t("roll.situational_modifier")+" "+sign(x.value):x.name+" "+sign(x.value))].filter(Boolean).join(" · ");
    p.append(append(node("div","","history"),row(node("strong",label),node("strong",number(e.total))),node("small",desc),...(e.outcome?[node("p",t("roll."+e.outcome))]:[]),...(e.damage?[node("p",t("sheet.damage")+": "+number(e.damage.total)+" "+term(s,"damage",e.damage.type,e.damage.type))]:[])));
  }
  if(!list(s.rollHistory).length)p.append(node("p",t("ui.no_history"),"muted"));
  return p;
}
function secondary(s){
  const box=node("div","","secondary"), tabs=node("nav","","tabs");
  for(const [id,key] of [["features","nav.features"],["inventory","nav.inventory"],["history","nav.history"]]){
    const b=button(key,()=>{activeTab=id;render();});b.setAttribute("aria-pressed",String(activeTab===id));tabs.append(b);
  }
  box.append(tabs);
  if(activeTab==="history"){box.append(historyPanel(s));return box;}
  if(activeTab==="inventory"){
    const p=panel("nav.inventory",node("p",t("inventory.coins")+": "+number(s.coinsCp)+" CP"));
    for(const item of list(s.items))p.append(row(node("span",itemName(s,item)),node("strong","× "+number(item.quantity))));
    if(!list(s.items).length)p.append(node("p",t("ui.no_items")));
    box.append(p);return box;
  }
  const p=panel("nav.features");
  for(const f of list(s.features))p.append(row(node("span",feature(s,f.id)),node("small",t("sheet.level",{level:number(f.characterLevel)}))));
  if(!list(s.features).length)p.append(node("p",t("ui.no_features")));
  p.append(node("h3",t("ui.language_group")),node("p",list(s.languages).map(id=>term(s,"language",id,id)).join(", ")));
  box.append(p);return box;
}
function render(){
  if(!loc)return;
  document.documentElement.lang=loc.locale;
  for(const e of document.querySelectorAll("[data-i18n]"))e.textContent=t(e.dataset.i18n);
  $("language").value=loc.locale;
  const st=controller.state;
  $("login").hidden=signedIn;
  $("logout").hidden=!signedIn;$("logout").disabled=st.busy||!!st.pending;
  $("open").hidden=!signedIn;$("character-id").disabled=st.busy||!!st.pending;
  $("open").querySelector("button").disabled=st.busy||!!st.pending;
  $("feedback").textContent=message?errorText(message):st.pending?t("ui.pending"):st.stale?t("ui.stale"):st.busy?t("ui.busy"):"";
  $("recovery").replaceChildren();
  if(st.pending&&!st.busy)$("recovery").append(button("ui.retry_operation",()=>controller.retry(),false,"primary"));
  if(st.stale&&!st.pending&&!st.busy)$("recovery").append(button("ui.refresh",()=>controller.load(st.id),false,"primary"));
  const root=$("sheet");
  root.replaceChildren();
  if(!signedIn){root.append(node("p",t("ui.no_owner")));return;}
  if(!st.sheet){
    if(st.draft)root.append(panel("builder.finalize",node("h1",st.draft.document.name),button("builder.finalize",()=>openDialog("builder.finalize",[checkField("ui.confirm_external","confirmed")],f=>{if(!checked(f,"confirmed"))throw new APIError("invalid_request",400);return confirmed("initialize");}),blocked(),"primary")));
    else root.append(node("p",t("ui.no_full_creation")));
    return;
  }
  const s=st.sheet,o=s.origin;
  const classes=list(s.classes).map(c=>content(s,"srd-progression","v1","class",c.id,c.id)+" "+number(c.level)+(c.subclassId?" · "+content(s,"srd-progression","v1","subclass",c.subclassId,c.subclassId):"")).join(" / ");
  const origin=[["species",o.speciesId],["variant",o.variantId],["background",o.backgroundId]].map(([k,id])=>content(s,o.catalogId,o.catalogVersion,k,id,id)).filter(Boolean).join(" · ");
  root.append(append(node("header","","identity panel"),node("div",s.name.slice(0,1),"portrait"),append(node("div"),node("h1",s.name),node("p",origin),node("strong",classes),node("p",t("sheet.profile",{edition:s.profile.editionId})+" · "+t("ui.revision",{revision:s.revision}),"muted"))));
  const perception=list(s.checks).find(c=>c.id==="perception");
  const metrics=node("div","","metrics");
  for(const [key,value] of [["sheet.level",s.level],["sheet.armor_class",s.armorClass],["sheet.proficiency",sign(s.proficiency)],["sheet.passive_perception",perception?.passive]]){
    metrics.append(append(node("div","","metric"),node("b",value==null?"—":typeof value==="string"&&value.startsWith("+")?value:number(value)),node("span",key==="sheet.level"?t("sheet.level",{level:""}).trim():t(key))));
  }
  root.append(metrics);
  const play=append(node("div","","play stack"),...healthPanel(s),turnPanel(s),actionPanel(s),restPanel(s));
  const resources=panel("sheet.resources"),slots=panel("sheet.spell_slots");
  for(const r of [...list(s.session.hitDice),...list(s.session.resources)]){
    (["spell_slot","pact_slot"].includes(r.pool.definition.kind)?slots:resources).append(poolRow(s,r.pool));
  }
  if(resources.children.length===1)resources.append(node("p",t("ui.no_resources")));
  if(slots.children.length===1)slots.append(node("p",t("ui.no_resources")));
  play.append(resources);
  root.append(append(node("div","","layout"),append(node("div","","stats stack"),statsPanel(s)),play,append(node("div","","magic stack"),slots,spellPanel(s))),secondary(s));
}
$("cancel").addEventListener("click",()=>$("dialog").close());
$("dialog").addEventListener("close",()=>{dialogAction=null;$("dialog-form").querySelector('[type=submit]').disabled=false;});
$("dialog-form").addEventListener("submit",async e=>{
  e.preventDefault();
  if(!dialogAction)return;
  const submit=e.currentTarget.querySelector('[type=submit]');
  submit.disabled=true;
  const action=dialogAction;
  try{const result=await action(new FormData(e.currentTarget));if(result!=="keep")$("dialog").close();else return;}
  catch(err){if(controller.state.pending||controller.state.stale){message=err;$("dialog").close();render();}else $("dialog-feedback").textContent=errorText(err);}
  submit.disabled=false;
});
$("language").addEventListener("change",()=>{loc.setLocale($("language").value);render();});
$("open").addEventListener("submit",e=>{e.preventDefault();perform(()=>controller.load($("character-id").value.trim()));});
$("login").addEventListener("click",()=>perform(async()=>{const result=await request(fetch,"/auth/login","{}");const url=new URL(result.url);if(url.protocol!=="https:")throw new APIError("service_unavailable");location.assign(url);}));
$("logout").addEventListener("click",()=>perform(async()=>{await request(fetch,"/auth/logout","{}");controller.clear();signedIn=false;message=null;}));
window.addEventListener("beforeunload",e=>{if(controller.state.pending){e.preventDefault();e.returnValue="";}});
async function boot(){
  try{
    loc=createLocalizer(await loadBundles(fetch.bind(window),storage),{storage,languages:navigator.languages,onMissing:({key})=>console.warn("Missing localization:",key)});
    try{await request(fetch,"/auth/me");signedIn=true;}catch(err){if(err.status!==401)message=err;}
    render();
  }catch{ $("feedback").textContent="Language resources unavailable / Языковые ресурсы недоступны"; }
}
boot();
