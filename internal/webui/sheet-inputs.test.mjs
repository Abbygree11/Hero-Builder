import test from "node:test";
import assert from "node:assert/strict";
import {acquisitionPayload,removalPayload,equipmentPayload,sorcerousRestorationAmount,restFields,restPayload,weaponDicePayload,restChoicePayload,advancementLevel,advancementPayload,cunningStrikeOptions,cunningStrikePayload} from "./sheet-inputs.mjs";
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

test("rest choices remain opt-in and edition-bound",()=>{
  const s=fixture("2024");
  s.development={wizard:{preparedLimit:1,book:[{id:"shield"},{id:"burning-hands"}]},mastered:["dagger"],masteryOptions:["longsword"]};
  assert.deepEqual(restChoicePayload(s,"long_rest",form({})),{});
  assert.deepEqual(restChoicePayload(s,"long_rest",form({"change-prepared":"on","prepared-1":"on","change-mastery":"on",masteryFrom:"dagger",masteryTo:"longsword"})),{preparation:{prepared:["burning-hands"],studyMinutes:0},mastery:{from:"dagger",to:"longsword"}});
  assert.throws(()=>restChoicePayload(s,"short_rest",form({"change-prepared":"on"})));
  assert.throws(()=>restChoicePayload(s,"long_rest",form({"change-prepared":"on","prepared-0":"on","prepared-1":"on"})));
  s.profile.editionId="2014";
  assert.deepEqual(restChoicePayload(s,"long_rest",form({"change-prepared":"on","prepared-0":"on",studyMinutes:"10"})),{preparation:{prepared:["shield"],studyMinutes:10}});
});
test("advancement keeps explicit resize and new pool choices separate",()=>{
  const s=fixture("2024"), o={classId:"fighter",classLevel:4,hitDie:10,requiresAsi:true,improvements:[[{stat:"str",amount:2}]],feats:["tough"],weaponMasteryRequired:1,weaponMasteryOptions:["dagger"],styleRequired:false};
  s.development={nextClasses:[o]};
  const step=advancementLevel(s,o,form({hpMode:"fixed",improvement:"0","mastery-0":"on"}));
  assert.deepEqual(step,{confirmed:true,level:{classId:"fighter",hpMode:"fixed",hpRaw:0,asi:[{stat:"str",amount:2}],weaponMastery:["dagger"]}});
  const plan={hpBefore:"30",hpAfter:"38",pools:[{id:"hit-dice:fighter",before:"3",after:"4"},{id:"new",after:"2"}]};
  const f=form({confirmed:"on",hpResize:"preserve_missing","resize-0":"preserve_spent","new-1":"1"});
  assert.deepEqual(advancementPayload(step,plan,f),{...step,hpResize:"preserve_missing",resourceResize:[{poolId:"hit-dice:fighter",mode:"preserve_spent"}],newRemaining:[{poolId:"new",value:"1"}]});
  assert.throws(()=>advancementPayload(step,plan,form({confirmed:"on",hpResize:"preserve_missing","resize-0":"preserve_spent","new-1":"3"})));
});
test("new wizard preparation can only select learned or newly acquired spells",()=>{
  const step={confirmed:true,level:{classId:"wizard",hpMode:"fixed",hpRaw:0}}, plan={hpBefore:"10",hpAfter:"10",pools:[],wizard:{catalogVersion:"v2",newCatalog:true,cantripCount:1,bookCount:1,preparedCount:1,cantripOptions:[{id:"fire-bolt"}],bookOptions:[{id:"shield"},{id:"mage-armor"}],knownBook:[]}};
  const f=form({confirmed:"on","learn-cantrip-0":"on","learn-book-0":"on","learn-prepared-0":"on"});
  assert.deepEqual(advancementPayload(step,plan,f),{...step,wizard:{catalogVersion:"v2",cantrips:["fire-bolt"],book:["shield"]},preparedAdditions:["shield"]});
  f.delete("learn-prepared-0");f.set("learn-prepared-1","on");
  assert.throws(()=>advancementPayload(step,plan,f));
});

test("unlimited resource transition sends no balance policy",()=>{
  const step={confirmed:true,level:{classId:"barbarian",hpMode:"fixed",hpRaw:0}};
  const plan={hpBefore:"100",hpAfter:"100",pools:[{id:"class:barbarian:rage",before:"6",after:"0",removed:true}]};
  assert.deepEqual(advancementPayload(step,plan,form({confirmed:"on"})),step);
});

test("expertise may use only acquired or newly selected skills",()=>{
  const s=fixture("2024"),o={classId:"rogue",classLevel:1,hitDie:8,weaponMasteryRequired:0,skillGrantCount:1,skillGrantOptions:["stealth","acrobatics"],expertiseCount:2,expertiseTrained:["perception"],expertiseOptions:["perception","stealth","acrobatics"]};
  s.development={nextClasses:[o]};
  const f=form({hpMode:"fixed","skill-grant-0":"on","expertise-0":"on","expertise-1":"on"});
  assert.deepEqual(advancementLevel(s,o,f),{confirmed:true,level:{classId:"rogue",hpMode:"fixed",hpRaw:0,skillGrants:["stealth"],expertise:["perception","stealth"]}});
  f.delete("expertise-1");f.set("expertise-2","on");
  assert.throws(()=>advancementLevel(s,o,f));
  f.delete("expertise-2");
  assert.throws(()=>advancementLevel(s,o,f));
});

