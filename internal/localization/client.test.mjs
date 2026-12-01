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
