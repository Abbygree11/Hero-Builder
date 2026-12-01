import test from "node:test";
import assert from "node:assert/strict";
import {PRESETS,paletteFor,ratio,defaultCustom,readTheme,saveTheme,THEME_KEY} from "./theme.mjs";
test("preset contrast checks on both background and surface",()=>{
  for(const id of Object.keys(PRESETS)){
    const p=paletteFor(id);
    assert.ok(p.valid,id+" "+p.text+" "+p.graphic);
  }
  assert.equal(ratio("#ffffff","#000000"),21);
});
test("custom palette rejects insufficient contrast and invalid colors",()=>{
  assert.ok(paletteFor("custom",defaultCustom()).valid);
  assert.equal(paletteFor("custom",{bg:"#ffffff",surface:"#ffffff",text:"#eeeeee",accent:"#dddddd"}).valid,false);
  assert.throws(()=>paletteFor("custom",{...defaultCustom(),accent:"url(invalid)"}));
  assert.throws(()=>paletteFor("__proto__"));
});
test("preferences persist validated palettes only and recover from bad storage",()=>{
  const data=new Map(),storage={getItem:k=>data.get(k),setItem:(k,v)=>data.set(k,v)};
  assert.equal(readTheme(storage).id,"light");
  assert.ok(saveTheme(storage,"dark"));
  assert.equal(readTheme(storage).id,"dark");
  assert.equal(saveTheme(storage,"custom",{bg:"#ffffff",surface:"#ffffff",text:"#ffffff",accent:"#ffffff"}),false);
  assert.equal(readTheme(storage).id,"dark");
  assert.ok(saveTheme(storage,"custom",defaultCustom()));
  assert.deepEqual(readTheme(storage),{id:"custom",custom:defaultCustom()});
  data.set(THEME_KEY,"broken");
  assert.equal(readTheme(storage).id,"light");
  assert.equal(readTheme({getItem(){throw Error("unavailable")}}).id,"light");
});
