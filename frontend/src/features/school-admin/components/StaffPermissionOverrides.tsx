import { useMemo, useRef, useState, type FormEvent } from "react";
import "./StaffPermissionOverrides.css";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { LockKeyhole, Trash2 } from "lucide-react";
import { notifyToast } from "../../../shared/notifications";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { Select } from "../../../shared/components/Select";
import {
  deleteStaffPermissionOverride, getSchoolPermissionDelegations, getSchoolPermissions,
  getStaffPermissionOverrides, getStaffRoleAssignments, setStaffPermissionOverride, type StaffRecord,
} from "../api";

type Props = { staff: StaffRecord };

export function StaffPermissionOverrides({ staff }: Props) {
  const queryClient = useQueryClient();
  const [permissionKey, setPermissionKey] = useState("");
  const [effect, setEffect] = useState<"allow" | "deny">("deny");
  const [reason, setReason] = useState("");
  const [feedback, setFeedback] = useState("");
  const [overrideToRemove, setOverrideToRemove] = useState<{key:string;effect:string}|null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string,string>>({});
  const saveInFlight = useRef(false);
  const permissionsQuery = useQuery({
    queryKey: ["school-admin", "permissions"],
    queryFn: ({ signal }) => getSchoolPermissions(signal),
    staleTime: 60_000,
  });
  const delegationsQuery = useQuery({
    queryKey: ["school-admin", "permission-delegations"],
    queryFn: ({ signal }) => getSchoolPermissionDelegations(signal),
    staleTime: 30_000,
  });
  const targetRolesQuery = useQuery({
    queryKey: ["school-admin", "staff-roles", staff.principal_id],
    queryFn: ({ signal }) => getStaffRoleAssignments(staff.principal_id, signal),
    staleTime: 15_000,
  });
  const overridesQuery = useQuery({
    queryKey: ["school-admin", "staff-overrides", staff.principal_id],
    queryFn: ({ signal }) => getStaffPermissionOverrides(staff.principal_id, signal),
    staleTime: 15_000,
  });
  const activeDelegations = delegationsQuery.data?.delegations ?? [];
  const availablePermissions = useMemo(() => {
    const delegated = new Set(activeDelegations.filter(item => item.can_override_users).map(item => item.permission_key));
    return (permissionsQuery.data?.permissions ?? []).filter(item => item.is_delegable && delegated.has(item.permission_key));
  }, [permissionsQuery.data?.permissions, activeDelegations]);
  const overrides = overridesQuery.data?.overrides ?? [];
  const protectedSchoolAdmin = (targetRolesQuery.data?.roles ?? []).some(item => item.role_key === "school_admin");
  const selectedDelegation = activeDelegations.find(item => item.permission_key === permissionKey && item.can_override_users);
  const save = useMutation({
    mutationFn: () => setStaffPermissionOverride(staff.principal_id, {
      permission_key: permissionKey, effect, reason: reason.trim(), delegation_id: selectedDelegation!.id,
    }),
    onSuccess: async () => {
      setReason("");
      setFieldErrors({});
      setFeedback("Permission override saved. It takes effect on the next protected request.");
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["school-admin", "staff-overrides", staff.principal_id] }),
        queryClient.invalidateQueries({ queryKey: ["staff-audit-events", staff.principal_id] }),
      ]);
    },
    onSettled: () => { saveInFlight.current = false; },
  });
  const remove = useMutation({
    mutationFn: (key: string) => deleteStaffPermissionOverride(staff.principal_id, key),
    onSuccess: async () => {
      setOverrideToRemove(null);
      setFeedback("Permission override removed. Effective permissions update on the next protected request.");
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["school-admin", "staff-overrides", staff.principal_id] }),
        queryClient.invalidateQueries({ queryKey: ["staff-audit-events", staff.principal_id] }),
      ]);
    },
  });
  const busy = save.isPending || remove.isPending;
  const loading = permissionsQuery.isPending || delegationsQuery.isPending || targetRolesQuery.isPending || overridesQuery.isPending;
  const error = permissionsQuery.error ?? delegationsQuery.error ?? targetRolesQuery.error ?? overridesQuery.error;
  function submitOverride(event: FormEvent<HTMLFormElement>) { event.preventDefault(); if (protectedSchoolAdmin) { setFieldErrors({}); setOverrideToRemove(null); return; } if (busy || saveInFlight.current) return; const errors:Record<string,string>={}; if(!permissionKey||!selectedDelegation)errors.permissionKey="Choose a permission delegated for individual overrides."; if(!reason.trim())errors.reason="Explain why this permission exception is needed."; setFieldErrors(errors); if(Object.keys(errors).length)return;
    const existing = overrides.find(item => item.permission_key === permissionKey);
    const normalizedReason = reason.trim();
    if (existing && selectedDelegation && existing.effect === effect && existing.reason === normalizedReason &&
        existing.delegation_id === selectedDelegation.id) {
      setFeedback("No changes to save.");
      notifyToast("info", "No changes to save.");
      return;
    }
    setFeedback("");saveInFlight.current=true;save.mutate(); }

  return (
    <section className="staff-override-panel" aria-label={`Permission overrides for ${staff.username}`}>
      <div className="staff-override-title"><LockKeyhole size={16}/><div><b>Individual permission overrides</b><small>Exceptions to this staff member's assigned roles</small></div></div>
      {loading ? <p className="staff-override-message">Loading permissions…</p>
        : error ? <div className="staff-override-message error-text">{error instanceof Error ? error.message : "Unable to load permission settings."}
          <button type="button" onClick={() => { void permissionsQuery.refetch(); void delegationsQuery.refetch(); void targetRolesQuery.refetch(); void overridesQuery.refetch(); }}>Retry</button>
        </div>
        : <>
          {overrides.length ? <ul className="staff-override-list">{overrides.map(item => <li key={item.id}>
            <span><b>{item.permission_key}</b><small className={item.effect === "allow" ? "override-allow" : "override-deny"}>{item.effect.toUpperCase()} · {item.reason}</small></span>
            {!protectedSchoolAdmin && <button type="button" disabled={busy} title="Remove override" aria-label={`Remove ${item.permission_key} override`} onClick={() => {remove.reset();setOverrideToRemove({key:item.permission_key,effect:item.effect});}}><Trash2 size={15}/></button>}
          </li>)}</ul> : <p className="staff-override-message">No individual permission overrides are configured.</p>}
          {protectedSchoolAdmin ? <p className="staff-override-message">Protected School Admin account: individual permission overrides are disabled.</p> : <form className="staff-override-form" onSubmit={submitOverride} noValidate>
            <label>Delegated permission</label>
            <Select ariaLabel={`Delegated permission override for ${staff.username}`} invalid={Boolean(fieldErrors.permissionKey)} describedBy={fieldErrors.permissionKey?`override-permission-error-${staff.principal_id}`:undefined} value={permissionKey} onChange={value=>{setPermissionKey(value);setFieldErrors(current=>({...current,permissionKey:""}));}} disabled={busy||availablePermissions.length===0} placeholder="Choose a delegated permission" options={availablePermissions.map(item=>({value:item.permission_key,label:item.permission_key+" — "+item.description}))}/>
            {fieldErrors.permissionKey&&<small className="app-field-error" id={`override-permission-error-${staff.principal_id}`} role="alert">{fieldErrors.permissionKey}</small>}
            <label>Effect</label>
            <Select ariaLabel="Permission override effect" value={effect} onChange={value=>setEffect(value as "allow"|"deny")} disabled={busy || availablePermissions.length === 0} options={[{value:"deny",label:"Deny — remove effective access"},{value:"allow",label:"Allow — grant delegated access"}]}/>
            <label htmlFor={`override-reason-${staff.principal_id}`}>Reason (required)</label>
            <textarea id={`override-reason-${staff.principal_id}`} value={reason} onChange={event => {setReason(event.target.value);setFieldErrors(current=>({...current,reason:""}));}} maxLength={1000} rows={2} placeholder="Explain why this exception is needed" required disabled={busy} aria-invalid={Boolean(fieldErrors.reason)} aria-describedby={fieldErrors.reason?`override-reason-error-${staff.principal_id}`:undefined}/>
            {fieldErrors.reason&&<small className="app-field-error" id={`override-reason-error-${staff.principal_id}`} role="alert">{fieldErrors.reason}</small>}
            <button className="primary" type="submit" disabled={busy || availablePermissions.length === 0}>{save.isPending ? "Saving…" : "Save override"}</button>
            {availablePermissions.length === 0 && <small>No permissions have been delegated by the Platform Admin for individual overrides.</small>}
          </form>}
        </>}
      {(feedback || save.isError || remove.isError) && <p className={`staff-override-feedback ${save.isError || remove.isError ? "error-text" : ""}`}>
        {save.isError ? (save.error instanceof Error ? save.error.message : "Unable to save permission override.")
          : remove.isError ? (remove.error instanceof Error ? remove.error.message : "Unable to remove permission override.") : feedback}
      </p>}
      <ConfirmDialog open={overrideToRemove !== null} title="Remove permission override?" description={overrideToRemove ? `Remove the ${overrideToRemove.effect.toUpperCase()} override for ${overrideToRemove.key} from ${staff.username}? Effective access will be recalculated on the next protected request.` : ""} confirmLabel="Remove override" pending={remove.isPending} error={remove.isError?(remove.error instanceof Error?remove.error.message:"Unable to remove this override. Please try again."):undefined} onCancel={() => setOverrideToRemove(null)} onConfirm={() => {if(!protectedSchoolAdmin && overrideToRemove){setFeedback("");remove.mutate(overrideToRemove.key);}}}/>
    </section>
  );
}
