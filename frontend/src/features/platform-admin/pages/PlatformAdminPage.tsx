import { useEffect, useState, type FormEvent } from "react";
import { notifyToast } from "../../../shared/notifications";
import { Building2, Eye, EyeOff, KeyRound, ShieldCheck, UserPlus, Users } from "lucide-react";
import {
  useCreatePlatformAdminMutation,
  useDeactivatePlatformAdminMutation,
  useOnboardSchoolMutation,
  usePlatformAdminsQuery,
  usePlatformSchoolsQuery,
  useDelegableSchoolPermissionsQuery,
  usePlatformSchoolDelegationsQuery,
  useGrantPlatformSchoolPermissionDelegationMutation,
  useRevokePlatformSchoolPermissionDelegationMutation,
  usePlatformAuditEventsQuery,
} from "../queries";
import { Modal } from "../../../shared/components/Modal";
import { SchoolTimezoneManagement } from "./SchoolTimezoneManagement";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { ApiError } from "../../../lib/api";
import "./PlatformAdminPage.css";

type Props = { permissions: string[] };

type IntlWithTimeZoneList = typeof Intl & {
  supportedValuesOf?: (key: "timeZone") => string[];
};

// Use the browser's IANA timezone database instead of maintaining a stale
// hand-written list. The saved value remains the exact IANA identifier.
const IANA_TIME_ZONE_IDS = (() => {
  const supportedValuesOf = (Intl as IntlWithTimeZoneList).supportedValuesOf;
  if (typeof supportedValuesOf !== "function") return [];
  return supportedValuesOf.call(Intl, "timeZone").filter(zone => zone !== "UTC").sort();
})();

function timeZoneOffsetLabel(timeZone: string): string {
  try {
    const offset = new Intl.DateTimeFormat("en", {
      timeZone,
      timeZoneName: "shortOffset",
    }).formatToParts(new Date()).find(part => part.type === "timeZoneName")?.value;
    return offset ? `${timeZone} (${offset})` : timeZone;
  } catch {
    return timeZone;
  }
}

