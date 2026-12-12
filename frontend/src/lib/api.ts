export type Principal = { principal_id: number; principal_type: "staff" | "platform_admin"; status: string; school_id?: number; username?: string; must_change_password?: boolean };
export type AuthUser = { principal_id: number; principal_type: "staff" | "platform_admin"; school_id?: number; school_timezone?: string; school_timezone_configured?: boolean; username?: string; must_change_password?: boolean; permissions: string[] };
export type AuthTokens = { access_token: string; refresh_token?: string; token_type: "Bearer"; principal: Principal };
export type MFAChallenge = { status: "mfa_required"; challenge_token: string; enrollment_required: boolean; secret?: string; provisioning_uri?: string; expires_at?: string };
const API_BASE = (import.meta.env.VITE_API_BASE_URL || "/api").replace(/\/$/, "");
const LEGACY_ACCESS_KEY = "sms.access";
const LEGACY_REFRESH_KEY = "sms.refresh";
const ACTIVE_SESSION_KEY = "sms.auth.active";
const SESSION_PRINCIPAL_KEY = "sms.auth.principal";
const SESSION_EVENT_KEY = "sms.auth.event";
let accessToken = "";
let refreshInFlight: Promise<boolean> | null = null;

type SessionEvent = { type: "ended" | "changed"; id: string };
const authChannel = typeof BroadcastChannel !== "undefined" ? new BroadcastChannel("sms-auth") : null;
let lastRemoteSessionEventId = "";

function dispatchSessionEnded() {
  window.dispatchEvent(new Event("sms:session-ended"));
}
function clearSession() {
  accessToken = "";
  sessionStorage.removeItem(LEGACY_ACCESS_KEY);
  sessionStorage.removeItem(LEGACY_REFRESH_KEY);
  localStorage.removeItem(SESSION_PRINCIPAL_KEY);
  localStorage.removeItem(ACTIVE_SESSION_KEY);
}
function receiveRemoteSessionEvent(event: SessionEvent) {
  if (!event?.id || event.id === lastRemoteSessionEventId) return;
  lastRemoteSessionEventId = event.id;
  if (event.type === "ended") {
    clearSession();
    dispatchSessionEnded();
    return;
  }
  // The other tab has already published the replacement principal identity.
  // Clear this tab's access token and user-scoped legacy state, but preserve
  // the shared identity marker so the refresh can verify that new account.
  accessToken = "";
  sessionStorage.removeItem(LEGACY_ACCESS_KEY);
  sessionStorage.removeItem(LEGACY_REFRESH_KEY);
  window.dispatchEvent(new Event("sms:session-changed"));
}
authChannel?.addEventListener("message", (event: MessageEvent<SessionEvent>) => {
  if (event.data?.type === "ended" || event.data?.type === "changed") receiveRemoteSessionEvent(event.data);
});
window.addEventListener("storage", event => {
  if (event.key !== SESSION_EVENT_KEY || !event.newValue) return;
  try {
    const sessionEvent = JSON.parse(event.newValue) as SessionEvent;
    if (sessionEvent.type === "ended" || sessionEvent.type === "changed") receiveRemoteSessionEvent(sessionEvent);
  } catch { /* Ignore malformed cross-tab notifications. */ }
});
function publishSessionEvent(type: SessionEvent["type"]) {
  const event: SessionEvent = { type, id: `${Date.now()}-${Math.random().toString(36).slice(2)}` };
  authChannel?.postMessage(event);
  try { localStorage.setItem(SESSION_EVENT_KEY, JSON.stringify(event)); } catch { /* BroadcastChannel remains available. */ }
}
function broadcastSessionEnd() {
  clearSession();
  publishSessionEvent("ended");
  dispatchSessionEnded();
}
export function announceSessionChanged() {
  publishSessionEvent("changed");
}
function principalIdentity(principal: Principal): string {
  return JSON.stringify([principal.principal_id, principal.principal_type, principal.school_id ?? null]);
}
function isValidPrincipal(value: unknown): value is Principal {
  if (!value || typeof value !== "object") return false;
  const principal = value as Partial<Principal>;
  return Number.isSafeInteger(principal.principal_id) && Number(principal.principal_id) > 0 &&
    (principal.principal_type === "staff" || principal.principal_type === "platform_admin") &&
    typeof principal.status === "string" &&
    (principal.principal_type !== "staff" || (Number.isSafeInteger(principal.school_id) && Number(principal.school_id) > 0));
}
export function saveTokens(tokens: AuthTokens) {
  if (!isValidPrincipal(tokens.principal)) throw new Error("The sign-in response did not include a valid account identity.");
  accessToken = tokens.access_token;
  // Pin the identity for this browser profile. A refresh cookie must never silently
  // replace the account that explicitly signed in.
  localStorage.setItem(SESSION_PRINCIPAL_KEY, principalIdentity(tokens.principal));
  // This marker contains no credential; it only lets tabs distinguish an
  // expired shared session from a visitor who has never signed in.
  localStorage.setItem(ACTIVE_SESSION_KEY, "1");
  sessionStorage.removeItem(LEGACY_ACCESS_KEY);
  sessionStorage.removeItem(LEGACY_REFRESH_KEY);
}
export function clearLocalSession() { broadcastSessionEnd(); }

