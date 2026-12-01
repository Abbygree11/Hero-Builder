// Only public presentation preferences are stored on the device.
export const THEME_KEY="hb.theme.v1";
export const PRESETS=Object.freeze({
  light:["#edf0f3","#ffffff","#202632","#365f9a","#525e70","#778394","#7652a2","#32765a"],
  dark:["#161b24","#222a37","#f3f5f8","#8eb8ff","#b7c3d6","#7688a2","#c6a9ff","#76c59e"],
  parchment:["#eee5d3","#fff8e9","#342a1f","#805327","#645543","#91795b","#725286","#386344"],
  forest:["#dce9e1","#f7fbf8","#183529","#24644e","#4b6559","#677e70","#715399","#32765a"],
  contrast:["#000000","#121212","#ffffff","#ffda55","#e2e2e2","#aaaaaa","#d7acff","#7bffb5"],
});
const keys=["bg","surface","text","accent","muted","border","pact","hp"];
const validHex=value=>typeof value==="string"&&/^#[0-9a-fA-F]{6}$/.test(value);
function luminance(color){
  if(!validHex(color))throw Error("theme_color");
  const rgb=color.slice(1).match(/../g).map(x=>parseInt(x,16)/255).map(v=>v<=0.04045?v/12.92:((v+0.055)/1.055)**2.4);
  return rgb[0]*.2126+rgb[1]*.7152+rgb[2]*.0722;
}
export function ratio(a,b){
  const x=luminance(a),y=luminance(b);
  return (Math.max(x,y)+.05)/(Math.min(x,y)+.05);
}
export function paletteFor(id,custom){
  let values;
  if(id==="custom"){
    const colors=[custom?.bg,custom?.surface,custom?.text,custom?.accent];
    if(!colors.every(validHex))throw Error("theme_color");
    const [bg,surface,text,accent]=colors;
    values=[bg,surface,text,accent,text,text,accent,accent];
  }else{
    if(!Object.hasOwn(PRESETS,id))throw Error("theme_id");
    values=PRESETS[id];
  }
  const p=Object.fromEntries(keys.map((key,i)=>[key,values[i]]));
  p["on-accent"]=ratio(p.accent,"#ffffff")>=ratio(p.accent,"#000000")?"#ffffff":"#000000";
  const text=Math.min(ratio(p.text,p.bg),ratio(p.text,p.surface),ratio(p.muted,p.bg),ratio(p.muted,p.surface),ratio(p["on-accent"],p.accent));
  const graphic=Math.min(...[p.accent,p.border,p.pact,p.hp].flatMap(c=>[ratio(c,p.bg),ratio(c,p.surface)]));
  return {colors:p,text,graphic,valid:text>=4.5&&graphic>=3,dark:luminance(p.surface)<.18};
}
export const defaultCustom=()=>Object.fromEntries(keys.slice(0,4).map((k,i)=>[k,PRESETS.light[i]]));
export function readTheme(storage){
  try{
    const p=JSON.parse(storage?.getItem(THEME_KEY)||"null");
    if(p&&paletteFor(p.id,p.custom).valid)return {id:p.id,custom:p.id==="custom"?{bg:p.custom.bg,surface:p.custom.surface,text:p.custom.text,accent:p.custom.accent}:defaultCustom()};
  }catch{}
  return {id:"light",custom:defaultCustom()};
}
export function saveTheme(storage,id,custom){
  if(!paletteFor(id,custom).valid)return false;
  try{storage?.setItem(THEME_KEY,JSON.stringify({id,...(id==="custom"?{custom:{bg:custom.bg,surface:custom.surface,text:custom.text,accent:custom.accent}}:{})}));}catch{}
  return true;
}
