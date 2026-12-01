// The browser never calculates gameplay or replaces balances optimistically.
export class APIError extends Error {
  constructor(code, status = 0, revision = "") {
    super(code);
    this.code = code;
    this.status = status;
    this.revision = revision;
  }
}
export const validID = id => typeof id === "string" && /^[A-Za-z0-9_-]{1,256}$/.test(id);
export function decimal(value, signed = false) {
  const pattern = signed ? /^(0|-?[1-9][0-9]*)$/ : /^(0|[1-9][0-9]*)$/;
  if (typeof value !== "string" || !pattern.test(value)) throw new APIError("invalid_request",400);
  const n = BigInt(value);
  if (n < -9223372036854775808n || n > 9223372036854775807n) throw new APIError("invalid_request",400);
  return value;
}
export function nextSequence(value) {
  return decimal(String(BigInt(decimal(value)) + 1n));
}
export function integer(value, min, max) {
  const n = Number(decimal(String(value), true));
  if (!Number.isSafeInteger(n) || n < min || n > max) throw new APIError("invalid_request",400);
  return n;
}
export function parseFaces(text, maxSides = 20) {
  if (!text.trim()) return undefined;
  return text.trim().split(/[ ,]+/).map(x => integer(x, 1, maxSides));
}
export async function request(fetcher, path, body) {
  let res;
  try {
    res = await fetcher(path, {
      method: body === undefined ? "GET" : "POST", credentials:"same-origin", cache:"no-store",
      ...(body === undefined ? {} : {headers:{"Content-Type":"application/json"}, body}),
    });
  } catch {
    throw new APIError("network");
  }
  if (!res.ok) {
    let details;
    try { details = await res.json(); } catch { details = {}; }
    const codes = ["invalid_request","not_found","revision_conflict","operation_reuse","character_exists","service_unavailable","body_too_large","unsupported_media_type"];
    const code = res.status === 401 ? "auth.required" : res.status === 403 ? "auth.forbidden" :
      codes.includes(details?.code) ? details.code : "service_unavailable";
    throw new APIError(code,res.status,details?.currentRevision || "");
  }
  if (res.status === 204) return null;
  try { return await res.json(); } catch { throw new APIError("network"); }
}
const root = id => "/api/v5/characters/" + id;
const sameProfile = (a,b) => a && b && ["systemId","editionId","rulesetVersion"].every(k => a[k] === b[k]);
function validProfile(p) {
  return p?.systemId === "dnd5e" && ["2014","2024"].includes(p.editionId) && p.rulesetVersion === "v1";
}
function sheetValue(sheet,id,profile) {
  if (sheet?.version !== 1 || sheet.id !== id || sheet.coverage !== "starter_partial" ||
      !validProfile(sheet.profile) || profile && !sameProfile(sheet.profile,profile) ||
      !sheet.session?.hp || !sheet.turn || !sheet.abilities) throw new APIError("service_unavailable");
  if (BigInt(decimal(sheet.revision)) < 1n) throw new APIError("service_unavailable");
  return sheet;
}
export function createController({fetcher, operationID = () => crypto.randomUUID(), changed = () => {}}) {
  const state = {sheet:null,draft:null,id:"",busy:false,pending:null,stale:false};
  const notify = () => changed();
  function requireIdle() {
    if (state.busy) throw new APIError("busy");
  }
  async function load(id) {
    requireIdle();
    if (state.pending) throw new APIError("pending");
    if (!validID(id)) throw new APIError("invalid_request",400);
    state.busy = true;
    state.id = id;
    state.sheet = null;
    state.draft = null;
    state.stale = false;
    notify();
    try {
      try {
        state.sheet = sheetValue(await request(fetcher,root(id)+"/starter-preview"),id);
      } catch (error) {
        if (error.status !== 404) throw error;
        const draft = await request(fetcher,root(id));
        if (draft?.document?.status !== "draft" || draft.document.id !== id || !validProfile(draft.document.profile)) throw new APIError("service_unavailable");
        decimal(draft.revision);
        state.draft = draft;
      }
    } finally { state.busy = false; notify(); }
  }
  async function send(retry) {
    requireIdle();
    if (!state.pending) throw new APIError("invalid_request",400);
    const pending = state.pending;
    state.busy = true;
    notify();
    try {
      const result = await request(fetcher,root(pending.id)+"/starter-preview/commands",pending.body);
      const sheet = sheetValue(result,pending.id,pending.profile);
      if (BigInt(sheet.revision) !== BigInt(pending.revision)+1n) throw new APIError("service_unavailable");
      state.sheet = sheet;
      state.draft = null;
      state.pending = null;
      if (retry) {
        // A replay can be an old receipt. Fetch the latest revision before further edits.
        try { state.sheet = sheetValue(await request(fetcher,root(pending.id)+"/starter-preview"),pending.id,pending.profile); }
        catch (error) { state.stale = true; throw error; }
      }
      state.stale = false;
      return state.sheet;
    } catch (error) {
      // Only explicit 4xx responses prove this request was rejected. Unknown
      // outcomes retain the identical command and operation ID for replay.
      if (error.status >= 400 && error.status < 500) {
        state.pending = null;
        if (error.status === 409 || error.status === 401 || error.status === 403) state.stale = true;
      }
      throw error;
    } finally { state.busy = false; notify(); }
  }
  return {
    state,
    load,
    command(kind,payload) {
      requireIdle();
      if (state.pending || state.stale) throw new APIError(state.pending ? "pending" : "stale");
      const source = state.sheet || state.draft?.document;
      const revision = state.sheet?.revision || state.draft?.revision;
      if (!source || (!state.sheet && kind !== "initialize")) throw new APIError("invalid_request",400);
      const profile = source.profile;
      const body = JSON.stringify({version:1,operationId:operationID(),expectedRevision:revision,profile,kind,payload});
      state.pending = {id:state.id,profile,revision,body};
      return send(false);
    },
    retry() { return send(true); },
    async preview(payload, kind = "weapon") {
      if (!["weapon","rest","advancement","advancement-plan"].includes(kind)) throw new APIError("invalid_request",400);
      requireIdle();
      if (!state.sheet || state.pending || state.stale) throw new APIError("stale");
      state.busy = true; notify();
      const {id,revision,profile} = state.sheet;
      try {
        const view = await request(fetcher,root(id)+"/starter-preview/"+(kind==="advancement-plan"?kind:kind+"-preview"),JSON.stringify({version:1,expectedRevision:revision,profile,payload}));
        if (view?.version !== 1 || view.revision !== revision) throw new APIError("service_unavailable");
        if (kind === "advancement-plan") {
          if (!view.plan || !Array.isArray(view.plan.pools) && view.plan.pools !== null) throw new APIError("service_unavailable");
        } else if (kind === "rest" || kind === "advancement") {
          const candidate=sheetValue(view.candidate,id,profile);
          if (candidate.revision !== revision) throw new APIError("service_unavailable");
        } else if (!sameProfile(view.profile,profile)) throw new APIError("service_unavailable");
        return view;
      } catch (error) {
        if (error.status === 409) state.stale = true;
        throw error;
      } finally { state.busy = false; notify(); }
    },
    clear() {
      requireIdle();
      if (state.pending) throw new APIError("pending");
      Object.assign(state,{id:"",sheet:null,draft:null,stale:false});
      notify();
    },
  };
}
