import { useCallback, useEffect, useRef, useState } from "react";
import { getCurrentTimetableYear, getOperationalTimetableWeek, type TimetableEntry, type OperationalTimetableWeek } from "../api";
import type { StaffRecord } from "../api";
import { StaffRefreshButton } from "./StaffRefreshButton";
import { CalendarDays } from "lucide-react";

type Props = { staff: StaffRecord };

const weekdays = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];

export function StaffWorkloadPanel({ staff }: Props) {
  const [entries, setEntries] = useState<TimetableEntry[]>([]);
  const [periods, setPeriods] = useState<OperationalTimetableWeek["periods"]>([]);
  const [yearName, setYearName] = useState("");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const requestController = useRef<AbortController | null>(null);

  const load = useCallback(async () => {
    requestController.current?.abort();
    const controller = new AbortController();
    requestController.current = controller;
    const { signal } = controller;
    setLoading(true);
    setError("");
    try {
      const current = await getCurrentTimetableYear(signal);
      const result = await getOperationalTimetableWeek(current.academic_year.id, 0, undefined, signal, staff.principal_id);
      if (signal.aborted) return;
      setYearName(current.academic_year.name);
      setEntries((result.timetable.entries ?? []).filter(entry => entry.teacher_principal_id === staff.principal_id));
      setPeriods(result.timetable.periods ?? []);
    } catch (cause) {
      if (signal.aborted) return;
      setError(cause instanceof Error ? cause.message : "Unable to load this staff member's timetable.");
      setEntries([]);
      setPeriods([]);
    } finally {
      if (!signal.aborted) setLoading(false);
    }
  }, [staff.principal_id]);

  useEffect(() => {
    void load();
    return () => requestController.current?.abort();
  }, [load]);

  const dailyWorkload = weekdays.map((day, index) => {
    const dayEntries = entries
      .filter(entry => entry.day_of_week === index + 1)
      .sort((a, b) => a.period_number - b.period_number);
    return {
      day,
      periods: dayEntries.length,
      sections: new Set(dayEntries.map(entry => entry.section_id)).size,
      subjects: new Set(dayEntries.map(entry => entry.subject_id)).size,
      first: dayEntries[0]?.period_name ?? "—",
      last: dayEntries[dayEntries.length - 1]?.period_name ?? "—",
    };
  });
  const busiestDay = dailyWorkload.reduce((best, day) => day.periods > best.periods ? day : best, dailyWorkload[0]);
  const teachingDays = dailyWorkload.filter(day => day.periods > 0).length;
  const sections = new Set(entries.map(entry => entry.section_id)).size;
  const subjects = new Set(entries.map(entry => entry.subject_id)).size;
  const uniquePeriods = Array.from(new Map(periods.map(period => [period.id, period])).values())
    .sort((a, b) => a.period_number - b.period_number);

  return (
    <section className="staff-workload-panel">
      <div className="staff-records-heading staff-workload-heading">
        <div><h3>Teaching workload</h3><p>{yearName ? `Published timetable · ${yearName}` : "Published timetable for the current academic year."}</p></div>
        <StaffRefreshButton className="staff-secondary-button" onClick={() => void load()} loading={loading}/>
      </div>
      {loading ? <p className="staff-record-empty" role="status">Loading teacher-scoped timetable…</p>
        : error ? <div className="staff-record-error" role="alert"><span>{error}</span><button type="button" onClick={() => void load()}>Retry</button></div>
        : <>
          <div className="staff-workload-summary">
            <article data-tone="info"><span>Scheduled periods</span><strong>{entries.length}</strong></article>
            <article data-tone="info"><span>Teaching days</span><strong>{teachingDays}</strong></article>
            <article data-tone="info"><span>Sections</span><strong>{sections}</strong></article>
            <article data-tone="info"><span>Subjects</span><strong>{subjects}</strong></article>
            <article data-tone={busiestDay.periods ? "warning" : "neutral"}><span>Busiest day</span><strong className="staff-workload-summary-text">{busiestDay.periods ? busiestDay.day : "—"}</strong><small>{busiestDay.periods ? `${busiestDay.periods} scheduled periods` : "No scheduled classes"}</small></article>
          </div>
          <div className="staff-workload-report">
            <div><h4>Weekly workload report</h4><p>Scheduled teaching periods grouped by weekday. Counts use the date-effective timetable for this week.</p></div>
            <div className="staff-workload-table-wrap"><table className="staff-workload-table">
              <thead><tr><th>Day</th><th>Periods</th><th>Sections</th><th>Subjects</th><th>First period</th><th>Last period</th></tr></thead>
              <tbody>{dailyWorkload.map(day => <tr key={day.day}><th scope="row">{day.day}</th><td><strong className={day.periods > 0 ? "staff-workload-count is-scheduled" : "staff-workload-count is-empty"}>{day.periods}</strong></td><td><strong className={day.sections > 0 ? "staff-workload-count is-context" : "staff-workload-count is-empty"}>{day.sections}</strong></td><td><strong className={day.subjects > 0 ? "staff-workload-count is-context" : "staff-workload-count is-empty"}>{day.subjects}</strong></td><td>{day.first}</td><td>{day.last}</td></tr>)}</tbody>
              <tfoot><tr><th scope="row">Weekly total</th><td>{entries.length}</td><td>{sections}</td><td>{subjects}</td><td colSpan={2}>Current week</td></tr></tfoot>
            </table></div>
          </div>
          {periods.length === 0 ? <p className="staff-record-empty">No published teaching periods are scheduled for this staff member this week.</p>
            : <div className="staff-workload-grid-wrap"><table className="staff-workload-grid">
              <thead><tr><th>Period</th>{weekdays.map(day => <th key={day}>{day}</th>)}</tr></thead>
              <tbody>{uniquePeriods.map(period => <tr key={period.id}>
                <th scope="row"><strong>{period.period_number}. {period.name}</strong><small>{period.starts_at}–{period.ends_at}</small></th>
                {weekdays.map((day, index) => {
                  const available = periods.find(item => item.id === period.id && item.day_of_week === index + 1);
                  const entry = entries.find(item => item.period_id === period.id && item.day_of_week === index + 1);
                  return <td key={day} className={!available ? "unscheduled" : entry ? "scheduled" : "unscheduled"}>
                    {!available ? <span>—</span> : available.is_break ? <span>Break</span> : entry ? <span><strong>{entry.subject_name}</strong><small>{entry.class_name} · {entry.section_name}</small></span> : <span>Unscheduled</span>}
                  </td>;
                })}
              </tr>)}</tbody>
            </table></div>}
          {entries.length === 0 && <div className="staff-workload-empty-state" role="status"><CalendarDays size={19} aria-hidden="true"/><div><strong>No timetable scheduled</strong><span>No published teaching periods are assigned to this staff member for {yearName || "the current academic year"}.</span></div></div>}
          <p className="staff-workload-note">The report describes scheduled teaching load only. Unscheduled timetable slots are planning context; they do not confirm teacher availability, working days, or permission to assign another class. Approved leave and substitute coverage are not included in this timetable-only report.</p>
        </>}
    </section>
  );
}
