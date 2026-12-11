import { Fragment, useEffect, useMemo, useRef, useState, type ChangeEvent, type FormEvent } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useDebouncedValue } from "../../../shared/hooks/useDebouncedValue";
import { notifyToast } from "../../../shared/notifications";
import { BarChart3, BookOpen, CalendarDays, Download, Eye, FileText, KeyRound, LayoutDashboard, LockKeyhole, Pencil, Plus, Search, Settings2, Shield, UserCheck, UserMinus, Users } from "lucide-react";
import { StaffDirectoryActionsMenu, type StaffDirectoryMenuItem } from "../components/StaffDirectoryActionsMenu";
import { StaffRoleAssignments } from "../components/StaffRoleAssignments";
import { StaffPermissionOverrides } from "../components/StaffPermissionOverrides";
import { TeacherAssignmentsPage } from "./TeacherAssignmentsPage";
import { StaffAcademicAssignmentsPanel } from "../components/StaffAcademicAssignmentsPanel";
import { StaffHistoryActivityPanel } from "../components/StaffHistoryActivityPanel";
import { StaffWorkloadPanel } from "../components/StaffWorkloadPanel";
import { StaffAttendanceWorkspace } from "../components/StaffAttendanceWorkspace";
import { StaffLeaveWorkspace } from "../components/StaffLeaveWorkspace";
import { StaffSubstitutionWorkspace } from "../components/StaffSubstitutionWorkspace";
import { StaffWorkloadReportWorkspace } from "../components/StaffWorkloadReportWorkspace";
import { StaffOperationalReportsWorkspace } from "../components/StaffOperationalReportsWorkspace";
import { StaffIDCardsWorkspace } from "../components/StaffIDCardsWorkspace";
import {
  useCreateSchoolStaffMutation, useDisableSchoolStaffMutation, useEnableSchoolStaffMutation,
  useResetSchoolStaffPasswordMutation, useSchoolStaffQuery, useSchoolStaffProfileQuery, useSchoolStaffDirectoryQuery, useSchoolStaffDirectorySummaryQuery, useUpdateSchoolStaffMutation,
  useStaffQualificationsQuery, useStaffCertificationsQuery, useStaffExperienceQuery,
  useCreateStaffQualificationMutation, useCreateStaffCertificationMutation, useCreateStaffExperienceMutation,
  useUpdateStaffQualificationMutation, useUpdateStaffCertificationMutation, useUpdateStaffExperienceMutation,
  useVerifyStaffQualificationMutation, useVerifyStaffCertificationMutation,
  schoolAdminQueryKeys,
} from "../queries";
import { getSchoolStaffDirectory, type StaffDirectoryFilters, type StaffRecord } from "../api";
import { ApiError } from "../../../lib/api";
import { Modal } from "../../../shared/components/Modal";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { DatePicker } from "../../../shared/components/DatePicker";
import { formatSchoolDateOnly, formatSchoolTimestamp, schoolDateValueForTimezone, schoolDateValueYearsAheadForTimezone } from "../../../shared/date/schoolDate";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { Select } from "../../../shared/components/Select";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import "./StaffManagementPage.css";
import "./StaffWorkspace.shared.css";
import "./StaffWorkspace.profile-shared.css";

type Action = "create" | "edit" | "reset" | "enable" | null;
type Props = { permissions: string[] };

function limitStaffRecordInput(event: ChangeEvent<HTMLInputElement | HTMLTextAreaElement>, max: number): void {
  const limited = Array.from(event.currentTarget.value).slice(0, max).join("");
  if (event.currentTarget.value !== limited) event.currentTarget.value = limited;
}

function isValidISODate(value: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const parsed = new Date(`${value}T00:00:00.000Z`);
  return Number.isFinite(parsed.getTime()) && parsed.toISOString().slice(0, 10) === value;
}

function isStaffRecordUnchanged(next: Record<string, unknown>, current: Record<string, unknown> | undefined): boolean {
  if (!current) return false;
  const normalize = (value: unknown) => value == null || value === "" ? null : value;
  return Object.entries(next).every(([key, value]) =>
    normalize(value) === normalize(current[key])
  );
}

