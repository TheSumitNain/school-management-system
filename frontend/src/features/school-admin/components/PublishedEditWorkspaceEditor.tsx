import { useEffect, useMemo, useState } from "react";
import {
  applyPublishedEditWorkspace,
  openPublishedEditWorkspace,
  discardPublishedEditWorkspace,
  getPublishedEditWorkspace,
  mutatePublishedEditWorkspaceAllocation,
  mutatePublishedEditWorkspaceConfiguration,
  mutatePublishedEditWorkspaceMetadata,
  mutatePublishedEditWorkspacePeriod,
  previewPublishedEditWorkspaceApply,
  type PublishedEditWorkspaceImpact,
  type PublishedEditWorkspaceSnapshot,
  type StudentSection,
  type TeacherSubjectAssignment,
} from "../api";
import "./PublishedEditWorkspaceEditor.css";

type Props = {
  sourceVersionID: number;
  academicYearID: number;
  sections: StudentSection[];
  assignments: TeacherSubjectAssignment[];
  onClosed: (outcome: "applied" | "discarded") => void;
  onClose: () => void;
};

const dayNames = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];
const errorMessage = (error: unknown) => error instanceof Error ? error.message : "The workspace request could not be completed.";

export function PublishedEditWorkspaceEditor({ sourceVersionID, academicYearID, sections, assignments, onClosed, onClose }: Props) {
  const [workspace, setWorkspace] = useState<PublishedEditWorkspaceSnapshot | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [name, setName] = useState("");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [newTimingSetName, setNewTimingSetName] = useState("");
  const [periodDraft, setPeriodDraft] = useState({ id: 0, timing_set_id: "", period_number: "", name: "", starts_at: "", ends_at: "", is_break: false });
  const [allocationDraft, setAllocationDraft] = useState({ id: 0, section_id: "", assignment_id: "", period_id: "", day_of_week: "1", room: "" });
  const [effectiveDate, setEffectiveDate] = useState("");
  const [preview, setPreview] = useState<PublishedEditWorkspaceImpact | null>(null);
  const [reason, setReason] = useState("");

  async function loadSnapshot(workspaceID: string) {
    const result = await getPublishedEditWorkspace(workspaceID);
    const next = result.workspace;
    setWorkspace(next);
    setName(next.version.name);
    setStartDate(next.version.start_date);
    setEndDate(next.version.end_date);
    setEffectiveDate(current => current >= next.version.start_date && current <= next.version.end_date ? current : next.version.start_date);
    setPreview(null);
  }

  useEffect(() => {
    let alive = true;
    setLoading(true);
    setError("");
    openPublishedEditWorkspace(sourceVersionID, academicYearID)
      .then(async result => {
        if (!alive) return;
        const snapshot = await getPublishedEditWorkspace(result.workspace.id);
        if (!alive) return;
        setWorkspace(snapshot.workspace);
        setName(snapshot.workspace.version.name);
        setStartDate(snapshot.workspace.version.start_date);
        setEndDate(snapshot.workspace.version.end_date);
        setEffectiveDate(snapshot.workspace.version.start_date);
      })
      .catch(problem => { if (alive) setError(errorMessage(problem)); })
      .finally(() => { if (alive) setLoading(false); });
    return () => { alive = false; };
  }, [sourceVersionID, academicYearID]);

  const workingDays = useMemo(() => new Set((workspace?.weekdays ?? []).filter(day => day.day_state === "working").map(day => day.iso_weekday)), [workspace]);
  const activeAssignments = useMemo(
    () => assignments.filter(item => !item.revoked_at && !item.effective_to),
    [assignments],
  );
  const availableSections = workspace && workspace.version.scope_type === "section_override"
    ? sections.filter(section => section.id === workspace.version.section_id)
    : sections;
  const availableAssignments = activeAssignments.filter(item => !allocationDraft.section_id || item.section_id === Number(allocationDraft.section_id));
  const periodsForSelectedDay = (workspace?.periods ?? []).filter(period =>
    !period.is_break && period.timing_set_id === workspace?.weekdays.find(day => day.iso_weekday === Number(allocationDraft.day_of_week))?.timing_set_id,
  );

  async function mutate(task: (revision: number, id: string) => Promise<unknown>) {
    if (!workspace || saving) return;
    setSaving(true);
    setError("");
    setPreview(null);
    try {
      await task(workspace.content_revision, workspace.id);
      await loadSnapshot(workspace.id);
    } catch (problem) {
      setError(errorMessage(problem));
    } finally {
      setSaving(false);
    }
  }

  async function saveMetadata() {
    if (!workspace) return;
    if (!name.trim() || name.trim().length > 120 || !startDate || !endDate || endDate < startDate) {
      setError("Enter a valid timetable name and inclusive Start Date–End Date.");
      return;
    }
    await mutate((revision, id) => mutatePublishedEditWorkspaceMetadata(id, {
      expected_content_revision: revision, name: name.trim(), start_date: startDate, end_date: endDate,
    }));
  }

  async function setWeekday(day: number, enabled: boolean) {
    const current = workspace?.weekdays.find(item => item.iso_weekday === day);
    const defaultSet = workspace?.timing_sets[0]?.id ?? null;
    await mutate((revision, id) => mutatePublishedEditWorkspaceConfiguration(id, {
      expected_content_revision: revision, operation: "weekday_set", iso_weekday: day,
      day_state: enabled ? "working" : "non_working",
      weekday_timing_set_id: enabled ? (current?.timing_set_id ?? defaultSet) : null,
    }));
  }

  async function setWeekdayTimingSet(day: number, timingSetID: number) {
    await mutate((revision, id) => mutatePublishedEditWorkspaceConfiguration(id, {
      expected_content_revision: revision, operation: "weekday_set", iso_weekday: day,
      day_state: "working", weekday_timing_set_id: timingSetID,
    }));
  }

  async function createTimingSet() {
    if (!newTimingSetName.trim()) return;
    await mutate((revision, id) => mutatePublishedEditWorkspaceConfiguration(id, {
      expected_content_revision: revision, operation: "timing_set_create",
      name: newTimingSetName.trim(), sort_order: (workspace?.timing_sets.length ?? 0) + 1,
    }));
    setNewTimingSetName("");
  }

  async function renameTimingSet(id: number, currentName: string, sortOrder: number) {
    const nextName = window.prompt("Timing set name", currentName);
    if (nextName === null || !nextName.trim()) return;
    await mutate((revision, workspaceID) => mutatePublishedEditWorkspaceConfiguration(workspaceID, {
      expected_content_revision: revision, operation: "timing_set_update",
      timing_set_id: id, name: nextName.trim(), sort_order: sortOrder,
    }));
  }

  async function removeTimingSet(id: number) {
    if (!window.confirm("Delete this timing set? It must not be used by any weekday or period.")) return;
    await mutate((revision, workspaceID) => mutatePublishedEditWorkspaceConfiguration(workspaceID, {
      expected_content_revision: revision, operation: "timing_set_delete", timing_set_id: id,
    }));
  }

  function openPeriod(period?: PublishedEditWorkspaceSnapshot["periods"][number], timingSetID?: number) {
    setPeriodDraft({
      id: period?.id ?? 0, timing_set_id: String(period?.timing_set_id ?? timingSetID ?? workspace?.timing_sets[0]?.id ?? ""),
      period_number: String(period?.period_number ?? ((workspace?.periods.filter(item => item.timing_set_id === (timingSetID ?? workspace?.timing_sets[0]?.id)).length ?? 0) + 1)),
      name: period?.name ?? "", starts_at: period?.starts_at ?? "", ends_at: period?.ends_at ?? "", is_break: period?.is_break ?? false,
    });
  }

  async function savePeriod() {
    if (!workspace) return;
    const number = Number(periodDraft.period_number);
    if (!Number.isInteger(number) || number < 1 || !periodDraft.timing_set_id || !periodDraft.name.trim()
      || !periodDraft.starts_at || !periodDraft.ends_at || periodDraft.ends_at <= periodDraft.starts_at) {
      setError("Enter a valid period number, timing set, name and time range.");
      return;
    }
    const operation = periodDraft.id ? "update" : "create";
    await mutate((revision, id) => mutatePublishedEditWorkspacePeriod(id, {
      expected_content_revision: revision, operation, ...(periodDraft.id ? { period_id: periodDraft.id } : {}),
      timing_set_id: Number(periodDraft.timing_set_id), period_number: number, name: periodDraft.name.trim(),
      starts_at: periodDraft.starts_at, ends_at: periodDraft.ends_at, is_break: periodDraft.is_break,
    }));
    setPeriodDraft({ id: 0, timing_set_id: "", period_number: "", name: "", starts_at: "", ends_at: "", is_break: false });
  }

  async function removePeriod(id: number) {
    if (!window.confirm("Delete this period? Allocated periods cannot be deleted.")) return;
    await mutate((revision, workspaceID) => mutatePublishedEditWorkspacePeriod(workspaceID, {
      expected_content_revision: revision, operation: "delete", period_id: id,
    }));
  }

  function openAllocation(entry?: PublishedEditWorkspaceSnapshot["entries"][number], slot?: { day: number; periodID: number }) {
    setAllocationDraft({
      id: entry?.id ?? 0, section_id: String(entry?.section_id ?? availableSections[0]?.id ?? ""),
      assignment_id: String(entry?.teacher_subject_assignment_id ?? ""),
      period_id: String(entry?.period_id ?? slot?.periodID ?? ""),
      day_of_week: String(entry?.day_of_week ?? slot?.day ?? 1), room: entry?.room ?? "",
    });
  }

  async function saveAllocation() {
    if (!workspace) return;
    const assignment = activeAssignments.find(item => item.id === Number(allocationDraft.assignment_id));
    const period = workspace.periods.find(item => item.id === Number(allocationDraft.period_id));
    const day = Number(allocationDraft.day_of_week);
    const weekday = workspace.weekdays.find(item => item.iso_weekday === day);
    if (!assignment || !period || period.is_break || !weekday || weekday.day_state !== "working" || period.timing_set_id !== weekday.timing_set_id
      || assignment.section_id !== Number(allocationDraft.section_id)) {
      setError("Choose an active section assignment, a working weekday and a matching teaching period.");
      return;
    }
    await mutate((revision, id) => mutatePublishedEditWorkspaceAllocation(id, {
      expected_content_revision: revision, operation: allocationDraft.id ? "update" : "create",
      ...(allocationDraft.id ? { entry_id: allocationDraft.id } : {}),
      section_id: assignment.section_id, subject_id: assignment.subject_id,
      teacher_principal_id: assignment.teacher_principal_id, teacher_subject_assignment_id: assignment.id,
      period_id: period.id, day_of_week: day, room: allocationDraft.room.trim() || null,
    }));
    setAllocationDraft({ id: 0, section_id: "", assignment_id: "", period_id: "", day_of_week: "1", room: "" });
  }

  async function removeAllocation(id: number) {
    if (!window.confirm("Remove this timetable allocation? Allocations with substitution history are protected.")) return;
    await mutate((revision, workspaceID) => mutatePublishedEditWorkspaceAllocation(workspaceID, {
      expected_content_revision: revision, operation: "delete", entry_id: id,
    }));
  }

  async function runPreview() {
    if (!workspace) return;
    if (!effectiveDate || effectiveDate < startDate || effectiveDate > endDate) {
      setError("Choose an effective date within the configured Start Date–End Date.");
      return;
    }
    setSaving(true);
    setError("");
    try {
      const result = await previewPublishedEditWorkspaceApply(workspace.id, {
        expected_content_revision: workspace.content_revision, effective_from: effectiveDate,
      });
      setPreview(result.preview);
    } catch (problem) {
      setError(errorMessage(problem));
      setPreview(null);
    } finally {
      setSaving(false);
    }
  }

  async function applyWorkspace() {
    if (!workspace || !preview?.can_apply || preview.effective_from !== effectiveDate || saving) return;
    if (!window.confirm(`Apply this timetable from ${effectiveDate}? The currently Published timetable will be replaced atomically.`)) return;
    setSaving(true);
    setError("");
    try {
      await applyPublishedEditWorkspace(workspace.id, {
        expected_content_revision: workspace.content_revision, effective_from: effectiveDate, reason: reason.trim() || undefined,
      });
      onClosed("applied");
    } catch (problem) {
      // Keep the exact preview payload so a retry can retrieve the durable Apply result
      // if the first response was lost after the transaction committed.
      setError(errorMessage(problem));
    } finally {
      setSaving(false);
    }
  }

  async function discardWorkspace() {
    if (!workspace || saving || !window.confirm("Discard all staged edits? The currently Published timetable will remain unchanged.")) return;
    setSaving(true);
    setError("");
    try {
      await discardPublishedEditWorkspace(workspace.id);
      onClosed("discarded");
    } catch (problem) {
      setError(errorMessage(problem));
    } finally {
      setSaving(false);
    }
  }

  if (loading) return <section className="timetable-workspace-editor"><p>Opening a private editing workspace…</p></section>;
  if (!workspace) return <section className="timetable-workspace-editor" role="alert"><p>{error || "The editing workspace could not be opened."}</p><button type="button" onClick={onClose}>Close</button></section>;

  return <section className="timetable-workspace-editor" aria-label="Published timetable editing workspace">
    <header className="timetable-workspace-editor-heading">
      <div><h3>Edit Published timetable</h3><p>The live timetable remains Published until you successfully Apply these staged changes.</p></div>
      <div><span>Revision {workspace.content_revision}</span> <button type="button" disabled={saving} onClick={onClose}>Close editor</button></div>
    </header>
    {error && <div className="timetable-workspace-editor-error" role="alert"><span>{error}</span><button type="button" disabled={saving} onClick={() => void loadSnapshot(workspace.id)}>Reload staged changes</button></div>}

    <section className="timetable-workspace-editor-section">
      <h4>Timetable details</h4>
      <div className="timetable-workspace-editor-fields">
        <label>Name<input value={name} maxLength={120} onChange={event => setName(event.target.value)}/></label>
        <label>Start Date<input type="date" value={startDate} onChange={event => { setStartDate(event.target.value); setPreview(null); }}/></label>
        <label>End Date<input type="date" value={endDate} min={startDate || undefined} onChange={event => { setEndDate(event.target.value); setPreview(null); }}/></label>
        <button type="button" disabled={saving} onClick={() => void saveMetadata()}>Save details</button>
      </div>
    </section>

    <section className="timetable-workspace-editor-section">
      <h4>Working days and timing sets</h4>
      <div className="timetable-workspace-weekdays">
        {dayNames.map((day, index) => {
          const isoDay = index + 1;
          const config = workspace.weekdays.find(item => item.iso_weekday === isoDay);
          const isWorking = config?.day_state === "working";
          return <div key={isoDay} className="timetable-workspace-weekday">
            <label><input type="checkbox" checked={isWorking} disabled={saving || !config || config.day_state === "out_of_scope"} onChange={event => void setWeekday(isoDay, event.target.checked)}/>{day}</label>
            {isWorking && <select value={String(config?.timing_set_id ?? "")} disabled={saving} onChange={event => void setWeekdayTimingSet(isoDay, Number(event.target.value))}>
              {workspace.timing_sets.map(set => <option key={set.id} value={set.id}>{set.name}</option>)}
            </select>}
          </div>;
        })}
      </div>
      <div className="timetable-workspace-editor-inline">
        <input aria-label="New timing set name" placeholder="New timing set name" value={newTimingSetName} onChange={event => setNewTimingSetName(event.target.value)}/>
        <button type="button" disabled={saving || !newTimingSetName.trim()} onClick={() => void createTimingSet()}>Add timing set</button>
      </div>
      <ul className="timetable-workspace-timing-sets">{workspace.timing_sets.map(set => <li key={set.id}>
        <span>{set.name}</span><button type="button" disabled={saving} onClick={() => void renameTimingSet(set.id, set.name, set.sort_order)}>Rename</button>
        <button type="button" disabled={saving} onClick={() => void removeTimingSet(set.id)}>Delete</button>
      </li>)}</ul>
    </section>

    <section className="timetable-workspace-editor-section">
      <h4>Periods</h4>
      <div className="timetable-workspace-period-form">
        <select aria-label="Period timing set" value={periodDraft.timing_set_id} onChange={event => setPeriodDraft(current => ({ ...current, timing_set_id: event.target.value }))}>
          <option value="">Timing set</option>{workspace.timing_sets.map(set => <option key={set.id} value={set.id}>{set.name}</option>)}
        </select>
        <input aria-label="Period number" type="number" min="1" value={periodDraft.period_number} placeholder="No." onChange={event => setPeriodDraft(current => ({ ...current, period_number: event.target.value }))}/>
        <input aria-label="Period name" value={periodDraft.name} placeholder="Period name" onChange={event => setPeriodDraft(current => ({ ...current, name: event.target.value }))}/>
        <input aria-label="Period starts at" type="time" value={periodDraft.starts_at} onChange={event => setPeriodDraft(current => ({ ...current, starts_at: event.target.value }))}/>
        <input aria-label="Period ends at" type="time" value={periodDraft.ends_at} onChange={event => setPeriodDraft(current => ({ ...current, ends_at: event.target.value }))}/>
        <label><input type="checkbox" checked={periodDraft.is_break} onChange={event => setPeriodDraft(current => ({ ...current, is_break: event.target.checked }))}/>Break</label>
        <button type="button" disabled={saving} onClick={() => void savePeriod()}>{periodDraft.id ? "Save period" : "Add period"}</button>
        {periodDraft.id > 0 && <button type="button" disabled={saving} onClick={() => setPeriodDraft({ id: 0, timing_set_id: "", period_number: "", name: "", starts_at: "", ends_at: "", is_break: false })}>Cancel edit</button>}
      </div>
      {workspace.timing_sets.map(set => <div key={set.id} className="timetable-workspace-period-group"><b>{set.name}</b>
        <table><thead><tr><th>No.</th><th>Period</th><th>Time</th><th>Type</th><th>Actions</th></tr></thead><tbody>
          {workspace.periods.filter(period => period.timing_set_id === set.id).sort((a,b) => a.period_number-b.period_number).map(period => <tr key={period.id}>
            <td>{period.period_number}</td><td>{period.name}</td><td>{period.starts_at}–{period.ends_at}</td><td>{period.is_break ? "Break" : "Teaching"}</td>
            <td><button type="button" disabled={saving} onClick={() => openPeriod(period)}>Edit</button><button type="button" disabled={saving} onClick={() => void removePeriod(period.id)}>Delete</button></td>
          </tr>)}
        </tbody></table>
      </div>)}
    </section>

    <section className="timetable-workspace-editor-section">
      <h4>Timetable allocations</h4>
      <div className="timetable-workspace-allocation-form">
        <select aria-label="Allocation section" value={allocationDraft.section_id} onChange={event => setAllocationDraft(current => ({ ...current, section_id: event.target.value, assignment_id: "" }))}>
          <option value="">Class / section</option>{availableSections.map(section => <option key={section.id} value={section.id}>{section.class_name} · {section.name}</option>)}
        </select>
        <select aria-label="Teacher subject assignment" value={allocationDraft.assignment_id} onChange={event => setAllocationDraft(current => ({ ...current, assignment_id: event.target.value }))}>
          <option value="">Teacher · subject</option>{availableAssignments.map(item => <option key={item.id} value={item.id}>{item.subject_name} · {item.teacher_username}</option>)}
        </select>
        <select aria-label="Allocation weekday" value={allocationDraft.day_of_week} onChange={event => setAllocationDraft(current => ({ ...current, day_of_week: event.target.value, period_id: "" }))}>
          {dayNames.map((day,index) => <option key={day} value={index+1} disabled={!workingDays.has(index+1)}>{day}</option>)}
        </select>
        <select aria-label="Allocation period" value={allocationDraft.period_id} onChange={event => setAllocationDraft(current => ({ ...current, period_id: event.target.value }))}>
          <option value="">Teaching period</option>{periodsForSelectedDay.map(period => <option key={period.id} value={period.id}>P{period.period_number} · {period.name}</option>)}
        </select>
        <input aria-label="Allocation room" value={allocationDraft.room} placeholder="Room (optional)" maxLength={80} onChange={event => setAllocationDraft(current => ({ ...current, room: event.target.value }))}/>
        <button type="button" disabled={saving} onClick={() => void saveAllocation()}>{allocationDraft.id ? "Save allocation" : "Add allocation"}</button>
        {allocationDraft.id > 0 && <button type="button" disabled={saving} onClick={() => setAllocationDraft({ id: 0, section_id: "", assignment_id: "", period_id: "", day_of_week: "1", room: "" })}>Cancel edit</button>}
      </div>
      <div className="timetable-workspace-weekly-grid">
        {workspace.timing_sets.map(set => {
          const days = workspace.weekdays.filter(day => day.day_state === "working" && day.timing_set_id === set.id).sort((a,b) => a.iso_weekday-b.iso_weekday);
          const setPeriods = workspace.periods.filter(period => period.timing_set_id === set.id).sort((a,b) => a.period_number-b.period_number);
          if (!days.length) return null;
          return <div key={set.id} className="timetable-workspace-period-group">
            <b>{set.name}</b>
            <table><thead><tr><th scope="col">Period / Time</th>{days.map(day => <th scope="col" key={day.iso_weekday}>{dayNames[day.iso_weekday - 1]}</th>)}</tr></thead>
              <tbody>{setPeriods.map(period => <tr key={period.id}>
                <th scope="row"><div className="timetable-workspace-grid-period"><b>P{period.period_number} · {period.name}</b><span>{period.starts_at}–{period.ends_at}{period.is_break ? " · Break" : ""}</span><div><button type="button" disabled={saving} onClick={() => openPeriod(period)}>Edit</button><button type="button" disabled={saving} onClick={() => void removePeriod(period.id)}>Delete</button></div></div></th>
                {days.map(day => {
                  const items = workspace.entries.filter(entry => entry.day_of_week === day.iso_weekday && entry.period_id === period.id)
                    .sort((a,b) => a.class_name.localeCompare(b.class_name) || a.section_name.localeCompare(b.section_name));
                  return <td key={day.iso_weekday}>
                    {period.is_break ? <span className="timetable-workspace-break-label">Break</span> : <>
                      {items.map(entry => <article key={entry.id} className="timetable-workspace-grid-entry">
                        <b>{entry.subject_name}</b><span>{entry.class_name} · {entry.section_name}</span><span>{entry.teacher_username}{entry.room ? ` · ${entry.room}` : ""}</span>
                        <div><button type="button" disabled={saving} onClick={() => openAllocation(entry)}>Edit</button><button type="button" disabled={saving || entry.has_substitution_history} title={entry.has_substitution_history ? "Substitution history protects this allocation" : "Delete allocation"} onClick={() => void removeAllocation(entry.id)}>Delete</button></div>
                      </article>)}
                      <button type="button" className="timetable-workspace-grid-add" disabled={saving || !availableSections.length} onClick={() => openAllocation(undefined, { day: day.iso_weekday, periodID: period.id })}>+ Add class</button>
                    </>}
                  </td>;
                })}
              </tr>)}</tbody>
            </table>
          </div>;
        })}
      </div>
    </section>

    <section className="timetable-workspace-editor-section">
      <h4>Review and apply</h4>
      <div className="timetable-workspace-editor-fields">
        <label>Effective date<input type="date" value={effectiveDate} min={startDate || undefined} max={endDate || undefined} onChange={event => { setEffectiveDate(event.target.value); setPreview(null); }}/></label>
        <label>Reason (optional)<input value={reason} maxLength={500} onChange={event => setReason(event.target.value)} placeholder="Reason for replacing this timetable"/></label>
        <button type="button" disabled={saving} onClick={() => void runPreview()}>Preview changes</button>
      </div>
      {preview && <div className="timetable-workspace-preview" aria-live="polite">
        <b>{preview.can_apply ? "Ready to apply" : "Cannot apply yet"}</b>
        <p>Effective from {preview.effective_from} · {(preview.affected_dates ?? []).length} affected dates · {(preview.affected_sections ?? []).length} sections</p>
        {(preview.conflicts ?? []).length > 0 && <div><b>Conflicts</b><ul>{preview.conflicts.map((item,index) => <li key={index}>{item.date}: {(item.conflict.resource_types ?? []).join(", ")} conflict at {item.conflict.starts_at}–{item.conflict.ends_at}</li>)}</ul></div>}
        {(preview.blockers ?? []).length > 0 && <div><b>Blockers</b><ul>{preview.blockers.map((item,index) => <li key={index}>{item.date}: {item.message}</li>)}</ul></div>}
        {(preview.warnings ?? []).length > 0 && <div><b>Warnings</b><ul>{preview.warnings.map((item,index) => <li key={index}>{item}</li>)}</ul></div>}
        <button type="button" disabled={saving || !preview.can_apply} onClick={() => void applyWorkspace()}>Apply timetable</button>
      </div>}
    </section>

    <footer className="timetable-workspace-editor-footer">
      <button type="button" disabled={saving} onClick={() => void discardWorkspace()}>Discard edits</button>
      <span>The source Published timetable is unchanged until Apply succeeds.</span>
    </footer>
  </section>;
}
