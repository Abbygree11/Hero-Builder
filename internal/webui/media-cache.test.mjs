import test from "node:test";
import assert from "node:assert/strict";
import {createCachedImages} from "./media-cache.mjs";
const bytes=new Blob(["png"],{type:"image/png"}), asset={id:"a".repeat(64),bytes:3,mime:"image/png",width:1,height:1};
const manifest=(owner,assets=[asset])=>({ownerId:owner,assets});
const cache=()=>{
  const rows=new Map(),key=(...a)=>JSON.stringify(a);
  return {rows,get:async(...a)=>rows.get(key(...a)),put:async(o,i,a,b)=>rows.set(key(o,i,a),b),
    drop:async(...a)=>rows.delete(key(...a)),prune:async(o,i,ids)=>{for(const k of rows.keys()){const [owner,id,a]=JSON.parse(k);if(owner===o&&id===i&&!ids.includes(a))rows.delete(k);}},purge:async()=>rows.clear()};
};
const response=(owner,status=200)=>({ok:status===200,status,headers:new Map([["X-HB-Media-Owner",owner],["Content-Type","image/png"],["Content-Length","3"]]),blob:async()=>bytes});
const validate=async(b,a)=>b.size===a.bytes&&b.type===a.mime;
test("authorized manifest, deduplicated GET, reload hit and replacement",async()=>{
  const db=cache();let calls=0,revoked=[];
  const opts={cache:db,validate,fetcher:async()=>{calls++;return response("owner");},createURL:()=>"blob:"+calls,revokeURL:u=>revoked.push(u)};
  let loader=createCachedImages(opts);
  assert.equal(await loader.load(asset.id),null);
  loader.activate("owner","hero",manifest("owner"));
  const first=loader.load(asset.id);
  assert.equal(first,loader.load(asset.id));
  assert.equal(await first,"blob:1");
  loader.reset();assert.deepEqual(revoked,["blob:1"]);
  loader=createCachedImages(opts);loader.activate("owner","hero",manifest("owner"));
  assert.equal(await loader.load(asset.id),"blob:1");assert.equal(calls,1);
  const next={...asset,id:"b".repeat(64)};
  loader.activate("owner","hero",manifest("owner",[next]));
  assert.equal(await loader.load(asset.id),null);
  assert.equal(await loader.load(next.id),"blob:2");assert.equal(db.rows.size,1);
  await loader.purge();assert.equal(db.rows.size,0);
});
test("account isolation, denied downloads and unavailable cache",async()=>{
  let calls=0;const db=cache();
  await db.put("first","hero",asset.id,bytes);
  const loader=createCachedImages({cache:db,validate,fetcher:async()=>{calls++;return response("first");},createURL:()=>"blob:bad",revokeURL:()=>{}});
  loader.activate("second","hero",manifest("first"));
  assert.equal(await loader.load(asset.id),null);assert.equal(calls,0);
  loader.activate("second","hero",manifest("second"));
  assert.equal(await loader.load(asset.id),null);assert.equal(calls,1);
  assert.ok(loader.error(asset.id));
  const offlineDB={get:async()=>{throw Error("quota");},put:async()=>{throw Error("quota");},prune:async()=>{}};
  const fallback=createCachedImages({cache:offlineDB,validate,fetcher:async()=>response("second"),createURL:()=>"blob:ram",revokeURL:()=>{}});
  fallback.activate("second","hero",manifest("second"));
  assert.equal(await fallback.load(asset.id),"blob:ram");
});
test("late binary response after scope change cannot write or display",async()=>{
  const db=cache();let resolve,started;
  const requested=new Promise(r=>started=r);
  const loader=createCachedImages({cache:db,validate,fetcher:()=>{started();return new Promise(r=>resolve=r);},createURL:()=>"blob:bad",revokeURL:()=>{}});
  loader.activate("owner","hero",manifest("owner"));
  const pending=loader.load(asset.id);await requested;
  await loader.purge();resolve(response("owner"));
  assert.equal(await pending,null);assert.equal(db.rows.size,0);
});
