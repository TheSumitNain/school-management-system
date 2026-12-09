import { lazy, Suspense, useEffect, useMemo, useState, type FormEvent } from "react";
import { BookOpen, Building2, CalendarClock, CalendarDays, CircleHelp, GraduationCap, RefreshCw, LayoutDashboard, LogOut, Menu, Settings, ShieldCheck, Users, X, type LucideIcon } from "lucide-react";
import { ThemeToggle } from "./shared/components/ThemeToggle";
import { SchoolTimezoneProvider } from "./shared/date/SchoolTimezoneContext";
import { formatSchoolTimestamp } from "./shared/date/schoolDate";
import { DashboardSkeleton, PageSkeleton } from "./shared/components/Skeleton";
import { queryClient } from "./app/providers";
import { announceSessionChanged, api, ApiError, clearLocalSession, completeMFA, getMe, loginPlatformAdmin, loginStaff, logout, restoreSession, saveTokens, type AuthTokens, type AuthUser, type MFAChallenge } from "./lib/api";

const PlatformAdminPage = lazy(() => import("./features/platform-admin/pages/PlatformAdminPage").then(module => ({ default: module.PlatformAdminPage })));
const StaffManagementPage = lazy(() => import("./features/school-admin/pages/StaffManagementPage").then(module => ({ default: module.StaffManagementPage })));
const RoleManagementPage = lazy(() => import("./features/school-admin/pages/RoleManagementPage").then(module => ({ default: module.RoleManagementPage })));
const AcademicStructurePage = lazy(() => import("./features/school-admin/pages/AcademicStructurePage").then(module => ({ default: module.AcademicStructurePage })));
const StudentManagementPage = lazy(() => import("./features/school-admin/pages/StudentManagementPage").then(module => ({ default: module.StudentManagementPage })));
const AttendanceManagementPage = lazy(() => import("./features/school-admin/pages/AttendanceManagementPage").then(module => ({ default: module.AttendanceManagementPage })));
const TimetableManagementPage = lazy(() => import("./features/school-admin/pages/TimetableManagementPage").then(module => ({ default: module.TimetableManagementPage })));
const SettingsPage = lazy(() => import("./features/settings/pages/SettingsPage").then(module => ({ default: module.SettingsPage })));
type Page="dashboard"|"staff"|"roles"|"academics"|"students"|"attendance"|"timetable"|"platform-admin"|"settings";
const pageKeys: Page[]=["dashboard","staff","roles","academics","students","attendance","timetable","platform-admin","settings"];
function pageFromLocation():Page {
 const segment=window.location.pathname.split("/").filter(Boolean).join("/");
 return pageKeys.includes((segment||"dashboard") as Page)?(segment||"dashboard") as Page:"dashboard";
}
function pagePath(page:Page):string{return page==="dashboard"?"/":`/${page}`;}
function WorkspaceLoadingShell({page}:{page:Page}){
 return <div className="shell loading-shell"><aside className="sidebar loading-sidebar" aria-hidden="true"><div className="side-brand"><div className="brand-mark"><GraduationCap size={24}/></div><div><b>SchoolDesk</b><small>Management workspace</small></div></div><span className="side-label">WORKSPACE</span><div className="loading-nav">{Array.from({length:7},(_,i)=><span className="skeleton" key={i}/>)}</div><div className="loading-user"><span className="skeleton"/><span className="skeleton"/></div></aside><main className="main"><header className="topbar"><span className="skeleton loading-mobile-menu"/><span className="skeleton loading-topbar-mark"/></header><div className="content">{page==="dashboard"?<DashboardSkeleton/>:<PageSkeleton page={page}/>}</div></main></div>;
}
type Metric={label:string;value:string;note:string;icon:LucideIcon;tone:string};
function isMFA(value:AuthTokens|MFAChallenge):value is MFAChallenge{return "status" in value && value.status==="mfa_required";}
function Login({onDone}:{onDone:(user:AuthUser)=>void}){
 const [kind,setKind]=useState<"staff"|"platform_admin">("staff"),[identity,setIdentity]=useState(""),[password,setPassword]=useState(""),[challenge,setChallenge]=useState<MFAChallenge|null>(null),[code,setCode]=useState(""),[error,setError]=useState(""),[busy,setBusy]=useState(false),[fieldErrors,setFieldErrors]=useState<Record<string,string>>({});
 async function accept(tokens:AuthTokens){queryClient.clear();saveTokens(tokens);announceSessionChanged();onDone(await getMe());}
 async function submit(e:FormEvent){
  e.preventDefault();
  const errors:Record<string,string>={};
  const value=identity.trim();
  if(kind==="staff"?!/^[A-Za-z0-9._-]{3,32}$/.test(value):(!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value)||value.length>254))errors.identity=kind==="staff"?"Enter a valid username (3–32 letters, numbers, dots, underscores or hyphens).":"Enter a valid email address.";
  if(!password)errors.password="Enter your password.";
  setFieldErrors(errors);
  if(Object.keys(errors).length)return;
  setBusy(true);setError("");
  try{const result=kind==="staff"?await loginStaff(value,password):await loginPlatformAdmin(value,password);if(isMFA(result))setChallenge(result);else await accept(result);}
  catch(err){setError(err instanceof Error?err.message:"Sign in failed.");}
  finally{setBusy(false);}
 }
 async function verify(e:FormEvent){
  e.preventDefault();if(!challenge)return;
  if(!/^\d{6}$/.test(code.trim())){setFieldErrors({code:"Enter the 6-digit authenticator code."});return;}
  setFieldErrors({});setBusy(true);setError("");
  try{await accept(await completeMFA(challenge.challenge_token,code.trim(),challenge.enrollment_required));}
  catch(err){setError(err instanceof Error?err.message:"MFA verification failed.");}
  finally{setBusy(false);}
 }
 return <main className="login-layout"><section className="login-brand"><div className="brand-mark"><GraduationCap size={28}/></div><span className="eyebrow">SCHOOL OPERATIONS PLATFORM</span><h1>Run your school.<br/><em>With clarity.</em></h1><p>One workspace for the people, academics and daily work that keep your school moving.</p><div className="login-footnote"><ShieldCheck size={16}/> Secure, role-based access</div></section><section className="login-panel"><div className="login-theme"><ThemeToggle/></div><div className="login-card"><div className="mobile-brand"><div className="brand-mark"><GraduationCap size={23}/></div><b>SchoolDesk</b></div><span className="eyebrow">WELCOME BACK</span><h2>{challenge?"Verify your identity":"Sign in to your workspace"}</h2><p className="muted">{challenge?"Enter the current code from your authenticator app.":"Use your school or platform administrator account."}</p>{!challenge?<form onSubmit={submit} noValidate><div className="account-switch"><button type="button" className={kind==="staff"?"selected":""} onClick={()=>{setKind("staff");setFieldErrors({});setError("");}}>School staff</button><button type="button" className={kind==="platform_admin"?"selected":""} onClick={()=>{setKind("platform_admin");setFieldErrors({});setError("");}}>Platform admin</button></div><label>{kind==="staff"?"Username":"Email address"}<input autoComplete="username" value={identity} maxLength={kind==="staff"?32:254} aria-invalid={Boolean(fieldErrors.identity)} aria-describedby={fieldErrors.identity?"login-identity-error":undefined} onChange={e=>{setIdentity(e.target.value);setFieldErrors(current=>({...current,identity:""}));}} placeholder={kind==="staff"?"e.g. sumit.nain":"e.g. admin@school.com"} required/>{fieldErrors.identity&&<small className="app-field-error" id="login-identity-error" role="alert">{fieldErrors.identity}</small>}</label><label>Password<input type="password" autoComplete="current-password" value={password} aria-invalid={Boolean(fieldErrors.password)} aria-describedby={fieldErrors.password?"login-password-error":undefined} onChange={e=>{setPassword(e.target.value);setFieldErrors(current=>({...current,password:""}));}} placeholder="Enter your password" required/>{fieldErrors.password&&<small className="app-field-error" id="login-password-error" role="alert">{fieldErrors.password}</small>}</label>{error&&<div className="alert error" role="alert">{error}</div>}<button className="primary full" disabled={busy}>{busy?"Signing in…":"Continue"} <span>→</span></button></form>:<form onSubmit={verify} noValidate>{challenge.enrollment_required&&<div className="alert info">Set up your authenticator using this secret, then enter its current code: <b>{challenge.secret}</b></div>}<label>Authenticator code<input inputMode="numeric" autoComplete="one-time-code" maxLength={6} value={code} aria-invalid={Boolean(fieldErrors.code)} aria-describedby={fieldErrors.code?"login-code-error":undefined} onChange={e=>{setCode(e.target.value.replace(/\D/g,""));setFieldErrors({});}} placeholder="Enter your 6-digit code" required/>{fieldErrors.code&&<small className="app-field-error" id="login-code-error" role="alert">{fieldErrors.code}</small>}</label>{error&&<div className="alert error" role="alert">{error}</div>}<button className="primary full" disabled={busy||!code.trim()}>{busy?"Verifying…":"Verify and continue"}</button><button type="button" className="text-button" onClick={()=>{setChallenge(null);setCode("");setError("");setFieldErrors({});}}>Back to sign in</button></form>}<div className="login-security"><ShieldCheck size={15}/> Your access is protected by assigned permissions.</div></div></section></main>;
}
function greeting(timeZone: string | null){if(!timeZone)return "there";const hour=Number(new Intl.DateTimeFormat("en-GB",{timeZone,hour:"2-digit",hourCycle:"h23"}).format(new Date()));return hour<12?"morning":hour<17?"afternoon":"evening";}
function Dashboard({user,availablePages,onNavigate}:{user:AuthUser;availablePages:Array<{page:Page;label:string}>;onNavigate:(page:Page)=>void}){
 const [metrics,setMetrics]=useState<Metric[]>([]),[loading,setLoading]=useState(true),[errors,setErrors]=useState<string[]>([]),[retryKey,setRetryKey]=useState(0);
 const timeZone = user.school_timezone_configured ? user.school_timezone ?? null : null;
 const now = new Date();
 const timestamp = now.toISOString();
 useEffect(()=>{let alive=true;async function load(){
  setLoading(true);setErrors([]);
  const jobs=[
   {p:"users.read",url:"/school/staff/summary",key:"summary",label:"Staff accounts",note:"People in your school",icon:Users,tone:"blue"},
   {p:"classes.read",url:"/school/classes",key:"classes",label:"Classes",note:"Academic structure",icon:BookOpen,tone:"violet"}
  ].filter(x=>user.permissions.includes(x.p));
  const results=await Promise.all(jobs.map(async j=>{try{const d=await api<Record<string,unknown>>(j.url);const v=d[j.key];let count:number;if(j.key==="summary"){if(!v||typeof v!=="object"||!("total" in v)||typeof (v as {total:unknown}).total!=="number"||!Number.isSafeInteger((v as {total:number}).total)||(v as {total:number}).total<0)throw new Error("Invalid staff summary response");count=(v as {total:number}).total;}else{if(!Array.isArray(v))throw new Error("Invalid classes response");count=v.length;}return {metric:{label:j.label,value:String(count),note:j.note,icon:j.icon,tone:j.tone} as Metric,error:""};}catch(e){return {metric:null,error:j.label+": "+(e instanceof Error?e.message:"Unavailable")};}}));
  const nextMetrics=results.flatMap(x=>x.metric?[x.metric]:[]);const nextErrors=results.flatMap(x=>x.error?[x.error]:[]);
  if(user.permissions.includes("academic_years.read")){
   try{
    const yearsResponse=await api<{academic_years:unknown}>("/school/academic-years");
    if(!Array.isArray(yearsResponse.academic_years)||!yearsResponse.academic_years.every(year=>year&&typeof year==="object"&&Number.isSafeInteger((year as {id?:unknown}).id)&&(year as {id:number}).id>0&&typeof (year as {is_current?:unknown}).is_current==="boolean"&&typeof (year as {status?:unknown}).status==="string"))throw new Error("Invalid academic years response");
    const years=yearsResponse.academic_years as Array<{id:number;is_current:boolean;status:string}>;
    nextMetrics.push({label:"Academic years",value:String(years.length),note:"School calendar",icon:CalendarDays,tone:"amber"});
    if(user.permissions.includes("students.read_basic")){
     const currentYear=years.find(year=>year.is_current&&year.status==="active");
     if(currentYear){
      try{const enrollmentResponse=await api<{enrollments:unknown}> (`/school/enrollments?academic_year_id=${currentYear.id}`);if(!Array.isArray(enrollmentResponse.enrollments)||!enrollmentResponse.enrollments.every(enrollment=>enrollment&&typeof enrollment==="object"&&["active","promoted","transferred","withdrawn"].includes((enrollment as {status?:unknown}).status as string)))throw new Error("Invalid enrollment response");const activeEnrollments=enrollmentResponse.enrollments.filter(enrollment=>(enrollment as {status:string}).status==="active");nextMetrics.push({label:"Active enrollments",value:String(activeEnrollments.length),note:"Current-year active enrollments visible to your account",icon:GraduationCap,tone:"green"});}
      catch(e){nextErrors.push("Active enrollments: "+(e instanceof Error?e.message:"Unavailable"));}
     }else{nextMetrics.push({label:"Active enrollments",value:"—",note:"Set an active current academic year to view available enrollments",icon:GraduationCap,tone:"green"});}
    }
   }catch(e){nextErrors.push("Academic years: "+(e instanceof Error?e.message:"Unavailable"));}
  }
  if(!alive)return;setMetrics(nextMetrics);setErrors(nextErrors);setLoading(false);
 }
 void load();return()=>{alive=false;};
 },[user.permissions,retryKey]);
 return <div className="content dashboard-page">
  <div className="heading"><div><span className="eyebrow">OVERVIEW</span><h1>{timeZone ? `Good ${greeting(timeZone)}` : "Welcome"}, {user.username||"Administrator"}</h1><p>Here’s what’s happening in your school workspace.</p></div><div className="date-chip"><CalendarDays size={16}/>{timeZone ? <time dateTime={timestamp}>{formatSchoolTimestamp(timestamp,timeZone)}</time> : <span>School timezone not configured</span>}</div></div>
  {loading?<div aria-label="Loading dashboard overview" aria-live="polite"><DashboardSkeleton/></div>:<>
   {metrics.length>0?<section className="stats" aria-label="School overview metrics">{metrics.map(m=><article className="stat" key={m.label}><div className="stat-top"><span>{m.label}</span><span className={"stat-icon "+m.tone} aria-hidden="true"><m.icon size={18}/></span></div><strong>{m.value}</strong><small>{m.note}</small></article>)}</section>:errors.length===0?<section className="dashboard-empty panel" role="status"><CircleHelp size={22}/><div><h2>No overview metrics available</h2><p>Your account does not currently have permission to view dashboard totals. Use the navigation to open the areas available to your role.</p></div></section>:null}
   {errors.length>0&&<div className="dashboard-feedback" role="alert" aria-live="assertive"><div className="dashboard-feedback-copy"><CircleHelp size={18} aria-hidden="true"/><div><strong>Some dashboard information could not be loaded.</strong><ul>{errors.map(error=><li key={error}>{error}</li>)}</ul></div></div><button className="dashboard-retry" type="button" onClick={()=>setRetryKey(value=>value+1)}><RefreshCw size={15} aria-hidden="true"/> Retry</button></div>}
   <section className="welcome"><span className="eyebrow">YOUR WORKSPACE</span><h2>Everything starts with a clear picture.</h2><p>Use the navigation to manage the school areas your account is permitted to access. The API checks authorization again for every operation.</p><div className="welcome-icon" aria-hidden="true"><GraduationCap size={48}/></div></section>
   <section className="dashboard-workspaces" aria-labelledby="dashboard-workspaces-title">
    <div><span className="eyebrow">AVAILABLE TO YOU</span><h2 id="dashboard-workspaces-title">Go to a workspace</h2><p>These areas are available with your current account permissions.</p></div>
    {availablePages.filter(item=>item.page!=="dashboard"&&item.page!=="settings").length>0?<div className="dashboard-workspace-links">{availablePages.filter(item=>item.page!=="dashboard"&&item.page!=="settings").map(item=><button className="text-button" type="button" key={item.page} onClick={()=>onNavigate(item.page)}>{item.label}<span aria-hidden="true"> →</span></button>)}</div>:<p>No additional workspaces are assigned to this account yet. Ask your school administrator to review your role and access.</p>}
   </section>
  </>}
 </div>;
}
function AcademicsPage({permissions}:{permissions:string[]}){return <Suspense fallback={<PageSkeleton page="academics"/>}><AcademicStructurePage permissions={permissions}/></Suspense>;}
function PasswordChange({onDone,principalType}:{onDone:()=>void;principalType:"staff"|"platform_admin"}){const [current,setCurrent]=useState(""),[next,setNext]=useState(""),[error,setError]=useState(""),[busy,setBusy]=useState(false),[fieldErrors,setFieldErrors]=useState<Record<string,string>>({});async function submit(e:FormEvent){e.preventDefault();const errors:Record<string,string>={};if(!current)errors.current="Enter your current password.";if(next.length<12)errors.next="New password must contain at least 12 characters.";else if(next===current)errors.next="New password must be different from your current password.";setFieldErrors(errors);if(Object.keys(errors).length)return;setBusy(true);setError("");try{await api(principalType==="platform_admin"?"/auth/platform-admin/password/change":"/auth/password/change",{method:"POST",body:JSON.stringify({current_password:current,new_password:next})});onDone();}catch(x){if(x instanceof ApiError&&Object.keys(x.fieldErrors).length){const mapped:Record<string,string>={};if(x.fieldErrors.current_password)mapped.current=x.fieldErrors.current_password;if(x.fieldErrors.new_password)mapped.next=x.fieldErrors.new_password;setFieldErrors(current=>({...current,...mapped}));setError(mapped.current||mapped.next?"":"Password update failed.");}else{const message=x instanceof Error?x.message:"Password update failed.";setError(message);setFieldErrors(current=>({...current,next:message}));}}finally{setBusy(false);}}return <div className="content"><div className="heading"><div><span className="eyebrow">ACCOUNT SECURITY</span><h1>Update your password</h1><p>Your administrator issued a temporary password. Change it to continue.</p></div></div><section className="form-panel"><form onSubmit={submit} noValidate><label>Current password<input type="password" autoComplete="current-password" value={current} aria-invalid={Boolean(fieldErrors.current)} aria-describedby={fieldErrors.current?"password-current-error":undefined} onChange={e=>{setCurrent(e.target.value);setFieldErrors(current=>({...current,current:""}));}} placeholder="Enter your current password" required/>{fieldErrors.current&&<small className="app-field-error" id="password-current-error" role="alert">{fieldErrors.current}</small>}</label><label>New password<input type="password" autoComplete="new-password" minLength={12} value={next} aria-invalid={Boolean(fieldErrors.next)} aria-describedby={fieldErrors.next?"password-next-error":"password-next-help"} onChange={e=>{setNext(e.target.value);setFieldErrors(current=>({...current,next:""}));}} placeholder="Enter a new password (12+ characters)" required/><small id="password-next-help">Use at least 12 characters. The server also checks password safety and compromised-password status.</small>{fieldErrors.next&&<small className="app-field-error" id="password-next-error" role="alert">{fieldErrors.next}</small>}</label>{error&&<div className="alert error" role="alert">{error}</div>}<button className="primary" disabled={busy}>{busy?"Updating…":"Update password"}</button></form></section></div>;}
export default function App(){
 const [user,setUser]=useState<AuthUser|null>(null),[page,setPage]=useState<Page>(pageFromLocation),[loading,setLoading]=useState(true),[mobile,setMobile]=useState(false),[message,setMessage]=useState(""),[sessionError,setSessionError]=useState("");
 useEffect(()=>{const onPopState=()=>setPage(pageFromLocation());window.addEventListener("popstate",onPopState);return()=>window.removeEventListener("popstate",onPopState);},[]);
 function navigatePage(nextPage:Page){window.history.pushState({}, "", pagePath(nextPage));setPage(nextPage);setMobile(false);}
 useEffect(()=>{
  let alive=true;
  const onSessionEnded=()=>{window.history.replaceState({}, "", "/");queryClient.clear();setUser(null);setPage("dashboard");setMessage("You have been signed out. Please sign in again.");};
  const onSessionChanged=()=>{
   window.history.replaceState({}, "", "/");queryClient.clear();setUser(null);setPage("dashboard");setSessionError("");setMessage("Your account changed in another tab. Updating this workspace…");setLoading(true);
   restoreSession().then(restored=>restored?getMe():null).then(x=>{if(alive){setUser(x);setMessage(x?"":"You have been signed out. Please sign in again.");}})
    .catch(()=>{if(alive)setSessionError("We couldn’t verify your sign-in. Check your internet connection and try again.");})
    .finally(()=>{if(alive)setLoading(false);});
  };
  window.addEventListener("sms:session-ended",onSessionEnded);
  window.addEventListener("sms:session-changed",onSessionChanged);
  restoreSession().then(restored=>restored?getMe():null).then(x=>{if(alive)setUser(x);})
   .catch(()=>{if(alive)setSessionError("We couldn’t verify your sign-in. Check your internet connection and try again.");})
   .finally(()=>{if(alive)setLoading(false);});
  return()=>{alive=false;window.removeEventListener("sms:session-ended",onSessionEnded);window.removeEventListener("sms:session-changed",onSessionChanged);};
 },[]);
 const nav=useMemo(()=>{
  const hasStaffManagementAccess = user?.permissions.some(permission =>
   ["users.read","users.create","staff.attendance.read","staff.leave.read","staff.holidays.read","staff.holidays.manage","staff.substitutions.read","teacher_assignments.read","class_incharge_assignments.read"].includes(permission)
  ) ?? false;
  const staffPageLabel = hasStaffManagementAccess ? "Staff" : "My Workload";
  const staffPageIcon = hasStaffManagementAccess ? Users : CalendarClock;
  const all:[Page,string,LucideIcon,string?][]=[["dashboard","Dashboard",LayoutDashboard],["platform-admin","Platform Admin",Building2],["staff",staffPageLabel,staffPageIcon,"users.read|users.create|staff.attendance.read|staff.leave.read|staff.holidays.read|staff.holidays.manage|staff.substitutions.read|teacher_assignments.read|class_incharge_assignments.read|timetable.read"],["roles","Roles & permissions",ShieldCheck,"roles.read"],["academics","Academics",BookOpen,"classes.read|academic_years.read|subjects.read|teacher_assignments.read|class_incharge_assignments.read"],["students","Students",GraduationCap,"students.read_sensitive|students.read_basic"],["attendance","Attendance",CalendarDays,"attendance.read"],["timetable","Timetable",CalendarClock,"timetable.read"],["settings","Settings",Settings]];
  if(!user)return [];
  if(user.principal_type==="platform_admin"){
   const canOpenPlatformAdmin=user.permissions.includes("platform.admins.manage")||user.permissions.includes("platform.audit.read")||(user.permissions.includes("platform.permissions.delegate")&&user.permissions.includes("platform.schools.read"))||(user.permissions.includes("platform.schools.create")&&user.permissions.includes("platform.school_admins.create"));
   return all.filter(item=>item[0]==="dashboard"||item[0]==="settings"||(item[0]==="platform-admin"&&canOpenPlatformAdmin));
  }
  return all.filter(item=>item[0]!=="platform-admin"&&(!item[3]||item[3].split("|").some(permission=>user.permissions.includes(permission))));
 },[user]);
 async function signOut(){try{await logout();window.history.replaceState({}, "", "/");queryClient.clear();setUser(null);setPage("dashboard");}catch{setMessage("We couldn’t complete sign out. Check your connection and try again.");}}
 if(loading)return <WorkspaceLoadingShell page={page}/>;
 if(sessionError)return <main className="content"><section className="panel"><h1>Connection unavailable</h1><p>{sessionError}</p><button className="primary" onClick={()=>window.location.reload()}>Try again</button></section></main>;
 if(!user)return <><Login onDone={authenticatedUser=>{setUser(authenticatedUser);setMessage("");setSessionError("");}}/>{message&&<div className="toast">{message}</div>}</>;
 const platform=user.principal_type==="platform_admin";
 return <SchoolTimezoneProvider schoolId={user.principal_type === "staff" ? user.school_id ?? null : null} timeZone={user.principal_type === "staff" && user.school_timezone_configured ? user.school_timezone ?? null : null} configured={user.principal_type === "staff" && user.school_timezone_configured === true}><div className="shell"><aside id="workspace-sidebar" className={"sidebar "+(mobile?"open":"")}><div className="side-brand"><div className="brand-mark"><GraduationCap size={24}/></div><div><b>SchoolDesk</b><small>Management workspace</small></div><button className="mobile-close" type="button" aria-label="Close navigation" onClick={()=>setMobile(false)}><X size={18}/></button></div><span className="side-label">WORKSPACE</span><nav aria-label="Main navigation">{nav.map(([key,label,Icon])=><button key={key} type="button" className={"nav-item "+(page===key?"active":"")} aria-label={label} data-tooltip={label} data-tooltip-placement="right" aria-current={page===key?"page":undefined} onClick={()=>navigatePage(key)}><Icon size={18} aria-hidden="true"/><span className="nav-item-label">{label}</span></button>)}</nav><div className="side-bottom"><div className="help"><CircleHelp size={16}/><span>Help & support</span></div><div className="user-mini"><span className="avatar">{(user.username||"A").slice(0,1).toUpperCase()}</span><div><b>{user.username||"Platform Admin"}</b><small>{platform?"Platform Administrator":"School staff"}</small></div></div></div></aside>{mobile&&<button className="scrim" type="button" aria-label="Close navigation menu" onClick={()=>setMobile(false)}/>}<main className="main"><header className="topbar"><button className="mobile-menu" type="button" aria-label="Open navigation" aria-controls="workspace-sidebar" aria-expanded={mobile} onClick={()=>setMobile(true)}><Menu size={19}/></button><div className="top-right"><ThemeToggle/><button onClick={()=>void signOut()}><LogOut size={16}/> Sign out</button></div></header>{message&&<div className="notice"><CircleHelp size={17}/><span>{message}</span></div>}{user.must_change_password?<PasswordChange principalType={user.principal_type} onDone={()=>{window.history.replaceState({}, "", "/");clearLocalSession();queryClient.clear();setUser(null);setMessage("Password changed. Sign in again with your new password.");}}/>:page==="platform-admin"?<Suspense fallback={<PageSkeleton page={page}/>}><PlatformAdminPage permissions={user.permissions}/></Suspense>:page==="staff"?<Suspense fallback={<PageSkeleton page={page}/>}><StaffManagementPage permissions={user.permissions}/></Suspense>:page==="roles"?<Suspense fallback={<PageSkeleton page={page}/>}><RoleManagementPage permissions={user.permissions}/></Suspense>:page==="academics"?<AcademicsPage permissions={user.permissions}/>:page==="students"?<Suspense fallback={<PageSkeleton page={page}/>}><StudentManagementPage permissions={user.permissions}/></Suspense>:page==="attendance"?<Suspense fallback={<PageSkeleton page={page}/>}><AttendanceManagementPage permissions={user.permissions}/></Suspense>:page==="timetable"?<Suspense fallback={<PageSkeleton page={page}/>}><TimetableManagementPage permissions={user.permissions}/></Suspense>:page==="settings"?<Suspense fallback={<PageSkeleton page={page}/>}><SettingsPage/></Suspense>:<Dashboard user={user} availablePages={nav.map(([key,label])=>({page:key,label}))} onNavigate={navigatePage}/>}<footer>SchoolDesk · Phase 1 <span>Server-enforced access control</span></footer></main></div></SchoolTimezoneProvider>;
}