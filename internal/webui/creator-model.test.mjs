import test from "node:test";
import assert from "node:assert/strict";
import {blankCreator,creatorPayload,createCreatorSession,scoresValid,creatorStages,abilityTotal,fixedSkills,filterBySource,catalogSources,catalogSourceGroups,filterByCatalogSelection,originChoiceOptions,pruneOriginLanguages,originValid,originSkilledCount,originSkilledOptions,humanMagicList} from "./creator-model.mjs";
const profile={systemId:"dnd5e",editionId:"2014",rulesetVersion:"v1"};
const catalog={version:1,coverage:"starter_partial",profile,originVersion:"v1",wizardSpellVersion:"v2",origins:[
  {id:"dwarf",kind:"species",requiresVariant:true,choices:[{id:"artisan-tool",count:1,options:[{id:"mason"}]}]},
  {id:"hill-dwarf",kind:"variant",parent:"dwarf"},{id:"acolyte",kind:"background",choices:[{id:"languages",count:2,options:[{id:"elvish"},{id:"gnomish"}]}]}],
  classes:[{id:"fighter",skills:["athletics","perception"],skillCount:2}],skills:[],spells:[]};
function fill(d){Object.assign(d,{name:"Hero",species:"dwarf",variant:"hill-dwarf",background:"acolyte",originChoices:{dwarf:{"artisan-tool":["mason"]},acolyte:{languages:["elvish","gnomish"]}},classID:"fighter",method:"manual",scores:{str:"14",dex:"12",con:"14",int:"14",wis:"10",cha:"10"},skills:["athletics","perception"],style:"defense",equipment:"gold",goldFaces:"1 2 3 4 4"});}
test("blank input and exact selected origin payload",()=>{
  const d=blankCreator();assert.equal(d.name,"");assert.ok(Object.values(d.scores).every(x=>x===""));
  assert.throws(()=>creatorPayload(catalog,d,"hero"));
  fill(d);d.edition="2014";
  const p=creatorPayload(catalog,d,"hero");
  assert.deepEqual(p.draft.origin.selection.choices,d.originChoices);
  assert.deepEqual(p.draft.choices.equipment.goldRolls,[1,2,3,4,4]);
  assert.equal(p.draft.progression.allowMulticlass,true);
  assert.equal(p.draft.progression.steps[0].hpMode,"first");
  d.method="array";assert.equal(scoresValid(d),false);
});
test("confirmation needs unchanged ready preview, ambiguous replay preserves bytes",async()=>{
  let posts=[],count=0;
  const sheet={version:1,id:"hero",profile,coverage:"starter_partial",session:{hp:{}},revision:"1"};
  const response=v=>({ok:true,status:200,json:async()=>v});
  const s=createCreatorSession({characterID:()=>"hero",operationID:()=>"op",fetcher:async(path,o)=>{
    if(path.includes("/catalog/"))return response(catalog);
    if(path.endsWith("/preview"))return response({version:1,ready:true,gaps:[],maximumHp:"12",candidate:sheet});
    posts.push(o.body);if(++count===1)throw Error("lost response");return response(sheet);
  }});
  await s.chooseRules("2014");s.change(fill);
  await assert.rejects(async()=>s.confirm());
  await s.preview();s.change(d=>d.name="Changed");await assert.rejects(async()=>s.confirm());
  await s.preview();await assert.rejects(s.confirm(),/network/);
  assert.ok(s.state.pending);assert.throws(()=>s.change(d=>d.name="Other"),/pending/);
  await s.retry();assert.equal(posts[0],posts[1]);assert.equal(s.state.created.id,"hero");
});

test("conditional origin steps, real ability grants and class quota",()=>{
  const d=blankCreator();fill(d);d.edition="2014";
  const c=structuredClone(catalog);c.origins[0].fixedAsi=[{stat:"con",amount:2}];
  assert.ok(creatorStages(c,d).includes("builder.variant"));
  assert.equal(abilityTotal(c,d,"con"),16);
  d.skills.push("third");assert.throws(()=>creatorPayload(c,d,"hero"));
  d.species="";assert.ok(!creatorStages(c,d).includes("builder.variant"));
});

test("catalog source filter is independent of draft selections",()=>{
  const items=[{id:"a",sourceId:"core"},{id:"b",sourceId:"extra"},{id:"c",sourceId:"core"}];
  const c={sources:[{id:"core",world:"core"},{id:"extra",world:"eberron"},{id:"other",world:"eberron"}]};
  assert.deepEqual(filterBySource(items,"core").map(x=>x.id),["a","c"]);
  assert.deepEqual(filterBySource(items,"extra").map(x=>x.id),["b"]);
  assert.deepEqual(filterBySource(items,"","eberron",c).map(x=>x.id),["b"]);
  assert.deepEqual(filterBySource(items,"core","eberron",c),[]);
  assert.deepEqual(filterBySource(items).map(x=>x.id),["a","b","c"]);
  assert.deepEqual(catalogSources(c,items).map(x=>x.id),["core","extra"]);
  assert.deepEqual(items.map(x=>x.id),["a","b","c"]);
});