test("cunning strike choices obey edition, count, dice and confirmations",()=>{
  const modern={editionId:"2024"};
  assert.deepEqual(cunningStrikeOptions({editionId:"2014"},20),[]);
  assert.equal(cunningStrikeOptions(modern,5).length,3);
  assert.equal(cunningStrikeOptions(modern,14).length,6);
  assert.deepEqual(cunningStrikePayload(modern,5,form({sneakAttack:"on","cunning-trip":"on",cunningTripEligible:"on"})),{cunningStrikes:["trip"],cunningTripEligible:true});
  assert.throws(()=>cunningStrikePayload(modern,5,form({sneakAttack:"on","cunning-poison":"on"})));
  assert.throws(()=>cunningStrikePayload(modern,5,form({sneakAttack:"on","cunning-withdraw":"on","cunning-trip":"on",cunningTripEligible:"on"})));
  assert.throws(()=>cunningStrikePayload(modern,14,form({sneakAttack:"on","cunning-daze":"on","cunning-knock-out":"on"})));
  assert.deepEqual(cunningStrikePayload(modern,14,form({sneakAttack:"on","cunning-withdraw":"on","cunning-knock-out":"on"})),{cunningStrikes:["withdraw","knock-out"]});
});

test("sorcerous restoration is optional, capped and short-rest only",()=>{
  const s=fixture("2024");
  s.classes=[{id:"sorcerer",level:5}];
  s.session.resources.push({pool:pool("class:sorcerer:sorcerous-restoration","1","1"),rules:[]},{pool:pool("class:sorcerer:sorcery-points","1","5"),rules:[]});
  const f=form({confirmed:"on",seconds:"3600","recovery-0":"4","recovery-1":"0"});
  assert.equal(sorcerousRestorationAmount(s,"short_rest"),2);
  assert.equal(restPayload(s,"short_rest",f).sorcerousRestoration,undefined);
  f.set("sorcerous-restoration","on");
  assert.equal(restPayload(s,"short_rest",f).sorcerousRestoration,true);
  s.session.resources.at(-1).pool.state.remaining="4";
  assert.equal(sorcerousRestorationAmount(s,"short_rest"),1);
  s.session.resources.at(-2).pool.state.remaining="0";
  assert.throws(()=>restPayload(s,"short_rest",f));
  assert.equal(sorcerousRestorationAmount(s,"long_rest"),0);
  s.profile.editionId="2014";
  assert.equal(sorcerousRestorationAmount(s,"short_rest"),0);
});

test("metamagic advancement requires new distinct options and a complete replacement",()=>{
  const s=fixture("2024"), o={classId:"sorcerer",classLevel:10,hitDie:6,weaponMasteryRequired:0,metamagicRequired:2,metamagicOptions:["careful","distant","empowered"],metamagicKnown:["quickened","extended"]};
  s.development={nextClasses:[o]};
  const f=form({hpMode:"fixed","metamagic-0":"on","metamagic-1":"on",replaceMetamagic:"extended",newMetamagic:"empowered"});
  assert.deepEqual(advancementLevel(s,o,f).level,{classId:"sorcerer",hpMode:"fixed",hpRaw:0,metamagic:["careful","distant"],replaceMetamagic:"extended",newMetamagic:"empowered"});
  f.set("newMetamagic","careful");assert.throws(()=>advancementLevel(s,o,f));
  f.delete("metamagic-1");assert.throws(()=>advancementLevel(s,o,f));
});

test("feat ability choice is explicit and bounded",()=>{
  const s=fixture("2024"),o={classId:"fighter",requiresAsi:true,feats:["grappler"],featIncreases:{grappler:["str","dex"]},weaponMasteryRequired:0};
  s.development={nextClasses:[o]};
  assert.deepEqual(advancementLevel(s,o,form({hpMode:"fixed",improvement:"feat:grappler:dex"})).level,{classId:"fighter",hpMode:"fixed",hpRaw:0,featId:"grappler",asi:[{stat:"dex",amount:1}]});
  assert.throws(()=>advancementLevel(s,o,form({hpMode:"fixed",improvement:"feat:grappler"})));
  assert.throws(()=>advancementLevel(s,o,form({hpMode:"fixed",improvement:"feat:grappler:con"})));
});

