import { useEffect, useState, type FormEvent } from "react";
import { ApiError } from "../../../lib/api";
import { DatePicker } from "../../../shared/components/DatePicker";
import { schoolDateValueForTimezone } from "../../../shared/date/schoolDate";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { Modal } from "../../../shared/components/Modal";
import { Select } from "../../../shared/components/Select";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { notifyToast } from "../../../shared/notifications";
import type { StudentProfile } from "../api";
import {
  useSaveSchoolStudentMedicalDetailsMutation,
  useSaveSchoolStudentPhysicalDetailsMutation,
  useSchoolStudentMedicalDetailsQuery,
  useSchoolStudentPhysicalDetailsQuery,
} from "../queries";

type Props = {
  student: StudentProfile;
  canUpdate: boolean;
  onClose: () => void;
};

type Section = "medical" | "physical";

function textValue(value?: string | null) {
  return value ?? "";
}

function characterCount(value: string) {
  return Array.from(value).length;
}

function numberValue(value?: number | null) {
  return value == null ? "" : String(value);
}
function dateLabel(value?: string | null, calendarDate = false) {
  if (!value) return "—";
  // DATE columns are serialized from Go time.Time as midnight timestamps; retain
  // their calendar day instead of applying the viewer's timezone offset.
  const dateOnly = calendarDate
    ? /^(\d{4})-(\d{2})-(\d{2})(?:T00:00:00(?:\.0+)?(?:Z|\+00:00))?$/.exec(value)
    : null;
  const parsed = dateOnly
    ? new Date(Number(dateOnly[1]), Number(dateOnly[2]) - 1, Number(dateOnly[3]))
    : new Date(value);
  return Number.isNaN(parsed.getTime())
    ? value
    : new Intl.DateTimeFormat("en-IN", { dateStyle: "medium" }).format(parsed);
}

