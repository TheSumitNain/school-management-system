import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { createPortal } from "react-dom";
import { notifyToast } from "../../../shared/notifications";
import { ArrowDown, ArrowUp, CalendarClock, ChevronDown, ChevronUp, Pencil, Plus, RefreshCw, SlidersHorizontal, Trash2 } from "lucide-react";
import { Modal } from "../../../shared/components/Modal";
import { Select } from "../../../shared/components/Select";
import { DatePicker } from "../../../shared/components/DatePicker";
import {
  getSchoolAcademicYears, getCurrentTimetableYear, getSchoolSections, getTeacherSubjectAssignments, getMyTimetableSubstitutionCovers,
  getTimetablePeriods, getTimetableEntries, getOperationalTimetableWeek, getTimetableVersions, createTimetableVersion, updateTimetableVersion, getTimetableTimingSets, createTimetableTimingSet, getTimetableVersionWeekdays, getTimetableVersionReadiness, getTimetableVersionPeriods, saveTimetableTimingSetPeriod, updateTimetableTimingSetPeriod, getTimetableVersionEntries, saveTimetableVersionEntry, updateTimetableVersionEntry, deleteTimetableVersionEntry, deleteTimetableTimingSetPeriod, setTimetableVersionWeekday, setTimetableVersionWeekdays, saveTimetablePeriod, updateTimetablePeriod, reorderTimetablePeriod, reorderTimetableTimingSetPeriod, createTimetableEntry, updateTimetableEntry, deleteTimetableEntry, previewTimetableVersionPublication, publishTimetableVersion, getTimetableVersionPublicationSchedules, scheduleTimetableVersionPublication, cancelTimetablePublicationSchedule, getTimetablePublicationAlerts, acknowledgeTimetablePublicationAlert,
  type StudentAcademicYear, type StudentSection, type TeacherSubjectAssignment,
  type TimetablePeriod, type TimetableEntry, type OperationalTimetableWeek, type TimetableVersion, type TimetableTimingSet, type TimetableVersionWeekday, type TimetableVersionReadiness, type TimetablePublicationPreview, type TimetablePublicationSchedule, type TimetablePublicationAlert, type StaffSubstitution,
} from "../api";
import "./TimetableManagementPage.css";

type Props = { permissions: string[] };
type Dialog = "period" | "entry" | null;
const weekdays = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];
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


type VersionTimePickerProps = { value: string; onChange: (value: string) => void; ariaLabel: string; disabled?: boolean };

