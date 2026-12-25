import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { createPortal } from "react-dom";
import { notifyToast } from "../../../shared/notifications";
import { ArrowDown, ArrowUp, CalendarClock, ChevronDown, ChevronUp, Pencil, Plus, RefreshCw, Trash2 } from "lucide-react";
import { Modal } from "../../../shared/components/Modal";
import { Select } from "../../../shared/components/Select";
import { DatePicker } from "../../../shared/components/DatePicker";
import {
  getSchoolAcademicYears, getCurrentTimetableYear, getSchoolSections, getTeacherSubjectAssignments, getMyTimetableSubstitutionCovers,
  getOperationalTimetableWeek, getTimetableVersions, createTimetableVersion, updateTimetableVersion, deleteTimetableVersion, getTimetableTimingSets, createTimetableTimingSet, getTimetableVersionWeekdays, getTimetableVersionReadiness, getTimetableVersionPeriods, saveTimetableTimingSetPeriod, updateTimetableTimingSetPeriod, getTimetableVersionEntries, saveTimetableVersionEntry, updateTimetableVersionEntry, deleteTimetableVersionEntry, deleteTimetableTimingSetPeriod, setTimetableVersionWeekdays, saveTimetablePeriod, updateTimetablePeriod, reorderTimetablePeriod, reorderTimetableTimingSetPeriod, createTimetableEntry, updateTimetableEntry, deleteTimetableEntry, publishTimetableVersion, scheduleTimetableVersionPublication, getTimetablePublicationAlerts, acknowledgeTimetablePublicationAlert, getTimetableVersionPublicationSchedules,
  type StudentAcademicYear, type StudentSection, type TeacherSubjectAssignment,
  type TimetablePeriod, type TimetableEntry, type OperationalTimetableWeek, type TimetableVersion, type TimetableTimingSet, type TimetableVersionWeekday, type TimetableVersionReadiness, type TimetablePublicationAlert, type TimetablePublicationSchedule, type StaffSubstitution,
} from "../api";
import "./TimetableManagementPage.css";

type Props = { permissions: string[] };
type Dialog = "period" | "entry" | null;
const weekdays = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];
const formatVersionDate = (value: string) => { const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value); if (!match) return value; const date = new Date(`${value}T00:00:00Z`); return `${match[3]}-${date.toLocaleDateString("en-IN", { month: "short", timeZone: "UTC" })}-${match[1]}`; };
const formatTimeWithMeridiem = (value: string) => {
  const match = /^(\d{2}):(\d{2})$/.exec(value);
  if (!match) return value;
  const hours = Number(match[1]);
  const minutes = Number(match[2]);
  const hour12 = hours % 12 || 12;
  return `${String(hour12).padStart(2, "0")}:${String(minutes).padStart(2, "0")} ${hours >= 12 ? "PM" : "AM"}`;
};
const errorText = (error: unknown) => error instanceof Error ? error.message : "The timetable request could not be completed.";
const isOngoingTimetableAssignment = (assignment: TeacherSubjectAssignment) => !assignment.revoked_at && assignment.effective_to == null;


type VersionTimePickerProps = { value: string; onChange: (value: string) => void; ariaLabel: string; disabled?: boolean; invalid?: boolean; describedBy?: string };

