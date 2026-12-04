import { useEffect, useRef, useState, type FormEvent } from "react";
import { useDebouncedValue } from "../../../shared/hooks/useDebouncedValue";
import { CalendarDays, Check, ClipboardList, Plus, Search, Settings2, X } from "lucide-react";
import { StaffRefreshButton } from "./StaffRefreshButton";
import { ApiError } from "../../../lib/api";
import { notifyToast } from "../../../shared/notifications";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { DatePicker } from "../../../shared/components/DatePicker";
import { Modal } from "../../../shared/components/Modal";
import { Select } from "../../../shared/components/Select";
import { SCHOOL_HOLIDAY_CATEGORIES, type SchoolHoliday, type SchoolHolidayCategory, type StaffLeaveType, type StaffRecord } from "../api";
import {
 useCancelStaffLeaveRequestMutation, useCreateStaffLeaveRequestMutation, useDecideStaffLeaveRequestMutation,
 useSaveSchoolHolidayMutation, useSaveStaffLeaveTypeMutation, useSchoolHolidaysQuery,
 useStaffLeaveRequestsQuery, useStaffLeaveTypesQuery, useHolidayAcademicYearsQuery,
} from "../queries";
import "./StaffLeaveWorkspace.css";

type Props={permissions:string[];staff:StaffRecord[];canReadStaff:boolean;staffLoading?:boolean;staffError?:boolean;onRetryStaff?:()=>void};
type Duration="full_day"|"half_day";
function errorText(error:unknown,fallback:string){return error instanceof ApiError?error.message:fallback;}
function holidayCategoryLabel(category:SchoolHolidayCategory){return SCHOOL_HOLIDAY_CATEGORIES.find(item=>item.value===category)?.label??"Other";}
function formatHolidayDate(value:string){
 const [year,month,day]=value.slice(0,10).split("-").map(Number);
 return new Intl.DateTimeFormat("en-IN",{day:"numeric",month:"short",year:"numeric"}).format(new Date(year,month-1,day));
}
function holidayDurationDays(start:string,end:string){
 const [sy,sm,sd]=start.slice(0,10).split("-").map(Number);
 const [ey,em,ed]=end.slice(0,10).split("-").map(Number);
 return Math.round((Date.UTC(ey,em-1,ed)-Date.UTC(sy,sm-1,sd))/86400000)+1;
}

type StaffSelectOption={value:string;label:string;searchText:string};
function StaffMemberCombobox({options,value,onChange,invalid,describedBy}:{options:StaffSelectOption[];value:string;onChange:(value:string)=>void;invalid?:boolean;describedBy?:string}){
 const [query,setQuery]=useState("");
 const [open,setOpen]=useState(false);
 const rootRef=useRef<HTMLDivElement>(null);
 const inputRef=useRef<HTMLInputElement>(null);
 const selected=options.find(item=>item.value===value);
 const filtered=options.filter(item=>item.searchText.toLocaleLowerCase().includes(query.trim().toLocaleLowerCase()));
 useEffect(()=>{if(!open)setQuery(selected?.label??"");},[value,selected?.label,open]);
 useEffect(()=>{
  if(!open)return;
  const closeOutside=(event:PointerEvent)=>{if(event.target instanceof Node&&!rootRef.current?.contains(event.target))setOpen(false);};
  const closeEscape=(event:KeyboardEvent)=>{if(event.key==="Escape"){event.preventDefault();setOpen(false);inputRef.current?.focus();}};
  document.addEventListener("pointerdown",closeOutside);
  document.addEventListener("keydown",closeEscape,true);
  return()=>{document.removeEventListener("pointerdown",closeOutside);document.removeEventListener("keydown",closeEscape,true);};
 },[open]);
 function choose(option:StaffSelectOption){onChange(option.value);setQuery(option.label);setOpen(false);inputRef.current?.focus();}
 return <div className="staff-member-combobox" ref={rootRef}>
  <input ref={inputRef} type="text" role="combobox" aria-label="Staff member" aria-autocomplete="list" aria-expanded={open} aria-controls="staff-member-options" aria-invalid={invalid||undefined} aria-describedby={describedBy} value={query} placeholder="Search name, employee code or designation" autoComplete="off" onFocus={()=>setOpen(true)} onClick={()=>setOpen(true)} onChange={event=>{setQuery(event.target.value);setOpen(true);if(value)onChange("");}} onKeyDown={event=>{if(event.key==="ArrowDown"&&filtered.length){event.preventDefault();rootRef.current?.querySelector<HTMLButtonElement>("[role=option]")?.focus();}else if(event.key==="Enter"&&open&&filtered.length===1){event.preventDefault();choose(filtered[0]);}}}/>
  {open&&<div className="staff-member-combobox-options" id="staff-member-options" role="listbox" aria-label="Staff members">
   {filtered.length?filtered.map((option,index)=><button key={option.value} type="button" role="option" aria-selected={option.value===value} onClick={()=>choose(option)} onKeyDown={event=>{if(event.key==="ArrowDown"){event.preventDefault();rootRef.current?.querySelectorAll<HTMLButtonElement>("[role=option]")[index+1]?.focus();}else if(event.key==="ArrowUp"){event.preventDefault();if(index===0)inputRef.current?.focus();else rootRef.current?.querySelectorAll<HTMLButtonElement>("[role=option]")[index-1]?.focus();}else if(event.key==="Escape"){event.preventDefault();setOpen(false);inputRef.current?.focus();}else if(event.key==="Enter"){event.preventDefault();choose(option);}}}>{option.label}</button>):<p role="status">No matching staff members found.</p>}
  </div>}
 </div>;
}

