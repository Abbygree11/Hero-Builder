import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { chooseLocale, createLocalizer, loadBundles, contentKey, PREFERENCE_KEY } from "./client.mjs";
const pair = {};
for (const locale of ["en", "ru"]) {
  const read = async kind => JSON.parse(await readFile(new URL(`./resources/${kind}.${locale}.json`, import.meta.url), "utf8")).entries;
  pair[locale] = {version: 1, locale, ui: await read("ui"), content: await read("content")};
}
const memory = () => {
  const values = new Map();
  return { getItem: key => values.get(key) ?? null, setItem: (key, value) => values.set(key, value) };
};
const profile = {systemId:"dnd5e", editionId:"2014", rulesetVersion:"v1"};
test("explicit preference wins and persists, even after switching offline", () => {
  const storage = memory();
  const loc = createLocalizer(pair, {storage, languages:["ru-RU"]});
  assert.equal(loc.locale, "ru");
  let notified = "";
  const off = loc.subscribe(value => { notified = value; });
  loc.setLocale("en");
  assert.equal(notified, "en");
  off();
  assert.equal(storage.getItem(PREFERENCE_KEY), "en");
  assert.equal(chooseLocale(storage, ["ru-RU"]), "en");
  assert.equal(createLocalizer(pair, {storage}).locale, "en");
  assert.equal(loc.t("sheet.level", {level: 4}), "Level 4");
  assert.throws(() => loc.t("sheet.level"), /localization_parameter/);
  assert.throws(() => loc.setLocale("fr"), /localization_locale/);
});
test("exact fallback, diagnostics and original user text", () => {
  const local = structuredClone(pair);
  const key = contentKey(profile,"srd-weapons","v1","weapon","longsword");
  delete local.ru.content[key];
  const missing = [];
  const loc = createLocalizer(local,{languages:["ru"],onMissing: value => missing.push(value)});
  assert.equal(loc.content(profile,"srd-weapons","v1","weapon","longsword"),"Longsword");
  assert.equal(missing.length,1);
  assert.equal(loc.content(profile,"srd-weapons","v99","weapon","longsword","name","My sword"),"My sword");
  assert.equal(loc.t("sheet.level",{level:5}),"Уровень 5");
  assert.equal(loc.number("9007199254740993").replace(/\D/g,""),"9007199254740993");
  assert.equal(loc.plural(2,{one:"one",few:"few",many:"many",other:"other"}),"few");
});
test("offline reload uses last complete pair, no partial overwrite", async () => {
  const storage = memory();
  const loaded = await loadBundles(async url => ({ok:true,json:async()=>pair[url.endsWith("/ru")?"ru":"en"]}),storage);
  const offline = await loadBundles(async()=>{throw new Error("offline");},storage);
  assert.deepEqual(loaded,offline);
  const partial = await loadBundles(async url=>url.endsWith("/en")?{ok:true,json:async()=>pair.en}:{ok:false},storage);
  assert.deepEqual(partial,loaded);
  await assert.rejects(loadBundles(async()=>{throw new Error("offline");},memory()),/localization_unavailable/);
});
test("storage failure is not a game-state error", () => {
  const storage = {getItem(){throw Error("blocked");},setItem(){throw Error("blocked");}};
  const loc = createLocalizer(pair,{storage,languages:["de","ru"]});
  loc.setLocale("en");
  assert.equal(loc.locale,"en");
});

test("bilingual catalog search keeps edition and version boundaries", () => {
  const loc = createLocalizer(pair, {languages:["ru"]});
  const search = (p, version, query) => loc.search(p,"srd-spells",version,"spell",query);
  assert.deepEqual(search(profile,"v1","Fire Bolt"), [{id:"fire-bolt",label:"Огненный снаряд"}]);
  assert.deepEqual(search(profile,"v1","Огненный снаряд"), [{id:"fire-bolt",label:"Огненный снаряд"}]);
  assert.deepEqual(search(profile,"v1","Волшебная стрела"), []);
  assert.deepEqual(search(profile,"v2","Волшебная стрела"), [{id:"magic-missile",label:"Волшебная стрела"}]);
  assert.deepEqual(search(profile,"v3","Bless"), []);
  const p2024 = {...profile,editionId:"2024"};
  assert.deepEqual(search(p2024,"v3","Bless"), [{id:"bless",label:"Благословение"}]);
  assert.deepEqual(search(p2024,"v2","Bless"), []);
  loc.setLocale("en");
  assert.deepEqual(search(profile,"v1","ОГНЕННЫЙ СНАРЯД"), [{id:"fire-bolt",label:"Fire Bolt"}]);
  assert.equal(loc.search(profile,"srd-weapons","v1","weapon","легкий молот")[0].id,"light-hammer");
});

test("optional spell rule translations are exact and do not masquerade as fallback",()=>{
  const loc=createLocalizer(pair,{languages:["ru"]});
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-arctic-breath","description"),true);
  assert.match(loc.content(profile,"stds-spells","v1","spell","stds-arctic-breath","description"),/2d8/);
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-adaptation","description"),true);
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-fireblast","description"),true);
  assert.match(loc.content(profile,"stds-spells","v1","spell","stds-fireblast","description"),/7d6/);
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-animal-transformation","description"),true);
  assert.match(loc.content(profile,"stds-spells","v1","spell","stds-hailstorm","description"),/5d4/);
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-arcane-wall","description"),true);
  assert.match(loc.content(profile,"stds-spells","v1","spell","stds-holy-fire","description"),/8d8/);
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-alter-weather","description"),true);
  assert.match(loc.content(profile,"stds-spells","v1","spell","stds-form-of-fire","description"),/6d6/);
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-arcanists-sword","description"),true);
  assert.match(loc.content(profile,"stds-spells","v1","spell","stds-synaptic-shockwave","description"),/10d8/);
  assert.equal(loc.hasContent(profile,"stds-spells","v1","spell","stds-unknown","description"),false);
  assert.equal(loc.hasContent({...profile,editionId:"2024"},"stds-spells","v1","spell","stds-arctic-breath","description"),false);
  loc.setLocale("en");
  assert.match(loc.content(profile,"stds-spells","v1","spell","stds-arctic-breath","description"),/arctic wind/);
});
