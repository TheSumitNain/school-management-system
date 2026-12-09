import { useEffect, useState, type FormEvent } from "react";
import { useDebouncedValue } from "../../../shared/hooks/useDebouncedValue";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { formatSchoolTimestamp } from "../../../shared/date/schoolDate";

function guardianContactFieldErrors(error: unknown): Record<string, string> {
  if (!error || typeof error !== "object" || !("fieldErrors" in error)) return {};
  const fieldErrors = (error as { fieldErrors?: unknown }).fieldErrors;
  if (!fieldErrors || typeof fieldErrors !== "object") return {};
  const values = fieldErrors as Record<string, unknown>;
  return Object.fromEntries(["mobile_number", "email_address"]
    .filter(key => typeof values[key] === "string")
    .map(key => [key, values[key] as string]));
}
import { Modal } from "../../../shared/components/Modal";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { Select } from "../../../shared/components/Select";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { notifyToast } from "../../../shared/notifications";
import type { StudentProfile } from "../api";
import {
  useCreateSchoolGuardianMutation,
  useUpdateSchoolGuardianMutation,
  useLinkSchoolStudentGuardianMutation,
  useRevokeSchoolStudentGuardianMutation,
  useUpdateSchoolStudentGuardianMutation,
  useSchoolGuardiansQuery,
  useSchoolStudentGuardiansQuery,
  useSchoolStudentRelatedStudentsQuery,
} from "../queries";

const guardianRelationshipTypes = ["Father", "Mother", "Grandfather", "Grandmother", "Brother", "Sister", "Uncle", "Aunt"] as const;

function canonicalGuardianRelationship(value: string): string {
  const normalized = value.trim().toLocaleLowerCase();
  return guardianRelationshipTypes.find(option => option.toLocaleLowerCase() === normalized) ?? value.trim();
}

type Props = {
  student: StudentProfile;
  canManage: boolean;
  canReadRelatedStudents: boolean;
  onClose: () => void;
};

