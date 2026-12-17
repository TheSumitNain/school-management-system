import { useEffect, useMemo, useRef, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useDebouncedValue } from "../../../shared/hooks/useDebouncedValue";
import { StaffRefreshButton } from "./StaffRefreshButton";
import { Check, Download, RefreshCw, MessageSquareText, Info } from "lucide-react";
import { notifyToast } from "../../../shared/notifications";
import { DatePicker } from "../../../shared/components/DatePicker";
import { Select } from "../../../shared/components/Select";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { Modal } from "../../../shared/components/Modal";
import { schoolDateValueForTimezone } from "../../../shared/date/schoolDate";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import {
  getDailyStaffAttendance, getMonthlyStaffAttendance, getAllMonthlyStaffAttendance, markStaffAttendance, updateStaffAttendance,
  getAllStaffLeaveRequests, getHolidayAcademicYears, getSchoolHolidays, getStaffLeaveTypes, markStaffAttendanceBulkMixed,
  type StaffAttendanceRecord, type StaffLeaveRequest,
} from "../api";

const formatCalendarDate = (value: string) => {
  const [year, month, day] = value.slice(0, 10).split("-");
  return year && month && day ? `${day}-${month}-${year}` : value;
};

const formatHolidayDate = (value: string) => formatCalendarDate(value);

const holidayCategoryLabels: Record<string, string> = {
  national_public: "National / Public holiday",
  state_regional: "State / Regional holiday",
  religious_festival: "Religious / Festival holiday",
  vacation_break: "Vacation / Seasonal break",
  school_closure_special: "School closure / Special holiday",
  other: "Other holiday",
};

function holidayCalendarDetails(start: string, end: string) {
  const startDate = new Date(`${start.slice(0, 10)}T00:00:00Z`);
  const endDate = new Date(`${end.slice(0, 10)}T00:00:00Z`);
  if (Number.isNaN(startDate.getTime()) || Number.isNaN(endDate.getTime()) || endDate < startDate) return "";
  const totalDays = Math.floor((endDate.getTime() - startDate.getTime()) / 86_400_000) + 1;
  let saturdays = 0;
  let sundays = 0;
  for (let cursor = new Date(startDate); cursor <= endDate; cursor.setUTCDate(cursor.getUTCDate() + 1)) {
    if (cursor.getUTCDay() === 6) saturdays += 1;
    if (cursor.getUTCDay() === 0) sundays += 1;
  }
  if (totalDays === 1) {
    return startDate.getUTCDay() === 6 ? "Sat · Weekend" :
      startDate.getUTCDay() === 0 ? "Sun · Weekend" : "Weekday";
  }
  return `${totalDays} calendar days · ${saturdays} Sat · ${sundays} Sun`;
}

type Props = { permissions: string[] };
type Status = "present" | "absent" | "late" | "half_day" | "leave";
type BulkStatus = "present" | "absent";
type LeaveDuration = "full_day" | "half_day";
type Draft = { status: Status | ""; remarks: string; attempted: boolean; leaveTypeCode?: string; leaveDurationType?: LeaveDuration; leaveHalfDaySession?: "first_half" | "second_half" };
type PendingCorrection = { item: StaffAttendanceRecord; draft: Draft };
const statuses: Array<{ value: Status; label: string }> = [
  { value: "present", label: "Present" },
  { value: "absent", label: "Absent" },
  { value: "half_day", label: "Half day" },
  { value: "leave", label: "Leave" },
  { value: "late", label: "Legacy late" },
];
const individualStatuses = statuses.filter(item => item.value === "present" || item.value === "absent" || item.value === "half_day");
const bulkStatuses: Array<{ value: BulkStatus; label: string }> = [
  { value: "present", label: "Present" },
  { value: "absent", label: "Absent" },
];