export function StudentHealthSection({ student, canUpdate, onClose }: Props) {
  const { timeZone, configured } = useSchoolTimezone();
  const todayDate = configured && timeZone ? schoolDateValueForTimezone(timeZone) : "";
  const [section, setSection] = useState<Section>("medical");
  const [bloodGroup, setBloodGroup] = useState("");
  const [allergies, setAllergies] = useState("");
  const [knownConditions, setKnownConditions] = useState("");
  const [ongoingMedications, setOngoingMedications] = useState("");
  const [emergencyNotes, setEmergencyNotes] = useState("");
  const [heightCM, setHeightCM] = useState("");
  const [weightKG, setWeightKG] = useState("");
  const [measuredOn, setMeasuredOn] = useState("");
  const [visionNotes, setVisionNotes] = useState("");
  const [physicalNotes, setPhysicalNotes] = useState("");
  const [medicalErrors, setMedicalErrors] = useState<{ allergies?: string; knownConditions?: string; ongoingMedications?: string; emergencyNotes?: string }>({});
  const [physicalErrors, setPhysicalErrors] = useState<{ heightCM?: string; weightKG?: string; measuredOn?: string; visionNotes?: string; physicalNotes?: string }>({});
  const [feedback, setFeedbackState] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const setFeedback = (next: typeof feedback) => {
    setFeedbackState(next?.kind === "error" ? next : null);
    if (next) notifyToast(next.kind === "success" && next.message.startsWith("No change to save") ? "info" : next.kind, next.message);
  };

  const medicalQuery = useSchoolStudentMedicalDetailsQuery(student.id, section === "medical");
  const physicalQuery = useSchoolStudentPhysicalDetailsQuery(student.id, section === "physical");
  // Background refetches with unchanged persisted values must not reset an
  // in-progress medical or measurement form.
  const medicalSnapshot = JSON.stringify(medicalQuery.data?.medical_details ? {
    blood_group: medicalQuery.data.medical_details.blood_group,
    allergies: medicalQuery.data.medical_details.allergies,
    known_conditions: medicalQuery.data.medical_details.known_conditions,
    ongoing_medications: medicalQuery.data.medical_details.ongoing_medications,
    emergency_medical_notes: medicalQuery.data.medical_details.emergency_medical_notes,
  } : null);
  const physicalSnapshot = JSON.stringify(physicalQuery.data?.physical_details ? {
    height_cm: physicalQuery.data.physical_details.height_cm,
    weight_kg: physicalQuery.data.physical_details.weight_kg,
    measured_on: physicalQuery.data.physical_details.measured_on,
    vision_notes: physicalQuery.data.physical_details.vision_notes,
    physical_notes: physicalQuery.data.physical_details.physical_notes,
  } : null);
  const saveMedical = useSaveSchoolStudentMedicalDetailsMutation();
  const savePhysical = useSaveSchoolStudentPhysicalDetailsMutation();
  const busy = saveMedical.isPending || savePhysical.isPending;
  const savedMedical = medicalQuery.data?.medical_details;
  const medicalUnchanged = (savedMedical?.blood_group ?? "") === bloodGroup &&
    (savedMedical?.allergies ?? "") === allergies.trim() &&
    (savedMedical?.known_conditions ?? "") === knownConditions.trim() &&
    (savedMedical?.ongoing_medications ?? "") === ongoingMedications.trim() &&
    (savedMedical?.emergency_medical_notes ?? "") === emergencyNotes.trim();
  const savedPhysical = physicalQuery.data?.physical_details;
  const currentHeight = heightCM.trim() ? Number(heightCM) : null;
  const currentWeight = weightKG.trim() ? Number(weightKG) : null;
  const physicalUnchanged = Boolean(savedPhysical && savedPhysical.id > 0 &&
    (savedPhysical.height_cm ?? null) === currentHeight &&
    (savedPhysical.weight_kg ?? null) === currentWeight &&
    (savedPhysical.measured_on ?? "").slice(0, 10) === measuredOn &&
    (savedPhysical.vision_notes ?? "") === visionNotes.trim() &&
    (savedPhysical.physical_notes ?? "") === physicalNotes.trim());

  useEffect(() => {
    if (section !== "medical") return;
    const details = medicalQuery.data?.medical_details;
    setBloodGroup(textValue(details?.blood_group));
    setAllergies(textValue(details?.allergies));
    setKnownConditions(textValue(details?.known_conditions));
    setOngoingMedications(textValue(details?.ongoing_medications));
    setEmergencyNotes(textValue(details?.emergency_medical_notes));
    setMedicalErrors({});
  }, [student.id, section, medicalSnapshot]);

  useEffect(() => {
    if (section !== "physical") return;
    const details = physicalQuery.data?.physical_details;
    setHeightCM(numberValue(details?.height_cm));
    setWeightKG(numberValue(details?.weight_kg));
    setMeasuredOn(textValue(details?.measured_on).slice(0, 10));
    setVisionNotes(textValue(details?.vision_notes));
    setPhysicalNotes(textValue(details?.physical_notes));
    setPhysicalErrors({});
  }, [student.id, section, physicalSnapshot]);

  useEffect(() => {
    setFeedback(null);
    setMedicalErrors({});
    setPhysicalErrors({});
  }, [student.id]);

  async function submitMedical(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canUpdate || medicalQuery.isLoading || medicalQuery.isError) return;
    const errors: typeof medicalErrors = {};
    if (characterCount(allergies.trim()) > 2000) errors.allergies = "Use no more than 2,000 characters.";
    if (characterCount(knownConditions.trim()) > 2000) errors.knownConditions = "Use no more than 2,000 characters.";
    if (characterCount(ongoingMedications.trim()) > 2000) errors.ongoingMedications = "Use no more than 2,000 characters.";
    if (characterCount(emergencyNotes.trim()) > 2000) errors.emergencyNotes = "Use no more than 2,000 characters.";
    setMedicalErrors(errors);
    if (Object.keys(errors).length > 0) return;
    const current = medicalQuery.data?.medical_details;
    const unchanged = current
      ? (current.blood_group ?? "") === bloodGroup &&
        (current.allergies ?? "") === allergies.trim() &&
        (current.known_conditions ?? "") === knownConditions.trim() &&
        (current.ongoing_medications ?? "") === ongoingMedications.trim() &&
        (current.emergency_medical_notes ?? "") === emergencyNotes.trim()
      : !bloodGroup && !allergies.trim() && !knownConditions.trim() &&
        !ongoingMedications.trim() && !emergencyNotes.trim();
    if (unchanged) {
      setFeedback({ kind: "success", message: "No change to save." });
      return;
    }
    try {
      await saveMedical.mutateAsync({
        studentID: student.id,
        input: {
          blood_group: bloodGroup || null,
          allergies: allergies.trim() || null,
          known_conditions: knownConditions.trim() || null,
          ongoing_medications: ongoingMedications.trim() || null,
          emergency_medical_notes: emergencyNotes.trim() || null,
        },
      });
      setFeedback({ kind: "success", message: "Medical details saved." });
    } catch (error) {
      const serverErrors = error instanceof ApiError ? error.fieldErrors : {};
      const mappedErrors: typeof medicalErrors = {
        ...(serverErrors.allergies ? { allergies: serverErrors.allergies } : {}),
        ...(serverErrors.known_conditions ? { knownConditions: serverErrors.known_conditions } : {}),
        ...(serverErrors.ongoing_medications ? { ongoingMedications: serverErrors.ongoing_medications } : {}),
        ...(serverErrors.emergency_medical_notes ? { emergencyNotes: serverErrors.emergency_medical_notes } : {}),
      };
      if (Object.keys(mappedErrors).length > 0) {
        setMedicalErrors(current => ({ ...current, ...mappedErrors }));
        setFeedback(null);
        return;
      }
      setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Medical details could not be saved." });
    }
  }

  async function submitPhysical(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!canUpdate || physicalQuery.isLoading || physicalQuery.isError) return;
    const errors: { heightCM?: string; weightKG?: string; measuredOn?: string; visionNotes?: string; physicalNotes?: string } = {};
    const height = heightCM.trim() ? Number(heightCM) : null;
    const weight = weightKG.trim() ? Number(weightKG) : null;
    if (height !== null && (!Number.isFinite(height) || height < 20 || height > 250)) {
      errors.heightCM = "Height must be between 20 and 250 cm.";
    } else if (height !== null && Math.abs(height * 100 - Math.round(height * 100)) > 1e-8) {
      errors.heightCM = "Use no more than 2 decimal places.";
    }
    if (weight !== null && (!Number.isFinite(weight) || weight < 1 || weight > 300)) {
      errors.weightKG = "Weight must be between 1 and 300 kg.";
    } else if (weight !== null && Math.abs(weight * 100 - Math.round(weight * 100)) > 1e-8) {
      errors.weightKG = "Use no more than 2 decimal places.";
    }
    if (characterCount(visionNotes.trim()) > 1000) errors.visionNotes = "Use no more than 1,000 characters.";
    if (characterCount(physicalNotes.trim()) > 2000) errors.physicalNotes = "Use no more than 2,000 characters.";
    const hasPhysicalDetails = height !== null || weight !== null || Boolean(visionNotes.trim() || physicalNotes.trim());
    if (!hasPhysicalDetails) errors.measuredOn = "Enter at least one physical detail to add a measurement record.";
    else if (!measuredOn) errors.measuredOn = "Measurement date is required.";
    else if (!todayDate) errors.measuredOn = "Configure the school timezone before recording a measurement date.";
    else if (measuredOn > todayDate) errors.measuredOn = "Measurement date cannot be in the future.";
    setPhysicalErrors(errors);
    if (Object.keys(errors).length > 0) return;
    const current = physicalQuery.data?.physical_details;
    if (current && current.id > 0 &&
      (current.height_cm ?? null) === height &&
      (current.weight_kg ?? null) === weight &&
      (current.measured_on ?? "").slice(0, 10) === measuredOn &&
      (current.vision_notes ?? "") === visionNotes.trim() &&
      (current.physical_notes ?? "") === physicalNotes.trim()) {
      setFeedback({ kind: "success", message: "No change to save. A new measurement is recorded only when details or date change." });
      return;
    }
    try {
      await savePhysical.mutateAsync({
        studentID: student.id,
        input: {
          height_cm: height,
          weight_kg: weight,
          measured_on: measuredOn,
          vision_notes: visionNotes.trim() || null,
          physical_notes: physicalNotes.trim() || null,
        },
      });
      setFeedback({ kind: "success", message: "Physical details saved." });
    } catch (error) {
      const measuredOnError = error instanceof ApiError ? error.fieldErrors.measured_on : undefined;
      if (measuredOnError) {
        setPhysicalErrors(current => ({ ...current, measuredOn: measuredOnError }));
        setFeedback(null);
        return;
      }
      setFeedback({ kind: "error", message: error instanceof Error ? error.message : "Physical details could not be saved." });
    }
  }

  return (
    <Modal
      open
      title="Medical & Physical Details"
      description={student.full_name + " · Restricted student information; access is audited."}
      onClose={onClose}
      closeDisabled={busy}
    >
      <p className="student-health-privacy-note">Optional school-entered information only. This section does not create medical diagnoses or automated health assessments. Teachers do not have access to these records.</p>
      <div className="student-address-tabs" role="group" aria-label="Health profile section">
        <button type="button" className={section === "medical" ? "active" : ""} aria-pressed={section === "medical"} onClick={() => { setSection("medical"); setFeedback(null); }}>Medical details</button>
        <button type="button" className={section === "physical" ? "active" : ""} aria-pressed={section === "physical"} onClick={() => { setSection("physical"); setFeedback(null); setPhysicalErrors({}); }}>Physical details</button>
      </div>
      {section === "medical" ? (
        <form className="student-address-form" onSubmit={submitMedical} noValidate>
          {medicalQuery.isLoading ? <p className="student-address-note">Loading restricted medical details…</p> :
            medicalQuery.isError ? <div className="student-feedback error" role="alert"><p>{medicalQuery.error.message}</p><button type="button" className="student-secondary" onClick={() => void medicalQuery.refetch()} disabled={medicalQuery.isFetching}>Retry loading medical details</button></div> :
            <>
              <div className="student-health-grid">
                <label><FieldLabel label="Blood group" hint="Optional. Choose the blood group only when it has been confirmed by the family or a reliable record." /><Select ariaLabel="Blood group" value={bloodGroup} disabled={!canUpdate || busy} onChange={setBloodGroup} placeholder="Select blood group" options={["A+","A-","B+","B-","AB+","AB-","O+","O-"].map(value => ({value,label:value}))}/></label>
                <label><FieldLabel label="Allergies" hint="Optional. Record only information provided by the family; maximum 2,000 characters." /><textarea disabled={!canUpdate || busy} rows={3} value={allergies} aria-invalid={Boolean(medicalErrors.allergies)} aria-describedby={medicalErrors.allergies ? "student-allergies-error" : undefined} onChange={event => { setAllergies(event.target.value); setMedicalErrors(current => ({...current,allergies:undefined})); }} placeholder="Record known allergies, if any"/>{medicalErrors.allergies && <small id="student-allergies-error" className="app-field-error" role="alert">{medicalErrors.allergies}</small> }</label>
                <label><FieldLabel label="Known medical conditions" hint="Optional. Record school-relevant information provided by the family; do not enter an unverified diagnosis. Maximum 2,000 characters." /><textarea disabled={!canUpdate || busy} rows={3} value={knownConditions} aria-invalid={Boolean(medicalErrors.knownConditions)} aria-describedby={medicalErrors.knownConditions ? "student-conditions-error" : undefined} onChange={event => { setKnownConditions(event.target.value); setMedicalErrors(current => ({...current,knownConditions:undefined})); }} placeholder="Record school-relevant conditions, if any"/>{medicalErrors.knownConditions && <small id="student-conditions-error" className="app-field-error" role="alert">{medicalErrors.knownConditions}</small> }</label>
                <label><FieldLabel label="Ongoing medications" hint="Optional. Record medication information provided by the family. Maximum 2,000 characters." /><textarea disabled={!canUpdate || busy} rows={3} value={ongoingMedications} aria-invalid={Boolean(medicalErrors.ongoingMedications)} aria-describedby={medicalErrors.ongoingMedications ? "student-medications-error" : undefined} onChange={event => { setOngoingMedications(event.target.value); setMedicalErrors(current => ({...current,ongoingMedications:undefined})); }} placeholder="Record medication information provided by the family"/>{medicalErrors.ongoingMedications && <small id="student-medications-error" className="app-field-error" role="alert">{medicalErrors.ongoingMedications}</small> }</label>
                <label className="wide"><FieldLabel label="Emergency medical notes" hint="Optional. Keep notes concise and limited to information needed for an emergency. Maximum 2,000 characters." /><textarea disabled={!canUpdate || busy} rows={3} value={emergencyNotes} aria-invalid={Boolean(medicalErrors.emergencyNotes)} aria-describedby={medicalErrors.emergencyNotes ? "student-emergency-notes-error" : undefined} onChange={event => { setEmergencyNotes(event.target.value); setMedicalErrors(current => ({...current,emergencyNotes:undefined})); }} placeholder="Only essential emergency information"/>{medicalErrors.emergencyNotes && <small id="student-emergency-notes-error" className="app-field-error" role="alert">{medicalErrors.emergencyNotes}</small> }</label>
              </div>
              {medicalQuery.data?.medical_details.history?.length ? <details className="student-health-history">
                <summary>Previous medical versions ({medicalQuery.data.medical_details.history.length})</summary>
                <div className="student-health-history-list">
                  {medicalQuery.data.medical_details.history.map(version => (
                    <article key={version.id}>
                      <strong>Version {version.version_number} · {dateLabel(version.changed_at)}</strong>
                      <dl>
                        <div><dt>Blood group</dt><dd>{version.blood_group || "—"}</dd></div>
                        <div><dt>Allergies</dt><dd>{version.allergies || "—"}</dd></div>
                        <div><dt>Known conditions</dt><dd>{version.known_conditions || "—"}</dd></div>
                        <div><dt>Ongoing medications</dt><dd>{version.ongoing_medications || "—"}</dd></div>
                        <div><dt>Emergency notes</dt><dd>{version.emergency_medical_notes || "—"}</dd></div>
                      </dl>
                    </article>
                  ))}
                </div>
              </details> : null}
              {!canUpdate && <p className="student-address-note">View-only access. An active student record and student update permission are required to edit these details.</p>}
              <div className="app-modal-actions">
                <button type="button" className="app-modal-cancel" onClick={onClose} disabled={busy}>Close</button>
                {canUpdate && <button className="primary" disabled={busy || medicalQuery.isLoading || medicalQuery.isError || medicalUnchanged}>{saveMedical.isPending ? "Saving…" : "Save medical details"}</button>}
              </div>
            </>
          }
        </form>
      ) : (
        <form className="student-address-form" onSubmit={submitPhysical} noValidate>
          {physicalQuery.isLoading ? <p className="student-address-note">Loading restricted physical details…</p> :
            physicalQuery.isError ? <div className="student-feedback error" role="alert"><p>{physicalQuery.error.message}</p><button type="button" className="student-secondary" onClick={() => void physicalQuery.refetch()} disabled={physicalQuery.isFetching}>Retry loading physical details</button></div> :
            <>
              <div className="student-health-grid">
                <label><FieldLabel label="Height (cm)" hint="Optional. Enter a measurement from 20 to 250 cm, using up to 2 decimal places." /><input type="number" min={20} max={250} step="0.01" disabled={!canUpdate || busy} value={heightCM} aria-invalid={Boolean(physicalErrors.heightCM)} aria-describedby={physicalErrors.heightCM ? "student-height-error" : undefined} onChange={event => { setHeightCM(event.target.value); setPhysicalErrors(current => ({...current,heightCM:undefined})); }} placeholder="e.g. 132.5"/>{physicalErrors.heightCM && <small id="student-height-error" className="app-field-error" role="alert">{physicalErrors.heightCM}</small>}</label>
                <label><FieldLabel label="Weight (kg)" hint="Optional. Enter a measurement from 1 to 300 kg, using up to 2 decimal places." /><input type="number" min={1} max={300} step="0.01" disabled={!canUpdate || busy} value={weightKG} aria-invalid={Boolean(physicalErrors.weightKG)} aria-describedby={physicalErrors.weightKG ? "student-weight-error" : undefined} onChange={event => { setWeightKG(event.target.value); setPhysicalErrors(current => ({...current,weightKG:undefined})); }} placeholder="e.g. 31.25"/>{physicalErrors.weightKG && <small id="student-weight-error" className="app-field-error" role="alert">{physicalErrors.weightKG}</small>}</label>
                <label><FieldLabel label="Measurement date" conditional hint="Required when recording any height, weight, vision note or physical note. Choose the date the measurement/details were recorded." /><DatePicker value={measuredOn} max={todayDate || undefined} onChange={value => { setMeasuredOn(value); setPhysicalErrors(current => ({...current,measuredOn:undefined})); }} ariaLabel="Measurement date" disabled={!canUpdate || !todayDate || busy} invalid={Boolean(physicalErrors.measuredOn)} describedBy={physicalErrors.measuredOn ? "student-measured-on-error" : undefined} placeholder="Choose measurement date"/>{!todayDate && <small className="student-address-note">Configure the school timezone before recording physical measurements.</small>}{physicalErrors.measuredOn && <small id="student-measured-on-error" className="app-field-error" role="alert">{physicalErrors.measuredOn}</small>}</label>
                <label><FieldLabel label="Vision notes" hint="Optional school-entered note; maximum 1,000 characters. Do not enter a diagnosis." /><textarea disabled={!canUpdate || busy} rows={3} value={visionNotes} aria-invalid={Boolean(physicalErrors.visionNotes)} aria-describedby={physicalErrors.visionNotes ? "student-vision-notes-error" : undefined} onChange={event => { setVisionNotes(event.target.value); setPhysicalErrors(current => ({...current,visionNotes:undefined})); }} placeholder="Optional vision-related notes"/>{physicalErrors.visionNotes && <small id="student-vision-notes-error" className="app-field-error" role="alert">{physicalErrors.visionNotes}</small> }</label>
                <label className="wide"><FieldLabel label="Physical notes" hint="Optional school-entered information provided by the family; maximum 2,000 characters." /><textarea disabled={!canUpdate || busy} rows={3} value={physicalNotes} aria-invalid={Boolean(physicalErrors.physicalNotes)} aria-describedby={physicalErrors.physicalNotes ? "student-physical-notes-error" : undefined} onChange={event => { setPhysicalNotes(event.target.value); setPhysicalErrors(current => ({...current,physicalNotes:undefined})); }} placeholder="Optional physical details provided by the family"/>{physicalErrors.physicalNotes && <small id="student-physical-notes-error" className="app-field-error" role="alert">{physicalErrors.physicalNotes}</small> }</label>
              </div>
              {physicalQuery.data?.physical_details.history && physicalQuery.data.physical_details.history.filter(record => record.id !== physicalQuery.data?.physical_details.id).length > 0 && <details className="student-health-history">
                <summary>Previous physical measurements ({physicalQuery.data.physical_details.history.filter(record => record.id !== physicalQuery.data?.physical_details.id).length})</summary>
                <div className="student-health-history-list">
                  {physicalQuery.data.physical_details.history.filter(record => record.id !== physicalQuery.data?.physical_details.id).map(record => (
                    <article key={record.id}>
                      <strong>Measured {dateLabel(record.measured_on, true)}</strong>
                      <dl>
                        <div><dt>Height</dt><dd>{record.height_cm == null ? "—" : record.height_cm + " cm"}</dd></div>
                        <div><dt>Weight</dt><dd>{record.weight_kg == null ? "—" : record.weight_kg + " kg"}</dd></div>
                        <div><dt>Vision notes</dt><dd>{record.vision_notes || "—"}</dd></div>
                        <div><dt>Physical notes</dt><dd>{record.physical_notes || "—"}</dd></div>
                      </dl>
                    </article>
                  ))}
                </div>
              </details>}
              {!canUpdate && <p className="student-address-note">View-only access. An active student record and student update permission are required to edit these details.</p>}
              <div className="app-modal-actions">
                <button type="button" className="app-modal-cancel" onClick={onClose} disabled={busy}>Close</button>
                {canUpdate && <button className="primary" disabled={busy || !todayDate || physicalQuery.isLoading || physicalQuery.isError || physicalUnchanged}>{savePhysical.isPending ? "Saving…" : "Save physical details"}</button>}
              </div>
            </>
          }
        </form>
      )}
    </Modal>
  );
}
