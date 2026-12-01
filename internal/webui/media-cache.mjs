import {assetURL} from "./media-controller.mjs";
import {APIError,validID} from "./controller.mjs";

export const CACHE_BYTES=64*1024*1024;
const DB="hb.private-media.v1";
const keyFor=(owner,id,asset)=>JSON.stringify([owner,id,asset]);
const asPromise=request=>new Promise((resolve,reject)=>{
  request.onsuccess=()=>resolve(request.result);request.onerror=()=>reject(request.error||Error("indexedDB"));
});
const complete=tx=>new Promise((resolve,reject)=>{
  tx.oncomplete=resolve;tx.onabort=()=>reject(tx.error||Error("indexedDB transaction"));
  tx.onerror=()=>{}; // abort is terminal
});

// Private cache is disposable; the two stores share every write transaction.
// Metadata is separate so eviction does not deserialize every cached Blob.
export function createMediaCache(factory,limit=CACHE_BYTES){
  let opening;
  function open(){
    if(!factory)return Promise.reject(Error("indexedDB unavailable"));
    if(!opening)opening=new Promise((resolve,reject)=>{
      const req=factory.open(DB,1);
      req.onupgradeneeded=()=>{
        req.result.createObjectStore("files");
        req.result.createObjectStore("entries",{keyPath:"key"});
      };
      req.onsuccess=()=>{const db=req.result;db.onversionchange=()=>{db.close();opening=null;};resolve(db);};
      req.onerror=()=>{opening=null;reject(req.error);};
      req.onblocked=()=>reject(Error("indexedDB blocked"));
    });
    return opening;
  }
  async function write(fn){
    const db=await open(),tx=db.transaction(["files","entries"],"readwrite"),done=complete(tx);
    // Attach a rejection handler before awaiting requests, so abort cannot
    // become an unhandled rejection while request processing is in flight.
    done.catch(()=>{});
    try{
      const value=await fn(tx.objectStore("files"),tx.objectStore("entries"));
      await done;return value;
    }catch(err){try{tx.abort();}catch{}await done.catch(()=>{});throw err;}
  }
  function remove(files,entries,key){files.delete(key);entries.delete(key);}
  return {
    get(owner,id,asset){
      const key=keyFor(owner,id,asset);
      return write(async(files,entries)=>{
        const row=await asPromise(entries.get(key));
        if(!row)return null;
        const blob=await asPromise(files.get(key));
        if(!(blob instanceof Blob)||blob.size!==row.bytes){remove(files,entries,key);return null;}
        entries.put({...row,used:Date.now()});return blob;
      });
    },
    put(owner,id,asset,blob){
      if(!(blob instanceof Blob)||blob.size<1||blob.size>limit)return Promise.resolve();
      const key=keyFor(owner,id,asset);
      return write(async(files,entries)=>{
        const rows=(await asPromise(entries.getAll())).filter(r=>r.key!==key);
        let total=blob.size+rows.reduce((n,r)=>n+r.bytes,0);
        rows.sort((a,b)=>a.used-b.used||a.key.localeCompare(b.key));
        for(const row of rows){if(total<=limit)break;remove(files,entries,row.key);total-=row.bytes;}
        files.put(blob,key);entries.put({key,owner,id,asset,bytes:blob.size,used:Date.now()});
      });
    },
    drop(owner,id,asset){return write((files,entries)=>remove(files,entries,keyFor(owner,id,asset)));},
    prune(owner,id,ids){
      const keep=new Set(ids);
      return write(async(files,entries)=>{
        for(const row of await asPromise(entries.getAll())){
          if(row.owner===owner&&row.id===id&&!keep.has(row.asset))remove(files,entries,row.key);
        }
      });
    },
    retainOwner(owner){
      return write(async(files,entries)=>{
        for(const row of await asPromise(entries.getAll()))if(row.owner!==owner)remove(files,entries,row.key);
      });
    },
    purge(){return write((files,entries)=>{files.clear();entries.clear();});}
  };
}

async function validImage(blob,asset){
  if(!(blob instanceof Blob)||blob.size!==asset.bytes||blob.type!==asset.mime)return false;
  try{
    if(typeof createImageBitmap==="function"){
      const bitmap=await createImageBitmap(blob);
      try{return bitmap.width===asset.width&&bitmap.height===asset.height;}finally{bitmap.close();}
    }
    const url=URL.createObjectURL(blob);
    try{const img=new Image();img.src=url;await img.decode();return img.naturalWidth===asset.width&&img.naturalHeight===asset.height;}
    finally{URL.revokeObjectURL(url);}
  }catch{return false;}
}

// No lookup is allowed without the current authenticated manifest. Scope
// changes revoke all object URLs and invalidate every in-flight continuation.
export function createCachedImages({cache,fetcher,validate=validImage,createURL=blob=>URL.createObjectURL(blob),revokeURL=url=>URL.revokeObjectURL(url),changed=()=>{}}){
  let scope=null,entries=new Map();
  const ignore=promise=>Promise.resolve(promise).catch(()=>{});
  function reset(){
    scope=null;
    for(const entry of entries.values()){entry.abort.abort();if(entry.url)revokeURL(entry.url);}
    entries=new Map();
  }
  function activate(owner,id,manifest){
    if(!validID(owner)||!validID(id)||manifest?.ownerId!==owner||!Array.isArray(manifest.assets)){reset();return;}
    if(scope?.owner===owner&&scope.id===id&&scope.manifest===manifest)return;
    reset();
    scope={owner,id,manifest,assets:new Map(manifest.assets.map(a=>[a.id,a]))};
    ignore(cache.prune(owner,id,[...scope.assets.keys()]));
  }
  function load(assetID){
    const current=scope,asset=current?.assets.get(assetID);
    if(!asset)return Promise.resolve(null);
    if(entries.has(assetID))return entries.get(assetID).promise;
    const entry={url:null,error:null,abort:new AbortController(),promise:null};
    entries.set(assetID,entry);
    const live=()=>scope===current&&entries.get(assetID)===entry;
    entry.promise=(async()=>{
      try{
        let blob;
        try{blob=await cache.get(current.owner,current.id,assetID);}catch{}
        if(!live())return null;
        if(blob&&!await validate(blob,asset)){
          if(!live())return null;
          await ignore(cache.drop(current.owner,current.id,assetID));blob=null;
        }
        if(!live())return null;
        if(!blob){
          const res=await fetcher(assetURL(current.id,assetID),{credentials:"same-origin",cache:"no-store",signal:entry.abort.signal});
          if(!live())return null;
          if(!res.ok)throw new APIError(res.status===401?"auth.required":res.status===403?"auth.forbidden":res.status===404?"not_found":"service_unavailable",res.status);
          if(res.headers.get("X-HB-Media-Owner")!==current.owner||res.headers.get("Content-Type")!==asset.mime||res.headers.get("Content-Length")!==String(asset.bytes))throw new APIError("service_unavailable");
          blob=await res.blob();
          if(!await validate(blob,asset))throw new APIError("service_unavailable");
          if(!live())return null;
          await ignore(cache.put(current.owner,current.id,assetID,blob));
        }
        if(!live())return null;
        entry.url=createURL(blob);return entry.url;
      }catch(err){if(live())entry.error=err;return null;}
      finally{if(live())changed();}
    })();
    return entry.promise;
  }
  return {activate,reset,load,url:id=>entries.get(id)?.url||null,error:id=>entries.get(id)?.error||null,
    async retainOwner(owner){await ignore(cache.retainOwner(owner));},
    async purge(){reset();await ignore(cache.purge());}};
}