function VersionTimePicker({ value, onChange, ariaLabel, disabled = false, invalid = false, describedBy }: VersionTimePickerProps) {
  const [open, setOpen] = useState(false);
  const [popoverPosition, setPopoverPosition] = useState<{ top: number; left: number; width: number } | null>(null);
  const rootRef = useRef<HTMLDivElement>(null);
  const popoverRef = useRef<HTMLDivElement>(null);
  const match = /^(\d{2}):(\d{2})$/.exec(value);
  const currentHour = match ? Number(match[1]) : 9;
  const hour12 = currentHour % 12 || 12;
  const minute = match ? Number(match[2]) : 0;
  const meridiem = currentHour >= 12 ? "PM" : "AM";
  const display = match ? `${String(hour12).padStart(2, "0")}:${String(minute).padStart(2, "0")} ${meridiem}` : "Choose time";

  useEffect(() => {
    if (!open) return;
    const closeOutside = (event: PointerEvent) => {
      if (event.target instanceof Node && !rootRef.current?.contains(event.target) && !popoverRef.current?.contains(event.target)) setOpen(false);
    };
    const closeEscape = (event: KeyboardEvent) => { if (event.key === "Escape") setOpen(false); };
    document.addEventListener("pointerdown", closeOutside);
    document.addEventListener("keydown", closeEscape);
    return () => {
      document.removeEventListener("pointerdown", closeOutside);
      document.removeEventListener("keydown", closeEscape);
    };
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const updatePosition = () => {
      const rect = rootRef.current?.getBoundingClientRect();
      if (!rect) return;
      const width = Math.min(296, window.innerWidth - 32);
      const left = Math.max(16, Math.min(rect.left, window.innerWidth - width - 16));
      const estimatedHeight = 260;
      const top = rect.bottom + 5 + estimatedHeight > window.innerHeight && rect.top > estimatedHeight
        ? rect.top - estimatedHeight
        : rect.bottom + 5;
      setPopoverPosition({ top, left, width });
    };
    updatePosition();
    window.addEventListener("resize", updatePosition);
    window.addEventListener("scroll", updatePosition, true);
    return () => {
      window.removeEventListener("resize", updatePosition);
      window.removeEventListener("scroll", updatePosition, true);
    };
  }, [open]);

  function choose(nextHour: number, nextMinute: number, nextMeridiem: "AM" | "PM") {
    const hour24 = (nextHour % 12) + (nextMeridiem === "PM" ? 12 : 0);
    onChange(`${String(hour24).padStart(2, "0")}:${String(nextMinute).padStart(2, "0")}`);
  }

  return <div className="timetable-version-time-picker" ref={rootRef}>
    <button type="button" className="timetable-version-time-trigger" aria-label={ariaLabel} aria-invalid={invalid || undefined} aria-describedby={describedBy} aria-haspopup="dialog" aria-expanded={open} disabled={disabled} onClick={() => setOpen(current => !current)}>
      <span>{display}</span><CalendarClock size={15} aria-hidden="true"/>
    </button>
    {open && popoverPosition && createPortal(<div ref={popoverRef} className="timetable-version-time-popover" style={{ position: "fixed", top: popoverPosition.top, left: popoverPosition.left, width: popoverPosition.width }} role="dialog" aria-label={`Choose ${ariaLabel.toLowerCase()}`}>
      <div className="timetable-version-time-popover-heading">Choose time</div>
      <div className="timetable-version-time-columns">
        <div className="timetable-version-time-column" role="listbox" aria-label="Hours">
          <span>Hour</span>
          {Array.from({ length: 12 }, (_, index) => index + 1).map(hour => <button type="button" role="option" aria-selected={hour === hour12} key={hour} className={hour === hour12 ? "selected" : ""} onClick={() => choose(hour, minute, meridiem)}>{String(hour).padStart(2, "0")}</button>)}
        </div>
        <div className="timetable-version-time-column" role="listbox" aria-label="Minutes">
          <span>Minute</span>
          {Array.from({ length: 60 }, (_, index) => index).map(item => <button type="button" role="option" aria-selected={item === minute} key={item} className={item === minute ? "selected" : ""} onClick={() => choose(hour12, item, meridiem)}>{String(item).padStart(2, "0")}</button>)}
        </div>
        <div className="timetable-version-time-column timetable-version-time-meridiem" role="listbox" aria-label="AM or PM">
          <span>AM/PM</span>
          {(["AM", "PM"] as const).map(item => <button type="button" role="option" aria-selected={item === meridiem} key={item} className={item === meridiem ? "selected" : ""} onClick={() => choose(hour12, minute, item)}>{item}</button>)}
        </div>
      </div>
      <div className="timetable-version-time-footer"><button type="button" onClick={() => setOpen(false)}>Done</button></div>
    </div>, document.body)}
  </div>;
}

