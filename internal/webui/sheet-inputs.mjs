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
  // The actual recovery budget and final balances are server decisions.
  return {confirmed:true,event,sequence:nextSequence(s.lifecycle.sequence),seconds:String(seconds),
    ...(hitDice.length?{hitDice}:{}),...(recoveryInputs.length?{recoveryInputs}:{}),...(allocation.length?{allocation}:{})};
}
export function weaponDicePayload(context,view,form) {
  if(!view.available)invalid();
  const attack=parseFaces(get(form,"attackFaces"));
  const damage=parseFaces(get(form,"damageFaces"),view.diceSides);
  const rerolls=parseFaces(get(form,"rerolls"),view.diceSides);
  if(!attack){
    if(damage||rerolls)invalid();
    return context;
  }
  const count=Boolean(view.advantage)!==Boolean(view.disadvantage)?2:1;
  if(attack.length!==count||rerolls&&!damage)invalid();
  // Do not infer hit/miss or critical resolution. The server verifies all
  // manual damage evidence against the exact attack outcome and dice rule.
  return {...context,attackFaces:attack,...(damage?{damageFaces:damage}:{}),...(rerolls?{rerolls}:{})};
}
