import test from "node:test";
import assert from "node:assert/strict";
import {acquisitionPayload,removalPayload,equipmentPayload,restFields,restPayload,weaponDicePayload} from "./sheet-inputs.mjs";
const form=values=>new Map(Object.entries(values));
const pool=(id,remaining,capacity)=>({definition:{id},state:{remaining,capacity}});
const fixture=edition=>({profile:{editionId:edition},turn:{mode:"untracked"},conditions:{status:"active"},coinsCp:"500",lifecycle:{sequence:"9007199254740993"},
  acquisitions:[{catalogId:"srd-weapons",id:"dagger",stackable:false},{catalogId:"srd-ammunition",id:"arrow",stackable:true}],
  items:[{id:"armor",quantity:"1",details:{kind:"armor"}},{id:"shield",quantity:"1",details:{kind:"shield"}},{id:"ammo",quantity:"20",details:{kind:"consumable"}}],
  session:{hitDice:[{pool:pool("fighter","1","3"),sides:10},{pool:pool("wizard","0","2"),sides:6}],
  resources:[{pool:pool("wind","0","2"),rules:[{event:"short_rest",mode:"rolled",dice:{count:1,sides:4}}]},
    {pool:pool("choice","0","3"),rules:[{event:"short_rest",mode:"choice",amount:"2"}]},
    {pool:pool("full","2","2"),rules:[{event:"short_rest",mode:"rolled",dice:{count:1,sides:4}}]}]}});
test("inventory sends exact instance/template and confirmed price",()=>{
  const s=fixture("2024");
  assert.deepEqual(acquisitionPayload(s,"1","20","125"),{confirmed:true,catalogId:"srd-ammunition",itemId:"arrow",quantity:"20",totalCp:"125"});
  assert.throws(()=>acquisitionPayload(s,"0","2","0"));
  assert.throws(()=>acquisitionPayload(s,"1","20","501"));
  assert.deepEqual(removalPayload(s,"ammo","2"),{confirmed:true,instanceId:"ammo",quantity:"2"});
  assert.throws(()=>removalPayload(s,"ammo","21"));
  assert.deepEqual(equipmentPayload(s,"armor","shield"),{confirmed:true,armorId:"armor",shieldId:"shield"});
  assert.throws(()=>equipmentPayload(s,"ammo",""));
  s.turn.mode="tracked";
  assert.throws(()=>removalPayload(s,"ammo","1"));
});
test("short rest passes explicit dice and choices without touching full pools",()=>{
  const s=fixture("2024");
  assert.equal(restFields(s,"short_rest").dice.length,1);
  assert.deepEqual(restPayload(s,"short_rest",form({confirmed:"on",seconds:"3600","die-0":"8","recovery-0":"4","recovery-1":"1"})),
    {confirmed:true,event:"short_rest",sequence:"9007199254740994",seconds:"3600",hitDice:[{poolId:"fighter",face:8}],recoveryInputs:[{poolId:"wind",faces:[4]},{poolId:"choice",choice:"1"}]});
  assert.throws(()=>restPayload(s,"short_rest",form({confirmed:"on",seconds:"3600","die-0":"8,9","recovery-0":"4","recovery-1":"1"})));
  assert.throws(()=>restPayload(s,"short_rest",form({confirmed:"on",seconds:"3600","recovery-0":"5","recovery-1":"1"})));
});
test("2014 allocation only, 2024 leaves recovery to server",()=>{
  const f=form({confirmed:"on",seconds:"28800","allocation-0":"1","allocation-1":"1"});
  assert.deepEqual(restPayload(fixture("2014"),"long_rest",f).allocation,[{poolId:"fighter",value:"1"},{poolId:"wizard",value:"1"}]);
  assert.equal(restPayload(fixture("2024"),"long_rest",f).allocation,undefined);
});
test("manual attack faces are evidence, not client-calculated outcomes",()=>{
  const context={confirmed:true,itemId:"sword"}, view={available:true,advantage:true,disadvantage:false,diceSides:8};
  assert.equal(weaponDicePayload(context,view,form({})),context);
  assert.deepEqual(weaponDicePayload(context,view,form({attackFaces:"3,18",damageFaces:"7"})),{...context,attackFaces:[3,18],damageFaces:[7]});
  assert.throws(()=>weaponDicePayload(context,view,form({attackFaces:"18"})));
  assert.throws(()=>weaponDicePayload(context,view,form({damageFaces:"4"})));
  assert.throws(()=>weaponDicePayload(context,view,form({attackFaces:"3 18",damageFaces:"9"})));
});