export function StudentFamilySection({ student, canManage, canReadRelatedStudents, onClose }: Props) {
  const { timeZone } = useSchoolTimezone();
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedValue(search.trim());
  const [selectedGuardianID, setSelectedGuardianID] = useState(0);
  const [relationshipType, setRelationshipType] = useState("");
  const [primaryContact, setPrimaryContact] = useState(false);
  const [emergencyContact, setEmergencyContact] = useState(false);
  const [includeHistory, setIncludeHistory] = useState(false);
  const [showCreateGuardian, setShowCreateGuardian] = useState(false);
  const [newGuardianName, setNewGuardianName] = useState("");
  const [newGuardianMobile, setNewGuardianMobile] = useState("");
  const [newGuardianEmail, setNewGuardianEmail] = useState("");
  const [newGuardianAlternateMobile, setNewGuardianAlternateMobile] = useState("");
  const [newGuardianOccupation, setNewGuardianOccupation] = useState("");
  const [newGuardianEducation, setNewGuardianEducation] = useState("");
  const [newGuardianWorkplace, setNewGuardianWorkplace] = useState("");
  const [editingGuardianID, setEditingGuardianID] = useState(0);
  const [editingLinkID, setEditingLinkID] = useState(0);
  const [editRelationshipForm, setEditRelationshipForm] = useState({ relationship_type: "", is_primary_contact: false, is_emergency_contact: false });
  const [editRelationshipError, setEditRelationshipErrorState] = useState("");
  const setEditRelationshipError = (message: string) => { setEditRelationshipErrorState(message); if (message) notifyToast("error", message); };
  const [editRelationshipFieldError, setEditRelationshipFieldError] = useState("");
  const [editGuardianForm, setEditGuardianForm] = useState({
    full_name: "", mobile_number: "", email_address: "", alternate_mobile_number: "",
    occupation: "", education: "", workplace_name: "", status: "active" as "active" | "inactive" | "archived",
  });
  const [editGuardianError, setEditGuardianErrorState] = useState("");
  const setEditGuardianError = (message: string) => { setEditGuardianErrorState(message); if (message) notifyToast("error", message); };
  const [editGuardianNameError, setEditGuardianNameError] = useState("");
  const [editGuardianEmailError, setEditGuardianEmailError] = useState("");
  const [confirmSharedGuardianSave, setConfirmSharedGuardianSave] = useState(false);
  const [pendingRevokeID, setPendingRevokeID] = useState(0);
  const [revokeReason, setRevokeReason] = useState("");
  const [guardianSelectError, setGuardianSelectError] = useState("");
  const [relationshipError, setRelationshipError] = useState("");
  const [newGuardianNameError, setNewGuardianNameError] = useState("");
  const [newGuardianEmailError, setNewGuardianEmailError] = useState("");
  const [newGuardianFieldErrors, setNewGuardianFieldErrors] = useState<Record<string, string>>({});
  const [editGuardianFieldErrors, setEditGuardianFieldErrors] = useState<Record<string, string>>({});
  const [revokeReasonError, setRevokeReasonError] = useState("");
  const [feedback, setFeedbackState] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const setFeedback = (next: typeof feedback) => {
    setFeedbackState(next?.kind === "error" ? next : null);
    if (next) notifyToast(next.kind === "success" && next.message.startsWith("No change to save") ? "info" : next.kind, next.message);
  };

  const linksQuery = useSchoolStudentGuardiansQuery(student.id, includeHistory);
  const guardiansQuery = useSchoolGuardiansQuery({ q: debouncedSearch, status: "active" }, canManage);
  const relatedQuery = useSchoolStudentRelatedStudentsQuery(student.id, canReadRelatedStudents);
  const createGuardian = useCreateSchoolGuardianMutation();
  const updateGuardian = useUpdateSchoolGuardianMutation();
  const linkGuardian = useLinkSchoolStudentGuardianMutation();
  const revokeLink = useRevokeSchoolStudentGuardianMutation();
  const updateLink = useUpdateSchoolStudentGuardianMutation();

  const allLinks = linksQuery.data?.student_guardians ?? [];
  const editingRelationship = allLinks.find(link => link.id === editingLinkID);
  const relationshipUnchanged = Boolean(editingRelationship &&
    canonicalGuardianRelationship(editingRelationship.relationship_type) === editRelationshipForm.relationship_type.trim() &&
    editingRelationship.is_primary_contact === editRelationshipForm.is_primary_contact &&
    editingRelationship.is_emergency_contact === editRelationshipForm.is_emergency_contact);
  const editingSharedGuardian = allLinks.find(link => link.guardian_id === editingGuardianID);
  const sharedGuardianUnchanged = Boolean(editingSharedGuardian &&
    editingSharedGuardian.guardian_name === editGuardianForm.full_name.trim() &&
    (editingSharedGuardian.mobile_number ?? "") === editGuardianForm.mobile_number.trim() &&
    (editingSharedGuardian.email_address ?? "") === editGuardianForm.email_address.trim() &&
    (editingSharedGuardian.alternate_mobile_number ?? "") === editGuardianForm.alternate_mobile_number.trim() &&
    (editingSharedGuardian.occupation ?? "") === editGuardianForm.occupation.trim() &&
    (editingSharedGuardian.education ?? "") === editGuardianForm.education.trim() &&
    (editingSharedGuardian.workplace_name ?? "") === editGuardianForm.workplace_name.trim() &&
    editingSharedGuardian.guardian_status === editGuardianForm.status);
  const activeRelationshipTypes = new Set(allLinks.filter(link => !link.revoked_at).map(link => canonicalGuardianRelationship(link.relationship_type).toLocaleLowerCase()));
  const activeRelationshipCounts = new Map<string, number>();
  for (const link of allLinks) {
    if (link.revoked_at) continue;
    const relationship = canonicalGuardianRelationship(link.relationship_type).toLocaleLowerCase();
    activeRelationshipCounts.set(relationship, (activeRelationshipCounts.get(relationship) ?? 0) + 1);
  }
  const duplicateRelationshipTypes = [...activeRelationshipCounts.entries()]
    .filter(([, count]) => count > 1)
    .map(([relationship]) => guardianRelationshipTypes.find(value => value.toLocaleLowerCase() === relationship) ?? relationship);
  const editRelationshipTypes = new Set(allLinks.filter(link => !link.revoked_at && link.id !== editingLinkID).map(link => canonicalGuardianRelationship(link.relationship_type).toLocaleLowerCase()));
  const linkRelationshipOptions = guardianRelationshipTypes.map(value => ({
    value,
    label: activeRelationshipTypes.has(value.toLocaleLowerCase()) ? value + " (already linked)" : value,
    disabled: activeRelationshipTypes.has(value.toLocaleLowerCase()),
  }));
  const editRelationshipOptions = guardianRelationshipTypes.map(value => ({
    value,
    label: editRelationshipTypes.has(value.toLocaleLowerCase()) ? value + " (already linked)" : value,
    disabled: editRelationshipTypes.has(value.toLocaleLowerCase()),
  }));
  const visibleLinks = includeHistory ? allLinks : allLinks.filter(link => !link.revoked_at);
  // A revoked relationship is history, not a permanent ban on re-linking.
  // V12 keeps history rows while its partial unique index protects active pairs.
  const linkedGuardianIDs = new Set(allLinks.filter(link => !link.revoked_at).map(link => link.guardian_id));
  const guardianOptions = (guardiansQuery.data?.guardians ?? [])
    .filter(guardian => !linkedGuardianIDs.has(guardian.id))
    .map(guardian => ({
      value: String(guardian.id),
      label: guardian.full_name + (guardian.mobile_number ? " · " + guardian.mobile_number : guardian.email_address ? " · " + guardian.email_address : ""),
    }));
  const relatedStudents = relatedQuery.data?.related_students ?? [];
  const busy = createGuardian.isPending || updateGuardian.isPending || linkGuardian.isPending || revokeLink.isPending || updateLink.isPending;

  // Never carry a guardian form draft or history filter from one student to another.
  useEffect(() => {
    setSearch("");
    setSelectedGuardianID(0);
    setRelationshipType("");
    setPrimaryContact(false);
    setEmergencyContact(false);
    setIncludeHistory(false);
    setShowCreateGuardian(false);
    setNewGuardianName("");
    setNewGuardianMobile("");
    setNewGuardianEmail("");
    setNewGuardianAlternateMobile("");
    setNewGuardianOccupation("");
    setNewGuardianEducation("");
    setNewGuardianWorkplace("");
    setEditingGuardianID(0);
    setEditingLinkID(0);
    setEditRelationshipForm({ relationship_type: "", is_primary_contact: false, is_emergency_contact: false });
    setEditRelationshipError("");
    setEditRelationshipFieldError("");
    setEditGuardianForm({
      full_name: "", mobile_number: "", email_address: "", alternate_mobile_number: "",
      occupation: "", education: "", workplace_name: "", status: "active",
    });
    setEditGuardianError("");
    setEditGuardianNameError("");
    setEditGuardianEmailError("");
    setConfirmSharedGuardianSave(false);
    setPendingRevokeID(0);
    setRevokeReason("");
    setGuardianSelectError("");
    setRelationshipError("");
    setNewGuardianNameError("");
    setNewGuardianEmailError("");
    setNewGuardianFieldErrors({});
    setEditGuardianFieldErrors({});
    setRevokeReasonError("");
    setFeedback(null);
  }, [student.id]);


  async function saveGuardian(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setNewGuardianNameError("");
    setNewGuardianEmailError("");
    if (!canManage) return;
    const nameLength = Array.from(newGuardianName.trim()).length;
    const nameError = nameLength < 2 ? "Guardian name must contain at least 2 characters." : nameLength > 200 ? "Guardian name must be 200 characters or fewer." : "";
    const emailInput = event.currentTarget.elements.namedItem("guardian_email_address") as HTMLInputElement | null;
    const emailLength = Array.from(newGuardianEmail.trim()).length;
    const emailError = emailLength > 254 ? "Email address must be 254 characters or fewer." :
      newGuardianEmail.trim() && emailInput && !emailInput.checkValidity() ? "Enter a valid email address." : "";
    const fieldErrors: Record<string, string> = {};
    const normalizePhone = (value: string) => value.replace(/[\s()-]/g, "");
    if (Array.from(newGuardianMobile.trim()).length > 30) fieldErrors.mobile_number = "Mobile number must be 30 characters or fewer.";
    else if (newGuardianMobile.trim() && !/^\+?[0-9]{10,15}$/.test(normalizePhone(newGuardianMobile.trim()))) fieldErrors.mobile_number = "Enter a valid mobile number with 10–15 digits; an optional + country prefix is allowed.";
    if (Array.from(newGuardianAlternateMobile.trim()).length > 30) fieldErrors.alternate_mobile_number = "Alternate mobile number must be 30 characters or fewer.";
    else if (newGuardianAlternateMobile.trim() && !/^\+?[0-9]{10,15}$/.test(normalizePhone(newGuardianAlternateMobile.trim()))) fieldErrors.alternate_mobile_number = "Enter a valid alternate mobile number with 10–15 digits; an optional + country prefix is allowed.";
    if (Array.from(newGuardianOccupation.trim()).length > 120) fieldErrors.occupation = "Occupation must be 120 characters or fewer.";
    if (Array.from(newGuardianEducation.trim()).length > 120) fieldErrors.education = "Education must be 120 characters or fewer.";
    if (Array.from(newGuardianWorkplace.trim()).length > 160) fieldErrors.workplace_name = "Workplace must be 160 characters or fewer.";
    setNewGuardianNameError(nameError);
    setNewGuardianEmailError(emailError);
    setNewGuardianFieldErrors(fieldErrors);
    if (nameError || emailError || Object.keys(fieldErrors).length > 0) return;
    try {
      const result = await createGuardian.mutateAsync({
        full_name: newGuardianName.trim(),
        mobile_number: newGuardianMobile.trim() || null,
        email_address: newGuardianEmail.trim() || null,
        alternate_mobile_number: newGuardianAlternateMobile.trim() || null,
        occupation: newGuardianOccupation.trim() || null,
        education: newGuardianEducation.trim() || null,
        workplace_name: newGuardianWorkplace.trim() || null,
        status: "active",
      }) as { guardian?: { id: number } };
      const guardianID = result.guardian?.id;
      if (!guardianID) throw new Error("The guardian record was not returned by the server.");
      setSelectedGuardianID(guardianID);
      setSearch(newGuardianName.trim());
      setNewGuardianName("");
      setNewGuardianMobile("");
      setNewGuardianEmail("");
      setNewGuardianAlternateMobile("");
      setNewGuardianOccupation("");
      setNewGuardianEducation("");
      setNewGuardianWorkplace("");
      setNewGuardianFieldErrors({});
      setShowCreateGuardian(false);
      setFeedback({ kind: "success", message: "Guardian contact created. Select the relationship details and link it to this student." });
    } catch (error) {
      const contactErrors = guardianContactFieldErrors(error);
      if (Object.keys(contactErrors).length > 0) {
        setNewGuardianFieldErrors(current => ({ ...current, ...contactErrors }));
        if (contactErrors.email_address) setNewGuardianEmailError(contactErrors.email_address);
        setFeedback(null);
      } else {
        setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Guardian contact could not be saved." });
      }
    }
  }

  function beginEditGuardian(link: (typeof allLinks)[number]) {
    setEditingLinkID(0);
    setEditingGuardianID(current => current === link.guardian_id ? 0 : link.guardian_id);
    setEditGuardianForm({
      full_name: link.guardian_name,
      mobile_number: link.mobile_number ?? "",
      email_address: link.email_address ?? "",
      alternate_mobile_number: link.alternate_mobile_number ?? "",
      occupation: link.occupation ?? "",
      education: link.education ?? "",
      workplace_name: link.workplace_name ?? "",
      status: link.guardian_status,
    });
    setEditGuardianError("");
    setEditGuardianNameError("");
    setEditGuardianEmailError("");
    setEditGuardianFieldErrors({});
  }

  async function saveEditedGuardian(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setEditGuardianError("");
    setEditGuardianNameError("");
    setEditGuardianEmailError("");
    if (!canManage || editingGuardianID <= 0) return;
    const name = editGuardianForm.full_name.trim();
    const nameLength = Array.from(name).length;
    const nameError = nameLength < 2 ? "Guardian name must contain at least 2 characters." : nameLength > 200 ? "Guardian name must be 200 characters or fewer." : "";
    const emailInput = event.currentTarget.elements.namedItem("edit_guardian_email") as HTMLInputElement | null;
    const emailLength = Array.from(editGuardianForm.email_address.trim()).length;
    const emailError = emailLength > 254 ? "Email address must be 254 characters or fewer." :
      editGuardianForm.email_address.trim() && emailInput && !emailInput.checkValidity() ? "Enter a valid email address." : "";
    const fieldErrors: Record<string, string> = {};
    const normalizePhone = (value: string) => value.replace(/[\s()-]/g, "");
    if (Array.from(editGuardianForm.mobile_number.trim()).length > 30) fieldErrors.mobile_number = "Mobile number must be 30 characters or fewer.";
    else if (editGuardianForm.mobile_number.trim() && !/^\+?[0-9]{10,15}$/.test(normalizePhone(editGuardianForm.mobile_number.trim()))) fieldErrors.mobile_number = "Enter a valid mobile number with 10–15 digits; an optional + country prefix is allowed.";
    if (Array.from(editGuardianForm.alternate_mobile_number.trim()).length > 30) fieldErrors.alternate_mobile_number = "Alternate mobile number must be 30 characters or fewer.";
    else if (editGuardianForm.alternate_mobile_number.trim() && !/^\+?[0-9]{10,15}$/.test(normalizePhone(editGuardianForm.alternate_mobile_number.trim()))) fieldErrors.alternate_mobile_number = "Enter a valid alternate mobile number with 10–15 digits; an optional + country prefix is allowed.";
    if (Array.from(editGuardianForm.occupation.trim()).length > 120) fieldErrors.occupation = "Occupation must be 120 characters or fewer.";
    if (Array.from(editGuardianForm.education.trim()).length > 120) fieldErrors.education = "Education must be 120 characters or fewer.";
    if (Array.from(editGuardianForm.workplace_name.trim()).length > 160) fieldErrors.workplace_name = "Workplace must be 160 characters or fewer.";
    setEditGuardianNameError(nameError);
    setEditGuardianEmailError(emailError);
    setEditGuardianFieldErrors(fieldErrors);
    if (nameError || emailError || Object.keys(fieldErrors).length > 0) return;
    const originalGuardian = allLinks.find(link => link.guardian_id === editingGuardianID);
    if (originalGuardian &&
      originalGuardian.guardian_name === editGuardianForm.full_name.trim() &&
      (originalGuardian.mobile_number ?? "") === editGuardianForm.mobile_number.trim() &&
      (originalGuardian.email_address ?? "") === editGuardianForm.email_address.trim() &&
      (originalGuardian.alternate_mobile_number ?? "") === editGuardianForm.alternate_mobile_number.trim() &&
      (originalGuardian.occupation ?? "") === editGuardianForm.occupation.trim() &&
      (originalGuardian.education ?? "") === editGuardianForm.education.trim() &&
      (originalGuardian.workplace_name ?? "") === editGuardianForm.workplace_name.trim() &&
      originalGuardian.guardian_status === editGuardianForm.status) {
      setEditingGuardianID(0);
      setFeedback({ kind: "success", message: "No change to save." });
      return;
    }
    setConfirmSharedGuardianSave(true);
  }

  async function confirmSaveEditedGuardian() {
    if (!canManage || editingGuardianID <= 0) return;
    try {
      await updateGuardian.mutateAsync({
        guardianID: editingGuardianID,
        input: {
          full_name: editGuardianForm.full_name.trim(),
          mobile_number: editGuardianForm.mobile_number.trim() || null,
          email_address: editGuardianForm.email_address.trim() || null,
          alternate_mobile_number: editGuardianForm.alternate_mobile_number.trim() || null,
          occupation: editGuardianForm.occupation.trim() || null,
          education: editGuardianForm.education.trim() || null,
          workplace_name: editGuardianForm.workplace_name.trim() || null,
          status: editGuardianForm.status,
        },
      });
      setConfirmSharedGuardianSave(false);
      setEditingGuardianID(0);
      setEditGuardianError("");
      setFeedback({ kind: "success", message: "Guardian profile updated. Changes apply to every student linked to this guardian." });
    } catch (error) {
      setConfirmSharedGuardianSave(false);
      const contactErrors = guardianContactFieldErrors(error);
      if (Object.keys(contactErrors).length > 0) {
        setEditGuardianFieldErrors(current => ({ ...current, ...contactErrors }));
        if (contactErrors.email_address) setEditGuardianEmailError(contactErrors.email_address);
        setEditGuardianError("");
      } else {
        setEditGuardianError(error instanceof Error ? error.message : "Guardian profile could not be updated.");
      }
    }
  }

  async function linkSelectedGuardian(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setGuardianSelectError("");
    setRelationshipError("");
    if (!canManage || linksQuery.isLoading || linksQuery.isError || guardiansQuery.isLoading || guardiansQuery.isError) return;
    if (!selectedGuardianID) setGuardianSelectError("Choose a guardian.");
    const resolvedRelationship = relationshipType.trim();
    if (!resolvedRelationship) setRelationshipError("Choose a relationship to this student.");
    if (!selectedGuardianID || !resolvedRelationship) return;
    try {
      await linkGuardian.mutateAsync({
        studentID: student.id,
        input: {
          guardian_id: selectedGuardianID,
          relationship_type: resolvedRelationship,
          is_primary_contact: primaryContact,
          is_emergency_contact: emergencyContact,
        },
      });
      setSelectedGuardianID(0);
      setRelationshipType("");
      setPrimaryContact(false);
      setEmergencyContact(false);
      setGuardianSelectError("");
      setRelationshipError("");
      setFeedback({ kind: "success", message: "Guardian linked to this student." });
    } catch (error) {
      const message = error instanceof Error ? error.message : "Guardian could not be linked.";
      if (/this relationship type is already linked to this student/i.test(message)) {
        setRelationshipError("This relationship is already linked to this student. Choose another available relationship.");
        setFeedback(null);
        return;
      }
      if (/student guardian relationship conflicts with an existing record/i.test(message)) {
        setGuardianSelectError("This guardian is already linked to this student. Review the existing relationships before adding another link.");
        setFeedback(null);
        return;
      }
      setFeedback({ kind: "error", message });
    }
  }

  function beginEditRelationship(link: (typeof allLinks)[number]) {
    setEditingGuardianID(0);
    setEditingLinkID(current => current === link.id ? 0 : link.id);
    setEditRelationshipForm({
      relationship_type: guardianRelationshipTypes.includes(canonicalGuardianRelationship(link.relationship_type) as (typeof guardianRelationshipTypes)[number]) ? canonicalGuardianRelationship(link.relationship_type) : "",
      is_primary_contact: link.is_primary_contact,
      is_emergency_contact: link.is_emergency_contact,
    });
    setEditRelationshipError("");
    setEditRelationshipFieldError("");
  }

  async function saveEditedRelationship(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setEditRelationshipError("");
    setEditRelationshipFieldError("");
    if (!canManage || editingLinkID <= 0) return;
    const resolvedRelationship = editRelationshipForm.relationship_type.trim();
    if (!resolvedRelationship) {
      setEditRelationshipFieldError("Choose a relationship to this student.");
      return;
    }
    const originalLink = allLinks.find(link => link.id === editingLinkID);
    if (originalLink &&
      canonicalGuardianRelationship(originalLink.relationship_type) === resolvedRelationship &&
      originalLink.is_primary_contact === editRelationshipForm.is_primary_contact &&
      originalLink.is_emergency_contact === editRelationshipForm.is_emergency_contact) {
      setEditingLinkID(0);
      setFeedback({ kind: "success", message: "No change to save." });
      return;
    }
    try {
      await updateLink.mutateAsync({
        linkID: editingLinkID,
        input: {
          relationship_type: resolvedRelationship,
          is_primary_contact: editRelationshipForm.is_primary_contact,
          is_emergency_contact: editRelationshipForm.is_emergency_contact,
        },
      });
      setEditingLinkID(0);
      setEditRelationshipError("");
      setFeedback({ kind: "success", message: "This student's guardian relationship details were updated. Other students linked to the same guardian were not changed." });
    } catch (error) {
      const message = error instanceof Error ? error.message : "Guardian relationship could not be updated.";
      if (/this relationship type is already linked to this student/i.test(message)) {
        setEditRelationshipFieldError("Another active guardian already uses this relationship. Choose another available relationship.");
        setEditRelationshipError("");
        return;
      }
      setEditRelationshipError(message);
    }
  }

  async function confirmRevoke() {
    if (!canManage || pendingRevokeID <= 0) return;
    setRevokeReasonError("");
    if (!revokeReason.trim()) {
      setRevokeReasonError("A reason is required to revoke this relationship.");
      return;
    }
    if (Array.from(revokeReason.trim()).length > 500) {
      setRevokeReasonError("Reason must be 500 characters or fewer.");
      return;
    }
    try {
      await revokeLink.mutateAsync({ linkID: pendingRevokeID, reason: revokeReason.trim() });
      setPendingRevokeID(0);
      setRevokeReason("");
      setFeedback({ kind: "success", message: "Guardian relationship revoked. Its history is preserved." });
    } catch (error) {
      setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Guardian relationship could not be revoked." });
    }
  }

  return (
    <Modal
      open
      title="Parents & Siblings"
      description={student.full_name + " · Staff-managed guardian records only; this does not create a parent login account."}
      onClose={onClose}
      closeDisabled={busy}
    >
      <section className="student-family-section student-family-section--guardians">
        <div className="student-family-heading">
          <div><h3>Parents / guardians</h3><p>Link an existing school contact or create a new guardian contact. Mobile number and email are optional, but each must be unique within this school. Leave a field blank if no unique contact is available.</p></div>
          <label className="student-address-same"><input type="checkbox" checked={includeHistory} onChange={event => setIncludeHistory(event.target.checked)}/> Show revoked history</label>
        </div>
        {duplicateRelationshipTypes.length > 0 && <p className="student-address-note" role="status">
          Existing duplicate active relationships found: {duplicateRelationshipTypes.join(", ")}. Review the guardian details and revoke only the incorrect link. No records have been removed automatically.
        </p>}
        {linksQuery.isLoading ? <p className="student-address-note">Loading guardian relationships…</p> :
          linksQuery.isError ? <div className="student-feedback error" role="alert"><p>{linksQuery.error.message}</p><button type="button" className="student-secondary" onClick={() => void linksQuery.refetch()} disabled={linksQuery.isFetching}>Retry loading guardian relationships</button></div> :
          visibleLinks.length === 0 ? <p className="student-address-note">No guardian relationships are linked to this student yet.</p> :
          <div className="student-family-list">
            {visibleLinks.map(link => (
              <article className="student-family-card" key={link.id}>
                <div>
                  <strong>{link.guardian_name}</strong>
                  <span>{canonicalGuardianRelationship(link.relationship_type)}{link.is_primary_contact ? " · Primary contact" : ""}{link.is_emergency_contact ? " · Emergency contact" : ""}</span>
                  <span>{link.mobile_number || "No phone"}{link.alternate_mobile_number ? " · Alt: " + link.alternate_mobile_number : ""}{link.email_address ? " · " + link.email_address : ""}</span>
                  {(link.occupation || link.education || link.workplace_name) && <small>{[link.occupation, link.education, link.workplace_name].filter(Boolean).join(" · ")}</small>}
                  {link.revoked_at && <small>Revoked {formatSchoolTimestamp(link.revoked_at, timeZone)}</small>}
                  {link.revoked_at && link.revocation_reason && <small>Reason: {link.revocation_reason}</small>}
                </div>
                {canManage && !link.revoked_at && (
                  <div className="student-family-card-actions">
                    <button type="button" className="student-link-button" aria-expanded={editingLinkID === link.id} onClick={() => beginEditRelationship(link)}>{editingLinkID === link.id ? "Close relationship editor" : "Edit relationship"}</button>
                    <button type="button" className="student-link-button" aria-expanded={editingGuardianID === link.guardian_id} onClick={() => beginEditGuardian(link)}>{editingGuardianID === link.guardian_id ? "Close guardian editor" : "Edit shared guardian details"}</button>
                    <button type="button" className="student-link-button" onClick={() => { setPendingRevokeID(link.id); setRevokeReason(""); setRevokeReasonError(""); }}>Revoke link</button>
                  </div>
                )}
                {canManage && editingLinkID === link.id && !link.revoked_at && (
                  <form className="student-family-create-form" onSubmit={saveEditedRelationship} noValidate>
                    <h4>Edit relationship for this student</h4>
                    <div className="student-family-relationship-field"><FieldLabel label="Relationship to student" required hint="Choose one of the available family relationships." /><Select ariaLabel="Relationship to student" value={editRelationshipForm.relationship_type} disabled={busy} invalid={Boolean(editRelationshipFieldError)} describedBy={editRelationshipFieldError ? "edit-student-guardian-relationship-error" : undefined} onChange={value => { setEditRelationshipForm(current => ({ ...current, relationship_type: value })); setEditRelationshipFieldError(""); }} placeholder="Select relationship" options={editRelationshipOptions}/>{editRelationshipFieldError && <small id="edit-student-guardian-relationship-error" className="app-field-error" role="alert">{editRelationshipFieldError}</small>}</div>
                    <div className="student-family-checks" role="group" aria-label="Guardian contact roles">
                      <button type="button" className="student-family-check-option" role="checkbox" aria-checked={editRelationshipForm.is_primary_contact} disabled={busy} onClick={() => setEditRelationshipForm(current => ({ ...current, is_primary_contact: !current.is_primary_contact }))}>
                        <span className="student-family-check-mark" aria-hidden="true">{editRelationshipForm.is_primary_contact ? "✓" : ""}</span>
                        <span><strong>Primary contact</strong><small>First person the school should contact for routine communication. Only one active guardian can be primary; selecting this replaces the previous primary contact for this student.</small></span>
                      </button>
                      <button type="button" className="student-family-check-option" role="checkbox" aria-checked={editRelationshipForm.is_emergency_contact} disabled={busy} onClick={() => setEditRelationshipForm(current => ({ ...current, is_emergency_contact: !current.is_emergency_contact }))}>
                        <span className="student-family-check-mark" aria-hidden="true">{editRelationshipForm.is_emergency_contact ? "✓" : ""}</span>
                        <span><strong>Emergency contact</strong><small>Person the school may contact if the student is ill, injured, or there is an urgent situation. A guardian can be both primary and emergency contact.</small></span>
                      </button>
                    </div>
                    {editRelationshipError && <small className="app-field-error" role="alert">{editRelationshipError}</small>}
                    <div className="student-family-card-actions">
                      <button type="button" className="student-link-button" onClick={() => { setEditingLinkID(0); setEditRelationshipError(""); setEditRelationshipFieldError(""); }} disabled={busy}>Cancel</button>
                      <button type="submit" className="secondary" disabled={busy || linksQuery.isLoading || linksQuery.isError || relationshipUnchanged}>{updateLink.isPending ? "Saving…" : "Save relationship"}</button>
                    </div>
                  </form>
                )}
                {canManage && editingGuardianID === link.guardian_id && !link.revoked_at && (
                  <form className="student-family-create-form" onSubmit={saveEditedGuardian} noValidate>
                    <h4>Edit shared guardian profile</h4>
                    <p className="student-address-note">These contact and profile details are shared across all students linked to this guardian.</p>
                    <label><FieldLabel label="Full name" required hint="Enter the guardian’s full name as provided by the family. Maximum 200 characters." /><input disabled={busy} value={editGuardianForm.full_name} aria-invalid={Boolean(editGuardianNameError)} aria-describedby={editGuardianNameError ? "edit-guardian-name-error" : undefined} onChange={event => { setEditGuardianForm(current => ({ ...current, full_name: event.target.value })); setEditGuardianNameError(""); }} placeholder="Guardian full name"/>{editGuardianNameError && <small id="edit-guardian-name-error" className="app-field-error" role="alert">{editGuardianNameError}</small>}</label>
                    <label><FieldLabel label="Mobile number" hint="Optional. Must be unique within this school. If already used by another guardian, use another number or leave this field blank." /><input disabled={busy} value={editGuardianForm.mobile_number} aria-invalid={Boolean(editGuardianFieldErrors.mobile_number)} aria-describedby={editGuardianFieldErrors.mobile_number ? "edit-guardian-mobile-error" : undefined} onChange={event => { setEditGuardianForm(current => ({ ...current, mobile_number: event.target.value })); setEditGuardianFieldErrors(current => ({...current,mobile_number:""})); }} placeholder="Mobile number"/>{editGuardianFieldErrors.mobile_number && <small id="edit-guardian-mobile-error" className="app-field-error" role="alert">{editGuardianFieldErrors.mobile_number}</small>}</label>
                    <label><FieldLabel label="Email address" hint="Optional. Must be unique within this school. If already used by another guardian, use another email address or leave this field blank." /><input name="edit_guardian_email" disabled={busy} type="email" value={editGuardianForm.email_address} aria-invalid={Boolean(editGuardianEmailError)} aria-describedby={editGuardianEmailError ? "edit-guardian-email-error" : undefined} onChange={event => { setEditGuardianForm(current => ({ ...current, email_address: event.target.value })); setEditGuardianEmailError(""); }} placeholder="guardian@example.com"/>{editGuardianEmailError && <small id="edit-guardian-email-error" className="app-field-error" role="alert">{editGuardianEmailError}</small>}</label>
                    <label><FieldLabel label="Alternate mobile number" hint="Optional secondary contact number. Maximum 30 characters." /><input disabled={busy} value={editGuardianForm.alternate_mobile_number} aria-invalid={Boolean(editGuardianFieldErrors.alternate_mobile_number)} aria-describedby={editGuardianFieldErrors.alternate_mobile_number ? "edit-guardian-alt-mobile-error" : undefined} onChange={event => { setEditGuardianForm(current => ({ ...current, alternate_mobile_number: event.target.value })); setEditGuardianFieldErrors(current => ({...current,alternate_mobile_number:""})); }} placeholder="Optional alternate number"/>{editGuardianFieldErrors.alternate_mobile_number && <small id="edit-guardian-alt-mobile-error" className="app-field-error" role="alert">{editGuardianFieldErrors.alternate_mobile_number}</small>}</label>
                    <label><FieldLabel label="Occupation" hint="Optional. Enter the guardian’s occupation. Maximum 120 characters." /><input disabled={busy} value={editGuardianForm.occupation} aria-invalid={Boolean(editGuardianFieldErrors.occupation)} aria-describedby={editGuardianFieldErrors.occupation ? "edit-guardian-occupation-error" : undefined} onChange={event => { setEditGuardianForm(current => ({ ...current, occupation: event.target.value })); setEditGuardianFieldErrors(current => ({...current,occupation:""})); }} placeholder="e.g. Teacher, Business owner"/>{editGuardianFieldErrors.occupation && <small id="edit-guardian-occupation-error" className="app-field-error" role="alert">{editGuardianFieldErrors.occupation}</small>}</label>
                    <label><FieldLabel label="Education" hint="Optional highest education information. Maximum 120 characters." /><input disabled={busy} value={editGuardianForm.education} aria-invalid={Boolean(editGuardianFieldErrors.education)} aria-describedby={editGuardianFieldErrors.education ? "edit-guardian-education-error" : undefined} onChange={event => { setEditGuardianForm(current => ({ ...current, education: event.target.value })); setEditGuardianFieldErrors(current => ({...current,education:""})); }} placeholder="Highest education (optional)"/>{editGuardianFieldErrors.education && <small id="edit-guardian-education-error" className="app-field-error" role="alert">{editGuardianFieldErrors.education}</small>}</label>
                    <label><FieldLabel label="Workplace / organization" hint="Optional employer or organization name. Maximum 160 characters." /><input disabled={busy} value={editGuardianForm.workplace_name} aria-invalid={Boolean(editGuardianFieldErrors.workplace_name)} aria-describedby={editGuardianFieldErrors.workplace_name ? "edit-guardian-workplace-error" : undefined} onChange={event => { setEditGuardianForm(current => ({ ...current, workplace_name: event.target.value })); setEditGuardianFieldErrors(current => ({...current,workplace_name:""})); }} placeholder="Organization name (optional)"/>{editGuardianFieldErrors.workplace_name && <small id="edit-guardian-workplace-error" className="app-field-error" role="alert">{editGuardianFieldErrors.workplace_name}</small>}</label>
                    {editGuardianError && <small className="app-field-error" role="alert">{editGuardianError}</small>}
                    <div className="student-family-card-actions">
                      <button type="button" className="student-link-button" onClick={() => { setEditingGuardianID(0); setEditGuardianError(""); setEditGuardianNameError(""); setEditGuardianEmailError(""); setEditGuardianFieldErrors({}); }} disabled={busy}>Cancel</button>
                      <button type="submit" className="secondary" disabled={busy || sharedGuardianUnchanged}>{updateGuardian.isPending ? "Saving…" : "Save guardian details"}</button>
                    </div>
                  </form>
                )}
              </article>
            ))}
          </div>
        }
        {canManage && (
          <>
            <form className="student-family-link-form student-family-link-form--accent" onSubmit={linkSelectedGuardian} noValidate>
              <h4>Link a guardian</h4>
              <label><FieldLabel label="Search active guardian contacts" hint="Search existing active guardian contacts by name, phone or email." /><input value={search} onChange={event => { setSearch(event.target.value); setSelectedGuardianID(0); setGuardianSelectError(""); }} placeholder="Search by name, phone or email"/></label>
              <FieldLabel label="Guardian contact" required hint="Choose an existing active guardian contact. If the contact does not exist, create it below first." />
              <Select ariaLabel="Select guardian" value={String(selectedGuardianID || "")} onChange={value => { setSelectedGuardianID(Number(value)); setGuardianSelectError(""); }} placeholder="Choose a guardian" options={guardianOptions} disabled={guardiansQuery.isLoading || guardiansQuery.isError} invalid={Boolean(guardianSelectError)} describedBy={guardianSelectError ? "student-guardian-select-error" : undefined}/>
              {guardianSelectError && <small id="student-guardian-select-error" className="app-field-error" role="alert">{guardianSelectError}</small>}
              {guardiansQuery.isError && <div className="student-feedback error" role="alert"><p>{guardiansQuery.error.message}</p><button type="button" className="student-secondary" onClick={() => void guardiansQuery.refetch()} disabled={guardiansQuery.isFetching}>Retry loading guardian contacts</button></div>}
              {!guardiansQuery.isLoading && !guardiansQuery.isError && guardianOptions.length === 0 && <p className="student-address-note">No unlinked active guardian contacts match this search. You can create a new contact below.</p>}
              <label><FieldLabel label="Relationship to student" required hint="Choose one of the available family relationships." /><Select ariaLabel="Relationship to student" value={relationshipType} invalid={Boolean(relationshipError)} describedBy={relationshipError ? "student-guardian-relationship-error" : undefined} onChange={value => { setRelationshipType(value); setRelationshipError(""); }} placeholder="Select relationship" options={linkRelationshipOptions}/>{relationshipError && <small id="student-guardian-relationship-error" className="app-field-error" role="alert">{relationshipError}</small>}</label>
              
              
              <div className="student-family-checks" role="group" aria-label="Guardian contact roles">
                <button type="button" className="student-family-check-option" role="checkbox" aria-checked={primaryContact} disabled={busy} onClick={() => setPrimaryContact(value => !value)}>
                  <span className="student-family-check-mark" aria-hidden="true">{primaryContact ? "✓" : ""}</span>
                  <span><strong>Primary contact</strong><small>First person the school should contact for routine communication. Only one active guardian can be primary; selecting this replaces the previous primary contact for this student.</small></span>
                </button>
                <button type="button" className="student-family-check-option" role="checkbox" aria-checked={emergencyContact} disabled={busy} onClick={() => setEmergencyContact(value => !value)}>
                  <span className="student-family-check-mark" aria-hidden="true">{emergencyContact ? "✓" : ""}</span>
                  <span><strong>Emergency contact</strong><small>Person the school may contact if the student is ill, injured, or there is an urgent situation. A guardian can be both primary and emergency contact.</small></span>
                </button>
              </div>
              
              <button type="submit" className="primary" disabled={busy || linksQuery.isLoading || linksQuery.isError || guardiansQuery.isLoading || guardiansQuery.isError}>{linkGuardian.isPending ? "Linking…" : "Link guardian"}</button>
              <button type="button" className="student-link-button" onClick={() => { setShowCreateGuardian(value => !value); setNewGuardianNameError(""); setNewGuardianEmailError(""); setNewGuardianFieldErrors({}); }}>Create a new guardian contact</button>
            </form>
            {showCreateGuardian && (
              <form className="student-family-create-form student-family-create-form--new" onSubmit={saveGuardian} noValidate>
                <h4>New guardian contact</h4>
                <label><FieldLabel label="Full name" required hint="Enter the guardian’s full name as provided by the family. Maximum 200 characters." /><input name="guardian_full_name" disabled={busy} value={newGuardianName} aria-invalid={Boolean(newGuardianNameError)} aria-describedby={newGuardianNameError ? "student-guardian-name-error" : undefined} onChange={event => { setNewGuardianName(event.target.value); setNewGuardianNameError(""); }} placeholder="Guardian full name"/>{newGuardianNameError && <small id="student-guardian-name-error" className="app-field-error" role="alert">{newGuardianNameError}</small>}</label>
                <label><FieldLabel label="Mobile number" hint="Optional. Must be unique within this school. If already used by another guardian, use another number or leave this field blank." /><input disabled={busy} value={newGuardianMobile} aria-invalid={Boolean(newGuardianFieldErrors.mobile_number)} aria-describedby={newGuardianFieldErrors.mobile_number ? "new-guardian-mobile-error" : undefined} onChange={event => { setNewGuardianMobile(event.target.value); setNewGuardianFieldErrors(current => ({...current,mobile_number:""})); }} placeholder="Mobile number"/>{newGuardianFieldErrors.mobile_number && <small id="new-guardian-mobile-error" className="app-field-error" role="alert">{newGuardianFieldErrors.mobile_number}</small>}</label>
                <label><FieldLabel label="Email address" hint="Optional. Enter a valid email address; maximum 254 characters." /><input name="guardian_email_address" disabled={busy} type="email" value={newGuardianEmail} aria-invalid={Boolean(newGuardianEmailError)} aria-describedby={newGuardianEmailError ? "student-guardian-email-error" : undefined} onChange={event => { setNewGuardianEmail(event.target.value); setNewGuardianEmailError(""); }} placeholder="guardian@example.com"/>{newGuardianEmailError && <small id="student-guardian-email-error" className="app-field-error" role="alert">{newGuardianEmailError}</small>}</label>
                <label><FieldLabel label="Alternate mobile number" hint="Optional secondary contact number. Maximum 30 characters." /><input disabled={busy} value={newGuardianAlternateMobile} aria-invalid={Boolean(newGuardianFieldErrors.alternate_mobile_number)} aria-describedby={newGuardianFieldErrors.alternate_mobile_number ? "new-guardian-alt-mobile-error" : undefined} onChange={event => { setNewGuardianAlternateMobile(event.target.value); setNewGuardianFieldErrors(current => ({...current,alternate_mobile_number:""})); }} placeholder="Optional alternate number"/>{newGuardianFieldErrors.alternate_mobile_number && <small id="new-guardian-alt-mobile-error" className="app-field-error" role="alert">{newGuardianFieldErrors.alternate_mobile_number}</small>}</label>
                <label><FieldLabel label="Occupation" hint="Optional. Enter the guardian’s occupation. Maximum 120 characters." /><input disabled={busy} value={newGuardianOccupation} aria-invalid={Boolean(newGuardianFieldErrors.occupation)} aria-describedby={newGuardianFieldErrors.occupation ? "new-guardian-occupation-error" : undefined} onChange={event => { setNewGuardianOccupation(event.target.value); setNewGuardianFieldErrors(current => ({...current,occupation:""})); }} placeholder="e.g. Teacher, Business owner"/>{newGuardianFieldErrors.occupation && <small id="new-guardian-occupation-error" className="app-field-error" role="alert">{newGuardianFieldErrors.occupation}</small>}</label>
                <label><FieldLabel label="Education" hint="Optional highest education information. Maximum 120 characters." /><input disabled={busy} value={newGuardianEducation} aria-invalid={Boolean(newGuardianFieldErrors.education)} aria-describedby={newGuardianFieldErrors.education ? "new-guardian-education-error" : undefined} onChange={event => { setNewGuardianEducation(event.target.value); setNewGuardianFieldErrors(current => ({...current,education:""})); }} placeholder="Highest education (optional)"/>{newGuardianFieldErrors.education && <small id="new-guardian-education-error" className="app-field-error" role="alert">{newGuardianFieldErrors.education}</small>}</label>
                <label><FieldLabel label="Workplace / organization" hint="Optional employer or organization name. Maximum 160 characters." /><input disabled={busy} value={newGuardianWorkplace} aria-invalid={Boolean(newGuardianFieldErrors.workplace_name)} aria-describedby={newGuardianFieldErrors.workplace_name ? "new-guardian-workplace-error" : undefined} onChange={event => { setNewGuardianWorkplace(event.target.value); setNewGuardianFieldErrors(current => ({...current,workplace_name:""})); }} placeholder="Organization name (optional)"/>{newGuardianFieldErrors.workplace_name && <small id="new-guardian-workplace-error" className="app-field-error" role="alert">{newGuardianFieldErrors.workplace_name}</small>}</label>
                
                <button type="submit" className="secondary" disabled={busy}>{createGuardian.isPending ? "Saving…" : "Save guardian contact"}</button>
              </form>
            )}
            <Modal
              open={pendingRevokeID > 0}
              title="Revoke guardian relationship"
              description={`Revoke the link for ${visibleLinks.find(link => link.id === pendingRevokeID)?.guardian_name ?? "this guardian"}? The guardian contact and other students’ links will not be deleted. This student’s relationship history will be preserved.`}
              onClose={() => { if (!busy) { setPendingRevokeID(0); setRevokeReasonError(""); } }}
              closeDisabled={revokeLink.isPending}
              initialFocusSelector='[placeholder="Explain why this link is being revoked"]'
            >
              <form className="student-revoke-form" onSubmit={event => { event.preventDefault(); void confirmRevoke(); }} noValidate>
                <label><FieldLabel label="Reason for revocation" required hint="Explain why this guardian relationship is being revoked. Maximum 500 characters; the reason is retained in the audit/history." /><input autoFocus value={revokeReason} aria-invalid={Boolean(revokeReasonError)} aria-describedby={revokeReasonError ? "student-guardian-revoke-reason-error" : undefined} onChange={event => { setRevokeReason(event.target.value); setRevokeReasonError(""); }} placeholder="Explain why this link is being revoked"/>{revokeReasonError && <small id="student-guardian-revoke-reason-error" className="app-field-error" role="alert">{revokeReasonError}</small>}</label>
                <div className="app-modal-actions">
                  <button type="button" className="app-modal-cancel" onClick={() => { setPendingRevokeID(0); setRevokeReasonError(""); }} disabled={busy}>Cancel</button>
                  <button type="submit" className="app-modal-confirm" disabled={busy}>{revokeLink.isPending ? "Revoking…" : "Confirm revoke"}</button>
                </div>
              </form>
            </Modal>
          </>
        )}
        {!canManage && <p className="student-address-note">View-only access. Guardian records can be changed only for active students and require guardian management permission.</p>}
      </section>

      <section className="student-family-section student-family-section--related">
        <div className="student-family-heading"><div><h3>Other students sharing a guardian</h3><p>This is derived from active guardian links. It does not assume a biological sibling relationship.</p></div></div>
        {!canReadRelatedStudents ? <p className="student-address-note">Basic student read permission is required to view related student records.</p> : relatedQuery.isLoading ? <p className="student-address-note">Loading related students…</p> :
          relatedQuery.isError ? <div className="student-feedback error" role="alert"><p>{relatedQuery.error.message}</p><button type="button" className="student-secondary" onClick={() => void relatedQuery.refetch()} disabled={relatedQuery.isFetching}>Retry loading related students</button></div> :
          relatedStudents.length === 0 ? <p className="student-address-note">No other students share an active guardian with this student.</p> :
          <div className="student-family-list">
            {relatedStudents.map(item => (
              <article className="student-family-card" key={item.student_id}>
                <div>
                  <strong>{item.full_name}</strong>
                  <span>{item.admission_number || "No current-year admission number"}{item.class_name ? " · " + item.class_name : ""}{item.section_name ? " · " + item.section_name : ""}</span>
                  <small>Shared guardian: {item.shared_guardian_names.join(", ")}</small>
                </div>
              </article>
            ))}
          </div>
        }
      </section>
      <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={onClose} disabled={busy}>Close</button></div>
      <ConfirmDialog
        open={confirmSharedGuardianSave}
        title="Update shared guardian profile?"
        description="These changes update the guardian’s shared contact and profile record for every student linked to this guardian, not only the student currently open. Continue only after confirming the family details."
        confirmLabel="Update all linked records"
        pending={updateGuardian.isPending}
        error={editGuardianError}
        onConfirm={() => void confirmSaveEditedGuardian()}
        onCancel={() => { if (!updateGuardian.isPending) setConfirmSharedGuardianSave(false); }}
      />
    </Modal>
  );
}