test("one source selector groups different books without conflating worlds or data provider",()=>{
  const items=[{id:"dwarf",sourceId:"core-book"},{id:"a",sourceId:"ps-a"},{id:"b",sourceId:"ps-b"},{id:"c",sourceId:"midgard"}];
  const c={sources:[
    {id:"core-book",group:"core",groupName:"Core D&D",world:"core",name:"Core book"},
    {id:"ps-a",group:"plane-shift",groupName:"Plane Shift",world:"amonkhet",name:"A"},
    {id:"ps-b",group:"plane-shift",groupName:"Plane Shift",world:"innistrad",name:"B"},
    {id:"midgard",group:"midgard",groupName:"Midgard",world:"midgard",name:"Handbook"},
    {id:"unused",group:"homebrew",groupName:"Homebrew",name:"Uninstalled in this category"}
  ]};
  assert.deepEqual(catalogSourceGroups(c,items).map(g=>[g.id,g.sources.map(s=>s.id)]),[["core",["core-book"]],["plane-shift",["ps-a","ps-b"]],["midgard",["midgard"]]]);
  assert.deepEqual(filterByCatalogSelection(c,items,"group:plane-shift").map(x=>x.id),["a","b"]);
  assert.deepEqual(filterByCatalogSelection(c,items,"source:ps-b").map(x=>x.id),["b"]);
  assert.deepEqual(filterByCatalogSelection(c,items,"group:homebrew"),[]);
  assert.deepEqual(filterByCatalogSelection(c,items).map(x=>x.id),items.map(x=>x.id));
});

test("race and background language choices do not duplicate fixed or selected grants",()=>{
  const c=structuredClone(catalog),d=blankCreator();fill(d);d.edition="2014";
  const langs=["elvish","dwarvish","gnomish","orc"].map(id=>({id,kind:"language",target:id}));
  const human={id:"human",kind:"species",grants:[{kind:"language",target:"common"}],choices:[{id:"languages",count:1,options:langs}]};
  const bg=c.origins.find(o=>o.id==="acolyte");bg.choices[0].options=langs;
  c.origins.push(human);d.species="human";d.variant="";d.originChoices={human:{languages:["elvish"]},acolyte:{languages:["elvish","gnomish"]}};
  assert.equal(originValid(c,d),false);
  pruneOriginLanguages(c,d);
  assert.deepEqual(d.originChoices.acolyte.languages,["gnomish"]);
  assert.deepEqual(originChoiceOptions(c,d,bg,bg.choices[0]).map(x=>x.id),["dwarvish","gnomish","orc"]);
  d.originChoices.acolyte.languages.push("orc");assert.equal(originValid(c,d),true);
  assert.ok(!creatorStages(c,d).includes("builder.variant"));
});

test("selected species ASI contributes and conflicting origin skills are pruned",()=>{
  const c=structuredClone(catalog),d=blankCreator();fill(d);d.edition="2014";
  const bg=c.origins.find(o=>o.id==="acolyte");bg.grants=[{kind:"skill",target:"insight"}];
  const half={id:"half-elf",kind:"species",fixedAsi:[{stat:"cha",amount:2}],choices:[{id:"ability-increases",count:2,options:["str","dex","con"].map(id=>({id,kind:"ability-increase",target:id,value:1}))},{id:"skills",count:2,options:["insight","arcana","history"].map(id=>({id,kind:"skill",target:id}))}]};
  c.origins.push(half);d.species="half-elf";d.variant="";d.originChoices={"half-elf":{"ability-increases":["str","dex"],skills:["insight","arcana"]},acolyte:{languages:["elvish","gnomish"]}};
  assert.equal(abilityTotal(c,d,"str"),15);assert.equal(abilityTotal(c,d,"cha"),12);
  assert.equal(originValid(c,d),false);pruneOriginLanguages(c,d);
  assert.deepEqual(d.originChoices["half-elf"].skills,["arcana"]);d.originChoices["half-elf"].skills.push("history");assert.equal(originValid(c,d),true);
});

test("2014 first-level subclass stage and per-class wealth",()=>{
  const c=structuredClone(catalog),d=blankCreator();fill(d);d.edition="2014";
  c.classes.push({id:"cleric",skills:["insight","religion"],skillCount:2,firstSubclasses:["life-domain"],goldDice:5,goldPackage:"gold",manual:true});
  d.classID="cleric";d.skills=[];d.style="";
  assert.ok(creatorStages(c,d).includes("builder.subclass"));
  assert.throws(()=>creatorPayload(c,d,"hero"));
  d.subclassID="life-domain";assert.equal(creatorPayload(c,d,"hero").draft.progression.steps[0].subclassId,"life-domain");
  d.subclassID="thief";assert.throws(()=>creatorPayload(c,d,"hero"));
});