async function performRefresh(): Promise<boolean> {
  const legacyRefreshToken = sessionStorage.getItem(LEGACY_REFRESH_KEY) || "";
  const response = await fetch(API_BASE + "/auth/refresh", {
    method: "POST",
    credentials: "same-origin",
    headers: legacyRefreshToken ? { "Content-Type": "application/json" } : undefined,
    body: legacyRefreshToken ? JSON.stringify({ refresh_token: legacyRefreshToken }) : undefined,
  });
  if (!response.ok) {
    const hadSession = localStorage.getItem(ACTIVE_SESSION_KEY) === "1" || Boolean(legacyRefreshToken);
    if (response.status === 401 || response.status === 403) {
      clearSession();
      if (hadSession) broadcastSessionEnd();
      return false;
    }
    throw new Error("Unable to verify your sign-in. Check your connection and try again.");
  }
  const body = await response.json() as Partial<AuthTokens>;
  if (!body.access_token || !isValidPrincipal(body.principal)) {
    const hadSession = localStorage.getItem(ACTIVE_SESSION_KEY) === "1";
    clearSession();
    if (hadSession) broadcastSessionEnd();
    return false;
  }
  const expectedIdentity = localStorage.getItem(SESSION_PRINCIPAL_KEY);
  if (!expectedIdentity || expectedIdentity !== principalIdentity(body.principal)) {
    // Missing identity means this is a legacy/unpinned session; a mismatch
    // means the shared cookie changed unexpectedly. In both cases require an
    // explicit sign-in rather than silently adopting an account.
    broadcastSessionEnd();
    return false;
  }
  saveTokens(body as AuthTokens);
  return true;
}
async function withSessionLock<T>(operation: () => Promise<T>): Promise<T> {
  if (navigator.locks?.request) return navigator.locks.request("sms-auth-refresh", operation);
  return operation();
}
async function refreshSession(): Promise<boolean> {
  if (refreshInFlight) return refreshInFlight;
  refreshInFlight = (async () => {
    try {
      // Serialize refresh, login/MFA completion and logout across tabs so a
      // stale refresh cannot overwrite a newly authenticated browser session.
      return await withSessionLock(() => performRefresh());
    } finally {
      refreshInFlight = null;
    }
  })();
  return refreshInFlight;
}
export function restoreSession() { return refreshSession(); }

type RequestOptions = RequestInit & { auth?: boolean; retry?: boolean };
export class ApiError extends Error { constructor(public status:number,message:string,public fieldErrors:Record<string,string>={}){super(message);this.name="ApiError";} }
export async function api<T>(path:string,options:RequestOptions={}):Promise<T>{
  const {auth=true,retry=true,headers,...init}=options;
  const requestHeaders=new Headers(headers);
  if(init.body && !(init.body instanceof FormData)) requestHeaders.set("Content-Type","application/json");
  if(auth&&accessToken) requestHeaders.set("Authorization","Bearer "+accessToken);
  let response=await fetch(API_BASE+path,{...init,credentials:"same-origin",headers:requestHeaders});
  const canRefresh=auth&&retry&&path!=="/auth/refresh"&&path!=="/auth/login"&&path!=="/auth/platform-admin/login"&&path!=="/auth/mfa/verify"&&path!=="/auth/mfa/enroll/verify";
  if(response.status===401&&canRefresh){
    const refreshed = await refreshSession();
    if(refreshed){
      requestHeaders.set("Authorization","Bearer "+accessToken);
      response=await fetch(API_BASE+path,{...init,credentials:"same-origin",headers:requestHeaders});
    } else if (localStorage.getItem(ACTIVE_SESSION_KEY) === "1") {
      broadcastSessionEnd();
    }
  }
  const payload=await response.json().catch(()=>({}));
  if(!response.ok){
    const message=typeof payload.message==="string"?payload.message:response.status===403?"You do not have permission to perform this action.":"Request failed. Please try again.";
    const fieldErrors=payload.field_errors&&typeof payload.field_errors==="object"?Object.fromEntries(Object.entries(payload.field_errors).filter((entry):entry is [string,string]=>typeof entry[1]==="string")):{};
    throw new ApiError(response.status,message,fieldErrors);
  }
  return payload as T;
}
export function loginStaff(username:string,password:string){return withSessionLock(async()=>{const result=await api<AuthTokens|MFAChallenge>("/auth/login",{method:"POST",auth:false,body:JSON.stringify({username,password})});if("access_token" in result)saveTokens(result);return result;});}
export function loginPlatformAdmin(email:string,password:string){return withSessionLock(async()=>{const result=await api<AuthTokens|MFAChallenge>("/auth/platform-admin/login",{method:"POST",auth:false,body:JSON.stringify({email,password})});if("access_token" in result)saveTokens(result);return result;});}
export function completeMFA(challenge_token:string,code:string,enrollment:boolean){return withSessionLock(async()=>{const tokens=await api<AuthTokens>(enrollment?"/auth/mfa/enroll/verify":"/auth/mfa/verify",{method:"POST",auth:false,body:JSON.stringify({challenge_token,code})});saveTokens(tokens);return tokens;});}
export function getMe(){return api<AuthUser>("/auth/me");}
export async function logout(){
  await withSessionLock(async()=>{
    await api("/auth/logout",{method:"POST",auth:false,retry:false});
    broadcastSessionEnd();
  });
}