export function TimetableManagementPage({ permissions }: Props) {
  const canRead = permissions.includes("timetable.read");
  const canManage = permissions.includes("timetable.manage");
  const canReadYears = permissions.includes("academic_years.read");
  const canReadSections = permissions.includes("classes.read");
  const canReadAssignments = permissions.includes("teacher_assignments.read");

  const [years, setYears] = useState<StudentAcademicYear[]>([]);
  const [yearID, setYearID] = useState(0);
  const [sections, setSections] = useState<StudentSection[]>([]);
  const [sectionID, setSectionID] = useState(0);
  const [dayFilter, setDayFilter] = useState("all");
  const [periods, setPeriods] = useState<TimetablePeriod[]>([]);
  const [entries, setEntries] = useState<TimetableEntry[]>([]);
  const [operationalWeek, setOperationalWeek] = useState<OperationalTimetableWeek | null>(null);
  const [assignments, setAssignments] = useState<TeacherSubjectAssignment[]>([]);
  const [mySubstitutionCovers, setMySubstitutionCovers] = useState<StaffSubstitution[]>([]);
  const [activeTab, setActiveTab] = useState<"schedule" | "versions">("schedule");
  const [versions, setVersions] = useState<TimetableVersion[]>([]);
  const [versionsLoading, setVersionsLoading] = useState(false);
  const [versionSaving, setVersionSaving] = useState(false);
  const [versionError, setVersionError] = useState("");
  const [versionNameError, setVersionNameError] = useState("");
  const [versionFieldErrors, setVersionFieldErrors] = useState<Record<string, string>>({});
  const [versionDraft, setVersionDraft] = useState({ name: "", start_date: "", end_date: "", auto_publish: false, school_start_at: "", school_end_at: "", effective_from: "" });
  const [versionInitialSnapshot, setVersionInitialSnapshot] = useState("");
  const [versionWorkingDays, setVersionWorkingDays] = useState<number[]>([1, 2, 3, 4, 5, 6]);
  const [createVersionDialogOpen, setCreateVersionDialogOpen] = useState(false);
  const [deleteVersionTarget, setDeleteVersionTarget] = useState<TimetableVersion | null>(null);
  const [deleteVersionSaving, setDeleteVersionSaving] = useState(false);
  const [deleteVersionError, setDeleteVersionError] = useState("");
  const [versionEditPreparing, setVersionEditPreparing] = useState(false);
  const [editingVersionID, setEditingVersionID] = useState<number | null>(null);
  const [selectedVersionID, setSelectedVersionID] = useState(0);
  const [timingSets, setTimingSets] = useState<TimetableTimingSet[]>([]);
  const [versionWeekdays, setVersionWeekdays] = useState<TimetableVersionWeekday[]>([]);
  const [versionReadiness, setVersionReadiness] = useState<TimetableVersionReadiness | null>(null);
  const [publicationSaving, setPublicationSaving] = useState(false);
  const [publicationError, setPublicationError] = useState("");
  const [publicationSuccess, setPublicationSuccess] = useState("");
  const [publicationSchedules, setPublicationSchedules] = useState<TimetablePublicationSchedule[]>([]);
  const [publicationConfirmOpen, setPublicationConfirmOpen] = useState(false);
  const [publicationAlerts, setPublicationAlerts] = useState<TimetablePublicationAlert[]>([]);
  const [publicationAlertsError, setPublicationAlertsError] = useState("");
  const [versionPeriods, setVersionPeriods] = useState<TimetablePeriod[]>([]);
  const [versionPeriodDrafts, setVersionPeriodDrafts] = useState<Record<number, { period_number: string; name: string; starts_at: string; ends_at: string; is_break: boolean }>>({});
  const [versionPeriodDialogTimingSetID, setVersionPeriodDialogTimingSetID] = useState<number | null>(null);
  const [editingVersionPeriodID, setEditingVersionPeriodID] = useState<number | null>(null);
  const [versionPeriodEditDraft, setVersionPeriodEditDraft] = useState<{ period_number: string; name: string; starts_at: string; ends_at: string; is_break: boolean } | null>(null);
  const [versionPeriodFieldErrors, setVersionPeriodFieldErrors] = useState<Record<string, string>>({});
  const [versionPeriodToRemove, setVersionPeriodToRemove] = useState<TimetablePeriod | null>(null);
  const [versionEntries, setVersionEntries] = useState<TimetableEntry[]>([]);
  const [versionEntryToRemove, setVersionEntryToRemove] = useState<TimetableEntry | null>(null);
  const [versionEntryDraft, setVersionEntryDraft] = useState({ section_id: "", assignment_id: "", period_id: "", day_of_week: "1", room: "" });
  const [editingVersionEntryID, setEditingVersionEntryID] = useState<number | null>(null);
  const [versionEntryDialogOpen, setVersionEntryDialogOpen] = useState(false);
  const [versionEntryFieldErrors, setVersionEntryFieldErrors] = useState<Record<string, string>>({});
  const [configurationLoading, setConfigurationLoading] = useState(false);
  const [configurationSaving, setConfigurationSaving] = useState(false);
  const [configurationError, setConfigurationError] = useState("");

  const [myCoversLoading, setMyCoversLoading] = useState(false);
  const [myCoversPage, setMyCoversPage] = useState(1);
  const [myCoversTotal, setMyCoversTotal] = useState(0);
  const [myCoversError, setMyCoversError] = useState("");
  const [myCoversRetry, setMyCoversRetry] = useState(0);
  const [loading, setLoading] = useState(true);
  const [operationalWeekLoading, setOperationalWeekLoading] = useState(true);
  const [yearLoadAttempt, setYearLoadAttempt] = useState(0);
  const [saving, setSaving] = useState(false);
  const [reorderingPeriodID, setReorderingPeriodID] = useState<number | null>(null);
  const [entryToRemove, setEntryToRemove] = useState<TimetableEntry | null>(null);
  const [removingEntryID, setRemovingEntryID] = useState<number | null>(null);
  const [error, setError] = useState("");
  const [feedback, setFeedback] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const [dialog, setDialog] = useState<Dialog>(null);
  const [editingEntry, setEditingEntry] = useState<TimetableEntry | null>(null);
  const [editingPeriod, setEditingPeriod] = useState<TimetablePeriod | null>(null);
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [focusTarget, setFocusTarget] = useState<string | null>(null);
  const formRef = useRef<HTMLFormElement>(null);
  const referenceRequestRef = useRef<AbortController | null>(null);
  const operationalWeekRequestRef = useRef<AbortController | null>(null);
  const [periodDraft, setPeriodDraft] = useState({ period_number: "", name: "", starts_at: "", ends_at: "", is_break: false });
  const [entryDraft, setEntryDraft] = useState({ section_id: "", assignment_id: "", period_id: "", day_of_week: "1", room: "" });
  const [assignmentSearch, setAssignmentSearch] = useState("");

  useEffect(() => {
    if (!focusTarget) return;
    const target = focusTarget.startsWith("select:")
      ? document.querySelector<HTMLButtonElement>(`button[aria-label="${focusTarget.slice(7)}"]`)
      : document.getElementById(focusTarget);
    target?.focus();
    setFocusTarget(null);
  }, [focusTarget]);

  function reportFieldErrors(errors: Record<string, string>, order: string[]) {
    setFieldErrors(errors);
    const firstInvalid = order.find(field => Boolean(errors[field]));
    if (firstInvalid) {
      const selectLabels: Record<string, string> = {
        section_id: "Class / section", assignment_id: "Teacher and subject assignment",
        period_id: "Teaching period", day_of_week: "Day of week",
      };
      setFocusTarget(selectLabels[firstInvalid] ? `select:${selectLabels[firstInvalid]}` : ({
        period_number: "timetable-period-number", name: "timetable-period-name",
        starts_at: "timetable-period-start", ends_at: "timetable-period-end", is_break: "timetable-period-break",
      }[firstInvalid] ?? null));
    }
  }

  const activeYears = useMemo(() => years.filter(year => year.status !== "closed"), [years]);
  const selectedYear = activeYears.find(year => year.id === yearID);
  const selectedSection = sections.find(section => section.id === sectionID);
  const selectedVersion = versions.find(version => version.id === selectedVersionID);
  const selectedVersionHasSchoolHours = Boolean(selectedVersion?.school_start_at && selectedVersion?.school_end_at);
  const versionCanPublish = Boolean(versionReadiness?.is_ready && selectedVersionHasSchoolHours);
  const versionCurrentSnapshot = JSON.stringify({ ...versionDraft, workingDays: [...versionWorkingDays].sort((a, b) => a - b) });
  const versionHasChanges = editingVersionID === null || versionCurrentSnapshot !== versionInitialSnapshot;
  const activePublicationSchedule = publicationSchedules.find(schedule => schedule.status === "scheduled" || schedule.status === "processing");
  const versionSectionFilterID = selectedVersion?.scope_type === "section_override" ? (selectedVersion.section_id ?? 0) : sectionID;
  const visibleVersionEntries = useMemo(
    () => versionSectionFilterID ? versionEntries.filter(entry => entry.section_id === versionSectionFilterID) : versionEntries,
    [versionEntries, versionSectionFilterID],
  );
  const publishedOperationalView = Boolean(operationalWeek?.has_published_timetable);
  const timetableLoading = loading || operationalWeekLoading;
  const visibleEntries = useMemo(
    () => sectionID ? entries.filter(entry => entry.section_id === sectionID) : entries,
    [entries, sectionID],
  );
  const orderedPeriods = useMemo(() => [...periods].sort((a, b) => a.period_number - b.period_number), [periods]);
  const periodImpactEntries = useMemo(() => editingPeriod ? entries.filter(entry => entry.period_id === editingPeriod.id).sort((a,b) => a.day_of_week-b.day_of_week || a.class_name.localeCompare(b.class_name) || a.section_name.localeCompare(b.section_name)) : [], [entries, editingPeriod]);
  const visibleWeekdays = weekdays.map((day, index) => ({ day, index })).filter(({ index }) => dayFilter === "all" || Number(dayFilter) === index + 1);
  const versionGridDays = useMemo(() => versionWeekdays.filter(day => day.day_state === "working" && day.timing_set_id).sort((a,b) => a.iso_weekday-b.iso_weekday), [versionWeekdays]);
  const versionGridRowCount = useMemo(() => Math.max(0, ...versionGridDays.map(day => versionPeriods.filter(period => period.timing_set_id === day.timing_set_id).length)), [versionGridDays, versionPeriods]);
  const filteredAssignments = useMemo(
    () => assignments.filter(item => isOngoingTimetableAssignment(item) && (!entryDraft.section_id || item.section_id === Number(entryDraft.section_id)) && (!assignmentSearch.trim() || `${item.subject_name} ${item.teacher_username}`.toLowerCase().includes(assignmentSearch.trim().toLowerCase()))),
    [assignments, entryDraft.section_id, assignmentSearch],
  );
  const selectedEntrySection = sections.find(item => item.id === Number(entryDraft.section_id));
  const selectedEntryAssignment = assignments.find(item => item.id === Number(entryDraft.assignment_id) && isOngoingTimetableAssignment(item));
  const selectedEntryPeriod = periods.find(item => item.id === Number(entryDraft.period_id));
  const selectedEntryDay = Number(entryDraft.day_of_week);
  const teacherDayEntries = useMemo(
    () => selectedEntryAssignment
      ? entries.filter(item => item.id !== editingEntry?.id && item.teacher_principal_id === selectedEntryAssignment.teacher_principal_id && item.day_of_week === selectedEntryDay)
          .sort((a, b) => a.period_number - b.period_number)
      : [],
    [entries, selectedEntryAssignment, selectedEntryDay, editingEntry],
  );
  const sectionDayEntries = useMemo(
    () => selectedEntrySection
      ? entries.filter(item => item.id !== editingEntry?.id && item.section_id === selectedEntrySection.id && item.day_of_week === selectedEntryDay)
          .sort((a, b) => a.period_number - b.period_number)
      : [],
    [entries, selectedEntrySection, selectedEntryDay, editingEntry],
  );  const teacherSlotConflictEntry = selectedEntryPeriod
    ? teacherDayEntries.find(item => item.period_id === selectedEntryPeriod.id)
    : undefined;
  const sectionSlotConflictEntry = selectedEntryPeriod
    ? sectionDayEntries.find(item => item.period_id === selectedEntryPeriod.id)
    : undefined;
  const teacherSlotConflict = Boolean(teacherSlotConflictEntry);
  const sectionSlotConflict = Boolean(sectionSlotConflictEntry);

  async function loadOperationalWeek(nextYearID: number, nextSectionID: number) {
    operationalWeekRequestRef.current?.abort();
    if (!nextYearID) {
      setOperationalWeek(null);
      setOperationalWeekLoading(false);
      return;
    }
    const controller = new AbortController();
    operationalWeekRequestRef.current = controller;
    setOperationalWeekLoading(true);
    setOperationalWeek(null);
    setError("");
    try {
      const result = await getOperationalTimetableWeek(nextYearID, nextSectionID, controller.signal);
      if (!controller.signal.aborted) setOperationalWeek(result.timetable ?? null);
    } catch (reason) {
      if (!controller.signal.aborted) setError(errorText(reason));
    } finally {
      if (!controller.signal.aborted) {
        setOperationalWeekLoading(false);
        if (operationalWeekRequestRef.current === controller) operationalWeekRequestRef.current = null;
      }
    }
  }

  async function loadSchedule(nextYearID: number) {
    if (!nextYearID) return;
    // Weekly Timetable is powered exclusively by the published recurring-week
    // endpoint. Do not fetch legacy academic-year periods or entries here.
    await loadOperationalWeek(nextYearID, sectionID);
  }

  useEffect(() => {
    if (!canManage) { setPublicationAlerts([]); return; }
    let alive = true;
    const refreshAlerts = () => {
      getTimetablePublicationAlerts()
        .then(result => { if (alive) { setPublicationAlerts(result.alerts ?? []); setPublicationAlertsError(""); } })
        .catch(reason => { if (alive) setPublicationAlertsError(errorText(reason)); });
    };
    refreshAlerts();
    // Keep the live admin feed in sync with the background worker even when
    // the Timetable page stays open as a reminder enters its seven-day window.
    const refreshInterval = window.setInterval(refreshAlerts, 60_000);
    return () => { alive = false; window.clearInterval(refreshInterval); };
  }, [canManage, activeTab]);

  useEffect(() => {
    let alive = true;
    async function loadYears() {
      if (!canRead) { setLoading(false); return; }
      setLoading(true);
      setError("");
      try {
        // Read-only timetable users receive only the current academic year.
        const result = canManage && canReadYears ? await getSchoolAcademicYears() : null;
        const current = canManage && canReadYears ? null : await getCurrentTimetableYear();
        if (!alive) return;
        const available = (result?.academic_years ?? (current?.academic_year ? [current.academic_year] : [])).filter(year => year.status !== "closed");
        setYears(available);
        const initial = available.find(year => year.is_current)?.id ?? available[0]?.id ?? 0;
        setYearID(previous => canManage ? (previous || initial) : initial);
        if (!canManage) {
          setSectionID(0);
          setActiveTab("schedule");
        }
      } catch (reason) {
        if (alive) { setError(errorText(reason)); setLoading(false); }
      }
    }
    void loadYears();
    return () => { alive = false; };
  }, [canRead, canManage, canReadYears, yearLoadAttempt]);

  useEffect(() => {
    if (!canRead || canManage || !yearID) {
      setMySubstitutionCovers([]);
      setMyCoversTotal(0);
      setMyCoversLoading(false);
      setMyCoversError("");
      return;
    }
    const controller = new AbortController();
    setMyCoversLoading(true);
    setMyCoversError("");
    setMySubstitutionCovers([]);
    getMyTimetableSubstitutionCovers(yearID, myCoversPage, 50, controller.signal)
      .then(result => {
        if (!controller.signal.aborted) {
          setMySubstitutionCovers(result.substitutions ?? []);
          setMyCoversTotal(result.pagination?.total ?? 0);
          if (myCoversPage > 1 && (myCoversPage - 1) * 50 >= (result.pagination?.total ?? 0)) {
            setMyCoversPage(Math.max(1, Math.ceil((result.pagination?.total ?? 0) / 50)));
          }
        }
      })
      .catch(reason => { if (!controller.signal.aborted) setMyCoversError(errorText(reason)); })
      .finally(() => { if (!controller.signal.aborted) setMyCoversLoading(false); });
    return () => controller.abort();
  }, [canRead, canManage, yearID, myCoversPage, myCoversRetry]);

  useEffect(() => {
    const controller = new AbortController();
    referenceRequestRef.current?.abort();
    referenceRequestRef.current = controller;
    async function loadReferenceData() {
      if (!yearID) {
        setPeriods([]);
        setEntries([]);
        setSections([]);
        setAssignments([]);
        setLoading(false);
        return;
      }
      setLoading(true);
      setError("");
      setPeriods([]);
      setEntries([]);
      setSections([]);
      setAssignments([]);
      try {
        // Only load supporting data used by the Versions editor. Weekly
        // Timetable periods and allocations come from operational-week.
        const jobs: Promise<unknown>[] = [];
        if (canReadSections && canManage) jobs.push(getSchoolSections(yearID, controller.signal));
        if (canReadAssignments && canManage) jobs.push(getTeacherSubjectAssignments({ academicYearID: yearID }, controller.signal));
        const results = await Promise.all(jobs);
        if (controller.signal.aborted) return;
        setPeriods([]);
        setEntries([]);
        let resultIndex = 0;
        if (canReadSections && canManage) {
          const sectionResult = results[resultIndex++] as { sections: StudentSection[] };
          setSections((sectionResult.sections ?? []).filter(section => section.is_active));
        }
        if (canReadAssignments && canManage) {
          const assignmentResult = results[resultIndex] as { assignments: TeacherSubjectAssignment[] };
          setAssignments(assignmentResult.assignments ?? []);
        }
      } catch (reason) {
        if (!controller.signal.aborted) setError(errorText(reason));
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
          if (referenceRequestRef.current === controller) referenceRequestRef.current = null;
        }
      }
    }
    void loadReferenceData();
    return () => {
      controller.abort();
      referenceRequestRef.current?.abort();
      referenceRequestRef.current = null;
    };
  }, [yearID, canReadSections, canReadAssignments, canManage]);

  useEffect(() => {
    void loadOperationalWeek(yearID, sectionID);
    return () => operationalWeekRequestRef.current?.abort();
  }, [yearID, sectionID]);

  async function loadVersionConfiguration(version: TimetableVersion) {
    setSelectedVersionID(version.id);
    setPublicationError("");
    setPublicationSuccess("");
    setConfigurationLoading(true);
    setConfigurationError("");
    try {
      const [setsResult, weekdaysResult, readinessResult, periodsResult, entriesResult, schedulesResult] = await Promise.all([
        getTimetableTimingSets(yearID, version.id),
        getTimetableVersionWeekdays(yearID, version.id),
        getTimetableVersionReadiness(yearID, version.id),
        getTimetableVersionPeriods(yearID, version.id),
        getTimetableVersionEntries(yearID, version.id),
        getTimetableVersionPublicationSchedules(version.id),
      ]);
      setTimingSets(setsResult.timing_sets ?? []);
      setVersionWeekdays(weekdaysResult.weekdays ?? []);
      setVersionReadiness(readinessResult.readiness);
      setPublicationSchedules(schedulesResult.schedules ?? []);
      setVersionPeriods(periodsResult.periods ?? []);
      setVersionPeriodDrafts({});
      setEditingVersionPeriodID(null);
      setVersionPeriodEditDraft(null);
      setVersionEntries(entriesResult.entries ?? []);
      setEditingVersionEntryID(null);
      setVersionEntryDraft({ section_id: version.scope_type === "section_override" && version.section_id ? String(version.section_id) : String(sectionID || sections[0]?.id || ""), assignment_id: "", period_id: "", day_of_week: String(weekdaysResult.weekdays?.find(day => day.day_state === "working")?.iso_weekday ?? 1), room: "" });
    } catch (reason) {
      setConfigurationError(errorText(reason));
      setTimingSets([]);
      setVersionWeekdays([]);
      setVersionReadiness(null);
      setPublicationSchedules([]);
      setVersionPeriods([]);
      setVersionPeriodDrafts({});
      setVersionEntries([]);
      setEditingVersionEntryID(null);
    } finally {
      setConfigurationLoading(false);
    }
  }

  async function openVersionManager() {
    if (!yearID) return;
    setActiveTab("versions");
    setVersionsLoading(true);
    setVersionError("");
    setVersionNameError("");
    setVersionFieldErrors({});
    try {
      let result = await getTimetableVersions(yearID);
      let available = result.versions ?? [];

      // Opening Versions is read-only. Selecting Edit settings on a Published
      // record silently withdraws it and opens the same record as Draft.
      setVersions(available);
      const initial = available.find(version => version.status === "draft")
        ?? available.find(version => version.is_currently_published)
        ?? available[0];
      if (initial) await loadVersionConfiguration(initial);
      else {
        setSelectedVersionID(0);
        setTimingSets([]);
        setVersionWeekdays([]);
        setVersionReadiness(null);
        setVersionPeriods([]);
        setVersionPeriodDrafts({});
        setVersionEntries([]);
        setEditingVersionEntryID(null);
      }
    } catch (reason) {
      setVersionError(errorText(reason));
    } finally {
      setVersionsLoading(false);
    }
  }

  async function refreshVersions() {
    if (!yearID || versionsLoading) return;
    setVersionsLoading(true);
    setVersionError("");
    try {
      const result = await getTimetableVersions(yearID);
      const nextVersions = result.versions ?? [];
      setVersions(nextVersions);
      const selected = nextVersions.find(version => version.id === selectedVersionID);
      if (selected) {
        await loadVersionConfiguration(selected);
      } else if (selectedVersionID !== 0) {
        setSelectedVersionID(0);
        setTimingSets([]);
        setVersionWeekdays([]);
        setVersionReadiness(null);
        setVersionPeriods([]);
        setVersionEntries([]);
      }
    } catch (reason) {
      setVersionError(errorText(reason));
    } finally {
      setVersionsLoading(false);
    }
  }

  async function changeVersionsAcademicYear(nextYearID: number) {
    if (!nextYearID || nextYearID === yearID) return;
    setYearID(nextYearID);
    setSelectedVersionID(0);
    setVersions([]);
    setTimingSets([]);
    setVersionWeekdays([]);
    setVersionReadiness(null);
    setVersionPeriods([]);
    setVersionEntries([]);
    setVersionsLoading(true);
    setVersionError("");
    try {
      const result = await getTimetableVersions(nextYearID);
      setVersions(result.versions ?? []);
    } catch (reason) {
      setVersionError(errorText(reason));
    } finally {
      setVersionsLoading(false);
    }
  }

  async function refreshVersionReadiness(versionID = selectedVersionID) {
    try {
      const result = await getTimetableVersionReadiness(yearID, versionID);
      setVersionReadiness(result.readiness);
    } catch {
      setVersionReadiness(null);
    }
  }

  async function schedulePublication() {
    const version = versions.find(item => item.id === selectedVersionID);
    if (!version?.start_date || !version.auto_publish || !versionReadiness?.is_ready || !version.school_start_at || !version.school_end_at || publicationSaving) return;
    setPublicationSaving(true);
    setConfigurationSaving(true);
    setPublicationError("");
    setPublicationSuccess("");
    try {
      const result = await scheduleTimetableVersionPublication(selectedVersionID, {
        effective_from: version.start_date,
        reason: "Scheduled from SchoolDesk timetable management.",
      });
      setPublicationSuccess(result.message || "Timetable auto-publication scheduled successfully.");
      notifyToast("success", result.message || "Timetable auto-publication scheduled successfully.");
      const [versionsResult, schedulesResult] = await Promise.all([
        getTimetableVersions(yearID),
        getTimetableVersionPublicationSchedules(selectedVersionID),
      ]);
      setVersions(versionsResult.versions ?? []);
      setPublicationSchedules(schedulesResult.schedules ?? []);
    } catch (reason) {
      const message = errorText(reason);
      setPublicationError(message);
      notifyToast("error", message);
    } finally {
      setPublicationSaving(false);
      setConfigurationSaving(false);
    }
  }


  function getPublishedEditEffectiveDate(version: TimetableVersion | undefined): string {
  if (!version) return "";
  const today = version.school_local_today || new Date().toISOString().slice(0, 10);
  const publishedEffectiveFrom = version.published_effective_from || version.start_date || today;
  return publishedEffectiveFrom > today ? publishedEffectiveFrom : today;
}