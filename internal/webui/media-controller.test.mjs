import test from "node:test";
import assert from "node:assert/strict";
import {assetURL,createMediaController,MAX_IMAGE_BYTES} from "./media-controller.mjs";
const asset={id:"a".repeat(64),section:"portrait",position:0,mime:"image/png",width:4,height:3,bytes:100};
const manifest=(revision,assets=[])=>({version:1,ownerId:"owner",revision,assets});
const response=(body,status=200)=>({ok:status<300,status,json:async()=>body});
test("binary upload replays same immutable body and headers then reloads current media",async()=>{
  let posts=0,ops=0,calls=[];
  const m=createMediaController({operationID:()=>String(++ops),fetcher:async(path,o)=>{
    if(o.method==="GET")return response(posts===2?manifest("3",[asset]):manifest("0"));
    calls.push(o);
    if(++posts===1)throw Error("ambiguous response");
    return response({version:1,revision:"1"});
  }});
  await m.load("hero");
  const file=new Blob(["png"]);
  await assert.rejects(m.put("portrait",0,file),/network/);
  assert.ok(m.state.pending);
  assert.throws(()=>m.remove("portrait",0),/pending/);
  await assert.rejects(m.load("other"),/pending/);
  await m.retry();
  assert.equal(ops,1);
  assert.equal(calls[0].body,calls[1].body);
  assert.deepEqual(calls[0].headers,calls[1].headers);
  assert.equal(m.state.manifest.revision,"3");
  assert.equal(m.state.pending,null);
  assert.equal(assetURL("hero",asset.id),"/api/v5/characters/hero/starter-preview/media/assets/"+asset.id);
});
test("stale media conflict, validation and deletion never mutate gameplay",async()=>{
  let revision="1",calls=0;
  const m=createMediaController({operationID:()=>"remove",fetcher:async(_,o)=>{
    if(o.method==="GET")return response(manifest(revision,revision==="2"?[]:[asset]));
    calls++;
    return revision==="1"?response({code:"revision_conflict",currentRevision:"2"},409):response({version:1,revision:"3"});
  }});
  await m.load("hero");
  assert.throws(()=>m.put("portrait",1,new Blob(["x"])));
  assert.throws(()=>m.put("portrait",0,new Blob([new Uint8Array(MAX_IMAGE_BYTES+1)])));
  assert.throws(()=>assetURL("../hero",asset.id));
  await assert.rejects(m.remove("portrait",0),/revision_conflict/);
  assert.ok(m.state.stale);
  assert.equal(m.state.pending,null);
  revision="2";await m.load("hero");
  assert.equal(m.state.manifest.assets.length,0);
  assert.equal(calls,1);
});
test("failed refresh after committed upload is stale not a new upload",async()=>{
  let calls=0;
  const m=createMediaController({operationID:()=>"put",fetcher:async(_,o)=>{
    if(o.method==="PUT")return response({version:1,revision:"1"});
    if(++calls===1)return response(manifest("0"));
    throw Error("offline");
  }});
  await m.load("hero");await assert.rejects(m.put("portrait",0,new Blob(["x"])),/network/);
  assert.equal(m.state.pending,null);assert.ok(m.state.stale);
});

test("malformed success receipt retains the exact original upload for retry",async()=>{
  let posts=0,operationCount=0;
  const m=createMediaController({operationID:()=>String(++operationCount),fetcher:async(_,o)=>{
    if(o.method==="GET")return response(manifest(posts===2?"1":"0",posts===2?[asset]:[]));
    return response({version:1,revision:++posts===1?"invalid":"1"});
  }});
  await m.load("hero");
  const file=new Blob(["png"]);
  await assert.rejects(m.put("portrait",0,file),/service_unavailable/);
  assert.equal(m.state.pending.body,file);
  assert.equal(m.state.pending.operationId,"1");
  await m.retry();
  assert.equal(operationCount,1);
  assert.equal(m.state.manifest.revision,"1");
  assert.equal(m.state.pending,null);
});
