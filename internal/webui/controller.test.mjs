import test from "node:test";
import assert from "node:assert/strict";
import {createController,decimal,nextSequence,parseFaces} from "./controller.mjs";
const profile = {systemId:"dnd5e",editionId:"2014",rulesetVersion:"v1"};
const sheet = revision => ({version:1,revision,id:"hero",profile,coverage:"starter_partial",session:{hp:{current:"10"}},turn:{},abilities:{}});
const response = (body,status=200) => ({ok:status<300,status,json:async()=>body});
test("exact command receipt, ambiguous network, replay then refresh", async () => {
  let calls = [], post = 0, op = 0;
  const c = createController({operationID:()=>String(++op),fetcher:async(path,options)=>{
    calls.push({path,options});
    if (options.method==="GET") return response(sheet(post===2?"4":"1"));
    if (++post===1) throw Error("connection lost after commit");
    return response(sheet("2"));
  }});
  await c.load("hero");
  await assert.rejects(c.command("heal",{confirmed:true,amount:"2"}),/network/);
  assert.equal(c.state.sheet.revision,"1");
  assert.ok(c.state.pending);
  assert.throws(()=>c.command("heal",{amount:"9"}),/pending/);
  await assert.rejects(c.load("other"),/pending/);
  await c.retry();
  assert.equal(c.state.sheet.revision,"4");
  assert.equal(calls[1].options.body,calls[2].options.body);
  assert.equal(op,1);
  assert.equal(c.state.pending,null);
});
test("revision conflict blocks commands until refresh", async () => {
  let revision="2";
  const c=createController({operationID:()=>"op",fetcher:async(_,options)=>options.method==="GET"?response(sheet(revision)):response({code:"revision_conflict",currentRevision:"3"},409)});
  await c.load("hero");
  await assert.rejects(c.command("free_roll",{}),/revision_conflict/);
  assert.equal(c.state.pending,null);
  assert.ok(c.state.stale);
  assert.throws(()=>c.command("free_roll",{}),/stale/);
  revision="3"; await c.load("hero");
  assert.equal(c.state.stale,false);
  assert.equal(c.state.sheet.revision,"3");
});
test("draft initialization, exact URL-safe id and decimal handling",async()=>{
  const c=createController({operationID:()=>"init",fetcher:async(path,options)=>{
    if(options.method==="POST"){const body=JSON.parse(options.body);assert.equal(body.kind,"initialize");assert.equal(body.expectedRevision,"1");return response(sheet("2"));}
    if(path.endsWith("starter-preview"))return response({code:"not_found"},404);
    return response({revision:"1",document:{id:"hero",status:"draft",profile}});
  }});
  await assert.rejects(c.load("../hero"),/invalid_request/);
  await c.load("hero"); assert.equal(c.state.sheet,null);
  await c.command("initialize",{confirmed:true});
  assert.equal(c.state.sheet.revision,"2");
  assert.equal(nextSequence("9007199254740993"),"9007199254740994");
  assert.throws(()=>decimal("01"),/invalid_request/);
  assert.deepEqual(parseFaces("3, 18"),[3,18]);
});
test("preview does not mutate or allocate operation ID",async()=>{
  const c=createController({operationID:()=>{throw Error("unexpected operation");},fetcher:async(path)=>response(path.endsWith("weapon-preview")?{version:1,revision:"1",profile,available:false}:sheet("1"))});
  await c.load("hero");
  assert.equal((await c.preview({confirmed:true})).available,false);
  assert.equal(c.state.sheet.revision,"1");
  assert.equal(c.state.pending,null);
});

test("rest preview is detached and never an operation receipt", async()=>{
  const original=sheet("3"), candidate={...sheet("3"),session:{hp:{current:"12"}}};
  const c=createController({operationID:()=>{throw Error("no mutation");},fetcher:async path=>response(path.endsWith("rest-preview")?{version:1,revision:"3",candidate}:original)});
  await c.load("hero");
  const v=await c.preview({confirmed:true,event:"long_rest"},"rest");
  assert.equal(v.candidate.session.hp.current,"12");
  assert.equal(c.state.sheet.session.hp.current,"10");
  assert.equal(c.state.pending,null);
});