function isValidStaffEmail(email: string): boolean {
  if (!email) return true;
  const characters = Array.from(email);
  if (characters.length < 5 || characters.length > 254 || (email.match(/@/g) ?? []).length !== 1 || /\s/u.test(email)) return false;
  const [localPart, domain] = email.split("@");
  if (!localPart || !domain || localPart.startsWith(".") || localPart.endsWith(".") || localPart.includes("..")) return false;
  if (!/^[\p{L}\p{N}!#$%&'*+/=?^_`{|}~.-]+$/u.test(localPart)) return false;
  const labels = domain.split(".");
  return labels.length >= 2 && labels.every(label =>
    label.length > 0 &&
    !label.startsWith("-") &&
    !label.endsWith("-") &&
    /^[\p{L}\p{N}-]+$/u.test(label)
  );
}

function staffCSVCell(value:unknown){
  const text=String(value??"");
  const safe=/^\s*[=+\-@]/.test(text)?"'"+text:text;
  return '"'+safe.replace(/"/g,'""')+'"';
}
async function exportStaffDirectoryCSV(rows:StaffRecord[], filters?:StaffDirectoryFilters, timeZone: string | null = null){
  let exportRows = rows;
  if (filters) {
    try {
      const pageSize=filters.limit;
      if(!Number.isSafeInteger(pageSize)||pageSize<1)throw new Error("Invalid staff export page size.");
      const first=await getSchoolStaffDirectory({...filters,offset:0});
      if(!Array.isArray(first.staff)||!Number.isSafeInteger(first.total)||first.total<0||
        first.limit!==pageSize||first.offset!==0||first.staff.length!==Math.min(pageSize,first.total)){
        throw new Error("The first staff directory page is incomplete.");
      }
      exportRows=[...first.staff];
      const seenIDs=new Set<number>();
      for(const item of exportRows){
        if(!Number.isSafeInteger(item.principal_id)||item.principal_id<=0||seenIDs.has(item.principal_id)){
          throw new Error("The staff directory contains a duplicate or invalid employee ID.");
        }
        seenIDs.add(item.principal_id);
      }
      for(let offset=pageSize;offset<first.total;offset+=pageSize){
        const page=await getSchoolStaffDirectory({...filters,offset});
        const expectedCount=Math.min(pageSize,first.total-offset);
        if(!Array.isArray(page.staff)||page.total!==first.total||page.limit!==pageSize||
          page.offset!==offset||page.staff.length!==expectedCount){
          throw new Error("A staff directory page is incomplete or inconsistent.");
        }
        for(const item of page.staff){
          if(!Number.isSafeInteger(item.principal_id)||item.principal_id<=0||seenIDs.has(item.principal_id)){
            throw new Error("The staff directory contains a duplicate or invalid employee ID.");
          }
          seenIDs.add(item.principal_id);exportRows.push(item);
        }
      }
      if(exportRows.length!==first.total)throw new Error("The staff directory export is incomplete.");
    } catch {
      throw new Error("Unable to prepare the complete filtered staff export. No partial CSV was created; please try again.");
    }
  }
  const headers=["Employee Code","Name","Staff Type","Designation","Employment Status","Login Account","Profile Status"];
  const lines=[headers,...exportRows.map(item=>[
    item.employee_code,item.full_name||item.username,item.staff_type==="teaching"?"Teaching":item.staff_type==="non_teaching"?"Non-teaching":"Unclassified",item.designation,item.employment_status,
    item.status==="active"?"Enabled":"Disabled",item.profile_complete===true?"Complete":"Incomplete",
  ])].map(row=>row.map(staffCSVCell).join(",")).join("\r\n");
  const blob=new Blob(["\uFEFF",lines],{type:"text/csv;charset=utf-8"});
  const url=URL.createObjectURL(blob);
  const link=document.createElement("a");
  link.href=url;
  link.download="staff-directory-"+(timeZone ? schoolDateValueForTimezone(timeZone) : "date-unresolved")+".csv";
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(()=>URL.revokeObjectURL(url),1000);
}

export function StaffManagementPage({ permissions }: Props) {
  const queryClient = useQueryClient();
  const { timeZone } = useSchoolTimezone();
  const canCreate = permissions.includes("users.create");
  const canUpdate = permissions.includes("users.update");
  const canDisable = permissions.includes("users.disable");
  const canReset = permissions.includes("users.password_reset");
  const canReadRoles = permissions.includes("roles.read");
  const canAssignRoles = permissions.includes("roles.assign");
  const canManageOverrides = permissions.includes("permissions.override");
  const canReadStaff = permissions.includes("users.read");
  const canReadOperationalReports = canReadStaff ||
    permissions.includes("staff.attendance.read") ||
    permissions.includes("staff.leave.read") ||
    permissions.includes("teacher_assignments.read") ||
    permissions.includes("class_incharge_assignments.read");
  const hasLeaveWorkspace = permissions.includes("staff.leave.read");
  const hasHolidayWorkspace = permissions.includes("staff.holidays.read") || permissions.includes("staff.holidays.manage");
  const hasLeaveOrHolidayWorkspace = hasLeaveWorkspace || hasHolidayWorkspace;
  const hasSubstitutionWorkspace = permissions.includes("staff.substitutions.read") || (canReadStaff && permissions.includes("staff.substitutions.manage"));
  const hasNonWorkloadStaffAccess = canReadStaff || canCreate ||
    permissions.includes("staff.attendance.read") || hasLeaveOrHolidayWorkspace || hasSubstitutionWorkspace ||
    permissions.includes("teacher_assignments.read") || permissions.includes("class_incharge_assignments.read");
  const workloadOnlyView = !hasNonWorkloadStaffAccess && permissions.includes("timetable.read");
  const initialTab: "overview" | "directory" | "reports" | "assignments" | "attendance" | "leave" | "holidays" | "substitutions" | "workloadReport" | "idCards" =
    canReadStaff || canCreate ? "overview" :
    permissions.includes("staff.attendance.read") ? "attendance" :
    hasLeaveWorkspace ? "leave" :
    hasHolidayWorkspace ? "holidays" :
    hasSubstitutionWorkspace ? "substitutions" :
    (permissions.includes("teacher_assignments.read") || permissions.includes("class_incharge_assignments.read")) ? "assignments" :
    permissions.includes("timetable.read") ? "workloadReport" : "overview";
  const create = useCreateSchoolStaffMutation();
  const update = useUpdateSchoolStaffMutation();
  const disable = useDisableSchoolStaffMutation();
  const enable = useEnableSchoolStaffMutation();
  const reset = useResetSchoolStaffPasswordMutation();
  const [activeTab, setActiveTab] = useState<"overview" | "directory" | "reports" | "assignments" | "attendance" | "leave" | "holidays" | "substitutions" | "workloadReport" | "idCards">(initialTab);
  const [substitutionStaffSearch, setSubstitutionStaffSearch] = useState("");
  const debouncedSubstitutionStaffSearch = useDebouncedValue(substitutionStaffSearch.trim());
  const needsFullStaffList = ["reports", "idCards"].includes(activeTab) ||
    (activeTab === "leave" && permissions.includes("staff.leave.manage_requests"));
  const query = useSchoolStaffQuery(canReadStaff && needsFullStaffList);
  const summaryQuery = useSchoolStaffDirectorySummaryQuery(canReadStaff && activeTab === "overview");
  const activeTabAllowed =
    (activeTab === "overview" && (canReadStaff || canCreate)) ||
    (activeTab === "directory" && canReadStaff) ||
    (activeTab === "reports" && canReadOperationalReports) ||
    (activeTab === "idCards" && canReadStaff) ||
    (activeTab === "assignments" && (permissions.includes("teacher_assignments.read") || permissions.includes("class_incharge_assignments.read"))) ||
    (activeTab === "attendance" && permissions.includes("staff.attendance.read")) ||
    (activeTab === "leave" && hasLeaveWorkspace) ||
    (activeTab === "holidays" && hasHolidayWorkspace) ||
    (activeTab === "substitutions" && hasSubstitutionWorkspace) ||
    (activeTab === "workloadReport" && permissions.includes("timetable.read"));
  useEffect(() => {
    if (!activeTabAllowed) setActiveTab(initialTab);
  }, [activeTabAllowed, initialTab]);
  const [search, setSearch] = useState("");
  const debouncedSearch = useDebouncedValue(search.trim());
  const [staffTypeFilter, setStaffTypeFilter] = useState("all");
  const [employmentFilter, setEmploymentFilter] = useState("all");
  const [accountFilter, setAccountFilter] = useState("all");
  const [profileFilter, setProfileFilter] = useState("all");
  const [showAdvancedDirectoryFilters, setShowAdvancedDirectoryFilters] = useState(false);
  const advancedDirectoryFilterCount = Number(staffTypeFilter !== "all") + Number(employmentFilter !== "all") + Number(accountFilter !== "all") + Number(profileFilter !== "all");
  const [directoryPageIndex, setDirectoryPageIndex] = useState(0);
  const [directoryExporting,setDirectoryExporting]=useState(false);
  const directoryFilters: StaffDirectoryFilters = {
    search: activeTab === "substitutions" ? debouncedSubstitutionStaffSearch : debouncedSearch,
    staffType: activeTab === "substitutions" ? "" : staffTypeFilter === "all" ? "" : staffTypeFilter,
    employmentStatus: activeTab === "substitutions" ? "" : employmentFilter === "all" ? "" : employmentFilter,
    accountStatus: activeTab === "substitutions" ? "" : accountFilter === "all" ? "" : accountFilter,
    profileStatus: activeTab === "substitutions" ? "" : profileFilter === "all" ? "" : profileFilter,
    limit: 50,
    offset: activeTab === "substitutions" ? 0 : directoryPageIndex * 50,
  };
  const directoryQuery = useSchoolStaffDirectoryQuery(canReadStaff && (activeTab === "directory" || activeTab === "substitutions"), directoryFilters);
  useEffect(() => { setDirectoryPageIndex(0); }, [staffTypeFilter, employmentFilter, accountFilter, profileFilter]);
  useEffect(() => {
    if (activeTab !== "directory") return;
    const total = directoryQuery.data?.total;
    if (total === undefined) return;
    const lastPageIndex = Math.max(0, Math.ceil(total / 50) - 1);
    if (directoryPageIndex > lastPageIndex) setDirectoryPageIndex(lastPageIndex);
  }, [activeTab, directoryQuery.data?.total, directoryPageIndex]);
  const [action, setAction] = useState<Action>(null);
  const [selected, setSelected] = useState<StaffRecord | null>(null);
  const [editSelection, setEditSelection] = useState<StaffRecord | null>(null);
  const editDetailQuery = useSchoolStaffProfileQuery(editSelection?.principal_id ?? 0, action === "edit" && Boolean(editSelection));
  const actionStaff = action === "edit" ? editDetailQuery.data?.staff ?? null : selected;
  useEffect(() => {
    if (action !== "edit" || !editDetailQuery.data?.staff) return;
    const detail = editDetailQuery.data.staff;
    setSelected(detail);
    setJoiningDate(detail.joining_date ? detail.joining_date.slice(0, 10) : "");
    setEmploymentEndDate(detail.employment_end_date ? detail.employment_end_date.slice(0, 10) : "");
    setEmploymentEndReason(detail.employment_end_reason === "relieved" || detail.employment_end_reason === "terminated" ? detail.employment_end_reason : "");
    setEmploymentStatus(detail.employment_status === "inactive" ? "inactive" : "active");
    setStaffType(detail.staff_type === "teaching" || detail.staff_type === "non_teaching" ? detail.staff_type : "");
  }, [action, editDetailQuery.data]);
  const [profileSelection, setProfileSelection] = useState<StaffRecord | null>(null);
  const profileDetailQuery = useSchoolStaffProfileQuery(profileSelection?.principal_id ?? 0, Boolean(profileSelection));
  const profileFor = profileDetailQuery.data?.staff ?? null;
  const [profileTab, setProfileTab] = useState<"Overview" | "Personal Details" | "Employment" | "Qualifications & Experience" | "Documents" | "Academic Assignments" | "Account & Access" | "History & Activity" | "Workload & Timetable">("Overview");
  const staffRecordID = profileFor?.principal_id ?? 0;
  const staffRecordsEnabled = Boolean(profileFor) && profileTab === "Qualifications & Experience";
  const qualificationsQuery = useStaffQualificationsQuery(staffRecordID, staffRecordsEnabled);
  const certificationsQuery = useStaffCertificationsQuery(staffRecordID, staffRecordsEnabled);
  const experienceQuery = useStaffExperienceQuery(staffRecordID, staffRecordsEnabled);
  const createQualification = useCreateStaffQualificationMutation(staffRecordID);
  const createCertification = useCreateStaffCertificationMutation(staffRecordID);
  const createExperience = useCreateStaffExperienceMutation(staffRecordID);
  const updateQualification = useUpdateStaffQualificationMutation(staffRecordID);
  const updateCertification = useUpdateStaffCertificationMutation(staffRecordID);
  const updateExperience = useUpdateStaffExperienceMutation(staffRecordID);
  const verifyQualification = useVerifyStaffQualificationMutation(staffRecordID);
  const verifyCertification = useVerifyStaffCertificationMutation(staffRecordID);
  const canVerifyCredentials = permissions.includes("staff.credentials.verify");
  const [credentialDecision, setCredentialDecision] = useState<{kind:"qualification"|"certification";recordID:number}|null>(null);
  const [credentialDecisionNote, setCredentialDecisionNote] = useState("");
  const [editingRecordID, setEditingRecordID] = useState<number | null>(null);
  const editingQualification = qualificationsQuery.data?.qualifications.find(item => item.id === editingRecordID);
  const editingCertification = certificationsQuery.data?.certifications.find(item => item.id === editingRecordID);
  const editingExperience = experienceQuery.data?.experience.find(item => item.id === editingRecordID);
  const [recordFormKind, setRecordFormKind] = useState<"qualification" | "certification" | "experience" | null>(null);
  const [recordError, setRecordError] = useState("");
  const [recordFieldErrors, setRecordFieldErrors] = useState<Record<string, string>>({});
  const recordSubmitInFlight = useRef(false);
  const recordFormRef = useRef<HTMLFormElement>(null);
  const [certificationIssueDate, setCertificationIssueDate] = useState("");
  const [certificationExpiryDate, setCertificationExpiryDate] = useState("");
  const [experienceStartDate, setExperienceStartDate] = useState("");
  const [experienceEndDate, setExperienceEndDate] = useState("");
  useEffect(() => {
    if (!recordFormKind) return;
    const form = recordFormRef.current;
    if (!form) return;

    const firstField = form.querySelector<HTMLElement>(
      'input:not([type="hidden"]), select, textarea, button:not([type="button"])',
    );
    const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    form.scrollIntoView({ behavior: reduceMotion ? "auto" : "smooth", block: "nearest" });
    const focusTimer = window.setTimeout(() => firstField?.focus({ preventScroll: true }), reduceMotion ? 0 : 250);
    return () => window.clearTimeout(focusTimer);
  }, [recordFormKind]);
  const [feedback, setFeedback] = useState<{ kind: "success" | "error"; message: string } | null>(null);
  const [showPassword, setShowPassword] = useState(false);
  const [createStep, setCreateStep] = useState(1);
  const wizardFormRef = useRef<HTMLFormElement>(null);
  const accountSubmitInFlight = useRef(false);
  const [createReview, setCreateReview] = useState<{fullName:string;employeeCode:string;mobileNumber:string;email:string;designation:string;staffType:string;joiningDate:string;username:string} | null>(null);
  const [credentialHandoff, setCredentialHandoff] = useState<{ fullName: string; username: string; password: string } | null>(null);
  const [joiningDate, setJoiningDate] = useState("");
  const [employmentEndDate, setEmploymentEndDate] = useState("");
  const [employmentEndReason, setEmploymentEndReason] = useState<"relieved" | "terminated" | "">("");
  const [employmentEndConfirmOpen, setEmploymentEndConfirmOpen] = useState(false);
  const employmentEndConfirmedRef = useRef(false);
  const [employmentStatus, setEmploymentStatus] = useState<"active" | "inactive">("active");
  const [staffType, setStaffType] = useState<"teaching" | "non_teaching" | "">("");
  const [fieldErrors, setFieldErrors] = useState<Record<string, string>>({});
  const [rolesForPrincipal, setRolesForPrincipal] = useState<number | null>(null);
  const [overridesForPrincipal, setOverridesForPrincipal] = useState<number | null>(null);
  const [staffToDisable, setStaffToDisable] = useState<StaffRecord | null>(null);
  const [disableError, setDisableError] = useState("");
  const disableInFlight = useRef(false);

  const staff = canReadStaff ? (activeTab === "substitutions" ? directoryQuery.data?.staff ?? [] : query.data?.staff ?? []) : [];
  const filtered = useMemo(() => {
    if (typeof directoryQuery.data?.total === "number") return directoryQuery.data.staff;
    const term = debouncedSearch.trim().toLowerCase();
    return staff.filter(item => {
      const matchesSearch = !term || [item.username, item.full_name, item.employee_code, item.designation, item.mobile_number, item.status, item.employment_status].some(value => value?.toLowerCase().includes(term));
      const matchesEmployment = employmentFilter === "all" || item.employment_status === employmentFilter;
      const matchesAccount = accountFilter === "all" ||
        (accountFilter === "enabled" ? item.status === "active" : item.status !== "active");
      const matchesProfile = profileFilter === "all" ||
        (profileFilter === "complete" ? item.profile_complete === true : item.profile_complete !== true);
      return matchesSearch && matchesEmployment && matchesAccount && matchesProfile;
    });
  }, [directoryQuery.data, staff, debouncedSearch, employmentFilter, accountFilter, profileFilter]);
  const serverDirectory = typeof directoryQuery.data?.total === "number";
  const runDirectoryExport=async(rows:StaffRecord[],filters?:StaffDirectoryFilters)=>{
    if(directoryExporting)return;
    setDirectoryExporting(true);
    try{
      await exportStaffDirectoryCSV(rows,filters,timeZone);
      notifyToast("success",filters?"Filtered staff directory exported.":"Staff report exported.");
    }catch(error){
      notifyToast("error",error instanceof Error?error.message:"Unable to export staff directory.");
    }finally{setDirectoryExporting(false);}
  };
  const directoryTotal = directoryQuery.data?.total ?? filtered.length;

  function closeProfile() {
    const principalID = profileSelection?.principal_id;
    if (principalID) {
      // Staff records and audit events are employee-specific; do not retain them in
      // the shared query cache after the profile is closed.
      queryClient.removeQueries({ queryKey: [...schoolAdminQueryKeys.staff(), principalID] });
      queryClient.removeQueries({ queryKey: [...schoolAdminQueryKeys.staff(), "profile", principalID] });
      queryClient.removeQueries({ queryKey: ["school-admin", "staff-roles", principalID] });
      queryClient.removeQueries({ queryKey: ["school-admin", "staff-overrides", principalID] });
      queryClient.removeQueries({ queryKey: ["staff-audit-events", principalID] });
    }
    setProfileSelection(null);
    setRecordFormKind(null);
    setEditingRecordID(null);
    setRecordError("");
    setRecordFieldErrors({});
    setCertificationIssueDate("");
    setCertificationExpiryDate("");
    setExperienceStartDate("");
    setExperienceEndDate("");
    setCredentialDecision(null);
    setCredentialDecisionNote("");
  }
  function closeStandaloneRoleAssignments() {
    if (rolesForPrincipal !== null) {
      queryClient.removeQueries({ queryKey: ["school-admin", "staff-roles", rolesForPrincipal] });
    }
    setRolesForPrincipal(null);
  }
  function closeStandalonePermissionOverrides() {
    if (overridesForPrincipal !== null) {
      queryClient.removeQueries({ queryKey: ["school-admin", "staff-overrides", overridesForPrincipal] });
    }
    setOverridesForPrincipal(null);
  }
  function openProfile(item: StaffRecord) { setProfileSelection(item); setProfileTab("Overview"); setRecordFormKind(null); setEditingRecordID(null); setRecordError(""); setRecordFieldErrors({}); setCertificationIssueDate(""); setCertificationExpiryDate(""); setExperienceStartDate(""); setExperienceEndDate(""); }
  function openAction(next: Action, item: StaffRecord | null = null) {
    if (next !== "create" && item?.protected_school_admin) return;
    setSelected(item);
    setEditSelection(next === "edit" ? item : null);
    setAction(next);
    setJoiningDate(item?.joining_date ? item.joining_date.slice(0, 10) : "");
    setEmploymentEndDate(item?.employment_end_date ? item.employment_end_date.slice(0, 10) : "");
    setEmploymentEndReason(item?.employment_end_reason === "relieved" || item?.employment_end_reason === "terminated" ? item.employment_end_reason : "");
    setEmploymentStatus(item?.employment_status === "inactive" ? "inactive" : "active");
    setStaffType(item?.staff_type === "teaching" || item?.staff_type === "non_teaching" ? item.staff_type : "");
    setShowPassword(false);
    setCreateStep(1);
    setCreateReview(null);
    setFieldErrors({});
    setFeedback(null);
  }
  function closeAction() {
    if (editSelection) queryClient.removeQueries({ queryKey: [...schoolAdminQueryKeys.staff(), "profile", editSelection.principal_id] });
    setAction(null);
    setEditSelection(null);
    setSelected(null);
    setJoiningDate("");
    setEmploymentEndDate("");
    setEmploymentEndReason("");
    employmentEndConfirmedRef.current = false;
    setEmploymentEndConfirmOpen(false);
    setEmploymentStatus("active");
    setStaffType("");
    setShowPassword(false);
    setFieldErrors({});
    setCreateStep(1);
  }
  const actionAllowed = action === "create" ? canCreate
    : action === "edit" || action === "enable" ? canUpdate && canReadStaff && !selected?.protected_school_admin
    : action === "reset" ? canReset && canReadStaff && !selected?.protected_school_admin : true;
  useEffect(() => {
    if (action && !actionAllowed) closeAction();
    if (staffToDisable && (!canDisable || !canReadStaff)) {
      setStaffToDisable(null);
      setDisableError("");
    }
    if (!canUpdate) {
      setRecordFormKind(null);
      setEditingRecordID(null);
    }
    if (!canReadStaff) {
      closeProfile();
      closeStandaloneRoleAssignments();
      closeStandalonePermissionOverrides();
    }
    if (!canReadRoles) closeStandaloneRoleAssignments();
    if (!canManageOverrides) closeStandalonePermissionOverrides();
    if (!canCreate && !canReset) setCredentialHandoff(null);
  }, [action, actionAllowed, staffToDisable, canDisable, canUpdate, canReadStaff, canReadRoles, canManageOverrides, canCreate, canReset]);
  function advanceCreateStep(form: HTMLFormElement) {
    if (action !== "create" || createStep >= 4) return;
    const values = new FormData(form);
    const value = (key: string) => String(values.get(key) ?? "").trim();
    const username = value("username");
    const password = value("password");
    const fullName = value("full_name");
    const employeeCode = value("employee_code");
    const designation = value("designation");
    const mobileNumber = value("mobile_number");
    const email = value("email");
    const joiningDate = value("joining_date");
    const selectedStaffType = value("staff_type");
    const stepErrors: Record<string, string> = {};
    if (createStep === 1) {
      if (selectedStaffType !== "teaching" && selectedStaffType !== "non_teaching") stepErrors.staff_type = "Choose Teaching or Non-teaching staff.";
      if (!fullName || Array.from(fullName).length > 160) stepErrors.full_name = "Enter the employee full name (up to 160 characters).";
      if (!/^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$/.test(employeeCode)) stepErrors.employee_code = "Use 1–32 letters, numbers, dots, underscores or hyphens.";
      if (!/^\+?[0-9]{10,15}$/.test(mobileNumber)) stepErrors.mobile_number = "Enter one mobile number with 10–15 digits.";
      if (!isValidStaffEmail(email)) stepErrors.email = "Enter a valid email address.";
    }
    if (createStep === 2) {
      if (!designation || Array.from(designation).length > 100) stepErrors.designation = "Enter a designation (up to 100 characters).";
      if (joiningDate && Boolean(timeZone) && joiningDate > schoolDateValueYearsAheadForTimezone(1, timeZone!)) stepErrors.joining_date = "Joining date cannot be more than one year ahead.";
    }
    if (createStep === 3) {
      if (!/^[a-z0-9][a-z0-9._-]{2,31}$/.test(username)) stepErrors.username = "Use 3–32 lowercase letters, numbers, dots, underscores or hyphens; start with a letter or number.";
      if (password.length < 12) stepErrors.password = "Password must contain at least 12 characters.";
    }
    setFieldErrors(stepErrors);
    if (Object.keys(stepErrors).length) return;
    if (createStep === 3) setCreateReview({fullName,employeeCode,mobileNumber,email,designation,staffType:selectedStaffType,joiningDate,username});
    setCreateStep(step => step + 1);
  }
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (accountSubmitInFlight.current) return;
    if (!actionAllowed) { closeAction(); setFeedback({ kind: "error", message: "Your permission to perform this staff account action is no longer available." }); return; }
    const form = new FormData(event.currentTarget);
    if (action === "create" && createStep < 4) { advanceCreateStep(event.currentTarget); return; }
    const nextErrors: Record<string, string> = {};
    const username = action === "edit" ? (selected?.username ?? "") : String(form.get("username") ?? "").trim();
    const password = String(form.get("password") ?? "");
    const fullName = String(form.get("full_name") ?? "").trim();
    const employeeCode = String(form.get("employee_code") ?? "").trim();
    const designation = String(form.get("designation") ?? "").trim();
    const mobileNumber = String(form.get("mobile_number") ?? "").trim();
    const email = String(form.get("email") ?? "").trim();
    const joiningDate = String(form.get("joining_date") ?? "").trim();
    const employmentEndDate = String(form.get("employment_end_date") ?? "").trim();
    const employmentEndReason = String(form.get("employment_end_reason") ?? "").trim();
    const employmentStatus = String(form.get("employment_status") ?? "active");
    const selectedStaffType = String(form.get("staff_type") ?? "");
    if ((action === "create" || action === "edit") && !/^[a-z0-9][a-z0-9._-]{2,31}$/.test(username)) nextErrors.username = "Use 3–32 lowercase letters, numbers, dots, underscores or hyphens; start with a letter or number.";
    if (action === "create" || action === "edit") {
      if (selectedStaffType !== "teaching" && selectedStaffType !== "non_teaching") nextErrors.staff_type = "Choose Teaching or Non-teaching staff.";
      if (!fullName || Array.from(fullName).length > 160) nextErrors.full_name = "Enter the employee's full name (up to 160 characters).";
      if (!/^[A-Za-z0-9][A-Za-z0-9._-]{0,31}$/.test(employeeCode)) nextErrors.employee_code = "Use 1–32 letters, numbers, dots, underscores or hyphens.";
      if (!designation || Array.from(designation).length > 100) nextErrors.designation = "Enter a designation (up to 100 characters).";
      if (!/^\+?[0-9]{10,15}$/.test(mobileNumber)) nextErrors.mobile_number = "Enter one mobile number with 10–15 digits; an international + prefix is allowed.";
      if (!isValidStaffEmail(email)) nextErrors.email = "Enter a valid email address.";
      if (joiningDate && Boolean(timeZone) && joiningDate > schoolDateValueYearsAheadForTimezone(1, timeZone!)) nextErrors.joining_date = "Joining date cannot be more than one year ahead.";
      if (employmentEndDate && joiningDate && employmentEndDate < joiningDate) nextErrors.employment_end_date = "Employment end date cannot be before joining date.";
      if (employmentEndDate && employmentEndReason !== "relieved" && employmentEndReason !== "terminated") nextErrors.employment_end_reason = "Choose Relieved or Terminated.";
      if (!employmentEndDate && employmentEndReason) nextErrors.employment_end_reason = "Select an employment end date first.";
      if (employmentStatus !== "active" && employmentStatus !== "inactive") nextErrors.employment_status = "Choose Active or Inactive.";
    }
    if (action !== "edit" && password.length < 12) nextErrors.password = "Password must contain at least 12 characters.";
    setFieldErrors(nextErrors);
    if (Object.keys(nextErrors).length) return;
    if (action === "edit" && selected) {
      const unchanged =
        fullName === (selected.full_name ?? "").trim() &&
        employeeCode === (selected.employee_code ?? "").trim() &&
        designation === (selected.designation ?? "").trim() &&
        selectedStaffType === (selected.staff_type ?? "") &&
        mobileNumber === (selected.mobile_number ?? "").trim() &&
        email === (selected.email ?? "").trim() &&
        joiningDate === (selected.joining_date ?? "").slice(0, 10) &&
        employmentStatus === (selected.employment_status ?? "active") &&
        employmentEndDate === (selected.employment_end_date ?? "").slice(0, 10) &&
        employmentEndReason === (selected.employment_end_reason ?? "");
      if (unchanged) {
        notifyToast("info", "No changes to save.");
        return;
      }
      const previousEndDate = (selected.employment_end_date ?? "").slice(0, 10);
      if (employmentEndDate !== previousEndDate && (employmentEndDate || previousEndDate) && !employmentEndConfirmedRef.current) {
        setEmploymentEndConfirmOpen(true);
        return;
      }
    }
    employmentEndConfirmedRef.current = false;
    setFeedback(null);
    accountSubmitInFlight.current = true;
    try {
      if (action === "create") {
        await create.mutateAsync({ username, initial_password: password, full_name: fullName, employee_code: employeeCode, designation, staff_type: selectedStaffType as "teaching" | "non_teaching", mobile_number: mobileNumber, email, joining_date: joiningDate || undefined });
        setCredentialHandoff({ fullName, username, password });
        notifyToast("success", "Employee profile and staff login created. Review the one-time credential handoff.");
        setFeedback(null);
      } else if (action === "edit" && selected) {
        await update.mutateAsync({ principalID: selected.principal_id, username, full_name: fullName, employee_code: employeeCode, designation, staff_type: selectedStaffType as "teaching" | "non_teaching", mobile_number: mobileNumber, email, joining_date: joiningDate || undefined, employment_status: employmentStatus as "active" | "inactive", employment_end_date: employmentEndDate || undefined, employment_end_reason: employmentEndReason as "relieved" | "terminated" | "" });
        notifyToast("success", "Employee profile and login details updated.");
        setFeedback(null);
      } else if (action === "reset" && selected) {
        await reset.mutateAsync({ principalID: selected.principal_id, newPassword: password });
        setCredentialHandoff({ fullName: selected.full_name || selected.username, username: selected.username, password });
        notifyToast("success", "Password reset. The staff member must change it at next sign-in.");
        setFeedback(null);
      } else if (action === "enable" && selected) {
        await enable.mutateAsync({ principalID: selected.principal_id, temporaryPassword: password });
        notifyToast("success", "Staff account enabled. A password change is required at next sign-in.");
        setFeedback(null);
      }
      closeAction();
    } catch (error) {
      const message = error instanceof Error ? error.message : "The request could not be completed.";
      const mapped: Record<string, string> = {};
      if (error instanceof ApiError) {
        for (const key of ["username", "initial_password", "full_name", "employee_code", "designation", "staff_type", "mobile_number", "email", "joining_date", "employment_status"]) {
          if (error.fieldErrors[key]) mapped[key === "initial_password" ? "password" : key] = error.fieldErrors[key];
        }
      }
      const normalizedMessage = message.toLowerCase();
      if (normalizedMessage.includes("employee code")) {
        mapped.employee_code = "This employee code is already used in this school.";
      }
      if (normalizedMessage.includes("username is already in use")) {
        mapped.username = "This username is already in use.";
      }
      if (normalizedMessage.includes("password has appeared in known data breaches")) {
        mapped.password = "This password has appeared in known data breaches. Choose a different password.";
      } else if (normalizedMessage.includes("initial password must meet the password policy")) {
        mapped.password = "Initial password does not meet the password policy. Choose a stronger password.";
      } else if (normalizedMessage.includes("password safety verification is temporarily unavailable")) {
        mapped.password = "Password safety verification is temporarily unavailable. Try again shortly.";
      }
      if (Object.keys(mapped).length) {
        setFieldErrors(current => ({ ...current, ...mapped }));
        if (action === "create") {
          const firstStepOneField = ["full_name", "employee_code", "staff_type", "mobile_number", "email"];
          const stepTwoFields = ["designation", "joining_date"];
          const stepThreeFields = ["username", "password"];
          if (Object.keys(mapped).some(key => firstStepOneField.includes(key))) setCreateStep(1);
          else if (Object.keys(mapped).some(key => stepTwoFields.includes(key))) setCreateStep(2);
          else if (Object.keys(mapped).some(key => stepThreeFields.includes(key))) setCreateStep(3);
        }
        setFeedback(null);
      } else {
        setFeedback({ kind: "error", message });
      }
      notifyToast("error", message);
    } finally {
      accountSubmitInFlight.current = false;
    }
  }
  async function copyCredentialHandoff() {
    if (!credentialHandoff) return;
    try {
      if (!navigator.clipboard?.writeText) throw new Error("Clipboard access is unavailable.");
      await navigator.clipboard.writeText("School staff login\nName: " + credentialHandoff.fullName + "\nUsername: " + credentialHandoff.username + "\nTemporary password: " + credentialHandoff.password + "\nChange this password after your first sign-in.");
      setCredentialHandoff(null);
      notifyToast("success", "Credentials copied. Share them only through a verified channel.");
    } catch {
      notifyToast("error", "Clipboard access is unavailable. Use the password-reset flow if needed.");
    }
  }
  async function applyCredentialDecision(kind:"qualification"|"certification",recordID:number,status:"verified"|"rejected",note="") {
    if (!canVerifyCredentials || !profileFor) return;
    try {
      if (kind === "qualification") await verifyQualification.mutateAsync({recordID,status,note});
      else await verifyCertification.mutateAsync({recordID,status,note});
      setCredentialDecision(null);
      setCredentialDecisionNote("");
      notifyToast("success", status === "verified" ? "Credential marked as verified." : "Credential rejected with reason recorded.");
    } catch (error) {
      notifyToast("error", error instanceof Error ? error.message : "Unable to update credential verification.");
    }
  }
  async function submitCredentialDecision(event:FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!credentialDecision) return;
    const note = credentialDecisionNote.trim();
    if (!note) { notifyToast("error","Enter a reason before rejecting this credential."); return; }
    await applyCredentialDecision(credentialDecision.kind,credentialDecision.recordID,"rejected",note);
  }
  function clearRecordFieldError(field: string) {
    setRecordFieldErrors(current => {
      if (!current[field]) return current;
      const next = { ...current };
      delete next[field];
      return next;
    });
  }
  async function submitStaffRecord(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (recordSubmitInFlight.current) return;
    if (!canUpdate) { setRecordFormKind(null); setEditingRecordID(null); return; }
    if (!profileFor || !recordFormKind) return;
    const form = new FormData(event.currentTarget);
    const value = (key: string) => String(form.get(key) ?? "").trim();
    setRecordError("");
    const errors: Record<string, string> = {};
    const yearValue = value("completion_year");
    const scoreValue = value("score");
    const issueDate = value("issue_date");
    const expiryDate = value("expiry_date");
    const startDate = value("start_date");
    const endDate = value("end_date");
    const isCurrent = Boolean(form.get("is_current"));
    const requiredText = (key: string, label: string, max: number) => {
      const textValue = value(key);
      if (!textValue) errors[key] = `Enter ${label.toLowerCase()}.`;
      else if (Array.from(textValue).length > max) errors[key] = `${label} must be ${max} characters or fewer.`;
    };
    if (recordFormKind === "qualification") {
      requiredText("qualification_name", "Qualification name", 160);
      requiredText("institution", "Institution", 200);
      if (yearValue && (!/^\d{4}$/.test(yearValue) || Number(yearValue) < 1900 || Number(yearValue) > 2200)) errors.completion_year = "Enter a year between 1900 and 2200.";
      if (scoreValue && (!Number.isFinite(Number(scoreValue)) || Number(scoreValue) < 0 || Number(scoreValue) > 99999.999)) errors.score = "Enter a score from 0 to 99,999.999.";
      if (scoreValue && value("score_scale") === "percentage" && Number(scoreValue) > 100) errors.score = "Percentage cannot exceed 100.";
      if (Boolean(scoreValue) !== Boolean(value("score_scale"))) errors.score_scale = "Choose a score scale when a score is entered.";
      if (Array.from(value("specialization")).length > 160) errors.specialization = "Specialization must be 160 characters or fewer.";
      if (Array.from(value("board_university")).length > 200) errors.board_university = "Board / University must be 200 characters or fewer.";
      if (Array.from(value("credential_reference")).length > 120) errors.credential_reference = "Credential reference must be 120 characters or fewer.";
    } else if (recordFormKind === "certification") {
      requiredText("certificate_name", "Certificate name", 180);
      requiredText("issuing_organization", "Issuing organization", 200);
      if (Array.from(value("credential_id")).length > 120) errors.credential_id = "Credential ID must be 120 characters or fewer.";
      if (issueDate && !isValidISODate(issueDate)) errors.issue_date = "Enter a real calendar issue date.";
      if (expiryDate && !isValidISODate(expiryDate)) errors.expiry_date = "Enter a real calendar expiry date.";
      if (issueDate && expiryDate && expiryDate < issueDate) errors.expiry_date = "Expiry date cannot be before the issue date.";
    } else {
      requiredText("employer_name", "Employer name", 200);
      requiredText("record_designation", "Designation", 120);
      if (!isValidISODate(startDate)) errors.start_date = "Enter a real calendar start date.";
      if (isCurrent && endDate) errors.end_date = "A current role cannot have an end date.";
      else if (endDate && (!isValidISODate(endDate) || endDate < startDate)) errors.end_date = "End date must be a real calendar date on or after the start date.";
      if (Array.from(value("description")).length > 2000) errors.description = "Description must be 2,000 characters or fewer.";
    }
    setRecordFieldErrors(errors);
    if (Object.keys(errors).length) return;
    recordSubmitInFlight.current = true;
    try {
      if (recordFormKind === "qualification") {
        const year = value("completion_year");
        const score = value("score");
        const data = {
          qualification_type: value("qualification_type") as "school" | "diploma" | "undergraduate" | "postgraduate" | "doctorate" | "other",
          qualification_name: value("qualification_name"), specialization: value("specialization"),
          institution: value("institution"), board_university: value("board_university"),
          completion_year: year ? Number(year) : null, score: score ? Number(score) : null,
          score_scale: score ? value("score_scale") as "percentage" | "cgpa" | "gpa" | "marks" | "grade" : undefined,
          credential_reference: value("credential_reference"),
        };
        if (editingRecordID !== null) {
          if (isStaffRecordUnchanged(data, editingQualification as unknown as Record<string, unknown> | undefined)) {
            setRecordFormKind(null); setEditingRecordID(null); notifyToast("info", "No changes to save."); return;
          }
          await updateQualification.mutateAsync({ recordID: editingRecordID, data });
        } else await createQualification.mutateAsync(data);
      } else if (recordFormKind === "certification") {
        const data = {
          certificate_name: value("certificate_name"), issuing_organization: value("issuing_organization"),
          issue_date: value("issue_date"), expiry_date: value("expiry_date"), credential_id: value("credential_id"),
        };
        if (editingRecordID !== null) {
          if (isStaffRecordUnchanged(data, editingCertification as unknown as Record<string, unknown> | undefined)) {
            setRecordFormKind(null); setEditingRecordID(null); notifyToast("info", "No changes to save."); return;
          }
          await updateCertification.mutateAsync({ recordID: editingRecordID, data });
        } else await createCertification.mutateAsync(data);
      } else {
        const data = {
          employer_name: value("employer_name"), designation: value("record_designation"),
          employment_type: value("employment_type") as "permanent" | "contract" | "part_time" | "temporary" | "internship" | "other",
          start_date: value("start_date"), end_date: form.get("is_current") ? "" : value("end_date"),
          is_current: Boolean(form.get("is_current")), description: value("description"),
        };
        if (editingRecordID !== null) {
          if (isStaffRecordUnchanged(data, editingExperience as unknown as Record<string, unknown> | undefined)) {
            setRecordFormKind(null); setEditingRecordID(null); notifyToast("info", "No changes to save."); return;
          }
          await updateExperience.mutateAsync({ recordID: editingRecordID, data });
        } else await createExperience.mutateAsync(data);
      }
      setRecordFormKind(null);
      setEditingRecordID(null);
      notifyToast("success", editingRecordID !== null ? "Staff record updated." : "Staff record saved.");
    } catch (error) {
      const message = error instanceof Error ? error.message : "Unable to save this record. Your entered details are still available.";
      const fieldNames = new Set([
        "qualification_type", "qualification_name", "specialization", "institution", "board_university",
        "completion_year", "score", "score_scale", "credential_reference", "certificate_name",
        "issuing_organization", "issue_date", "expiry_date", "credential_id", "employer_name",
        "record_designation", "employment_type", "start_date", "end_date", "is_current", "description",
      ]);
      const mapped: Record<string, string> = {};
      if (error instanceof ApiError) {
        for (const [key, value] of Object.entries(error.fieldErrors)) {
          const field = key === "designation" ? "record_designation" : key;
          if (fieldNames.has(field)) mapped[field] = value;
        }
      }
      if (Object.keys(mapped).length > 0) {
        setRecordFieldErrors(mapped);
        setRecordError("");
      } else {
        setRecordError(message);
      }
    } finally {
      recordSubmitInFlight.current = false;
    }
  }
  function deactivate(item: StaffRecord) { if (item.protected_school_admin) return; setDisableError(""); setStaffToDisable(item); }
  async function confirmDeactivate() {
    if (!staffToDisable || disableInFlight.current || disable.isPending) return;
    if (!canDisable || !canReadStaff || staffToDisable.protected_school_admin) { setStaffToDisable(null); setDisableError(""); return; }
    const item = staffToDisable;
    disableInFlight.current = true;
    setDisableError("");
    setFeedback(null);
    try {
      await disable.mutateAsync(item.principal_id);
      setStaffToDisable(null);
      notifyToast("success", `${item.username} has been disabled and active sessions revoked.`);
      setFeedback(null);
    } catch (error) {
      setDisableError(error instanceof Error ? error.message : "Unable to disable this account. Please try again.");
    } finally {
      disableInFlight.current = false;
    }
  }

  const pending = create.isPending || update.isPending || reset.isPending || enable.isPending;
  const recordMutationPending = createQualification.isPending || createCertification.isPending || createExperience.isPending || updateQualification.isPending || updateCertification.isPending || updateExperience.isPending || verifyQualification.isPending || verifyCertification.isPending;
  const formTitle = action === "create" ? "Add employee" : action === "edit" ? "Edit employee profile" : action === "reset" ? "Reset staff password" : "Enable staff account";
  const passwordLabel = action === "create" ? "Initial password" : action === "reset" ? "New temporary password" : "Temporary password";

  return (
    <div className="content staff-management-page">
      <div className="heading staff-workspace-heading">
        <div><span className="eyebrow">PEOPLE & LEARNING</span><h1>{workloadOnlyView ? "My Workload" : "Staff Management"}</h1><p>{workloadOnlyView ? "Review your scheduled teaching periods and weekly workload." : "Manage your school's employees, access and academic responsibilities."}</p></div>
        {canCreate && <button className="primary staff-create-button" type="button" onClick={() => openAction("create")}><Plus size={16}/> Add staff</button>}
      </div>
      <nav className="staff-workspace-tabs" aria-label="Staff management sections">
        {(canReadStaff || canCreate) && <button type="button" className={activeTab === "overview" ? "active" : ""} aria-current={activeTab === "overview" ? "page" : undefined} onClick={() => setActiveTab("overview")}><LayoutDashboard size={16}/> Overview</button>}
        {canReadStaff && <button type="button" className={activeTab === "directory" ? "active" : ""} aria-current={activeTab === "directory" ? "page" : undefined} onClick={() => setActiveTab("directory")}><Search size={16}/> Staff Directory</button>}
        {(permissions.includes("teacher_assignments.read") || permissions.includes("class_incharge_assignments.read")) && <button type="button" className={activeTab === "assignments" ? "active" : ""} aria-current={activeTab === "assignments" ? "page" : undefined} onClick={() => setActiveTab("assignments")}><BookOpen size={16}/> Academic Assignments</button>}
        {permissions.includes("staff.attendance.read") && <button type="button" className={activeTab === "attendance" ? "active" : ""} aria-current={activeTab === "attendance" ? "page" : undefined} onClick={() => setActiveTab("attendance")}><CalendarDays size={16}/> Attendance</button>}
        {hasLeaveWorkspace && <button type="button" className={activeTab === "leave" ? "active" : ""} aria-current={activeTab === "leave" ? "page" : undefined} onClick={() => setActiveTab("leave")}><CalendarDays size={16}/> Leave</button>}
        {hasHolidayWorkspace && <button type="button" className={activeTab === "holidays" ? "active" : ""} aria-current={activeTab === "holidays" ? "page" : undefined} onClick={() => setActiveTab("holidays")}><CalendarDays size={16}/> Holidays</button>}
        {hasSubstitutionWorkspace && <button type="button" className={activeTab === "substitutions" ? "active" : ""} aria-current={activeTab === "substitutions" ? "page" : undefined} onClick={() => setActiveTab("substitutions")}><CalendarDays size={16}/> Substitutions</button>}
        {permissions.includes("timetable.read") && <button type="button" className={activeTab === "workloadReport" ? "active" : ""} aria-current={activeTab === "workloadReport" ? "page" : undefined} onClick={() => setActiveTab("workloadReport")}><BarChart3 size={16}/> {workloadOnlyView ? "My Workload" : "Workload Report"}</button>}
        
        {canReadOperationalReports && <button type="button" className={activeTab === "reports" ? "active" : ""} aria-current={activeTab === "reports" ? "page" : undefined} onClick={() => setActiveTab("reports")}><FileText size={16}/> Reports</button>}
        {permissions.includes("users.read") && <button type="button" className={activeTab === "idCards" ? "active" : ""} aria-current={activeTab === "idCards" ? "page" : undefined} onClick={() => setActiveTab("idCards")}><FileText size={16}/> ID Cards</button>}
      </nav>

      {feedback && (action === null || feedback.kind === "success") && <div className={`staff-feedback ${feedback.kind}`} role="status">{feedback.message}</div>}

      {action === "edit" && editSelection && editDetailQuery.isPending && <Modal open title="Loading employee details" description={`Retrieving the complete profile for ${editSelection.username}.`} onClose={closeAction}><p role="status">Loading employee details…</p></Modal>}
      {action === "edit" && editSelection && editDetailQuery.isError && <Modal open title="Unable to load employee details" description={`The profile for ${editSelection.username} could not be retrieved. No edit form was opened.`} onClose={closeAction}><p className="staff-feedback error" role="alert">{editDetailQuery.error instanceof Error ? editDetailQuery.error.message : "Unable to load employee details."}</p><div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={closeAction}>Close</button><button type="button" className="primary" onClick={() => void editDetailQuery.refetch()} disabled={editDetailQuery.isFetching}>{editDetailQuery.isFetching ? "Retrying…" : "Try again"}</button></div></Modal>}
      <Modal
        open={action !== null && actionAllowed && (action !== "edit" || editDetailQuery.isSuccess)}
        title={formTitle}
        description={actionStaff ? `Employee: ${actionStaff.full_name || actionStaff.username}. Login usernames must be unique across the platform.` : "Create the employee profile and login account together."}
        onClose={closeAction}
        closeDisabled={pending}
      >
        {feedback?.kind === "error" && <p className="staff-feedback error" role="alert">{feedback.message}</p>}
        {action === "create" && <div className="staff-wizard-progress" aria-label="Add staff progress">
          {["Staff Type & Identity", "Employment", "Login & Access", "Review"].map((step, index) => <div key={step} className={createStep === index + 1 ? "current" : createStep > index + 1 ? "complete" : ""} aria-current={createStep === index + 1 ? "step" : undefined}><span>{createStep > index + 1 ? "✓" : index + 1}</span><small>{step}</small></div>)}
        </div>}
        {action === "create" && createStep === 4 && <section className="staff-wizard-review"><h3>Review & create</h3><p>Check the details before creating this employee and login account.</p>
          <dl>{createReview && <><div><dt>Full name</dt><dd>{createReview.fullName}</dd></div><div><dt>Employee code</dt><dd>{createReview.employeeCode}</dd></div><div><dt>Mobile</dt><dd>{createReview.mobileNumber}</dd></div><div><dt>Email</dt><dd>{createReview.email || "Not provided"}</dd></div><div><dt>Designation</dt><dd>{createReview.designation}</dd></div><div><dt>Staff type</dt><dd>{createReview.staffType === "teaching" ? "Teaching" : "Non-teaching"}</dd></div><div><dt>Joining date</dt><dd>{createReview.joiningDate || "Not set"}</dd></div><div><dt>Login username</dt><dd>{createReview.username}</dd></div></>}</dl>
          <p>Temporary password change is required at first sign-in. After creation, you can explicitly copy credentials for a trusted handoff. Nothing is sent automatically.</p></section>}
        <form ref={wizardFormRef} onSubmit={submit} noValidate>
          {action === "create" && <label hidden={createStep !== 3}><FieldLabel label="Login username" required /><input name="username" placeholder="e.g. rahul.sharma" minLength={3} maxLength={32} pattern="[a-z0-9][a-z0-9._-]{2,31}" autoComplete="off" required aria-invalid={Boolean(fieldErrors.username)} aria-describedby={fieldErrors.username ? "staff-username-error" : "staff-username-help"} onChange={()=>setFieldErrors(current=>({...current,username:""}))}/><small id="staff-username-help">3–32 lowercase letters, numbers, dots, underscores or hyphens. Unique across the platform.</small>{fieldErrors.username && <small className="app-field-error" id="staff-username-error" role="alert">{fieldErrors.username}</small>}</label>}
          {action === "edit" && <label>Login username<input value={actionStaff?.username ?? ""} disabled/><small>Login identity is managed separately from employee details.</small></label>}
          {(action === "create" || action === "edit") && <>
            <label hidden={action === "create" && createStep !== 1}><FieldLabel label="Full name" required /><input name="full_name" placeholder="e.g. Rahul Sharma" defaultValue={actionStaff?.full_name ?? ""} required aria-invalid={Boolean(fieldErrors.full_name)} aria-describedby={fieldErrors.full_name ? "staff-full-name-error" : undefined} onChange={event => { limitStaffRecordInput(event, 160); setFieldErrors(current=>({...current,full_name:""})); }}/>{fieldErrors.full_name && <small className="app-field-error" id="staff-full-name-error" role="alert">{fieldErrors.full_name}</small>}</label>
            <label hidden={action === "create" && createStep !== 1}><FieldLabel label="Employee code" required /><input name="employee_code" placeholder="e.g. EMP-001" defaultValue={actionStaff?.employee_code ?? ""} maxLength={32} required aria-invalid={Boolean(fieldErrors.employee_code)} aria-describedby={fieldErrors.employee_code ? "staff-employee-code-error" : undefined} onChange={()=>setFieldErrors(current=>({...current,employee_code:""}))}/><small>Must be unique within this school.</small>{fieldErrors.employee_code && <small className="app-field-error" id="staff-employee-code-error" role="alert">{fieldErrors.employee_code}</small>}</label>
            <label hidden={action === "create" && createStep !== 1}><FieldLabel label="Staff type" required /><input type="hidden" name="staff_type" value={staffType}/><Select value={staffType} onChange={value => { setStaffType(value as "teaching" | "non_teaching" | ""); setFieldErrors(current => ({ ...current, staff_type: "" })); }} ariaLabel="Staff type" options={[{ value: "", label: "Choose staff type" }, { value: "teaching", label: "Teaching" }, { value: "non_teaching", label: "Non-teaching" }]} invalid={Boolean(fieldErrors.staff_type)} describedBy={fieldErrors.staff_type ? "staff-type-error" : undefined}/><small>{action === "create" ? "New Teaching employees receive the standard Teacher role automatically and require roles.assign. Non-teaching employees receive no default role; grant any additional access from Account & Access after creation." : "Changing Staff Type does not automatically change roles. Assign Teacher in Account & Access after changing to Teaching; revoke Teacher there before changing away from Teaching."}</small>{fieldErrors.staff_type && <small className="app-field-error" id="staff-type-error" role="alert">{fieldErrors.staff_type}</small>}</label>
            <label hidden={action === "create" && createStep !== 2}><FieldLabel label="Designation" required /><input name="designation" placeholder="e.g. Mathematics Teacher" defaultValue={actionStaff?.designation ?? ""} required aria-invalid={Boolean(fieldErrors.designation)} aria-describedby={fieldErrors.designation ? "staff-designation-error" : undefined} onChange={event => { limitStaffRecordInput(event, 100); setFieldErrors(current=>({...current,designation:""})); }}/>{fieldErrors.designation && <small className="app-field-error" id="staff-designation-error" role="alert">{fieldErrors.designation}</small>}</label>
            <label hidden={action === "create" && createStep !== 1}><FieldLabel label="Mobile number" required /><input name="mobile_number" type="tel" placeholder="e.g. 9876543210" defaultValue={actionStaff?.mobile_number ?? ""} maxLength={16} required aria-invalid={Boolean(fieldErrors.mobile_number)} aria-describedby={fieldErrors.mobile_number ? "staff-mobile-error" : undefined} onChange={()=>setFieldErrors(current=>({...current,mobile_number:""}))}/><small>Enter one contact number (10–15 digits).</small>{fieldErrors.mobile_number && <small className="app-field-error" id="staff-mobile-error" role="alert">{fieldErrors.mobile_number}</small>}</label>
            <label hidden={action === "create" && createStep !== 1}><FieldLabel label="Email address" /><input name="email" type="text" inputMode="email" autoComplete="email" placeholder="e.g. rahul@example.com" defaultValue={actionStaff?.email ?? ""} aria-invalid={Boolean(fieldErrors.email)} aria-describedby={fieldErrors.email ? "staff-email-error" : undefined} onChange={event => { limitStaffRecordInput(event, 254); setFieldErrors(current=>({...current,email:""})); }}/>{fieldErrors.email && <small className="app-field-error" id="staff-email-error" role="alert">{fieldErrors.email}</small>}</label>
            <div className="staff-employment-end-field" hidden={action === "create" && createStep !== 2}><FieldLabel label="Joining date" /><input type="hidden" name="joining_date" value={joiningDate}/><DatePicker value={joiningDate} max={timeZone ? schoolDateValueYearsAheadForTimezone(1, timeZone) : undefined} onChange={value => { setJoiningDate(value); setFieldErrors(current => ({ ...current, joining_date: "" })); }} ariaLabel="Joining date" placeholder="Select joining date" invalid={Boolean(fieldErrors.joining_date)} describedBy={fieldErrors.joining_date ? "staff-joining-date-error" : undefined}/>{fieldErrors.joining_date && <small className="app-field-error" id="staff-joining-date-error" role="alert">{fieldErrors.joining_date}</small>}</div>
            {action === "edit" && <div className="staff-employment-end-fields">
              <div className="staff-employment-end-field"><span className="staff-employment-end-label">Relieving / Termination date <small>(optional)</small></span><input type="hidden" name="employment_end_date" value={employmentEndDate}/><DatePicker value={employmentEndDate} min={joiningDate || undefined} onChange={value => { setEmploymentEndDate(value); if (!value) setEmploymentEndReason(""); setFieldErrors(current => ({ ...current, employment_end_date: "" })); }} ariaLabel="Employment end date" placeholder="Select final working date" invalid={Boolean(fieldErrors.employment_end_date)} describedBy={fieldErrors.employment_end_date ? "staff-employment-end-date-error" : undefined}/>{fieldErrors.employment_end_date && <small className="app-field-error" id="staff-employment-end-date-error" role="alert">{fieldErrors.employment_end_date}</small>}</div>
              <div className="staff-employment-end-field"><span className="staff-employment-end-label">Exit reason <small>(required when end date is set)</small></span><input type="hidden" name="employment_end_reason" value={employmentEndReason}/><Select value={employmentEndReason} onChange={value => { setEmploymentEndReason(value as "relieved" | "terminated" | ""); setFieldErrors(current => ({ ...current, employment_end_reason: "" })); }} ariaLabel="Employment end reason" options={[{value:"",label:"Select reason"},{value:"relieved",label:"Relieved"},{value:"terminated",label:"Terminated"}]} invalid={Boolean(fieldErrors.employment_end_reason)} describedBy={fieldErrors.employment_end_reason ? "staff-employment-end-reason-error" : undefined}/>{fieldErrors.employment_end_reason && <small className="app-field-error" id="staff-employment-end-reason-error" role="alert">{fieldErrors.employment_end_reason}</small>}<small className="staff-employment-end-help">Final working date is inclusive. Attendance and leave are blocked from the following day.</small></div>
            </div>}
            {action === "edit" && <div className="staff-employment-end-field"><span className="staff-employment-end-label">Employment status</span><input type="hidden" name="employment_status" value={employmentStatus}/><Select value={employmentStatus} onChange={value => { setEmploymentStatus(value as "active" | "inactive"); setFieldErrors(current => ({ ...current, employment_status: "" })); }} ariaLabel="Employment status" options={[{ value: "active", label: "Active" }, { value: "inactive", label: "Inactive" }]} invalid={Boolean(fieldErrors.employment_status)} describedBy={fieldErrors.employment_status ? "staff-employment-status-error" : undefined}/><small className="staff-employment-end-help">Inactive employees cannot sign in. Reactivating employment does not automatically enable a disabled login.</small>{fieldErrors.employment_status && <small className="app-field-error" id="staff-employment-status-error" role="alert">{fieldErrors.employment_status}</small>}</div>}
          </>}
          {action !== "edit" && <label hidden={action === "create" && createStep !== 3}><FieldLabel label={passwordLabel} required /><div className="staff-password-field"><input name="password" type={showPassword ? "text" : "password"} placeholder="Enter a strong password (12+ characters)" minLength={12} autoComplete="new-password" required aria-invalid={Boolean(fieldErrors.password)} aria-describedby={fieldErrors.password ? "staff-password-error" : "staff-password-help"} onChange={()=>setFieldErrors(current=>({...current,password:""}))}/><button type="button" onClick={() => setShowPassword(value => !value)} aria-label={showPassword ? "Hide password" : "Show password"}>{showPassword ? "Hide" : "Show"}</button></div><small id="staff-password-help">At least 12 characters. The server also checks password safety and compromised-password status.</small>{fieldErrors.password && <small className="app-field-error" id="staff-password-error" role="alert">{fieldErrors.password}</small>}</label>}
          <div className="app-modal-actions">
            {action === "create" ? <><button className="app-modal-cancel" type="button" onClick={closeAction} disabled={pending}>Cancel</button>{createStep > 1 && <button className="app-modal-cancel" type="button" onClick={() => {setFieldErrors({});setCreateStep(step => Math.max(1, step - 1));}} disabled={pending}>Back</button>}<button className="primary" type={action === "create" && createStep < 4 ? "button" : "submit"} disabled={pending} onPointerDown={event => { if (action === "create" && createStep < 4) event.stopPropagation(); }} onClick={event => { if (action === "create" && createStep < 4) { event.preventDefault(); if (wizardFormRef.current) advanceCreateStep(wizardFormRef.current); } }}>{pending ? "Creating…" : createStep === 4 ? "Create employee" : "Continue"}</button></>
              : <><button className="app-modal-cancel" type="button" onClick={closeAction} disabled={pending}>Cancel</button><button className="primary" type="submit" disabled={pending}>{pending ? "Saving…" : action === "reset" ? "Reset password" : action === "enable" ? "Enable account" : "Save changes"}</button></>}
          </div>
        </form>
      </Modal>

      <Modal open={credentialHandoff !== null && (canCreate || canReset)} title="Share staff login credentials" description="This one-time handoff is shown only after staff account creation or password reset succeeds. The password is not stored for later retrieval." onClose={() => setCredentialHandoff(null)}>
        {credentialHandoff && <section className="staff-credential-handoff"><p>Confirm the staff member's identity and use a trusted channel you have verified. Nothing is sent automatically.</p>
          <dl><div><dt>Staff member</dt><dd>{credentialHandoff.fullName}</dd></div><div><dt>Login username</dt><dd>{credentialHandoff.username}</dd></div><div><dt>Temporary password</dt><dd>{credentialHandoff.password}</dd></div></dl>
          <p className="staff-wizard-note">Do not share credentials in a public or group channel. The staff member must change this password at first sign-in.</p>
          <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={() => setCredentialHandoff(null)}>Do this later</button><button type="button" className="primary" onClick={() => void copyCredentialHandoff()}>Copy credentials</button></div>
        </section>}
      </Modal>
      {activeTab === "overview" && (canReadStaff || canCreate) && <section className="staff-overview">
        <div className="staff-overview-intro"><div><h2>People at a glance</h2><p>A quick view of employee records and account readiness.</p></div>{canReadStaff && <button type="button" className="staff-overview-link" onClick={() => setActiveTab("directory")}>Open staff directory <span aria-hidden="true">→</span></button>}</div>
        {canReadStaff && <div className="staff-overview-cards">
          <article className="is-info" data-status="info"><div className="staff-overview-card-heading"><span>Total staff</span><span className="staff-overview-card-icon" aria-hidden="true"><Users size={17}/></span></div><strong>{summaryQuery.isPending ? "—" : summaryQuery.data?.summary.total ?? 0}</strong><small>Employee records in this school</small></article>
          <article className={(summaryQuery.data?.summary.active_employment ?? 0) > 0 ? "is-success" : "is-warning"} data-status={(summaryQuery.data?.summary.active_employment ?? 0) > 0 ? "success" : "warning"}><div className="staff-overview-card-heading"><span>Active employment</span><span className="staff-overview-card-icon" aria-hidden="true"><UserCheck size={17}/></span></div><strong>{summaryQuery.isPending ? "—" : summaryQuery.data?.summary.active_employment ?? 0}</strong><small>Of {summaryQuery.isPending ? "—" : summaryQuery.data?.summary.total ?? 0} employee records</small></article>
          <article className={(summaryQuery.data?.summary.login_enabled ?? 0) > 0 ? "is-success" : "is-warning"} data-status={(summaryQuery.data?.summary.login_enabled ?? 0) > 0 ? "success" : "warning"}><div className="staff-overview-card-heading"><span>Login enabled</span><span className="staff-overview-card-icon" aria-hidden="true"><KeyRound size={17}/></span></div><strong>{summaryQuery.isPending ? "—" : summaryQuery.data?.summary.login_enabled ?? 0}</strong><small>Accounts able to sign in</small></article>
          <article className={(summaryQuery.data?.summary.profile_incomplete ?? 0) > 0 ? "is-warning" : "is-success"} data-status={(summaryQuery.data?.summary.profile_incomplete ?? 0) > 0 ? "warning" : "success"}><div className="staff-overview-card-heading"><span>Profile completion needed</span><span className="staff-overview-card-icon" aria-hidden="true"><FileText size={17}/></span></div><strong>{summaryQuery.isPending ? "—" : summaryQuery.data?.summary.profile_incomplete ?? 0}</strong><small>Records that need attention</small></article>
        </div>}
        <div className="staff-overview-lower">
          {canReadStaff && <section className="staff-overview-panel staff-overview-attention"><h3>Account readiness &amp; attention</h3><p>Resolve access gaps and review account states before routine tasks.</p><ul className="staff-readiness-list">
            <li><span>Active employees with disabled login</span><strong className={(summaryQuery.data?.summary.active_employment_disabled_login ?? 0) > 0 ? "is-danger" : "is-success"} data-status={(summaryQuery.data?.summary.active_employment_disabled_login ?? 0) > 0 ? "danger" : "success"}>{summaryQuery.isPending ? "—" : summaryQuery.data?.summary.active_employment_disabled_login ?? 0}</strong></li>
            <li><span>Temporary password change pending</span><strong className={(summaryQuery.data?.summary.must_change_password ?? 0) > 0 ? "is-warning" : "is-success"} data-status={(summaryQuery.data?.summary.must_change_password ?? 0) > 0 ? "warning" : "success"}>{summaryQuery.isPending ? "—" : summaryQuery.data?.summary.must_change_password ?? 0}</strong></li>
            <li><span>Inactive employees (historical)</span><strong className="is-neutral" data-status="neutral">{summaryQuery.isPending ? "—" : summaryQuery.data?.summary.inactive_employment ?? 0}</strong></li>
          </ul></section>}
          <section className="staff-overview-panel"><h3>Quick actions</h3><p>Start with the most common staff administration tasks.</p><div className="staff-quick-actions">
            {canCreate && <button type="button" className="primary" onClick={() => openAction("create")}><Plus size={16}/> Add staff member</button>}
            {canReadStaff && <button type="button" onClick={() => setActiveTab("directory")}><Search size={16}/> Find an employee</button>}
            {(permissions.includes("teacher_assignments.read") || permissions.includes("class_incharge_assignments.read")) && <button type="button" onClick={() => setActiveTab("assignments")}><BookOpen size={16}/> Manage academic assignments</button>}
          </div></section>
        </div>
        {canReadStaff && summaryQuery.isError && <p className="staff-overview-error" role="alert">Staff summary could not be loaded. <button type="button" onClick={() => void summaryQuery.refetch()}>Retry</button></p>}
      </section>}
      {activeTab === "assignments" && <TeacherAssignmentsPage permissions={permissions}/>}
      {activeTab === "attendance" && <StaffAttendanceWorkspace permissions={permissions}/>}
      {activeTab === "leave" && <StaffLeaveWorkspace view="requests" permissions={permissions} staff={staff} canReadStaff={canReadStaff} staffLoading={canReadStaff&&query.isPending} staffError={canReadStaff&&query.isError} onRetryStaff={()=>void query.refetch()}/>}
      {activeTab === "holidays" && <StaffLeaveWorkspace view="holidays" permissions={permissions} staff={[]} canReadStaff={canReadStaff}/>}
      {hasSubstitutionWorkspace && <div hidden={activeTab !== "substitutions"}><StaffSubstitutionWorkspace active={activeTab === "substitutions"} permissions={permissions} staff={staff} canSearchStaff={canReadStaff} staffSearch={substitutionStaffSearch} staffSearchPending={substitutionStaffSearch.trim()!==debouncedSubstitutionStaffSearch||directoryQuery.isFetching} onStaffSearchChange={setSubstitutionStaffSearch} staffSearchError={directoryQuery.isError} onRetryStaffSearch={()=>void directoryQuery.refetch()}/></div>}
      {activeTab === "workloadReport" && <StaffWorkloadReportWorkspace permissions={permissions}/>}
      {activeTab === "reports" && canReadStaff && <section className="staff-reports-workspace">
        <div className="staff-reports-heading"><div><h2>Staff Reports</h2><p>School-scoped employment, account and profile readiness summary. Sensitive contact and login details are excluded.</p></div><button type="button" className="staff-directory-export" onClick={() => void runDirectoryExport(staff)} disabled={query.isPending || query.isError || staff.length === 0 || directoryExporting}><Download size={14}/> Export staff report</button></div>
        {query.isPending && <p role="status">Loading staff report…</p>}
        {query.isError && <div className="staff-overview-error" role="alert">Unable to load staff report. <button type="button" onClick={() => void query.refetch()}>Retry</button></div>}
        {query.isSuccess && <>
          <div className="staff-reports-summary">
            <article data-tone="info"><span>Total staff</span><strong>{staff.length}</strong></article>
            <article data-tone="success"><span>Active employment</span><strong>{staff.filter(item => item.employment_status === "active").length}</strong></article>
            <article data-tone="neutral"><span>Inactive employment</span><strong>{staff.filter(item => item.employment_status === "inactive").length}</strong></article>
            <article data-tone={staff.some(item => item.profile_complete !== true) ? "warning" : "success"}><span>Profile incomplete</span><strong>{staff.filter(item => item.profile_complete !== true).length}</strong></article>
            <article data-tone={staff.some(item => item.status !== "active") ? "warning" : "success"}><span>Login disabled</span><strong>{staff.filter(item => item.status !== "active").length}</strong></article>
          </div>
          {staff.length === 0 ? <p className="table-message">No staff records are available for this school.</p> : <div className="table-scroll"><table><thead><tr><th>Employee</th><th>Employee code</th><th>Staff type</th><th>Designation</th><th>Employment</th><th>Login account</th><th>Profile</th></tr></thead><tbody>{staff.map(item => <tr key={item.principal_id}><td>{item.full_name || "Profile incomplete"}</td><td>{item.employee_code || "—"}</td><td>{item.staff_type === "teaching" ? "Teaching" : item.staff_type === "non_teaching" ? "Non-teaching" : "Unclassified"}</td><td>{item.designation || "—"}</td><td><span className={`staff-record-status ${item.employment_status === "active" ? "verified" : "inactive"}`}>{item.employment_status || "Not set"}</span></td><td><span className={`staff-record-status ${item.status === "active" ? "verified" : "inactive"}`}>{item.status === "active" ? "Enabled" : "Disabled"}</span></td><td><span className={`staff-record-status ${item.profile_complete === true ? "verified" : "pending"}`}>{item.profile_complete === true ? "Complete" : "Incomplete"}</span></td></tr>)}</tbody></table></div>}
          <p className="staff-reports-note">This summary covers current staff records only. Attendance and leave reports appear below when their separate read permissions are available. Qualifications, leave balances and payroll calculations are not included.</p>
        </>}
      </section>}
      {activeTab === "reports" && canReadOperationalReports && <StaffOperationalReportsWorkspace permissions={permissions}/>}
      {activeTab === "idCards" && permissions.includes("users.read") && <StaffIDCardsWorkspace staff={staff}/>}
      {activeTab === "directory" && canReadStaff && <section className="table-panel">
        <div className="toolbar staff-directory-toolbar"><div><h2>All staff</h2><small>{serverDirectory ? `${filtered.length ? directoryPageIndex * 50 + 1 : 0}–${directoryPageIndex * 50 + filtered.length} of ${directoryTotal}` : `${filtered.length} of ${staff.length}`} staff members</small></div><div className="staff-directory-controls"><button type="button" className="staff-directory-export" onClick={() => void runDirectoryExport(filtered, directoryFilters)} disabled={filtered.length===0 || !permissions.includes("users.read") || directoryQuery.isFetching || directoryExporting}><Download size={14}/> Export CSV</button><div className="search"><Search size={16}/><input value={search} disabled={directoryExporting} onChange={event => { setSearch(event.target.value); setDirectoryPageIndex(0); }} placeholder="Search by name, code, designation, mobile or username" aria-label="Search staff by name, code, designation, mobile or username"/></div><button type="button" className="staff-directory-advanced-toggle" aria-expanded={showAdvancedDirectoryFilters} aria-controls="staff-directory-advanced-filters" onClick={() => setShowAdvancedDirectoryFilters(value => !value)} disabled={directoryExporting}><Settings2 size={15}/>{showAdvancedDirectoryFilters ? "Hide advanced filters" : "Advanced filters"}{advancedDirectoryFilterCount > 0 && <span>{advancedDirectoryFilterCount}</span>}</button></div><div className="staff-directory-filter-row">{showAdvancedDirectoryFilters && <div className="staff-directory-filters staff-directory-advanced-filters" id="staff-directory-advanced-filters"><label>Staff type<Select value={staffTypeFilter} disabled={directoryExporting} onChange={setStaffTypeFilter} ariaLabel="Filter by staff type" options={[{value:"all",label:"All staff types"},{value:"teaching",label:"Teaching"},{value:"non_teaching",label:"Non-teaching"},{value:"unclassified",label:"Unclassified"}]}/></label><label>Employment<Select value={employmentFilter} disabled={directoryExporting} onChange={setEmploymentFilter} ariaLabel="Filter by employment status" options={[{value:"all",label:"All employment"},{value:"active",label:"Active"},{value:"inactive",label:"Inactive"}]}/></label><label>Login account<Select value={accountFilter} disabled={directoryExporting} onChange={setAccountFilter} ariaLabel="Filter by login account status" options={[{value:"all",label:"All accounts"},{value:"enabled",label:"Enabled"},{value:"disabled",label:"Disabled"}]}/></label><label>Profile<Select value={profileFilter} disabled={directoryExporting} onChange={setProfileFilter} ariaLabel="Filter by profile completeness" options={[{value:"all",label:"All profiles"},{value:"complete",label:"Complete"},{value:"incomplete",label:"Incomplete"}]}/></label></div>}{(search.trim() || staffTypeFilter !== "all" || employmentFilter !== "all" || accountFilter !== "all" || profileFilter !== "all") && <button type="button" className="staff-clear-filters" onClick={() => {setSearch("");setStaffTypeFilter("all");setEmploymentFilter("all");setAccountFilter("all");setProfileFilter("all");}} disabled={directoryExporting}>Clear filters</button>}</div></div>
        {(directoryQuery.isPending || (directoryQuery.isFetching && !directoryQuery.data)) ? <div className="table-message" aria-live="polite">Loading staff accounts…</div>
          : directoryQuery.isError ? <div className="table-message error-text">{directoryQuery.error instanceof Error ? directoryQuery.error.message : "Unable to load staff accounts."}<button className="staff-retry-button" type="button" onClick={() => void directoryQuery.refetch()}>Try again</button></div>
          
          : filtered.length === 0 ? <div className="table-message">{directoryTotal === 0 && !search.trim() && employmentFilter === "all" && accountFilter === "all" && profileFilter === "all" ? "No staff accounts yet. Add the first staff account to get started." : "No staff match the current search and filters."}</div>
          : <div className="table-scroll staff-directory-table-wrap"><table className="staff-directory-table"><thead><tr><th>Employee</th><th className="staff-directory-designation">Designation</th><th>Employment</th><th>Actions</th></tr></thead><tbody>
            {filtered.map(item => <Fragment key={item.principal_id}><tr><td><strong className="staff-directory-name">{item.full_name || "Profile incomplete"}</strong><small className="staff-id">{item.employee_code || "Employee code not set"}</small></td><td className="staff-directory-designation">{item.designation || "—"}</td><td>{item.employment_status ? <span className={`staff-record-status ${item.employment_status === "active" ? "verified" : "inactive"}`}>{item.employment_status === "active" ? "Active" : "Inactive"}</span> : <span className="staff-record-status pending">Profile pending</span>}</td><td><div className="staff-row-actions">
              <div className="staff-row-actions-desktop">
                <button type="button" className="staff-directory-view" onClick={() => openProfile(item)} data-tooltip="View all details" aria-label={`View profile for ${item.username}`}><Eye size={16} aria-hidden="true"/></button>
                {canUpdate && !item.protected_school_admin && <button type="button" onClick={() => openAction("edit", item)} data-tooltip="Edit employee profile" aria-label={`Edit employee profile for ${item.username}`}><Pencil size={15}/></button>}
                {canReset && !item.protected_school_admin && item.status === "active" && <button type="button" onClick={() => openAction("reset", item)} data-tooltip="Reset password" aria-label={`Reset password for ${item.username}`}><KeyRound size={15}/></button>}
                {canReadRoles && item.status === "active" && <button type="button" className={rolesForPrincipal === item.principal_id ? "selected" : ""} onClick={() => setRolesForPrincipal(item.principal_id)} data-tooltip="Manage roles" aria-label={`Manage roles for ${item.username}`} aria-expanded={rolesForPrincipal === item.principal_id}><Shield size={15}/></button>}
                {canManageOverrides && item.status === "active" && <button type="button" className={overridesForPrincipal === item.principal_id ? "selected" : ""} onClick={() => setOverridesForPrincipal(item.principal_id)} data-tooltip="Manage permission overrides" aria-label={`Manage permission overrides for ${item.username}`} aria-expanded={overridesForPrincipal === item.principal_id}><LockKeyhole size={15}/></button>}
                {item.status === "active" && canDisable && !item.protected_school_admin && <button type="button" className="danger" onClick={() => void deactivate(item)} disabled={disable.isPending} data-tooltip="Disable account" aria-label={`Disable ${item.username}`}><UserMinus size={15}/></button>}
                {item.status !== "active" && item.profile_complete === true && item.employment_status === "active" && canUpdate && !item.protected_school_admin && <button type="button" onClick={() => openAction("enable", item)} data-tooltip="Enable account" aria-label={`Enable ${item.username}`}><UserCheck size={15}/></button>}
              </div>
              <StaffDirectoryActionsMenu
                username={item.username}
                items={[
                  { label: "View profile", icon: <Eye size={15}/>, onSelect: () => openProfile(item) },
                  ...(canUpdate && !item.protected_school_admin ? [{ label: "Edit employee profile", icon: <Pencil size={15}/>, onSelect: () => openAction("edit", item) }] : []),
                  ...(canReset && !item.protected_school_admin && item.status === "active" ? [{ label: "Reset password", icon: <KeyRound size={15}/>, onSelect: () => openAction("reset", item) }] : []),
                  ...(canReadRoles && item.status === "active" ? [{ label: "Manage roles", icon: <Shield size={15}/>, onSelect: () => setRolesForPrincipal(item.principal_id) }] : []),
                  ...(canManageOverrides && item.status === "active" ? [{ label: "Manage permission overrides", icon: <LockKeyhole size={15}/>, onSelect: () => setOverridesForPrincipal(item.principal_id) }] : []),
                  ...(item.status === "active" && canDisable && !item.protected_school_admin ? [{ label: "Disable account", icon: <UserMinus size={15}/>, danger: true, disabled: disable.isPending, onSelect: () => void deactivate(item) }] : []),
                  ...(item.status !== "active" && item.profile_complete === true && item.employment_status === "active" && canUpdate && !item.protected_school_admin ? [{ label: "Enable account", icon: <UserCheck size={15}/>, onSelect: () => openAction("enable", item) }] : []),
                ] satisfies StaffDirectoryMenuItem[]}
              />
            </div></td></tr>
            </Fragment>)}
          </tbody></table></div>}
        {serverDirectory && directoryTotal > 50 && <div className="staff-directory-pagination"><button type="button" className="staff-secondary-button" disabled={directoryPageIndex === 0 || directoryQuery.isFetching || directoryExporting} onClick={() => setDirectoryPageIndex(value => Math.max(0, value - 1))}>Previous</button><span>Page {directoryPageIndex + 1} of {Math.ceil(directoryTotal / 50)}</span><button type="button" className="staff-secondary-button" disabled={(directoryPageIndex + 1) * 50 >= directoryTotal || directoryQuery.isFetching || directoryExporting} onClick={() => setDirectoryPageIndex(value => value + 1)}>Next</button></div>}
      </section>}
      {profileSelection && canReadStaff && profileDetailQuery.isPending && <Modal open title="Loading staff profile" description={`Retrieving the complete profile for ${profileSelection.username}.`} onClose={closeProfile}><p role="status">Loading staff details…</p></Modal>}
      {profileSelection && canReadStaff && profileDetailQuery.isError && <Modal open title="Unable to load staff profile" description={`The profile for ${profileSelection.username} could not be retrieved.`} onClose={closeProfile}><p className="staff-feedback error" role="alert">{profileDetailQuery.error instanceof Error ? profileDetailQuery.error.message : "Unable to load staff profile."}</p><div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={closeProfile}>Close</button><button type="button" className="primary" onClick={() => void profileDetailQuery.refetch()} disabled={profileDetailQuery.isFetching}>{profileDetailQuery.isFetching ? "Retrying…" : "Try again"}</button></div></Modal>}
      {profileFor && canReadStaff && <Modal key={profileFor.principal_id} open title={profileFor.full_name || profileFor.username} description={`Staff profile · ${profileFor.employee_code || "Employee code not set"} · ${profileFor.username}`} onClose={closeProfile} closeDisabled={recordMutationPending}>
        <nav className="staff-profile-tabs" aria-label="Staff profile sections">
          {(["Overview","Personal Details","Employment","Qualifications & Experience","Documents","Academic Assignments",...(permissions.includes("timetable.read") ? ["Workload & Timetable" as const] : []),"Account & Access","History & Activity"] as const).map(tab => <button type="button" key={tab} className={profileTab === tab ? "active" : ""} aria-current={profileTab === tab ? "page" : undefined} disabled={recordMutationPending} onClick={() => setProfileTab(tab)}>{tab}</button>)}
        </nav>
        {profileTab === "Overview" && <section className="staff-profile-overview"><div><span>Employee code</span><strong>{profileFor.employee_code || "Not set"}</strong></div><div><span>Staff type</span><strong>{profileFor.staff_type === "teaching" ? "Teaching" : profileFor.staff_type === "non_teaching" ? "Non-teaching" : "Unclassified"}</strong></div><div><span>Designation</span><strong>{profileFor.designation || "Not set"}</strong></div><div><span>Employment</span><strong className={profileFor.employment_status === "active" ? "is-success" : profileFor.employment_status === "inactive" ? "is-neutral" : "is-warning"}>{profileFor.employment_status || "Profile incomplete"}</strong></div><div><span>Login</span><strong className={profileFor.status === "active" ? "is-success" : "is-neutral"}>{profileFor.status === "active" ? "Enabled" : "Disabled"}</strong></div>{canUpdate && !profileFor.protected_school_admin && <button className="primary staff-profile-edit-button" type="button" onClick={() => {const item=profileFor;closeProfile();openAction("edit",item);}}><Pencil size={13} aria-hidden="true"/>Edit employee details</button>}</section>}
        {profileTab === "Personal Details" && <section className="staff-profile-section"><h3>Personal details</h3><dl><div><dt>Full name</dt><dd>{profileFor.full_name || "Not set"}</dd></div><div><dt>Employee code</dt><dd>{profileFor.employee_code || "Not set"}</dd></div><div><dt>Mobile number</dt><dd>{profileFor.mobile_number || "Not set"}</dd></div><div><dt>Email address</dt><dd>{profileFor.email || "Not provided"}</dd></div></dl>{canUpdate && !profileFor.protected_school_admin && <button className="primary staff-profile-edit-button" type="button" onClick={() => {const item=profileFor;closeProfile();openAction("edit",item);}}><Pencil size={13} aria-hidden="true"/>Edit personal details</button>}</section>}
        {profileTab === "Employment" && <section className="staff-profile-section"><h3>Employment details</h3><dl><div><dt>Staff type</dt><dd>{profileFor.staff_type === "teaching" ? "Teaching" : profileFor.staff_type === "non_teaching" ? "Non-teaching" : "Unclassified"}</dd></div><div><dt>Designation</dt><dd>{profileFor.designation || "Not set"}</dd></div><div><dt>Joining date</dt><dd>{profileFor.joining_date ? formatSchoolDateOnly(profileFor.joining_date) : "Not provided"}</dd></div><div><dt>Final working date</dt><dd>{profileFor.employment_end_date ? formatSchoolDateOnly(profileFor.employment_end_date) : "Not set"}</dd></div><div><dt>Exit reason</dt><dd>{profileFor.employment_end_reason === "relieved" ? "Relieved" : profileFor.employment_end_reason === "terminated" ? "Terminated" : "—"}</dd></div><div><dt>Employment status</dt><dd>{profileFor.employment_status || "Profile incomplete"}</dd></div><div><dt>Login status</dt><dd>{profileFor.status === "active" ? "Enabled" : "Disabled"}</dd></div></dl>{canUpdate && !profileFor.protected_school_admin && <button className="primary staff-profile-edit-button staff-profile-employment-edit-button" type="button" onClick={() => {const item=profileFor;closeProfile();openAction("edit",item);}}><Pencil size={13} aria-hidden="true"/>Edit employment details</button>}</section>}
        {profileTab === "Qualifications & Experience" && <section className="staff-records-panel">
          <div className="staff-records-heading"><div><h3>Qualifications & experience</h3><p>Education, professional certificates and previous employment records for this employee.</p><p>Verification checks the recorded details only; no supporting document has been uploaded or reviewed.</p></div></div>
          <div className="staff-record-group">
            <div className="staff-record-group-heading"><h4>Education</h4>{canUpdate && <button className="staff-secondary-button staff-add-record-button" type="button" disabled={recordMutationPending} onClick={() => {setRecordError("");setRecordFieldErrors({});setEditingRecordID(null);setRecordFormKind("qualification");}}><Plus size={13} aria-hidden="true"/>Add qualification</button>}</div>
            {qualificationsQuery.isLoading && <p role="status">Loading qualifications…</p>}
            {qualificationsQuery.isError && <div className="staff-record-error" role="alert"><span>Unable to load qualifications.</span><button type="button" onClick={() => void qualificationsQuery.refetch()}>Retry</button></div>}
            {!qualificationsQuery.isLoading && !qualificationsQuery.isError && (qualificationsQuery.data?.qualifications.length ?? 0) === 0 && <p className="staff-record-empty">No education records added yet.</p>}
            {qualificationsQuery.data?.qualifications.map(item => <article className="staff-record-card" key={item.id}><div><strong>{item.qualification_name}</strong><span>{item.institution}{item.completion_year ? ` · ${item.completion_year}` : ""}</span>{item.specialization && <small>{item.specialization}</small>}</div><span className={`staff-record-status is-${item.verification_status}`}>{item.verification_status}</span>{item.verification_notes && <small className="staff-record-verification-note">Note: {item.verification_notes}</small>}{item.verified_at && <small className="staff-record-verification-meta">Reviewed by account #{item.verified_by_principal_id ?? "unknown"} · {formatSchoolTimestamp(item.verified_at, timeZone)}</small>}{canVerifyCredentials && <div className="staff-record-verification-actions">{item.verification_status !== "verified" && <button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => void applyCredentialDecision("qualification",item.id,"verified")}>Verify</button>}<button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => {setCredentialDecision({kind:"qualification",recordID:item.id});setCredentialDecisionNote("");}}>Reject</button></div>}{credentialDecision?.kind === "qualification" && credentialDecision.recordID === item.id && <form className="staff-record-rejection-form" onSubmit={submitCredentialDecision}><label><FieldLabel label="Reason for rejection" required /><textarea value={credentialDecisionNote} maxLength={1000} required onChange={event=>setCredentialDecisionNote(event.target.value)} rows={2}/></label><div><button type="submit" className="staff-text-button" disabled={recordMutationPending || !credentialDecisionNote.trim()}>Confirm rejection</button><button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={()=>{setCredentialDecision(null);setCredentialDecisionNote("");}}>Cancel</button></div></form>}{canUpdate && <button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => {setRecordError("");setRecordFieldErrors({});setEditingRecordID(item.id);setRecordFormKind("qualification");}}>Edit</button>}</article>)}
          </div>
          <div className="staff-record-group">
            <div className="staff-record-group-heading"><h4>Certifications</h4>{canUpdate && <button className="staff-secondary-button staff-add-record-button" type="button" disabled={recordMutationPending} onClick={() => {setRecordError("");setRecordFieldErrors({});setEditingRecordID(null);setCertificationIssueDate("");setCertificationExpiryDate("");setRecordFormKind("certification");}}><Plus size={13} aria-hidden="true"/>Add certification</button>}</div>
            {certificationsQuery.isLoading && <p role="status">Loading certifications…</p>}
            {certificationsQuery.isError && <div className="staff-record-error" role="alert"><span>Unable to load certifications.</span><button type="button" onClick={() => void certificationsQuery.refetch()}>Retry</button></div>}
            {!certificationsQuery.isLoading && !certificationsQuery.isError && (certificationsQuery.data?.certifications.length ?? 0) === 0 && <p className="staff-record-empty">No certifications added yet.</p>}
            {certificationsQuery.data?.certifications.map(item => <article className="staff-record-card" key={item.id}><div><strong>{item.certificate_name}</strong><span>{item.issuing_organization}</span><small>{item.issue_date || "Issue date not provided"}{item.expiry_date ? ` · Expires ${item.expiry_date}` : ""}</small></div><span className={`staff-record-status is-${item.verification_status}`}>{item.verification_status}</span>{item.verification_notes && <small className="staff-record-verification-note">Note: {item.verification_notes}</small>}{item.verified_at && <small className="staff-record-verification-meta">Reviewed by account #{item.verified_by_principal_id ?? "unknown"} · {formatSchoolTimestamp(item.verified_at, timeZone)}</small>}{canVerifyCredentials && <div className="staff-record-verification-actions">{item.verification_status !== "verified" && <button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => void applyCredentialDecision("certification",item.id,"verified")}>Verify</button>}<button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => {setCredentialDecision({kind:"certification",recordID:item.id});setCredentialDecisionNote("");}}>Reject</button></div>}{credentialDecision?.kind === "certification" && credentialDecision.recordID === item.id && <form className="staff-record-rejection-form" onSubmit={submitCredentialDecision}><label><FieldLabel label="Reason for rejection" required /><textarea value={credentialDecisionNote} maxLength={1000} required onChange={event=>setCredentialDecisionNote(event.target.value)} rows={2}/></label><div><button type="submit" className="staff-text-button" disabled={recordMutationPending || !credentialDecisionNote.trim()}>Confirm rejection</button><button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={()=>{setCredentialDecision(null);setCredentialDecisionNote("");}}>Cancel</button></div></form>}{canUpdate && <button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => {setRecordError("");setRecordFieldErrors({});setEditingRecordID(item.id);setCertificationIssueDate(item.issue_date ?? "");setCertificationExpiryDate(item.expiry_date ?? "");setRecordFormKind("certification");}}>Edit</button>}</article>)}
          </div>
          <div className="staff-record-group">
            <div className="staff-record-group-heading"><h4>Employment history</h4>{canUpdate && <button className="staff-secondary-button staff-add-record-button" type="button" disabled={recordMutationPending} onClick={() => {setRecordError("");setRecordFieldErrors({});setEditingRecordID(null);setExperienceStartDate("");setExperienceEndDate("");setRecordFormKind("experience");}}><Plus size={13} aria-hidden="true"/>Add experience</button>}</div>
            {experienceQuery.isLoading && <p role="status">Loading experience…</p>}
            {experienceQuery.isError && <div className="staff-record-error" role="alert"><span>Unable to load experience.</span><button type="button" onClick={() => void experienceQuery.refetch()}>Retry</button></div>}
            {!experienceQuery.isLoading && !experienceQuery.isError && (experienceQuery.data?.experience.length ?? 0) === 0 && <p className="staff-record-empty">No previous employment records added yet.</p>}
            {experienceQuery.data?.experience.map(item => <article className="staff-record-card" key={item.id}><div><strong>{item.designation}</strong><span>{item.employer_name} · {item.employment_type.replace("_"," ")}</span><small>{item.start_date} – {item.is_current ? "Present" : item.end_date || "End date not provided"}</small>{item.description && <small>{item.description}</small>}</div>{canUpdate && <button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => {setRecordError("");setRecordFieldErrors({});setEditingRecordID(item.id);setExperienceStartDate(item.start_date);setExperienceEndDate(item.end_date ?? "");setRecordFormKind("experience");}}>Edit</button>}</article>)}
          </div>
          {!canUpdate && <p className="staff-wizard-note">You have read-only access to these records.</p>}
          <p className="staff-wizard-note">New records are saved with Pending verification. Existing records are not silently overwritten or deleted.</p>
          {recordFormKind && <form ref={recordFormRef} className="staff-record-form" noValidate onSubmit={submitStaffRecord} aria-busy={recordMutationPending} inert={recordMutationPending}>
            <div className="staff-record-form-heading"><h4>{editingRecordID !== null ? "Edit " : "Add "}{recordFormKind === "qualification" ? "education" : recordFormKind === "certification" ? "certification" : "employment history"}</h4><button type="button" className="staff-text-button" disabled={recordMutationPending} onClick={() => {setRecordFormKind(null);setEditingRecordID(null);setRecordError("");setRecordFieldErrors({});}}>Cancel</button></div>
            {recordFormKind === "qualification" && <>
              <label><FieldLabel label="Qualification type" required /><select name="qualification_type" required onChange={() => clearRecordFieldError("qualification_type")} defaultValue={editingQualification?.qualification_type ?? "undergraduate"} aria-invalid={Boolean(recordFieldErrors.qualification_type)} aria-describedby={recordFieldErrors.qualification_type ? "staff-record-type-error" : undefined}><option value="school">School</option><option value="diploma">Diploma</option><option value="undergraduate">Undergraduate</option><option value="postgraduate">Postgraduate</option><option value="doctorate">Doctorate</option><option value="other">Other</option></select>{recordFieldErrors.qualification_type && <small id="staff-record-type-error" className="app-field-error" role="alert">{recordFieldErrors.qualification_type}</small>}</label>
              <label><FieldLabel label="Qualification name" required /><input name="qualification_name" required onChange={event => { limitStaffRecordInput(event, 160); clearRecordFieldError("qualification_name"); }} defaultValue={editingQualification?.qualification_name ?? ""} aria-invalid={Boolean(recordFieldErrors.qualification_name)} aria-describedby={recordFieldErrors.qualification_name ? "staff-record-qualification-name-error" : undefined}/>{recordFieldErrors.qualification_name && <small id="staff-record-qualification-name-error" className="app-field-error" role="alert">{recordFieldErrors.qualification_name}</small>}</label>
              <label><FieldLabel label="Specialization" /><input name="specialization" onChange={event => { limitStaffRecordInput(event, 160); clearRecordFieldError("specialization"); }} defaultValue={editingQualification?.specialization ?? ""} aria-invalid={Boolean(recordFieldErrors.specialization)} aria-describedby={recordFieldErrors.specialization ? "staff-record-specialization-error" : undefined}/>{recordFieldErrors.specialization && <small id="staff-record-specialization-error" className="app-field-error" role="alert">{recordFieldErrors.specialization}</small>}</label>
              <label><FieldLabel label="Institution" required /><input name="institution" required onChange={event => { limitStaffRecordInput(event, 200); clearRecordFieldError("institution"); }} defaultValue={editingQualification?.institution ?? ""} aria-invalid={Boolean(recordFieldErrors.institution)} aria-describedby={recordFieldErrors.institution ? "staff-record-institution-error" : undefined}/>{recordFieldErrors.institution && <small id="staff-record-institution-error" className="app-field-error" role="alert">{recordFieldErrors.institution}</small>}</label>
              <label><FieldLabel label="Board / University" /><input name="board_university" onChange={event => { limitStaffRecordInput(event, 200); clearRecordFieldError("board_university"); }} defaultValue={editingQualification?.board_university ?? ""} aria-invalid={Boolean(recordFieldErrors.board_university)} aria-describedby={recordFieldErrors.board_university ? "staff-record-board-error" : undefined}/>{recordFieldErrors.board_university && <small id="staff-record-board-error" className="app-field-error" role="alert">{recordFieldErrors.board_university}</small>}</label>
              <label><FieldLabel label="Completion year" /><input name="completion_year" type="number" onChange={() => clearRecordFieldError("completion_year")} min="1900" max="2200" defaultValue={editingQualification?.completion_year ?? ""} aria-invalid={Boolean(recordFieldErrors.completion_year)} aria-describedby={recordFieldErrors.completion_year ? "staff-record-year-error" : undefined}/>{recordFieldErrors.completion_year && <small id="staff-record-year-error" className="app-field-error" role="alert">{recordFieldErrors.completion_year}</small>}</label>
              <label><FieldLabel label="Score" /><input name="score" type="number" onChange={() => clearRecordFieldError("score")} min="0" max="99999.999" step="0.001" defaultValue={editingQualification?.score ?? ""} aria-invalid={Boolean(recordFieldErrors.score)} aria-describedby={recordFieldErrors.score ? "staff-record-score-error" : undefined}/>{recordFieldErrors.score && <small id="staff-record-score-error" className="app-field-error" role="alert">{recordFieldErrors.score}</small>}</label>
              <label><FieldLabel label="Score scale" conditional /><select name="score_scale" onChange={() => clearRecordFieldError("score_scale")} defaultValue={editingQualification?.score_scale ?? ""} aria-invalid={Boolean(recordFieldErrors.score_scale)} aria-describedby={recordFieldErrors.score_scale ? "staff-record-score-scale-error" : undefined}><option value="">Select scale</option><option value="percentage">Percentage</option><option value="cgpa">CGPA</option><option value="gpa">GPA</option><option value="marks">Marks</option><option value="grade">Grade</option></select>{recordFieldErrors.score_scale && <small id="staff-record-score-scale-error" className="app-field-error" role="alert">{recordFieldErrors.score_scale}</small>}</label>
              <label><FieldLabel label="Credential reference" /><input name="credential_reference" onChange={event => { const nextValue = Array.from(event.currentTarget.value).slice(0, 120).join(""); if (event.currentTarget.value !== nextValue) event.currentTarget.value = nextValue; clearRecordFieldError("credential_reference"); }} defaultValue={editingQualification?.credential_reference ?? ""} aria-invalid={Boolean(recordFieldErrors.credential_reference)} aria-describedby={recordFieldErrors.credential_reference ? "staff-record-credential-reference-error" : undefined}/>{recordFieldErrors.credential_reference && <small id="staff-record-credential-reference-error" className="app-field-error" role="alert">{recordFieldErrors.credential_reference}</small>}</label>
            </>}
            {recordFormKind === "certification" && <>
              <label><FieldLabel label="Certificate name" required /><input name="certificate_name" required onChange={event => { limitStaffRecordInput(event, 180); clearRecordFieldError("certificate_name"); }} defaultValue={editingCertification?.certificate_name ?? ""} aria-invalid={Boolean(recordFieldErrors.certificate_name)} aria-describedby={recordFieldErrors.certificate_name ? "staff-record-certificate-error" : undefined}/>{recordFieldErrors.certificate_name && <small id="staff-record-certificate-error" className="app-field-error" role="alert">{recordFieldErrors.certificate_name}</small>}</label>
              <label><FieldLabel label="Issuing organization" required /><input name="issuing_organization" required onChange={event => { limitStaffRecordInput(event, 200); clearRecordFieldError("issuing_organization"); }} defaultValue={editingCertification?.issuing_organization ?? ""} aria-invalid={Boolean(recordFieldErrors.issuing_organization)} aria-describedby={recordFieldErrors.issuing_organization ? "staff-record-issuer-error" : undefined}/>{recordFieldErrors.issuing_organization && <small id="staff-record-issuer-error" className="app-field-error" role="alert">{recordFieldErrors.issuing_organization}</small>}</label>
              <label><FieldLabel label="Issue date" /><input type="hidden" name="issue_date" value={certificationIssueDate}/><DatePicker value={certificationIssueDate} onChange={value => { setCertificationIssueDate(value); setRecordFieldErrors(current => ({ ...current, issue_date: "" })); }} ariaLabel="Certification issue date" placeholder="Issue date" invalid={Boolean(recordFieldErrors.issue_date)} describedBy={recordFieldErrors.issue_date ? "staff-record-issue-error" : undefined}/>{recordFieldErrors.issue_date && <small id="staff-record-issue-error" className="app-field-error" role="alert">{recordFieldErrors.issue_date}</small>}</label>
              <label><FieldLabel label="Expiry date" /><input type="hidden" name="expiry_date" value={certificationExpiryDate}/><DatePicker value={certificationExpiryDate} onChange={value => { setCertificationExpiryDate(value); setRecordFieldErrors(current => ({ ...current, expiry_date: "" })); }} ariaLabel="Certification expiry date" placeholder="Expiry date" min={certificationIssueDate || undefined} invalid={Boolean(recordFieldErrors.expiry_date)} describedBy={recordFieldErrors.expiry_date ? "staff-record-expiry-error" : undefined}/>{recordFieldErrors.expiry_date && <small id="staff-record-expiry-error" className="app-field-error" role="alert">{recordFieldErrors.expiry_date}</small>}</label>
              <label><FieldLabel label="Credential ID" /><input name="credential_id" onChange={event => { const nextValue = Array.from(event.currentTarget.value).slice(0, 120).join(""); if (event.currentTarget.value !== nextValue) event.currentTarget.value = nextValue; clearRecordFieldError("credential_id"); }} defaultValue={editingCertification?.credential_id ?? ""} aria-invalid={Boolean(recordFieldErrors.credential_id)} aria-describedby={recordFieldErrors.credential_id ? "staff-record-credential-id-error" : undefined}/>{recordFieldErrors.credential_id && <small id="staff-record-credential-id-error" className="app-field-error" role="alert">{recordFieldErrors.credential_id}</small>}</label>
            </>}
            {recordFormKind === "experience" && <>
              <label><FieldLabel label="Employer name" required /><input name="employer_name" required onChange={event => { limitStaffRecordInput(event, 200); clearRecordFieldError("employer_name"); }} defaultValue={editingExperience?.employer_name ?? ""} aria-invalid={Boolean(recordFieldErrors.employer_name)} aria-describedby={recordFieldErrors.employer_name ? "staff-record-employer-error" : undefined}/>{recordFieldErrors.employer_name && <small id="staff-record-employer-error" className="app-field-error" role="alert">{recordFieldErrors.employer_name}</small>}</label>
              <label><FieldLabel label="Designation" required /><input name="record_designation" required onChange={event => { limitStaffRecordInput(event, 120); clearRecordFieldError("record_designation"); }} defaultValue={editingExperience?.designation ?? ""} aria-invalid={Boolean(recordFieldErrors.record_designation)} aria-describedby={recordFieldErrors.record_designation ? "staff-record-designation-error" : undefined}/>{recordFieldErrors.record_designation && <small id="staff-record-designation-error" className="app-field-error" role="alert">{recordFieldErrors.record_designation}</small>}</label>
              <label><FieldLabel label="Employment type" required /><select name="employment_type" required onChange={() => clearRecordFieldError("employment_type")} defaultValue={editingExperience?.employment_type ?? "permanent"} aria-invalid={Boolean(recordFieldErrors.employment_type)} aria-describedby={recordFieldErrors.employment_type ? "staff-record-employment-type-error" : undefined}><option value="permanent">Permanent</option><option value="contract">Contract</option><option value="part_time">Part time</option><option value="temporary">Temporary</option><option value="internship">Internship</option><option value="other">Other</option></select>{recordFieldErrors.employment_type && <small id="staff-record-employment-type-error" className="app-field-error" role="alert">{recordFieldErrors.employment_type}</small>}</label>
              <label><FieldLabel label="Start date" required /><input type="hidden" name="start_date" value={experienceStartDate}/><DatePicker value={experienceStartDate} onChange={value => { setExperienceStartDate(value); setRecordFieldErrors(current => ({ ...current, start_date: "", end_date: "" })); }} ariaLabel="Previous employment start date" placeholder="Start date" invalid={Boolean(recordFieldErrors.start_date)} describedBy={recordFieldErrors.start_date ? "staff-record-start-error" : undefined}/>{recordFieldErrors.start_date && <small id="staff-record-start-error" className="app-field-error" role="alert">{recordFieldErrors.start_date}</small>}</label>
              <label><FieldLabel label="End date" /><input type="hidden" name="end_date" value={experienceEndDate}/><DatePicker value={experienceEndDate} onChange={value => { setExperienceEndDate(value); setRecordFieldErrors(current => ({ ...current, end_date: "" })); }} ariaLabel="Previous employment end date" placeholder="End date" min={experienceStartDate || undefined} invalid={Boolean(recordFieldErrors.end_date)} describedBy={recordFieldErrors.end_date ? "staff-record-end-error" : undefined} />{recordFieldErrors.end_date && <small id="staff-record-end-error" className="app-field-error" role="alert">{recordFieldErrors.end_date}</small>}</label>
              <label className="staff-record-checkbox"><input name="is_current" type="checkbox" onChange={() => clearRecordFieldError("is_current")} defaultChecked={editingExperience?.is_current ?? false} aria-invalid={Boolean(recordFieldErrors.is_current)} aria-describedby={recordFieldErrors.is_current ? "staff-record-current-error" : undefined}/> This is my current employment{recordFieldErrors.is_current && <small id="staff-record-current-error" className="app-field-error" role="alert">{recordFieldErrors.is_current}</small>}</label>
              <label><FieldLabel label="Description" /><textarea name="description" onChange={event => { limitStaffRecordInput(event, 2000); clearRecordFieldError("description"); }} rows={3} defaultValue={editingExperience?.description ?? ""} aria-invalid={Boolean(recordFieldErrors.description)} aria-describedby={recordFieldErrors.description ? "staff-record-description-error" : undefined}/>{recordFieldErrors.description && <small id="staff-record-description-error" className="app-field-error" role="alert">{recordFieldErrors.description}</small>}</label>
            </>}
            {recordError && <p className="staff-feedback error" role="alert">{recordError}</p>}
            <div className="staff-record-form-actions"><button type="button" className="staff-secondary-button" disabled={recordMutationPending} onClick={() => {setRecordFormKind(null);setRecordError("");setRecordFieldErrors({});}}>Cancel</button><button className="primary" type="submit" disabled={recordMutationPending}>{recordMutationPending ? "Saving…" : editingRecordID !== null ? "Save changes" : "Save record"}</button></div>
          </form>}
        </section>}
        {profileTab === "Documents" && <section className="staff-profile-placeholder"><h3>Staff documents</h3><p>Document upload is not enabled yet. It will be added only with private file storage, staff-scoped access checks and secure download authorization.</p></section>}
        {profileTab === "Workload & Timetable" && permissions.includes("timetable.read") && <StaffWorkloadPanel key={profileFor.principal_id} staff={profileFor}/>} 
        {profileTab === "Academic Assignments" && <StaffAcademicAssignmentsPanel key={profileFor.principal_id} staff={profileFor} permissions={permissions} onOpenWorkspace={() => {closeProfile();setActiveTab("assignments");}}/>}
        {profileTab === "Account & Access" && <section className="staff-profile-access">{canReadRoles ? <StaffRoleAssignments key={profileFor.principal_id} staff={profileFor} canAssign={canAssignRoles}/> : <p>You do not have permission to view role assignments.</p>}{canManageOverrides ? <StaffPermissionOverrides key={profileFor.principal_id} staff={profileFor}/> : <p>You do not have permission to manage individual permission overrides.</p>}<p className="staff-wizard-note">Login identity, role grants and individual overrides remain separate from employee profile details.</p></section>}
        {profileTab === "History & Activity" && <StaffHistoryActivityPanel key={profileFor.principal_id} staff={profileFor} permissions={permissions}/>}
      </Modal>}
      {rolesForPrincipal !== null && canReadRoles && (() => { const target=directoryQuery.data?.staff.find(item=>item.principal_id===rolesForPrincipal) ?? staff.find(item=>item.principal_id===rolesForPrincipal); return target ? <Modal open title={`Access roles · ${target.username}`} description="Review the roles assigned to this staff account. Add or remove roles here; changes take effect on the next protected request." onClose={closeStandaloneRoleAssignments}><StaffRoleAssignments key={target.principal_id} staff={target} canAssign={canAssignRoles}/></Modal> : null; })()}
      {overridesForPrincipal !== null && canManageOverrides && (() => { const target=directoryQuery.data?.staff.find(item=>item.principal_id===overridesForPrincipal) ?? staff.find(item=>item.principal_id===overridesForPrincipal); return target ? <Modal open title={`Permission overrides · ${target.username}`} description="Review individual access exceptions. Use an override only when the staff member's role permissions need a documented exception." onClose={closeStandalonePermissionOverrides}><StaffPermissionOverrides key={target.principal_id} staff={target}/></Modal> : null; })()}
      <ConfirmDialog
        open={employmentEndConfirmOpen && action === "edit" && Boolean(selected)}
        title="Confirm final working date"
        description={selected ? <>You are setting <strong>{selected.full_name || selected.username}</strong>'s final working date to <strong>{employmentEndDate || "No final working date"}</strong> with reason <strong>{employmentEndReason === "terminated" ? "Terminated" : employmentEndReason === "relieved" ? "Relieved" : "not selected"}</strong>. The final working date is inclusive. Attendance and leave will be blocked from the following day. Please confirm this employment change.</> : ""}
        confirmLabel="Confirm and save"
        pending={update.isPending}
        onCancel={() => { employmentEndConfirmedRef.current = false; setEmploymentEndConfirmOpen(false); }}
        onConfirm={() => { employmentEndConfirmedRef.current = true; setEmploymentEndConfirmOpen(false); wizardFormRef.current?.requestSubmit(); }}
      />
      <ConfirmDialog open={Boolean(staffToDisable && canDisable && canReadStaff)} title="Disable staff account?" description={staffToDisable ? `Disable ${staffToDisable.username}? Their active sessions will be revoked and they will no longer be able to sign in.` : ""} confirmLabel="Disable account" pending={disable.isPending} error={disableError || undefined} onCancel={() => {setStaffToDisable(null);setDisableError("");}} onConfirm={() => void confirmDeactivate()}/>
    </div>
  );
}
