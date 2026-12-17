import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import "./StaffRoleAssignments.css";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Check, Shield, Trash2 } from "lucide-react";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { Select } from "../../../shared/components/Select";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import {
  assignStaffRole, getSchoolRoles, getStaffRoleAssignments, revokeStaffRole,
  type StaffRecord,
} from "../api";

type Props = { staff: StaffRecord; canAssign: boolean };

export function StaffRoleAssignments({ staff, canAssign }: Props) {
  const queryClient = useQueryClient();
  const [roleID, setRoleID] = useState("");
  const [feedback, setFeedback] = useState("");
  const [roleToRevoke, setRoleToRevoke] = useState<{id:number;name:string}|null>(null);
  const [roleError, setRoleError] = useState("");
  const assignmentInFlight = useRef(false);
  const rolesQuery = useQuery({
    queryKey: ["school-admin", "roles"],
    queryFn: ({ signal }) => getSchoolRoles(signal),
    staleTime: 30_000,
  });
  const assignmentsQuery = useQuery({
    queryKey: ["school-admin", "staff-roles", staff.principal_id],
    queryFn: ({ signal }) => getStaffRoleAssignments(staff.principal_id, signal),
    staleTime: 15_000,
  });
  const assign = useMutation({
    mutationFn: () => assignStaffRole(staff.principal_id, Number(roleID)),
    onSuccess: async () => {
      setRoleID("");
      setRoleError("");
      setFeedback("Role assigned. New permissions apply on the next protected request.");
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["school-admin", "staff-roles", staff.principal_id] }),
        queryClient.invalidateQueries({ queryKey: ["school-admin", "staff"] }),
        queryClient.invalidateQueries({ queryKey: ["staff-audit-events", staff.principal_id] }),
      ]);
    },
    onSettled: () => { assignmentInFlight.current = false; },
  });
  const revoke = useMutation({
    mutationFn: (id: number) => revokeStaffRole(staff.principal_id, id),
    onSuccess: async () => {
      setRoleToRevoke(null);
      setFeedback("Role removed. Updated permissions apply on the next protected request.");
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["school-admin", "staff-roles", staff.principal_id] }),
        queryClient.invalidateQueries({ queryKey: ["staff-audit-events", staff.principal_id] }),
      ]);
    },
  });
  const assignments = assignmentsQuery.data?.roles ?? [];
  const protectedSchoolAdmin = assignments.some(item => item.role_key === "school_admin");
  useEffect(() => {
    if (!canAssign || protectedSchoolAdmin) {
      setRoleID("");
      setRoleError("");
      setRoleToRevoke(null);
    }
  }, [canAssign, protectedSchoolAdmin]);
  const canReceiveTeacherRole =
    staff.staff_type === "teaching" &&
    staff.employment_status === "active" &&
    staff.status === "active";
  const teacherRoleAvailable =
    (rolesQuery.data?.roles ?? []).some(role => role.role_key === "teacher") &&
    !canReceiveTeacherRole &&
    !assignments.some(assigned => assigned.role_key === "teacher");
  const availableRoles = useMemo(
    () => (rolesQuery.data?.roles ?? []).filter(role =>
      role.role_key !== "school_admin" &&
      (role.role_key !== "teacher" || canReceiveTeacherRole) &&
      !assignments.some(assigned => assigned.role_id === role.id)),
    [rolesQuery.data?.roles, assignments, canReceiveTeacherRole],
  );
  const busy = assign.isPending || revoke.isPending;
  function submitAssign(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canAssign || protectedSchoolAdmin) {
      setRoleID("");
      setRoleError("");
      return;
    }
    if (busy || assignmentInFlight.current) return;
    if (!roleID) {
      setRoleError("Choose a role to assign.");
      return;
    }
    setRoleError("");
    setFeedback("");
    assignmentInFlight.current = true;
    assign.mutate();
  }

  return (
    <section className="staff-role-panel" aria-label={`Roles for ${staff.username}`}>
      <div className="staff-role-panel-title"><Shield size={16}/><div><b>Access roles</b><small>Roles currently assigned to {staff.username}</small></div></div>
      {rolesQuery.isPending || assignmentsQuery.isPending ? <p className="staff-role-message">Loading role access…</p>
        : rolesQuery.isError || assignmentsQuery.isError ? <div className="staff-role-message error-text">
          {rolesQuery.error instanceof Error ? rolesQuery.error.message : assignmentsQuery.error instanceof Error ? assignmentsQuery.error.message : "Unable to load role access."}
          <button type="button" onClick={() => { void rolesQuery.refetch(); void assignmentsQuery.refetch(); }}>Retry</button>
        </div>
        : <>
          {assignments.length ? <ul className="staff-role-list">{assignments.map(item => <li key={item.role_id}>
            <span><b>{item.name}</b><small>{item.is_system ? "System role" : "Custom role"} · {item.role_key}</small></span>
            {canAssign && !protectedSchoolAdmin && item.role_key !== "school_admin" && <button type="button" disabled={busy} aria-label={`Remove ${item.name} role`} data-tooltip="Remove role" onClick={() => {revoke.reset();setRoleToRevoke({id:item.role_id,name:item.name});}}><Trash2 size={15}/></button>}
          </li>)}</ul> : <p className="staff-role-message">No additional roles assigned.</p>}
          {protectedSchoolAdmin && <p className="staff-role-message">Protected School Admin account: role changes are disabled.</p>}
          {canAssign && !protectedSchoolAdmin && <form className="staff-role-assign" onSubmit={submitAssign}>
            <label><FieldLabel label="Assign a role" required/></label>
            <div><Select ariaLabel={`Role to assign to ${staff.username}`} invalid={Boolean(roleError)} describedBy={roleError?`role-select-error-${staff.principal_id}`:undefined} value={roleID} onChange={value=>{setRoleID(value);setRoleError("");}} disabled={busy||availableRoles.length===0} placeholder="Choose an available role" options={availableRoles.map(role=>({value:String(role.id),label:role.name+(role.is_system?" (system)":" (custom)")}))}/>{roleError&&<small className="app-field-error" id={`role-select-error-${staff.principal_id}`} role="alert">{roleError}</small>}<button className="primary" type="submit" disabled={busy||availableRoles.length===0}><Check size={15}/>{assign.isPending?"Assigning…":"Assign"}</button></div>
            {teacherRoleAvailable && <small>Teacher role is available only for an account with an active login and an active Teaching employee profile.</small>}
            {availableRoles.length === 0 && <small>There are no other assignable roles available.</small>}
          </form>}
        </>}
      {(feedback || assign.isError || revoke.isError) && <p className={`staff-role-feedback ${assign.isError || revoke.isError ? "error-text" : ""}`}>
        {assign.isError ? (assign.error instanceof Error ? assign.error.message : "Unable to assign role.")
          : revoke.isError ? (revoke.error instanceof Error ? revoke.error.message : "Unable to remove role.") : feedback}
      </p>}
      {!canAssign && <p className="staff-role-message">You can view assigned roles but cannot change them.</p>}
      <ConfirmDialog open={roleToRevoke !== null} title="Remove staff role?" description={roleToRevoke ? `Remove the ${roleToRevoke.name} role from ${staff.username}? Their effective permissions will update on the next protected request.` : ""} confirmLabel="Remove role" pending={revoke.isPending} error={revoke.isError?(revoke.error instanceof Error?revoke.error.message:"Unable to remove this role. Please try again."):undefined} onCancel={() => setRoleToRevoke(null)} onConfirm={() => {if(canAssign && !protectedSchoolAdmin && roleToRevoke){setFeedback("");revoke.mutate(roleToRevoke.id);}}}/>
    </section>
  );
}