export function StaffLeaveWorkspace({permissions,staff,canReadStaff,staffLoading=false,staffError=false,onRetryStaff}:Props){
 const canRead=permissions.includes("staff.leave.read");
 // Leave types are a centrally maintained catalogue; schools cannot mutate it.
 const canManageTypes=false;
 const canManageRequests=permissions.includes("staff.leave.manage_requests");
 const canDecide=permissions.includes("staff.leave.decide");
 const canReadHolidays=permissions.includes("staff.holidays.read");
 const canManageHolidays=permissions.includes("staff.holidays.manage");
 const [pane,setPane]=useState<"requests"|"types"|"holidays">("requests");
 const [status,setStatus]=useState("pending");
 const [requestPage,setRequestPage]=useState(1);
 const requestPageSize=50;
 const [requestStaffID,setRequestStaffID]=useState("");
 const [filterStaffID,setFilterStaffID]=useState("0");
 const [filterLeaveTypeID,setFilterLeaveTypeID]=useState("0");
 const [requestAcademicYearID,setRequestAcademicYearID]=useState("0");
 const [requestSearch,setRequestSearch]=useState("");
 const debouncedRequestSearch=useDebouncedValue(requestSearch.trim());
 const [fromDate,setFromDate]=useState("");
 const [toDate,setToDate]=useState("");
 const [leaveTypeID,setLeaveTypeID]=useState("");
 const [startDate,setStartDate]=useState("");
 const [endDate,setEndDate]=useState("");
 const [duration,setDuration]=useState<Duration>("full_day");
 const [halfDaySession,setHalfDaySession]=useState("first_half");
 const [reason,setReason]=useState("");
 const [errors,setErrors]=useState<Record<string,string>>({});
 const [requestFormError,setRequestFormError]=useState("");
 const [requestModalOpen,setRequestModalOpen]=useState(false);
 const [requestConfirmOpen,setRequestConfirmOpen]=useState(false);
 const [requestCloseConfirmOpen,setRequestCloseConfirmOpen]=useState(false);
 const [holidayConfirmOpen,setHolidayConfirmOpen]=useState(false);
 const [holidayCloseConfirmOpen,setHolidayCloseConfirmOpen]=useState(false);
 const [typeFormError,setTypeFormError]=useState("");
 const [holidayFormError,setHolidayFormError]=useState("");
 const [typeName,setTypeName]=useState("");
 const [typeFieldError,setTypeFieldError]=useState("");
 const [editingTypeID,setEditingTypeID]=useState<number|null>(null);
 const [typeToDeactivate,setTypeToDeactivate]=useState<StaffLeaveType|null>(null);
 const [isPaid,setIsPaid]=useState(true);
 const [requiresApproval,setRequiresApproval]=useState(true);
 const [typeIsActive,setTypeIsActive]=useState(true);
 const [holidayModalOpen,setHolidayModalOpen]=useState(false);
 const [holidayAcademicYearID,setHolidayAcademicYearID]=useState("");
 const [holidayDate,setHolidayDate]=useState("");
 const [holidayEndDate,setHolidayEndDate]=useState("");
 const [holidayName,setHolidayName]=useState("");
 const [holidayCategory,setHolidayCategory]=useState<SchoolHolidayCategory|"">("");
 const [holidayDescription,setHolidayDescription]=useState("");
 const [holidayEditingID,setHolidayEditingID]=useState<number|null>(null);
 const [holidayEditingIsActive,setHolidayEditingIsActive]=useState(true);
 const [holidayToDeactivate,setHolidayToDeactivate]=useState<SchoolHoliday|null>(null);
 const [holidayToReactivate,setHolidayToReactivate]=useState<SchoolHoliday|null>(null);
 const [holidayFieldErrors,setHolidayFieldErrors]=useState<Record<string,string>>({});
 const [decisionTarget,setDecisionTarget]=useState<{id:number;decision:"approve"|"reject"}|null>(null);
 const [decisionComment,setDecisionComment]=useState("");
 const [decisionCommentError,setDecisionCommentError]=useState("");
 const [decisionError,setDecisionError]=useState("");
 const [cancelTarget,setCancelTarget]=useState<number|null>(null);
 const writeLocks=useRef({leaveRequest:false,leaveType:false,decision:false,cancel:false,holiday:false});
 useEffect(()=>{
  if(!canDecide)setDecisionTarget(null);
  if(!canManageRequests)setCancelTarget(null);
  if(!canManageTypes){setTypeToDeactivate(null);setEditingTypeID(null);}
  if(!canManageHolidays){setHolidayToDeactivate(null);setHolidayToReactivate(null);setHolidayEditingID(null);}
 },[canDecide,canManageRequests,canManageTypes,canManageHolidays]);
 const types=useStaffLeaveTypesQuery(canRead);
 const holidayAcademicYears=useHolidayAcademicYearsQuery(canRead||canReadHolidays||canManageHolidays);
 const requestAcademicYear=holidayAcademicYears.data?.data.find(item=>String(item.id)===requestAcademicYearID)??null;
 const fromDateError = !fromDate && Boolean(toDate)
  ? "Select both a From date and a To date to filter by date range."
  : "";
 const toDateError = fromDate && !toDate
  ? "Select both a From date and a To date to filter by date range."
  : fromDate && toDate && fromDate > toDate
   ? "The To date must be on or after the From date."
   : "";
 const validDateRange=(!fromDate&&!toDate)||(Boolean(fromDate&&toDate)&&fromDate<=toDate);
 const requestFromDate=requestAcademicYear?(fromDate>requestAcademicYear.starts_on?fromDate:requestAcademicYear.starts_on):fromDate;
 const requestToDate=requestAcademicYear?(toDate&&toDate<requestAcademicYear.ends_on?toDate:requestAcademicYear.ends_on):toDate;
 const validRequestDateRange=validDateRange&&(!requestFromDate||!requestToDate||requestFromDate<=requestToDate);
 const requests=useStaffLeaveRequestsQuery({status,staffPrincipalID:Number(filterStaffID)||undefined,leaveTypeID:Number(filterLeaveTypeID)||undefined,search:debouncedRequestSearch||undefined,fromDate:requestFromDate||undefined,toDate:requestToDate||undefined,page:requestPage,pageSize:requestPageSize},canRead&&validRequestDateRange);
 useEffect(()=>{
  const total=requests.data?.pagination?.total;
  if(total===undefined)return;
  const lastPage=Math.max(1,Math.ceil(total/requestPageSize));
  if(requestPage>lastPage)setRequestPage(lastPage);
 },[requests.data?.pagination?.total,requestPage,requestPageSize]);
 const holidayAcademicYear=holidayAcademicYears.data?.data.find(item=>String(item.id)===holidayAcademicYearID)??null;
 useEffect(()=>{
  const years=holidayAcademicYears.data?.data??[];
  if(!years.length){setHolidayAcademicYearID("");return;}
  if(!years.some(item=>String(item.id)===holidayAcademicYearID)){
   const preferred=years.find(item=>item.is_current)??years[0];
   setHolidayAcademicYearID(String(preferred.id));
  }
 },[holidayAcademicYears.data?.data,holidayAcademicYearID]);
 const holidays=useSchoolHolidaysQuery(holidayAcademicYear?.id??0,holidayAcademicYear?.starts_on??"",holidayAcademicYear?.ends_on??"",Boolean(holidayAcademicYear)&&(canReadHolidays||canManageHolidays),canManageHolidays);
 const createRequest=useCreateStaffLeaveRequestMutation();
 const saveType=useSaveStaffLeaveTypeMutation();
 const decide=useDecideStaffLeaveRequestMutation();
 const cancel=useCancelStaffLeaveRequestMutation();
 const saveHoliday=useSaveSchoolHolidayMutation();
 const holidayRows=[...(holidays.data?.data??[])].sort((a,b)=>a.start_date.localeCompare(b.start_date)||a.end_date.localeCompare(b.end_date)||a.name.localeCompare(b.name));
 const activeStaff=staff.filter(item=>item.employment_status==="active"&&item.profile_complete===true);
 const activeTypes=types.data?.data.filter(item=>item.is_active)??[];
 const requestStaffOptions=activeStaff.map(item=>{const name=item.full_name||item.username;const code=item.employee_code||"No code";return {value:String(item.principal_id),label:name+" · "+code,searchText:[name,code,item.designation||""].join(" ")};});
 const filterStaffOptions=[{value:"0",label:"All staff"},...staff.map(item=>({value:String(item.principal_id),label:(item.full_name||item.username)+" · "+(item.employee_code||"No code")}))];
 const typeOptions=activeTypes.map(item=>({value:String(item.id),label:item.name}));
 const requestTypeOptions=[{value:"0",label:"All leave types"},...(types.data?.data??[]).map(item=>({value:String(item.id),label:item.name}))];
 const requestAcademicYearOptions=[{value:"0",label:"All Academic Years"},...(holidayAcademicYears.data?.data??[]).map(item=>({value:String(item.id),label:item.name+" · "+item.starts_on+" to "+item.ends_on}))];
 const statusOptions=[{value:"",label:"All statuses"},{value:"pending",label:"Pending"},{value:"approved",label:"Approved"},{value:"rejected",label:"Rejected"},{value:"cancelled",label:"Cancelled"}];
 const busy=createRequest.isPending||saveType.isPending||decide.isPending||cancel.isPending||saveHoliday.isPending;

 function resetRequestForm(){
  setRequestStaffID("");setLeaveTypeID("");setStartDate("");setEndDate("");setDuration("full_day");setHalfDaySession("first_half");setReason("");setErrors({});setRequestFormError("");
 }
 function requestFormDirty(){return Boolean(requestStaffID||leaveTypeID||startDate||endDate||reason.trim()||duration!=="full_day"||halfDaySession!=="first_half");}
 function closeRequestModal(){
  if(createRequest.isPending)return;
  if(requestFormDirty()){setRequestCloseConfirmOpen(true);return;}
  setRequestModalOpen(false);resetRequestForm();
 }
 async function submitRequest(event:FormEvent<HTMLFormElement>){
  event.preventDefault();if(!canManageRequests||!canReadStaff)return;const next:Record<string,string>={};
  if(!requestStaffID)next.staff="Select one employee.";
  if(!leaveTypeID)next.leave_type="Select a leave type.";
  if(!startDate)next.start_date="Select a start date.";
  if(!endDate)next.end_date="Select an end date.";
  if(startDate&&endDate&&endDate<startDate)next.end_date="End date must be on or after the start date.";
  if(duration==="half_day"&&startDate!==endDate)next.duration="Half-day leave must cover one date only.";
  if(!reason.trim())next.reason="Enter the reason for leave.";
  if(reason.trim().length>1000)next.reason="Reason must be 1,000 characters or fewer.";
  setErrors(next);setRequestFormError("");if(Object.keys(next).length)return;
  setRequestConfirmOpen(true);
 }
 async function confirmRequest(){
  if(!canManageRequests||!canReadStaff||!requestConfirmOpen||writeLocks.current.leaveRequest)return;
  writeLocks.current.leaveRequest=true;
  try{
   await createRequest.mutateAsync({staff_principal_id:Number(requestStaffID),leave_type_id:Number(leaveTypeID),start_date:startDate,end_date:endDate,duration_type:duration,...(duration==="half_day"?{half_day_session:halfDaySession as "first_half"|"second_half"}:{}),reason:reason.trim()});
   notifyToast("success","Leave request created and sent for approval.");
   setRequestConfirmOpen(false);setRequestModalOpen(false);resetRequestForm();
  }catch(e){setRequestConfirmOpen(false);setRequestFormError(errorText(e,"Unable to create leave request. Check the dates and try again."));}
  finally{writeLocks.current.leaveRequest=false;}
 }
 async function submitType(event:FormEvent<HTMLFormElement>){
  event.preventDefault();if(!canManageTypes)return;const name=typeName.trim();if(name.length<2||name.length>100){setTypeFieldError("Leave type name must be 2–100 characters.");return;}
  if(writeLocks.current.leaveType)return;writeLocks.current.leaveType=true;
  try{await saveType.mutateAsync({id:editingTypeID??undefined,name,is_paid:isPaid,requires_approval:requiresApproval,is_active:typeIsActive});notifyToast("success",editingTypeID?"Leave type updated.":"Leave type created.");setTypeName("");setTypeFormError("");setTypeFieldError("");setEditingTypeID(null);setIsPaid(true);setRequiresApproval(true);setTypeIsActive(true);}
  catch(e){setTypeFormError(errorText(e,"Unable to save leave type."));}
  finally{writeLocks.current.leaveType=false;}
 }
 function resetHolidayForm(){
  setHolidayDate("");setHolidayEndDate("");setHolidayName("");setHolidayCategory("");setHolidayDescription("");
  setHolidayEditingID(null);setHolidayEditingIsActive(true);setHolidayFieldErrors({});setHolidayFormError("");
 }
 function closeHolidayModal(){
  if(saveHoliday.isPending)return;
  const originalHoliday=holidayEditingID===null?null:holidayRows.find(item=>item.id===holidayEditingID)??null;
  const dirty=originalHoliday?holidayDate!==originalHoliday.start_date||holidayEndDate!==originalHoliday.end_date||holidayName.trim()!==originalHoliday.name||holidayCategory!==originalHoliday.category||(holidayDescription.trim()||"")!==(originalHoliday.description??""):Boolean(holidayDate||holidayEndDate||holidayName.trim()||holidayCategory||holidayDescription.trim());
  if(dirty){setHolidayCloseConfirmOpen(true);return;}
  setHolidayModalOpen(false);resetHolidayForm();
 }
 async function submitHoliday(event:FormEvent<HTMLFormElement>){
  event.preventDefault();if(!canManageHolidays)return;const next:Record<string,string>={};if(!holidayAcademicYear)next.academic_year="Select an Academic Year.";if(!holidayDate)next.start_date="Select the start date.";if(!holidayEndDate)next.end_date="Select an end date.";if(holidayDate&&holidayEndDate&&holidayEndDate<holidayDate)next.end_date="End date must be on or after the start date.";if(holidayDate&&holidayAcademicYear&&(holidayDate<holidayAcademicYear.starts_on||holidayDate>holidayAcademicYear.ends_on))next.start_date="Start date must be within the selected Academic Year.";if(holidayEndDate&&holidayAcademicYear&&(holidayEndDate<holidayAcademicYear.starts_on||holidayEndDate>holidayAcademicYear.ends_on))next.end_date="End date must be within the selected Academic Year.";if(!holidayCategory)next.category="Select a holiday category.";if(holidayName.trim().length<2)next.name="Enter a holiday name (at least 2 characters).";setHolidayFieldErrors(next);if(Object.keys(next).length)return;
  setHolidayConfirmOpen(true);
 }
 async function confirmHoliday(){
  if(!canManageHolidays||!holidayConfirmOpen||writeLocks.current.holiday)return;
  writeLocks.current.holiday=true;
  try{await saveHoliday.mutateAsync({id:holidayEditingID??undefined,academic_year_id:Number(holidayAcademicYearID),holiday_date:holidayDate,start_date:holidayDate,end_date:holidayEndDate,name:holidayName.trim(),category:holidayCategory||"other",description:holidayDescription.trim()||null,is_active:holidayEditingID===null?true:holidayEditingIsActive});notifyToast("success",holidayEditingID?"School holiday updated.":"School holiday saved.");setHolidayConfirmOpen(false);setHolidayDate("");setHolidayEndDate("");setHolidayName("");setHolidayCategory("");setHolidayDescription("");setHolidayEditingID(null);setHolidayEditingIsActive(true);setHolidayFieldErrors({});setHolidayFormError("");setHolidayModalOpen(false);}
  catch(e){setHolidayConfirmOpen(false);setHolidayFormError(errorText(e,"Unable to save holiday. Check for a duplicate entry."));}
  finally{writeLocks.current.holiday=false;}
 }
 async function confirmDecision(){
  if(!decisionTarget)return;
  if(!canDecide){setDecisionTarget(null);return;}
  if(decisionTarget.decision==="reject"&&!decisionComment.trim()){setDecisionCommentError("A comment is required when rejecting a request.");return;}
  if(writeLocks.current.decision)return;writeLocks.current.decision=true;
  setDecisionCommentError("");setDecisionError("");
  try{await decide.mutateAsync({requestID:decisionTarget.id,decision:decisionTarget.decision,...(decisionComment.trim()?{comment:decisionComment.trim()}:{})});notifyToast("success",decisionTarget.decision==="approve"?"Leave request approved.":"Leave request rejected.");setDecisionTarget(null);setDecisionComment("");setDecisionCommentError("");setDecisionError("");}
  catch(e){setDecisionError(errorText(e,"Unable to save the leave decision."));}
  finally{writeLocks.current.decision=false;}
 }
 async function confirmCancel(){
  if(cancelTarget===null)return;
  if(!canManageRequests){setCancelTarget(null);return;}
  if(writeLocks.current.cancel)return;writeLocks.current.cancel=true;
  try{
   await cancel.mutateAsync(cancelTarget);
   notifyToast("success","Leave request cancelled.");
   setCancelTarget(null);
  }catch(e){notifyToast("error",errorText(e,"Unable to cancel the leave request."));}
  finally{writeLocks.current.cancel=false;}
 }
 const canShowRequests=canRead;
 const panes=[...(canShowRequests?[{id:"requests" as const,label:"Leave requests",icon:ClipboardList}]:[]),...(canRead&&canManageTypes?[{id:"types" as const,label:"Leave types",icon:Settings2}]:[]),...(canReadHolidays||canManageHolidays?[{id:"holidays" as const,label:"Holiday calendar",icon:CalendarDays}]:[])];
 const activePane=panes.some(item=>item.id===pane)?pane:(panes[0]?.id??"requests");

 return <section className="staff-leave-workspace">
  <div className="staff-leave-heading"><div><h2>Leave & Holidays</h2><p>Manage staff leave applications, approval decisions and the school holiday calendar.</p></div></div>
  <nav className="staff-leave-subtabs" aria-label="Leave and holiday views">{panes.map(item=><button type="button" key={item.id} className={activePane===item.id?"active":""} onClick={()=>setPane(item.id)}><item.icon size={15}/>{item.label}</button>)}</nav>

  {activePane==="requests"&&<div className="staff-leave-grid">
   {canManageRequests&&!canReadStaff&&<p className="staff-leave-note" role="status">Creating a leave request on behalf of an employee also requires Staff Directory read access so an authorized employee can be selected. Your leave viewing and decision permissions remain available.</p>}
   {canManageRequests&&canReadStaff&&staffLoading&&<p className="staff-leave-note" role="status">Loading eligible staff members…</p>}
   {canManageRequests&&canReadStaff&&staffError&&<p className="staff-leave-error" role="alert">Unable to load the staff directory for on-behalf submission. <button type="button" onClick={onRetryStaff}>Try again</button></p>}
   {canManageRequests&&canReadStaff&&!staffLoading&&!staffError&&activeStaff.length===0&&<p className="staff-leave-note" role="status">No eligible active staff members are available for a new leave request. Check that an active staff profile with a completed profile is available.</p>}
   <div className="staff-leave-panel staff-leave-list-panel">
    <div className="staff-leave-list-heading"><h3>Applications</h3><div className="staff-leave-list-actions">{canManageRequests&&canReadStaff&&!staffLoading&&!staffError&&activeStaff.length>0&&<button type="button" className="primary" onClick={()=>{resetRequestForm();setRequestModalOpen(true);}}><Plus size={15}/> New request on behalf of staff</button>}<StaffRefreshButton className="staff-secondary-button" onClick={()=>void requests.refetch()} disabled={!validRequestDateRange} loading={requests.isFetching}/></div></div>
    <label className="staff-leave-search"><span className="search"><Search size={16} aria-hidden="true"/><input type="search" maxLength={100} value={requestSearch} onChange={event=>{setRequestSearch(event.target.value);setRequestPage(1);}} placeholder="Search staff, employee code, leave type or reason" aria-label="Search leave requests"/></span></label>
    {holidayAcademicYears.isPending&&<p className="staff-leave-note" role="status">Loading Academic Year filter options…</p>}
    {holidayAcademicYears.isError&&<p className="staff-leave-error" role="alert">Unable to load Academic Year filter options. <button type="button" onClick={()=>void holidayAcademicYears.refetch()}>Try again</button></p>}
    <div className="staff-leave-filters">
     <label><FieldLabel label="Status" status="none"/><Select value={status} onChange={value=>{setStatus(value);setRequestPage(1);}} ariaLabel="Leave request status" options={statusOptions}/></label>
     <label><FieldLabel label="Staff" status="none"/><Select value={filterStaffID} onChange={value=>{setFilterStaffID(value);setRequestPage(1);}} ariaLabel="Filter by staff" options={filterStaffOptions}/></label>
     <label><FieldLabel label="Leave type" status="none"/><Select value={filterLeaveTypeID} onChange={value=>{setFilterLeaveTypeID(value);setRequestPage(1);}} ariaLabel="Filter leave requests by type" options={requestTypeOptions}/></label>
     <label><FieldLabel label="Academic Year" status="none"/><Select value={requestAcademicYearID} onChange={value=>{setRequestAcademicYearID(value);setRequestPage(1);}} ariaLabel="Filter leave requests by Academic Year" options={requestAcademicYearOptions} disabled={holidayAcademicYears.isPending||holidayAcademicYears.isError}/></label>
     <label><FieldLabel label="From date" status="none"/><DatePicker value={fromDate} onChange={value=>{setFromDate(value);setRequestPage(1);}} ariaLabel="Leave requests from date" placeholder="Any start date" invalid={Boolean(fromDateError)} describedBy={fromDateError?"leave-filter-from-date-error":undefined}/>{fromDateError&&<small id="leave-filter-from-date-error" className="app-field-error" role="alert">{fromDateError}</small>}</label>
     <label><FieldLabel label="To date" status="none"/><DatePicker value={toDate} onChange={value=>{setToDate(value);setRequestPage(1);}} ariaLabel="Leave requests to date" placeholder="Any end date" invalid={Boolean(toDateError)} describedBy={toDateError?"leave-filter-to-date-error":undefined}/>{toDateError&&<small id="leave-filter-to-date-error" className="app-field-error" role="alert">{toDateError}</small>}</label>
    </div>
    {!validRequestDateRange&&validDateRange&&<p className="staff-leave-error" role="alert">The selected date range does not overlap the chosen Academic Year.</p>}
    {(status!=="pending"||filterStaffID!=="0"||filterLeaveTypeID!=="0"||requestAcademicYearID!=="0"||requestSearch.trim()||fromDate||toDate)&&<div className="staff-leave-filter-actions"><button type="button" className="staff-secondary-button" onClick={()=>{setStatus("pending");setFilterStaffID("0");setFilterLeaveTypeID("0");setRequestAcademicYearID("0");setRequestSearch("");setFromDate("");setToDate("");setRequestPage(1);}}>Clear filters</button></div>}
    {validRequestDateRange&&requests.isPending&&<p role="status">Loading leave requests…</p>}
    {validRequestDateRange&&requests.isError&&<p className="staff-leave-error" role="alert">Unable to load leave requests. <button type="button" onClick={()=>void requests.refetch()}>Try again</button></p>}
    {validRequestDateRange&&requests.isSuccess&&requests.data.data.length===0&&<p className="staff-leave-empty">No leave requests match these filters.</p>}
    {validRequestDateRange&&requests.data?.data.map(item=><article className="staff-leave-request" key={item.id}>
     <div className="staff-leave-request-top"><div><strong>{item.staff_name||"Staff"} <small>{item.employee_code}</small></strong><span>{item.leave_type_name||"Leave"} · {item.duration_type==="half_day"?"Half day":"Full day"}</span></div><span className={"staff-leave-status "+item.status}>{item.status}</span></div>
     <p className="staff-leave-dates">{item.start_date}{item.end_date!==item.start_date?" → "+item.end_date:""}{item.half_day_session?" · "+(item.half_day_session==="first_half"?"First half":"Second half"):""}</p>
     <p>{item.reason}</p>{item.decided_by_username&&<small>Decision by: {item.decided_by_username}</small>}{item.decided_at&&<small>Decision date: {new Date(item.decided_at).toLocaleString("en-IN")}</small>}{item.decision_comment&&<small>Decision comment: {item.decision_comment}</small>}
     {item.status==="pending"&&<div className="staff-leave-actions">
      {canDecide&&<><button type="button" className="staff-secondary-button staff-leave-approve" onClick={()=>{setDecisionTarget({id:item.id,decision:"approve"});setDecisionComment("");setDecisionCommentError("");setDecisionError("");}}><Check size={14}/> Approve</button><button type="button" className="staff-secondary-button staff-leave-reject" onClick={()=>{setDecisionTarget({id:item.id,decision:"reject"});setDecisionComment("");setDecisionCommentError("");setDecisionError("");}}><X size={14}/> Reject</button></>}
      {canManageRequests&&<button type="button" className="staff-secondary-button" onClick={()=>setCancelTarget(item.id)}>Cancel request</button>}
     </div>}
    </article>)}
    {validRequestDateRange&&requests.data?.pagination&&requests.data.pagination.total>0&&<div className="staff-leave-filter-actions" aria-label="Leave request pagination"><span>Showing {(requestPage-1)*requestPageSize+1}–{Math.min(requestPage*requestPageSize,requests.data.pagination.total)} of {requests.data.pagination.total}</span><button type="button" className="staff-secondary-button" onClick={()=>setRequestPage(page=>Math.max(1,page-1))} disabled={requestPage===1||requests.isFetching}>Previous</button><button type="button" className="staff-secondary-button" onClick={()=>setRequestPage(page=>page+1)} disabled={requestPage*requestPageSize>=requests.data.pagination.total||requests.isFetching}>Next</button></div>}
   </div>
  </div>}

  {activePane==="types"&&<div className="staff-leave-grid">
   <form className="staff-leave-panel staff-leave-form" onSubmit={submitType} noValidate><h3>{editingTypeID?"Edit leave type":"Configure leave type"}</h3><label><FieldLabel label="Leave type name" required/><input value={typeName} onChange={e=>{setTypeName(e.target.value);setTypeFieldError("");setTypeFormError("");}} maxLength={100} placeholder="e.g. Casual Leave" required aria-invalid={Boolean(typeFieldError)} aria-describedby={typeFieldError?"leave-type-name-error":undefined}/>{typeFieldError&&<small id="leave-type-name-error" className="app-field-error" role="alert">{typeFieldError}</small> }</label><label className="staff-leave-check"><input type="checkbox" checked={isPaid} onChange={e=>setIsPaid(e.target.checked)}/> Paid leave</label><label className="staff-leave-check"><input type="checkbox" checked={requiresApproval} onChange={e=>setRequiresApproval(e.target.checked)}/> Requires approval</label><label className="staff-leave-check"><input type="checkbox" checked={typeIsActive} onChange={e=>setTypeIsActive(e.target.checked)}/> Active for new requests</label><p className="staff-leave-note">Quota, accrual, carry-forward and balances are not configured in this phase. New requests remain pending for an authorized decision.</p>{typeFormError&&<p className="staff-leave-error" role="alert">{typeFormError}</p>}<div className="app-modal-actions staff-leave-modal-actions">{editingTypeID!==null&&<button type="button" className="staff-secondary-button" onClick={()=>{setEditingTypeID(null);setTypeName("");setTypeFieldError("");setTypeFormError("");setIsPaid(true);setRequiresApproval(true);setTypeIsActive(true);}}>Cancel edit</button>}<button className="primary" type="submit" disabled={saveType.isPending}>{saveType.isPending?<><Check size={13} aria-hidden="true"/>Saving…</>:editingTypeID?<><Check size={13} aria-hidden="true"/>Save changes</>:<><Plus size={13} aria-hidden="true"/>Add leave type</>}</button></div></form>
   <div className="staff-leave-panel"><h3>Configured leave types</h3>{types.isPending&&<p role="status">Loading leave types…</p>}{types.isError&&<p className="staff-leave-error" role="alert">Unable to load leave types. <button type="button" onClick={()=>void types.refetch()}>Try again</button></p>}{types.data?.data.length===0&&<p className="staff-leave-empty">No leave types configured.</p>}{types.data?.data.map(item=><div className="staff-leave-type-row" key={item.id}><div><strong>{item.name}</strong><span>{item.is_paid?"Paid":"Unpaid"} · {item.requires_approval?"Approval required":"Approval flag off · manual review still required"}</span><small className={item.is_active?"staff-leave-semantic-status is-active":"staff-leave-semantic-status is-inactive"}>{item.is_active?"Active":"Inactive"}</small></div><div className="staff-leave-actions"><button type="button" className="staff-secondary-button" onClick={()=>{setEditingTypeID(item.id);setTypeName(item.name);setIsPaid(item.is_paid);setRequiresApproval(item.requires_approval);setTypeIsActive(item.is_active);setTypeFieldError("");setTypeFormError("");}}>Edit</button>{item.is_active&&<button type="button" className="staff-leave-reject" onClick={()=>setTypeToDeactivate(item)}>Deactivate</button>}</div></div>)}</div>
  </div>}

  {activePane==="holidays"&&<div className="staff-leave-grid staff-leave-holidays-grid">
   <div className="staff-leave-panel staff-leave-holiday-panel"><div className="staff-leave-list-heading"><h3>School holiday calendar</h3><div className="staff-leave-list-actions">{canManageHolidays&&<button type="button" className="primary" onClick={()=>{resetHolidayForm();setHolidayModalOpen(true);}} disabled={!holidayAcademicYear}><Plus size={14}/> Add holiday</button>}<StaffRefreshButton className="staff-secondary-button" onClick={()=>void holidays.refetch()} disabled={!holidayAcademicYear} loading={holidays.isFetching}/></div></div>{<label><FieldLabel label="Academic Year" status="none"/><Select value={holidayAcademicYearID} onChange={v=>{setHolidayAcademicYearID(v);setHolidayDate("");setHolidayEndDate("");setHolidayEditingID(null);setHolidayName("");setHolidayCategory("");setHolidayDescription("");setHolidayFieldErrors({});setHolidayFormError("");}} ariaLabel="Calendar Academic Year" placeholder="Select Academic Year" options={(holidayAcademicYears.data?.data??[]).map(item=>({value:String(item.id),label:item.name+" · "+item.starts_on+" to "+item.ends_on}))} disabled={holidayModalOpen||holidayAcademicYears.isPending||!(holidayAcademicYears.data?.data.length)}/></label>}{holidayAcademicYears.isPending&&<p role="status">Loading Academic Years…</p>}{holidayAcademicYears.isError&&<p className="staff-leave-error" role="alert">Unable to load Academic Years. <button type="button" onClick={()=>void holidayAcademicYears.refetch()}>Try again</button></p>}{!holidayAcademicYears.isPending&&holidayAcademicYears.data?.data.length===0&&<p className="staff-leave-empty">Create an Academic Year in Academic Settings before adding school holidays.</p>}{holidayAcademicYear&&holidays.isPending&&<p role="status">Loading holidays…</p>}{holidayAcademicYear&&holidays.isError&&<p className="staff-leave-error" role="alert">Unable to load holidays. <button type="button" onClick={()=>void holidays.refetch()}>Try again</button></p>}{holidayAcademicYear&&holidays.data?.data.length===0&&<p className="staff-leave-empty">No holidays have been added for this Academic Year.</p>}{holidayAcademicYear&&holidays.data&&holidays.data.data.length>0&&<div className="staff-leave-holiday-summary"><span className="is-active">{holidays.data.data.filter(item=>item.is_active).length} active</span><span className="is-inactive">{holidays.data.data.filter(item=>!item.is_active).length} inactive</span><span className="is-info">{holidays.data.data.length} total</span></div>}{holidayAcademicYear&&holidayRows.map(item=><div className="staff-leave-holiday-row" key={item.id}><div className="staff-leave-holiday-dates"><time dateTime={item.start_date}>{formatHolidayDate(item.start_date)}</time>{item.start_date!==item.end_date&&<><span aria-hidden="true">–</span><time dateTime={item.end_date}>{formatHolidayDate(item.end_date)}</time></>}<small>{holidayDurationDays(item.start_date,item.end_date)} {holidayDurationDays(item.start_date,item.end_date)===1?"day":"days"}</small></div><div className="staff-leave-holiday-details"><strong>{item.name}</strong><span className="staff-leave-category is-info">{holidayCategoryLabel(item.category)}</span>{item.description&&<small>{item.description}</small>}</div><span className={item.is_active?"staff-leave-holiday-active is-active":"staff-leave-holiday-inactive is-inactive"}>{item.is_active?"Active":"Inactive"}</span>{canManageHolidays&&<div className="staff-leave-holiday-actions"><button type="button" className="staff-secondary-button" onClick={()=>{setHolidayEditingID(item.id);setHolidayEditingIsActive(item.is_active);setHolidayDate(item.start_date);setHolidayEndDate(item.end_date);setHolidayName(item.name);setHolidayCategory(item.category);setHolidayDescription(item.description??"");setHolidayFieldErrors({});setHolidayFormError("");setHolidayModalOpen(true);}}>Edit</button>{item.is_active?<button type="button" className="staff-leave-reject" onClick={()=>setHolidayToDeactivate(item)}>Deactivate</button>:<button type="button" className="staff-secondary-button" onClick={()=>setHolidayToReactivate(item)}>Reactivate</button>}</div>}</div>)}</div>
  </div>}

  <Modal open={requestModalOpen} title="New request on behalf of staff" description="Submit a leave application for an eligible employee. It will remain pending until an authorized reviewer decides it." onClose={closeRequestModal} closeDisabled={createRequest.isPending}>
   <form className="staff-leave-panel staff-leave-form" onSubmit={submitRequest} noValidate>
    <p className="staff-leave-note">This request will be submitted by your account for the selected employee and will remain pending until an authorized reviewer decides it.</p>
    <label><FieldLabel label="Staff member" required/><StaffMemberCombobox value={requestStaffID} options={requestStaffOptions} onChange={v=>{setRequestStaffID(v);setErrors(current=>({...current,staff:""}));setRequestFormError("");}} invalid={Boolean(errors.staff)} describedBy={errors.staff?"leave-staff-error":undefined}/>{errors.staff&&<small id="leave-staff-error" className="app-field-error" role="alert">{errors.staff}</small>}</label>
    <label><FieldLabel label="Leave type" required/><Select value={leaveTypeID} onChange={v=>{setLeaveTypeID(v);setErrors(current=>({...current,leave_type:""}));setRequestFormError("");}} ariaLabel="Leave type" placeholder="Select leave type" options={typeOptions} invalid={Boolean(errors.leave_type)} describedBy={errors.leave_type?"leave-type-error":undefined}/>{errors.leave_type&&<small id="leave-type-error" className="app-field-error" role="alert">{errors.leave_type}</small>}{types.isPending&&<small role="status">Loading the system leave catalogue…</small>}
     {types.isError&&<p className="staff-leave-error" role="alert">Unable to load leave types. <button type="button" onClick={()=>void types.refetch()}>Try again</button></p>}
     {!types.isPending&&!types.isError&&activeTypes.length===0&&<small className="app-field-error" role="alert">No active system leave types are available. Contact support before submitting a request.</small>}</label>
    <div className="staff-leave-date-grid"><label><FieldLabel label="Start date" required/><DatePicker value={startDate} onChange={v=>{setStartDate(v);setErrors(current=>({...current,start_date:"",end_date:v&&endDate&&endDate<v?"End date must be on or after the start date.":"",duration:duration==="half_day"&&v!==endDate?"Half-day leave must cover one date only.":""}));setRequestFormError("");}} ariaLabel="Leave start date" placeholder="Start date" invalid={Boolean(errors.start_date)} describedBy={errors.start_date?"leave-start-date-error":undefined}/>{errors.start_date&&<small id="leave-start-date-error" className="app-field-error" role="alert">{errors.start_date}</small>}</label><label><FieldLabel label="End date" required/><DatePicker value={endDate} onChange={v=>{setEndDate(v);setErrors(current=>({...current,end_date:v&&startDate&&v<startDate?"End date must be on or after the start date.":"",duration:duration==="half_day"&&v!==startDate?"Half-day leave must cover one date only.":""}));setRequestFormError("");}} ariaLabel="Leave end date" placeholder="End date" invalid={Boolean(errors.end_date)} describedBy={errors.end_date?"leave-end-date-error":undefined}/>{errors.end_date&&<small id="leave-end-date-error" className="app-field-error" role="alert">{errors.end_date}</small>}</label></div>
    <label><FieldLabel label="Duration" required/><Select value={duration} onChange={v=>{setDuration(v as Duration);setErrors(current=>({...current,duration:v==="half_day"&&startDate!==endDate?"Half-day leave must cover one date only.":""}));setRequestFormError("");}} ariaLabel="Leave duration" options={[{value:"full_day",label:"Full day"},{value:"half_day",label:"Half day"}]} invalid={Boolean(errors.duration)} describedBy={errors.duration?"leave-duration-error":undefined}/>{errors.duration&&<small id="leave-duration-error" className="app-field-error" role="alert">{errors.duration}</small>}</label>
    {duration==="half_day"&&<label><FieldLabel label="Half-day session" conditional/><Select value={halfDaySession} onChange={v=>{setHalfDaySession(v);setRequestFormError("");}} ariaLabel="Half-day session" options={[{value:"first_half",label:"First half"},{value:"second_half",label:"Second half"}]}/></label>}
    <label><FieldLabel label="Reason" required/><textarea value={reason} onChange={e=>{setReason(e.target.value);setErrors(current=>({...current,reason:""}));setRequestFormError("");}} maxLength={1000} rows={3} aria-invalid={Boolean(errors.reason)} aria-describedby={errors.reason?"leave-reason-error":undefined}/>{errors.reason&&<small id="leave-reason-error" className="app-field-error" role="alert">{errors.reason}</small>}</label>
    {requestFormError&&<p className="staff-leave-error" role="alert">{requestFormError}</p>}
    <button className="primary" type="submit" disabled={busy||!activeTypes.length||!activeStaff.length}>{createRequest.isPending?"Submitting…":"Submit for approval"}</button>
   <div className="app-modal-actions staff-leave-modal-actions"><button type="button" className="staff-secondary-button" onClick={closeRequestModal} disabled={createRequest.isPending}>Cancel</button><button className="primary" type="submit" disabled={busy||!activeTypes.length||!activeStaff.length}>{createRequest.isPending?"Submitting…":"Review request"}</button></div>
   </form>
  </Modal>
  <Modal open={holidayModalOpen} title={holidayEditingID?"Edit school holiday":"Add school holiday"} description={holidayEditingID?"Update the holiday details for the selected Academic Year.":"Add a one-day holiday or a continuous date range to the selected Academic Year."} onClose={closeHolidayModal} closeDisabled={saveHoliday.isPending}>
   <form className="staff-leave-modal-form" onSubmit={submitHoliday} noValidate><p className="staff-leave-note">Academic Year: <strong>{holidayAcademicYear?.name??"Not selected"}</strong>{holidayAcademicYear?` · ${holidayAcademicYear.starts_on} to ${holidayAcademicYear.ends_on}`:""}</p><div className="staff-leave-date-grid"><label><FieldLabel label="Start date" required/><DatePicker value={holidayDate} min={holidayAcademicYear?.starts_on} max={holidayAcademicYear?.ends_on} disabled={!holidayAcademicYear} onChange={v=>{setHolidayDate(v);if(!holidayEndDate||holidayEndDate===holidayDate)setHolidayEndDate(v);setHolidayFieldErrors(current=>({...current,start_date:"",end_date:v&&holidayEndDate&&holidayEndDate<v?"End date must be on or after the start date.":""}));setHolidayFormError("");}} ariaLabel="Holiday start date" placeholder="Start date" invalid={Boolean(holidayFieldErrors.start_date)} describedBy={holidayFieldErrors.start_date?"holiday-start-date-error":undefined}/>{holidayFieldErrors.start_date&&<small id="holiday-start-date-error" className="app-field-error" role="alert">{holidayFieldErrors.start_date}</small>}</label><label><FieldLabel label="End date" required/><DatePicker value={holidayEndDate} min={holidayDate||holidayAcademicYear?.starts_on} max={holidayAcademicYear?.ends_on} disabled={!holidayAcademicYear} onChange={v=>{setHolidayEndDate(v);setHolidayFieldErrors(current=>({...current,end_date:v&&holidayDate&&v<holidayDate?"End date must be on or after the start date.":""}));setHolidayFormError("");}} ariaLabel="Holiday end date" placeholder="End date" invalid={Boolean(holidayFieldErrors.end_date)} describedBy={holidayFieldErrors.end_date?"holiday-end-date-error":undefined}/>{holidayFieldErrors.end_date&&<small id="holiday-end-date-error" className="app-field-error" role="alert">{holidayFieldErrors.end_date}</small>}</label></div><label><FieldLabel label="Category" required/><Select value={holidayCategory} onChange={v=>{setHolidayCategory(v as SchoolHolidayCategory|"");setHolidayFieldErrors(current=>({...current,category:""}));setHolidayFormError("");}} ariaLabel="Holiday category" placeholder="Select category" options={SCHOOL_HOLIDAY_CATEGORIES.map(item=>({value:item.value,label:item.label}))} invalid={Boolean(holidayFieldErrors.category)} describedBy={holidayFieldErrors.category?"holiday-category-error":undefined}/>{holidayFieldErrors.category&&<small id="holiday-category-error" className="app-field-error" role="alert">{holidayFieldErrors.category}</small>}</label><label><FieldLabel label="Holiday name" required/><input value={holidayName} onChange={e=>{setHolidayName(e.target.value);setHolidayFieldErrors(current=>({...current,name:""}));setHolidayFormError("");}} maxLength={160} placeholder="e.g. Summer Vacation, Winter Vacation or Vacation" aria-invalid={Boolean(holidayFieldErrors.name)} aria-describedby={holidayFieldErrors.name?"holiday-name-error":undefined}/>{holidayFieldErrors.name&&<small id="holiday-name-error" className="app-field-error" role="alert">{holidayFieldErrors.name}</small>}</label><label><FieldLabel label="Description"/><textarea value={holidayDescription} onChange={e=>{setHolidayDescription(e.target.value);setHolidayFormError("");}} maxLength={1000} rows={3}/></label>{holidayFormError&&<p className="staff-leave-error" role="alert">{holidayFormError}</p>}<div className="app-modal-actions staff-leave-modal-actions"><button type="button" className="staff-secondary-button" onClick={closeHolidayModal} disabled={saveHoliday.isPending}>Cancel</button><button className="primary" type="submit" disabled={saveHoliday.isPending||!holidayAcademicYear}>{saveHoliday.isPending?"Saving…":holidayEditingID?"Save changes":"Save holiday"}</button></div></form>
  </Modal>
  <Modal open={decisionTarget!==null} title={decisionTarget?.decision==="approve"?"Approve leave request":"Reject leave request"} description={decisionTarget?.decision==="approve"?"Confirm approval. This will create linked L attendance entries for the approved date(s). Existing attendance conflicts will block the entire approval.":"A rejection comment is required. This decision will be recorded in the audit history."} onClose={()=>{if(!decide.isPending){setDecisionTarget(null);setDecisionCommentError("");setDecisionError("");}}} closeDisabled={decide.isPending}>
   {decisionTarget?.decision==="reject"&&<label><FieldLabel label="Decision comment" required/><textarea value={decisionComment} onChange={e=>{setDecisionComment(e.target.value);setDecisionError("");if(e.target.value.trim())setDecisionCommentError("");}} maxLength={1000} rows={3} aria-invalid={Boolean(decisionCommentError)} aria-describedby={decisionCommentError?"leave-decision-comment-error":undefined}/>{decisionCommentError&&<small id="leave-decision-comment-error" className="app-field-error" role="alert">{decisionCommentError}</small>}</label>}
   {decisionError&&<p className="staff-leave-error" role="alert">{decisionError}</p>}
   <div className="app-modal-actions staff-leave-modal-actions"><button type="button" className="staff-secondary-button" onClick={()=>{setDecisionTarget(null);setDecisionCommentError("");setDecisionError("");}} disabled={decide.isPending}>Back</button><button type="button" className="primary" onClick={()=>void confirmDecision()} disabled={decide.isPending}>{decide.isPending?"Saving…":decisionTarget?.decision==="approve"?"Confirm approval":"Confirm rejection"}</button></div>
  </Modal>
  <ConfirmDialog open={typeToDeactivate!==null} title="Deactivate leave type?" description={typeToDeactivate ? "Deactivate " + typeToDeactivate.name + " for future requests? Existing requests and history will remain unchanged." : ""} confirmLabel="Deactivate leave type" pending={saveType.isPending} onCancel={()=>setTypeToDeactivate(null)} onConfirm={()=>{if(!canManageTypes||!typeToDeactivate){setTypeToDeactivate(null);return;}if(writeLocks.current.leaveType)return;writeLocks.current.leaveType=true;void saveType.mutateAsync({id:typeToDeactivate.id,name:typeToDeactivate.name,is_paid:typeToDeactivate.is_paid,requires_approval:typeToDeactivate.requires_approval,is_active:false}).then(()=>{notifyToast("success","Leave type deactivated.");setTypeToDeactivate(null);if(editingTypeID===typeToDeactivate.id){setEditingTypeID(null);setTypeName("");setTypeIsActive(true);}}).catch(e=>notifyToast("error",errorText(e,"Unable to deactivate leave type."))).finally(()=>{writeLocks.current.leaveType=false;});}}/>
  <ConfirmDialog open={holidayToDeactivate!==null} title="Deactivate school holiday?" description={holidayToDeactivate ? "This will deactivate " + holidayToDeactivate.name + " in the school calendar. Existing attendance records will not be changed." : ""} confirmLabel="Deactivate holiday" pending={saveHoliday.isPending} onCancel={()=>setHolidayToDeactivate(null)} onConfirm={()=>{if(!canManageHolidays||!holidayToDeactivate){setHolidayToDeactivate(null);return;}if(writeLocks.current.holiday)return;writeLocks.current.holiday=true;void saveHoliday.mutateAsync({id:holidayToDeactivate.id,academic_year_id:holidayToDeactivate.academic_year_id,holiday_date:holidayToDeactivate.start_date,start_date:holidayToDeactivate.start_date,end_date:holidayToDeactivate.end_date,name:holidayToDeactivate.name,category:holidayToDeactivate.category,description:holidayToDeactivate.description??null,is_active:false}).then(()=>{notifyToast("success","Holiday deactivated.");if(holidayEditingID===holidayToDeactivate.id)setHolidayEditingIsActive(false);setHolidayToDeactivate(null);}).catch(e=>notifyToast("error",errorText(e,"Unable to deactivate holiday."))).finally(()=>{writeLocks.current.holiday=false;});}}/>
  <ConfirmDialog open={holidayToReactivate!==null} title="Reactivate school holiday?" description={holidayToReactivate ? "Restore " + holidayToReactivate.name + " to the active school calendar?" : ""} confirmLabel="Reactivate holiday" pending={saveHoliday.isPending} onCancel={()=>setHolidayToReactivate(null)} onConfirm={()=>{if(!canManageHolidays||!holidayToReactivate){setHolidayToReactivate(null);return;}if(writeLocks.current.holiday)return;writeLocks.current.holiday=true;void saveHoliday.mutateAsync({id:holidayToReactivate.id,academic_year_id:holidayToReactivate.academic_year_id,holiday_date:holidayToReactivate.start_date,start_date:holidayToReactivate.start_date,end_date:holidayToReactivate.end_date,name:holidayToReactivate.name,category:holidayToReactivate.category,description:holidayToReactivate.description??null,is_active:true}).then(()=>{notifyToast("success","Holiday reactivated.");if(holidayEditingID===holidayToReactivate.id)setHolidayEditingIsActive(true);setHolidayToReactivate(null);}).catch(e=>notifyToast("error",errorText(e,"Unable to reactivate holiday."))).finally(()=>{writeLocks.current.holiday=false;});}}/>
  <ConfirmDialog open={requestConfirmOpen} title="Submit leave request?" description={`Submit ${activeStaff.find(item=>String(item.principal_id)===requestStaffID)?.full_name||"the selected staff member"}'s ${activeTypes.find(item=>String(item.id)===leaveTypeID)?.name||"leave"} request for ${startDate} to ${endDate} (${duration==="half_day"?"Half day":"Full day"})? It will remain Pending until an authorized reviewer decides it.`} confirmLabel="Submit for approval" pending={createRequest.isPending} onCancel={()=>setRequestConfirmOpen(false)} onConfirm={()=>void confirmRequest()}/>
  <ConfirmDialog open={requestCloseConfirmOpen} title="Discard leave request details?" description="The information entered in this form will be lost. No request has been submitted." confirmLabel="Discard details" onCancel={()=>setRequestCloseConfirmOpen(false)} onConfirm={()=>{setRequestCloseConfirmOpen(false);setRequestModalOpen(false);resetRequestForm();}}/>
  <ConfirmDialog open={holidayCloseConfirmOpen} title="Discard holiday details?" description="The holiday details entered in this form will be lost. No changes have been saved." confirmLabel="Discard details" onCancel={()=>setHolidayCloseConfirmOpen(false)} onConfirm={()=>{setHolidayCloseConfirmOpen(false);setHolidayModalOpen(false);resetHolidayForm();}}/>
  <ConfirmDialog open={holidayConfirmOpen} title={holidayEditingID?"Confirm holiday changes?":"Confirm new school holiday?"} description={`${holidayEditingID?"Save changes to":"Add"} ${holidayName.trim()} from ${holidayDate} to ${holidayEndDate} (${holidayDate&&holidayEndDate?holidayDurationDays(holidayDate,holidayEndDate):0} inclusive day(s)) in ${holidayAcademicYear?.name||"the selected Academic Year"}?`} confirmLabel={holidayEditingID?"Confirm changes":"Save holiday"} pending={saveHoliday.isPending} onCancel={()=>setHolidayConfirmOpen(false)} onConfirm={()=>void confirmHoliday()}/>
  <ConfirmDialog open={cancelTarget!==null} title="Cancel leave request?" description="Only a pending request can be cancelled. This action will be recorded in the audit history." confirmLabel="Cancel request" pending={cancel.isPending} onCancel={()=>setCancelTarget(null)} onConfirm={()=>void confirmCancel()}/>
 </section>;
}
