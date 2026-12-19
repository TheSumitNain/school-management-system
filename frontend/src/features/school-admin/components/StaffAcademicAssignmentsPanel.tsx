import { useEffect, useState } from "react";
import { formatSchoolDateOnly, formatSchoolTimestamp } from "../../../shared/date/schoolDate";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { ArrowUpRight } from "lucide-react";
import { getClassInchargeAssignments, getTeacherSubjectAssignments, type ClassInchargeAssignment, type TeacherSubjectAssignment, type StaffRecord } from "../api";

type Props = { staff: StaffRecord; permissions: string[]; onOpenWorkspace: () => void };

function formatDate(value: string | null | undefined, timeZone: string | null, timestamp = false) {
  if (!value) return "Date not recorded";
  return timestamp ? formatSchoolTimestamp(value, timeZone) : formatSchoolDateOnly(value);
}

export function StaffAcademicAssignmentsPanel({ staff, permissions, onOpenWorkspace }: Props) {
  const { timeZone, configured } = useSchoolTimezone();
  const today = configured && timeZone ? new Intl.DateTimeFormat("en-CA", { timeZone, year: "numeric", month: "2-digit", day: "2-digit" }).format(new Date()) : "";
  const canReadSubjects = permissions.includes("teacher_assignments.read");
  const canReadIncharges = permissions.includes("class_incharge_assignments.read");
  const [subjects, setSubjects] = useState<TeacherSubjectAssignment[]>([]);
  const [incharges, setIncharges] = useState<ClassInchargeAssignment[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [reloadKey, setReloadKey] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    setLoading(true);
    setError("");
    // Never leave the previous employee's assignments visible while the next profile loads.
    setSubjects([]);
    setIncharges([]);
    const jobs: Promise<unknown>[] = [];
    if (canReadSubjects) jobs.push(getTeacherSubjectAssignments({ teacherPrincipalID: staff.principal_id }, controller.signal).then(result => { if (!controller.signal.aborted) setSubjects(result.assignments); }));
    else setSubjects([]);
    if (canReadIncharges) jobs.push(getClassInchargeAssignments(undefined, controller.signal, staff.principal_id).then(result => { if (!controller.signal.aborted) setIncharges(result.assignments); }));
    else setIncharges([]);
    if (jobs.length === 0) {
      setLoading(false);
      return () => controller.abort();
    }
    Promise.all(jobs).catch(reason => {
      if (!controller.signal.aborted) setError(reason instanceof Error ? reason.message : "Unable to load this employee's academic assignments.");
    }).finally(() => {
      if (!controller.signal.aborted) setLoading(false);
    });
    return () => controller.abort();
  }, [staff.principal_id, canReadSubjects, canReadIncharges, reloadKey]);

  const visibleSubjects = canReadSubjects ? subjects : [];
  const visibleIncharges = canReadIncharges ? incharges : [];
  const assignmentStatus = (item: { effective_from: string; effective_to?: string | null; revoked_at?: string | null }) =>
    item.revoked_at ? "Revoked" : !today ? "Date status unavailable" : item.effective_from.slice(0, 10) > today ? "Scheduled" :
      item.effective_to && item.effective_to.slice(0, 10) < today ? "Expired" : "Active";
  const activeCount = visibleSubjects.filter(item => assignmentStatus(item) === "Active").length +
    visibleIncharges.filter(item => assignmentStatus(item) === "Active").length;
  const historyCount = visibleSubjects.length + visibleIncharges.length - activeCount;
  return <section className="staff-records-panel staff-academic-profile">
    <div className="staff-records-heading staff-academic-profile-heading"><div><h3>Academic assignments</h3><p>Assignments linked to {staff.full_name || staff.username}. Revoked records remain visible as history.</p></div>{(canReadSubjects || canReadIncharges) && <button type="button" className="staff-navigation-button" onClick={onOpenWorkspace}>Open assignments workspace<ArrowUpRight size={14} aria-hidden="true"/></button>}</div>
    {!canReadSubjects && !canReadIncharges ? <p className="staff-record-empty">You do not have permission to view academic assignments.</p> : loading ? <p role="status">Loading academic assignments…</p> : error ? <div className="staff-record-error" role="alert"><span>{error}</span><button type="button" onClick={() => setReloadKey(value => value + 1)}>Try again</button></div> : <>
      <div className="staff-assignment-summary"><span className="is-active"><strong>{activeCount}</strong><small>Active assignments</small></span><span className="is-history"><strong>{historyCount}</strong><small>Scheduled / expired / revoked</small></span></div>
      {canReadSubjects && <div className="staff-record-group"><div className="staff-record-group-heading"><h4>Subject teaching</h4><span>{subjects.length} records</span></div>{subjects.length === 0 ? <p className="staff-record-empty">No subject teaching assignments recorded.</p> : subjects.map(item => <article className="staff-record-card" key={item.id}><div><strong>{item.subject_name}</strong><span>{item.class_name} · {item.section_name} · Academic year #{item.academic_year_id}</span><small>Effective {formatDate(item.effective_from, timeZone)} – {item.effective_to ? formatDate(item.effective_to, timeZone) : "Ongoing"} · Assigned {formatDate(item.assigned_at, timeZone, true)}</small></div><span className={assignmentStatus(item) === "Active" ? "staff-record-status verified" : "staff-record-status inactive"}>{assignmentStatus(item) === "Revoked" ? `Revoked · ${formatDate(item.revoked_at, timeZone, true)}` : assignmentStatus(item)}</span></article>)}</div>}
      {canReadIncharges && <div className="staff-record-group"><div className="staff-record-group-heading"><h4>Class in-charge</h4><span>{incharges.length} records</span></div>{incharges.length === 0 ? <p className="staff-record-empty">No class in-charge assignments recorded.</p> : incharges.map(item => <article className="staff-record-card" key={item.id}><div><strong>{item.class_name} · {item.section_name}</strong><span>Academic year #{item.academic_year_id}</span><small>Effective {formatDate(item.effective_from, timeZone)} – {item.effective_to ? formatDate(item.effective_to, timeZone) : "Ongoing"} · Assigned {formatDate(item.assigned_at, timeZone, true)}</small></div><span className={assignmentStatus(item) === "Active" ? "staff-record-status verified" : "staff-record-status inactive"}>{assignmentStatus(item) === "Revoked" ? `Revoked · ${formatDate(item.revoked_at, timeZone, true)}` : assignmentStatus(item)}</span></article>)}</div>}
    </>}
  </section>;
}