test("Skilled requires three distinct feat proficiencies",()=>{
  const s=fixture("2024"),o={classId:"fighter",requiresAsi:true,feats:["skilled"],featTrainingOptions:["skill:arcana","skill:history","tool:smiths-tools","tool:herbalism-kit"],weaponMasteryRequired:0};
  s.development={nextClasses:[o]};
  const f=form({hpMode:"fixed",improvement:"feat:skilled","feat-training-0":"on","feat-training-2":"on","feat-training-3":"on"});
  assert.deepEqual(advancementLevel(s,o,f).level.featTraining,["skill:arcana","tool:smiths-tools","tool:herbalism-kit"]);
  f.delete("feat-training-3");assert.throws(()=>advancementLevel(s,o,f));
});

 test("Magic Initiate level-up requires ability and spells from its chosen list",()=>{
  const s=fixture("2024"),id="magic-initiate-druid",o={classId:"fighter",requiresAsi:true,feats:[id],weaponMasteryRequired:0};
  s.development={nextClasses:[o],featMagicOptions:{[id]:[{id:"guidance",level:0},{id:"produce-flame",level:0},{id:"cure-wounds",level:1}]}};
  const p="feat-magic-"+id+"-",f=form({hpMode:"fixed",improvement:"feat:"+id,[p+"ability"]:"wis",[p+"cantrip-0"]:"on",[p+"cantrip-1"]:"on",[p+"spell"]:"cure-wounds"});
  assert.deepEqual(advancementLevel(s,o,f).level.featMagic,{ability:"wis",cantrips:["guidance","produce-flame"],spell:"cure-wounds"});
  f.set(p+"spell","shield");assert.throws(()=>advancementLevel(s,o,f));
});

test("Magic Initiate exchange preserves source and spell level",()=>{
  const s=fixture("2024"),o={classId:"fighter",weaponMasteryRequired:0};
  s.development={nextClasses:[o],magicExchanges:[{poolId:"feat:magic-initiate-druid",known:[{id:"guidance",level:0}],options:[{id:"produce-flame",level:0},{id:"cure-wounds",level:1}]}]};
  const f=form({hpMode:"fixed","magic-from-0":"guidance","magic-to-0":"produce-flame"});
  assert.deepEqual(advancementLevel(s,o,f).level.magicExchanges,[{poolId:"feat:magic-initiate-druid",from:"guidance",to:"produce-flame"}]);
  f.set("magic-to-0","cure-wounds");assert.throws(()=>advancementLevel(s,o,f));
});

test("multiclass tool choices require the declared count",()=>{
  const s=fixture("2024"),o={classId:"bard",classLevel:1,hitDie:8,weaponMasteryRequired:0,toolGrantCount:1,toolGrantOptions:["lute","flute"]};
  s.development={nextClasses:[o]};
  const f=form({hpMode:"fixed","tool-grant-0":"on"});
  assert.deepEqual(advancementLevel(s,o,f),{confirmed:true,level:{classId:"bard",hpMode:"fixed",hpRaw:0,toolGrants:["lute"]}});
  f.set("tool-grant-1","on");assert.throws(()=>advancementLevel(s,o,f));
  f.clear();f.set("hpMode","fixed");assert.throws(()=>advancementLevel(s,o,f));
});

test("legacy tool expertise occupies one advancement choice",()=>{
  const s=fixture("2014"),o={classId:"rogue",classLevel:6,hitDie:8,weaponMasteryRequired:0,expertiseCount:2,expertiseTrained:["stealth","acrobatics"],expertiseOptions:["stealth","acrobatics"],toolExpertiseOptions:["thieves-tools"]};
  s.development={nextClasses:[o]};
  const f=form({hpMode:"fixed","expertise-0":"on","expertise-2":"on"});
  assert.deepEqual(advancementLevel(s,o,f),{confirmed:true,level:{classId:"rogue",hpMode:"fixed",hpRaw:0,expertise:["stealth"],toolExpertise:["thieves-tools"]}});
  f.set("expertise-1","on");assert.throws(()=>advancementLevel(s,o,f));
});

test("rest mastery choices preserve class ownership and class quotas",()=>{
  const s=fixture("2024");
  s.development={masteryClasses:[
    {classId:"fighter",mastered:["dagger","longbow"],options:["mace","rapier"],maxReplacements:1},
    {classId:"rogue",mastered:["dagger","shortbow"],options:["mace","shortsword"],maxReplacements:2}
  ]};
  const f=form({"mastery-from-0-0":"longbow","mastery-to-0-0":"mace","mastery-from-1-0":"dagger","mastery-to-1-0":"shortsword","mastery-from-1-1":"shortbow","mastery-to-1-1":"mace"});
  assert.deepEqual(restChoicePayload(s,"long_rest",f),{masteryChanges:[
    {classId:"fighter",from:"longbow",to:"mace"},
    {classId:"rogue",from:"dagger",to:"shortsword"},
    {classId:"rogue",from:"shortbow",to:"mace"}
  ]});
  assert.throws(()=>restChoicePayload(s,"short_rest",f));
  f.set("mastery-to-1-1","shortsword");
  assert.throws(()=>restChoicePayload(s,"long_rest",f));
  f.set("mastery-to-1-1","mace");f.set("mastery-from-1-1","dagger");
  assert.throws(()=>restChoicePayload(s,"long_rest",f));
  assert.deepEqual(restChoicePayload(s,"long_rest",form({})),{});
});
