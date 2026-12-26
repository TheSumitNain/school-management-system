import { useEffect, useMemo, useState } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Download } from "lucide-react";
import { StaffRefreshButton } from "./StaffRefreshButton";
import { getClassInchargeAssignments, getAllMonthlyStaffAttendance, getAllStaffLeaveRequests, getStaffQualificationsReport, getStaffExperienceReport, getTeacherSubjectAssignments } from "../api";
import type { ClassInchargeAssignment, TeacherSubjectAssignment } from "../api";
import { useStaffSubstitutionTimetableYearQuery } from "../queries";
import type { StaffAttendanceMonthlySummary, StaffLeaveRequest, StaffQualificationReportRow, StaffExperienceReportRow } from "../api";
import { schoolDateValueForTimezone } from "../../../shared/date/schoolDate";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import "./StaffOperationalReportsWorkspace.css";

type Props = { permissions: string[] };

function csvCell(value: string | number | null | undefined) {
  const raw = String(value ?? "");
  const safe = /^\s*(?:=|\+|-|@)/.test(raw) ? "'" + raw : raw;
  return '"' + safe.replace(/"/g, '""') + '"';
}

function exportCSV(filename: string, rows: Array<Array<string | number | null | undefined>>) {
  const content = rows.map(row => row.map(csvCell).join(",")).join("\r\n");
  const blob = new Blob(["\uFEFF", content], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const anchor = document.createElement("a");
  anchor.href = url;
  anchor.download = filename;
  document.body.appendChild(anchor);
  anchor.click();
  anchor.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function monthBounds(month: string) {
  const [year, value] = month.split("-").map(Number);
  const monthEnd = new Date(0);
  monthEnd.setUTCFullYear(year, value, 0);
  const lastDay = monthEnd.getUTCDate();
  return { from: month + "-01", to: month + "-" + String(lastDay).padStart(2, "0") };
}

function AttendanceReport({ rows, month }: { rows: StaffAttendanceMonthlySummary[]; month: string }) {
  const totals = useMemo(() => rows.reduce((result, row) => ({
    present: result.present + row.present_days,
    absent: result.absent + row.absent_days,
    late: result.late + row.late_days,
    half: result.half + row.half_days,
  }), { present: 0, absent: 0, late: 0, half: 0 }), [rows]);

  return <section className="staff-operational-report-section">
    <div className="staff-operational-report-title">
      <div><h3>Monthly staff attendance</h3><p>Recorded attendance by employee; unmarked days are not treated as absence.</p></div>
      <button type="button" className="staff-operational-report-export" onClick={() => exportCSV("staff-attendance-" + month + ".csv", [
        ["Employee code", "Staff name", "Designation", "Present days", "Absent days", "Late days", "Half days"],
        ...rows.map(row => [row.employee_code, row.full_name, row.designation, row.present_days, row.absent_days, row.late_days, row.half_days]),
      ])} disabled={rows.length === 0}><Download size={14}/> Export attendance CSV</button>
    </div>
    <div className="staff-operational-report-metrics">
      <article data-tone="success"><span>Present</span><strong>{totals.present}</strong></article>
      <article data-tone="danger"><span>Absent</span><strong>{totals.absent}</strong></article>
      <article data-tone="warning"><span>Late</span><strong>{totals.late}</strong></article>
      <article data-tone="info"><span>Half days</span><strong>{totals.half}</strong></article>
    </div>
    {rows.length === 0 ? <p className="staff-operational-report-empty">No attendance records were returned for this month.</p> : <div className="staff-operational-report-table-wrap"><table><thead><tr><th>Employee</th><th>Code</th><th>Present</th><th>Absent</th><th>Late</th><th>Half day</th></tr></thead><tbody>
      {rows.map(row => <tr key={row.staff_principal_id}><td>{row.full_name}</td><td>{row.employee_code}</td><td className="staff-data-value is-success">{row.present_days}</td><td className="staff-data-value is-danger">{row.absent_days}</td><td className="staff-data-value is-warning">{row.late_days}</td><td className="staff-data-value is-info">{row.half_days}</td></tr>)}
    </tbody></table></div>}
  </section>;
}

function LeaveReport({ rows, month }: { rows: StaffLeaveRequest[]; month: string }) {
  const approved = rows.filter(row => row.status === "approved").length;
  const pending = rows.filter(row => row.status === "pending").length;
  const rejected = rows.filter(row => row.status === "rejected").length;
  return <section className="staff-operational-report-section">
    <div className="staff-operational-report-title">
      <div><h3>Leave requests</h3><p>Requests overlapping the selected month; balances and entitlement are not calculated.</p></div>
      <button type="button" className="staff-operational-report-export" onClick={() => exportCSV("staff-leave-requests-" + month + ".csv", [
        ["Employee code", "Staff name", "Leave type", "Start date", "End date", "Duration", "Status"],
        ...rows.map(row => [row.employee_code, row.staff_name, row.leave_type_name, row.start_date, row.end_date, row.duration_type, row.status]),
      ])} disabled={rows.length === 0}><Download size={14}/> Export leave CSV</button>
    </div>
    <div className="staff-operational-report-metrics">
      <article data-tone="success"><span>Approved</span><strong>{approved}</strong></article>
      <article data-tone="warning"><span>Pending</span><strong>{pending}</strong></article>
      <article data-tone="danger"><span>Rejected</span><strong>{rejected}</strong></article>
      <article data-tone="info"><span>Total requests</span><strong>{rows.length}</strong></article>
    </div>
    {rows.length === 0 ? <p className="staff-operational-report-empty">No leave requests overlap this month.</p> : <div className="staff-operational-report-table-wrap"><table><thead><tr><th>Employee</th><th>Leave type</th><th>From</th><th>To</th><th>Duration</th><th>Status</th></tr></thead><tbody>
      {rows.map(row => <tr key={row.id}><td>{row.staff_name || row.employee_code || "Staff member"}</td><td>{row.leave_type_name || "—"}</td><td>{row.start_date}</td><td>{row.end_date}</td><td>{row.duration_type === "half_day" ? "Half day" : "Full day"}</td><td><span className={"staff-operational-report-status " + row.status}>{row.status}</span></td></tr>)}
    </tbody></table></div>}
  </section>;
}


type AssignmentRow = {
  principalID: number;
  username: string;
  subjectAssignments: TeacherSubjectAssignment[];
  classInchargeAssignments: ClassInchargeAssignment[];
};

function assignmentCSV(rows: AssignmentRow[], yearName: string, canReadSubjects: boolean, canReadIncharges: boolean) {
  const values = [
    ["Staff username", ...(canReadSubjects ? ["Subject assignments"] : []), ...(canReadIncharges ? ["Class-in-charge assignments"] : []), "Distinct classes/sections", ...(canReadSubjects ? ["Distinct subjects"] : []), "Academic year"],
    ...rows.map(row => {
      const sections = new Set([...row.subjectAssignments.map(item => item.section_id), ...row.classInchargeAssignments.map(item => item.section_id)]);
      const subjects = new Set(row.subjectAssignments.map(item => item.subject_id));
      return [row.username, ...(canReadSubjects ? [row.subjectAssignments.length] : []), ...(canReadIncharges ? [row.classInchargeAssignments.length] : []), sections.size, ...(canReadSubjects ? [subjects.size] : []), yearName];
    }),
  ];
  const cell = (value: string | number) => {
    const raw = String(value);
    const safe = /^\s*(?:=|\+|-|@)/.test(raw) ? "'" + raw : raw;
    return '"' + safe.replace(/"/g, '""') + '"';
  };
  const csv = values.map(row => row.map(cell).join(",")).join("\r\n");
  const blob = new Blob(["\uFEFF", csv], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = "staff-academic-assignments.csv";
  document.body.appendChild(link);
  link.click();
  link.remove();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function AssignmentReport({ permissions }: Props) {
  const canReadSubjects = permissions.includes("teacher_assignments.read");
  const canReadIncharges = permissions.includes("class_incharge_assignments.read");
  const yearQuery = useStaffSubstitutionTimetableYearQuery(canReadSubjects || canReadIncharges);
  const year = yearQuery.data?.academic_year;
  const yearID = year?.id ?? 0;
  const { timeZone, configured } = useSchoolTimezone();
  const today = configured && timeZone ? schoolDateValueForTimezone(timeZone) : "";
  const isEffectiveToday = (item: { effective_from: string; effective_to?: string | null; revoked_at?: string | null }) =>
    !item.revoked_at && item.effective_from.slice(0, 10) <= today &&
    (!item.effective_to || item.effective_to.slice(0, 10) >= today);
  const subjects = useQuery({
    queryKey: ["staff-operational-report", "subject-assignments", yearID],
    queryFn: ({ signal }) => getTeacherSubjectAssignments({ academicYearID: yearID }, signal),
    enabled: canReadSubjects && configured && yearID > 0,
  });
  const incharges = useQuery({
    queryKey: ["staff-operational-report", "class-incharge-assignments", yearID],
    queryFn: ({ signal }) => getClassInchargeAssignments(yearID, signal),
    enabled: canReadIncharges && configured && yearID > 0,
  });
  const rows = useMemo(() => {
    const grouped = new Map<number, AssignmentRow>();
    const get = (id: number, username: string) => {
      let row = grouped.get(id);
      if (!row) {
        row = { principalID: id, username, subjectAssignments: [], classInchargeAssignments: [] };
        grouped.set(id, row);
      }
      return row;
    };
    if (canReadSubjects) {
      for (const item of subjects.data?.assignments ?? []) {
        if (isEffectiveToday(item)) get(item.teacher_principal_id, item.teacher_username).subjectAssignments.push(item);
      }
    }
    if (canReadIncharges) {
      for (const item of incharges.data?.assignments ?? []) {
        if (isEffectiveToday(item)) get(item.teacher_principal_id, item.teacher_username).classInchargeAssignments.push(item);
      }
    }
    return Array.from(grouped.values()).sort((a, b) => a.username.localeCompare(b.username));
  }, [subjects.data, incharges.data, canReadSubjects, canReadIncharges, today]);
  const isLoading = (canReadSubjects && (yearQuery.isLoading || (yearID > 0 && subjects.isLoading))) ||
    (canReadIncharges && (yearQuery.isLoading || (yearID > 0 && incharges.isLoading)));
  const isError = yearQuery.isError || (canReadSubjects && subjects.isError) || (canReadIncharges && incharges.isError);
  const retry = () => {
    if (yearQuery.isError && (canReadSubjects || canReadIncharges)) void yearQuery.refetch();
    if (canReadSubjects && subjects.isError) void subjects.refetch();
    if (canReadIncharges && incharges.isError) void incharges.refetch();
  };
  if (!canReadSubjects && !canReadIncharges) return null;
  const totalSubjects = rows.reduce((sum, row) => sum + row.subjectAssignments.length, 0);
  const totalIncharges = rows.reduce((sum, row) => sum + row.classInchargeAssignments.length, 0);
  return <section className="staff-operational-report-section">
    <div className="staff-operational-report-title">
      <div><h3>Academic assignments</h3><p>{yearQuery.data?.academic_year?.name ?? "Current academic year"} · Active assignments only</p></div>
      <button type="button" className="staff-operational-report-export" onClick={() => assignmentCSV(rows, yearQuery.data?.academic_year.name ?? "Current academic year", canReadSubjects, canReadIncharges)} disabled={!year || isLoading || isError || rows.length === 0}><Download size={14}/> Export assignments CSV</button>
    </div>
    {year&&<div className="staff-operational-report-metrics">
      <article data-tone="info"><span>Assigned teachers</span><strong>{rows.length}</strong></article>
      {canReadSubjects && <article data-tone="info"><span>Subject assignments</span><strong>{totalSubjects}</strong></article>}
      {canReadIncharges && <article data-tone="info"><span>Class-in-charge assignments</span><strong>{totalIncharges}</strong></article>}
      <article data-tone="neutral"><span>Academic year</span><strong className="staff-operational-report-year">{yearQuery.data?.academic_year.name ?? "—"}</strong></article>
    </div>}
    {!configured && <p className="staff-operational-report-error" role="alert">Configure the school timezone before viewing date-sensitive assignment status.</p>}
    {configured && yearQuery.isSuccess&&!year&&<p className="staff-operational-report-empty">No current academic year is configured. Set a current academic year before viewing academic assignments.</p>}
    {isLoading && <p role="status">Loading academic assignment report…</p>}
    {isError && <p className="staff-operational-report-error" role="alert">Academic assignments could not be loaded. <button type="button" onClick={retry}>Retry</button></p>}
    {year && !isLoading && !isError && rows.length === 0 && <p className="staff-operational-report-empty">No active academic assignments were found for this academic year.</p>}
    {year && !isLoading && !isError && rows.length > 0 && <div className="staff-operational-report-table-wrap"><table><thead><tr><th>Staff username</th>{canReadSubjects && <th>Subject assignments</th>}{canReadIncharges && <th>Class-in-charge</th>}<th>Classes / sections</th>{canReadSubjects && <th>Distinct subjects</th>}</tr></thead><tbody>
      {rows.map(row => <tr key={row.principalID}><td>{row.username}</td>{canReadSubjects && <td>{row.subjectAssignments.length}</td>}{canReadIncharges && <td>{row.classInchargeAssignments.length}</td>}<td>{new Set([...row.subjectAssignments.map(item => item.section_id), ...row.classInchargeAssignments.map(item => item.section_id)]).size}</td>{canReadSubjects && <td>{new Set(row.subjectAssignments.map(item => item.subject_id)).size}</td>}</tr>)}
    </tbody></table></div>}
  </section>;
}

function QualificationsReport({ permissions }: Props) {
  const canRead = permissions.includes("users.read");
  const [recordType, setRecordType] = useState<"all" | "qualification" | "certification">("all");
  const [verificationStatus, setVerificationStatus] = useState<"" | "pending" | "verified" | "rejected">("");
  const [offset, setOffset] = useState(0);
  const [exporting, setExporting] = useState(false);
  const [exportError, setExportError] = useState("");
  const limit = 50;
  const queryClient = useQueryClient();
  const report = useQuery({
    queryKey: ["staff-operational-report", "qualifications", recordType, verificationStatus, offset],
    queryFn: ({ signal }) => getStaffQualificationsReport({ recordType, verificationStatus: verificationStatus || undefined, limit, offset }, signal),
    enabled: canRead,
  });
  const page = report.data?.report;
  useEffect(() => {
    const total = page?.total;
    if (total === undefined) return;
    const lastOffset = total === 0 ? 0 : Math.floor((total - 1) / limit) * limit;
    if (offset > lastOffset) {
      void queryClient.invalidateQueries({ queryKey: ["staff-operational-report", "qualifications", recordType, verificationStatus], refetchType: "none" });
      setOffset(lastOffset);
    }
  }, [page?.total, offset, queryClient, recordType, verificationStatus]);
  if (!canRead) return null;
  const exportRows = (rows: StaffQualificationReportRow[]) => exportCSV("staff-qualifications-certifications.csv", [
    ["Record type", "Employee code", "Staff name", "Record", "Institution / issuing organization", "Completion / issue date", "Expiry date", "Verification status"],
    ...rows.map(row => [row.record_type, row.employee_code, row.staff_name, row.record_name, row.organization, row.record_date, row.expiry_date, row.verification_status]),
  ]);
  const exportAll = async () => {
    if (!page || page.total === 0 || exporting) return;
    setExporting(true);
    setExportError("");
    try {
      const rows: StaffQualificationReportRow[] = [];
      let nextOffset = 0;
      while (nextOffset < page.total) {
        const result = await getStaffQualificationsReport({
          recordType,
          verificationStatus: verificationStatus || undefined,
          limit: 200,
          offset: nextOffset,
        });
        const batch = result.report;
        const expectedRows = Math.min(200, page.total - nextOffset);
        if (batch.limit !== 200 || batch.offset !== nextOffset || batch.total !== page.total ||
          batch.rows.length !== expectedRows) {
          throw new Error("The report page is incomplete or changed during export.");
        }
        const seen = new Set(rows.map(row => row.record_type + ":" + row.record_id));
        for (const row of batch.rows) {
          const key = row.record_type + ":" + row.record_id;
          if (!Number.isSafeInteger(row.record_id) || row.record_id <= 0 || seen.has(key)) {
            throw new Error("The report contains a duplicate or invalid record.");
          }
          seen.add(key);
        }
        rows.push(...batch.rows);
        nextOffset += batch.rows.length;
      }
      if (rows.length !== page.total) throw new Error("The report total changed while exporting.");
      exportRows(rows);
    } catch {
      setExportError("The complete report could not be exported. No partial CSV was created; please retry.");
    } finally {
      setExporting(false);
    }
  };
  const pending = (page?.counts ?? []).filter(item => item.verification_status === "pending").reduce((sum,item) => sum + item.count,0);
  const verified = (page?.counts ?? []).filter(item => item.verification_status === "verified").reduce((sum,item) => sum + item.count,0);
  const rejected = (page?.counts ?? []).filter(item => item.verification_status === "rejected").reduce((sum,item) => sum + item.count,0);
  return <section className="staff-operational-report-section">
    <div className="staff-operational-report-title">
      <div><h3>Qualifications & certifications</h3><p>Active employees only · Verification notes and credential references are not included.</p></div>
      <div className="staff-operational-report-actions"><StaffRefreshButton className="staff-operational-report-export" onClick={() => { void queryClient.invalidateQueries({ queryKey: ["staff-operational-report", "qualifications", recordType, verificationStatus] }); setOffset(0); }} disabled={exporting || report.isError} loading={report.isFetching}/><button type="button" className="staff-operational-report-export" onClick={() => void exportAll()} disabled={!page || page.total === 0 || exporting || report.isFetching || report.isError}><Download size={14}/> {exporting ? "Preparing CSV…" : "Export all matching CSV"}</button></div>
    </div>
    {exportError && <p className="staff-operational-report-error" role="alert">{exportError}</p>}
    <div className="staff-operational-report-filters">
      <label><FieldLabel label="Record type" status="none"/><select value={recordType} disabled={exporting || report.isFetching} onChange={event => { setRecordType(event.target.value as typeof recordType); setOffset(0); setExportError(""); }}><option value="all">All records</option><option value="qualification">Qualifications</option><option value="certification">Certifications</option></select></label>
      <label><FieldLabel label="Verification status" status="none"/><select value={verificationStatus} disabled={exporting || report.isFetching} onChange={event => { setVerificationStatus(event.target.value as typeof verificationStatus); setOffset(0); setExportError(""); }}><option value="">All statuses</option><option value="pending">Pending</option><option value="verified">Verified</option><option value="rejected">Rejected</option></select></label>
    </div>
    <div className="staff-operational-report-metrics">
      <article data-tone="info"><span>Matching records</span><strong>{page?.total ?? "—"}</strong></article>
      <article data-tone="warning"><span>Pending</span><strong>{page ? pending : "—"}</strong></article>
      <article data-tone="success"><span>Verified</span><strong>{page ? verified : "—"}</strong></article>
      <article data-tone="danger"><span>Rejected</span><strong>{page ? rejected : "—"}</strong></article>
    </div>
    {report.isLoading && <p role="status">Loading qualifications and certifications…</p>}
    {report.isError && <p className="staff-operational-report-error" role="alert">Qualifications report could not be loaded. <button type="button" onClick={() => void report.refetch()}>Retry</button></p>}
    {report.isSuccess && page?.rows.length === 0 && <p className="staff-operational-report-empty">{page.total === 0 ? "No qualification or certification records match these filters." : "No records on this page."}</p>}
    {report.isSuccess && !!page?.rows.length && <div className="staff-operational-report-table-wrap"><table><thead><tr><th>Employee</th><th>Record type</th><th>Record</th><th>Institution / organization</th><th>Completion / issue</th><th>Expiry</th><th>Status</th></tr></thead><tbody>
      {page.rows.map(row => <tr key={row.record_type + "-" + row.record_id}><td>{row.staff_name}<small>{row.employee_code}</small></td><td>{row.record_type === "qualification" ? "Qualification" : "Certification"}</td><td>{row.record_name}</td><td>{row.organization}</td><td>{row.record_date || "—"}</td><td>{row.expiry_date || "—"}</td><td><span className={"staff-operational-report-status " + row.verification_status}>{row.verification_status}</span></td></tr>)}
    </tbody></table></div>}
    {page && page.total > limit && <div className="staff-operational-report-pagination"><span>Showing {offset + 1}–{Math.min(offset + limit,page.total)} of {page.total}</span><button type="button" onClick={() => setOffset(Math.max(0,offset-limit))} disabled={offset===0 || report.isFetching || exporting}>Previous</button><button type="button" onClick={() => setOffset(offset+limit)} disabled={offset+limit>=page.total || report.isFetching || exporting}>Next</button></div>}
  </section>;
}

function ExperienceReport({ permissions }: Props) {
  const canRead=permissions.includes("users.read");
  const [employmentType,setEmploymentType]=useState<""|StaffExperienceReportRow["employment_type"]>("");
  const [currentOnly,setCurrentOnly]=useState(false);
  const [offset,setOffset]=useState(0);
  const [exporting,setExporting]=useState(false);
  const [exportError,setExportError]=useState("");
  const limit=50;
  const queryClient=useQueryClient();
  const report=useQuery({
    queryKey:["staff-operational-report","experience",employmentType,currentOnly,offset],
    queryFn:({signal})=>getStaffExperienceReport({employmentType:employmentType||undefined,currentOnly,limit,offset},signal),
    enabled:canRead,
  });
  const page=report.data?.report;
  useEffect(()=>{
    const total=page?.total;
    if(total===undefined)return;
    const lastOffset=total===0?0:Math.floor((total-1)/limit)*limit;
    if(offset>lastOffset){
      void queryClient.invalidateQueries({queryKey:["staff-operational-report","experience",employmentType,currentOnly],refetchType:"none"});
      setOffset(lastOffset);
    }
  },[page?.total,offset,queryClient,employmentType,currentOnly]);
  if(!canRead)return null;
  const current=(page?.counts??[]).filter(item=>item.is_current).reduce((sum,item)=>sum+item.count,0);
  const previous=(page?.counts??[]).filter(item=>!item.is_current).reduce((sum,item)=>sum+item.count,0);
  const exportRows=(rows:StaffExperienceReportRow[])=>exportCSV("staff-experience-report.csv",[
    ["Employee code","Staff name","Current designation","Employment status","Employer","Previous designation","Employment type","Start date","End date","Current role"],
    ...rows.map(row=>[row.employee_code,row.staff_name,row.designation,row.employment_status,row.employer_name,row.previous_designation,row.employment_type,row.start_date,row.end_date,row.is_current?"Yes":"No"]),
  ]);
  const exportAll=async()=>{
    if(!page||page.total===0||exporting)return;
    setExporting(true);setExportError("");
    try{
      const rows:StaffExperienceReportRow[]=[];let nextOffset=0;
      while(nextOffset<page.total){
        const result=await getStaffExperienceReport({employmentType:employmentType||undefined,currentOnly,limit:200,offset:nextOffset});
        const batch=result.report;
        const expectedRows=Math.min(200,page.total-nextOffset);
        if(batch.limit!==200||batch.offset!==nextOffset||batch.total!==page.total||batch.rows.length!==expectedRows){
          throw new Error("The report page is incomplete or changed during export.");
        }
        const seen=new Set(rows.map(row=>row.record_id));
        for(const row of batch.rows){
          if(!Number.isSafeInteger(row.record_id)||row.record_id<=0||seen.has(row.record_id)){
            throw new Error("The report contains a duplicate or invalid record.");
          }
          seen.add(row.record_id);
        }
        rows.push(...batch.rows);nextOffset+=batch.rows.length;
      }
      if(rows.length!==page.total)throw new Error("The report total changed while exporting.");
      exportRows(rows);
    }catch{
      setExportError("The complete report could not be exported. No partial CSV was created; please retry.");
    }finally{setExporting(false);}
  };
  return <section className="staff-operational-report-section">
    <div className="staff-operational-report-title">
      <div><h3>Staff experience history</h3><p>School-wide employment history, including inactive employees. Free-text descriptions are excluded.</p></div>
      <div className="staff-operational-report-actions"><StaffRefreshButton className="staff-operational-report-export" onClick={()=>{void queryClient.invalidateQueries({queryKey:["staff-operational-report","experience",employmentType,currentOnly]});setOffset(0);}} disabled={exporting||report.isError} loading={report.isFetching}/><button type="button" className="staff-operational-report-export" onClick={()=>void exportAll()} disabled={!page||page.total===0||exporting||report.isFetching||report.isError}><Download size={14}/> {exporting?"Preparing CSV…":"Export all matching CSV"}</button></div>
    </div>
    {exportError&&<p className="staff-operational-report-error" role="alert">{exportError}</p>}
    <div className="staff-operational-report-filters">
      <label><FieldLabel label="Employment type" status="none"/><select value={employmentType} disabled={exporting || report.isFetching} onChange={event=>{setEmploymentType(event.target.value as typeof employmentType);setOffset(0);setExportError("");}}>
        <option value="">All employment types</option><option value="permanent">Permanent</option><option value="contract">Contract</option><option value="part_time">Part time</option><option value="temporary">Temporary</option><option value="internship">Internship</option><option value="other">Other</option>
      </select></label>
      <label><FieldLabel label="Experience status" status="none"/><select value={currentOnly?"current":"all"} disabled={exporting || report.isFetching} onChange={event=>{setCurrentOnly(event.target.value==="current");setOffset(0);setExportError("");}}><option value="all">All history</option><option value="current">Current roles only</option></select></label>
    </div>
    <div className="staff-operational-report-metrics">
      <article data-tone="info"><span>Matching records</span><strong>{page?.total??"—"}</strong></article>
      <article data-tone="success"><span>Current roles</span><strong>{page?current:"—"}</strong></article>
      <article data-tone="neutral"><span>Previous roles</span><strong>{page?previous:"—"}</strong></article>
      <article data-tone="info"><span>Employees on page</span><strong>{page?new Set(page.rows.map(row=>row.staff_principal_id)).size:"—"}</strong></article>
    </div>
    {report.isLoading&&<p role="status">Loading staff experience report…</p>}
    {report.isError&&<p className="staff-operational-report-error" role="alert">Staff experience report could not be loaded. <button type="button" onClick={()=>void report.refetch()}>Retry</button></p>}
    {report.isSuccess&&page?.rows.length===0&&<p className="staff-operational-report-empty">{page.total===0?"No experience records match these filters.":"No records on this page."}</p>}
    {report.isSuccess&&!!page?.rows.length&&<div className="staff-operational-report-table-wrap"><table><thead><tr><th>Employee</th><th>Current designation</th><th>Employer</th><th>Previous designation</th><th>Employment type</th><th>From</th><th>To</th><th>Record status</th></tr></thead><tbody>
      {page.rows.map(row=><tr key={row.record_id}><td>{row.staff_name}<small>{row.employee_code}</small></td><td>{row.designation}</td><td>{row.employer_name}</td><td>{row.previous_designation}</td><td>{row.employment_type.replace("_"," ")}</td><td>{row.start_date}</td><td>{row.is_current?"Present":row.end_date||"—"}</td><td><span className={"staff-operational-report-status " + row.employment_status}>{row.employment_status}</span></td></tr>)}
    </tbody></table></div>}
    {page&&page.total>limit&&<div className="staff-operational-report-pagination"><span>Showing {offset+1}–{Math.min(offset+limit,page.total)} of {page.total}</span><button type="button" onClick={()=>setOffset(Math.max(0,offset-limit))} disabled={offset===0||report.isFetching||exporting}>Previous</button><button type="button" onClick={()=>setOffset(offset+limit)} disabled={offset+limit>=page.total||report.isFetching||exporting}>Next</button></div>}
  </section>;
}

export function StaffOperationalReportsWorkspace({ permissions }: Props) {
  const canReadAttendance = permissions.includes("staff.attendance.read");
  const canReadLeave = permissions.includes("staff.leave.read");
  const { timeZone, configured } = useSchoolTimezone();
  const currentMonth = configured && timeZone ? schoolDateValueForTimezone(timeZone).slice(0, 7) : "";
  const [month, setMonth] = useState("");
  useEffect(() => { if (currentMonth) setMonth(value => value || currentMonth); }, [currentMonth]);
  const validMonth = /^\d{4}-(0[1-9]|1[0-2])$/.test(month) && Number(month.slice(0, 4)) >= 1;
  const safeMonth = validMonth ? month : "";
  const bounds = useMemo(() => monthBounds(safeMonth), [safeMonth]);
  const attendance = useQuery({
    queryKey: ["staff-operational-report", "attendance", month],
    queryFn: async ({ signal }) => ({ month, data: await getAllMonthlyStaffAttendance(month, signal) }),
    enabled: canReadAttendance && configured && validMonth,
  });
  const leave = useQuery({
    queryKey: ["staff-operational-report", "leave", month],
    queryFn: ({ signal }) => getAllStaffLeaveRequests({ fromDate: bounds.from, toDate: bounds.to }, signal),
    enabled: canReadLeave && configured && validMonth,
  });

  return <section className="staff-operational-reports">
    {(canReadAttendance || canReadLeave) && <div className="staff-operational-reports-toolbar">
      <div><h2>Attendance & leave reports</h2><p>Monthly operational records, loaded only when the viewer has the matching read permission.</p></div>
      <label><FieldLabel label="Report month" status="none"/><input type="month" value={month} disabled={!configured} onChange={event => setMonth(event.target.value)} aria-label="Select attendance and leave report month"/></label>
    </div>}
    {(canReadAttendance || canReadLeave) && !configured && <p className="staff-operational-report-error" role="alert">Configure the school timezone before loading date-based reports.</p>}
    {(canReadAttendance || canReadLeave) && configured && !validMonth && <p className="staff-operational-report-error" role="alert">Select a valid report month to load attendance and leave records.</p>}
    {!canReadAttendance && !canReadLeave && <p className="staff-operational-report-denied" role="status">Attendance and leave reports are hidden because you do not have their read permissions.</p>}
    {(permissions.includes("teacher_assignments.read") || permissions.includes("class_incharge_assignments.read")) && <div className="staff-operational-report-panel"><AssignmentReport permissions={permissions}/></div>}
    {permissions.includes("users.read") && <div className="staff-operational-report-panel"><QualificationsReport permissions={permissions}/></div>}
    {permissions.includes("users.read") && <div className="staff-operational-report-panel"><ExperienceReport permissions={permissions}/></div>}
    {canReadAttendance && <div className="staff-operational-report-panel">
      <div className="staff-operational-report-panel-heading"><strong>Attendance</strong><StaffRefreshButton onClick={() => void attendance.refetch()} loading={attendance.isFetching}/></div>
      {attendance.isLoading && <p role="status">Loading attendance report…</p>}
      {attendance.isError && <p className="staff-operational-report-error" role="alert">Attendance report could not be loaded. <button type="button" onClick={() => void attendance.refetch()}>Retry</button></p>}
      {attendance.isSuccess && <AttendanceReport rows={attendance.data.data} month={month}/>}
    </div>}
    {canReadLeave && <div className="staff-operational-report-panel">
      <div className="staff-operational-report-panel-heading"><strong>Leave</strong><StaffRefreshButton onClick={() => void leave.refetch()} loading={leave.isFetching}/></div>
      {leave.isLoading && <p role="status">Loading leave report…</p>}
      {leave.isError && <p className="staff-operational-report-error" role="alert">Leave report could not be loaded. <button type="button" onClick={() => void leave.refetch()}>Retry</button></p>}
      {leave.isSuccess && <LeaveReport rows={leave.data} month={month}/>}
    </div>}
  </section>;
}