function VersionTimePicker({ value, onChange, ariaLabel, disabled = false }: VersionTimePickerProps) {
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
    <button type="button" className="timetable-version-time-trigger" aria-label={ariaLabel} aria-haspopup="dialog" aria-expanded={open} disabled={disabled} onClick={() => setOpen(current => !current)}>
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
  const [filtersExpanded, setFiltersExpanded] = useState(false);
  const [periods, setPeriods] = useState<TimetablePeriod[]>([]);
  const [entries, setEntries] = useState<TimetableEntry[]>([]);
  const [operationalWeek, setOperationalWeek] = useState<OperationalTimetableWeek | null>(null);
  const [operationalWeekOf, setOperationalWeekOf] = useState("");
  const [assignments, setAssignments] = useState<TeacherSubjectAssignment[]>([]);
  const [mySubstitutionCovers, setMySubstitutionCovers] = useState<StaffSubstitution[]>([]);
  const [activeTab, setActiveTab] = useState<"schedule" | "versions">("schedule");
  const [versions, setVersions] = useState<TimetableVersion[]>([]);
  const [versionsLoading, setVersionsLoading] = useState(false);
  const [versionSaving, setVersionSaving] = useState(false);
  const [versionError, setVersionError] = useState("");
  const [versionNameError, setVersionNameError] = useState("");
  const [versionFieldErrors, setVersionFieldErrors] = useState<Record<string, string>>({});
  const [versionDraft, setVersionDraft] = useState({ name: "", start_date: "", end_date: "", auto_publish: false });
  const [versionWorkingDays, setVersionWorkingDays] = useState<number[]>([1, 2, 3, 4, 5, 6]);
  const [createVersionDialogOpen, setCreateVersionDialogOpen] = useState(false);
  const [editingVersionID, setEditingVersionID] = useState<number | null>(null);
  const [selectedVersionID, setSelectedVersionID] = useState(0);
  const [timingSets, setTimingSets] = useState<TimetableTimingSet[]>([]);
  const [versionWeekdays, setVersionWeekdays] = useState<TimetableVersionWeekday[]>([]);
  const [versionReadiness, setVersionReadiness] = useState<TimetableVersionReadiness | null>(null);
  const [publicationEffectiveFrom, setPublicationEffectiveFrom] = useState("");
  const [publicationReason, setPublicationReason] = useState("");
  const [publicationPreview, setPublicationPreview] = useState<TimetablePublicationPreview | null>(null);
  const [publicationPreviewLoading, setPublicationPreviewLoading] = useState(false);
  const [publicationSaving, setPublicationSaving] = useState(false);
  const [publicationError, setPublicationError] = useState("");
  const [publicationSuccess, setPublicationSuccess] = useState("");
  const [publicationConfirmOpen, setPublicationConfirmOpen] = useState(false);
  const [autoPublishEnabled, setAutoPublishEnabled] = useState(false);
  const [publicationSchedules, setPublicationSchedules] = useState<TimetablePublicationSchedule[]>([]);
  const [publicationAlerts, setPublicationAlerts] = useState<TimetablePublicationAlert[]>([]);
  const [publicationAlertsError, setPublicationAlertsError] = useState("");
  const [scheduleToCancel, setScheduleToCancel] = useState<number | null>(null);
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

  function shiftOperationalWeek(offset: number) {
    if (!operationalWeek?.week_start) return;
    const date = new Date(operationalWeek.week_start + "T00:00:00Z");
    date.setUTCDate(date.getUTCDate() + offset * 7);
    setOperationalWeekOf(date.toISOString().slice(0, 10));
  }

  async function loadOperationalWeek(nextYearID: number, nextSectionID: number, weekOf?: string) {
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
      const result = await getOperationalTimetableWeek(nextYearID, nextSectionID, weekOf || undefined, controller.signal);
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
    referenceRequestRef.current?.abort();
    const controller = new AbortController();
    referenceRequestRef.current = controller;
    setLoading(true);
    setError("");
    try {
      const [periodResult, entryResult] = await Promise.all([
        getTimetablePeriods(nextYearID, controller.signal),
        getTimetableEntries(nextYearID, 0, controller.signal),
      ]);
      if (controller.signal.aborted) return;
      setPeriods(periodResult.periods ?? []);
      setEntries(entryResult.entries ?? []);
    } catch (reason) {
      if (!controller.signal.aborted) setError(errorText(reason));
    } finally {
      if (!controller.signal.aborted) {
        setLoading(false);
        if (referenceRequestRef.current === controller) referenceRequestRef.current = null;
      }
    }
    if (!controller.signal.aborted) await loadOperationalWeek(nextYearID, sectionID, operationalWeekOf);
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
        const result = canReadYears ? await getSchoolAcademicYears() : null;
        const current = canReadYears ? null : await getCurrentTimetableYear();
        if (!alive) return;
        const available = (result?.academic_years ?? (current?.academic_year ? [current.academic_year] : [])).filter(year => year.status !== "closed");
        setYears(available);
        const initial = available.find(year => year.is_current)?.id ?? available[0]?.id ?? 0;
        setYearID(current => current || initial);
      } catch (reason) {
        if (alive) { setError(errorText(reason)); setLoading(false); }
      }
    }
    void loadYears();
    return () => { alive = false; };
  }, [canRead, canReadYears, yearLoadAttempt]);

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
        const jobs: Promise<unknown>[] = [
          getTimetablePeriods(yearID, controller.signal),
          getTimetableEntries(yearID, 0, controller.signal),
        ];
        if (canReadSections && canManage) jobs.push(getSchoolSections(yearID, controller.signal));
        if (canReadAssignments && canManage) jobs.push(getTeacherSubjectAssignments({ academicYearID: yearID }, controller.signal));
        const results = await Promise.all(jobs);
        if (controller.signal.aborted) return;
        const periodResult = results[0] as { periods: TimetablePeriod[] };
        const entryResult = results[1] as { entries: TimetableEntry[] };
        setPeriods(periodResult.periods ?? []);
        setEntries(entryResult.entries ?? []);
        if (canReadSections && canManage) {
          const sectionResult = results[2] as { sections: StudentSection[] };
          setSections((sectionResult.sections ?? []).filter(section => section.is_active));
        }
        if (canReadAssignments && canManage) {
          const assignmentResult = results[canReadSections ? 3 : 2] as { assignments: TeacherSubjectAssignment[] };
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
    void loadOperationalWeek(yearID, sectionID, operationalWeekOf);
    return () => operationalWeekRequestRef.current?.abort();
  }, [yearID, sectionID, operationalWeekOf]);

  async function loadVersionConfiguration(version: TimetableVersion) {
    setSelectedVersionID(version.id);
    setPublicationPreview(null);
    setPublicationReason("");
    setAutoPublishEnabled(false);
    setPublicationSchedules([]);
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
        getTimetableVersionPublicationSchedules(version.id).catch(() => ({ schedules: [] as TimetablePublicationSchedule[] })),
      ]);
      setTimingSets(setsResult.timing_sets ?? []);
      setVersionWeekdays(weekdaysResult.weekdays ?? []);
      setVersionReadiness(readinessResult.readiness);
      setVersionPeriods(periodsResult.periods ?? []);
      setVersionPeriodDrafts({});
      setEditingVersionPeriodID(null);
      setVersionPeriodEditDraft(null);
      setVersionEntries(entriesResult.entries ?? []);
      setPublicationSchedules(schedulesResult.schedules ?? []);
      setEditingVersionEntryID(null);
      setVersionEntryDraft({ section_id: version.scope_type === "section_override" && version.section_id ? String(version.section_id) : String(sectionID || sections[0]?.id || ""), assignment_id: "", period_id: "", day_of_week: String(weekdaysResult.weekdays?.find(day => day.day_state === "working")?.iso_weekday ?? 1), room: "" });
    } catch (reason) {
      setConfigurationError(errorText(reason));
      setTimingSets([]);
      setVersionWeekdays([]);
      setVersionReadiness(null);
      setVersionPeriods([]);
      setVersionPeriodDrafts({});
      setVersionEntries([]);
      setPublicationSchedules([]);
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
      const result = await getTimetableVersions(yearID);
      const available = result.versions ?? [];
      setVersions(available);
      const initial = available.find(version => version.status === "draft") ?? available[0];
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

  async function refreshVersionReadiness(versionID = selectedVersionID) {
    try {      const result = await getTimetableVersionReadiness(yearID, versionID);
      setVersionReadiness(result.readiness);
    } catch {
      setVersionReadiness(null);
    }
  }

  async function loadPublicationPreview() {
    if (!selectedVersionID || !publicationEffectiveFrom || publicationPreviewLoading || publicationSaving) return;
    setPublicationPreviewLoading(true);
    setPublicationError("");
    setPublicationSuccess("");
    try {
      const result = await previewTimetableVersionPublication(selectedVersionID, publicationEffectiveFrom);
      setPublicationPreview(result.preview);
    } catch (reason) {
      setPublicationPreview(null);
      const message = errorText(reason);
      setPublicationError(message);
      notifyToast("error", message);
    } finally {
      setPublicationPreviewLoading(false);
    }
  }

  async function schedulePublication() {
    if (!selectedVersionID || !publicationPreview?.can_publish || !publicationEffectiveFrom ||
        !publicationReason.trim() || publicationReason.trim().length > 500 || publicationSaving) return;
    setPublicationSaving(true);
    setConfigurationSaving(true);
    setPublicationError("");
    setPublicationSuccess("");
    try {
      const result = await scheduleTimetableVersionPublication(selectedVersionID, {
        effective_from: publicationEffectiveFrom,
        reason: publicationReason.trim(),
      });
      setPublicationSuccess(result.message || "Timetable auto-publication scheduled successfully.");
      notifyToast("success", result.message || "Timetable auto-publication scheduled successfully.");
      setPublicationPreview(null);
      setPublicationReason("");
      const [schedulesResult, versionsResult] = await Promise.all([
        getTimetableVersionPublicationSchedules(selectedVersionID),
        getTimetableVersions(yearID),
      ]);
      setPublicationSchedules(schedulesResult.schedules ?? []);
      setVersions(versionsResult.versions ?? []);
    } catch (reason) {
      const message = errorText(reason);
      setPublicationError(message);
      notifyToast("error", message);
      // A preview is advisory; the API repeats the conflict gate while holding
      // the schedule-write locks before persisting the durable schedule.
      setPublicationPreview(null);
    } finally {
      setPublicationSaving(false);
      setConfigurationSaving(false);
    }
  }

  async function cancelScheduledPublication() {
    if (!scheduleToCancel || !selectedVersionID || publicationSaving) return;
    setPublicationSaving(true);
    setConfigurationSaving(true);
    setPublicationError("");
    setPublicationSuccess("");
    try {
      const result = await cancelTimetablePublicationSchedule(scheduleToCancel);
      setPublicationSuccess(result.message || "Timetable publication schedule cancelled.");
      notifyToast("success", result.message || "Timetable publication schedule cancelled.");
      setScheduleToCancel(null);
      const schedulesResult = await getTimetableVersionPublicationSchedules(selectedVersionID);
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

  async function confirmPublication() {
    if (!selectedVersionID || !publicationPreview?.can_publish || !publicationEffectiveFrom ||
        !publicationReason.trim() || publicationReason.trim().length > 500 || publicationSaving) return;
    setPublicationSaving(true);
    setConfigurationSaving(true);
    setPublicationError("");
    setPublicationSuccess("");
    try {
      const result = await publishTimetableVersion(selectedVersionID, {
        effective_from: publicationEffectiveFrom,
        reason: publicationReason.trim(),
      });
      setPublicationSuccess(result.message || "Timetable version published successfully.");
      setPublicationConfirmOpen(false);
      notifyToast("success", result.message || "Timetable version published successfully.");
      setPublicationPreview(null);
      setPublicationReason("");
      const versionsResult = await getTimetableVersions(yearID);
      setVersions(versionsResult.versions ?? []);
      const publishedVersion = (versionsResult.versions ?? []).find(item => item.id === selectedVersionID);
      if (publishedVersion) await loadVersionConfiguration(publishedVersion);
    } catch (reason) {
      const message = errorText(reason);
      setPublicationError(message);
      setPublicationConfirmOpen(false);
      notifyToast("error", message);
      // A preview is advisory only. Force a fresh preview after any publish failure.
      setPublicationPreview(null);
    } finally {
      setPublicationSaving(false);
      setConfigurationSaving(false);
    }
  }

  function getVersionPeriodDraft(timingSetID: number) {
    return versionPeriodDrafts[timingSetID] ?? {
      period_number: String(Math.max(0, ...versionPeriods.filter(period => period.timing_set_id === timingSetID).map(period => period.period_number)) + 1),
      name: "", starts_at: "", ends_at: "", is_break: false,
    };
  }

  function updateVersionPeriodDraft(timingSetID: number, field: "period_number" | "name" | "starts_at" | "ends_at" | "is_break", value: string | boolean) {
    const current = getVersionPeriodDraft(timingSetID);
    setVersionPeriodDrafts(items => ({ ...items, [timingSetID]: { ...current, [field]: value } }));
    setVersionPeriodFieldErrors(errors => ({ ...errors, [field]: "" }));
  }

  function validateVersionPeriod(input: { period_number: number; name: string; starts_at: string; ends_at: string }, timingSetID: number, periodID = 0) {
    const errors: Record<string, string> = {};
    if (!Number.isInteger(input.period_number) || input.period_number < 1) errors.period_number = "Enter a positive whole period number.";
    if (!input.name.trim() || input.name.trim().length > 80) errors.name = "Enter a period name between 1 and 80 characters.";
    if (!input.starts_at) errors.starts_at = "Choose a start time.";
    if (!input.ends_at) errors.ends_at = "Choose an end time.";
    else if (input.starts_at && input.ends_at <= input.starts_at) errors.ends_at = "End time must be later than start time.";
    if (Object.keys(errors).length) {
      setVersionPeriodFieldErrors(errors);
      setConfigurationError("");
      const field = Object.keys(errors)[0];
      const suffix = field === "period_number" ? "number" : field === "starts_at" ? "start" : field === "ends_at" ? "end" : "name";
      setFocusTarget(periodID ? "timetable-version-period-" + periodID + "-" + suffix : "timetable-version-period-" + timingSetID + "-new-" + suffix);
      return false;
    }
    const duplicateNumber = versionPeriods.find(period => period.id !== periodID && period.timing_set_id === timingSetID && period.period_number === input.period_number);
    if (duplicateNumber) {
      setVersionPeriodFieldErrors({ period_number: "This period number is already used in this timing set." });
      setConfigurationError("");
      setFocusTarget(periodID ? "timetable-version-period-" + periodID + "-number" : "timetable-version-period-" + timingSetID + "-new-number");
      return false;
    }
    const overlap = versionPeriods.find(period => period.id !== periodID && period.timing_set_id === timingSetID
      && period.starts_at < input.ends_at && period.ends_at > input.starts_at);
    if (overlap) {
      setVersionPeriodFieldErrors({ starts_at: "This period overlaps " + overlap.name + ". Adjacent periods are allowed." });
      setConfigurationError("");
      setFocusTarget(periodID ? "timetable-version-period-" + periodID + "-start" : "timetable-version-period-" + timingSetID + "-new-start");
      return false;
    }
    setVersionPeriodFieldErrors({});
    return true;
  }

  async function createVersionPeriod(timingSetID: number) {
    if (!selectedVersionID || configurationSaving) return;
    const draft = getVersionPeriodDraft(timingSetID);
    const input = { academic_year_id: yearID, period_number: Number(draft.period_number), name: draft.name.trim(), starts_at: draft.starts_at, ends_at: draft.ends_at, is_break: draft.is_break };
    if (!validateVersionPeriod(input, timingSetID)) return;
    setConfigurationSaving(true); setConfigurationError("");
    try {
      const result = await saveTimetableTimingSetPeriod(selectedVersionID, timingSetID, input);
      setVersionPeriods(current => [...current, result.period].sort((a,b) => (a.timing_set_id ?? 0)-(b.timing_set_id ?? 0) || a.period_number-b.period_number || a.id-b.id));
      setVersionPeriodDrafts(current => ({ ...current, [timingSetID]: { period_number: String(input.period_number + 1), name: "", starts_at: "", ends_at: "", is_break: false } }));
      await refreshVersionReadiness(selectedVersionID);
      notifyToast("success", "Version timing-set period created.");
      setVersionPeriodDialogTimingSetID(null);
    } catch (reason) {
      const message = errorText(reason); setConfigurationError(message); notifyToast("error", message);
    } finally { setConfigurationSaving(false); }
  }

  function beginVersionPeriodEdit(period: TimetablePeriod) {
    setVersionPeriodFieldErrors({});
    setEditingVersionPeriodID(period.id);
    setVersionPeriodEditDraft({
      period_number: String(period.period_number),
      name: period.name,
      starts_at: period.starts_at,
      ends_at: period.ends_at,
      is_break: period.is_break,
    });
    setConfigurationError("");
  }

  function cancelVersionPeriodEdit() {
    setEditingVersionPeriodID(null);
    setVersionPeriodEditDraft(null);
    setVersionPeriodFieldErrors({});
    setConfigurationError("");
  }

  function versionPeriodHasChanges(period: TimetablePeriod) {
    const draft = editingVersionPeriodID === period.id ? versionPeriodEditDraft : null;
    if (!draft) return false;
    return Number(draft.period_number) !== period.period_number
      || draft.name.trim() !== period.name
      || draft.starts_at !== period.starts_at
      || draft.ends_at !== period.ends_at
      || draft.is_break !== period.is_break;
  }

  async function saveVersionPeriod(period: TimetablePeriod) {
    const timingSetID = period.timing_set_id ?? 0;
    const draft = versionPeriodEditDraft;
    if (!selectedVersionID || !timingSetID || configurationSaving || editingVersionPeriodID !== period.id || !draft || !versionPeriodHasChanges(period)) return;
    const input = { academic_year_id: yearID, period_number: Number(draft.period_number), name: draft.name.trim(), starts_at: draft.starts_at, ends_at: draft.ends_at, is_break: draft.is_break };
    if (!validateVersionPeriod(input, timingSetID, period.id)) return;
    setConfigurationSaving(true); setConfigurationError("");
    try {
      const result = await updateTimetableTimingSetPeriod(selectedVersionID, timingSetID, period.id, input);
      setVersionPeriods(current => current.map(item => item.id === result.period.id ? result.period : item).sort((a,b) => (a.timing_set_id ?? 0)-(b.timing_set_id ?? 0) || a.period_number-b.period_number || a.id-b.id));
      cancelVersionPeriodEdit();
      await refreshVersionReadiness(selectedVersionID);
      notifyToast("success", "Version timing-set period updated.");
    } catch (reason) {
      const message = errorText(reason); setConfigurationError(message); notifyToast("error", message);
    } finally { setConfigurationSaving(false); }
  }

  function requestRemoveVersionPeriod(period: TimetablePeriod) {
    if (!selectedVersionID || configurationSaving || versionEntries.some(entry => entry.period_id === period.id)
      || versions.find(version => version.id === selectedVersionID)?.status !== "draft") return;
    setVersionPeriodToRemove(period);
  }

  async function confirmRemoveVersionPeriod() {
    if (!selectedVersionID || !versionPeriodToRemove || configurationSaving) return;
    const period = versionPeriodToRemove;
    const timingSetID = period.timing_set_id ?? 0;
    if (!timingSetID || versionEntries.some(entry => entry.period_id === period.id)) return;
    setConfigurationSaving(true);
    setConfigurationError("");
    try {
      await deleteTimetableTimingSetPeriod(selectedVersionID, timingSetID, period.id, yearID);
      setVersionPeriods(current => current.filter(item => item.id !== period.id));
      setVersionPeriodToRemove(null);
      await refreshVersionReadiness(selectedVersionID);
      notifyToast("success", "Version timetable period removed.");
    } catch (reason) {
      const message = errorText(reason);
      setConfigurationError(message);
      notifyToast("error", message);
    } finally {
      setConfigurationSaving(false);
    }
  }

  async function moveVersionPeriod(timingSetID: number, period: TimetablePeriod, direction: "up" | "down") {
    if (!selectedVersionID || configurationSaving || versions.find(item => item.id === selectedVersionID)?.status !== "draft") return;
    setConfigurationSaving(true);
    setConfigurationError("");
    try {
      const result = await reorderTimetableTimingSetPeriod(selectedVersionID, timingSetID, period.id, {
        academic_year_id: yearID,
        direction,
      });
      setVersionPeriods(result.periods ?? []);
      notifyToast("success", "Version timing-set period order updated.");
    } catch (reason) {
      const message = errorText(reason);
      setConfigurationError(message);
      notifyToast("error", message);
    } finally {
      setConfigurationSaving(false);
    }
  }

  function versionEntryHasChanges() {
    if (editingVersionEntryID === null) return true;
    const original = versionEntries.find(item => item.id === editingVersionEntryID);
    return !original || original.section_id !== Number(versionEntryDraft.section_id)
      || original.teacher_subject_assignment_id !== Number(versionEntryDraft.assignment_id)
      || original.period_id !== Number(versionEntryDraft.period_id)
      || original.day_of_week !== Number(versionEntryDraft.day_of_week)
      || (original.room ?? "") !== versionEntryDraft.room;
  }

  async function saveVersionEntry() {
    if (!selectedVersionID || configurationSaving || !versionEntryHasChanges()) return;
    const version = versions.find(item => item.id === selectedVersionID);
    const sectionIDValue = Number(versionEntryDraft.section_id);
    const assignment = assignments.find(item => item.id === Number(versionEntryDraft.assignment_id) && isOngoingTimetableAssignment(item));
    const day = Number(versionEntryDraft.day_of_week);
    const period = versionPeriods.find(item => item.id === Number(versionEntryDraft.period_id));
    const weekday = versionWeekdays.find(item => item.iso_weekday === day);
    if (!version || !sectionIDValue || !assignment || !period || !weekday || weekday.day_state !== "working"
      || period.is_break || period.timing_set_id !== weekday.timing_set_id || assignment.section_id !== sectionIDValue
      || (version.scope_type === "section_override" && version.section_id !== sectionIDValue)) {
      const errors: Record<string, string> = {};
      if (!sectionIDValue || (version?.scope_type === "section_override" && version.section_id !== sectionIDValue)) errors.section_id = "Choose a valid section for this version.";
      if (!assignment || assignment.section_id !== sectionIDValue) errors.assignment_id = "Choose an active assignment for this section.";
      if (!weekday || weekday.day_state !== "working") errors.day_of_week = "Choose a configured working weekday.";
      if (!period || period.is_break || period.timing_set_id !== weekday?.timing_set_id) errors.period_id = "Choose a teaching period from this weekday's timing set.";
      setVersionEntryFieldErrors(errors);
      setConfigurationError("");
      const target = errors.section_id ? "Version entry section" : errors.assignment_id ? "Version entry teacher and subject" : errors.day_of_week ? "Version entry weekday" : "Version entry period";
      setFocusTarget(`select:${target}`);
      return;
    }    if (versionEntries.some(item => item.id !== editingVersionEntryID && item.day_of_week === day && item.period_id === period.id
      && (item.section_id === sectionIDValue || item.teacher_principal_id === assignment.teacher_principal_id))) {
      setVersionEntryFieldErrors({ period_id: "This section or teacher already has an allocation in that version slot." });
      setConfigurationError("");
      setFocusTarget("select:Version entry period");
      return;
    }
    const input = { academic_year_id: yearID, section_id: sectionIDValue, teacher_subject_assignment_id: assignment.id, period_id: period.id, day_of_week: day, room: versionEntryDraft.room.trim() || null };
    setVersionEntryFieldErrors({});
    setConfigurationSaving(true); setConfigurationError("");
    try {
      const result = editingVersionEntryID
        ? await updateTimetableVersionEntry(selectedVersionID, editingVersionEntryID, input)
        : await saveTimetableVersionEntry(selectedVersionID, input);
      setVersionEntries(current => editingVersionEntryID
        ? current.map(item => item.id === result.entry.id ? result.entry : item)
        : [...current, result.entry]);
      setEditingVersionEntryID(null);
      setVersionEntryDraft(current => ({ ...current, assignment_id: "", period_id: "", room: "" }));
      notifyToast("success", editingVersionEntryID ? "Version timetable allocation updated." : "Version timetable allocation added.");
      setVersionEntryDialogOpen(false);
    } catch (reason) {
      const message = errorText(reason); setConfigurationError(message); notifyToast("error", message);
    } finally { setConfigurationSaving(false); }
  }

  function editVersionEntry(entry: TimetableEntry) {
    setVersionEntryFieldErrors({});
    setEditingVersionEntryID(entry.id);
    setVersionEntryDraft({ section_id: String(entry.section_id), assignment_id: String(entry.teacher_subject_assignment_id), period_id: String(entry.period_id), day_of_week: String(entry.day_of_week), room: entry.room ?? "" });
    setConfigurationError("");
    setVersionEntryDialogOpen(true);
  }

  function requestRemoveVersionEntry(entry: TimetableEntry) {
    if (!selectedVersionID || configurationSaving || entry.has_substitution_history
      || versions.find(version => version.id === selectedVersionID)?.status !== "draft") return;
    setVersionEntryToRemove(entry);
  }

  async function confirmRemoveVersionEntry() {
    if (!selectedVersionID || !versionEntryToRemove || configurationSaving) return;
    const entry = versionEntryToRemove;
    setConfigurationSaving(true); setConfigurationError("");
    try {
      await deleteTimetableVersionEntry(selectedVersionID, entry.id, yearID);
      setVersionEntries(current => current.filter(item => item.id !== entry.id));
      if (editingVersionEntryID === entry.id) setEditingVersionEntryID(null);
      setVersionEntryToRemove(null);
      notifyToast("success", "Version timetable allocation removed.");
    } catch (reason) {
      const message = errorText(reason); setConfigurationError(message); notifyToast("error", message);
    } finally { setConfigurationSaving(false); }
  }

  async function changeVersionWeekday(weekday: TimetableVersionWeekday, dayState: TimetableVersionWeekday["day_state"], timingSetID?: number) {
    if (!selectedVersionID || configurationSaving) return;
    setConfigurationSaving(true);
    setConfigurationError("");
    try {
      const result = await setTimetableVersionWeekday(selectedVersionID, weekday.iso_weekday, {
        academic_year_id: yearID,
        day_state: dayState,
        timing_set_id: dayState === "working" ? timingSetID ?? weekday.timing_set_id ?? null : null,
      });
      setVersionWeekdays(current => current.map(item => item.iso_weekday === result.weekday.iso_weekday ? result.weekday : item));
      await refreshVersionReadiness(selectedVersionID);
      notifyToast("success", weekdays[weekday.iso_weekday - 1] + " configuration saved.");
    } catch (reason) {
      const message = errorText(reason);
      setConfigurationError(message);
      notifyToast("error", message);
    } finally {
      setConfigurationSaving(false);
    }
  }

  async function submitVersion(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const name = versionDraft.name.trim();
    if (!name || name.length > 120) {
      setVersionNameError("Enter a version name between 1 and 120 characters.");
      setFocusTarget("timetable-version-name");
      return;
    }
    setVersionNameError("");
    const fieldErrors: Record<string, string> = {};
    if (!versionDraft.start_date || !versionDraft.end_date || versionDraft.end_date < versionDraft.start_date) fieldErrors.date_range = "Enter a valid Start Date and End Date; End Date must be on or after Start Date.";
    setVersionFieldErrors(fieldErrors);
    if (fieldErrors.date_range) setFocusTarget("timetable-version-start-date");
    if (Object.keys(fieldErrors).length) return;
    setVersionSaving(true);
    setVersionError("");
    try {
      const input = {
        academic_year_id: yearID,
        scope_type: "school_default" as const,
        section_id: null,
        day_scope_type: "all_week" as const,
        weekday_mask: 127,
        priority: 0,
        name,
        start_date: versionDraft.start_date,
        end_date: versionDraft.end_date,
        auto_publish: versionDraft.auto_publish,
      };
      const creatingVersion = editingVersionID === null;
      const result = creatingVersion
        ? await createTimetableVersion(input)
        : await updateTimetableVersion(editingVersionID, input);
      // Keep the saved draft and its ID immediately. If timing-set or weekday
      // configuration fails below, retrying must update this draft, not create
      // a duplicate timetable version.
      if (creatingVersion) setEditingVersionID(result.version.id);
      setVersions(current => creatingVersion
        ? [result.version, ...current]
        : current.map(version => version.id === result.version.id ? result.version : version));
      // Ensure a timing set exists so every selected working day references a
      // timing set owned by this draft. The weekday calendar is then committed atomically.
      let timingSetResult = await getTimetableTimingSets(yearID, result.version.id);
      if (!(timingSetResult.timing_sets ?? []).length) {
        await createTimetableTimingSet(result.version.id, { academic_year_id: yearID, name: "Regular timings", sort_order: 1 });
        timingSetResult = await getTimetableTimingSets(yearID, result.version.id);
      }
      const defaultTimingSet = timingSetResult.timing_sets?.[0];
      if (!defaultTimingSet) throw new Error("A timing set could not be prepared for the selected working days.");
      await setTimetableVersionWeekdays(result.version.id, {
        academic_year_id: yearID,
        weekdays: Array.from({ length: 7 }, (_, index) => {
          const isoWeekday = index + 1;
          const working = versionWorkingDays.includes(isoWeekday);
          return { iso_weekday: isoWeekday, day_state: working ? "working" as const : "non_working" as const, timing_set_id: working ? defaultTimingSet.id : null };
        }),
      });
      await loadVersionConfiguration(result.version);
      setVersionDraft({ name: "", start_date: "", end_date: "", auto_publish: false });
      setVersionFieldErrors({});
      setEditingVersionID(null);
      setCreateVersionDialogOpen(false);
      notifyToast("success", creatingVersion ? "Timetable created as a draft." : "Draft timetable updated.");
    } catch (reason) {
      const message = errorText(reason);
      setVersionError(message);
      notifyToast("error", message);
    } finally {
      setVersionSaving(false);
    }
  }

  function closeDialog() {
    if (saving) return;
    setDialog(null);
    setEditingEntry(null);
    setEditingPeriod(null);
    setFieldErrors({});
  }
  function openPeriodDialog(period?: TimetablePeriod) {
    setEditingPeriod(period ?? null);
    setPeriodDraft({ period_number: String(period?.period_number ?? periods.length + 1), name: period?.name ?? "", starts_at: period?.starts_at ?? "", ends_at: period?.ends_at ?? "", is_break: period?.is_break ?? false });
    setFieldErrors({});
    setDialog("period");
  }
  function openEntryDialog(slot?: { day: number; periodID: number }, entry?: TimetableEntry) {
    setEditingEntry(entry ?? null);
    setEntryDraft({
      section_id: String(entry?.section_id ?? (sectionID || sections[0]?.id || "")),
      assignment_id: String(entry?.teacher_subject_assignment_id ?? ""),
      period_id: String(entry?.period_id ?? slot?.periodID ?? periods.find(period => !period.is_break)?.id ?? ""),
      day_of_week: String(entry?.day_of_week ?? slot?.day ?? 1),
      room: entry?.room ?? "",
    });
    setAssignmentSearch("");
    setFieldErrors({});
    setDialog("entry");
  }

  async function submitPeriod(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const errors: Record<string, string> = {};
    const number = Number(periodDraft.period_number);
    if (!Number.isInteger(number) || number <= 0) errors.period_number = "Enter a positive whole period number.";
    else if (periods.some(period => period.id !== editingPeriod?.id && period.period_number === number)) errors.period_number = "This period number is already in use for the selected year.";
    if (!periodDraft.name.trim()) errors.name = "Enter a period name.";
    if (!periodDraft.starts_at) errors.starts_at = "Choose a start time.";
    if (!periodDraft.ends_at) errors.ends_at = "Choose an end time.";
    else if (periodDraft.starts_at && periodDraft.ends_at <= periodDraft.starts_at) errors.ends_at = "End time must be later than start time.";
    else if (periodDraft.starts_at && periods.some(period => period.id !== editingPeriod?.id && period.starts_at < periodDraft.ends_at && period.ends_at > periodDraft.starts_at)) { errors.starts_at = "This period overlaps an existing period."; errors.ends_at = "Choose a time range that does not overlap another period."; }
    if (editingPeriod && !editingPeriod.is_break && periodDraft.is_break && periodImpactEntries.length > 0) errors.is_break = "Move the scheduled classes to another teaching period before converting this period into a break.";
    if (Object.keys(errors).length) { reportFieldErrors(errors, ["period_number", "name", "starts_at", "ends_at", "is_break"]); return; }
    const input = { academic_year_id: yearID, period_number: number, name: periodDraft.name.trim(), starts_at: periodDraft.starts_at, ends_at: periodDraft.ends_at, is_break: periodDraft.is_break };
    if (editingPeriod && input.period_number === editingPeriod.period_number && input.name === editingPeriod.name && input.starts_at === editingPeriod.starts_at && input.ends_at === editingPeriod.ends_at && input.is_break === editingPeriod.is_break) {
      notifyToast("info", "No changes to save.");
      return;
    }
    setSaving(true); setFeedback(null);    try {
      if (editingPeriod) await updateTimetablePeriod(editingPeriod.id, input);
      else await saveTimetablePeriod(input);
      setDialog(null);
      notifyToast("success", editingPeriod ? "Timetable period updated." : "Timetable period saved.");
      setEditingPeriod(null);
      setFeedback(null);
      await loadSchedule(yearID);
    } catch (reason) {
      const message = errorText(reason);
      notifyToast("error", message);
      setFeedback({ kind: "error", message });
    } finally { setSaving(false); }
  }

  async function movePeriod(period: TimetablePeriod, direction: "up" | "down") {
    if (reorderingPeriodID !== null) return;
    setReorderingPeriodID(period.id);
    setFeedback(null);
    try {
      const result = await reorderTimetablePeriod(period.id, { academic_year_id: yearID, direction });
      setPeriods(result.periods ?? []);
      notifyToast("success", "Timetable period order updated.");
    } catch (reason) {
      const message = errorText(reason);
      notifyToast("error", message);
      setFeedback({ kind: "error", message });
      await loadSchedule(yearID);
    } finally {
      setReorderingPeriodID(null);
    }
  }

  async function submitEntry(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const errors: Record<string, string> = {};
    const section = sections.find(item => item.id === Number(entryDraft.section_id));
    const assignment = assignments.find(item => item.id === Number(entryDraft.assignment_id) && !item.revoked_at);
    const period = periods.find(item => item.id === Number(entryDraft.period_id));
    if (!section) errors.section_id = "Select a class section.";
    if (!assignment) errors.assignment_id = "Select an active teacher-subject assignment.";
    if (!period || period.is_break) errors.period_id = "Select a teaching period, not a break.";
    if (!Number(entryDraft.day_of_week)) errors.day_of_week = "Select a weekday.";
    if (section && assignment && period && Number(entryDraft.day_of_week)) {
      if (entries.some(item => item.id !== editingEntry?.id && item.section_id === section.id && item.day_of_week === Number(entryDraft.day_of_week) && item.period_id === period.id)) errors.period_id = "This section already has a class in that period and day.";
      if (entries.some(item => item.id !== editingEntry?.id && item.teacher_principal_id === assignment.teacher_principal_id && item.day_of_week === Number(entryDraft.day_of_week) && item.period_id === period.id)) errors.assignment_id = "This teacher is already scheduled in that period and day.";
    }
    if (Object.keys(errors).length) { reportFieldErrors(errors, ["section_id", "assignment_id", "period_id", "day_of_week"]); return; }
    if (!assignment || !section || !period) return;
    const input = {
      academic_year_id: yearID, section_id: section.id, subject_id: assignment.subject_id,
      teacher_principal_id: assignment.teacher_principal_id, teacher_subject_assignment_id: assignment.id,
      period_id: period.id, day_of_week: Number(entryDraft.day_of_week), room: entryDraft.room.trim() || null,
    };
    if (editingEntry && input.section_id === editingEntry.section_id && input.subject_id === editingEntry.subject_id && input.teacher_principal_id === editingEntry.teacher_principal_id && input.teacher_subject_assignment_id === editingEntry.teacher_subject_assignment_id && input.period_id === editingEntry.period_id && input.day_of_week === editingEntry.day_of_week && input.room === (editingEntry.room?.trim() || null)) {
      notifyToast("info", "No changes to save.");
      return;
    }
    setSaving(true); setFeedback(null);
    try {
      if (editingEntry) await updateTimetableEntry(editingEntry.id, input);
      else await createTimetableEntry(input);
      setDialog(null);
      setEditingEntry(null);
      notifyToast("success", editingEntry ? "Timetable class updated." : "Class added to the weekly timetable.");
      setFeedback(null);
      await loadSchedule(yearID);
    } catch (reason) {
      const message = errorText(reason);
      notifyToast("error", message);
      setFeedback({ kind: "error", message });
    } finally { setSaving(false); }
  }

  function requestRemoveEntry(entry: TimetableEntry) {
    if (entry.has_substitution_history || removingEntryID !== null) return;
    setEntryToRemove(entry);
  }
  async function confirmRemoveEntry() {
    if (!entryToRemove || removingEntryID !== null) return;
    const entry = entryToRemove;
    setRemovingEntryID(entry.id);
    setFeedback(null);
    try {
      await deleteTimetableEntry(entry.id, yearID);
      setEntryToRemove(null);
      notifyToast("success", `Removed ${entry.subject_name} from the weekly timetable.`);
      setFeedback(null);
      await loadSchedule(yearID);
    } catch (reason) {
      const message = errorText(reason);
      notifyToast("error", message);
      setFeedback({ kind: "error", message });
    } finally {
      setRemovingEntryID(null);
    }
  }

  if (!canRead) return <section className="content timetable-page"><div className="timetable-state" role="status"><b>Timetable access unavailable</b><span>Your account does not have timetable.read permission.</span></div></section>;

  return (
    <section className="content timetable-page">
      <div className="heading">
        <div><span className="eyebrow">SCHOOL OPERATIONS</span><h1>Timetable</h1><p>Plan the weekly teaching schedule and keep class and teacher periods conflict-free.</p></div>
        {canManage && activeTab === "schedule" && <div className="timetable-actions">{!publishedOperationalView && <><button type="button" className="timetable-secondary" onClick={() => openPeriodDialog()} disabled={!yearID}><CalendarClock size={16} aria-hidden="true"/> Add Period</button><button type="button" className="timetable-secondary" onClick={() => openEntryDialog()} disabled={!yearID || !periods.some(period => !period.is_break) || !sections.length || !assignments.length} title={!periods.some(period => !period.is_break) || !sections.length || !assignments.length ? "Add teaching periods, sections and active teacher-subject assignments before adding a class." : undefined}><Plus size={16} aria-hidden="true"/> Add Class</button></>}</div>}
      </div>

      {canManage && publicationAlerts.length > 0 && <section className="timetable-publication-alerts" aria-label="Timetable alerts">
        <div className="timetable-publication-alerts-heading"><b>Timetable alerts</b><span>{publicationAlerts.length} pending</span></div>
        {publicationAlerts.map(alert => <article className={`timetable-publication-alert ${alert.alert_type}`} key={alert.id}>
          <div><strong>{alert.title}</strong><p>{alert.message}</p><small>{alert.alert_date}</small></div>
          {alert.alert_type !== "auto_publish_upcoming" && <button type="button" className="timetable-secondary" onClick={() => {
            void acknowledgeTimetablePublicationAlert(alert.id)
              .then(() => setPublicationAlerts(current => current.filter(item => item.id !== alert.id)))
              .catch(reason => notifyToast("error", errorText(reason)));
          }}>Dismiss</button>}
        </article>)}
      </section>}
      {canManage && publicationAlertsError && <p className="timetable-alerts-load-error" role="status">Timetable alerts could not be loaded: {publicationAlertsError}</p>}

      <nav className="timetable-workspace-tabs" aria-label="Timetable workspace"><button type="button" className={activeTab === "schedule" ? "active" : ""} aria-pressed={activeTab === "schedule"} onClick={() => setActiveTab("schedule")}>Weekly timetable</button>{canManage && <button type="button" className={activeTab === "versions" ? "active" : ""} aria-pressed={activeTab === "versions"} disabled={!yearID} title={!yearID ? "Select an academic year in Weekly timetable first." : undefined} onClick={() => void openVersionManager()}>Versions</button>}</nav>
      {activeTab === "schedule" && <>
      {!canManage && <div className="timetable-note" role="status">Read-only view: you can review the timetable, but you do not have permission to change periods or class assignments.</div>}

      <div className="timetable-filters">
        <div className="timetable-filter-primary-row">
          <label>Academic year
            <Select ariaLabel="Academic year" value={String(yearID || "")} placeholder="Select academic year" onChange={value => { const nextYearID = Number(value); if (nextYearID === yearID) return; referenceRequestRef.current?.abort(); setLoading(true); setError(""); setPeriods([]); setEntries([]); setOperationalWeek(null); setOperationalWeekOf(""); setSections([]); setAssignments([]); setYearID(nextYearID); setSectionID(0); setMyCoversPage(1); }} options={activeYears.map(year => ({ value: String(year.id), label: year.name + (year.is_current ? " · Current" : "") }))} />
          </label>
          {canManage && canReadSections && <label>Class / section
            <Select ariaLabel="Class / section" value={String(sectionID || "")} placeholder="All sections" onChange={value => setSectionID(Number(value))} options={[{ value: "0", label: "All sections" }, ...sections.map(section => ({ value: String(section.id), label: `${section.class_name} · Section ${section.name}` }))]} />
          </label>}
          <button type="button" className="timetable-filter-toggle" aria-expanded={filtersExpanded} aria-controls="timetable-advanced-filters" onClick={() => setFiltersExpanded(value => !value)}><SlidersHorizontal size={15}/>{filtersExpanded ? "Hide advanced filters" : "Advanced filters"}</button>
          <button type="button" className="timetable-refresh" onClick={() => void loadSchedule(yearID)} disabled={timetableLoading}><RefreshCw size={16}/> Refresh</button>
        </div>
        <div id="timetable-advanced-filters" className="timetable-filter-advanced" hidden={!filtersExpanded}>
          <label className="timetable-day-filter">Show days
            <Select ariaLabel="Show days" value={dayFilter} onChange={setDayFilter} options={[{ value: "all", label: "All days" }, ...weekdays.map((day, index) => ({ value: String(index + 1), label: day }))]} />
          </label>
          {operationalWeek?.week_start && <div className="timetable-week-navigation" role="group" aria-label="Timetable week">
            <button type="button" onClick={() => shiftOperationalWeek(-1)} disabled={timetableLoading} aria-label="Previous week">‹</button>
            <span aria-live="polite" aria-atomic="true">Week of {new Date(operationalWeek.week_start + "T00:00:00Z").toLocaleDateString("en-IN", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" })}</span>
            <button type="button" onClick={() => shiftOperationalWeek(1)} disabled={timetableLoading} aria-label="Next week">›</button>
          </div>}
        </div>
      </div>

      <nav className="timetable-mobile-day-nav" aria-label="Choose timetable day">
        <button type="button" aria-pressed={dayFilter === "all"} className={dayFilter === "all" ? "active" : ""} onClick={() => setDayFilter("all")}>All</button>
        {weekdays.map((day, index) => {
          const value = String(index + 1);
          const active = dayFilter === value;
          return <button key={day} type="button" aria-label={day} aria-pressed={active} className={active ? "active" : ""} onClick={() => setDayFilter(value)}>{day.slice(0, 3)}</button>;
        })}
      </nav>

      {canManage && !publishedOperationalView && selectedSection && periods.length > 0 && visibleEntries.length === 0 && !timetableLoading && !error && <div className="timetable-section-empty" role="status">
        <div><b>No classes scheduled for {selectedSection.class_name} · Section {selectedSection.name}</b><span>Choose an empty period below or add the first class to start this section's weekly timetable.</span></div>
        <button type="button" className="timetable-secondary" onClick={() => openEntryDialog()}><Plus size={14}/> Add first class</button>
      </div>}

      {feedback && <div className={"timetable-feedback " + feedback.kind} role={feedback.kind === "error" ? "alert" : "status"}>{feedback.message}</div>}
      {error ? <div className="timetable-state error" role="alert"><b>Could not load timetable</b><span>{error}</span><button type="button" onClick={() => yearID ? void loadSchedule(yearID) : setYearLoadAttempt(attempt => attempt + 1)}>Try again</button></div>
        : timetableLoading ? <div className="timetable-state" role="status" aria-live="polite"><span className="timetable-spinner" aria-hidden="true"/>Loading timetable…</div>
        : !selectedYear ? <div className="timetable-state" role="status"><b>No academic year available</b><span>Create an academic year before setting up a timetable.</span></div>
        : operationalWeek?.has_published_timetable ? <div className="timetable-operational-week">
          <p className="timetable-note">Date-effective operational timetable. Published content is read-only; use Versions to create and publish a revision.</p>
          {visibleWeekdays.map(({ day, index }) => {
            const dayPeriods = (operationalWeek.periods ?? []).filter(period => period.day_of_week === index + 1)
              .filter((period, position, all) => all.findIndex(item => item.id === period.id) === position)
              .sort((a, b) => a.period_number - b.period_number);
            const dayEntries = (operationalWeek.entries ?? []).filter(entry => entry.day_of_week === index + 1 && (!sectionID || entry.section_id === sectionID));
            const slots = sectionID ? dayPeriods : dayPeriods.filter(period => period.is_break || dayEntries.some(entry => entry.period_id === period.id));
            const date = new Date(operationalWeek.week_start + "T00:00:00Z");
            date.setUTCDate(date.getUTCDate() + index);
            const dateLabel = date.toLocaleDateString("en-IN", { day: "numeric", month: "short", timeZone: "UTC" });
            return <section className="timetable-operational-day" key={day}>
              <h3>{day} <span>{dateLabel}</span></h3>
              {slots.length === 0 ? <p className="timetable-empty-slot-hint">No published classes for this day.</p> : <div className="timetable-operational-slots">
                {slots.map(period => {
                  const cell = dayEntries.filter(entry => entry.period_id === period.id);
                  return <article className={period.is_break ? "timetable-operational-slot break-row" : "timetable-operational-slot"} key={period.id}>
                    <div><b>{period.name}</b><span>{period.starts_at}–{period.ends_at}</span></div>
                    <div>{period.is_break ? <span className="break-label">Break</span> : cell.length ? cell.map(entry => <article className="timetable-entry" key={entry.id}>
                      <b>{entry.subject_name}</b><span>{entry.class_name} · {entry.section_name}</span><small>{entry.teacher_username}{entry.room ? " · " + entry.room : ""}</small>
                    </article>) : <span className="timetable-empty-slot-hint">No scheduled class</span>}</div>
                  </article>;
                })}
              </div>}
            </section>;
          })}
        </div>
        : periods.length === 0 ? <div className="timetable-state" role="status"><CalendarClock size={24} aria-hidden="true"/><b>No periods configured</b><span>{canManage ? "Add the school's teaching periods and breaks to begin." : "The school has not configured timetable periods for this academic year yet."}</span></div>
        : !canManage && visibleEntries.length === 0 ? <div className="timetable-state" role="status"><CalendarClock size={24} aria-hidden="true"/><b>No classes scheduled yet</b><span>No timetable entries are assigned to your account for this academic year.</span></div>
        : <div className="timetable-table-wrap" role="region" aria-label="Weekly timetable" tabIndex={0}><table className={"timetable-grid" + (dayFilter === "all" ? "" : " single-day")}>
          <caption className="timetable-visually-hidden">{selectedYear?.name ?? "Selected academic year"} weekly timetable{selectedSection ? ` for ${selectedSection.class_name} · Section ${selectedSection.name}` : ""}</caption>
          <thead><tr><th scope="col">Period</th>{visibleWeekdays.map(({ day }) => <th key={day} scope="col">{day}</th>)}</tr></thead>
          <tbody>{orderedPeriods.map((period, periodIndex) => <tr key={period.id} className={period.is_break ? "break-row" : ""}>
            <th scope="row"><b>{period.name}</b><span>{period.starts_at}–{period.ends_at}</span>{canManage && <div className="timetable-period-actions">
              <button type="button" className="timetable-period-move" aria-label={`Move ${period.name} up`} title="Move up" disabled={periodIndex === 0 || reorderingPeriodID !== null} onClick={() => void movePeriod(period, "up")}><ArrowUp size={14}/></button>
              <button type="button" className="timetable-period-move" aria-label={`Move ${period.name} down`} title="Move down" disabled={periodIndex === orderedPeriods.length - 1 || reorderingPeriodID !== null} onClick={() => void movePeriod(period, "down")}><ArrowDown size={14}/></button>
              <button type="button" className="timetable-period-edit" aria-label={`Edit ${period.name}`} title="Edit period" onClick={() => openPeriodDialog(period)}><Pencil size={14}/></button>
            </div>}</th>
            {visibleWeekdays.map(({ day, index }) => {
              const cell = visibleEntries.filter(entry => entry.period_id === period.id && entry.day_of_week === index + 1);
              return <td key={day}>{period.is_break ? <span className="break-label">Break</span> : cell.length ? cell.map(entry => <article className="timetable-entry" key={entry.id}>
                <b>{entry.subject_name}</b><span>{entry.class_name} · {entry.section_name}</span><small>{entry.teacher_username}{entry.room ? ` · ${entry.room}` : ""}</small>
                {canManage && <div className="timetable-entry-actions">
                  <button type="button" aria-label={`Edit ${entry.subject_name} for ${day}`} title="Edit class" onClick={() => openEntryDialog(undefined, entry)}><Pencil size={13}/></button>
                  <button type="button" aria-label={entry.has_substitution_history ? `Cannot remove ${entry.subject_name} from ${day}: substitution history exists` : `Remove ${entry.subject_name} from ${day}`} title={entry.has_substitution_history ? "Cannot delete: substitution history exists" : "Delete class"} disabled={entry.has_substitution_history || removingEntryID !== null} onClick={() => requestRemoveEntry(entry)}><Trash2 size={14}/></button>
                </div>}
              </article>) : canManage && sectionID ? <button type="button" className="timetable-empty-slot" aria-label={`Add class to ${day}, ${period.name}`} onClick={() => openEntryDialog({ day: index + 1, periodID: period.id })}><Plus size={14}/> Add class</button> : <span className="timetable-empty-slot-hint">{canManage ? "Select a section to add a class" : "—"}</span>}</td>;
            })}
          </tr>)}</tbody>
        </table></div>}
      {canManage && <div className="timetable-note">Choose a class/section to add classes directly from an empty timetable slot. Changes are checked against active teacher-subject assignments. A section or teacher cannot be scheduled twice in the same period.</div>}
      {!canManage && <section className="timetable-my-covers" aria-labelledby="timetable-my-covers-heading">
        <div className="timetable-my-covers-heading"><div><h2 id="timetable-my-covers-heading">My substitute cover assignments</h2><p>Dated lessons assigned to you. These do not change your recurring weekly timetable.</p></div></div>
        {myCoversLoading ? <p className="timetable-my-covers-state" role="status">Loading your cover assignments…</p>
          : myCoversError ? <p className="timetable-my-covers-error" role="alert">Unable to load your cover assignments. <button type="button" onClick={() => setMyCoversRetry(attempt => attempt + 1)}>Retry</button></p>
          : mySubstitutionCovers.length === 0 ? <p className="timetable-my-covers-state" role="status">No upcoming substitute cover assignments for this academic year.</p>
          : <div className="timetable-my-covers-list">{mySubstitutionCovers.map(item => <article className="timetable-my-cover" key={item.id}>
            <div><strong>{item.cover_date}</strong><span>{item.class_name} · {item.section_name} · {item.subject_name}</span></div>
            <div><b>Period {item.period_number} · {item.starts_at}–{item.ends_at}</b><span>Covering for {item.original_teacher_name}{item.room ? ` · ${item.room}` : ""}</span></div>
            <small>{item.reason}</small>
          </article>)}</div>}
        {!myCoversLoading && !myCoversError && myCoversTotal > 0 && <div className="timetable-my-covers-pagination">
          <span>Showing {(myCoversPage - 1) * 50 + 1}–{Math.min(myCoversPage * 50, myCoversTotal)} of {myCoversTotal}</span>
          {myCoversTotal > 50 && <div>
            <button type="button" onClick={() => setMyCoversPage(value => Math.max(1, value - 1))} disabled={myCoversPage === 1 || myCoversLoading}>Previous</button>
            <button type="button" onClick={() => setMyCoversPage(value => value + 1)} disabled={myCoversPage * 50 >= myCoversTotal || myCoversLoading}>Next</button>
          </div>}
        </div>}
      </section>}

      <Modal
        className="timetable-modal"
        open={Boolean(entryToRemove)}
        title="Remove timetable class?"
        description={entryToRemove
          ? <>Remove <span className="timetable-modal-value">{entryToRemove.subject_name}</span> from <span className="timetable-modal-value">{entryToRemove.class_name} · Section {entryToRemove.section_name}</span> on <span className="timetable-modal-value">{weekdays[entryToRemove.day_of_week - 1]}</span>? This removes the recurring weekly slot.</>
          : undefined}
        onClose={() => { if (removingEntryID === null) setEntryToRemove(null); }}
        closeDisabled={removingEntryID !== null}
      >
        <div className="app-modal-actions">
          <button type="button" className="app-modal-cancel" onClick={() => setEntryToRemove(null)} disabled={removingEntryID !== null}>Cancel</button>
          <button type="button" className="app-modal-confirm" onClick={() => void confirmRemoveEntry()} disabled={removingEntryID !== null}>
            {removingEntryID !== null ? "Removing…" : "Remove class"}
          </button>
        </div>
      </Modal>

            </>}
      {activeTab === "versions" && <>
      <Modal
        className="timetable-modal"
        open={Boolean(versionPeriodToRemove)}
        title="Remove timetable period?"
        description={versionPeriodToRemove
          ? <>Remove <span className="timetable-modal-value">{versionPeriodToRemove.name}</span> from the selected draft version? A period can be removed only when no timetable allocation or other record uses it. Published timetable versions cannot be changed.</>
          : undefined}
        onClose={() => { if (!configurationSaving) setVersionPeriodToRemove(null); }}
        closeDisabled={configurationSaving}
      >
        <div className="app-modal-actions">
          <button type="button" className="app-modal-cancel" onClick={() => setVersionPeriodToRemove(null)} disabled={configurationSaving}>Cancel</button>
          <button type="button" className="app-modal-confirm" onClick={() => void confirmRemoveVersionPeriod()} disabled={configurationSaving || !versionPeriodToRemove || versionEntries.some(entry => entry.period_id === versionPeriodToRemove.id)}>
            {configurationSaving ? "Removing…" : "Remove period"}
          </button>
        </div>
      </Modal>

      <Modal
        className="timetable-modal"
        open={Boolean(versionEntryToRemove)}
        title="Remove timetable allocation?"
        description={versionEntryToRemove
          ? <>Remove <span className="timetable-modal-value">{versionEntryToRemove.subject_name}</span> from <span className="timetable-modal-value">{versionEntryToRemove.class_name} · {versionEntryToRemove.section_name}</span> on <span className="timetable-modal-value">{weekdays[versionEntryToRemove.day_of_week - 1]} · Period {versionEntryToRemove.period_number}</span>? This removes the allocation from the selected draft version only.</>
          : undefined}
        onClose={() => { if (!configurationSaving) setVersionEntryToRemove(null); }}
        closeDisabled={configurationSaving}
      >
        <div className="app-modal-actions">
          <button type="button" className="app-modal-cancel" onClick={() => setVersionEntryToRemove(null)} disabled={configurationSaving}>Cancel</button>
          <button type="button" className="app-modal-confirm" onClick={() => void confirmRemoveVersionEntry()} disabled={configurationSaving}>
            {configurationSaving ? "Removing…" : "Remove allocation"}
          </button>
        </div>
      </Modal>

      <section className="timetable-version-page"><header className="timetable-version-workspace-heading"><div><h2>Timetable versions</h2><p>{selectedYear ? "Academic year · " + selectedYear.name + ". " : "Select an academic year in Weekly timetable first. "}Configure draft schedules, review their effective-date impact, and publish only after all dependencies are clear.</p></div><button type="button" className="timetable-primary" onClick={() => { setVersionError(""); setVersionNameError(""); setVersionFieldErrors({}); setEditingVersionID(null); setVersionDraft({ name: "", start_date: "", end_date: "", auto_publish: false }); setVersionWorkingDays([1, 2, 3, 4, 5, 6]); setCreateVersionDialogOpen(true); }} disabled={versionsLoading || !yearID}>+ Create timetable</button></header>
        <div className="timetable-form">
          <Modal className="timetable-modal timetable-version-create-dialog" open={createVersionDialogOpen} title={editingVersionID === null ? "Create timetable" : "Edit timetable"} description={editingVersionID === null ? "Enter the timetable details. You can configure working days, periods and class allocations for all classes after creation." : "Update the school-wide draft timetable details. Existing periods and class allocations will be retained."} onClose={() => { if (!versionSaving) { setCreateVersionDialogOpen(false); setEditingVersionID(null); } }} closeDisabled={versionSaving}>
            <form className="timetable-version-create-form" onSubmit={submitVersion} noValidate>
            <div className="timetable-version-form-row">
              <label>Timetable name *
                <input id="timetable-version-name" value={versionDraft.name} maxLength={120} placeholder="e.g. Regular, Summer, Winter" onChange={event => { setVersionDraft(current => ({ ...current, name: event.target.value })); if (event.target.value.trim()) setVersionNameError(""); }} aria-invalid={Boolean(versionNameError)} aria-describedby={versionNameError ? "timetable-version-name-error" : undefined} required/>
                {versionNameError && <small className="app-field-error" id="timetable-version-name-error" role="alert">{versionNameError}</small>}
              </label>
              <p className="timetable-version-schoolwide-note">School-wide timetable · Applies to all classes and sections.</p>
              <fieldset className="timetable-working-days" disabled={versionSaving}>
                <legend>Working days</legend>
                <div className="timetable-working-days-options">
                  {weekdays.map((label, index) => {
                    const day = index + 1;
                    return <label key={day}><input type="checkbox" checked={versionWorkingDays.includes(day)} onChange={event => setVersionWorkingDays(current => event.target.checked ? [...current, day].sort((a,b) => a-b) : current.filter(value => value !== day))}/>{label}</label>;
                  })}
                </div>
                <small>Choose the days on which the school operates. Sunday is off by default.</small>
              </fieldset>
            </div>
            <div className="timetable-version-form-row">
              <label>Start Date *
                <DatePicker ariaLabel="Start Date" value={versionDraft.start_date} min={selectedYear?.starts_on} max={selectedYear?.ends_on} disabled={versionSaving} invalid={Boolean(versionFieldErrors.date_range)} describedBy={versionFieldErrors.date_range ? "timetable-version-date-range-error" : undefined} placeholder="Choose start date" withinModal onChange={value => { setVersionDraft(current => ({ ...current, start_date: value })); setVersionFieldErrors(current => ({ ...current, date_range: "" })); }}/>
              </label>
              <label>End Date *
                <DatePicker ariaLabel="End Date" value={versionDraft.end_date} min={versionDraft.start_date || selectedYear?.starts_on} max={selectedYear?.ends_on} disabled={versionSaving} invalid={Boolean(versionFieldErrors.date_range)} describedBy={versionFieldErrors.date_range ? "timetable-version-date-range-error" : undefined} placeholder="Choose end date" withinModal onChange={value => { setVersionDraft(current => ({ ...current, end_date: value })); setVersionFieldErrors(current => ({ ...current, date_range: "" })); }}/>
              </label>
            </div>
            <label className="timetable-checkbox">
              <input type="checkbox" checked={versionDraft.auto_publish} onChange={event => setVersionDraft(current => ({ ...current, auto_publish: event.target.checked }))}/>
              Auto-publish on Start Date
            </label>
            {versionFieldErrors.date_range && <small className="app-field-error" id="timetable-version-date-range-error" role="alert">{versionFieldErrors.date_range}</small>}

            {versionError && <div className="timetable-feedback error" role="alert">{versionError}</div>}
            <div className="timetable-form-actions"><button type="submit" className="timetable-primary" disabled={versionSaving || versionsLoading}>{versionSaving ? (editingVersionID === null ? "Creating…" : "Saving…") : (editingVersionID === null ? "Create timetable" : "Save changes")}</button></div>
          </form>
          <p className="timetable-version-note">After creating a timetable, select it below to configure working days, periods and class allocations for every class, then review publication readiness.</p>
          </Modal>

          <section className="timetable-version-list" aria-label="Timetable versions">
            <div className="timetable-version-list-heading"><b>Timetables</b><strong>{versions.length} {versions.length === 1 ? "timetable" : "timetables"}</strong></div>
            {versionsLoading ? <p role="status">Loading versions…</p>
              : versions.length ? <div className="timetable-version-list-items">{versions.map(version => {
                const expanded = selectedVersionID === version.id;
                return <article key={version.id} className={"timetable-version-list-item" + (expanded ? " is-expanded" : "")}>
                  <button type="button" className="timetable-version-list-trigger" aria-expanded={expanded} aria-controls={expanded ? "timetable-version-configuration" : undefined} onClick={() => expanded ? setSelectedVersionID(0) : void loadVersionConfiguration(version)} disabled={configurationLoading && !expanded}>
                    <span className="timetable-version-list-main">{version.auto_publish && <span className="timetable-auto-publish-flag">Auto-publish: ON</span>}<b>{version.name} · Rev {version.revision_number}</b><span>{version.start_date && version.end_date ? version.start_date + " – " + version.end_date : "Dates not configured"}</span><span>{version.scope_type === "school_default" && version.day_scope_type === "all_week" ? "School-wide · All classes and sections" : version.status === "draft" ? "Legacy draft · Edit to convert to school-wide" : "Legacy publication · Historical scope retained"}</span></span>
                    <span className={"timetable-version-status " + version.status}>{version.status}</span>
                    {expanded ? <ChevronUp size={18} aria-hidden="true"/> : <ChevronDown size={18} aria-hidden="true"/>}
                  </button>
                  {version.status === "draft" && <div className="timetable-version-card-actions">
                    <button type="button" className="timetable-secondary" disabled={versionSaving || configurationSaving}
                      onClick={async () => {
                        try {
                          const calendar = await getTimetableVersionWeekdays(yearID, version.id);
                          setVersionWorkingDays((calendar.weekdays ?? []).filter(day => day.day_state === "working").map(day => day.iso_weekday));
                          setEditingVersionID(version.id);
                          setVersionDraft({
                            name: version.name,
                            start_date: version.start_date ?? "",
                            end_date: version.end_date ?? "",
                            auto_publish: version.auto_publish,
                          });
                          setVersionError(""); setVersionNameError(""); setVersionFieldErrors({});
                          setCreateVersionDialogOpen(true);
                        } catch (reason) {
                          notifyToast("error", errorText(reason));
                        }
                      }}>Edit</button>
                  </div>}
                  {selectedVersionID > 0 && <div id="timetable-version-configuration" className="timetable-version-configuration">
            {configurationLoading ? <p role="status">Loading timing sets and weekday calendar…</p> : <>
              {configurationSaving && <p className="timetable-config-progress" role="status" aria-live="polite">Saving timetable configuration…</p>}
              <details className="timetable-workspace-card" open><summary><b>Weekday calendar</b><span className="timetable-card-toggle" aria-hidden="true"><ChevronUp className="is-open" size={16}/><ChevronDown className="is-closed" size={16}/></span></summary><div className="timetable-workspace-card-body">
              <div className="timetable-version-weekday-table-wrap">
                <table className="timetable-version-weekday-table">
                  <thead><tr><th scope="col">Weekday</th><th scope="col">Day type</th><th scope="col">Timing set</th></tr></thead>
                  <tbody>{versionWeekdays.map(day => <tr key={day.iso_weekday}>
                    <th scope="row">{weekdays[day.iso_weekday - 1]}</th>
                    {day.day_state === "out_of_scope" ? <td colSpan={2}><span className="timetable-version-out-of-scope">Not included in this timetable's working-day calendar</span></td> : <>
                      <td><Select required ariaLabel={weekdays[day.iso_weekday - 1] + " state"} value={day.day_state} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={value => void changeVersionWeekday(day, value as TimetableVersionWeekday["day_state"], value === "working" ? timingSets[0]?.id : undefined)} options={[
                        {value:"needs_review",label:"Needs review"},{value:"working",label:"Working day"},{value:"non_working",label:"Non-working day"},
                      ]}/></td>
                      <td>{day.day_state === "working" ? <Select required ariaLabel={weekdays[day.iso_weekday - 1] + " timing set"} value={day.timing_set_id ? String(day.timing_set_id) : ""} disabled={configurationSaving || !timingSets.length || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={value => void changeVersionWeekday(day,"working",Number(value))} options={timingSets.map(set => ({value:String(set.id),label:set.name}))} placeholder="Choose timing set (required)"/> : <span className="timetable-version-out-of-scope">Not required</span>}</td>
                    </>}
                  </tr>)}</tbody>
                </table>
              </div>
              </div></details>
              <details className="timetable-workspace-card" open><summary><b>Weekly timetable</b><span className="timetable-card-toggle" aria-hidden="true"><ChevronUp className="is-open" size={16}/><ChevronDown className="is-closed" size={16}/></span></summary><div className="timetable-workspace-card-body">
                <div className="timetable-version-grid-toolbar">
                  <label>Class / section
                    <Select ariaLabel="Class / section" value={String(versionSectionFilterID || "")} placeholder="All sections" disabled={selectedVersion?.scope_type === "section_override"} onChange={value => setSectionID(Number(value))} options={[{ value: "0", label: "All sections" }, ...sections.map(section => ({ value: String(section.id), label: `${section.class_name} · Section ${section.name}` }))]} />
                  </label>
                  <span>{visibleVersionEntries.length} {visibleVersionEntries.length === 1 ? "allocation" : "allocations"} · {versionGridDays.length} working days</span>
                  <div>{[...new Set(versionGridDays.map(day => day.timing_set_id).filter((id): id is number => Boolean(id)))].map(setID => {
                    const set = timingSets.find(item => item.id === setID);
                    return <button key={setID} type="button" className="timetable-secondary" onClick={() => { setVersionPeriodDialogTimingSetID(setID); setVersionPeriodFieldErrors({}); setConfigurationError(""); }} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"}><Plus size={14} aria-hidden="true"/> Add period{set ? " · " + set.name : ""}</button>;
                  })}</div>
                </div>
                {versionGridDays.length && versionGridRowCount ? <div className="timetable-version-week-grid-wrap">
                  <table className="timetable-version-week-grid">
                    <thead><tr><th scope="col">Period</th>{versionGridDays.map(day => <th scope="col" key={day.iso_weekday}>{weekdays[day.iso_weekday - 1]}</th>)}</tr></thead>
                    <tbody>{Array.from({length: versionGridRowCount}, (_, rowIndex) => {
                      const rowPeriods = versionGridDays
                        .map(day => ({ day, period: versionPeriods.filter(item => item.timing_set_id === day.timing_set_id).sort((a,b) => a.period_number-b.period_number || a.id-b.id)[rowIndex] }))
                        .filter(item => item.period);
                      const uniqueRowPeriods = rowPeriods.filter((item, index, all) => all.findIndex(candidate => candidate.period?.id === item.period?.id) === index);
                      const draftStatus = versions.find(version => version.id === selectedVersionID)?.status;
                      return <tr key={rowIndex}>
                      <th scope="row"><div className="timetable-version-grid-row-periods">{uniqueRowPeriods.length ? uniqueRowPeriods.map(({day, period}) => {
                        if (!period) return null;
                        const dayPeriods = versionPeriods.filter(item => item.timing_set_id === period.timing_set_id).sort((a,b) => a.period_number-b.period_number || a.id-b.id);
                        const periodIndex = dayPeriods.findIndex(item => item.id === period.id);
                        const used = versionEntries.some(entry => entry.period_id === period.id);
                        return <div className="timetable-version-grid-row-period" key={period.id}>
                          <b>{period.period_number}. {period.name}</b>
                          <span>{formatTimeWithMeridiem(period.starts_at)} – {formatTimeWithMeridiem(period.ends_at)}</span>
                          <div className="timetable-version-grid-period-actions">
                            <button type="button" className="timetable-period-move" aria-label={`Move ${period.name} up`} title="Move period up" disabled={configurationSaving || draftStatus !== "draft" || periodIndex === 0 || editingVersionPeriodID !== null} onClick={() => void moveVersionPeriod(day.timing_set_id!, period, "up")}><ArrowUp size={13}/></button>
                            <button type="button" className="timetable-period-move" aria-label={`Move ${period.name} down`} title="Move period down" disabled={configurationSaving || draftStatus !== "draft" || periodIndex === dayPeriods.length - 1 || editingVersionPeriodID !== null} onClick={() => void moveVersionPeriod(day.timing_set_id!, period, "down")}><ArrowDown size={13}/></button>
                            <button type="button" className="timetable-secondary timetable-version-period-edit" aria-label={`Edit ${period.name}`} title="Edit period" onClick={() => beginVersionPeriodEdit(period)} disabled={configurationSaving || draftStatus !== "draft" || editingVersionPeriodID !== null}><Pencil size={13}/></button>
                            {draftStatus === "draft" && <button type="button" className="timetable-secondary timetable-version-period-edit is-danger" aria-label={`Remove ${period.name}`} title={used ? "This period is used by a timetable allocation" : "Remove period"} onClick={() => requestRemoveVersionPeriod(period)} disabled={configurationSaving || editingVersionPeriodID !== null || used}><Trash2 size={13}/></button>}
                          </div>
                        </div>;
                      }) : <>Period {rowIndex + 1}</>}</div></th>
                      {versionGridDays.map(day => {
                        const dayPeriods = versionPeriods.filter(period => period.timing_set_id === day.timing_set_id).sort((a,b) => a.period_number-b.period_number || a.id-b.id);
                        const period = dayPeriods[rowIndex];
                        if (!period) return <td key={day.iso_weekday}><span className="timetable-version-grid-empty">—</span></td>;
                        const periodEntries = visibleVersionEntries.filter(entry => entry.day_of_week === day.iso_weekday && entry.period_id === period.id);
                        return <td key={day.iso_weekday}>
                          <div className={"timetable-version-grid-period" + (period.is_break ? " is-break" : "")}>
                            {period.is_break
                              ? <div className="timetable-version-grid-break" aria-label={`Break ${formatTimeWithMeridiem(period.starts_at)} to ${formatTimeWithMeridiem(period.ends_at)}`}><b>Break</b><span>{formatTimeWithMeridiem(period.starts_at)} – {formatTimeWithMeridiem(period.ends_at)}</span></div>
                              : <div className="timetable-version-grid-allocations">
                              {periodEntries.map(entry => <div className="timetable-version-grid-entry" key={entry.id}>
                                <b>{entry.subject_name}</b>
                                <span>{entry.class_name} · {entry.section_name}</span>
                                <span>{entry.teacher_username}{entry.room ? " · " + entry.room : ""}</span>
                                {entry.has_substitution_history && <small className="timetable-entry-lock-note">Removal locked: dated substitution history exists</small>}
                                <div className="timetable-version-grid-entry-actions">
                                  <button type="button" className="timetable-secondary timetable-icon-action" aria-label={`Edit allocation ${entry.subject_name} ${weekdays[day.iso_weekday - 1]} Period ${period.period_number}`} title="Edit allocation" onClick={() => editVersionEntry(entry)} disabled={configurationSaving || draftStatus !== "draft"}><Pencil size={14}/></button>
                                  <button type="button" className="timetable-secondary timetable-icon-action is-danger" aria-label={entry.has_substitution_history ? "Remove allocation unavailable: dated substitution history exists" : `Remove allocation ${entry.subject_name} ${weekdays[day.iso_weekday - 1]} Period ${period.period_number}`} title={entry.has_substitution_history ? "Cannot remove an allocation with dated substitution history" : "Remove allocation"} onClick={() => requestRemoveVersionEntry(entry)} disabled={configurationSaving || entry.has_substitution_history || draftStatus !== "draft"}><Trash2 size={14}/></button>
                                </div>
                              </div>)}
                              {periodEntries.length === 0 && <button type="button" className="timetable-version-grid-add" onClick={() => {
                                setEditingVersionEntryID(null);
                                setVersionEntryFieldErrors({});
                                setVersionEntryDraft(current => ({...current, section_id: String(versionSectionFilterID || sections[0]?.id || current.section_id || ""), assignment_id: "", period_id: String(period.id), day_of_week: String(day.iso_weekday), room: ""}));
                                setConfigurationError("");
                                setVersionEntryDialogOpen(true);
                              }} disabled={configurationSaving || draftStatus !== "draft"}><Plus size={13}/> Add class</button>}
                            </div>}
                          </div>
                        </td>;
                      })}
                    </tr>;
                    })}</tbody>
                  </table>
                </div> : <p className="timetable-config-empty" role="status">{versionGridDays.length ? "Add periods to the timing set assigned to a working day to start building the weekly timetable." : "Set at least one weekday as a working day and assign its timing set to build the weekly timetable."}</p>}
              </div></details>

              <details className="timetable-workspace-card"><summary><b>Publication readiness and preview</b><span className="timetable-card-toggle" aria-hidden="true"><ChevronUp className="is-open" size={16}/><ChevronDown className="is-closed" size={16}/></span></summary><div className="timetable-workspace-card-body">
              <section className={"timetable-version-readiness " + (versionReadiness?.is_ready ? "ready" : versionReadiness ? "blocked" : "pending")} aria-live="polite" aria-label="Publication prerequisites">
                <div><b>Publication prerequisites</b><strong className={versionReadiness?.is_ready ? "ready" : "blocked"}>{versionReadiness?.is_ready ? "Configuration ready" : "Blocked"}</strong></div>
                {versionReadiness ? <>
                  <p className="timetable-modal-summary"><span className="timetable-modal-value">{versionReadiness.weekday_count}/7</span> weekdays · <span className="timetable-modal-value">{versionReadiness.working_weekday_count}</span> working · <span className="timetable-modal-value">{versionReadiness.missing_period_count}</span> working days without a teaching period</p>
                  {versionReadiness.blockers.length > 0 && <ul>{versionReadiness.blockers.map((blocker,index) => <li key={index}>{blocker}</li>)}</ul>}
                </> : <p>Readiness could not be evaluated. Refresh the version configuration.</p>}
                <small>Readiness checks weekday and period prerequisites. The publication preview also checks effective allocations and operational dependencies; publishing always revalidates inside the locked transaction.</small>
              </section>
              {versions.find(version => version.id === selectedVersionID)?.status === "draft" && <section className="timetable-period-impact timetable-publication-preview" aria-label="Timetable publication preview">
                <div><b>Publication preview</b><strong className={publicationPreview?.can_publish ? "ready" : publicationPreview ? "blocked" : "pending"} aria-live="polite" aria-atomic="true">{publicationPreview?.can_publish ? "Ready to publish" : publicationPreview ? "Blocked" : "Preview required"}</strong></div>
                <label className="timetable-auto-publish-toggle">
                  <input type="checkbox" checked={autoPublishEnabled} disabled={publicationSaving || publicationPreviewLoading}
                    onChange={event => { setAutoPublishEnabled(event.target.checked); setPublicationPreview(null); setPublicationError(""); setPublicationSuccess(""); }}/>
                  <span><b>Automatically publish this timetable on the selected date</b><small>When enabled, the timetable is saved as a schedule and published automatically on that date after a fresh conflict check.</small></span>
                </label>
                <label>Effective from *
                  <DatePicker ariaLabel="Effective from" value={publicationEffectiveFrom} placeholder="Choose effective date" disabled={publicationPreviewLoading || publicationSaving} describedBy="timetable-publication-date-hint" onChange={value => { setPublicationEffectiveFrom(value); setPublicationPreview(null); setPublicationError(""); setPublicationSuccess(""); }}/>
                  <small id="timetable-publication-date-hint">Choose the first date this version should take effect.</small>
                </label>
                <button type="button" className="timetable-secondary" onClick={() => void loadPublicationPreview()}
                  disabled={!publicationEffectiveFrom || !versionReadiness?.is_ready || publicationPreviewLoading || publicationSaving}>
                  {publicationPreviewLoading ? "Checking impact…" : "Preview publication impact"}
                </button>
                {publicationPreviewLoading && <p className="timetable-config-progress" role="status" aria-live="polite">Checking publication impact and schedule conflicts…</p>}
                {publicationPreview && <>
                  <p className="timetable-modal-summary"><span className="timetable-modal-value">{publicationPreview.version.name}</span> · Effective <span className="timetable-modal-value">{publicationPreview.effective_from}</span> through <span className="timetable-modal-value">{publicationPreview.effective_until_exclusive}</span> (exclusive)</p>
                  <p className="timetable-modal-summary"><span className="timetable-modal-value">{publicationPreview.affected_dates.length}</span> affected dates · Sections: <span className="timetable-modal-value">{publicationPreview.affected_sections.join(", ") || "None"}</span> · Teachers: <span className="timetable-modal-value">{publicationPreview.affected_teachers.join(", ") || "None"}</span> · Rooms: <span className="timetable-modal-value">{publicationPreview.affected_rooms.join(", ") || "None"}</span></p>
                  {publicationPreview.conflicts.length > 0 && <div className="timetable-modal-error" role="alert"><b>Schedule conflicts</b><ul>{publicationPreview.conflicts.map((item,index) => <li key={index}>{item.date}: allocation conflict</li>)}</ul></div>}
                  {publicationPreview.blockers.length > 0 && <div className="timetable-modal-error" role="alert"><b>Publication blockers</b><ul>{publicationPreview.blockers.map((item,index) => <li key={index}>{item.date} · {item.code}: {item.message}</li>)}</ul></div>}
                  {publicationPreview.warnings.length > 0 && <div className="timetable-modal-warning"><b>Warnings</b><ul>{publicationPreview.warnings.map((item,index) => <li key={index}>{item}</li>)}</ul></div>}
                  <label>Publication reason *
                    <textarea id="timetable-publication-reason" value={publicationReason} maxLength={500} rows={3} required aria-describedby="timetable-publication-reason-hint timetable-publication-reason-count" disabled={publicationSaving}
                      onChange={event => setPublicationReason(event.target.value)} placeholder="Explain why this timetable version is being published."/>
                    <small id="timetable-publication-reason-hint">A reason is required before publishing; maximum 500 characters.</small>
                    <small id="timetable-publication-reason-count" className="timetable-publication-character-count" aria-live="polite">{publicationReason.length}/500 characters</small>
                  </label>
                  <button type="button" className="timetable-primary" onClick={() => autoPublishEnabled ? void schedulePublication() : setPublicationConfirmOpen(true)}
                    disabled={!publicationPreview.can_publish || !publicationReason.trim() || publicationReason.trim().length > 500 || publicationSaving}>
                    {publicationSaving ? (autoPublishEnabled ? "Scheduling…" : "Publishing…") : (autoPublishEnabled ? "Schedule auto-publish" : publicationPreview.current_publication ? "Review replacement" : "Review publish")}
                  </button>
                </>}
                {publicationSchedules.length > 0 && <div className="timetable-publication-schedule-history" aria-label="Automatic publication schedule history">
                  <b>Automatic publication schedule</b>
                  {publicationSchedules.map(schedule => <div className="timetable-publication-schedule-row" key={schedule.id}>
                    <span><strong>{schedule.effective_from}</strong><small>{schedule.school_timezone} · {schedule.attempts} attempt{schedule.attempts === 1 ? "" : "s"}</small></span>
                    <span className={`timetable-publication-schedule-status ${schedule.status}`}>{schedule.status}</span>
                    {schedule.status === "scheduled" && <button type="button" className="timetable-secondary timetable-publication-cancel" disabled={publicationSaving} onClick={() => setScheduleToCancel(schedule.id)}>Cancel schedule</button>}
                    {schedule.last_error && <small className="timetable-publication-schedule-error" role="alert">{schedule.last_error}</small>}
                  </div>)}
                </div>}
                {publicationError && <p className="timetable-modal-error" role="alert">{publicationError}</p>}
                {publicationSuccess && <p className="timetable-modal-success" role="status">{publicationSuccess}</p>}
              </section>}

              </div></details>

            </>}
            {configurationError && <div className="timetable-feedback error" role="alert">{configurationError}</div>}</div>}
                </article>;
              })}</div>
              : <p className="timetable-config-empty" role="status">No timetables have been created yet for this academic year.</p>}
          </section>


        </div>
      </section>

      {versionPeriodDialogTimingSetID !== null && <Modal className="timetable-modal timetable-version-period-dialog" open={versionPeriodDialogTimingSetID !== null} title={"Add period · " + (timingSets.find(set => set.id === versionPeriodDialogTimingSetID)?.name ?? "Timing set")} description="Add a teaching period or break to this timetable." onClose={() => { if (!configurationSaving) setVersionPeriodDialogTimingSetID(null); }} closeDisabled={configurationSaving}>
        {(() => { const timingSetID = versionPeriodDialogTimingSetID!; const draft = getVersionPeriodDraft(timingSetID); return <div className="timetable-version-period-new">
          <label>Number *<input id={"timetable-version-period-" + timingSetID + "-new-number"} type="number" min="1" step="1" required value={draft.period_number} aria-invalid={Boolean(versionPeriodFieldErrors.period_number)} aria-describedby={versionPeriodFieldErrors.period_number ? "version-period-number-error" : undefined} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={event => updateVersionPeriodDraft(timingSetID,"period_number",event.target.value)}/>{versionPeriodFieldErrors.period_number && <small className="app-field-error" id="version-period-number-error" role="alert">{versionPeriodFieldErrors.period_number}</small>}</label>
          <label>Period name *<input id={"timetable-version-period-" + timingSetID + "-new-name"} required value={draft.name} maxLength={80} aria-invalid={Boolean(versionPeriodFieldErrors.name)} aria-describedby={versionPeriodFieldErrors.name ? "version-period-name-error" : undefined} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={event => updateVersionPeriodDraft(timingSetID,"name",event.target.value)}/>{versionPeriodFieldErrors.name && <small className="app-field-error" id="version-period-name-error" role="alert">{versionPeriodFieldErrors.name}</small>}</label>
          <label>Starts *<VersionTimePicker ariaLabel="Starts" value={draft.starts_at} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={value => updateVersionPeriodDraft(timingSetID,"starts_at",value)}/>{versionPeriodFieldErrors.starts_at && <small className="app-field-error" role="alert">{versionPeriodFieldErrors.starts_at}</small>}</label>
          <label>Ends *<VersionTimePicker ariaLabel="Ends" value={draft.ends_at} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={value => updateVersionPeriodDraft(timingSetID,"ends_at",value)}/>{versionPeriodFieldErrors.ends_at && <small className="app-field-error" role="alert">{versionPeriodFieldErrors.ends_at}</small>}</label>
          <label className="timetable-checkbox"><input type="checkbox" checked={draft.is_break} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={event => updateVersionPeriodDraft(timingSetID,"is_break",event.target.checked)}/>This is a break period</label>
          {configurationError && <div className="timetable-feedback error" role="alert">{configurationError}</div>}
          <div className="timetable-version-dialog-actions"><button type="button" className="timetable-secondary" onClick={() => setVersionPeriodDialogTimingSetID(null)} disabled={configurationSaving}>Cancel</button><button type="button" className="timetable-primary" onClick={() => void createVersionPeriod(timingSetID)} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"}>{configurationSaving ? "Saving…" : "Add period"}</button></div>
        </div>; })()}
      </Modal>}
      {editingVersionPeriodID !== null && versionPeriodEditDraft && (() => {
        const period = versionPeriods.find(item => item.id === editingVersionPeriodID);
        if (!period) return null;
        const changed = versionPeriodHasChanges(period);
        return <Modal className="timetable-modal timetable-version-period-dialog" open title={"Edit period · " + period.name} description="Update the period details for this timetable." onClose={() => { if (!configurationSaving) cancelVersionPeriodEdit(); }} closeDisabled={configurationSaving}>
          <div className="timetable-version-period-new timetable-version-period-edit-form">
            <label>Number *<input id={"timetable-version-period-" + period.id + "-number"} type="number" min="1" step="1" required value={versionPeriodEditDraft.period_number} aria-invalid={Boolean(versionPeriodFieldErrors.period_number)} disabled={configurationSaving} onChange={event => { setVersionPeriodEditDraft(current => current ? { ...current, period_number: event.target.value } : current); setVersionPeriodFieldErrors(current => ({ ...current, period_number: "" })); }}/>{versionPeriodFieldErrors.period_number && <small className="app-field-error" role="alert">{versionPeriodFieldErrors.period_number}</small>}</label>
            <label>Period name *<input id={"timetable-version-period-" + period.id + "-name"} required value={versionPeriodEditDraft.name} maxLength={80} aria-invalid={Boolean(versionPeriodFieldErrors.name)} disabled={configurationSaving} onChange={event => { setVersionPeriodEditDraft(current => current ? { ...current, name: event.target.value } : current); setVersionPeriodFieldErrors(current => ({ ...current, name: "" })); }}/>{versionPeriodFieldErrors.name && <small className="app-field-error" role="alert">{versionPeriodFieldErrors.name}</small>}</label>
            <label>Starts *<VersionTimePicker ariaLabel="Edit period starts" value={versionPeriodEditDraft.starts_at} disabled={configurationSaving} onChange={value => { setVersionPeriodEditDraft(current => current ? { ...current, starts_at: value } : current); setVersionPeriodFieldErrors(current => ({ ...current, starts_at: "" })); }}/>{versionPeriodFieldErrors.starts_at && <small className="app-field-error" role="alert">{versionPeriodFieldErrors.starts_at}</small>}</label>
            <label>Ends *<VersionTimePicker ariaLabel="Edit period ends" value={versionPeriodEditDraft.ends_at} disabled={configurationSaving} onChange={value => { setVersionPeriodEditDraft(current => current ? { ...current, ends_at: value } : current); setVersionPeriodFieldErrors(current => ({ ...current, ends_at: "" })); }}/>{versionPeriodFieldErrors.ends_at && <small className="app-field-error" role="alert">{versionPeriodFieldErrors.ends_at}</small>}</label>
            <label className="timetable-checkbox"><input type="checkbox" checked={versionPeriodEditDraft.is_break} disabled={configurationSaving} onChange={event => setVersionPeriodEditDraft(current => current ? { ...current, is_break: event.target.checked } : current)}/>This is a break period</label>
            {configurationError && <div className="timetable-feedback error" role="alert">{configurationError}</div>}
            <div className="timetable-version-dialog-actions">
              <button type="button" className="timetable-secondary" onClick={cancelVersionPeriodEdit} disabled={configurationSaving}>Cancel</button>
              <button type="button" className="timetable-primary" onClick={() => void saveVersionPeriod(period)} disabled={!changed || configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"}>{configurationSaving ? "Saving…" : "Save changes"}</button>
            </div>
          </div>
        </Modal>;
      })()}
      <Modal className="timetable-modal timetable-publication-confirm-dialog" open={publicationConfirmOpen} title={publicationPreview?.current_publication ? "Replace published timetable?" : "Publish timetable?"} description="One published timetable applies to all classes and sections." onClose={() => { if (!publicationSaving) setPublicationConfirmOpen(false); }} closeDisabled={publicationSaving}>
        <div className="timetable-publication-replacement">
          {publicationPreview?.current_publication ? <section>
            <b>Current timetable</b>
            <p>{publicationPreview.current_publication.name} · Active since {publicationPreview.current_publication.effective_from}{publicationPreview.current_publication.end_date ? " · Configured through " + publicationPreview.current_publication.end_date : ""}</p>
            <strong>Will become inactive</strong>
          </section> : <section>
            <b>Current timetable</b>
            <p>No currently published timetable is active.</p>
          </section>}
          <section>
            <b>New timetable</b>
            <p>{publicationPreview?.version.name}</p>
            <strong>Will become active from {publicationPreview?.effective_from}</strong>
          </section>
          <p className="timetable-modal-summary">The existing publication history will be retained. The new timetable is rechecked by the server before it becomes active.</p>
          <div className="app-modal-actions">
            <button type="button" className="app-modal-cancel" onClick={() => setPublicationConfirmOpen(false)} disabled={publicationSaving}>Review</button>
            <button type="button" className="app-modal-confirm" onClick={() => void confirmPublication()} disabled={publicationSaving}>
              {publicationSaving ? "Publishing…" : "Confirm replacement"}
            </button>
          </div>
        </div>
      </Modal>
      <Modal className="timetable-modal timetable-publication-cancel-dialog" open={scheduleToCancel !== null} title="Cancel automatic publication?" description="This will stop the scheduled publication if the worker has not started processing it." onClose={() => { if (!publicationSaving) setScheduleToCancel(null); }} closeDisabled={publicationSaving}>
        <p className="timetable-modal-summary">A schedule that is already processing cannot be cancelled. No timetable will be published by this cancellation action.</p>
        <div className="app-modal-actions">
          <button type="button" className="app-modal-cancel" onClick={() => setScheduleToCancel(null)} disabled={publicationSaving}>Keep schedule</button>
          <button type="button" className="app-modal-confirm" onClick={() => void cancelScheduledPublication()} disabled={publicationSaving}>
            {publicationSaving ? "Cancelling…" : "Cancel schedule"}
          </button>
        </div>
      </Modal>
      <Modal className="timetable-modal timetable-version-entry-dialog" open={versionEntryDialogOpen} title={editingVersionEntryID ? "Edit timetable allocation" : "Add timetable allocation"} description="Choose a section, active teacher-subject assignment, working weekday and matching teaching period." onClose={() => { if (!configurationSaving) { setVersionEntryDialogOpen(false); setEditingVersionEntryID(null); setConfigurationError(""); setVersionEntryFieldErrors({}); } }} closeDisabled={configurationSaving}>
        <div className="timetable-version-entry-form">
          <label>Class / section *
            <Select required ariaLabel="Version entry section" value={versionEntryDraft.section_id} invalid={Boolean(versionEntryFieldErrors.section_id)} describedBy={versionEntryFieldErrors.section_id ? "version-entry-section-error" : undefined} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft" || versions.find(version => version.id === selectedVersionID)?.scope_type === "section_override"} onChange={value => { setVersionEntryDraft(current => ({ ...current, section_id: value, assignment_id: "" })); setVersionEntryFieldErrors(current => ({ ...current, section_id: "", assignment_id: "" })); }} options={sections.filter(section => versions.find(version => version.id === selectedVersionID)?.scope_type !== "section_override" || section.id === versions.find(version => version.id === selectedVersionID)?.section_id).map(section => ({ value: String(section.id), label: section.class_name + " · " + section.name }))} placeholder="Choose section"/>
            {versionEntryFieldErrors.section_id && <small className="app-field-error" id="version-entry-section-error" role="alert">{versionEntryFieldErrors.section_id}</small>}
          </label>
          <label>Teacher and subject *
            <Select required ariaLabel="Version entry teacher and subject" value={versionEntryDraft.assignment_id} invalid={Boolean(versionEntryFieldErrors.assignment_id)} describedBy={versionEntryFieldErrors.assignment_id ? "version-entry-assignment-error" : undefined} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft" || !versionEntryDraft.section_id} onChange={value => { setVersionEntryDraft(current => ({ ...current, assignment_id: value })); setVersionEntryFieldErrors(current => ({ ...current, assignment_id: "" })); }} options={assignments.filter(item => isOngoingTimetableAssignment(item) && item.section_id === Number(versionEntryDraft.section_id)).map(item => ({ value: String(item.id), label: item.subject_name + " · " + item.teacher_username }))} placeholder="Choose assignment"/>
            {versionEntryFieldErrors.assignment_id && <small className="app-field-error" id="version-entry-assignment-error" role="alert">{versionEntryFieldErrors.assignment_id}</small>}
          </label>
          <label>Working weekday *
            <Select required ariaLabel="Version entry weekday" value={versionEntryDraft.day_of_week} invalid={Boolean(versionEntryFieldErrors.day_of_week)} describedBy={versionEntryFieldErrors.day_of_week ? "version-entry-weekday-error" : undefined} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={value => { setVersionEntryDraft(current => ({ ...current, day_of_week: value, period_id: "" })); setVersionEntryFieldErrors(current => ({ ...current, day_of_week: "", period_id: "" })); }} options={versionWeekdays.filter(day => day.day_state === "working").map(day => ({ value: String(day.iso_weekday), label: weekdays[day.iso_weekday - 1] }))} placeholder="Choose working day"/>
            {versionEntryFieldErrors.day_of_week && <small className="app-field-error" id="version-entry-weekday-error" role="alert">{versionEntryFieldErrors.day_of_week}</small>}
          </label>
          <label>Teaching period *
            <Select required ariaLabel="Version entry period" value={versionEntryDraft.period_id} invalid={Boolean(versionEntryFieldErrors.period_id)} describedBy={versionEntryFieldErrors.period_id ? "version-entry-period-error" : undefined} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft" || !versionEntryDraft.day_of_week} onChange={value => { setVersionEntryDraft(current => ({ ...current, period_id: value })); setVersionEntryFieldErrors(current => ({ ...current, period_id: "" })); }} options={versionPeriods.filter(period => !period.is_break && period.timing_set_id === versionWeekdays.find(day => day.iso_weekday === Number(versionEntryDraft.day_of_week))?.timing_set_id).map(period => ({ value: String(period.id), label: "P" + period.period_number + " · " + period.name + " · " + period.starts_at + "–" + period.ends_at }))} placeholder="Choose period"/>
            {versionEntryFieldErrors.period_id && <small className="app-field-error" id="version-entry-period-error" role="alert">{versionEntryFieldErrors.period_id}</small>}
          </label>
          <label className="timetable-version-entry-room">Room (optional)<input value={versionEntryDraft.room} maxLength={80} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft"} onChange={event => setVersionEntryDraft(current => ({ ...current, room: event.target.value }))}/></label>
          {configurationError && <div className="timetable-feedback error timetable-version-entry-error" role="alert">{configurationError}</div>}
          <div className="timetable-version-dialog-actions">
            <button type="button" className="timetable-secondary" onClick={() => { setVersionEntryDialogOpen(false); setEditingVersionEntryID(null); setConfigurationError(""); setVersionEntryFieldErrors({}); }} disabled={configurationSaving}>Cancel</button>
            <button type="button" className="timetable-primary" onClick={() => void saveVersionEntry()} disabled={configurationSaving || versions.find(version => version.id === selectedVersionID)?.status !== "draft" || (editingVersionEntryID !== null && !versionEntryHasChanges())}>{configurationSaving ? "Saving…" : editingVersionEntryID ? "Save allocation" : "Add allocation"}</button>
          </div>
        </div>
      </Modal>
      </>}
      <Modal className="timetable-modal" open={dialog === "period"} title={editingPeriod ? "Edit timetable period" : "Add timetable period"} description={editingPeriod ? "Review every class using this period before changing its shared timing." : "Define a school-wide teaching period or break for this academic year."} onClose={closeDialog} closeDisabled={saving}>
        <form ref={formRef} className="timetable-form" onSubmit={submitPeriod} noValidate>
          <label>Period number *<input id="timetable-period-number" type="number" min="1" step="1" value={periodDraft.period_number} placeholder="e.g. 1" onChange={event => { setPeriodDraft(current => ({ ...current, period_number: event.target.value })); setFieldErrors(current => ({ ...current, period_number: "" })); }} aria-invalid={Boolean(fieldErrors.period_number)} aria-describedby={fieldErrors.period_number ? "timetable-period-number-error" : "timetable-period-number-help"} required/><small id="timetable-period-number-help">Enter 1 for the first period, 2 for the second, and so on.</small>{fieldErrors.period_number && <small className="app-field-error" id="timetable-period-number-error" role="alert">{fieldErrors.period_number}</small>}</label>
          <label>Period name *<input id="timetable-period-name" value={periodDraft.name} placeholder="e.g. Period 1 or Lunch Break" maxLength={80} onChange={event => { setPeriodDraft(current => ({ ...current, name: event.target.value })); setFieldErrors(current => ({ ...current, name: "" })); }} aria-invalid={Boolean(fieldErrors.name)} aria-describedby={fieldErrors.name ? "timetable-period-name-error" : undefined} required/>{fieldErrors.name && <small className="app-field-error" id="timetable-period-name-error" role="alert">{fieldErrors.name}</small>}</label>
          <div className="timetable-time-fields">
            <label>Starts at *<input id="timetable-period-start" type="time" onClick={event => event.currentTarget.showPicker?.()} value={periodDraft.starts_at} placeholder="e.g. 08:00" onChange={event => { setPeriodDraft(current => ({ ...current, starts_at: event.target.value })); setFieldErrors(current => ({ ...current, starts_at: "" })); }} aria-invalid={Boolean(fieldErrors.starts_at)} aria-describedby={fieldErrors.starts_at ? "timetable-period-start-error" : "timetable-period-start-help"} required/><small id="timetable-period-start-help">Use the 24-hour clock, for example 08:00.</small>{fieldErrors.starts_at && <small className="app-field-error" id="timetable-period-start-error" role="alert">{fieldErrors.starts_at}</small>}</label>
            <label>Ends at *<input id="timetable-period-end" type="time" onClick={event => event.currentTarget.showPicker?.()} value={periodDraft.ends_at} placeholder="e.g. 08:45" onChange={event => { setPeriodDraft(current => ({ ...current, ends_at: event.target.value })); setFieldErrors(current => ({ ...current, ends_at: "" })); }} aria-invalid={Boolean(fieldErrors.ends_at)} aria-describedby={fieldErrors.ends_at ? "timetable-period-end-error" : "timetable-period-end-help"} required/><small id="timetable-period-end-help">Use the 24-hour clock, for example 08:45.</small>{fieldErrors.ends_at && <small className="app-field-error" id="timetable-period-end-error" role="alert">{fieldErrors.ends_at}</small>}</label>
          </div>
          <div><label className="timetable-checkbox"><input id="timetable-period-break" type="checkbox" checked={periodDraft.is_break} onChange={event => { setPeriodDraft(current => ({ ...current, is_break: event.target.checked })); setFieldErrors(current => ({ ...current, is_break: "" })); }} aria-invalid={Boolean(fieldErrors.is_break)} aria-describedby={fieldErrors.is_break ? "timetable-period-break-error" : undefined}/> This is a break period</label>{fieldErrors.is_break && <small className="app-field-error" id="timetable-period-break-error" role="alert">{fieldErrors.is_break}</small>}</div>
          {editingPeriod && <section className="timetable-period-impact" aria-live="polite">
            <div><b>Schedule impact</b><strong>{periodImpactEntries.length} {periodImpactEntries.length === 1 ? "class" : "classes"} use this period</strong></div>
            <p>Current time: {editingPeriod.starts_at}–{editingPeriod.ends_at}</p>
            {periodImpactEntries.length ? <ul>{periodImpactEntries.map(entry => <li key={entry.id}><p className="timetable-modal-summary"><b>{weekdays[entry.day_of_week - 1]}</b> · <span className="timetable-modal-value">{entry.class_name}</span> · Section <span className="timetable-modal-value">{entry.section_name}</span> · <span className="timetable-modal-value">{entry.subject_name}</span> · <span className="timetable-modal-value">{entry.teacher_username}</span></p></li>)}</ul> : <p>No recurring classes currently use this period.</p>}
            <small>Changing this period updates the displayed time for every listed recurring class. Existing substitution records keep their saved historical timing. Current or future active substitutions must be cancelled before changing the period's timing; the server checks this again when saving.</small>
          </section>}
          <div className="timetable-form-actions"><button type="button" className="timetable-secondary" onClick={closeDialog} disabled={saving}>Cancel</button><button type="submit" className="timetable-primary" disabled={saving}>{saving ? "Saving…" : editingPeriod ? "Save changes" : "Save period"}</button></div>
        </form>
      </Modal>

      <Modal className="timetable-modal" open={dialog === "entry"} title={editingEntry ? "Edit timetable class" : "Add class to timetable"} description={editingEntry ? "Update the assigned subject, teacher or slot. Existing substitution history is protected." : "Choose an active teacher-subject assignment and a free weekly slot."} onClose={closeDialog} closeDisabled={saving}>
        <form ref={formRef} className="timetable-form" onSubmit={submitEntry} noValidate>
          <label>Class / section *<Select required ariaLabel="Class / section" value={entryDraft.section_id} onChange={value => { setEntryDraft(current => ({ ...current, section_id: value, assignment_id: "" })); setAssignmentSearch(""); setFieldErrors(current => ({ ...current, section_id: "", assignment_id: "" })); }} options={sections.map(section => ({ value: String(section.id), label: `${section.class_name} · Section ${section.name}` }))} placeholder="Select section" invalid={Boolean(fieldErrors.section_id)} describedBy={fieldErrors.section_id ? "timetable-section-error" : undefined}/>{fieldErrors.section_id && <small className="app-field-error" id="timetable-section-error" role="alert">{fieldErrors.section_id}</small>}</label>
          <label>Find assigned teacher or subject<input aria-label="Search teacher or subject assignment" type="search" value={assignmentSearch} onChange={event => { setAssignmentSearch(event.target.value); setEntryDraft(current => ({ ...current, assignment_id: "" })); setFieldErrors(current => ({ ...current, assignment_id: "" })); }} placeholder="Type a subject or teacher name" disabled={!entryDraft.section_id}/></label>
          <label>Teacher and subject assignment *<Select required ariaLabel="Teacher and subject assignment" value={entryDraft.assignment_id} onChange={value => { setEntryDraft(current => ({ ...current, assignment_id: value })); setFieldErrors(current => ({ ...current, assignment_id: "" })); }} options={filteredAssignments.map(item => ({ value: String(item.id), label: `${item.subject_name} · ${item.teacher_username}` }))} placeholder="Select assigned teacher and subject" disabled={!entryDraft.section_id} invalid={Boolean(fieldErrors.assignment_id)} describedBy={fieldErrors.assignment_id ? "timetable-assignment-error" : undefined}/>{fieldErrors.assignment_id && <small className="app-field-error" id="timetable-assignment-error" role="alert">{fieldErrors.assignment_id}</small>}{assignmentSearch.trim() && filteredAssignments.length === 0 && <small className="timetable-search-empty">No assigned teacher or subject matches “{assignmentSearch.trim()}”.</small>}</label>
          <label>Period *<Select required ariaLabel="Teaching period" value={entryDraft.period_id} onChange={value => { setEntryDraft(current => ({ ...current, period_id: value })); setFieldErrors(current => ({ ...current, period_id: "" })); }} options={periods.filter(period => !period.is_break).map(period => ({ value: String(period.id), label: `${period.period_number}. ${period.name} · ${period.starts_at}–${period.ends_at}` }))} placeholder="Select period" invalid={Boolean(fieldErrors.period_id)} describedBy={fieldErrors.period_id ? "timetable-entry-period-error" : undefined}/>{fieldErrors.period_id && <small className="app-field-error" id="timetable-entry-period-error" role="alert">{fieldErrors.period_id}</small>}</label>
          <label>Day of week *<Select required ariaLabel="Day of week" value={entryDraft.day_of_week} onChange={value => { setEntryDraft(current => ({ ...current, day_of_week: value })); setFieldErrors(current => ({ ...current, day_of_week: "" })); }} options={weekdays.map((day,index) => ({ value: String(index+1), label: day }))} invalid={Boolean(fieldErrors.day_of_week)} describedBy={fieldErrors.day_of_week ? "timetable-day-error" : undefined}/>{fieldErrors.day_of_week && <small className="app-field-error" id="timetable-day-error" role="alert">{fieldErrors.day_of_week}</small>}</label>
          <label>Room (Optional)<input value={entryDraft.room} maxLength={80} onChange={event => setEntryDraft(current => ({ ...current, room: event.target.value }))} placeholder="e.g. Room 12"/></label>
          {selectedEntrySection && selectedEntryAssignment && selectedEntryPeriod && selectedEntryDay > 0 && <section className="timetable-slot-review" aria-live="polite">
            <div className="timetable-slot-review-heading"><b>Slot review · <span className="timetable-modal-value">{weekdays[selectedEntryDay - 1]}</span> · <span className="timetable-modal-value">Period {selectedEntryPeriod.period_number}</span></b><span>School-wide schedule check</span></div>
            <div className={"timetable-slot-review-result " + (teacherSlotConflict ? "conflict" : "clear")}>
              <strong>Teacher schedule</strong>
              <p>{teacherSlotConflict
                ? <>Already scheduled: <span className="timetable-modal-value">{teacherSlotConflictEntry?.subject_name}</span> · <span className="timetable-modal-value">{teacherSlotConflictEntry?.class_name} {teacherSlotConflictEntry?.section_name}</span></>
                : "No existing recurring class for this teacher in the selected slot."}</p>
            </div>
            <div className={"timetable-slot-review-result " + (sectionSlotConflict ? "conflict" : "clear")}>
              <strong>Section schedule</strong>
              <p>{sectionSlotConflict
                ? <>Already scheduled: <span className="timetable-modal-value">{sectionSlotConflictEntry?.subject_name}</span></>
                : "No existing class for this section in the selected slot."}</p>
            </div>
            {(teacherDayEntries.length > 0 || sectionDayEntries.length > 0) && <div className="timetable-slot-review-lists">
              {teacherDayEntries.length > 0 && <div><b>Teacher's other classes on {weekdays[selectedEntryDay - 1]}</b><p>{teacherDayEntries.map((item,index) => <span key={"teacher-" + item.id}>{index > 0 ? " · " : ""}<span className="timetable-modal-value">P{item.period_number}</span> · <span className="timetable-modal-value">{item.subject_name}</span> · <span className="timetable-modal-value">{item.class_name} {item.section_name}</span></span>)}</p></div>}
              {sectionDayEntries.length > 0 && <div><b>Other classes in {selectedEntrySection.class_name} · {selectedEntrySection.name}</b><p>{sectionDayEntries.map((item,index) => <span key={"section-" + item.id}>{index > 0 ? " · " : ""}<span className="timetable-modal-value">P{item.period_number}</span> · <span className="timetable-modal-value">{item.subject_name}</span> · <span className="timetable-modal-value">{item.teacher_username}</span></span>)}</p></div>}
            </div>}
            <small>Only saved recurring timetable entries are shown. An empty slot does not establish staff availability. The database rechecks conflicts when you save.</small>
          </section>}
          <div className="timetable-form-actions"><button type="button" className="timetable-secondary" onClick={closeDialog} disabled={saving}>Cancel</button><button type="submit" className="timetable-primary" disabled={saving}>{saving ? "Saving…" : editingEntry ? "Save changes" : "Add to timetable"}</button></div>
        </form>
      </Modal>
    </section>
  );
}