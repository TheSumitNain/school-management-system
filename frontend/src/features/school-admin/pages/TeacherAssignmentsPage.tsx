import { useCallback, useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { notifyToast } from "../../../shared/notifications";
import { ArrowDown, MoreVertical, Plus, RefreshCw, UserRoundX } from "lucide-react";
import { api, ApiError } from "../../../lib/api";
import {
  createClassInchargeAssignment, createTeacherSubjectAssignment,
  getClassInchargeAssignments, getEligibleSchoolTeachers, getTeacherSubjectAssignments,
  endClassInchargeAssignment, replaceClassInchargeAssignment, endTeacherSubjectAssignment, revokeClassInchargeAssignment, revokeTeacherSubjectAssignment, previewTeacherSubjectAssignmentDependencies, getTeacherSubjectQualificationReview,
  type ClassInchargeAssignment, type EligibleSchoolTeacher, type TeacherSubjectAssignment, type TeacherSubjectAssignmentDependencyPreview, type TeacherAssignmentTimetableResolution, type TeacherSubjectQualificationReview,
} from "../api";
import { Select } from "../../../shared/components/Select";
import { Modal } from "../../../shared/components/Modal";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { DatePicker } from "../../../shared/components/DatePicker";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { formatSchoolTimestamp, schoolDateValueForTimezone } from "../../../shared/date/schoolDate";
import "./TeacherAssignmentsPage.css";

type Year = { id: number; name: string; status: string; is_current: boolean; starts_on: string; ends_on: string };
type Section = { id: number; academic_year_id: number; class_id: number; name: string; is_active: boolean };
type SchoolClass = { id: number; name: string; is_active: boolean };
type Subject = { id: number; name: string; is_active: boolean };

type Props = { permissions: string[] };


type TeacherAutocompleteProps = {
  teachers: EligibleSchoolTeacher[];
  value: string;
  onChange: (value: string) => void;
  ariaLabel: string;
  invalid?: boolean;
  describedBy?: string;
  disabled?: boolean;
};

function TeacherAutocomplete({ teachers, value, onChange, ariaLabel, invalid = false, describedBy, disabled = false }: TeacherAutocompleteProps) {
  const [query, setQuery] = useState("");
  const [open, setOpen] = useState(false);
  const rootRef = useRef<HTMLDivElement>(null);
  const selected = teachers.find(teacher => String(teacher.principal_id) === value);
  const normalizedQuery = query.trim().toLocaleLowerCase();
  const matches = normalizedQuery
    ? teachers.filter(teacher => teacher.username.toLocaleLowerCase().includes(normalizedQuery)).slice(0, 8)
    : [];

  useEffect(() => {
    if (!open) return;
    const closeOutside = (event: PointerEvent) => {
      if (event.target instanceof Node && !rootRef.current?.contains(event.target)) setOpen(false);
    };
    document.addEventListener("pointerdown", closeOutside);
    return () => document.removeEventListener("pointerdown", closeOutside);
  }, [open]);

  function chooseTeacher(teacher: EligibleSchoolTeacher) {
    onChange(String(teacher.principal_id));
    setQuery(teacher.username);
    setOpen(false);
  }

  return (
    <div className="assignment-teacher-autocomplete" ref={rootRef}>
      <input
        type="text"
        role="combobox"
        aria-label={ariaLabel}
        aria-autocomplete="list"
        aria-expanded={open && normalizedQuery.length > 0}
        aria-controls={`${ariaLabel.replace(/[^a-z0-9]/gi, "-").toLowerCase()}-results`}
        aria-invalid={invalid || undefined}
        aria-describedby={describedBy}
        autoComplete="off"
        placeholder="Type to search eligible teachers..."
        value={open ? query : selected?.username ?? query}
        disabled={disabled}
        onFocus={() => setOpen(query.trim().length > 0)}
        onBlur={() => setOpen(false)}
        onChange={event => {
          setQuery(event.target.value);
          setOpen(true);
          if (value) onChange("");
        }}
        onKeyDown={event => {
          if (event.key === "Escape") setOpen(false);
          if (event.key === "Enter" && matches.length === 1) {
            event.preventDefault();
            chooseTeacher(matches[0]);
          }
        }}
      />
      {open && normalizedQuery.length > 0 && (
        <div
          className="assignment-teacher-results"
          id={`${ariaLabel.replace(/[^a-z0-9]/gi, "-").toLowerCase()}-results`}
          role="listbox"
          aria-label={`${ariaLabel} matching results`}
        >
          {matches.length > 0 ? matches.map(teacher => (
            <button
              key={teacher.principal_id}
              type="button"
              role="option"
              aria-selected={String(teacher.principal_id) === value}
              onMouseDown={event => event.preventDefault()}
              onClick={() => chooseTeacher(teacher)}
            >
              <span>{teacher.username}</span>
              {String(teacher.principal_id) === value && <span aria-hidden="true">Selected</span>}
            </button>
          )) : <p role="status">No matching teachers found.</p>}
        </div>
      )}
    </div>
  );
}

function positionAssignmentMenu(menu: HTMLDetailsElement) {
  const trigger = menu.querySelector("summary");
  const popover = menu.querySelector<HTMLElement>(".assignment-row-menu-popover");
  if (!trigger || !popover) return;
  const triggerRect = trigger.getBoundingClientRect();
  const popoverRect = popover.getBoundingClientRect();
  const gap = 5;
  const edge = 8;
  const fitsBelow = window.innerHeight - triggerRect.bottom >= popoverRect.height + gap + edge;
  const fitsAbove = triggerRect.top >= popoverRect.height + gap + edge;
  const top = fitsBelow || !fitsAbove
    ? Math.max(edge, Math.min(window.innerHeight - popoverRect.height - edge, triggerRect.bottom + gap))
    : Math.max(edge, triggerRect.top - popoverRect.height - gap);
  const left = Math.max(edge, Math.min(window.innerWidth - popoverRect.width - edge, triggerRect.right - popoverRect.width));
  popover.style.top = `${top}px`;
  popover.style.left = `${left}px`;
}

function formatAssignmentDate(value?: string | null) {
  if (!value) return "";
  const [year, month, day] = value.slice(0, 10).split("-");
  const monthNames = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
  const monthName = monthNames[Number(month) - 1];
  return year && day && monthName ? `${day}-${monthName}-${year}` : value.slice(0, 10);
}

function assignmentPeriod(item: { effective_from: string; effective_to?: string | null; revoked_at?: string | null }, timeZone: string | null) {
  const start = formatAssignmentDate(item.effective_from);
  const end = formatAssignmentDate(item.effective_to);
  const revokedOn = item.revoked_at
    ? formatSchoolTimestamp(item.revoked_at, timeZone, "en-IN")
    : "";
  const ending = end || (revokedOn ? `Revoked on ${revokedOn}` : "Ongoing");
  return `${start} – ${ending}`;
}

export function TeacherAssignmentsPage({ permissions }: Props) {
  const { timeZone, configured } = useSchoolTimezone();
  const today = configured && timeZone ? schoolDateValueForTimezone(timeZone) : "";
  const canReadSubjects = permissions.includes("subjects.read");
  const canReadYears = permissions.includes("academic_years.read");
  const canReadClasses = permissions.includes("classes.read");
  const canReadTeacherAssignments = permissions.includes("teacher_assignments.read");
  const canManageTeacherAssignments = permissions.includes("teacher_assignments.manage");
  const canReadIncharges = permissions.includes("class_incharge_assignments.read");
  const canManageIncharges = permissions.includes("class_incharge_assignments.manage");
  const canManageTimetable = permissions.includes("timetable.manage");
  const [years, setYears] = useState<Year[]>([]);
  const [sections, setSections] = useState<Section[]>([]);
  const [classes, setClasses] = useState<SchoolClass[]>([]);
  const [subjects, setSubjects] = useState<Subject[]>([]);
  const [teachers, setTeachers] = useState<EligibleSchoolTeacher[]>([]);
  const [assignments, setAssignments] = useState<TeacherSubjectAssignment[]>([]);
  const [assignmentCandidates, setAssignmentCandidates] = useState<TeacherSubjectAssignment[]>([]);
  const [incharges, setIncharges] = useState<ClassInchargeAssignment[]>([]);
  const [subjectOffset, setSubjectOffset] = useState(0);
  const [inchargeOffset, setInchargeOffset] = useState(0);
  const [subjectRefreshKey, setSubjectRefreshKey] = useState(0);
  const [inchargeRefreshKey, setInchargeRefreshKey] = useState(0);
  const [subjectPagination, setSubjectPagination] = useState({ limit: 50, offset: 0, total: 0 });
  const [inchargePagination, setInchargePagination] = useState({ limit: 50, offset: 0, total: 0 });
  const [subjectListLoading, setSubjectListLoading] = useState(false);
  const [inchargeListLoading, setInchargeListLoading] = useState(false);
  const [yearID, setYearID] = useState("");
  const [sectionID, setSectionID] = useState("");
  const [subjectID, setSubjectID] = useState("");
  const [teacherID, setTeacherID] = useState("");
  const [qualificationReview, setQualificationReview] = useState<TeacherSubjectQualificationReview | null>(null);
  const [qualificationReviewLoading, setQualificationReviewLoading] = useState(false);
  const [effectiveFrom, setEffectiveFrom] = useState("");
  const [effectiveTo, setEffectiveTo] = useState("");
  const [inchargeYearID, setInchargeYearID] = useState("");
  const [inchargeSectionID, setInchargeSectionID] = useState("");
  const [inchargeTeacherID, setInchargeTeacherID] = useState("");
  const [inchargeEffectiveFrom, setInchargeEffectiveFrom] = useState("");
  const [inchargeEffectiveTo, setInchargeEffectiveTo] = useState("");
  const [assignmentYearID, setAssignmentYearID] = useState("current");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const [loadErrors, setLoadErrors] = useState<Record<string, string>>({});
  const [subjectDialogOpen,setSubjectDialogOpen]=useState(false);
  const [inchargeDialogOpen,setInchargeDialogOpen]=useState(false);
  const [fieldErrors,setFieldErrors]=useState<Record<string,string>>({});
  const [subjectToRevoke,setSubjectToRevoke]=useState<TeacherSubjectAssignment|null>(null);
  const [subjectRevokeError,setSubjectRevokeError]=useState("");
  const [subjectDependencyPreview,setSubjectDependencyPreview]=useState<TeacherSubjectAssignmentDependencyPreview|null>(null);
  const [inchargeToRevoke,setInchargeToRevoke]=useState<ClassInchargeAssignment|null>(null);
  const [inchargeRevokeError,setInchargeRevokeError]=useState("");
  const [endTarget,setEndTarget]=useState<{kind:"subject";item:TeacherSubjectAssignment}|{kind:"incharge";item:ClassInchargeAssignment}|null>(null);
  const [endDate,setEndDate]=useState("");
  const [endError,setEndError]=useState("");
  const [endPreview,setEndPreview]=useState<TeacherSubjectAssignmentDependencyPreview|null>(null);
  const [endPreviewLoading,setEndPreviewLoading]=useState(false);
  const [endResolutions,setEndResolutions]=useState<Record<string,string>>({});
  const [replaceInchargeTarget,setReplaceInchargeTarget]=useState<ClassInchargeAssignment|null>(null);
  const [replacementTeacherID,setReplacementTeacherID]=useState("");
  const [replacementEffectiveFrom,setReplacementEffectiveFrom]=useState("");
  const [replacementError,setReplacementError]=useState("");
  const inchargeSectionRef = useRef<HTMLElement>(null);
  const assignmentCreateInFlightRef = useRef(false);
  const lifecycleActionInFlightRef = useRef(false);
  const loadRequestIDRef = useRef(0);
  const lifecyclePreviewControllerRef = useRef<AbortController | null>(null);

  const load = useCallback(async () => {
    const requestID = ++loadRequestIDRef.current;
    setLoading(true);
    setLoadErrors({});
    const jobs: Promise<unknown>[] = [];
    const keys: string[] = [];
    if (canReadYears) { keys.push("years"); jobs.push(api<{ academic_years: Year[] }>("/school/academic-years")); }
    if (canManageTeacherAssignments || canManageIncharges) {
      keys.push("classes"); jobs.push(api<{ classes: SchoolClass[] }>("/school/classes"));
      keys.push("sections"); jobs.push(api<{ sections: Section[] }>("/school/sections"));
    }
    if (canManageTeacherAssignments) { keys.push("subjects"); jobs.push(api<{ subjects: Subject[] }>("/school/subjects")); }
    if (canManageTeacherAssignments || canManageIncharges) {
      keys.push("teachers"); jobs.push(getEligibleSchoolTeachers());
    }
    const results = await Promise.allSettled(jobs);
    if (requestID !== loadRequestIDRef.current) return;
    const errors: Record<string, string> = {};
    results.forEach((result, index) => {
      if (result.status === "rejected") {
        switch (keys[index]) {
          case "years": setYears([]); break;
          case "classes": setClasses([]); break;
          case "sections": setSections([]); break;
          case "subjects": setSubjects([]); break;
          case "teachers": setTeachers([]); break;
        }
        errors[keys[index]] = result.reason instanceof Error ? result.reason.message : "Unable to load assignment data.";
        return;
      }
      const data = result.value as Record<string, unknown>;
      switch (keys[index]) {
        case "years": setYears((data.academic_years as Year[]) ?? []); break;
        case "classes": setClasses((data.classes as SchoolClass[]) ?? []); break;
        case "sections": setSections((data.sections as Section[]) ?? []); break;
        case "subjects": setSubjects((data.subjects as Subject[]) ?? []); break;
        case "teachers": setTeachers((data.teachers as EligibleSchoolTeacher[]) ?? []); break;
      }
    });
    setLoadErrors(errors);
    setLoading(false);
    setSubjectRefreshKey(value => value + 1);
    setInchargeRefreshKey(value => value + 1);
  }, [canReadYears, canManageTeacherAssignments, canManageIncharges]);

  useEffect(() => {
    const closeOutsideMenus = (event: Event) => {
      const target = event.target;
      if (!(target instanceof Node)) return;
      document.querySelectorAll(".assignment-row-menu[open]").forEach(menu => {
        if (!menu.contains(target)) menu.removeAttribute("open");
      });
    };
    const repositionOpenMenus = () => {
      document.querySelectorAll<HTMLDetailsElement>(".assignment-row-menu[open]").forEach(positionAssignmentMenu);
    };
    document.addEventListener("pointerdown", closeOutsideMenus);
    document.addEventListener("scroll", repositionOpenMenus, true);
    window.addEventListener("resize", repositionOpenMenus);
    return () => {
      document.removeEventListener("pointerdown", closeOutsideMenus);
      document.removeEventListener("scroll", repositionOpenMenus, true);
      window.removeEventListener("resize", repositionOpenMenus);
    };
  }, []);

  useEffect(() => { void load(); }, [load]);

  useEffect(() => () => lifecyclePreviewControllerRef.current?.abort(), []);

  useEffect(() => {
    if (!endTarget || endTarget.kind !== "subject" || !endDate) {
      setEndPreviewLoading(false);
      return;
    }
    const item = endTarget.item;
    const controller = new AbortController();
    lifecyclePreviewControllerRef.current?.abort();
    lifecyclePreviewControllerRef.current = controller;
    setEndPreviewLoading(true);
    setEndPreview(null);
    setAssignmentCandidates([]);
    setEndResolutions({});
    previewTeacherSubjectAssignmentDependencies(item.id, endDate, controller.signal)
      .then(async result => {
        if (controller.signal.aborted) return;
        const actionable = result.preview.dependencies.filter(entry => entry.requires_resolution);
        const availableCandidates: TeacherSubjectAssignment[] = [];
        if (actionable.length > 0 && canManageTimetable) {
          const firstPage = await getTeacherSubjectAssignments({
            academicYearID: item.academic_year_id,
            sectionID: item.section_id,
            subjectID: item.subject_id,
            limit: 100,
            offset: 0,
          }, controller.signal);
          if (controller.signal.aborted) return;
          availableCandidates.push(...(firstPage.assignments ?? []));
          const total = firstPage.pagination?.total ?? availableCandidates.length;
          for (let offset = availableCandidates.length; offset < total; offset += 100) {
            const page = await getTeacherSubjectAssignments({
              academicYearID: item.academic_year_id,
              sectionID: item.section_id,
              subjectID: item.subject_id,
              limit: 100,
              offset,
            }, controller.signal);
            if (controller.signal.aborted) return;
            const nextPage = page.assignments ?? [];
            if (nextPage.length === 0) break;
            availableCandidates.push(...nextPage);
          }
        }
        if (controller.signal.aborted) return;
        setAssignmentCandidates(availableCandidates);
        const candidates = availableCandidates.filter(candidate =>
          candidate.id !== item.id &&
          candidate.teacher_principal_id !== item.teacher_principal_id &&
          candidate.academic_year_id === item.academic_year_id &&
          candidate.section_id === item.section_id &&
          candidate.subject_id === item.subject_id &&
          !candidate.revoked_at &&
          candidate.effective_from.slice(0, 10) <= today &&
          (!candidate.effective_to || candidate.effective_to.slice(0, 10) >= today) &&
          teachers.some(teacher => teacher.principal_id === candidate.teacher_principal_id)
        );
        const defaultChoice = candidates.length === 1 ? String(candidates[0].id) : "";
        setEndResolutions(Object.fromEntries(actionable.map(entry => [String(entry.id), defaultChoice])));
        setEndPreview(result.preview);
      })
      .catch(error => {
        if (controller.signal.aborted) return;
        notifyToast("error", error instanceof Error ? error.message : "Unable to check timetable dependencies.");
      })
      .finally(() => {
        if (!controller.signal.aborted) setEndPreviewLoading(false);
      });
    return () => controller.abort();
  }, [endTarget, endDate, canManageTimetable, today, teachers]);


  useEffect(() => {
    if (!subjectDialogOpen || !teacherID || !subjectID) {
      setQualificationReview(null);
      setQualificationReviewLoading(false);
      return;
    }
    const controller = new AbortController();
    setQualificationReview(null);
    setQualificationReviewLoading(true);
    getTeacherSubjectQualificationReview(Number(teacherID), Number(subjectID), controller.signal)
      .then(result => { if (!controller.signal.aborted) setQualificationReview(result.review); })
      .catch(() => { /* Advisory lookup failures never block assignment creation. */ })
      .finally(() => { if (!controller.signal.aborted) setQualificationReviewLoading(false); });
    return () => controller.abort();
  }, [subjectDialogOpen, teacherID, subjectID]);

  const activeYears = useMemo(() => years.filter(item => item.status !== "closed"), [years]);
  const subjectLoadError = ["years", "classes", "sections", "subjects", "teachers", "assignments"].some(key => Boolean(loadErrors[key]));
  const inchargeLoadError = ["years", "classes", "sections", "teachers", "incharges"].some(key => Boolean(loadErrors[key]));
  const subjectPrerequisitesMissing = !canReadYears || !canReadClasses || !canReadSubjects;
  const inchargePrerequisitesMissing = !canReadYears || !canReadClasses;
  const currentYearID = String(activeYears.find(item => item.is_current)?.id ?? "");
  const selectedSubjectYear = activeYears.find(item => String(item.id) === yearID);
  const subjectYearStart = selectedSubjectYear?.starts_on.slice(0, 10) ?? "";
  const subjectYearEnd = selectedSubjectYear?.ends_on.slice(0, 10) ?? "";
  const selectedInchargeYear = activeYears.find(item => String(item.id) === inchargeYearID);
  const inchargeYearStart = selectedInchargeYear?.starts_on.slice(0, 10) ?? "";
  const inchargeYearEnd = selectedInchargeYear?.ends_on.slice(0, 10) ?? "";
  const assignmentStatus = (item: TeacherSubjectAssignment) => !today ? "Unavailable" : item.revoked_at ? "Revoked" : item.effective_from.slice(0, 10) > today ? "Scheduled" : item.effective_to && item.effective_to.slice(0, 10) < today ? "Expired" : "Active";
  const inchargeStatus = (item: ClassInchargeAssignment) => !today ? "Unavailable" : item.revoked_at ? "Revoked" : item.effective_from.slice(0, 10) > today ? "Scheduled" : item.effective_to && item.effective_to.slice(0, 10) < today ? "Expired" : "Active";
  const listYearSelection = assignmentYearID === "current" && !currentYearID ? "all" : assignmentYearID;
  const selectedListYearID = listYearSelection === "current" ? currentYearID : listYearSelection === "all" ? "" : listYearSelection;
  const visibleAssignments = assignments;
  const visibleIncharges = incharges;
  const subjectEndDependencies = endPreview?.dependencies ?? [];
  const subjectEndLegacyDependencies = subjectEndDependencies.filter(entry => entry.requires_resolution);
  const subjectEndCannotConfirm = endTarget?.kind === "subject" && (
    endPreviewLoading ||
    !endPreview ||
    subjectEndDependencies.some(entry => entry.dependency_kind === "published_active") ||
    (subjectEndLegacyDependencies.length > 0 && (
      !canManageTimetable ||
      endDate !== today ||
      subjectEndLegacyDependencies.some(entry => entry.blocking_substitution_count > 0 || !endResolutions[String(entry.id)])
    ))
  );
  const subjectEndDependencies = endPreview?.dependencies ?? [];
  const subjectEndLegacyDependencies = subjectEndDependencies.filter(entry => entry.requires_resolution);
  const subjectEndCannotConfirm = endTarget?.kind === "subject" && (
    endPreviewLoading ||
    !endPreview ||
    subjectEndDependencies.some(entry => entry.dependency_kind === "published_active") ||
    (subjectEndLegacyDependencies.length > 0 && (
      !canManageTimetable ||
      endDate !== today ||
      subjectEndLegacyDependencies.some(entry => entry.blocking_substitution_count > 0 || !endResolutions[String(entry.id)])
    ))
  );

  useEffect(() => {
    if (loading || !canReadTeacherAssignments) return;
    const controller = new AbortController();
    setSubjectListLoading(true);
    getTeacherSubjectAssignments({
      academicYearID: selectedListYearID ? Number(selectedListYearID) : undefined,
      limit: 50,
      offset: subjectOffset,
    }, controller.signal).then(result => {
      if (controller.signal.aborted) return;
      setAssignments(result.assignments ?? []);
      setSubjectPagination(result.pagination ?? { limit: 50, offset: subjectOffset, total: result.assignments?.length ?? 0 });
      setLoadErrors(current => { const next = { ...current }; delete next.assignments; return next; });
    }).catch(error => {
      if (!controller.signal.aborted) {
        setAssignments([]);
        setSubjectPagination({ limit: 50, offset: subjectOffset, total: 0 });
        setLoadErrors(current => ({ ...current, assignments: error instanceof Error ? error.message : "Unable to load subject assignments." }));
      }
    }).finally(() => { if (!controller.signal.aborted) setSubjectListLoading(false); });
    return () => controller.abort();
  }, [loading, canReadTeacherAssignments, selectedListYearID, subjectOffset, subjectRefreshKey]);

  useEffect(() => {
    if (loading || !canReadIncharges) return;
    const controller = new AbortController();
    setInchargeListLoading(true);
    getClassInchargeAssignments(
      selectedListYearID ? Number(selectedListYearID) : undefined,
      controller.signal,
      undefined,
      { limit: 50, offset: inchargeOffset },
    ).then(result => {
      if (controller.signal.aborted) return;
      setIncharges(result.assignments ?? []);
      setInchargePagination(result.pagination ?? { limit: 50, offset: inchargeOffset, total: result.assignments?.length ?? 0 });
      setLoadErrors(current => { const next = { ...current }; delete next.incharges; return next; });
    }).catch(error => {
      if (!controller.signal.aborted) {
        setIncharges([]);
        setInchargePagination({ limit: 50, offset: inchargeOffset, total: 0 });
        setLoadErrors(current => ({ ...current, incharges: error instanceof Error ? error.message : "Unable to load class in-charge assignments." }));
      }
    }).finally(() => { if (!controller.signal.aborted) setInchargeListLoading(false); });
    return () => controller.abort();
  }, [loading, canReadIncharges, selectedListYearID, inchargeOffset, inchargeRefreshKey]);
  const activeSections = useMemo(() => sections.filter(item => item.is_active), [sections]);
  const subjectSections = activeSections.filter(item => !yearID || String(item.academic_year_id) === yearID);
  const inchargeSections = activeSections.filter(item => !inchargeYearID || String(item.academic_year_id) === inchargeYearID);

  async function submitSubject(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const errors:Record<string,string>={};
    if(!yearID)errors.yearID="Select an academic year.";
    if(!sectionID)errors.sectionID="Select a section.";
    if(!subjectID)errors.subjectID="Select a subject.";
    if(!teacherID)errors.teacherID="Select a teacher.";
    if(!effectiveFrom)errors.effectiveFrom="Select an effective start date.";
    if(effectiveFrom && subjectYearStart && effectiveFrom < subjectYearStart)errors.effectiveFrom="Start date must be within the selected academic year.";
    if(effectiveFrom && subjectYearEnd && effectiveFrom > subjectYearEnd)errors.effectiveFrom="Start date must be within the selected academic year.";
    if(effectiveTo && (effectiveTo < effectiveFrom || effectiveTo > subjectYearEnd))errors.effectiveTo="End date must be within the academic year and on or after the start date.";
    setFieldErrors(errors);
    if(Object.keys(errors).length)return;
    if (assignmentCreateInFlightRef.current) return;
    assignmentCreateInFlightRef.current = true;
    setSaving(true); setFeedback(null);
    try {
      await createTeacherSubjectAssignment({
        academic_year_id: Number(yearID), section_id: Number(sectionID),
        subject_id: Number(subjectID), teacher_principal_id: Number(teacherID),
        effective_from: effectiveFrom, effective_to: effectiveTo || null,
      });
      notifyToast("success", "Teacher assigned to the subject and section.");
      setFeedback(null);
      setSubjectDialogOpen(false);
      setSubjectID(""); setTeacherID(""); setFieldErrors({});
      setSubjectOffset(0);
      setSubjectRefreshKey(value => value + 1);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to create teacher assignment.";
      const serverErrors = error instanceof ApiError ? error.fieldErrors : {};
      const mapped: Record<string, string> = {};
      for (const [serverField, formField] of [
        ["academic_year_id", "yearID"], ["section_id", "sectionID"],
        ["subject_id", "subjectID"], ["teacher_principal_id", "teacherID"],
        ["effective_from", "effectiveFrom"], ["effective_to", "effectiveTo"],
      ]) {
        if (serverErrors[serverField]) mapped[formField] = serverErrors[serverField];
      }
      if (Object.keys(mapped).length) setFieldErrors(current => ({ ...current, ...mapped }));
      else setFeedback({ kind: "error", message });
      notifyToast("error", message);
    } finally { assignmentCreateInFlightRef.current = false; setSaving(false); }
  }

  async function submitIncharge(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const errors:Record<string,string>={};
    if(!inchargeYearID)errors.inchargeYearID="Select an academic year.";
    if(!inchargeSectionID)errors.inchargeSectionID="Select a section.";
    if(!inchargeTeacherID)errors.inchargeTeacherID="Select a teacher.";
    if(!inchargeEffectiveFrom)errors.inchargeEffectiveFrom="Select an effective start date.";
    if(inchargeEffectiveFrom && inchargeYearStart && inchargeEffectiveFrom < inchargeYearStart)errors.inchargeEffectiveFrom="Start date must be within the selected academic year.";
    if(inchargeEffectiveFrom && inchargeYearEnd && inchargeEffectiveFrom > inchargeYearEnd)errors.inchargeEffectiveFrom="Start date must be within the selected academic year.";
    if(inchargeEffectiveTo && (inchargeEffectiveTo < inchargeEffectiveFrom || inchargeEffectiveTo > inchargeYearEnd))errors.inchargeEffectiveTo="End date must be within the academic year and on or after the start date.";
    setFieldErrors(errors);
    if(Object.keys(errors).length)return;
    if (assignmentCreateInFlightRef.current) return;
    assignmentCreateInFlightRef.current = true;
    setSaving(true); setFeedback(null);
    try {
      await createClassInchargeAssignment({
        academic_year_id: Number(inchargeYearID), section_id: Number(inchargeSectionID),
        teacher_principal_id: Number(inchargeTeacherID),
        effective_from: inchargeEffectiveFrom, effective_to: inchargeEffectiveTo || null,
      });
      notifyToast("success", "Class in-charge assigned successfully.");
      setFeedback(null);
      setInchargeDialogOpen(false);
      setInchargeTeacherID(""); setFieldErrors({});
      setInchargeOffset(0);
      setInchargeRefreshKey(value => value + 1);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to assign class in-charge.";
      const serverErrors = error instanceof ApiError ? error.fieldErrors : {};
      const mapped: Record<string, string> = {};
      for (const [serverField, formField] of [
        ["academic_year_id", "inchargeYearID"], ["section_id", "inchargeSectionID"],
        ["teacher_principal_id", "inchargeTeacherID"],
        ["effective_from", "inchargeEffectiveFrom"], ["effective_to", "inchargeEffectiveTo"],
      ]) {
        if (serverErrors[serverField]) mapped[formField] = serverErrors[serverField];
      }
      if (Object.keys(mapped).length) setFieldErrors(current => ({ ...current, ...mapped }));
      else setFeedback({ kind: "error", message });
      notifyToast("error", message);
    } finally { assignmentCreateInFlightRef.current = false; setSaving(false); }
  }

  async function requestSubjectRevoke(item: TeacherSubjectAssignment) {
    lifecyclePreviewControllerRef.current?.abort();
    const controller = new AbortController();
    lifecyclePreviewControllerRef.current = controller;
    setSubjectRevokeError("");
    setSubjectDependencyPreview(null);
    try {
      const result = await previewTeacherSubjectAssignmentDependencies(item.id, defaultAssignmentEndDate(item), controller.signal);
      if (controller.signal.aborted) return;
      setSubjectDependencyPreview(result.preview);
      setSubjectToRevoke(item);
    } catch (error) {
      if (controller.signal.aborted) return;
      const message = error instanceof Error ? error.message : "Unable to check linked timetable entries.";
      notifyToast("error", message);
    }
  }

  async function confirmRevokeSubject() {
    if (!subjectToRevoke || lifecycleActionInFlightRef.current) return;
    const target = subjectToRevoke;
    if (subjectDependencyPreview?.dependencies.length) {
      setSubjectRevokeError("This assignment is linked to weekly timetable entries. Resolve those entries before ending the assignment. No changes were made.");
      return;
    }
    lifecycleActionInFlightRef.current = true;
    setSaving(true); setFeedback(null);
    try {
      await revokeTeacherSubjectAssignment(target.id);
      setSubjectToRevoke(null);
      setSubjectRevokeError("");
      notifyToast("success", "Subject assignment revoked. Its history has been retained.");
      setFeedback(null);
      setSubjectRefreshKey(value => value + 1);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to revoke assignment. Please try again.";
      notifyToast("error", message);
      setSubjectRevokeError(message);
    } finally { lifecycleActionInFlightRef.current = false; setSaving(false); }
  }

  function defaultAssignmentEndDate(item: TeacherSubjectAssignment | ClassInchargeAssignment) {
    const start=item.effective_from.slice(0,10);
    const yearEnd=years.find(year=>year.id===item.academic_year_id)?.ends_on.slice(0,10) ?? start;
    return !today ? "" : today < start ? start : today > yearEnd ? yearEnd : today;
  }

  function minimumReplacementStartDate(item: ClassInchargeAssignment) {
    const dayAfterCurrent = new Date(item.effective_from.slice(0,10) + "T00:00:00Z");
    dayAfterCurrent.setUTCDate(dayAfterCurrent.getUTCDate() + 1);
    const earliest = dayAfterCurrent.toISOString().slice(0,10);
    return !today ? "" : today > earliest ? today : earliest;
  }

  function requestEndSubject(item: TeacherSubjectAssignment) {
    lifecyclePreviewControllerRef.current?.abort();
    setEndError("");
    setEndPreview(null);
    setEndResolutions({});
    setAssignmentCandidates([]);
    setEndTarget({kind:"subject",item});
    setEndDate(item.effective_to?.slice(0,10) ?? defaultAssignmentEndDate(item));
  }

  function requestEndIncharge(item: ClassInchargeAssignment) {
    setEndError("");
    setEndTarget({kind:"incharge",item});
    setEndDate(item.effective_to?.slice(0,10) ?? defaultAssignmentEndDate(item));
  }

  async function confirmEndAssignment() {
    if (!endTarget || !endDate) { setEndError("Select an Effective To date."); return; }
    const item = endTarget.item;
    if (endDate < item.effective_from.slice(0,10)) { setEndError("End date cannot be before Effective From."); return; }
    const assignmentYearEnd = years.find(year=>year.id===item.academic_year_id)?.ends_on.slice(0,10);
    if (assignmentYearEnd && endDate > assignmentYearEnd) { setEndError("End date must be within the assignment's academic year."); return; }
    if (endTarget.kind === "subject") {
      if (endPreviewLoading || !endPreview) { setEndError("Timetable impact is still being checked. Please wait."); return; }
      if (endPreview.dependencies.some(entry=>entry.dependency_kind==="published_active")) {
        setEndError("This assignment is still selected by a published timetable. Publish a revised timetable before ending the assignment.");
        return;
      }
      const legacyDependencies=endPreview.dependencies.filter(entry=>entry.requires_resolution);
      if (legacyDependencies.length) {
        if (!canManageTimetable) { setEndError("You need timetable management permission to resolve legacy weekly entries."); return; }
        if (legacyDependencies.some(entry=>entry.blocking_substitution_count>0)) {
          setEndError("Cancel current or future dated substitutions for the legacy timetable entries before resolving them.");
          return;
        }
        if (endDate !== today) { setEndError("Legacy weekly entries have no calendar dates and can only be resolved when the assignment ends effective today."); return; }
        const unresolved=legacyDependencies.filter(entry=>!endResolutions[String(entry.id)]);
        if (unresolved.length) { setEndError("Choose a replacement teacher assignment or explicitly remove every legacy timetable entry."); return; }
      }
    }
    if (lifecycleActionInFlightRef.current) return;
    lifecycleActionInFlightRef.current = true;
    setSaving(true); setEndError("");
    try {
      if (endTarget.kind === "subject") {
        const resolutions:TeacherAssignmentTimetableResolution[]=(endPreview?.dependencies??[]).filter(entry=>entry.requires_resolution).map(entry=>{
          const choice=endResolutions[String(entry.id)];
          return choice==="remove"?{timetable_entry_id:entry.id,remove:true}:{timetable_entry_id:entry.id,replacement_assignment_id:Number(choice)};
        });
        await endTeacherSubjectAssignment(item.id,endDate,resolutions);
      }
      else await endClassInchargeAssignment(item.id,endDate);
      setEndTarget(null); setEndPreview(null); setEndPreviewLoading(false); setEndResolutions({});
      notifyToast("success","Assignment end date saved. Its history has been retained.");
      if (endTarget.kind === "subject") setSubjectRefreshKey(value => value + 1);
      else setInchargeRefreshKey(value => value + 1);
    } catch (error) {
      const message=error instanceof Error?error.message:"Unable to end assignment.";
      setEndError(message); notifyToast("error",message);
    } finally { lifecycleActionInFlightRef.current = false; setSaving(false); }
  }

  function requestReplaceIncharge(item: ClassInchargeAssignment) {
    const yearEnd = years.find(year=>year.id===item.academic_year_id)?.ends_on.slice(0,10) ?? "";
    const start = minimumReplacementStartDate(item);
    const eligibleSuccessors=teachers.filter(teacher=>teacher.principal_id!==item.teacher_principal_id);
    setReplacementTeacherID(eligibleSuccessors.length===1?String(eligibleSuccessors[0].principal_id):"");
    setReplacementEffectiveFrom(start <= yearEnd ? start : "");
    setReplacementError("");
    setReplaceInchargeTarget(item);
  }

  async function confirmReplaceIncharge() {
    if (!replaceInchargeTarget) return;
    if (!replacementTeacherID) { setReplacementError("Select the successor teacher."); return; }
    if (!replacementEffectiveFrom) { setReplacementError("Select the successor Effective From date."); return; }
    if (replacementEffectiveFrom < minimumReplacementStartDate(replaceInchargeTarget)) {
      setReplacementError("Successor must start today or later and after the current assignment begins."); return;
    }
    const assignmentYearEnd = years.find(year=>year.id===replaceInchargeTarget.academic_year_id)?.ends_on.slice(0,10);
    if (assignmentYearEnd && replacementEffectiveFrom > assignmentYearEnd) {
      setReplacementError("Successor start date must be within the assignment's academic year."); return;
    }
    if (lifecycleActionInFlightRef.current) return;
    lifecycleActionInFlightRef.current = true;
    setSaving(true); setReplacementError("");
    try {
      await replaceClassInchargeAssignment(replaceInchargeTarget.id,Number(replacementTeacherID),replacementEffectiveFrom);
      setReplaceInchargeTarget(null);
      notifyToast("success","Class in-charge replaced. Previous assignment history has been retained.");
      setInchargeRefreshKey(value => value + 1);
    } catch(error) {
      const message=error instanceof Error?error.message:"Unable to replace class in-charge.";
      setReplacementError(message); notifyToast("error",message);
    } finally { lifecycleActionInFlightRef.current = false; setSaving(false); }
  }

  async function confirmRevokeIncharge() {
    if (!inchargeToRevoke || lifecycleActionInFlightRef.current) return;
    lifecycleActionInFlightRef.current = true;
    const target = inchargeToRevoke;
    setSaving(true); setFeedback(null);
    try {
      await revokeClassInchargeAssignment(target.id);
      setInchargeToRevoke(null);
      setInchargeRevokeError("");
      notifyToast("success", "Class in-charge assignment revoked. Its history has been retained.");
      setFeedback(null);
      setInchargeRefreshKey(value => value + 1);
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to revoke assignment. Please try again.";
      notifyToast("error", message);
      setInchargeRevokeError(message);
    } finally { lifecycleActionInFlightRef.current = false; setSaving(false); }
  }

  const subjectRevokeIsScheduled = Boolean(subjectToRevoke && assignmentStatus(subjectToRevoke) === "Scheduled");
  const subjectRevokeDescription = subjectToRevoke ? <span className="assignment-confirm-detail">
    {subjectRevokeIsScheduled ? "Cancel" : "Revoke"} <strong>{subjectToRevoke.teacher_username}</strong>’s subject assignment for <strong>{subjectToRevoke.class_name} · {subjectToRevoke.section_name} · {subjectToRevoke.subject_name}</strong> in Academic Year <strong>{years.find(year=>year.id===subjectToRevoke.academic_year_id)?.name ?? "—"}</strong>. {subjectDependencyPreview?.dependencies.length ? <><span className="assignment-confirm-warning">{subjectDependencyPreview.dependencies.length} linked weekly timetable {subjectDependencyPreview.dependencies.length===1?"entry":"entries"} must be resolved first. {subjectRevokeIsScheduled ? "Cancellation" : "Revoke"} is blocked.</span> {subjectDependencyPreview.dependencies.slice(0,5).map(entry=><span className="assignment-confirm-entry" key={entry.id}>Day {entry.day_of_week} · {entry.period_name} · {entry.section_name} · {entry.subject_name}</span>)} {subjectDependencyPreview.dependencies.length>5&&<span>And {subjectDependencyPreview.dependencies.length-5} more entries.</span>}</> : subjectRevokeIsScheduled ? <span className="assignment-confirm-warning">This future assignment will be cancelled, retained in history and will never become effective.</span> : <span className="assignment-confirm-info">No linked weekly timetable entries. Assignment history will be retained.</span>}
  </span> : "";

  const scrollToClassIncharge = () => inchargeSectionRef.current?.scrollIntoView({ behavior: "smooth", block: "start" });

  return <div className="teacher-assignments">
    <div className="assignment-heading"><div><h2>Teacher assignments</h2><p>Assign active Teachers to subjects, sections and class in-charge responsibilities.</p></div><div className="assignment-heading-actions">{canReadIncharges && canReadTeacherAssignments && <button type="button" className="assignment-jump-button" onClick={scrollToClassIncharge}><ArrowDown size={14}/> Class in-charge</button>}<button type="button" onClick={() => void load()} disabled={loading}><RefreshCw size={15}/> Refresh</button></div></div>
    {(canReadTeacherAssignments || canReadIncharges) && <div className="toolbar assignment-year-filter"><label><FieldLabel label="Academic year" status="none"/><Select ariaLabel="Filter assignments by academic year" value={listYearSelection} onChange={value=>{setAssignmentYearID(value);setSubjectOffset(0);setInchargeOffset(0);}} options={[{value:"current",label:currentYearID ? "Current academic year" : "Current year (not set)"},{value:"all",label:"All academic years"},...years.map(item=>({value:String(item.id),label:item.name}))]} /></label></div>}
    {feedback && !((subjectDialogOpen||inchargeDialogOpen)&&feedback.kind==="error") && <div className={"academic-feedback " + feedback.kind} role="status">{feedback.message}</div>}
    {Object.keys(loadErrors).length > 0 && <div className="academic-feedback error" role="alert">{Object.values(loadErrors).join(" · ")} <button type="button" onClick={() => void load()} disabled={loading}>Try again</button></div>}
    {loading ? <div className="table-message">Loading teacher assignments…</div> : <>
      {canReadTeacherAssignments && <section className="table-panel assignment-panel">
        {!configured && <p className="app-inline-warning" role="alert">Configure the school timezone before viewing date-sensitive assignment status or making assignment changes.</p>}
    <div className="toolbar"><div><h3>Subject teachers</h3><small>{visibleAssignments.filter(item => assignmentStatus(item) === "Active").length} active on this page</small></div>{canManageTeacherAssignments && <button type="button" className="primary assignment-open-dialog" disabled={loading||!configured||subjectLoadError||subjectPrerequisitesMissing} onClick={()=>{const year=activeYears.find(item=>String(item.id)===currentYearID);const start=year?.starts_on.slice(0,10)??"";const end=year?.ends_on.slice(0,10)??"";setYearID(currentYearID);setSectionID("");setSubjectID("");setTeacherID("");setQualificationReview(null);setEffectiveFrom(year?today<start?start:today>end?end:today:"");setEffectiveTo("");setFieldErrors({});setFeedback(null);setSubjectDialogOpen(true);}}><Plus size={15}/> Assign subject teacher</button>}</div>
        {visibleAssignments.length === 0 ? <div className="table-message">No subject teacher assignments for this academic year.</div> : <div className="table-scroll"><table><thead><tr><th>Class / section</th><th>Subject</th><th>Teacher</th><th>Effective period</th><th>Status</th>{canManageTeacherAssignments && <th>Action</th>}</tr></thead><tbody>{visibleAssignments.map(item => <tr key={item.id}><td>{item.class_name} · {item.section_name}</td><td>{item.subject_name}</td><td>{item.teacher_username}</td><td>{assignmentPeriod(item, timeZone)}</td><td><span className={`assignment-status is-${assignmentStatus(item).toLowerCase()}`}>{assignmentStatus(item)}</span></td>{canManageTeacherAssignments && <td>{(() => {
          const status = assignmentStatus(item);
          const canChange = status === "Active" || status === "Scheduled";
          const actions = [
            ...(canChange && !item.effective_to ? [{ label: "End assignment", className: "assignment-action is-end", onClick: () => void requestEndSubject(item) }] : []),
            ...(canChange && !item.revoked_at ? [{ label: status === "Scheduled" ? "Cancel scheduled assignment" : "Revoke", className: "assignment-revoke", icon: UserRoundX, onClick: () => void requestSubjectRevoke(item) }] : []),
          ];
          if (actions.length === 1) {
            const action = actions[0];
            const ActionIcon = "icon" in action ? action.icon : null;
            return <button className={action.className} type="button" onClick={action.onClick} disabled={saving}>{ActionIcon && <ActionIcon size={14}/>} {action.label}</button>;
          }
          if (actions.length > 1) return <details className="assignment-row-menu" onToggle={event => { if (event.currentTarget.open) positionAssignmentMenu(event.currentTarget); }}>
            <summary aria-label={"Actions for " + item.teacher_username + " subject assignment"} title="Actions"><MoreVertical size={19}/></summary>
            <div className="assignment-row-menu-popover" role="group" aria-label="Subject assignment actions">
              {actions.map(action => { const ActionIcon = "icon" in action ? action.icon : null; return <button key={action.label} className={action.className} type="button" onClick={event => { event.currentTarget.closest("details")?.removeAttribute("open"); action.onClick(); }} disabled={saving}>{ActionIcon && <ActionIcon size={14}/>} {action.label}</button>; })}
            </div>
          </details>;
          return null;
        })()}</td>}</tr>)}</tbody></table></div>}
        {(subjectPagination.offset > 0 || subjectPagination.offset + subjectPagination.limit < subjectPagination.total) && <div className="assignment-pagination"><span>Showing {subjectPagination.total === 0 ? 0 : subjectPagination.offset + 1}–{Math.min(subjectPagination.offset + subjectPagination.limit, subjectPagination.total)} of {subjectPagination.total} records</span><div><button type="button" onClick={() => setSubjectOffset(Math.max(0, subjectOffset - 50))} disabled={subjectListLoading || subjectOffset === 0}>Previous</button><button type="button" onClick={() => setSubjectOffset(subjectOffset + 50)} disabled={subjectListLoading || subjectOffset + 50 >= subjectPagination.total}>Next</button></div></div>}
      </section>}
      {canReadIncharges && <section ref={inchargeSectionRef} id="class-incharge-assignments" className="table-panel assignment-panel">
        <div className="toolbar"><div><h3>Class in-charge</h3><small>{visibleIncharges.filter(item => inchargeStatus(item) === "Active").length} active on this page</small></div>{canManageIncharges && <button type="button" className="primary assignment-open-dialog" disabled={loading||!configured||inchargeLoadError||inchargePrerequisitesMissing} onClick={()=>{const year=activeYears.find(item=>String(item.id)===currentYearID);const start=year?.starts_on.slice(0,10)??"";const end=year?.ends_on.slice(0,10)??"";setInchargeYearID(currentYearID);setInchargeSectionID("");setInchargeEffectiveFrom(year?today<start?start:today>end?end:today:"");setInchargeEffectiveTo("");setFieldErrors({});setFeedback(null);setInchargeDialogOpen(true);}}><Plus size={15}/> Assign class in-charge</button>}</div>
        {visibleIncharges.length === 0 ? <div className="table-message">No class in-charge assignments for this academic year.</div> : <div className="table-scroll"><table><thead><tr><th>Class / section</th><th>Teacher</th><th>Effective period</th><th>Status</th>{canManageIncharges && <th>Action</th>}</tr></thead><tbody>{visibleIncharges.map(item => { const status=inchargeStatus(item); const canChange=status==="Active"||status==="Scheduled"; return <tr key={item.id}><td>{item.class_name} · {item.section_name}</td><td>{item.teacher_username}</td><td>{assignmentPeriod(item, timeZone)}</td><td><span className={`assignment-status is-${status.toLowerCase()}`}>{status}</span></td>{canManageIncharges && <td>{(() => {
          const actions = [
            ...(canChange && !item.effective_to ? [
              { label: "Replace", className: "assignment-action is-replace", onClick: () => requestReplaceIncharge(item) },
              { label: "End assignment", className: "assignment-action is-end", onClick: () => requestEndIncharge(item) },
            ] : []),
            ...(canChange && !item.revoked_at ? [{ label: status === "Scheduled" ? "Cancel scheduled assignment" : "Revoke", className: "assignment-revoke", icon: UserRoundX, onClick: () => setInchargeToRevoke(item) }] : []),
          ];
          if (actions.length === 1) {
            const action = actions[0];
            const ActionIcon = "icon" in action ? action.icon : null;
            return <button className={action.className} type="button" onClick={action.onClick} disabled={saving}>{ActionIcon && <ActionIcon size={14}/>} {action.label}</button>;
          }
          if (actions.length > 1) return <details className="assignment-row-menu" onToggle={event => { if (event.currentTarget.open) positionAssignmentMenu(event.currentTarget); }}>
            <summary aria-label={"Actions for " + item.teacher_username + " class in-charge assignment"} title="Actions"><MoreVertical size={19}/></summary>
            <div className="assignment-row-menu-popover" role="group" aria-label="Class in-charge actions">
              {actions.map(action => { const ActionIcon = "icon" in action ? action.icon : null; return <button key={action.label} className={action.className} type="button" onClick={event => { event.currentTarget.closest("details")?.removeAttribute("open"); action.onClick(); }} disabled={saving}>{ActionIcon && <ActionIcon size={14}/>} {action.label}</button>; })}
            </div>
          </details>;
          return null;
        })()}</td>}</tr>; })}</tbody></table></div>}
        {(inchargePagination.offset > 0 || inchargePagination.offset + inchargePagination.limit < inchargePagination.total) && <div className="assignment-pagination"><span>Showing {inchargePagination.total === 0 ? 0 : inchargePagination.offset + 1}–{Math.min(inchargePagination.offset + inchargePagination.limit, inchargePagination.total)} of {inchargePagination.total} records</span><div><button type="button" onClick={() => setInchargeOffset(Math.max(0, inchargeOffset - 50))} disabled={inchargeListLoading || inchargeOffset === 0}>Previous</button><button type="button" onClick={() => setInchargeOffset(inchargeOffset + 50)} disabled={inchargeListLoading || inchargeOffset + 50 >= inchargePagination.total}>Next</button></div></div>}
      </section>}
    </>}
      <Modal open={subjectDialogOpen} title="Assign a subject teacher" description="Choose the academic year, section, subject and active teacher for this assignment." onClose={()=>setSubjectDialogOpen(false)} closeDisabled={saving}>
        {feedback?.kind==="error"&&<p className="academic-feedback error" role="alert">{feedback.message}</p>}
        <form className="assignment-form" onSubmit={submitSubject} noValidate>
          <label><FieldLabel label="Academic year" required/><Select ariaLabel="Subject assignment academic year" invalid={Boolean(fieldErrors.yearID)} describedBy={fieldErrors.yearID?"year-error":undefined} value={yearID} onChange={value=>{const year=activeYears.find(item=>String(item.id)===value);const start=year?.starts_on.slice(0,10)??"";const end=year?.ends_on.slice(0,10)??"";setYearID(value);setSectionID("");setEffectiveFrom(year?today<start?start:today>end?end:today:"");setEffectiveTo("");setFieldErrors(current=>({...current,yearID:"",sectionID:"",effectiveFrom:"",effectiveTo:""}));}} placeholder="Select year" options={activeYears.map(item=>({value:String(item.id),label:item.name}))}/>{activeYears.length===0&&<small>No active academic year is available. Create or activate an academic year first.</small>}{fieldErrors.yearID&&<small className="app-field-error" id="year-error" role="alert">{fieldErrors.yearID}</small>}</label>
          <label><FieldLabel label="Section" required/><Select ariaLabel="Subject assignment section" invalid={Boolean(fieldErrors.sectionID)} describedBy={fieldErrors.sectionID?"section-error":undefined} value={sectionID} onChange={value=>{setSectionID(value);setFieldErrors(current=>({...current,sectionID:""}));}} placeholder="Select section" disabled={!yearID} options={subjectSections.filter(item=>String(item.academic_year_id)===yearID).map(item=>({value:String(item.id),label:`${classes.find(c=>c.id===item.class_id)?.name??"Class"} · ${item.name}`}))}/>{yearID&&subjectSections.filter(item=>String(item.academic_year_id)===yearID).length===0&&<small>No active sections exist for this academic year. Create or activate a section first.</small>}{fieldErrors.sectionID&&<small className="app-field-error" id="section-error" role="alert">{fieldErrors.sectionID}</small>}</label>
          <label><FieldLabel label="Subject" required/><Select ariaLabel="Subject" invalid={Boolean(fieldErrors.subjectID)} describedBy={fieldErrors.subjectID?"subject-error":undefined} value={subjectID} onChange={value=>{setSubjectID(value);setFieldErrors(current=>({...current,subjectID:""}));}} placeholder="Select subject" disabled={subjects.filter(item=>item.is_active).length===0} options={subjects.filter(item=>item.is_active).map(item=>({value:String(item.id),label:item.name}))}/>{subjects.filter(item=>item.is_active).length===0&&<small>No active subjects are available. Add or activate a subject first.</small>}{fieldErrors.subjectID&&<small className="app-field-error" id="subject-error" role="alert">{fieldErrors.subjectID}</small>}</label>
          <label><FieldLabel label="Teacher" required/><TeacherAutocomplete ariaLabel="Subject assignment teacher" teachers={teachers} value={teacherID} onChange={value=>{setTeacherID(value);setFieldErrors(current=>({...current,teacherID:""}));}} invalid={Boolean(fieldErrors.teacherID)} describedBy={fieldErrors.teacherID?"teacher-error":undefined} disabled={teachers.length===0}/>{teachers.length===0&&<small>No eligible active Teachers are available. Create or enable a Teacher account first.</small>}{fieldErrors.teacherID&&<small className="app-field-error" id="teacher-error" role="alert">{fieldErrors.teacherID}</small>}</label>
          {qualificationReviewLoading && <small className="assignment-qualification-review" role="status">Checking recorded specialization…</small>}
          {qualificationReview?.has_specialization_data && !qualificationReview.has_exact_subject_match && <p className="academic-feedback warning assignment-qualification-review" role="status">No exact specialization match was found for this subject in the teacher's recorded qualifications. Please review the qualification records. This is advisory only; assignment is still allowed.</p>}
          <div className="assignment-date-fields">
            <label><FieldLabel label="Effective From" required/><DatePicker ariaLabel="Effective From" value={effectiveFrom} onChange={value=>{setEffectiveFrom(value);setFieldErrors(current=>({...current,effectiveFrom:""}));}} min={subjectYearStart} max={subjectYearEnd} withinModal invalid={Boolean(fieldErrors.effectiveFrom)} />{fieldErrors.effectiveFrom&&<small className="app-field-error" role="alert">{fieldErrors.effectiveFrom}</small>}</label>
            <label><FieldLabel label="Effective To" status="optional"/><DatePicker ariaLabel="Effective To" value={effectiveTo} onChange={value=>{setEffectiveTo(value);setFieldErrors(current=>({...current,effectiveTo:""}));}} min={effectiveFrom || subjectYearStart} max={subjectYearEnd} withinModal invalid={Boolean(fieldErrors.effectiveTo)} />{fieldErrors.effectiveTo&&<small className="app-field-error" role="alert">{fieldErrors.effectiveTo}</small>}</label>
          </div>
          <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={()=>setSubjectDialogOpen(false)} disabled={saving}>Cancel</button><button className="primary" type="submit" disabled={saving||loading||subjectLoadError||subjectPrerequisitesMissing||!teachers.length||!activeYears.length}>{saving?"Assigning…":"Assign subject"}</button></div>
        </form>
      </Modal>
      <Modal open={inchargeDialogOpen} title="Assign class in-charge" description="Choose an academic year, section and active teacher responsible for the class." onClose={()=>setInchargeDialogOpen(false)} closeDisabled={saving}>
        {feedback?.kind==="error"&&<p className="academic-feedback error" role="alert">{feedback.message}</p>}
        <form className="assignment-form" onSubmit={submitIncharge} noValidate>
          <label><FieldLabel label="Academic year" required/><Select ariaLabel="Class in-charge academic year" invalid={Boolean(fieldErrors.inchargeYearID)} describedBy={fieldErrors.inchargeYearID?"incharge-year-error":undefined} value={inchargeYearID} onChange={value=>{const year=activeYears.find(item=>String(item.id)===value);const start=year?.starts_on.slice(0,10)??"";const end=year?.ends_on.slice(0,10)??"";setInchargeYearID(value);setInchargeSectionID("");setInchargeEffectiveFrom(year?today<start?start:today>end?end:today:"");setInchargeEffectiveTo("");setFieldErrors(current=>({...current,inchargeYearID:"",inchargeSectionID:"",inchargeEffectiveFrom:"",inchargeEffectiveTo:""}));}} placeholder="Select year" options={activeYears.map(item=>({value:String(item.id),label:item.name}))}/>{activeYears.length===0&&<small>No active academic year is available. Create or activate an academic year first.</small>}{fieldErrors.inchargeYearID&&<small className="app-field-error" id="incharge-year-error" role="alert">{fieldErrors.inchargeYearID}</small>}</label>
          <label><FieldLabel label="Section" required/><Select ariaLabel="Class in-charge section" invalid={Boolean(fieldErrors.inchargeSectionID)} describedBy={fieldErrors.inchargeSectionID?"incharge-section-error":undefined} value={inchargeSectionID} onChange={value=>{setInchargeSectionID(value);setFieldErrors(current=>({...current,inchargeSectionID:""}));}} placeholder="Select section" disabled={!inchargeYearID} options={inchargeSections.filter(item=>String(item.academic_year_id)===inchargeYearID).map(item=>({value:String(item.id),label:`${classes.find(c=>c.id===item.class_id)?.name??"Class"} · ${item.name}`}))}/>{inchargeYearID&&inchargeSections.filter(item=>String(item.academic_year_id)===inchargeYearID).length===0&&<small>No active sections exist for this academic year. Create or activate a section first.</small>}{fieldErrors.inchargeSectionID&&<small className="app-field-error" id="incharge-section-error" role="alert">{fieldErrors.inchargeSectionID}</small>}</label>
          <label><FieldLabel label="Teacher" required/><TeacherAutocomplete ariaLabel="Class in-charge teacher" teachers={teachers} value={inchargeTeacherID} onChange={value=>{setInchargeTeacherID(value);setFieldErrors(current=>({...current,inchargeTeacherID:""}));}} invalid={Boolean(fieldErrors.inchargeTeacherID)} describedBy={fieldErrors.inchargeTeacherID?"incharge-teacher-error":undefined} disabled={teachers.length===0}/>{teachers.length===0&&<small>No eligible active Teachers are available. Create or enable a Teacher account first.</small>}{fieldErrors.inchargeTeacherID&&<small className="app-field-error" id="incharge-teacher-error" role="alert">{fieldErrors.inchargeTeacherID}</small>}</label>
          <div className="assignment-date-fields">
            <label><FieldLabel label="Effective From" required/><DatePicker ariaLabel="Class in-charge Effective From" value={inchargeEffectiveFrom} onChange={value=>{setInchargeEffectiveFrom(value);setFieldErrors(current=>({...current,inchargeEffectiveFrom:""}));}} min={inchargeYearStart} max={inchargeYearEnd} withinModal invalid={Boolean(fieldErrors.inchargeEffectiveFrom)} />{fieldErrors.inchargeEffectiveFrom&&<small className="app-field-error" role="alert">{fieldErrors.inchargeEffectiveFrom}</small>}</label>
            <label><FieldLabel label="Effective To" status="optional"/><DatePicker ariaLabel="Class in-charge Effective To" value={inchargeEffectiveTo} onChange={value=>{setInchargeEffectiveTo(value);setFieldErrors(current=>({...current,inchargeEffectiveTo:""}));}} min={inchargeEffectiveFrom || inchargeYearStart} max={inchargeYearEnd} withinModal invalid={Boolean(fieldErrors.inchargeEffectiveTo)} />{fieldErrors.inchargeEffectiveTo&&<small className="app-field-error" role="alert">{fieldErrors.inchargeEffectiveTo}</small>}</label>
          </div>
          <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={()=>setInchargeDialogOpen(false)} disabled={saving}>Cancel</button><button className="primary" type="submit" disabled={saving||loading||inchargeLoadError||inchargePrerequisitesMissing||!teachers.length||!activeYears.length}>{saving?"Assigning…":"Assign in-charge"}</button></div>
        </form>
      </Modal>
      <Modal open={endTarget !== null} title="End assignment" description="Set the last date this responsibility remains effective. Assignment history will be retained." onClose={()=>{if(!saving){setEndTarget(null);setEndPreview(null);setEndPreviewLoading(false);setEndResolutions({});setAssignmentCandidates([]);setEndError("");}}} closeDisabled={saving}>
        {endTarget && <>
          <div className="assignment-form">
            <p className="assignment-record-context">This will end <strong>{endTarget.item.teacher_username}</strong>’s {endTarget.kind === "subject" ? <>subject assignment for <strong>{endTarget.item.class_name} · {endTarget.item.section_name} · {endTarget.item.subject_name}</strong></> : <>class in-charge responsibility for <strong>{endTarget.item.class_name} · {endTarget.item.section_name}</strong></>} in Academic Year <strong>{years.find(year=>year.id===endTarget.item.academic_year_id)?.name ?? "—"}</strong>, currently effective from <strong>{formatAssignmentDate(endTarget.item.effective_from)}</strong>. Assignment history will be retained.</p>
            <label><FieldLabel label="Effective To" required/><DatePicker ariaLabel="Assignment Effective To" value={endDate} onChange={value=>{setEndDate(value);setEndError("");}} min={endTarget.item.effective_from.slice(0,10)} max={years.find(year=>year.id===endTarget.item.academic_year_id)?.ends_on.slice(0,10)} withinModal /></label>
            {endTarget.kind === "subject" && endPreviewLoading && <p className="assignment-dependency-empty" role="status">Checking timetable impact for {formatAssignmentDate(endDate)}…</p>}
            {endTarget.kind === "subject" && endPreview && endPreview.dependencies.length > 0 && <div className="assignment-dependency-resolution">
              {endPreview.dependencies.some(entry=>entry.requires_resolution) && <p>This assignment has {endPreview.dependencies.filter(entry=>entry.requires_resolution).length} legacy weekly timetable {endPreview.dependencies.filter(entry=>entry.requires_resolution).length===1?"entry":"entries"} that need an explicit resolution.</p>}
              {endPreview.dependencies.some(entry=>entry.dependency_kind==="published_active") && <p className="academic-feedback error" role="alert">A published timetable version is still selected after this end date. Publish a revised timetable before ending this assignment. Published timetable entries cannot be edited here.</p>}
              {endPreview.dependencies.some(entry=>entry.dependency_kind==="published_superseded") && <p className="assignment-record-context">{endPreview.dependencies.filter(entry=>entry.dependency_kind==="published_superseded").length} superseded published timetable {endPreview.dependencies.filter(entry=>entry.dependency_kind==="published_superseded").length===1?"entry will":"entries will"} be retained unchanged.</p>}
              {endPreview.dependencies.some(entry=>entry.dependency_kind==="draft") && <p className="assignment-record-context">{endPreview.dependencies.filter(entry=>entry.dependency_kind==="draft").length} draft-version {endPreview.dependencies.filter(entry=>entry.dependency_kind==="draft").length===1?"entry is":"entries are"} not operational publications and will be retained.</p>}
              {endPreview.dependencies.some(entry=>entry.requires_resolution) && <>
                <p>Legacy weekly entries have no calendar dates, so their assignment end date must be today ({today}). Current or future dated substitutions must be cancelled before a legacy entry can be replaced or removed.</p>
                {!canManageTimetable && <p className="academic-feedback error" role="alert">Timetable management permission is required to resolve legacy entries.</p>}
                {endPreview.dependencies.filter(entry=>entry.requires_resolution).map(entry=>{
                  const candidates=assignmentCandidates.filter(candidate=>candidate.id!==endTarget.item.id && candidate.teacher_principal_id!==endTarget.item.teacher_principal_id && candidate.academic_year_id===endTarget.item.academic_year_id && candidate.section_id===entry.section_id && candidate.subject_id===entry.subject_id && !candidate.revoked_at && candidate.effective_from.slice(0,10)<=today && (!candidate.effective_to || candidate.effective_to.slice(0,10)>=today) && teachers.some(teacher=>teacher.principal_id===candidate.teacher_principal_id));
                  return <label key={entry.id}>
                    <FieldLabel label={"Day "+entry.day_of_week+" · "+entry.period_name+" · "+entry.section_name} status="none"/>
                    {entry.blocking_substitution_count>0 && <p className="academic-feedback error" role="alert">This entry has {entry.blocking_substitution_count} current or future dated {entry.blocking_substitution_count===1?"substitution":"substitutions"}. Cancel them before resolving this entry.</p>}
                    {entry.has_substitution_history && entry.blocking_substitution_count===0 && <p className="assignment-record-context">Substitution history is retained, so this timetable entry cannot be removed. Choose a replacement teacher assignment.</p>}
                    <Select ariaLabel={"Resolve timetable entry "+entry.id} value={endResolutions[String(entry.id)]??""} disabled={entry.blocking_substitution_count>0} onChange={value=>{setEndResolutions(current=>({...current,[String(entry.id)]:value}));setEndError("");}} options={[{value:"",label:entry.blocking_substitution_count>0?"Cancel active substitutions first":"Choose resolution"},...candidates.map(candidate=>({value:String(candidate.id),label:"Replace with "+candidate.teacher_username})),...(!entry.has_substitution_history?[{value:"remove",label:"Remove this weekly timetable entry"}]:[])]} />
                  </label>;
                })}
              </>}
            </div>}
            {endTarget.kind === "subject" && endPreview && endPreview.dependencies.length === 0 && <p className="assignment-dependency-empty">No linked weekly timetable entries. Assignment history will be retained.</p>}
            {endError && <p className="academic-feedback error" role="alert">{endError}</p>}
            <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={()=>{setEndTarget(null);setEndPreview(null);setEndPreviewLoading(false);setEndError("");setEndResolutions({});setAssignmentCandidates([]);}} disabled={saving}>Cancel</button><button className="primary assignment-end-confirm" type="button" onClick={()=>void confirmEndAssignment()} disabled={!configured || saving || subjectEndCannotConfirm}>{saving?"Saving…":"End assignment"}</button></div>
          </div>
        </>}
      </Modal>
      <Modal open={replaceInchargeTarget!==null} title="Replace class in-charge" description="The current assignment ends the day before the successor starts. Both changes are saved together." onClose={()=>setReplaceInchargeTarget(null)} closeDisabled={saving}>
        {replaceInchargeTarget && <div className="assignment-form">
          <p className="assignment-record-context">Replace <strong>{replaceInchargeTarget.teacher_username}</strong> as class in-charge for <strong>{replaceInchargeTarget.class_name} · {replaceInchargeTarget.section_name}</strong> in Academic Year <strong>{years.find(year=>year.id===replaceInchargeTarget.academic_year_id)?.name ?? "—"}</strong>. The current assignment has been effective since <strong>{formatAssignmentDate(replaceInchargeTarget.effective_from)}</strong>. The previous in-charge will end on the day before the successor starts.</p>
          <label><FieldLabel label="Successor teacher" required/>
            <Select ariaLabel="Successor class in-charge teacher" value={replacementTeacherID} onChange={setReplacementTeacherID} options={[{value:"",label:"Select teacher"},...teachers.filter(teacher=>teacher.principal_id!==replaceInchargeTarget.teacher_principal_id).map(teacher=>({value:String(teacher.principal_id),label:teacher.username}))]}/>
          </label>
          <label><FieldLabel label="Successor Effective From" required/>
            <DatePicker ariaLabel="Successor Effective From" value={replacementEffectiveFrom} onChange={value=>{setReplacementEffectiveFrom(value);setReplacementError("");}} min={minimumReplacementStartDate(replaceInchargeTarget)} max={years.find(year=>year.id===replaceInchargeTarget.academic_year_id)?.ends_on.slice(0,10)} withinModal />
          </label>
          <p className="assignment-record-context">The previous in-charge will end on the day before the selected start date.</p>
          {replacementError && <p className="academic-feedback error" role="alert">{replacementError}</p>}
          <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={()=>setReplaceInchargeTarget(null)} disabled={saving}>Cancel</button><button type="button" className="primary" onClick={()=>void confirmReplaceIncharge()} disabled={saving||!replacementTeacherID||!replacementEffectiveFrom}>{saving?"Saving…":"Confirm replacement"}</button></div>
        </div>}
      </Modal>
      <ConfirmDialog open={subjectToRevoke !== null} title={subjectRevokeIsScheduled ? "Cancel scheduled subject assignment?" : "Revoke subject assignment?"} description={subjectRevokeDescription} confirmLabel={subjectRevokeIsScheduled ? "Cancel scheduled assignment" : "Revoke assignment"} pending={saving} error={subjectRevokeError || undefined} onCancel={() => {setSubjectToRevoke(null);setSubjectRevokeError("");setSubjectDependencyPreview(null);}} onConfirm={() => void confirmRevokeSubject()}/>
      <ConfirmDialog open={inchargeToRevoke !== null} title={inchargeToRevoke && inchargeStatus(inchargeToRevoke)==="Scheduled" ? "Cancel scheduled class in-charge?" : "Revoke class in-charge?"} description={inchargeToRevoke ? <span className="assignment-confirm-detail">
        {inchargeStatus(inchargeToRevoke)==="Scheduled" ? "Cancel" : "Revoke"} <strong>{inchargeToRevoke.teacher_username}</strong>’s class in-charge assignment for <strong>{inchargeToRevoke.class_name} · Section {inchargeToRevoke.section_name}</strong> in Academic Year <strong>{years.find(year=>year.id===inchargeToRevoke.academic_year_id)?.name ?? "—"}</strong>, effective from <strong>{formatAssignmentDate(inchargeToRevoke.effective_from)}</strong>. {inchargeStatus(inchargeToRevoke)==="Scheduled"
          ? <span className="assignment-confirm-warning">This future assignment will be cancelled, retained in history and will never become effective.</span>
          : <span className="assignment-confirm-info">Assignment history will be retained.</span>}
      </span> : ""} confirmLabel={inchargeToRevoke && inchargeStatus(inchargeToRevoke)==="Scheduled" ? "Cancel scheduled assignment" : "Revoke assignment"} pending={saving} error={inchargeRevokeError || undefined} onCancel={() => {setInchargeToRevoke(null);setInchargeRevokeError("");}} onConfirm={() => void confirmRevokeIncharge()}/>
  </div>;
}