export function PlatformAdminPage({ permissions }: Props) {
  const canManageAdmins = permissions.includes("platform.admins.manage");
  const canOnboardSchool = permissions.includes("platform.schools.create") &&
    permissions.includes("platform.school_admins.create");
  const canDelegate = permissions.includes("platform.permissions.delegate") && permissions.includes("platform.schools.read");
  const canManageSchoolTimezones = permissions.includes("platform.schools.update") && permissions.includes("platform.schools.read");
  const canReadAudit = permissions.includes("platform.audit.read");
  const firstTab = canManageAdmins ? "admins" : canOnboardSchool ? "school" : canManageSchoolTimezones ? "timezones" : canDelegate ? "delegations" : "audit";
  const [activeTab, setActiveTab] = useState<"admins" | "school" | "timezones" | "delegations" | "audit">(firstTab);
  const [auditOffset, setAuditOffset] = useState(0);
  const [feedback, setFeedback] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const [showAdminPassword, setShowAdminPassword] = useState(false);
  const [showSchoolAdminPassword, setShowSchoolAdminPassword] = useState(false);
  const [adminDialogOpen, setAdminDialogOpen] = useState(false);
  const [schoolDialogOpen, setSchoolDialogOpen] = useState(false);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [adminToDeactivate, setAdminToDeactivate] = useState<{ principalID: number; email: string } | null>(null);
  const [deactivateError, setDeactivateError] = useState("");
  const [delegationToRevoke, setDelegationToRevoke] = useState<{ id: number; permissionKey: string; schoolID: number } | null>(null);
  const [revokeError, setRevokeError] = useState("");
  const [selectedSchoolID, setSelectedSchoolID] = useState<number | null>(null);
  const [selectedPermission, setSelectedPermission] = useState("");
  const [canAssignToRoles, setCanAssignToRoles] = useState(true);
  const [canOverrideUsers, setCanOverrideUsers] = useState(false);

  const schoolsQuery = usePlatformSchoolsQuery(canDelegate || canManageSchoolTimezones);
  const permissionQuery = useDelegableSchoolPermissionsQuery(canDelegate);
  const delegationsQuery = usePlatformSchoolDelegationsQuery(selectedSchoolID, canDelegate);
  const auditQuery = usePlatformAuditEventsQuery(canReadAudit && activeTab === "audit", auditOffset);
  const grantDelegation = useGrantPlatformSchoolPermissionDelegationMutation();
  const revokeDelegation = useRevokePlatformSchoolPermissionDelegationMutation();
  const delegablePermissions = (permissionQuery.data?.permissions ?? []).filter(item => item.is_delegable);
  const activeSchools = (schoolsQuery.data?.schools ?? []).filter(school => school.status === "active");

  useEffect(() => {
    if (!activeSchools.some(school => school.id === selectedSchoolID)) {
      setSelectedSchoolID(activeSchools[0]?.id ?? null);
    }
  }, [selectedSchoolID, activeSchools]);


  const adminsQuery = usePlatformAdminsQuery(canManageAdmins);
  const createAdmin = useCreatePlatformAdminMutation();
  const deactivateAdmin = useDeactivatePlatformAdminMutation();
  const onboardSchool = useOnboardSchoolMutation();

  async function submitAdmin(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    const email = String(form.get("email") ?? "").trim();
    const password = String(form.get("password") ?? "");
    const errors: Record<string, string> = {};
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) errors.email = "Enter a valid email address.";
    if (password.length < 12) errors.password = "Password must contain at least 12 characters.";
    setFieldErrors(errors);
    if (Object.keys(errors).length) return;
    setFeedback(null);
    try {
      const result = await createAdmin.mutateAsync({ email, password,
      });
      formElement.reset();
      setAdminDialogOpen(false);
      notifyToast("success", `Platform Admin ${result.admin.email} created. MFA enrollment is required at first sign-in.`);
      setFeedback(null);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to create Platform Admin.";
      if (error instanceof ApiError) {
        const mapped: Record<string, string> = {};
        for (const key of ["email", "password"]) {
          if (error.fieldErrors[key]) mapped[key] = error.fieldErrors[key];
        }
        if (Object.keys(mapped).length) setFieldErrors(current => ({ ...current, ...mapped }));
      }
      notifyToast("error", message);
      setFeedback({ kind: "error", message });
    }
  }

  async function submitSchool(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    const name = String(form.get("name") ?? "").trim();
    const code = String(form.get("code") ?? "").trim();
    const username = String(form.get("school_admin_username") ?? "").trim();
    const password = String(form.get("school_admin_initial_password") ?? "");
    const timezone = String(form.get("timezone") ?? "");
    const errors: Record<string, string> = {};
    if (Array.from(name).length < 2 || Array.from(name).length > 150) errors.name = "School name must contain 2–150 characters.";
    if (!/^[A-Za-z0-9][A-Za-z0-9_-]{1,49}$/.test(code)) errors.code = "Use 2–50 letters, numbers, underscores or hyphens; start with a letter or number.";
    if (!/^[A-Za-z0-9][A-Za-z0-9._-]{2,31}$/.test(username)) errors.school_admin_username = "Use 3–32 letters, numbers, dots, underscores or hyphens.";
    if (password.length < 12) errors.school_admin_initial_password = "Password must contain at least 12 characters.";
    if (!timezone || timezone !== timezone.trim() || !IANA_TIME_ZONE_IDS.includes(timezone)) errors.timezone = "Choose a supported IANA timezone from the searchable list.";
    setFieldErrors(errors);
    if (Object.keys(errors).length) return;
    setFeedback(null);
    try {
      const result = await onboardSchool.mutateAsync({
        name, code, school_admin_username: username,
        school_admin_initial_password: password, timezone,
      });
      formElement.reset();
      setSchoolDialogOpen(false);
      notifyToast("success", `School ${result.school.name} (${result.school.code}) created. School Admin username: ${result.school_admin.username}. They must change the initial password after sign-in.`);
      setFeedback(null);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to onboard school.";
      if (error instanceof ApiError) {
        const mapped: Record<string, string> = {};
        for (const key of ["name", "code", "school_admin_username", "school_admin_initial_password", "timezone"]) {
          if (error.fieldErrors[key]) mapped[key] = error.fieldErrors[key];
        }
        if (Object.keys(mapped).length) setFieldErrors(current => ({ ...current, ...mapped }));
      }
      notifyToast("error", message);
      setFeedback({ kind: "error", message });
    }
  }

  async function grantPermission(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const errors: Record<string, string> = {};
    if (selectedSchoolID === null) errors.school = "Choose a school.";
    if (!selectedPermission) errors.permission_key = "Choose a permission to delegate.";
    if (!canAssignToRoles && !canOverrideUsers) errors.capabilities = "Select at least one delegation capability.";
    setFieldErrors(current => ({ ...current, ...errors, permission_key: errors.permission_key ?? "", capabilities: errors.capabilities ?? "" }));
    if (Object.keys(errors).length) {
      setFeedback({ kind: "error", message: "Review the delegation details that need attention." });
      return;
    }
    if (selectedSchoolID === null) return;
    setFeedback(null);
    try {
      await grantDelegation.mutateAsync({
        schoolID: selectedSchoolID,
        permission_key: selectedPermission,
        can_assign_to_roles: canAssignToRoles,
        can_override_users: canOverrideUsers,
      });
      setSelectedPermission("");
      setFieldErrors(current => ({ ...current, permission_key: "", capabilities: "" }));
      notifyToast("success", "Permission delegated to the selected school.");
      setFeedback(null);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to delegate permission.";
      if (error instanceof ApiError) {
        const mapped: Record<string, string> = {};
        if (error.fieldErrors.permission_key) mapped.permission_key = error.fieldErrors.permission_key;
        if (error.fieldErrors.can_assign_to_roles || error.fieldErrors.can_override_users) {
          mapped.capabilities = error.fieldErrors.can_assign_to_roles || error.fieldErrors.can_override_users;
        }
        if (Object.keys(mapped).length) setFieldErrors(current => ({ ...current, ...mapped }));
      }
      notifyToast("error", message);
      setFeedback({ kind: "error", message });
    }
  }

  function revokePermission(delegationID: number, permissionKey: string) {
    if (selectedSchoolID === null) return;
    setRevokeError("");
    setDelegationToRevoke({ id: delegationID, permissionKey, schoolID: selectedSchoolID });
  }
  async function confirmRevokePermission() {
    if (!delegationToRevoke) return;
    const target = delegationToRevoke;
    setRevokeError("");
    setFeedback(null);
    try {
      await revokeDelegation.mutateAsync({ delegationID: target.id, schoolID: target.schoolID });
      setDelegationToRevoke(null);
      notifyToast("success", `${target.permissionKey} delegation revoked.`);
      setFeedback(null);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to revoke permission.";
      notifyToast("error", message);
      setRevokeError(message);
      setFeedback({ kind: "error", message });
    }
  }

  function deactivate(principalID: number, email: string) { setDeactivateError(""); setAdminToDeactivate({ principalID, email }); }
  async function confirmDeactivate() {
    if (!adminToDeactivate) return;
    const target = adminToDeactivate;
    setDeactivateError("");
    setFeedback(null);
    try {
      await deactivateAdmin.mutateAsync(target.principalID);
      setAdminToDeactivate(null);
      notifyToast("success", `${target.email} was deactivated and their active sessions were revoked.`);
      setFeedback(null);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to deactivate Platform Admin. Please try again.";
      notifyToast("error", message);
      setDeactivateError(message);
    }
  }

  return (
    <div className="content platform-admin-page">
      <div className="heading">
        <div>
          <span className="eyebrow">GLOBAL OPERATIONS</span>
          <h1>Platform administration</h1>
          <p>Manage platform administrator access and onboard schools.</p>
        </div>
        <span className="platform-secure"><ShieldCheck size={16} /> MFA-protected operations</span>
      </div>

      <div className="platform-tabs" role="tablist" aria-label="Platform administration sections">
        {canManageAdmins && <button type="button" role="tab" aria-selected={activeTab === "admins"} className={activeTab === "admins" ? "selected" : ""} onClick={() => { setActiveTab("admins"); setFeedback(null); }}><Users size={16}/> Platform Admins</button>}
        {canOnboardSchool && <button type="button" role="tab" aria-selected={activeTab === "school"} className={activeTab === "school" ? "selected" : ""} onClick={() => { setActiveTab("school"); setFeedback(null); }}><Building2 size={16}/> Onboard school</button>}
        {canManageSchoolTimezones && <button type="button" role="tab" aria-selected={activeTab === "timezones"} className={activeTab === "timezones" ? "selected" : ""} onClick={() => { setActiveTab("timezones"); setFeedback(null); void schoolsQuery.refetch(); }}><Building2 size={16}/> School timezones</button>}
        {canDelegate && <button type="button" role="tab" aria-selected={activeTab === "delegations"} className={activeTab === "delegations" ? "selected" : ""} onClick={() => { setActiveTab("delegations"); setFeedback(null); void schoolsQuery.refetch(); void permissionQuery.refetch(); }}><KeyRound size={16}/> School permissions</button>}
        {canReadAudit && <button type="button" role="tab" aria-selected={activeTab === "audit"} className={activeTab === "audit" ? "selected" : ""} onClick={() => { setActiveTab("audit"); setAuditOffset(0); setFeedback(null); }}><ShieldCheck size={16}/> Audit history</button>}

      </div>

      {feedback && ((!adminDialogOpen && !schoolDialogOpen) || feedback.kind === "success") && <div className={`platform-feedback ${feedback.kind}`} role="status">{feedback.message}</div>}

      {activeTab === "audit" && canReadAudit && (
        <section className="table-panel platform-audit-panel">
          <div className="toolbar"><div><h2>Platform audit history</h2><small>Recent global administration and permission events. School operational events are not shown here.</small></div><span className="platform-count">{auditQuery.data?.total ?? 0} events</span></div>
          {auditQuery.isPending ? <div className="table-message">Loading platform audit history…</div>
            : auditQuery.error ? <div className="table-message error-text">{auditQuery.error instanceof Error ? auditQuery.error.message : "Unable to load audit history."}<button className="platform-inline-button" onClick={() => void auditQuery.refetch()}>Retry</button></div>
            : auditQuery.data?.events.length ? <>
              <div className="table-scroll"><table><thead><tr><th>Date & time (UTC)</th><th>Actor</th><th>Action</th><th>Resource</th><th>School</th><th>Outcome</th><th>Timezone change details</th></tr></thead><tbody>
                {auditQuery.data.events.map(event => <tr key={event.id}>
                  <td>{new Intl.DateTimeFormat("en-IN", { dateStyle: "medium", timeStyle: "short", timeZone: "UTC" }).format(new Date(event.created_at))}</td>
                  <td>{event.actor_email ?? "System"}</td>
                  <td><b>{event.action}</b></td>
                  <td>{event.resource_type}{event.resource_id ? ` · #${event.resource_id}` : ""}</td>
                  <td>{event.school_name ? `${event.school_name}${event.school_code ? ` · ${event.school_code}` : ""}` : "Platform-wide"}</td>
                  <td><span className={`pill ${event.outcome === "success" ? "active" : "inactive"}`}>{event.outcome}</span></td>
                  <td>{event.timezone_change ? <><b>{event.timezone_change.previous_timezone ?? "Unresolved"} → {event.timezone_change.new_timezone}</b><small className="platform-subtext">{event.timezone_change.reason}</small></> : "—"}</td>
                </tr>)}
              </tbody></table></div>
              <div className="platform-audit-pagination"><span>Showing {auditOffset + 1}–{auditOffset + auditQuery.data.events.length} of {auditQuery.data.total}</span><div>
                <button type="button" className="platform-inline-button" disabled={auditOffset === 0 || auditQuery.isFetching} onClick={() => setAuditOffset(value => Math.max(0, value - 50))}>Previous</button>
                <button type="button" className="platform-inline-button" disabled={auditOffset + 50 >= auditQuery.data.total || auditQuery.isFetching} onClick={() => setAuditOffset(value => value + 50)}>Next</button>
              </div></div>
            </> : <div className="table-message">No platform audit events have been recorded yet.</div>}
        </section>
      )}

      {activeTab === "admins" && canManageAdmins && (
        <div className="platform-grid">
          <section className="table-panel">
            <div className="toolbar"><div><h2>Platform Admin accounts</h2><small>Global administrator access</small></div><span className="platform-count">{adminsQuery.data?.admins.length ?? 0} accounts</span></div>
            {adminsQuery.isPending ? <div className="table-message">Loading administrator accounts…</div>
              : adminsQuery.error ? <div className="table-message error-text">{adminsQuery.error instanceof Error ? adminsQuery.error.message : "Unable to load accounts."}<button className="platform-inline-button" onClick={() => void adminsQuery.refetch()}>Retry</button></div>
              : adminsQuery.data?.admins.length ? <div className="table-scroll"><table><thead><tr><th>Administrator</th><th>Status</th><th>MFA</th><th>Created</th><th>Action</th></tr></thead><tbody>{adminsQuery.data.admins.map(admin => <tr key={admin.principal_id}><td><b>{admin.email}</b><small className="platform-subtext">ID #{admin.principal_id}</small></td><td><span className={`pill ${admin.status === "active" ? "active" : "inactive"}`}>{admin.status}</span></td><td>{admin.mfa_enrolled ? "Enrolled" : "Pending"}</td><td>{new Intl.DateTimeFormat("en-IN", { dateStyle: "medium", timeZone: "UTC" }).format(new Date(admin.created_at))}</td><td>{admin.status === "active" ? <button className="platform-danger-button" disabled={deactivateAdmin.isPending} onClick={() => void deactivate(admin.principal_id, admin.email)}>Deactivate</button> : "—"}</td></tr>)}</tbody></table></div>
              : <div className="table-message">No Platform Admin accounts found.</div>}
          </section>

          <div className="platform-create-action"><p>Create an additional global administrator account. New accounts must enroll MFA on first sign-in.</p><button type="button" className="primary" onClick={() => {setFeedback(null);setFieldErrors({});setShowAdminPassword(false);setAdminDialogOpen(true);}}><UserPlus size={16}/> Create Platform Admin</button></div>
        </div>
      )}

      {activeTab === "delegations" && canDelegate && (
        <div className="platform-delegations">
          <section className="form-panel platform-form-panel">
            <div className="platform-form-title"><KeyRound size={19}/><div><h2>Delegate school permissions</h2><p>Only delegable permissions can be granted. Choose what the School Admin may assign to custom roles or individual staff.</p></div></div>
            {schoolsQuery.isPending ? <div className="table-message">Loading schools…</div>
              : schoolsQuery.error ? <div className="table-message error-text">{schoolsQuery.error instanceof Error ? schoolsQuery.error.message : "Unable to load schools."}<button className="platform-inline-button" onClick={() => void schoolsQuery.refetch()}>Retry</button></div>
              : !activeSchools.length ? <div className="table-message">No active schools are available for permission delegation.</div>
              : <>
                <label className="platform-select-label"><FieldLabel label="School" status="none"/>
                  <select value={selectedSchoolID ?? ""} aria-invalid={Boolean(fieldErrors.school)} aria-describedby={fieldErrors.school?"delegation-school-error":undefined} onChange={event => { setSelectedSchoolID(Number(event.target.value) || null); setFieldErrors(current=>({...current,school:""})); setFeedback(null); }}>
                    {activeSchools.map(school => <option key={school.id} value={school.id}>{school.name} · {school.code} · {school.status}</option>)}
                  </select>
                  {fieldErrors.school&&<small className="app-field-error" id="delegation-school-error" role="alert">{fieldErrors.school}</small>}
                </label>
                {permissionQuery.isPending ? <div className="table-message">Loading delegable permissions…</div>
                  : permissionQuery.error ? <div className="table-message error-text">{permissionQuery.error instanceof Error ? permissionQuery.error.message : "Unable to load permission catalogue."}<button className="platform-inline-button" onClick={() => void permissionQuery.refetch()}>Retry</button></div>
                  : delegablePermissions.length === 0 ? <div className="table-message">No active school permissions are currently marked as delegable.</div> : <form onSubmit={grantPermission} noValidate>
                  <label htmlFor="delegation-permission-select"><FieldLabel label="Permission" required/>
                    <select id="delegation-permission-select" value={selectedPermission} aria-invalid={Boolean(fieldErrors.permission_key)} aria-describedby={fieldErrors.permission_key?"delegation-permission-error":undefined} onChange={event => {setSelectedPermission(event.target.value);setFieldErrors(current=>({...current,permission_key:""}));setFeedback(null);}} required>
                      <option value="">Select a delegable permission</option>
                      {delegablePermissions.map(permission => <option key={permission.permission_key} value={permission.permission_key}>{permission.permission_key}</option>)}
                    </select>
                    {fieldErrors.permission_key && <small className="app-field-error" id="delegation-permission-error" role="alert">{fieldErrors.permission_key}</small>}
                  </label>
                  {selectedPermission && <p className="platform-permission-description">{delegablePermissions.find(item => item.permission_key === selectedPermission)?.description}</p>}
                  <div className="platform-delegation-options">
                    <label><input type="checkbox" checked={canAssignToRoles} aria-invalid={Boolean(fieldErrors.capabilities)} aria-describedby={fieldErrors.capabilities?"delegation-capabilities-error":undefined} onChange={event => {setCanAssignToRoles(event.target.checked);setFieldErrors(current=>({...current,capabilities:""}));setFeedback(null);}}/> School Admin can assign it to custom roles</label>
                    <label><input type="checkbox" checked={canOverrideUsers} aria-invalid={Boolean(fieldErrors.capabilities)} aria-describedby={fieldErrors.capabilities?"delegation-capabilities-error":undefined} onChange={event => {setCanOverrideUsers(event.target.checked);setFieldErrors(current=>({...current,capabilities:""}));setFeedback(null);}}/> School Admin can grant individual user overrides</label>
                  </div>
                  {fieldErrors.capabilities && <small className="app-field-error" id="delegation-capabilities-error" role="alert">{fieldErrors.capabilities}</small>}
                  <button className="primary" type="submit" disabled={grantDelegation.isPending || !selectedPermission || (!canAssignToRoles && !canOverrideUsers)}>
                    {grantDelegation.isPending ? "Delegating…" : "Grant permission to school"}
                  </button>
                </form>}
              </>}
          </section>

          <section className="table-panel">
            <div className="toolbar"><div><h2>Active delegations</h2><small>{selectedSchoolID === null ? "Select a school to view its permissions" : "Permissions currently delegated to this school"}</small></div><span className="platform-count">{delegationsQuery.data?.delegations.length ?? 0} active</span></div>
            {selectedSchoolID === null ? <div className="table-message">Select a school to continue.</div>
              : delegationsQuery.isPending ? <div className="table-message">Loading delegated permissions…</div>
              : delegationsQuery.error ? <div className="table-message error-text">{delegationsQuery.error instanceof Error ? delegationsQuery.error.message : "Unable to load delegations."}<button className="platform-inline-button" onClick={() => void delegationsQuery.refetch()}>Retry</button></div>
              : delegationsQuery.data?.delegations.length ? <div className="platform-delegation-list">
                {delegationsQuery.data.delegations.map(item => <article className="platform-delegation-item" key={item.id}>
                  <div><b>{item.permission_key}</b><small>{item.can_assign_to_roles ? "Custom roles" : ""}{item.can_assign_to_roles && item.can_override_users ? " · " : ""}{item.can_override_users ? "Individual overrides" : ""}</small></div>
                  <button type="button" className="platform-danger-button" disabled={revokeDelegation.isPending} onClick={() => void revokePermission(item.id, item.permission_key)}>Revoke</button>
                </article>)}
              </div> : <div className="table-message">No active permission delegations for this school.</div>}
          </section>
        </div>
      )}

      {activeTab === "school" && canOnboardSchool && <section className="platform-create-action"><p>Create a school and its first School Admin account together.</p><button type="button" className="primary" onClick={() => {setFeedback(null);setFieldErrors({});setShowSchoolAdminPassword(false);setSchoolDialogOpen(true);}}><Building2 size={16}/> Onboard a new school</button></section>}
      {activeTab === "timezones" && canManageSchoolTimezones && <SchoolTimezoneManagement schools={schoolsQuery.data?.schools ?? []} isLoading={schoolsQuery.isPending} error={schoolsQuery.error} onRetry={() => void schoolsQuery.refetch()} />}
      <Modal open={adminDialogOpen} title="Create Platform Admin" description="The new administrator must enroll multi-factor authentication on first sign-in." onClose={() => setAdminDialogOpen(false)} closeDisabled={createAdmin.isPending}>
        {feedback?.kind === "error" && <p className="platform-feedback error" role="alert">{feedback.message}</p>}
        <form onSubmit={submitAdmin} noValidate>
          <label><FieldLabel label="Email address" required/><input name="email" type="email" autoComplete="email" placeholder="e.g. admin@school.com" maxLength={254} required aria-invalid={Boolean(fieldErrors.email)} aria-describedby={fieldErrors.email?"platform-email-error":undefined} onChange={()=>setFieldErrors(current=>({...current,email:""}))}/>{fieldErrors.email && <small className="app-field-error" id="platform-email-error" role="alert">{fieldErrors.email}</small>}</label>
          <label><FieldLabel label="Initial password" required/><div className="password-input-wrap"><input name="password" type={showAdminPassword ? "text" : "password"} placeholder="Enter a strong password (12+ characters)" autoComplete="new-password" minLength={12} required aria-invalid={Boolean(fieldErrors.password)} aria-describedby={fieldErrors.password?"platform-password-error":"platform-password-help"} onChange={()=>setFieldErrors(current=>({...current,password:""}))}/><button className="password-visibility" type="button" aria-label={showAdminPassword ? "Hide initial password" : "Show initial password"} aria-pressed={showAdminPassword} onClick={() => setShowAdminPassword(value => !value)}>{showAdminPassword ? <EyeOff size={17} /> : <Eye size={17} />}</button></div><small id="platform-password-help">At least 12 characters. The server also checks password safety.</small>{fieldErrors.password && <small className="app-field-error" id="platform-password-error" role="alert">{fieldErrors.password}</small>}</label>
          <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={() => setAdminDialogOpen(false)} disabled={createAdmin.isPending}>Cancel</button><button className="primary" type="submit" disabled={createAdmin.isPending}>{createAdmin.isPending ? "Creating account…" : "Create Platform Admin"}</button></div>
        </form>
      </Modal>
      <Modal open={schoolDialogOpen} title="Onboard a new school" description="Create the school and its first School Admin account together. The admin must change the initial password after signing in." onClose={() => setSchoolDialogOpen(false)} closeDisabled={onboardSchool.isPending}>
        {feedback?.kind === "error" && <p className="platform-feedback error" role="alert">{feedback.message}</p>}
        <form onSubmit={submitSchool} noValidate>
          <label><FieldLabel label="School name" required/><input name="name" autoComplete="organization" placeholder="e.g. Sunrise Public School" minLength={2} maxLength={150} required aria-invalid={Boolean(fieldErrors.name)} aria-describedby={fieldErrors.name?"school-name-error":undefined} onChange={()=>setFieldErrors(current=>({...current,name:""}))}/>{fieldErrors.name && <small className="app-field-error" id="school-name-error" role="alert">{fieldErrors.name}</small>}</label>
          <label><FieldLabel label="School code" required/><input name="code" autoCapitalize="characters" placeholder="e.g. SUNRISE01" minLength={2} maxLength={50} pattern="[A-Za-z0-9][A-Za-z0-9_-]{1,49}" required aria-invalid={Boolean(fieldErrors.code)} aria-describedby={fieldErrors.code?"school-code-error":undefined} onChange={()=>setFieldErrors(current=>({...current,code:""}))}/><small>Use 2–50 letters, numbers, underscores or hyphens; start with a letter or number.</small>{fieldErrors.code && <small className="app-field-error" id="school-code-error" role="alert">{fieldErrors.code}</small>}</label>
          <label><FieldLabel label="School timezone" required/><input name="timezone" list="school-iana-timezones" autoCapitalize="none" autoComplete="off" spellCheck={false} placeholder="Search city or IANA zone (e.g. Kolkata)" required aria-invalid={Boolean(fieldErrors.timezone)} aria-describedby={fieldErrors.timezone?"school-timezone-error":"school-timezone-help"} onChange={()=>setFieldErrors(current=>({...current,timezone:""}))}/><datalist id="school-iana-timezones">{IANA_TIME_ZONE_IDS.map(zone => <option key={zone} value={zone} label={timeZoneOffsetLabel(zone)}/>)}</datalist><small id="school-timezone-help">{IANA_TIME_ZONE_IDS.length ? `Search ${IANA_TIME_ZONE_IDS.length} supported IANA timezone identifiers. The current UTC offset is shown; it can change with daylight saving time.` : "Your browser cannot provide the IANA timezone list. Update the browser before creating a school."} The school timezone is never inferred from the user’s device or location.</small>{fieldErrors.timezone && <small className="app-field-error" id="school-timezone-error" role="alert">{fieldErrors.timezone}</small>}</label>
          <label><FieldLabel label="School Admin username" required/><input name="school_admin_username" autoComplete="username" placeholder="e.g. schooladmin" autoCapitalize="none" minLength={3} maxLength={32} pattern="[A-Za-z0-9][A-Za-z0-9._-]{2,31}" required aria-invalid={Boolean(fieldErrors.school_admin_username)} aria-describedby={fieldErrors.school_admin_username?"school-admin-username-error":undefined} onChange={()=>setFieldErrors(current=>({...current,school_admin_username:""}))}/><small>Use 3–32 letters, numbers, dots, underscores or hyphens.</small>{fieldErrors.school_admin_username && <small className="app-field-error" id="school-admin-username-error" role="alert">{fieldErrors.school_admin_username}</small>}</label>
          <label><FieldLabel label="Initial password" required/><div className="password-input-wrap"><input name="school_admin_initial_password" type={showSchoolAdminPassword ? "text" : "password"} placeholder="Set an initial password (12+ characters)" autoComplete="new-password" minLength={12} required aria-invalid={Boolean(fieldErrors.school_admin_initial_password)} aria-describedby={fieldErrors.school_admin_initial_password?"school-admin-password-error":"school-admin-password-help"} onChange={()=>setFieldErrors(current=>({...current,school_admin_initial_password:""}))}/><button className="password-visibility" type="button" aria-label={showSchoolAdminPassword ? "Hide initial password" : "Show initial password"} aria-pressed={showSchoolAdminPassword} onClick={() => setShowSchoolAdminPassword(value => !value)}>{showSchoolAdminPassword ? <EyeOff size={17} /> : <Eye size={17} />}</button></div><small id="school-admin-password-help">At least 12 characters. The School Admin must change it after signing in.</small>{fieldErrors.school_admin_initial_password && <small className="app-field-error" id="school-admin-password-error" role="alert">{fieldErrors.school_admin_initial_password}</small>}</label>
          <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={() => setSchoolDialogOpen(false)} disabled={onboardSchool.isPending}>Cancel</button><button className="primary" type="submit" disabled={onboardSchool.isPending}>{onboardSchool.isPending ? "Creating school…" : "Create school and School Admin"}</button></div>
        </form>
      </Modal>
      <ConfirmDialog open={Boolean(adminToDeactivate)} title="Deactivate Platform Admin?" description={adminToDeactivate ? `Deactivate ${adminToDeactivate.email}? Their active sessions will be revoked and they will no longer be able to access platform administration.` : ""} confirmLabel="Deactivate account" pending={deactivateAdmin.isPending} error={deactivateError || undefined} onCancel={() => {setAdminToDeactivate(null);setDeactivateError("");}} onConfirm={() => void confirmDeactivate()}/>
      <ConfirmDialog open={delegationToRevoke !== null} title="Revoke school permission?" description={delegationToRevoke ? `Revoke ${delegationToRevoke.permissionKey} from this school? Existing role grants and user overrides tied to this delegation will stop authorizing access.` : ""} confirmLabel="Revoke permission" pending={revokeDelegation.isPending} error={revokeError || undefined} onCancel={() => { setDelegationToRevoke(null); setRevokeError(""); }} onConfirm={() => void confirmRevokePermission()}/>
    </div>
  );
}
