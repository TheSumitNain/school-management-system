import { useEffect, useMemo, useState, type FormEvent } from "react";
import { notifyToast } from "../../../shared/notifications";
import { ApiError } from "../../../lib/api";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { Modal } from "../../../shared/components/Modal";
import type { PlatformSchool } from "../api";
import { useUpdatePlatformSchoolTimezoneMutation } from "../queries";

type Props = {
  schools: PlatformSchool[];
  isLoading: boolean;
  error: unknown;
  onRetry: () => void;
};

export function SchoolTimezoneManagement({ schools, isLoading, error, onRetry }: Props) {
  const [selectedSchoolID, setSelectedSchoolID] = useState<number | null>(null);
  const [configurationFilter, setConfigurationFilter] = useState<"all" | "unresolved" | "invalid" | "validated">("all");
  const [timezone, setTimezone] = useState("");
  const [reason, setReason] = useState("");
  const [fieldError, setFieldError] = useState("");
  const [confirmationOpen, setConfirmationOpen] = useState(false);
  const [pendingChange, setPendingChange] = useState<{ schoolID: number; timezone: string; reason: string; expectedPreviousTimezone: string | null } | null>(null);
  const updateTimezone = useUpdatePlatformSchoolTimezoneMutation();

  const selectedSchool = useMemo(
    () => schools.find(school => school.id === selectedSchoolID) ?? null,
    [schools, selectedSchoolID],
  );
  const timezoneCounts = useMemo(() => ({
    unresolved: schools.filter(school => !school.timezone_configured).length,
    invalid: schools.filter(school => school.timezone_configured && !school.timezone_valid).length,
    validated: schools.filter(school => school.timezone_configured && school.timezone_valid).length,
    activeNeedsReview: schools.filter(school => school.status === "active" && (!school.timezone_configured || !school.timezone_valid)).length,
    nonActiveNeedsReview: schools.filter(school => school.status !== "active" && (!school.timezone_configured || !school.timezone_valid)).length,
  }), [schools]);
  const visibleSchools = useMemo(() => schools.filter(school => {
    if (configurationFilter === "unresolved") return !school.timezone_configured;
    if (configurationFilter === "invalid") return school.timezone_configured && !school.timezone_valid;
    if (configurationFilter === "validated") return school.timezone_configured && school.timezone_valid;
    return true;
  }), [schools, configurationFilter]);

  useEffect(() => {
    if (!schools.some(school => school.id === selectedSchoolID)) {
      const firstNeedsReview = schools.find(school => !school.timezone_configured || !school.timezone_valid);
      setSelectedSchoolID(firstNeedsReview?.id ?? schools[0]?.id ?? null);
    }
  }, [schools, selectedSchoolID]);

  useEffect(() => {
    setTimezone(selectedSchool?.timezone ?? "");
    setReason("");
    setFieldError("");
    setConfirmationOpen(false);
    setPendingChange(null);
  }, [selectedSchool?.id, selectedSchool?.timezone]);

  async function save(confirmed: boolean) {
    if (!pendingChange) return;
    try {
      const result = await updateTimezone.mutateAsync({ schoolID: pendingChange.schoolID, timezone: pendingChange.timezone, reason: pendingChange.reason, expected_previous_timezone: pendingChange.expectedPreviousTimezone, confirmed });
      const update = result.timezone_update;
      setConfirmationOpen(false);
      setPendingChange(null);
      setReason("");
      setTimezone(update.timezone);
      notifyToast("success", update.changed ? `School timezone updated to ${update.timezone}.` : "School timezone is already configured with this value.");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to update school timezone.";
      if (error instanceof ApiError && error.status === 409 && message.toLowerCase().includes("changed after")) {
        setConfirmationOpen(false);
        setPendingChange(null);
        onRetry();
      }
      if (error instanceof ApiError && error.fieldErrors.reason) setFieldError(error.fieldErrors.reason);
      notifyToast("error", message);
    }
  }

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedSchool) return;
    const normalizedTimezone = timezone;
    const normalizedReason = reason.trim();
    if (!normalizedTimezone || normalizedTimezone !== normalizedTimezone.trim()) {
      setFieldError("Enter an IANA timezone identifier without leading or trailing spaces.");
      return;
    }
    if (Array.from(normalizedReason).length < 10 || Array.from(normalizedReason).length > 500) {
      setFieldError("Enter a reason between 10 and 500 characters.");
      return;
    }
    setFieldError("");
    setPendingChange({ schoolID: selectedSchool.id, timezone: normalizedTimezone, reason: normalizedReason, expectedPreviousTimezone: selectedSchool.timezone });
    if (selectedSchool.timezone && selectedSchool.timezone !== normalizedTimezone) {
      setConfirmationOpen(true);
      return;
    }
    void save(false);
  }

  return (
    <section className="platform-timezone-panel">
      <div className="platform-form-title">
        <div><h2>School timezone configuration</h2><p>Set the IANA timezone used by each school. Existing values are checked against both the application and PostgreSQL timezone databases. Unresolved or invalid schools must be reviewed individually; no timezone is inferred from location.</p></div>
      </div>
      {isLoading ? <div className="table-message">Loading schools…</div>
        : error ? <div className="table-message error-text">{error instanceof Error ? error.message : "Unable to load schools."}<button type="button" className="platform-inline-button" onClick={onRetry}>Retry</button></div>
        : !schools.length ? <div className="table-message">No schools are available.</div>
        : <>
          <div className="platform-timezone-summary" aria-label="Timezone reconciliation summary">
            <div><b>{timezoneCounts.unresolved}</b><span>Unresolved</span></div>
            <div><b>{timezoneCounts.invalid}</b><span>Invalid identifier</span></div>
            <div><b>{timezoneCounts.validated}</b><span>Validated</span></div>
            <div><b>{timezoneCounts.activeNeedsReview}</b><span>Active schools needing review</span></div>
            <div><b>{timezoneCounts.nonActiveNeedsReview}</b><span>Inactive / pending needing review</span></div>
            <div><b>{schools.length}</b><span>Total schools</span></div>
          </div>
          <label className="platform-timezone-filter"><FieldLabel label="Filter schools" />
            <select value={configurationFilter} onChange={event => setConfigurationFilter(event.target.value as typeof configurationFilter)}>
              <option value="all">All schools</option>
              <option value="unresolved">Unresolved</option>
              <option value="invalid">Invalid identifier</option>
              <option value="validated">Validated</option>
            </select>
          </label>
          <div className="table-scroll">
            <table>
              <thead><tr><th>School</th><th>Status</th><th>Timezone</th><th>Configuration</th></tr></thead>
              <tbody>{visibleSchools.map(school => <tr key={school.id}>
                <td><b>{school.name}</b><small className="platform-subtext">{school.code} · #{school.id}</small></td>
                <td><span className={`pill ${school.status === "active" ? "active" : "inactive"}`}>{school.status}</span></td>
                <td>{school.timezone ?? "—"}</td>
                <td><span className={`pill ${!school.timezone_configured ? "inactive" : school.timezone_valid ? "active" : "inactive"}`}>{!school.timezone_configured ? "Unresolved" : school.timezone_valid ? "Validated" : "Invalid identifier"}</span></td>
              </tr>)}</tbody>
            </table>
            {!visibleSchools.length && <div className="table-message">No schools match this timezone configuration filter.</div>}
          </div>
          <form className="platform-timezone-form" onSubmit={submit} noValidate>
            <label><FieldLabel label="School" required />
              <select value={selectedSchoolID ?? ""} onChange={event => setSelectedSchoolID(Number(event.target.value) || null)}>
                {schools.map(school => <option key={school.id} value={school.id}>{school.name} · {school.code}</option>)}
              </select>
            </label>
            <label><FieldLabel label="School timezone (IANA)" required />
              <input value={timezone} onChange={event => { setTimezone(event.target.value); setFieldError(""); }} autoCapitalize="none" spellCheck={false} placeholder="e.g. Asia/Kolkata" required />
              <small>Examples: Asia/Kolkata, Asia/Dubai, Europe/London. Use the school’s actual timezone.</small>
            </label>
            <label><FieldLabel label="Reason and verification evidence" required />
              <textarea value={reason} onChange={event => { setReason(event.target.value); setFieldError(""); }} minLength={10} maxLength={500} rows={3} placeholder="Record who at the school confirmed the timezone, the verification date, and the reason for this setting." required />
              <small>Include the confirmation source and date (for example, School Admin confirmation on 2026-12-08). Do not paste passwords or sensitive documents. {reason.trim().length}/500 characters · 10 minimum</small>
            </label>
            {fieldError && <small className="app-field-error" role="alert">{fieldError}</small>}
            <button type="submit" className="primary" disabled={!selectedSchool || updateTimezone.isPending}>{updateTimezone.isPending ? "Updating…" : "Review timezone update"}</button>
          </form>
        </>}
      <Modal open={confirmationOpen} title="Confirm school timezone change" description="Changing an existing timezone affects how future school-local dates and scheduled actions are interpreted. Existing DATE values and stored UTC timestamps will not be rewritten." onClose={() => { if (!updateTimezone.isPending) { setConfirmationOpen(false); setPendingChange(null); } }} closeDisabled={updateTimezone.isPending}>
        {selectedSchool && pendingChange && <div className="platform-timezone-confirmation">
          <p><b>{selectedSchool.name}</b> ({selectedSchool.code})</p>
          <p>Current timezone: <b>{selectedSchool.timezone}</b></p>
          <p>New timezone: <b>{pendingChange.timezone}</b></p>
          <p>Reason: {pendingChange.reason}</p>
          <div className="app-modal-actions">
            <button type="button" className="app-modal-cancel" onClick={() => { setConfirmationOpen(false); setPendingChange(null); }} disabled={updateTimezone.isPending}>Cancel</button>
            <button type="button" className="primary" onClick={() => void save(true)} disabled={updateTimezone.isPending}>{updateTimezone.isPending ? "Updating…" : "Confirm timezone change"}</button>
          </div>
        </div>}
      </Modal>
    </section>
  );
}