test("creation Skilled choices are stored and exclude existing proficiencies",()=>{
  const d=blankCreator();fill(d);d.edition="2024";
  const c=structuredClone(catalog);c.profile.editionId="2024";
  c.origins[0].grants=[{kind:"feat",target:"skilled"},{kind:"tool",target:"smith-tools"}];
  c.skilledTraining=["skill:arcana","skill:history","skill:athletics","tool:smiths-tools","tool:herbalism-kit"];
  assert.equal(originSkilledCount(c,d),3);
  assert.deepEqual(originSkilledOptions(c,d),["skill:arcana","skill:history","tool:herbalism-kit"]);
  d.originSkilled=["skill:arcana","skill:history","tool:herbalism-kit"];
  assert.ok(fixedSkills(c,d).includes("arcana"));
  assert.deepEqual(creatorPayload(c,d,"hero").draft.choices.originSkilled,d.originSkilled);
  d.originSkilled=["skill:athletics"];assert.throws(()=>creatorPayload(c,d,"hero"));
});

test("human Magic Initiate is a separate origin choice",()=>{
  const d=blankCreator();fill(d);d.edition="2024";
  const c=structuredClone(catalog);c.profile.editionId="2024";
  c.origins[0].choices.push({id:"origin-feat",count:1,options:[{id:"human-magic-initiate-druid",kind:"feat",target:"human-magic-initiate-druid"}]});
  d.originChoices.dwarf["origin-feat"]=["human-magic-initiate-druid"];
  d.humanInitiateAbility="wis";d.humanInitiateCantrips=["guidance","produce-flame"];d.humanInitiateSpell="cure-wounds";
  assert.equal(humanMagicList(c,d),"druid");
  assert.deepEqual(creatorPayload(c,d,"hero").draft.choices.humanMagicInitiate,{ability:"wis",cantrips:["guidance","produce-flame"],spell:"cure-wounds"});
  c.origins[2].grants=[{kind:"feat",target:"magic-initiate-druid"}];
  assert.throws(()=>creatorPayload(c,d,"hero"));
});

test("creation Skilled excludes fixed tools from the class catalog",()=>{
  const d=blankCreator();fill(d);d.edition="2024";
  const c=structuredClone(catalog);c.profile.editionId="2024";
  c.origins[0].grants=[{kind:"feat",target:"skilled"}];
  c.classes[0].fixedTools=["herbalism-kit"];
  c.skilledTraining=["tool:herbalism-kit","tool:thieves-tools"];
  assert.deepEqual(originSkilledOptions(c,d),["tool:thieves-tools"]);
});

test("class tool choices persist separately from equipment",()=>{
  const d=blankCreator();fill(d);d.edition="2014";
  const c=structuredClone(catalog);c.classes[0].toolGrantCount=3;c.classes[0].toolGrantOptions=["lute","flute","drum","horn"];
  d.toolGrants=["lute","flute","drum"];
  assert.deepEqual(creatorPayload(c,d,"hero").draft.progression.steps[0].toolGrants,d.toolGrants);
  d.toolGrants=["lute","lute"];assert.throws(()=>creatorPayload(c,d,"hero"));
  d.toolGrants=["thieves-tools"];assert.throws(()=>creatorPayload(c,d,"hero"));
});

test("legacy tool expertise shares the skill expertise limit",()=>{
  const d=blankCreator();fill(d);d.edition="2014";
  const c=structuredClone(catalog);c.classes[0].expertiseCount=2;c.classes[0].toolExpertiseOptions=["thieves-tools"];
  d.expertise=["athletics"];d.toolExpertise=["thieves-tools"];
  const step=creatorPayload(c,d,"hero").draft.progression.steps[0];
  assert.deepEqual(step.expertise,["athletics"]);assert.deepEqual(step.toolExpertise,["thieves-tools"]);
  d.expertise.push("perception");assert.throws(()=>creatorPayload(c,d,"hero"));
});

test("optional spell package requires explicit selection and remains separate",()=>{
  const d=blankCreator();fill(d);d.edition="2014";
  const c=structuredClone(catalog);c.spellPackages=[{id:"stds-spells/v1",spells:[]}];
  assert.equal(creatorPayload(c,d,"hero").draft.choices.spellPackages,undefined);
  d.spellPackages=["stds-spells/v1"];
  assert.deepEqual(creatorPayload(c,d,"hero").draft.choices.spellPackages,["stds-spells/v1"]);
  d.spellPackages.push("stds-spells/v1");assert.throws(()=>creatorPayload(c,d,"hero"));
  d.spellPackages=["unknown/v1"];assert.throws(()=>creatorPayload(c,d,"hero"));
});
