import {APIError, decimal, validID, request} from "./controller.mjs";

export const MAX_IMAGE_BYTES=8*1024*1024;
const root=id=>"/api/v5/characters/"+id+"/starter-preview/media";
const assetID=id=>typeof id==="string"&&/^[0-9a-f]{64}$/.test(id);
const slotValid=(section,position)=>Number.isInteger(position)&&(section==="portrait"?position===0:["biography","appearance","notes"].includes(section)&&position>=0&&position<4);
export function assetURL(id,asset){
  if(!validID(id)||!assetID(asset))throw new APIError("invalid_request",400);
  return root(id)+"/assets/"+asset;
}
function manifestValue(value){
  if(value?.version!==1||!validID(value.ownerId)||!Array.isArray(value.assets)||value.assets.length>13)throw new APIError("service_unavailable");
  decimal(value.revision);
  const seen=new Set(),ids=new Set();
  let total=0;
  for(const a of value.assets){
    const key=a.section+"/"+a.position;
    if(!slotValid(a.section,a.position)||!assetID(a.id)||seen.has(key)||ids.has(a.id)||!["image/png","image/jpeg"].includes(a.mime)||
      !Number.isInteger(a.width)||!Number.isInteger(a.height)||a.width<1||a.height<1||a.width>4096||a.height>4096||a.width*a.height>8388608||
      !Number.isInteger(a.bytes)||a.bytes<1||a.bytes>MAX_IMAGE_BYTES)throw new APIError("service_unavailable");
    seen.add(key);ids.add(a.id);total+=a.bytes;
  }
  if(total>32*1024*1024)throw new APIError("service_unavailable");
  return value;
}
async function mutate(fetcher,pending){
  let res;
  try{
    res=await fetcher(root(pending.id)+"/slots/"+pending.section+"/"+pending.position,{
      method:pending.method,credentials:"same-origin",cache:"no-store",
      headers:{"X-HB-Operation-ID":pending.operationId,"X-HB-Media-Revision":pending.revision,...(pending.method==="PUT"?{"Content-Type":"application/octet-stream"}:{})},
      ...(pending.method==="PUT"?{body:pending.body}:{})
    });
  }catch{throw new APIError("network");}
  if(!res.ok){
    let data;
    try{data=await res.json();}catch{data={};}
    const codes=["invalid_request","not_found","revision_conflict","operation_reuse","service_unavailable","body_too_large","unsupported_media_type"];
    throw new APIError(res.status===401?"auth.required":res.status===403?"auth.forbidden":codes.includes(data?.code)?data.code:"service_unavailable",res.status,data?.currentRevision||"");
  }
  let value;
  try{value=await res.json();}catch{throw new APIError("network");}
  // A malformed successful response is an unknown commit outcome, not a
  // client validation rejection. Never discard the original pending upload.
  try{
    if(value?.version!==1||BigInt(decimal(value.revision))!==BigInt(pending.revision)+1n)throw Error("invalid receipt");
  }catch{throw new APIError("service_unavailable");}
  return value;
}
export function createMediaController({fetcher,operationID=()=>crypto.randomUUID(),changed=()=>{}}){
  const state={id:"",manifest:null,busy:false,pending:null,stale:false,error:null,lastReceipt:null};
  const notify=()=>changed();
  const idle=()=>{if(state.busy)throw new APIError("busy");};
  const read=id=>request(fetcher,root(id)).then(manifestValue);
  async function load(id){
    idle();
    if(state.pending)throw new APIError("pending");
    if(!validID(id))throw new APIError("invalid_request",400);
    if(state.id!==id){state.manifest=null;state.lastReceipt=null;}
    Object.assign(state,{id,busy:true,stale:true,error:null});notify();
    try{state.manifest=await read(id);state.stale=false;}
    catch(err){state.error=err;throw err;}
    finally{state.busy=false;notify();}
  }
  async function send(){
    idle();
    const pending=state.pending;
    if(!pending)throw new APIError("invalid_request",400);
    state.busy=true;state.error=null;notify();
    try{
      const receipt=await mutate(fetcher,pending);
      state.lastReceipt={id:pending.id,section:pending.section,position:pending.position,operationId:pending.operationId,revision:receipt.revision};
      state.pending=null;state.stale=true;
      state.manifest=await read(pending.id);state.stale=false;
    }catch(err){
      if(state.pending&&!pending.ambiguous&&err.status>=400&&err.status<500){
        state.pending=null;
        if([401,403,404,409].includes(err.status))state.stale=true;
      }
      if(state.pending)pending.ambiguous=true;
      state.error=err;throw err;
    }finally{state.busy=false;notify();}
  }
  function change(method,section,position,body){
    idle();
    if(state.pending)throw new APIError("pending");
    if(state.stale||!state.manifest)throw new APIError("stale");
    if(!slotValid(section,position)||method==="PUT"&&(!(body instanceof Blob)||body.size<1||body.size>MAX_IMAGE_BYTES))throw new APIError("invalid_request",400);
    if(method==="DELETE"&&!state.manifest.assets.some(a=>a.section===section&&a.position===position))throw new APIError("not_found",404);
    state.lastReceipt=null;
    state.pending={id:state.id,revision:state.manifest.revision,operationId:operationID(),method,section,position,body,ambiguous:false};
    return send();
  }
  return {state,load,put:(section,position,body)=>change("PUT",section,position,body),remove:(section,position)=>change("DELETE",section,position),retry:send,clear(){
    idle();if(state.pending)throw new APIError("pending");
    Object.assign(state,{id:"",manifest:null,stale:false,error:null,lastReceipt:null});notify();
  }};
}