function csvCell(value: string | number | null | undefined) {
  let text = String(value ?? "");
  if (/^\s*[=+\-@]/.test(text)) text = "'" + text;
  return '"' + text.replace(/"/g, '""') + '"';
}

function downloadCSV(filename: string, rows: Array<Array<string | number | null | undefined>>) {
  const csv = rows.map(row => row.map(csvCell).join(",")).join("\r\n");
  const blob = new Blob(["\uFEFF", csv], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

export function StaffAttendanceWorkspace({ permissions }: Props) {
  const queryClient = useQueryClient();
  const { timeZone, configured } = useSchoolTimezone();
  const today = configured && timeZone ? schoolDateValueForTimezone(timeZone) : "";
  const [view, setView] = useState<"daily" | "monthly">("daily");
  const [date, setDate] = useState("");
  const [month, setMonth] = useState("");
  useEffect(() => {
    if (!today) return;
    setDate(current => current || today);
    setMonth(current => current || today.slice(0, 7));
  }, [today]);
  const [dailyOffset, setDailyOffset] = useState(0);
  const [monthlyOffset, setMonthlyOffset] = useState(0);
  const [exportingMonthly, setExportingMonthly] = useState(false);
  const attendancePageSize = 50;
  const draftStorageKey = `sms.staff-attendance.drafts:${localStorage.getItem("sms.auth.principal") ?? "anonymous"}`;
  const [drafts, setDrafts] = useState<Record<string, Draft>>(() => {
    try {
      const saved = JSON.parse(localStorage.getItem(draftStorageKey) ?? "{}") as Record<string, Draft>;
      return saved && typeof saved === "object" && !Array.isArray(saved) ? saved : {};
    } catch { return {}; }
  });
  useEffect(() => {
    try {
      if (Object.keys(drafts).length) localStorage.setItem(draftStorageKey, JSON.stringify(drafts));
      else localStorage.removeItem(draftStorageKey);
    } catch { /* Attendance remains usable when browser storage is unavailable. */ }
  }, [drafts, draftStorageKey]);
  const clearDraftsFor = (keys: string[]) => setDrafts(current => {
    const next = { ...current };
    keys.forEach(key => { delete next[key]; });
    return next;
  });
  const [pendingCorrection, setPendingCorrection] = useState<PendingCorrection | null>(null);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedValue(search.trim());
  const [statusFilter, setStatusFilter] = useState<"all" | "unmarked" | Status>("all");
  const [bulkStatus, setBulkStatus] = useState<BulkStatus | "">("");
  const [bulkAttempted, setBulkAttempted] = useState(false);
  const [bulkConfirmOpen, setBulkConfirmOpen] = useState(false);
  const [remarkEditorFor, setRemarkEditorFor] = useState<number | null>(null);
  const [remarkModalValue, setRemarkModalValue] = useState("");
  const [leaveTarget, setLeaveTarget] = useState<StaffAttendanceRecord | null>(null);
  const [selectedLeaveTypeCode, setSelectedLeaveTypeCode] = useState<string>("");
  const [pendingExceptionalDate, setPendingExceptionalDate] = useState<{ date: string; reason: string } | null>(null);
  const [leaveDuration, setLeaveDuration] = useState<LeaveDuration>("full_day");
  const [leaveHalfDaySession, setLeaveHalfDaySession] = useState<"first_half" | "second_half">("first_half");
  const attendanceWriteInFlight = useRef(false);
  const monthlyLegendRef = useRef<HTMLDetailsElement>(null);
  useEffect(() => {
    const closeMonthlyLegendOnOutsideInteraction = (event: PointerEvent) => {
      const disclosure = monthlyLegendRef.current;
      if (disclosure?.open && event.target instanceof Node && !disclosure.contains(event.target)) {
        disclosure.open = false;
      }
    };
    const closeMonthlyLegendOnEscape = (event: KeyboardEvent) => {
      if (event.key === "Escape" && monthlyLegendRef.current?.open) {
        monthlyLegendRef.current.open = false;
      }
    };
    document.addEventListener("pointerdown", closeMonthlyLegendOnOutsideInteraction);
    document.addEventListener("keydown", closeMonthlyLegendOnEscape);
    return () => {
      document.removeEventListener("pointerdown", closeMonthlyLegendOnOutsideInteraction);
      document.removeEventListener("keydown", closeMonthlyLegendOnEscape);
    };
  }, []);
  const canRead = permissions.includes("staff.attendance.read");
  const daily = useQuery({
    queryKey: ["staff-attendance", "daily", date, debouncedSearch, statusFilter, dailyOffset],
    queryFn: ({ signal }) => getDailyStaffAttendance(date, attendancePageSize, dailyOffset, { search: debouncedSearch, status: statusFilter }, signal),
    enabled: canRead && Boolean(today) && Boolean(date) && view === "daily",
  });
  const canReadLeaveContext = permissions.includes("staff.leave.read");
  const canReadHolidayContext = permissions.includes("staff.holidays.read");
  const approvedLeaveContext = useQuery({
    queryKey: ["staff-leave-context", date],
    queryFn: ({ signal }) => getAllStaffLeaveRequests({ status: "approved", onDate: date }, signal),
    enabled: canRead && Boolean(today) && Boolean(date) && canReadLeaveContext && view === "daily",
    staleTime: 10_000,
  });
  const holidayContext = useQuery({
    queryKey: ["school-holiday-context", date],
    queryFn: async ({ signal }) => {
      const years = (await getHolidayAcademicYears(signal)).data ?? [];
      const year = years.find(item => date >= item.starts_on && date <= item.ends_on);
      return year ? getSchoolHolidays(year.id, date, date, signal) : { data: [] };
    },
    enabled: canRead && Boolean(today) && Boolean(date) && canReadHolidayContext && view === "daily",
    staleTime: 30_000,
  });
  const validMonth = /^\d{4}-(0[1-9]|1[0-2])$/.test(month) && Number(month.slice(0, 4)) >= 1;
  const monthly = useQuery({
    queryKey: ["staff-attendance", "monthly", month, monthlyOffset],
    queryFn: ({ signal }) => getMonthlyStaffAttendance(month, attendancePageSize, monthlyOffset, signal),
    enabled: canRead && Boolean(today) && view === "monthly" && validMonth,
  });
  useEffect(() => {
    const total = daily.data?.pagination?.total;
    if (total === undefined) return;
    const lastOffset = total === 0 ? 0 : Math.floor((total - 1) / attendancePageSize) * attendancePageSize;
    if (dailyOffset > lastOffset) {
      void queryClient.invalidateQueries({ queryKey: ["staff-attendance", "daily", date], refetchType: "none" });
      setDailyOffset(lastOffset);
    }
  }, [daily.data?.pagination?.total, dailyOffset, attendancePageSize, queryClient, date]);
  useEffect(() => {
    const total = monthly.data?.pagination?.total;
    if (total === undefined) return;
    const lastOffset = total === 0 ? 0 : Math.floor((total - 1) / attendancePageSize) * attendancePageSize;
    if (monthlyOffset > lastOffset) {
      void queryClient.invalidateQueries({ queryKey: ["staff-attendance", "monthly", month], refetchType: "none" });
      setMonthlyOffset(lastOffset);
    }
  }, [monthly.data?.pagination?.total, monthlyOffset, attendancePageSize, queryClient, month]);
  const monthStart = validMonth ? `${month}-01` : "";
  const monthEndDate = new Date(0);
  if (validMonth) monthEndDate.setUTCFullYear(Number(month.slice(0, 4)), Number(month.slice(5, 7)), 0);
  const monthEnd = validMonth ? monthEndDate.toISOString().slice(0, 10) : "";
  const daysInMonth = validMonth ? monthEndDate.getUTCDate() : 0;
  const approvedMonthLeave = useQuery({
    queryKey: ["staff-leave-report", "approved", month],
    queryFn: ({ signal }) => getAllStaffLeaveRequests({ status: "approved", fromDate: monthStart, toDate: monthEnd }, signal),
    enabled: canRead && Boolean(today) && canReadLeaveContext && view === "monthly" && validMonth,
    staleTime: 10_000,
  });
  const monthHolidays = useQuery({
    queryKey: ["school-holiday-report", month],
    queryFn: async ({ signal }) => {
      const years = (await getHolidayAcademicYears(signal)).data ?? [];
      const overlappingYears = years.filter(item => item.starts_on <= monthEnd && item.ends_on >= monthStart);
      const results = await Promise.all(overlappingYears.map(item => getSchoolHolidays(item.id, monthStart, monthEnd, signal)));
      return { data: results.flatMap(result => result.data ?? []) };
    },
    enabled: canRead && Boolean(today) && canReadHolidayContext && view === "monthly" && validMonth,
    staleTime: 30_000,
  });
  const invalidate = async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: ["staff-attendance", "daily"] }),
      queryClient.invalidateQueries({ queryKey: ["staff-attendance", "monthly"] }),
      queryClient.invalidateQueries({ queryKey: ["staff-audit-events"] }),
    ]);
  };
  const mark = useMutation({
    mutationFn: markStaffAttendance,
    onSuccess: async (_result, input) => { setPendingCorrection(null); clearDraftsFor([`${date}:${input.staff_principal_id}`]); notifyToast("success", "Staff attendance marked."); await invalidate(); },
    onError: () => notifyToast("error", "Attendance could not be marked. Check permissions or whether it was already recorded."),
    onSettled: () => { attendanceWriteInFlight.current = false; },
  });
  const update = useMutation({
    mutationFn: (input: { id: number; status: Status; leave_type_code?: string; leave_duration_type?: LeaveDuration; half_day_session?: "first_half" | "second_half"; remarks?: string }) => updateStaffAttendance(input.id, { status: input.status, leave_type_code: input.leave_type_code, leave_duration_type: input.leave_duration_type, half_day_session: input.half_day_session, remarks: input.remarks }),
    onSuccess: async (_result, input) => { setPendingCorrection(null); const record = records.find(item => item.id === input.id); if (record) clearDraftsFor([`${date}:${record.staff_principal_id}`]); notifyToast("success", "Staff attendance updated."); await invalidate(); },
    onError: () => notifyToast("error", "Attendance could not be updated. Check the correction permission."),
    onSettled: () => { attendanceWriteInFlight.current = false; },
  });
  const bulkMark = useMutation({
    mutationFn: markStaffAttendanceBulkMixed,
    onSuccess: async (result, input) => {
      setBulkConfirmOpen(false);
      setBulkStatus("");
      setBulkAttempted(false);
      clearDraftsFor(input.entries.map(item => `${input.attendance_date}:${item.staff_principal_id}`));
      // Include staff already marked before submission plus any concurrent insert that won the race.
      const skipped = Math.max(0, records.length - result.created);
      notifyToast("success", `Attendance marked for ${result.created} staff members; ${skipped} already-marked staff skipped.`);
      await invalidate();
    },
    onError: error => notifyToast("error", error instanceof Error && error.message ? `Bulk attendance was not saved. No partial records were committed. ${error.message}` : "Bulk attendance was not saved. No partial records were committed. Refresh the register and try again."),
    onSettled: () => { attendanceWriteInFlight.current = false; },
  });
  const past = date < today;
  const canMark = past ? permissions.includes("staff.attendance.correct_past") : permissions.includes("staff.attendance.mark");
  const canUpdate = past ? permissions.includes("staff.attendance.correct_past") : permissions.includes("staff.attendance.update_same_day");
  useEffect(() => {
    if (!canRead || !canMark) { setBulkConfirmOpen(false); setBulkStatus(""); setBulkAttempted(false); }
    if (!canRead || !canUpdate) setPendingCorrection(null);
  }, [canRead, canMark, canUpdate]);
  const approvedLeaveByStaff = useMemo(() => {
    const grouped = new Map<number, StaffLeaveRequest[]>();
    if (canReadLeaveContext) {
      for (const item of approvedLeaveContext.data ?? []) {
        const current = grouped.get(item.staff_principal_id) ?? [];
        current.push(item);
        grouped.set(item.staff_principal_id, current);
      }
    }
    return grouped;
  }, [approvedLeaveContext.data, canReadLeaveContext]);
  const schoolHolidayNames = canReadHolidayContext ? (holidayContext.data?.data ?? []).map(item => item.name) : [];
  const selectedMonthHolidays = monthHolidays.data?.data ?? [];
  const upcomingMonthHolidays = selectedMonthHolidays.filter(item => item.end_date >= today);
  const pastMonthHolidays = selectedMonthHolidays.filter(item => item.end_date < today);
  const selectedMonthLabel = validMonth ? new Date(`${month}-01T00:00:00Z`).toLocaleDateString("en-IN", { month: "long", year: "numeric", timeZone: "UTC" }) : "Selected month";
  const leaveTypesQuery = useQuery({
    queryKey: ["staff-leave-types", "attendance"],
    queryFn: ({ signal }) => getStaffLeaveTypes(signal),
    enabled: canRead && view === "daily",
    staleTime: 60_000,
  });
  const activeLeaveTypes = (leaveTypesQuery.data?.data ?? []).filter(item => item.is_active && Boolean(item.code)).map(item => ({ code: item.code ?? "", name: item.name }));
  const canMarkLeave = (canMark || canUpdate) && leaveTypesQuery.isSuccess && activeLeaveTypes.length > 0;
  const canSaveLeave = leaveTarget ? (leaveTarget.id ? canUpdate : canMark) : false;
  const hasDateDrafts = Object.keys(drafts).some(key => key.startsWith(`${date}:`));

  const monthlyReportReady = validMonth && monthly.isSuccess &&
    (!canReadLeaveContext || approvedMonthLeave.isSuccess) &&
    (!canReadHolidayContext || monthHolidays.isSuccess);

  const exportMonthlyReport = async () => {
    if (!monthlyReportReady || !monthly.data || exportingMonthly) return;
    setExportingMonthly(true);
    try {
    const allMonthlyRows = await getAllMonthlyStaffAttendance(month);
    let exportLeaveTypes = activeLeaveTypes;
    if (!leaveTypesQuery.isSuccess) {
      const leaveTypesResult = await leaveTypesQuery.refetch();
      if (leaveTypesResult.isError || !leaveTypesResult.data) throw new Error("Leave types could not be loaded for the monthly export.");
      exportLeaveTypes = (leaveTypesResult.data.data ?? []).filter(item => item.is_active && Boolean(item.code)).map(item => ({ code: item.code ?? "", name: item.name }));
    }
    const rows: Array<Array<string | number | null | undefined>> = [[
      "Record type", "Staff name", "Employee code", "Designation",
      "Present days", "Absent days", "Legacy late days", "Half days", "Leave days", "Recorded days",
      "Date", "Attendance status", "Leave type", "Leave start date",
      "Leave end date", "Holiday date", "Holiday name", "Leave duration", "Half-day session", "Canonical leave ID",
    ]];

    for (const item of allMonthlyRows) {
      rows.push([
        "Attendance summary", item.full_name, item.employee_code, item.designation,
        item.present_days, item.absent_days, item.late_days, item.half_days, item.leave_days,
        item.present_days + item.absent_days + item.late_days + item.half_days + item.leave_days,
        "", "", "", "", "", "", "", "", "", "",
      ]);
      for (const record of item.records) {
        rows.push([
          "Attendance entry", item.full_name, item.employee_code, item.designation,
          "", "", "", "", "", record.date,
          record.status === "leave" ? `Leave · ${exportLeaveTypes.find(type => type.code === record.leave_type_code)?.name ?? record.leave_type_code ?? "Leave"} · ${record.leave_duration_type === "half_day" ? `Half day · ${record.half_day_session === "second_half" ? "Second half" : "First half"}` : "Full day"}` : statuses.find(status => status.value === record.status)?.label ?? record.status,
          record.status === "leave" ? exportLeaveTypes.find(type => type.code === record.leave_type_code)?.name ?? record.leave_type_code ?? "" : "", "", "", "", "",
          record.status === "leave" ? record.leave_duration_type ?? "full_day" : "",
          record.status === "leave" && record.leave_duration_type === "half_day" ? record.half_day_session ?? "" : "",
          record.status === "leave" ? record.leave_request_id ?? "" : "",
        ]);
      }
    }

    if (canReadLeaveContext) for (const leave of approvedMonthLeave.data ?? []) {
      rows.push([
        "Approved leave", leave.staff_name ?? "Staff", leave.employee_code, "",
        "", "", "", "", "", "", "", leave.leave_type_name ?? "Leave",
        leave.start_date, leave.effective_end_date || leave.end_date, "", "", "", "", "",
      ]);
    }
    if (canReadHolidayContext) for (const holiday of monthHolidays.data?.data ?? []) {
      rows.push([
        "School holiday", ...Array(13).fill(""), holiday.holiday_date, holiday.name, "", "", "",
      ]);
    }

    downloadCSV("staff-attendance-" + month + ".csv", rows);
    notifyToast("success", `Downloaded attendance for ${allMonthlyRows.length} staff members.`);
    } catch {
      notifyToast("error", "The complete monthly report could not be verified. No partial export was downloaded; retry after refreshing.");
    } finally { setExportingMonthly(false); }
  };
  const statusShort = (value: Status) => ({ present: "P", absent: "A", late: "LT", half_day: "HD", leave: "L" })[value];
  const records = daily.data?.data ?? [];
  const visibleRecords = records;
  const writePending = mark.isPending || update.isPending || bulkMark.isPending;
  const bulkTargets = visibleRecords.filter(item => !item.id);
  const totals = useMemo(() => records.reduce((acc, item) => {
    if (item.status) acc[item.status] += 1;
    else acc.unmarked += 1;
    return acc;
  }, { present: 0, absent: 0, late: 0, half_day: 0, leave: 0, unmarked: 0 }), [records]);

  const draftFor = (item: StaffAttendanceRecord): Draft => {
    const saved = drafts[`${date}:${item.staff_principal_id}`];
    if (saved) return !item.id && saved.status === "late" ? { ...saved, status: "" } : saved;
    return {
      status: item.status ?? "",
      remarks: item.remarks ?? "",
      attempted: false,
    };
  };
  const changeDraft = (id: number, patch: Partial<Draft>, item: StaffAttendanceRecord) => {
    setDrafts(current => ({ ...current, [`${date}:${id}`]: { ...draftFor(item), ...patch } }));
  };
  const save = (item: StaffAttendanceRecord, overrideDraft?: Draft) => {
    const draft = overrideDraft ?? draftFor(item);
    if (!draft.status) {
      changeDraft(item.staff_principal_id, { attempted: true }, item);
      return;
    }
    if (past) {
      setPendingCorrection({ item, draft });
      return;
    }
    submit(item, draft);
  };
  const openRemarkEditor = (item: StaffAttendanceRecord) => { setRemarkEditorFor(item.staff_principal_id); setRemarkModalValue(draftFor(item).remarks); };
  const closeRemarkEditor = () => setRemarkEditorFor(null);
  const saveRemarkEditor = (item: StaffAttendanceRecord) => {
    const nextDraft = { ...draftFor(item), remarks: remarkModalValue, attempted: false };
    changeDraft(item.staff_principal_id, { remarks: remarkModalValue, attempted: false }, item);
    closeRemarkEditor();
    if (item.id && nextDraft.status) save(item, nextDraft);
  };
  const shortRemark = (value: string) => { const words = value.trim().split(/\s+/).filter(Boolean); return words.length > 4 ? `${words.slice(0, 4).join(" ")}…` : words.join(" "); };
  const submit = (item: StaffAttendanceRecord, draft: Draft) => {
    if (!draft.status || attendanceWriteInFlight.current) return;
    attendanceWriteInFlight.current = true;
    const remarks = draft.remarks.trim() || undefined;
    if (draft.status === "leave") {
      const leaveTypeCode = draft.leaveTypeCode ?? item.leave_type_code ?? undefined;
      const leaveDurationType = draft.leaveDurationType ?? item.leave_duration_type ?? "full_day";
      if (!leaveTypeCode) { attendanceWriteInFlight.current = false; notifyToast("error", "Select a leave type before saving."); return; }
      const halfDaySession = leaveDurationType === "half_day" ? draft.leaveHalfDaySession ?? item.half_day_session ?? "first_half" : undefined;
      const leaveInput = { status: "leave" as const, leave_type_code: leaveTypeCode, leave_duration_type: leaveDurationType, half_day_session: halfDaySession, remarks };
      if (item.id) update.mutate({ id: item.id, ...leaveInput });
      else mark.mutate({ staff_principal_id: item.staff_principal_id, attendance_date: date, ...leaveInput });
      return;
    }
    if (item.id) update.mutate({ id: item.id, status: draft.status, remarks });
    else mark.mutate({ staff_principal_id: item.staff_principal_id, attendance_date: date, status: draft.status, remarks });
  };
  const openLeaveDialog = (item: StaffAttendanceRecord) => {
    const draft = draftFor(item);
    setLeaveTarget(item);
    setSelectedLeaveTypeCode(item.leave_type_code ?? draft.leaveTypeCode ?? "");
    setLeaveDuration(item.leave_duration_type ?? draft.leaveDurationType ?? "full_day");
    setLeaveHalfDaySession(item.half_day_session ?? draft.leaveHalfDaySession ?? "first_half");
  };
  const saveLeaveDialog = () => {
    if (!leaveTarget || !canSaveLeave || !selectedLeaveTypeCode) return;
    const nextDraft: Draft = { ...draftFor(leaveTarget), status: "leave", leaveTypeCode: selectedLeaveTypeCode, leaveDurationType: leaveDuration, leaveHalfDaySession: leaveDuration === "half_day" ? leaveHalfDaySession : undefined, attempted: false };
    setLeaveTarget(null);
    save(leaveTarget, nextDraft);
  };
  const handleAttendanceDateChange = async (nextDate: string) => {
    if (!nextDate || nextDate === date) return;
    const [year, monthNumber, dayNumber] = nextDate.split("-").map(Number);
    const isSunday = new Date(Date.UTC(year, monthNumber - 1, dayNumber)).getUTCDay() === 0;
    let holidayName = "";
    if (canReadHolidayContext) {
      try {
        const holidayResult = await queryClient.fetchQuery({
          queryKey: ["school-holiday-context", nextDate],
          queryFn: async ({ signal }) => {
            const years = (await getHolidayAcademicYears(signal)).data ?? [];
            const year = years.find(item => nextDate >= item.starts_on && nextDate <= item.ends_on);
            return year ? getSchoolHolidays(year.id, nextDate, nextDate, signal) : { data: [] };
          },
          staleTime: 30_000,
        });
        holidayName = holidayResult.data?.[0]?.name ?? "";
      } catch {
        if (!isSunday) {
          notifyToast("error", "Could not verify whether this date is a school holiday. Please try again.");
          return;
        }
      }
    }
    const reasons = [isSunday ? "Sunday" : "", holidayName ? `school holiday: ${holidayName}` : ""].filter(Boolean);
    if (reasons.length) {
      setPendingExceptionalDate({ date: nextDate, reason: reasons.join(" and ") });
      return;
    }
    setBulkStatus("");
    setBulkAttempted(false);
    setBulkConfirmOpen(false);
    setDate(nextDate);
    setDailyOffset(0);
  };
  const confirmExceptionalDate = () => {
    if (!today || !pendingExceptionalDate) return;
    setBulkStatus("");
    setBulkAttempted(false);
    setBulkConfirmOpen(false);
    setDate(pendingExceptionalDate.date);
    setDailyOffset(0);
    setPendingExceptionalDate(null);
  };

  if (!canRead) return <section className="staff-attendance-panel"><h2>Staff attendance</h2><p role="status">You do not have permission to view staff attendance.</p></section>;

  return <section className="staff-attendance-panel">
    <div className="staff-attendance-heading">
      <div><h2>Staff attendance</h2><p>Daily register and monthly summary. Daily roster includes staff only within their employment dates (joining and final working dates inclusive).</p></div>
      <div className="staff-attendance-view-toggle">
        <button type="button" className="staff-secondary-button staff-attendance-view-button" aria-label={`Switch to ${view === "daily" ? "monthly summary" : "daily register"}`} onClick={() => setView(current => current === "daily" ? "monthly" : "daily")}>
          {view === "daily" ? "Monthly summary" : "Daily register"}
        </button>
      </div>
    </div>
    {!configured && <p className="staff-attendance-warning" role="alert">Configure the school timezone before viewing or changing date-based staff attendance.</p>}
    {view === "daily" && <>
      <div className="staff-attendance-toolbar">
        <label><FieldLabel label="Attendance date" status="none"/><DatePicker value={date} onChange={value => { void handleAttendanceDateChange(value); }} ariaLabel="Staff attendance date" disabled={!configured} max={today || undefined}/></label>
        <label className="staff-attendance-search-field"><FieldLabel label="Search staff" status="none"/><div className="staff-attendance-search-control"><input aria-label="Search staff attendance" value={search} maxLength={100} onChange={event => { setSearch(event.target.value); setDailyOffset(0); }} placeholder="Name, employee code or designation"/></div></label>
        <label className="staff-attendance-filter-field"><FieldLabel label="Filter by status" status="none"/><Select ariaLabel="Filter staff attendance status" value={statusFilter} options={[{ value: "all", label: "All statuses" }, { value: "unmarked", label: "Not marked" }, ...statuses]} onChange={value => { setStatusFilter(value as "all" | "unmarked" | Status); setDailyOffset(0); }}/></label>
        <StaffRefreshButton className="staff-secondary-button" onClick={() => { setDrafts(current => Object.fromEntries(Object.entries(current).filter(([key]) => !key.startsWith(`${date}:`)))); void daily.refetch(); }} loading={daily.isFetching}/>
      </div>
      <div className="staff-attendance-totals" aria-live="polite" aria-label="Attendance totals for current page">
        <span className="staff-data-context">Current page totals</span><span className="staff-data-metric is-success">Present <strong>{totals.present}</strong></span><span className="staff-data-metric is-danger">Absent <strong>{totals.absent}</strong></span><span className="staff-data-metric is-info">Half day <strong>{totals.half_day}</strong></span><span className="staff-data-metric is-info">Leave <strong>{totals.leave}</strong></span>{totals.late > 0 && <span className="staff-data-metric is-warning">Legacy late <strong>{totals.late}</strong></span>}<span className="staff-data-metric is-warning">Not marked <strong>{totals.unmarked}</strong></span>
      </div>
      <div className="staff-attendance-bulk staff-attendance-bulk-composer">
        <div className="staff-attendance-bulk-status"><span>Select a status for all unmarked staff</span><div className="staff-attendance-status-controls"><div className="staff-attendance-status-options" role="group" aria-label="Bulk attendance status">{bulkStatuses.map(status => <button key={status.value} type="button" className="staff-attendance-status-choice" aria-label={`Bulk status ${status.label}`} title={status.label} aria-pressed={bulkStatus === status.value} disabled={!canMark || writePending} onClick={() => { setBulkStatus(status.value); setBulkAttempted(false); setDrafts(current => { const next={...current}; for(const item of bulkTargets){const key=`${date}:${item.staff_principal_id}`;next[key]={...(next[key]??{status:"",remarks:item.remarks??"",attempted:false}),status:status.value,attempted:false};} return next; }); }}><strong>{statusShort(status.value)}</strong></button>)}</div><button type="button" className="staff-attendance-reset" disabled={(!canMark && !canUpdate) || writePending || (!bulkStatus && !hasDateDrafts)} title="Discard all unsaved attendance selections for this date" onClick={() => { setBulkStatus(""); setBulkAttempted(false); setDrafts(current => Object.fromEntries(Object.entries(current).filter(([key]) => !key.startsWith(`${date}:`)))); }}><RefreshCw size={13}/> Reset</button></div>{bulkAttempted && !bulkStatus && <small id="staff-attendance-bulk-status-error" className="staff-attendance-field-error">Choose a default status first.</small>}</div>
        <div className="staff-attendance-bulk-submit"><strong>{bulkTargets.length} unmarked staff on this page</strong><button type="button" className="staff-attendance-save staff-attendance-batch-submit-button" aria-label={`Submit attendance for ${bulkTargets.length} staff`} disabled={!canMark || writePending || bulkTargets.length===0 || bulkTargets.some(item=>!draftFor(item).status)} onClick={()=>{if(bulkTargets.some(item=>!draftFor(item).status)){setBulkAttempted(true);return;}setBulkConfirmOpen(true);}}>{bulkMark.isPending?"Submitting…":"Submit"}</button></div>
      </div>
      {past && !permissions.includes("staff.attendance.correct_past") && <p className="staff-attendance-note">Historical attendance is read-only. Past corrections require separate permission.</p>}
      {canReadHolidayContext && holidayContext.data?.data.length ? <div className="staff-attendance-calendar-note"><strong>School holiday:</strong> {schoolHolidayNames.join(", ")}. Attendance records are not changed automatically.</div> : null}
      {approvedLeaveByStaff.size > 0 && <aside className="staff-attendance-approved-leave-note" role="note" aria-label="Approved leave information"><div className="staff-attendance-approved-leave-icon" aria-hidden="true"><Info size={16}/></div><div className="staff-attendance-approved-leave-copy"><div className="staff-attendance-approved-leave-heading"><strong>Approved leave</strong><span>INFO</span></div><p>Attendance is locked for approved leave dates. To change attendance, cancel the eligible dates in Leave management first.</p></div></aside>}
      {holidayContext.isError && <p className="staff-attendance-context-warning" role="status">School holiday context could not be loaded. Attendance marking remains available according to your permissions.</p>}
      {approvedLeaveContext.isError && <p className="staff-attendance-context-warning" role="status">Approved leave context could not be loaded. Check the leave read permission or retry the register.</p>}
      {daily.isPending && <p role="status" className="staff-attendance-message">Loading staff register…</p>}
      {daily.isError && <div className="staff-attendance-message error" role="alert">Unable to load staff attendance. <button type="button" onClick={() => void daily.refetch()}>Try again</button></div>}
      {daily.isSuccess && records.length === 0 && (search.trim() || statusFilter !== "all") && <p className="staff-attendance-message">No staff match these filters.</p>}
      {daily.isSuccess && records.length === 0 && !search.trim() && statusFilter === "all" && <p className="staff-attendance-message">No active staff profiles are available for this school.</p>}
      
      {daily.isSuccess && visibleRecords.length > 0 && <div className="staff-attendance-table-wrap"><table className="staff-attendance-table staff-attendance-daily-table">
        <thead><tr><th>Employee</th><th>Attendance</th><th>Remarks (optional)</th><th>Submission</th></tr></thead>
        <tbody>{visibleRecords.map(item => {
          const draft = draftFor(item);
          const busy = mark.isPending || update.isPending || bulkMark.isPending;
          const approvedLeaveConflict = (approvedLeaveByStaff.get(item.staff_principal_id) ?? []).length > 0;
          const allowed = (item.id ? canUpdate : canMark) && !approvedLeaveConflict;
          const displayedLeaveTypeCode = draft.status === "leave" ? draft.leaveTypeCode ?? item.leave_type_code : undefined;
          const leaveDetailsUnchanged = draft.status !== "leave" || (
            (draft.leaveTypeCode ?? item.leave_type_code) === item.leave_type_code &&
            (draft.leaveDurationType ?? item.leave_duration_type) === item.leave_duration_type &&
            (draft.leaveDurationType !== "half_day" || (draft.leaveHalfDaySession ?? item.half_day_session) === item.half_day_session)
          );
          const unchanged = Boolean(item.id && draft.status === item.status && draft.remarks.trim() === (item.remarks ?? "") && leaveDetailsUnchanged);
          return <tr key={item.staff_principal_id}>
            <td><strong>{item.full_name}</strong><small>{item.employee_code} · {item.designation}</small></td>
            <td>
              <div className="staff-attendance-inline-status" role="group" aria-label={`Attendance status for ${item.full_name}`}>
                {individualStatuses.map(status => <button key={status.value} type="button" className={`staff-attendance-inline-choice status-${status.value}`} aria-label={`${status.label} for ${item.full_name}`} title={status.label} aria-pressed={draft.status === status.value} disabled={!allowed || busy} onClick={() => changeDraft(item.staff_principal_id, { status: status.value, leaveTypeCode: undefined, leaveDurationType: undefined, attempted: false }, item)}><strong>{statusShort(status.value)}</strong></button>)}
                <button type="button" className={`staff-attendance-inline-choice status-leave${draft.status === "leave" && displayedLeaveTypeCode ? " staff-attendance-inline-leave-code" : ""}`} aria-label={`Leave for ${item.full_name}`} title={draft.status === "leave" && displayedLeaveTypeCode ? activeLeaveTypes.find(type => type.code === displayedLeaveTypeCode)?.name ?? displayedLeaveTypeCode : "Leave"} aria-pressed={draft.status === "leave"} disabled={!allowed || busy || !canMarkLeave} onClick={() => openLeaveDialog(item)}><strong>{draft.status === "leave" && displayedLeaveTypeCode ? displayedLeaveTypeCode : "L"}</strong></button>
              </div>
              {draft.status === "leave" && <small className="staff-attendance-leave-context staff-attendance-leave-duration-detail staff-attendance-compact-hint">{(draft.leaveDurationType ?? item.leave_duration_type) === "half_day" ? `Half day · ${((draft.leaveHalfDaySession ?? item.half_day_session) === "second_half" ? "Second half" : "First half")}` : "Full day"}</small>}
              {draft.status === "late" && <small className="staff-attendance-context-warning">Legacy late entry — historical record</small>}
              {draft.attempted && !draft.status && <small id={`staff-attendance-status-error-${item.staff_principal_id}`} className="staff-attendance-field-error">Choose an attendance status.</small>}
            </td>
            <td>
              <div className="staff-attendance-remark-cell">
                {draft.remarks.trim() ? <span className="staff-attendance-remark-preview" title={draft.remarks}>{shortRemark(draft.remarks)}</span> : null}
                <button type="button" className="staff-attendance-icon-button" aria-label={`${draft.remarks.trim() ? "Edit" : "Add"} remark for ${item.full_name}`} title={draft.remarks.trim() ? "Edit remark" : "Add remark"} disabled={!allowed || busy} onClick={() => openRemarkEditor(item)}><MessageSquareText size={15}/></button>
              </div>
              <Modal open={remarkEditorFor === item.staff_principal_id} title={draft.remarks.trim() ? "Edit attendance remark" : "Add attendance remark"} description={`Optional note for ${item.full_name} on ${date}.`} onClose={closeRemarkEditor}>
                <form onSubmit={event => { event.preventDefault(); saveRemarkEditor(item); }}>
                  <label><FieldLabel label="Short note"/>
                    <textarea aria-label={`Short note for ${item.full_name}`} maxLength={100} rows={3} style={{ resize: "none" }} value={remarkModalValue} onChange={event => setRemarkModalValue(event.target.value)} placeholder="Add a short note to remember"/>
                    <small>{remarkModalValue.length}/100 characters.</small>
                  </label>
                  <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={closeRemarkEditor}>Cancel</button><button type="submit" className="primary">{item.id ? "Save remark" : "Save note"}</button></div>
                </form>
              </Modal>
            </td>
            <td>{item.id ? <button type="button" className="staff-attendance-save" title={approvedLeaveConflict ? "Locked by approved leave. Cancel eligible dates in Leave management to edit attendance." : undefined} disabled={!allowed || busy || unchanged} onClick={() => save(item)}>Update</button> : <div className="staff-attendance-row-submit"><button type="button" className="staff-attendance-save" aria-label={`Mark attendance for ${item.full_name}`} disabled={!allowed || busy || !draft.status} onClick={() => save(item)}>Mark</button></div>}{!allowed && !approvedLeaveConflict && <small className="staff-attendance-field-error">No permission</small>}</td>
          </tr>;
        })}</tbody>
      </table></div>}
      {daily.isSuccess && (daily.data.pagination?.total ?? records.length) > attendancePageSize && <div className="staff-attendance-toolbar" aria-label="Daily attendance pagination">
        <span>Showing {dailyOffset + 1}–{dailyOffset + records.length} of {daily.data.pagination?.total ?? records.length} staff matching filters · bulk marking applies to this page only</span>
        <button type="button" className="staff-secondary-button" disabled={dailyOffset === 0 || daily.isFetching} onClick={() => setDailyOffset(Math.max(0, dailyOffset - attendancePageSize))}>Previous</button>
        <button type="button" className="staff-secondary-button" disabled={dailyOffset + records.length >= (daily.data.pagination?.total ?? records.length) || daily.isFetching} onClick={() => setDailyOffset(dailyOffset + attendancePageSize)}>Next</button>
      </div>}
    </>}
    {view === "monthly" && <>
      <div className="staff-attendance-toolbar staff-attendance-monthly-toolbar">
        <label className="staff-attendance-month-picker"><FieldLabel label="Attendance month" status="none"/><DatePicker value={`${month}-01`} displayMode="month" ariaLabel="Attendance month" disabled={!configured} min="2000-01-01" max={today || undefined} onChange={value => { if (value) { setMonth(value.slice(0, 7)); setMonthlyOffset(0); } }}/></label>
        <button type="button" aria-label="Download complete monthly report" className="staff-directory-export staff-attendance-monthly-download" onClick={exportMonthlyReport} disabled={!monthlyReportReady || monthly.data.data.length === 0 || exportingMonthly}><Download size={14}/>{exportingMonthly ? "Preparing report…" : "Download complete report"}</button>
        <StaffRefreshButton className="staff-secondary-button staff-attendance-monthly-refresh" onClick={() => void Promise.all([monthly.refetch(), ...(canReadLeaveContext ? [approvedMonthLeave.refetch()] : []), ...(canReadHolidayContext ? [monthHolidays.refetch()] : [])])} disabled={!validMonth || monthly.isFetching || approvedMonthLeave.isFetching || monthHolidays.isFetching} loading={monthly.isFetching || approvedMonthLeave.isFetching || monthHolidays.isFetching}/>
      </div>
      {!validMonth && <p className="staff-attendance-message error" role="alert">Select a valid attendance month to load the monthly register.</p>}
      {validMonth && monthly.isPending && <p role="status" className="staff-attendance-message">Loading monthly register…</p>}
      {validMonth && monthly.isError && <div className="staff-attendance-message error" role="alert">Unable to load monthly register. <button type="button" onClick={() => void monthly.refetch()}>Try again</button></div>}
      {validMonth && monthly.isSuccess && monthly.data.data.length === 0 && <p className="staff-attendance-message">No active staff profiles are available for this school.</p>}
      {validMonth && monthly.isSuccess && monthly.data.data.length > 0 && <details ref={monthlyLegendRef} className="staff-attendance-monthly-legend-popover">
        <summary aria-label="Show attendance codes"><Info size={14} aria-hidden="true"/> Attendance codes</summary>
        <div className="staff-attendance-monthly-legend" aria-label="Attendance status legend">
          <span><strong>P</strong><span>Present</span></span><span><strong>A</strong><span>Absent</span></span><span><strong>L</strong><span>Leave</span></span><span><strong>HD</strong><span>Half day</span></span>{monthly.data.data.some(row => row.late_days > 0) && <span><strong>LT</strong><span>Legacy late</span></span>}<span><strong>E</strong><span>Exceptional attendance</span></span><span><strong>H</strong><span>School holiday</span></span><span><strong>S</strong><span>Sunday</span></span><span><strong>—</strong><span>Not recorded</span></span>
          <p className="staff-attendance-monthly-percent-note">Percentages are calculated from recorded attendance days.</p>
        </div>
      </details>}
      {validMonth && monthly.isSuccess && monthly.data.data.length > 0 && <div className="staff-attendance-table-wrap staff-attendance-monthly-table-wrap"><table className="staff-attendance-table staff-attendance-monthly-table"><colgroup><col className="staff-attendance-monthly-employee-col"/><col span={daysInMonth} className="staff-attendance-monthly-day-col"/><col span={7} className="staff-attendance-monthly-total-col"/></colgroup><thead>
        <tr><th rowSpan={2} className="staff-attendance-monthly-employee-heading">Employee</th><th colSpan={daysInMonth} className="staff-attendance-monthly-group-heading">Calendar days</th><th colSpan={7} className="staff-attendance-monthly-group-heading">Monthly totals</th></tr>
        <tr>{Array.from({ length: daysInMonth }, (_, index) => <th key={index + 1} className="staff-attendance-monthly-day-heading" scope="col">{index + 1}</th>)}<th className="staff-attendance-monthly-total-heading">Present<small>Count · %</small></th><th className="staff-attendance-monthly-total-heading">Absent<small>Count · %</small></th><th className="staff-attendance-monthly-total-heading">Legacy late<small>Count · %</small></th><th className="staff-attendance-monthly-total-heading">Half day<small>Count · %</small></th><th className="staff-attendance-monthly-total-heading">Leave<small>Count · %</small></th><th className="staff-attendance-monthly-total-heading">Exceptional<small>Count · %</small></th><th className="staff-attendance-monthly-total-heading">Recorded<small>Total days</small></th></tr>
      </thead><tbody>
        {monthly.data.data.map(item => {
          const recordsByDay = new Map(item.records.map(record => [Number(record.date.slice(8, 10)), record]));
          const holidayByDate = new Map((monthHolidays.data?.data ?? []).map(holiday => [holiday.holiday_date, holiday.name]));
          const isSundayDate = (dateValue: string) => {
            const [year, monthNumber, dayNumber] = dateValue.split("-").map(Number);
            return new Date(Date.UTC(year, monthNumber - 1, dayNumber)).getUTCDay() === 0;
          };
          const exceptionalDays = item.records.filter(record =>
            record.status === "present" && (holidayByDate.has(record.date) || isSundayDate(record.date)),
          ).length;
          const regularPresentDays = Math.max(0, item.present_days - exceptionalDays);
          const recordedDays = item.present_days + item.absent_days + item.late_days + item.half_days + item.leave_days;
          const percent = (count: number) => recordedDays > 0 ? `${Math.round((count / recordedDays) * 100)}%` : "—";
          return <tr key={item.staff_principal_id}>
            <td className="staff-attendance-monthly-employee"><strong>{item.full_name}</strong><small>{item.employee_code} · {item.designation}</small></td>
            {Array.from({ length: daysInMonth }, (_, index) => {
              const day = index + 1;
              const dateValue = `${month}-${String(day).padStart(2, "0")}`;
              const record = recordsByDay.get(day);
              const holidayName = holidayByDate.get(dateValue);
              const isSunday = new Date(Date.UTC(Number(month.slice(0, 4)), Number(month.slice(5, 7)) - 1, day)).getUTCDay() === 0;
              const calendarLabel = holidayName ? `School holiday: ${holidayName}${isSunday ? " · Sunday" : ""}` : isSunday ? "Sunday" : "";
              const isExceptionalPresent = record?.status === "present" && Boolean(calendarLabel);
              const statusLabel = record?.status === "leave"
                ? `Leave · ${activeLeaveTypes.find(type => type.code === record.leave_type_code)?.name ?? record.leave_type_code ?? "Leave"} · ${record.leave_duration_type === "half_day" ? `Half day · ${record.half_day_session === "second_half" ? "Second half" : "First half"}` : "Full day"}`
                : isExceptionalPresent
                  ? `Exceptional attendance · ${calendarLabel}`
                  : calendarLabel || (record ? statuses.find(status => status.value === record.status)?.label ?? record.status : "Not recorded");
              const shortStatus = record?.status === "leave" ? "L" : isExceptionalPresent ? "E" : holidayName ? "H" : isSunday && !record ? "S" : record ? ({ present: "P", absent: "A", late: "LT", half_day: "HD", leave: "L" } as const)[record.status] : "—";
              const statusClass = record?.status === "leave" ? "status-leave" : isExceptionalPresent ? "is-exceptional" : holidayName ? "is-holiday" : isSunday && !record ? "is-sunday" : record ? `status-${record.status}` : "is-unmarked";
              return <td key={day} className="staff-attendance-monthly-day-cell"><span className={`staff-attendance-monthly-status ${statusClass}`} title={`${dateValue}: ${statusLabel}`} aria-label={`${dateValue}: ${statusLabel}`}>{shortStatus}</span></td>;
            })}
            <td className="staff-attendance-monthly-total-cell"><strong>{regularPresentDays}</strong><small>{percent(regularPresentDays)}</small></td>
            <td className="staff-attendance-monthly-total-cell"><strong>{item.absent_days}</strong><small>{percent(item.absent_days)}</small></td>
            <td className="staff-attendance-monthly-total-cell"><strong>{item.late_days}</strong><small>{percent(item.late_days)}</small></td>
            <td className="staff-attendance-monthly-total-cell"><strong>{item.half_days}</strong><small>{percent(item.half_days)}</small></td>
            <td className="staff-attendance-monthly-total-cell"><strong>{item.leave_days}</strong><small>{percent(item.leave_days)}</small></td>
            <td className="staff-attendance-monthly-total-cell"><strong>{exceptionalDays}</strong><small>{percent(exceptionalDays)}</small></td>
            <td className="staff-attendance-monthly-total-cell"><strong>{recordedDays}</strong></td>
          </tr>;
        })}
      </tbody></table></div>}
       {validMonth && monthly.isSuccess && (monthly.data.pagination?.total ?? monthly.data.data.length) > attendancePageSize && <div className="staff-attendance-toolbar" aria-label="Monthly attendance pagination">
         <span>Showing {monthlyOffset + 1}–{monthlyOffset + monthly.data.data.length} of {monthly.data.pagination?.total ?? monthly.data.data.length} staff</span>
         <button type="button" className="staff-secondary-button" disabled={monthlyOffset === 0 || monthly.isFetching} onClick={() => setMonthlyOffset(Math.max(0, monthlyOffset - attendancePageSize))}>Previous</button>
         <button type="button" className="staff-secondary-button" disabled={monthlyOffset + monthly.data.data.length >= (monthly.data.pagination?.total ?? monthly.data.data.length) || monthly.isFetching} onClick={() => setMonthlyOffset(monthlyOffset + attendancePageSize)}>Next</button>
       </div>}
      {validMonth && (canReadLeaveContext || canReadHolidayContext) && <section className="staff-attendance-calendar-note" aria-label="Monthly leave and holiday context">
        <header className="staff-attendance-calendar-heading">
          <div className="staff-attendance-calendar-heading-icon" aria-hidden="true"><Info size={16}/></div>
          <div className="staff-attendance-calendar-heading-copy">
            <strong>Calendar context</strong>
            <span>Approved leave and school holidays are shown for reference only; they are not included in attendance totals.</span>
          </div>
          <span className="staff-attendance-calendar-exclusion">Excluded from totals</span>
        </header>
        <div className="staff-attendance-calendar-context-grid">
          {canReadLeaveContext && <div className="staff-attendance-calendar-context-group is-leave">
            <div className="staff-attendance-calendar-group-heading"><h3>Approved leave</h3><span>{approvedMonthLeave.isSuccess ? approvedMonthLeave.data.length : "—"}</span></div>
            {approvedMonthLeave.isPending && <p className="staff-attendance-calendar-context-message" role="status">Loading approved leave…</p>}
            {approvedMonthLeave.isError && <p className="staff-attendance-calendar-context-message is-error" role="status">Approved leave context could not be loaded. Attendance totals remain unchanged.</p>}
            {approvedMonthLeave.isSuccess && approvedMonthLeave.data.length === 0 && <p className="staff-attendance-calendar-context-message">No approved leave overlaps this month.</p>}
            {approvedMonthLeave.isSuccess && approvedMonthLeave.data.length > 0 && <ul className="staff-attendance-calendar-context-list">
              {approvedMonthLeave.data.map(item => <li key={item.id}>
                <div className="staff-attendance-calendar-item-main"><strong>{item.staff_name || "Staff"}</strong><span>{item.leave_type_name || "Leave"}</span></div>
                <time dateTime={item.start_date}>{formatHolidayDate(item.start_date)}{(item.effective_end_date || item.end_date) !== item.start_date ? ` -- ${formatHolidayDate(item.effective_end_date || item.end_date)}` : ""}</time>
              </li>)}
            </ul>}
          </div>}
          {canReadHolidayContext && <div className="staff-attendance-calendar-context-group is-holiday">
            <div className="staff-attendance-calendar-group-heading"><h3>School holidays</h3><span>{monthHolidays.isSuccess ? selectedMonthHolidays.length : "—"}</span></div>
            <p className="staff-attendance-holiday-period">{selectedMonthLabel} · {selectedMonthHolidays.length} total {selectedMonthHolidays.length === 1 ? "holiday" : "holidays"}</p>
            {monthHolidays.isSuccess && selectedMonthHolidays.length > 0 && <div className="staff-attendance-holiday-summary">
              <div><strong>{selectedMonthHolidays.length}</strong><span>This month</span></div>
              <div><strong>{upcomingMonthHolidays.length}</strong><span>Upcoming</span></div>
              <div><strong>{pastMonthHolidays.length}</strong><span>Already passed</span></div>
            </div>}
            {monthHolidays.isPending && <p className="staff-attendance-calendar-context-message" role="status">Loading school holidays…</p>}
            {monthHolidays.isError && <p className="staff-attendance-calendar-context-message is-error" role="status">School holiday context could not be loaded.</p>}
            {monthHolidays.isSuccess && selectedMonthHolidays.length === 0 && <p className="staff-attendance-calendar-context-message">No active school holidays in this month.</p>}
            {monthHolidays.isSuccess && selectedMonthHolidays.length > 0 && <ul className="staff-attendance-calendar-context-list staff-attendance-holiday-list">
              {selectedMonthHolidays.map(item => {
                const category = holidayCategoryLabels[item.category] ?? "School holiday";
                const dayDetails = holidayCalendarDetails(item.start_date || item.holiday_date, item.end_date || item.holiday_date);
                const isUpcoming = item.end_date >= today;
                return <li key={item.id} className={isUpcoming ? "is-upcoming" : "is-past"}>
                  <div className="staff-attendance-holiday-topline">
                    <div className="staff-attendance-holiday-date">
                      <time dateTime={item.start_date || item.holiday_date}>{formatHolidayDate(item.start_date || item.holiday_date)}{(item.end_date || item.holiday_date) !== (item.start_date || item.holiday_date) ? ` -- ${formatHolidayDate(item.end_date)}` : ""}</time>
                    </div>
                    <span className={isUpcoming ? "staff-attendance-holiday-status is-upcoming" : "staff-attendance-holiday-status is-past"}>{isUpcoming ? "Upcoming" : "Passed"}</span>
                  </div>
                  <div className="staff-attendance-holiday-description">
                    <strong>{item.name}</strong>
                    <div className="staff-attendance-holiday-tags">
                      <span className="staff-attendance-holiday-category">{category}</span>
                      <span className="staff-attendance-holiday-daytype">{dayDetails}</span>
                    </div>
                    {item.description && <p>{item.description}</p>}
                  </div>
                </li>;
              })}
            </ul>}
            <p className="staff-attendance-holiday-footnote">Weekend labels identify the day of the week; holiday category explains why the school is closed. Attendance totals are not changed automatically.</p>
          </div>}
        </div>
      </section>}
    </>}
    <Modal open={leaveTarget !== null} title="Mark staff leave" description={leaveTarget ? `Select the leave type and duration for ${leaveTarget.full_name} on ${date}.` : ""} onClose={() => setLeaveTarget(null)}>
      <form className="staff-attendance-leave-form" onSubmit={event => { event.preventDefault(); saveLeaveDialog(); }}>
        <label className="staff-attendance-leave-type-field">
          <FieldLabel label="Leave type" required/>
          <Select
            ariaLabel="Leave type"
            className="staff-attendance-leave-type-select"
            value={selectedLeaveTypeCode}
            placeholder="Select leave type"
            options={activeLeaveTypes.map(type => ({ value: type.code, label: `${type.name} · ${type.code}` }))}
            onChange={setSelectedLeaveTypeCode}
          />
        </label>
        <fieldset className="staff-attendance-leave-duration-fieldset">
          <legend><FieldLabel label="Leave duration" required/></legend>
          <div className="staff-attendance-leave-duration-options" role="group" aria-label="Leave duration">
            <button type="button" className="staff-attendance-duration-choice" aria-pressed={leaveDuration === "full_day"} onClick={() => setLeaveDuration("full_day")}><span className="staff-attendance-duration-check"><Check size={13}/></span>Full day</button>
            <button type="button" className="staff-attendance-duration-choice" aria-pressed={leaveDuration === "half_day"} onClick={() => setLeaveDuration("half_day")}><span className="staff-attendance-duration-check"><Check size={13}/></span>Half day</button>
          </div>
        </fieldset>
        {leaveDuration === "half_day" && <label className="staff-attendance-leave-session"><FieldLabel label="Half-day session" conditional/> <Select ariaLabel="Half-day leave session" value={leaveHalfDaySession} options={[{ value: "first_half", label: "First half" }, { value: "second_half", label: "Second half" }]} onChange={value => setLeaveHalfDaySession(value as "first_half" | "second_half")} /></label>}
        <div className="app-modal-actions">
          <button type="button" className="app-modal-cancel" onClick={() => setLeaveTarget(null)}>Cancel</button>
          <button type="submit" className="primary" disabled={!canSaveLeave || !selectedLeaveTypeCode || writePending}>{writePending ? "Saving…" : "Save leave"}</button>
        </div>
      </form>
    </Modal>
    <ConfirmDialog
      open={bulkConfirmOpen}
      title="Confirm bulk staff attendance"
      description={<>{`This will submit `}<strong>{bulkTargets.length} unmarked staff on this page</strong>{` for `}<strong>{date}</strong>{`: `}{bulkStatuses.map(status => { const count=bulkTargets.filter(item=>draftFor(item).status===status.value).length; return count ? <span key={status.value}><strong>{count} {status.label}</strong>{", "}</span> : null; })}<strong>{records.length - bulkTargets.length} already marked staff will be skipped.</strong>{` Each unmarked employee receives the status selected in their row. All selected records are saved together or none are saved.`}</>}
      confirmLabel={`Mark ${bulkTargets.length} staff`}
      pending={bulkMark.isPending}
      onConfirm={() => { if (!canRead || !canMark) { setBulkConfirmOpen(false); return; } if (attendanceWriteInFlight.current || bulkTargets.length === 0 || bulkTargets.some(item => !draftFor(item).status)) return; attendanceWriteInFlight.current = true; bulkMark.mutate({ attendance_date: date, entries: bulkTargets.map(item => ({ staff_principal_id:item.staff_principal_id, status:draftFor(item).status as BulkStatus, remarks:draftFor(item).remarks.trim()||undefined })) }); }}
      onCancel={() => setBulkConfirmOpen(false)}
    />
    <ConfirmDialog
      open={pendingExceptionalDate !== null}
      title="Confirm exceptional attendance date"
      description={pendingExceptionalDate ? <>You selected <strong>{pendingExceptionalDate.date}</strong>, which is {pendingExceptionalDate.reason}. Do you want to open this date to mark exceptional attendance? This confirmation does not mark attendance by itself.</> : ""}
      confirmLabel="Continue"
      onConfirm={confirmExceptionalDate}
      onCancel={() => setPendingExceptionalDate(null)}
    />
    <ConfirmDialog
      open={pendingCorrection !== null}
      title="Confirm historical attendance correction"
      description={pendingCorrection ? <>This changes attendance for <strong>{pendingCorrection.item.full_name}</strong> on <strong>{date}</strong> to <strong>{statuses.find(status => status.value === pendingCorrection.draft.status)?.label ?? "the selected status"}</strong>. This action will be recorded in the audit history.</> : ""}
      confirmLabel="Confirm correction"
      pending={mark.isPending || update.isPending}
      onConfirm={() => { if (!canRead || !canUpdate) { setPendingCorrection(null); return; } if (pendingCorrection) submit(pendingCorrection.item, pendingCorrection.draft); }}
      onCancel={() => setPendingCorrection(null)}
    />
  </section>;
}
