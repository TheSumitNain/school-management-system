import { useEffect, useRef, useState, type FormEvent } from "react";
import { useDebouncedValue } from "../../../shared/hooks/useDebouncedValue";
import { CalendarDays, Check, Clock3, FileText, MoreVertical, Plus, Search, Settings2, UserRound, X } from "lucide-react";
import { StaffRefreshButton } from "./StaffRefreshButton";
import { ApiError } from "../../../lib/api";
import { notifyToast } from "../../../shared/notifications";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { DatePicker } from "../../../shared/components/DatePicker";
import { formatSchoolDateOnly, formatSchoolTimestamp, schoolDateValueForTimezone } from "../../../shared/date/schoolDate";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { Modal } from "../../../shared/components/Modal";
import { Select } from "../../../shared/components/Select";
import { getStaffLeaveRequests, SCHOOL_HOLIDAY_CATEGORIES, type SchoolHoliday, type SchoolHolidayCategory, type StaffLeaveRequest, type StaffRecord } from "../api";
import {
 useCancelStaffLeaveRequestMutation, useCreateStaffLeaveRequestMutation, useDecideStaffLeaveRequestMutation,
 useSaveSchoolHolidayMutation, useSchoolHolidaysQuery,
 useStaffLeaveRequestsQuery, useStaffLeaveTypesQuery, useHolidayAcademicYearsQuery,
} from "../queries";
import "./StaffLeaveWorkspace.css";

type Props={permissions:string[];staff:StaffRecord[];canReadStaff:boolean;view:"requests"|"holidays";staffLoading?:boolean;staffError?:boolean;onRetryStaff?:()=>void};
type Duration="full_day"|"half_day";
function errorText(error:unknown,fallback:string){return error instanceof ApiError?error.message:fallback;}
function holidayCategoryLabel(category:SchoolHolidayCategory){return SCHOOL_HOLIDAY_CATEGORIES.find(item=>item.value===category)?.label??"Other";}
function formatHolidayDate(value:string){
 return formatSchoolDateOnly(value);
}
function leaveDurationLabel(item:{start_date:string;end_date:string;duration_type:"full_day"|"half_day"}){
 if(item.duration_type==="half_day")return "0.5 day";
 const [sy,sm,sd]=item.start_date.slice(0,10).split("-").map(Number);
 const [ey,em,ed]=item.end_date.slice(0,10).split("-").map(Number);
 const days=Math.round((Date.UTC(ey,em-1,ed)-Date.UTC(sy,sm-1,sd))/86400000)+1;
 return days+" "+(days===1?"day":"days");
}
function leaveTypeShortName(name:string){
 const words=name.trim().split(/\s+/).filter(Boolean);
 const initials=words.map(word=>word.replace(/[^a-z0-9]/gi,"")[0]??"").join("").toUpperCase();
 return initials.slice(0,4)||"LV";
}
function leaveDateRangeLabel(start:string,end:string){
 return start===end?formatHolidayDate(start):formatHolidayDate(start)+" – "+formatHolidayDate(end);
}
function leaveStatusLabel(status:StaffLeaveRequest["status"]){
 return status==="partially_cancelled"?"Partially Cancelled":status.charAt(0).toUpperCase()+status.slice(1);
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
 useEffect(()=>{if(value){setOpen(false);setQuery(selected?.label??"");}else if(!open)setQuery("");},[value,selected?.label,open]);
 useEffect(()=>{
  if(!open)return;
  const closeOutside=(event:PointerEvent)=>{if(event.target instanceof Node&&!rootRef.current?.contains(event.target))setOpen(false);};
  const closeEscape=(event:KeyboardEvent)=>{if(event.key==="Escape"){event.preventDefault();setOpen(false);inputRef.current?.focus();}};
  document.addEventListener("pointerdown",closeOutside);
  document.addEventListener("keydown",closeEscape,true);
  return()=>{document.removeEventListener("pointerdown",closeOutside);document.removeEventListener("keydown",closeEscape,true);};
 },[open]);
 function choose(option:StaffSelectOption){onChange(option.value);setQuery(option.label);setOpen(false);inputRef.current?.blur();}
 return <div className="staff-member-combobox" ref={rootRef}>
  <input ref={inputRef} type="text" role="combobox" aria-label="Staff member" aria-autocomplete="list" aria-expanded={open} aria-controls="staff-member-options" aria-invalid={invalid||undefined} aria-describedby={describedBy} value={query} placeholder="Search name, employee code or designation" autoComplete="off" onFocus={()=>setOpen(true)} onClick={()=>setOpen(true)} onChange={event=>{setQuery(event.target.value);setOpen(true);if(value)onChange("");}} onKeyDown={event=>{if(event.key==="ArrowDown"&&filtered.length){event.preventDefault();rootRef.current?.querySelector<HTMLButtonElement>("[role=option]")?.focus();}else if(event.key==="Enter"&&open&&filtered.length===1){event.preventDefault();choose(filtered[0]);}}}/>
  {open&&<div className="staff-member-combobox-options" id="staff-member-options" role="listbox" aria-label="Staff members">
   {filtered.length?filtered.map((option,index)=><button key={option.value} type="button" role="option" aria-selected={option.value===value} onPointerDown={event=>{event.preventDefault();choose(option);}} onKeyDown={event=>{if(event.key==="ArrowDown"){event.preventDefault();rootRef.current?.querySelectorAll<HTMLButtonElement>("[role=option]")[index+1]?.focus();}else if(event.key==="ArrowUp"){event.preventDefault();if(index===0)inputRef.current?.focus();else rootRef.current?.querySelectorAll<HTMLButtonElement>("[role=option]")[index-1]?.focus();}else if(event.key==="Escape"){event.preventDefault();setOpen(false);inputRef.current?.focus();}else if(event.key==="Enter"){event.preventDefault();choose(option);}}}>{option.label}</button>):<p role="status">No matching staff members found.</p>}
  </div>}
 </div>;
}

export function StaffLeaveWorkspace({permissions,staff,canReadStaff,view,staffLoading=false,staffError=false,onRetryStaff}:Props){
 const canRead=permissions.includes("staff.leave.read");
 const canManageRequests=permissions.includes("staff.leave.manage_requests");
 const canDecide=permissions.includes("staff.leave.decide");
 const canReadHolidays=permissions.includes("staff.holidays.read");
 const canManageHolidays=permissions.includes("staff.holidays.manage");

 const [status,setStatus]=useState("");
 const [requestPage,setRequestPage]=useState(1);
 const requestPageSize=50;
 const [requestStaffID,setRequestStaffID]=useState("");

 const [filterLeaveTypeID,setFilterLeaveTypeID]=useState("0");
 const [requestAcademicYearID,setRequestAcademicYearID]=useState("0");
 const [requestSearch,setRequestSearch]=useState("");
 const [showAdvancedFilters,setShowAdvancedFilters]=useState(false);
 const debouncedRequestSearch=useDebouncedValue(requestSearch.trim());
 const requestSearchPending=debouncedRequestSearch!==requestSearch.trim();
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
 const [existingPendingRequest,setExistingPendingRequest]=useState<StaffLeaveRequest|null>(null);
 const [pendingRequestCount,setPendingRequestCount]=useState(0);
 const [requestCloseConfirmOpen,setRequestCloseConfirmOpen]=useState(false);
 const [holidayConfirmOpen,setHolidayConfirmOpen]=useState(false);
 const [holidayCloseConfirmOpen,setHolidayCloseConfirmOpen]=useState(false);
 const [holidayFormError,setHolidayFormError]=useState("");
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
  const [cancelReason,setCancelReason]=useState("");
  const [cancelError,setCancelError]=useState("");
 const [detailRequestID,setDetailRequestID]=useState<number|null>(null);
 const writeLocks=useRef({leaveRequest:false,decision:false,cancel:false,holiday:false});
 useEffect(()=>{
  if(detailRequestID===null)return;
  const root=document.documentElement;
  const body=document.body;
  const previousRootOverflow=root.style.overflow;
  const previousBodyOverflow=body.style.overflow;
  const previousBodyPaddingRight=body.style.paddingRight;
  const scrollbarWidth=window.innerWidth-root.clientWidth;
  root.style.overflow="hidden";
  body.style.overflow="hidden";
  if(scrollbarWidth>0){
   const currentPadding=Number.parseFloat(window.getComputedStyle(body).paddingRight)||0;
   body.style.paddingRight=(currentPadding+scrollbarWidth)+"px";
  }
  const closeOnEscape=(event:KeyboardEvent)=>{if(event.key==="Escape"){event.preventDefault();setDetailRequestID(null);}};
  document.addEventListener("keydown",closeOnEscape);
  return()=>{
   document.removeEventListener("keydown",closeOnEscape);
   root.style.overflow=previousRootOverflow;
   body.style.overflow=previousBodyOverflow;
   body.style.paddingRight=previousBodyPaddingRight;
  };
 },[detailRequestID]);
 useEffect(()=>{
  const closeOutsideMenus=(event:PointerEvent)=>{
   const target=event.target;
   if(!(target instanceof Node))return;
   document.querySelectorAll(".staff-leave-row-menu[open]").forEach(menu=>{
    if(!menu.contains(target))menu.removeAttribute("open");
   });
  };
  document.addEventListener("pointerdown",closeOutsideMenus);
  return()=>document.removeEventListener("pointerdown",closeOutsideMenus);
 },[]);

 useEffect(()=>{
  if(!canDecide)setDecisionTarget(null);
  if(!canManageRequests)setCancelTarget(null);
  if(!canManageHolidays){setHolidayToDeactivate(null);setHolidayToReactivate(null);setHolidayEditingID(null);}
 },[canDecide,canManageRequests,canManageHolidays]);
 const types=useStaffLeaveTypesQuery(view==="requests"&&canRead);
 const holidayAcademicYears=useHolidayAcademicYearsQuery((view==="requests"&&canRead)||(view==="holidays"&&(canReadHolidays||canManageHolidays)));
 const requestAcademicYear=holidayAcademicYears.data?.data.find(item=>String(item.id)===requestAcademicYearID)??null;
 const toDateError = fromDate && toDate && fromDate > toDate
  ? "The To date must be on or after the From date."
  : "";
 const incompleteDateRange = Boolean(fromDate) !== Boolean(toDate);
 const validDateRange=(!fromDate&&!toDate)||(Boolean(fromDate&&toDate)&&fromDate<=toDate);
 const requestFromDate=requestAcademicYear?(fromDate>requestAcademicYear.starts_on?fromDate:requestAcademicYear.starts_on):fromDate;
 const requestToDate=requestAcademicYear?(toDate&&toDate<requestAcademicYear.ends_on?toDate:requestAcademicYear.ends_on):toDate;
 const validRequestDateRange=validDateRange&&(!requestFromDate||!requestToDate||requestFromDate<=requestToDate);
 const requests=useStaffLeaveRequestsQuery({status,leaveTypeID:Number(filterLeaveTypeID)||undefined,search:debouncedRequestSearch||undefined,fromDate:requestFromDate||undefined,toDate:requestToDate||undefined,page:requestPage,pageSize:requestPageSize},view==="requests"&&canRead&&validRequestDateRange&&!requestSearchPending);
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
 const holidays=useSchoolHolidaysQuery(holidayAcademicYear?.id??0,holidayAcademicYear?.starts_on??"",holidayAcademicYear?.ends_on??"",view==="holidays"&&Boolean(holidayAcademicYear)&&(canReadHolidays||canManageHolidays),canManageHolidays);
 const createRequest=useCreateStaffLeaveRequestMutation();
 const decide=useDecideStaffLeaveRequestMutation();
 const cancel=useCancelStaffLeaveRequestMutation();
 const saveHoliday=useSaveSchoolHolidayMutation();
 const holidayRows=[...(holidays.data?.data??[])].sort((a,b)=>a.start_date.localeCompare(b.start_date)||a.end_date.localeCompare(b.end_date)||a.name.localeCompare(b.name));
 const activeStaff=staff.filter(item=>item.employment_status==="active"&&item.profile_complete===true);
 const selectedRequestStaff=activeStaff.find(item=>String(item.principal_id)===requestStaffID)??null;
 const { timeZone, configured } = useSchoolTimezone();
 const todayDate=configured&&timeZone?schoolDateValueForTimezone(timeZone):"";
 const requestMinDate=todayDate?(selectedRequestStaff?.joining_date&&selectedRequestStaff.joining_date.slice(0,10)>todayDate?selectedRequestStaff.joining_date.slice(0,10):todayDate):undefined;
 const requestMaxDate=selectedRequestStaff?.employment_end_date?.slice(0,10)||undefined;
 const activeTypes=types.data?.data.filter(item=>item.is_active)??[];
 const requestStaffOptions=activeStaff.map(item=>{const name=item.full_name||item.username;const code=item.employee_code||"No code";const label=name+" · "+code;return {value:String(item.principal_id),label,searchText:[label,item.designation||""].join(" ")};});

 const typeOptions=activeTypes.map(item=>({value:String(item.id),label:item.name}));
 const requestTypeOptions=[{value:"0",label:"All leave types"},...(types.data?.data??[]).map(item=>({value:String(item.id),label:item.name}))];
 const requestAcademicYearOptions=[{value:"0",label:"All Academic Years"},...(holidayAcademicYears.data?.data??[]).map(item=>({value:String(item.id),label:item.name+" · "+item.starts_on+" to "+item.ends_on}))];
 const statusOptions=[{value:"",label:"All statuses"},{value:"pending",label:"Pending"},{value:"approved",label:"Approved"},{value:"partially_cancelled",label:"Partially Cancelled"},{value:"rejected",label:"Rejected"},{value:"cancelled",label:"Cancelled"}];
 const advancedFilterCount=Number(Boolean(fromDate||toDate));

 function resetRequestForm(){
  setRequestStaffID("");setLeaveTypeID("");setStartDate("");setEndDate("");setDuration("full_day");setHalfDaySession("first_half");setReason("");setErrors({});setRequestFormError("");setExistingPendingRequest(null);setPendingRequestCount(0);
 }
 function requestFormDirty(){return Boolean(requestStaffID||leaveTypeID||startDate||endDate||reason.trim()||duration!=="full_day"||halfDaySession!=="first_half");}
 function closeRequestModal(){
  if(createRequest.isPending)return;
  if(requestFormDirty()){setRequestCloseConfirmOpen(true);return;}
  setRequestModalOpen(false);resetRequestForm();
 }
 async function submitRequest(event:FormEvent<HTMLFormElement>){
  event.preventDefault();if(!canManageRequests||!canReadStaff)return;if(!todayDate){setRequestFormError("School timezone is not configured. A Platform Admin must resolve the school timezone before leave requests can be submitted.");return;}const next:Record<string,string>={};
  if(!requestStaffID)next.staff="Select one employee.";
  if(!leaveTypeID)next.leave_type="Select a leave type.";
  if(!startDate)next.start_date="Select a start date.";
  if(!endDate)next.end_date="Select an end date.";
  if(startDate&&startDate<todayDate)next.start_date="Past dates cannot be requested. Choose today or a future date.";
  if(endDate&&endDate<todayDate)next.end_date="Past dates cannot be requested. Choose today or a future date.";
  if(selectedRequestStaff?.joining_date){const joiningDate=selectedRequestStaff.joining_date.slice(0,10);if(startDate&&startDate<joiningDate)next.start_date="Leave cannot start before this employee’s joining date.";if(endDate&&endDate<joiningDate)next.end_date="Leave cannot end before this employee’s joining date.";}
  if(selectedRequestStaff?.employment_end_date){const employmentEndDate=selectedRequestStaff.employment_end_date.slice(0,10);if(startDate&&startDate>employmentEndDate)next.start_date="Leave cannot start after this employee’s last working date.";if(endDate&&endDate>employmentEndDate)next.end_date="Leave cannot end after this employee’s last working date.";}
  if(startDate&&endDate&&endDate<startDate)next.end_date="End date must be on or after the start date.";
  if(duration==="half_day"&&startDate!==endDate)next.duration="Half-day leave must cover one date only.";
  if(!reason.trim())next.reason="Enter the reason for leave.";
  if(reason.trim().length>1000)next.reason="Reason must be 1,000 characters or fewer.";
  setErrors(next);setRequestFormError("");if(Object.keys(next).length)return;
  try{
   const staffPrincipalID=Number(requestStaffID);
   const [pendingSummary,overlappingPending]=await Promise.all([
    getStaffLeaveRequests({status:"pending",staffPrincipalID,page:1,pageSize:2}),
    getStaffLeaveRequests({status:"pending",staffPrincipalID,fromDate:startDate,toDate:endDate,page:1,pageSize:1}),
   ]);
   if(overlappingPending.pagination.total>0){
    setRequestFormError("This employee already has a pending leave request for overlapping dates. Review or cancel that request before applying for these dates.");
    return;
   }
   setPendingRequestCount(pendingSummary.pagination.total);
   setExistingPendingRequest(pendingSummary.pagination.total===1?pendingSummary.data[0]??null:null);
   setRequestConfirmOpen(true);
  }catch(e){
   setRequestFormError(errorText(e,"Unable to check this employee's pending leave requests. Please try again."));
  }
 }
 async function confirmRequest(){
  if(!canManageRequests||!canReadStaff||!requestConfirmOpen||writeLocks.current.leaveRequest)return;
  writeLocks.current.leaveRequest=true;
  try{
   const staffPrincipalID=Number(requestStaffID);
   const [latestSummary,latestOverlap]=await Promise.all([
    getStaffLeaveRequests({status:"pending",staffPrincipalID,page:1,pageSize:2}),
    getStaffLeaveRequests({status:"pending",staffPrincipalID,fromDate:startDate,toDate:endDate,page:1,pageSize:1}),
   ]);
   if(latestOverlap.pagination.total>0){
    setRequestConfirmOpen(false);
    setRequestFormError("A pending leave request now overlaps these dates. Review or cancel that request before applying.");
    return;
   }
   const latestCount=latestSummary.pagination.total;
   const latestSingle=latestCount===1?latestSummary.data[0]??null:null;
   if(latestCount!==pendingRequestCount||(latestCount===1&&latestSingle?.id!==existingPendingRequest?.id)){
    setPendingRequestCount(latestCount);
    setExistingPendingRequest(latestSingle);
    return;
   }
   await createRequest.mutateAsync({staff_principal_id:staffPrincipalID,leave_type_id:Number(leaveTypeID),start_date:startDate,end_date:endDate,duration_type:duration,...(duration==="half_day"?{half_day_session:halfDaySession as "first_half"|"second_half"}:{}),reason:reason.trim()});
   notifyToast("success","Leave request created and sent for approval.");
   setRequestConfirmOpen(false);setRequestModalOpen(false);resetRequestForm();
  }catch(e){setRequestConfirmOpen(false);setRequestFormError(errorText(e,"Unable to create leave request. Check the dates and try again."));}
  finally{writeLocks.current.leaveRequest=false;}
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
  const target=requests.data?.data.find(item=>item.id===cancelTarget);
  if(target?.status==="approved"&&!todayDate){setCancelError("School timezone is not configured. Resolve it before cancelling approved leave.");return;}
  if(!target||!(target.status==="pending"||target.status==="approved")||(target.status==="approved"&&target.end_date.slice(0,10)<todayDate)){
   setCancelTarget(null);setCancelReason("");setCancelError("");return;
  }
  const isApproved=target.status==="approved";
  if(isApproved&&!cancelReason.trim()){setCancelError("A reason is required to cancel approved leave.");return;}
  if(writeLocks.current.cancel)return;writeLocks.current.cancel=true;setCancelError("");
  try{
   await cancel.mutateAsync({requestID:cancelTarget,...(isApproved?{reason:cancelReason.trim()}:{})});
   notifyToast("success",isApproved?"Approved leave cancellation saved.":"Leave request cancelled.");
   setCancelTarget(null);setCancelReason("");
  }catch(e){setCancelError(errorText(e,"Unable to cancel the leave request."));}
  finally{writeLocks.current.cancel=false;}
 }
 const activePane=view;
 const detailRequest=requests.data?.data.find(item=>item.id===detailRequestID)??null;

 return <section className="staff-leave-workspace">
  <div className="staff-leave-heading"><div><h2>{activePane==="requests"?"Leave applications":"Holiday calendar"}</h2><p>{activePane==="requests"?"Review staff leave applications and approval decisions.":"Manage the school holiday calendar for the selected Academic Year."}</p></div></div>

  {activePane==="requests"&&<div className="staff-leave-grid staff-leave-requests-grid">{!configured&&<p className="staff-leave-note" role="status">School timezone is unresolved. New leave requests and date-sensitive approved-leave cancellations are unavailable until a Platform Admin configures and validates the school’s IANA timezone. Pending requests can still be cancelled.</p>}
   {canManageRequests&&!canReadStaff&&<p className="staff-leave-note" role="status">Creating a leave request on behalf of an employee also requires Staff Directory read access so an authorized employee can be selected. Your leave viewing and decision permissions remain available.</p>}
   {canManageRequests&&canReadStaff&&staffLoading&&<p className="staff-leave-note" role="status">Loading eligible staff members…</p>}
   {canManageRequests&&canReadStaff&&staffError&&<p className="staff-leave-error" role="alert">Unable to load the staff directory for on-behalf submission. <button type="button" onClick={onRetryStaff}>Try again</button></p>}
   {canManageRequests&&canReadStaff&&!staffLoading&&!staffError&&activeStaff.length===0&&<p className="staff-leave-note" role="status">No eligible active staff members are available for a new leave request. Check that an active staff profile with a completed profile is available.</p>}
   <div className="staff-leave-panel staff-leave-list-panel">
    <div className="staff-leave-list-heading"><h3>Applications</h3><div className="staff-leave-list-actions">{canManageRequests&&canReadStaff&&!staffLoading&&!staffError&&activeStaff.length>0&&<button type="button" className="primary" onClick={()=>{resetRequestForm();setRequestModalOpen(true);}}><Plus size={15}/> New request on behalf of staff</button>}<StaffRefreshButton className="staff-secondary-button" onClick={()=>void requests.refetch()} disabled={!validRequestDateRange} loading={requests.isFetching}/></div></div>
    <div className="staff-leave-filter-toolbar">
     <label className="staff-leave-search"><span className="search"><Search size={16} aria-hidden="true"/><input type="search" maxLength={100} value={requestSearch} onChange={event=>{setRequestSearch(event.target.value);setRequestPage(1);}} placeholder="Search staff, employee code, leave type or reason" aria-label="Search leave requests"/></span></label>
     <label className="staff-leave-status-filter"><FieldLabel label="Status" status="none"/><Select value={status} onChange={value=>{setStatus(value);setRequestPage(1);}} ariaLabel="Leave request status" options={statusOptions}/></label>
     <label className="staff-leave-type-filter"><FieldLabel label="Leave type" status="none"/><Select value={filterLeaveTypeID} onChange={value=>{setFilterLeaveTypeID(value);setRequestPage(1);}} ariaLabel="Filter leave requests by type" options={requestTypeOptions}/></label>
     <label className="staff-leave-academic-year-filter"><FieldLabel label="Academic Year" status="none"/><Select value={requestAcademicYearID} onChange={value=>{setRequestAcademicYearID(value);setRequestPage(1);}} ariaLabel="Filter leave requests by Academic Year" options={requestAcademicYearOptions} disabled={holidayAcademicYears.isPending||holidayAcademicYears.isError}/></label>
     {holidayAcademicYears.isError&&<p className="staff-leave-error staff-leave-academic-year-error" role="alert">Unable to load Academic Year options. <button type="button" onClick={()=>void holidayAcademicYears.refetch()}>Try again</button></p>}
     <button type="button" className="staff-leave-advanced-toggle" aria-expanded={showAdvancedFilters} aria-controls="staff-leave-advanced-filters" onClick={()=>setShowAdvancedFilters(value=>!value)}><Settings2 size={15}/>{showAdvancedFilters?"Hide advanced filters":"Advanced filters"}{advancedFilterCount>0&&<span>{advancedFilterCount}</span>}</button>
    </div>
    {showAdvancedFilters&&<div className="staff-leave-filters" id="staff-leave-advanced-filters">
      <label><FieldLabel label="From date" status="none"/><DatePicker value={fromDate} onChange={value=>{setFromDate(value);setRequestPage(1);}} ariaLabel="Leave requests from date" placeholder="Any start date"/></label>
      <label><FieldLabel label="To date" status="none"/><DatePicker value={toDate} onChange={value=>{setToDate(value);setRequestPage(1);}} ariaLabel="Leave requests to date" placeholder="Any end date" invalid={Boolean(toDateError)} describedBy={toDateError?"leave-filter-to-date-error":undefined}/>{toDateError&&<small id="leave-filter-to-date-error" className="app-field-error" role="alert">{toDateError}</small>}</label>
      {incompleteDateRange&&<p className="staff-leave-date-range-hint" role="status">Select both a From date and a To date to filter by date range.</p>}
     </div>}
     {!validRequestDateRange&&validDateRange&&<p className="staff-leave-error" role="alert">The selected date range does not overlap the chosen Academic Year.</p>}
    {(status!==""||filterLeaveTypeID!=="0"||requestAcademicYearID!=="0"||requestSearch.trim()||fromDate||toDate)&&<div className="staff-leave-filter-actions"><button type="button" className="staff-secondary-button" onClick={()=>{setStatus("");setFilterLeaveTypeID("0");setRequestAcademicYearID("0");setRequestSearch("");setFromDate("");setToDate("");setRequestPage(1);}}>Clear filters</button></div>}
    {validRequestDateRange&&requests.isPending&&<p role="status">Loading leave requests…</p>}
    {validRequestDateRange&&requests.isError&&<p className="staff-leave-error" role="alert">Unable to load leave requests. <button type="button" onClick={()=>void requests.refetch()}>Try again</button></p>}
    {validRequestDateRange&&requests.isSuccess&&requests.data.data.length===0&&<p className="staff-leave-empty">No leave requests match these filters.</p>}
    {validRequestDateRange&&requests.data&&requests.data.data.length>0&&<><p className="staff-leave-balance-demo-note">Balance figures are illustrative sample data only. Real leave entitlement and balance tracking are planned for Phase 2.</p><div className="staff-leave-table-wrap">
     <table className="staff-leave-requests-table" aria-label="Staff leave applications">
      <thead><tr><th scope="col">Staff member</th><th scope="col">Leave</th><th scope="col">Dates</th><th scope="col">Days</th><th scope="col">Balance (sample)</th><th scope="col">Status</th><th scope="col">Actions</th></tr></thead>
      <tbody>{requests.data.data.map(item=><tr key={item.id}>
       <td data-label="Staff member"><div className="staff-leave-table-staff"><strong>{item.staff_name||"Staff"}</strong><small>{item.employee_code||"—"}</small></div></td>
       <td data-label="Leave type"><span className="staff-leave-type-code" title={item.leave_type_name||"Leave"} aria-label={item.leave_type_name||"Leave"}>{(types.data?.data.find(type=>type.id===item.leave_type_id)?.code||leaveTypeShortName(item.leave_type_name||"Leave"))}</span></td>
       <td data-label="Dates"><div className="staff-leave-table-dates"><time dateTime={item.start_date}>{leaveDateRangeLabel(item.start_date,item.status==="partially_cancelled"?(item.effective_end_date||item.end_date):item.end_date)}</time></div></td>
       <td data-label="Duration"><span className="staff-leave-duration">{leaveDurationLabel({...item,end_date:item.status==="partially_cancelled"?(item.effective_end_date||item.end_date):item.end_date})}</span></td>
       <td data-label="Balance (sample)"><div className="staff-leave-balance-sample"><strong>14 days available</strong><small>18 allotted · 4 used · 2 pending</small><span>Demo data</span></div></td>
       <td data-label="Status"><span className={"staff-leave-status "+item.status}>{leaveStatusLabel(item.status)}</span></td>
       <td data-label="Actions"><details className="staff-leave-row-menu">
        <summary aria-label={"Actions for "+(item.staff_name||"staff")+" leave request"} title="Actions"><MoreVertical size={19}/></summary>
        <div className="staff-leave-row-menu-popover" role="group" aria-label="Leave request actions">
         <button type="button" onClick={event=>{event.currentTarget.closest("details")?.removeAttribute("open");setDetailRequestID(item.id);}}><FileText size={14}/> See more details</button>
         {item.status==="pending"&&canDecide&&<><button type="button" className="is-approve" onClick={event=>{event.currentTarget.closest("details")?.removeAttribute("open");setDecisionTarget({id:item.id,decision:"approve"});setDecisionComment("");setDecisionCommentError("");setDecisionError("");}}><Check size={14}/> Approve</button><button type="button" className="is-reject" onClick={event=>{event.currentTarget.closest("details")?.removeAttribute("open");setDecisionTarget({id:item.id,decision:"reject"});setDecisionComment("");setDecisionCommentError("");setDecisionError("");}}><X size={14}/> Reject</button></>}
         {item.status==="pending"&&canManageRequests&&<button type="button" className="is-cancel" onClick={event=>{event.currentTarget.closest("details")?.removeAttribute("open");setCancelReason("");setCancelError("");setCancelTarget(item.id);}}><X size={14}/>Cancel request</button>}
         {item.status==="approved"&&todayDate&&item.end_date.slice(0,10)>=todayDate&&canManageRequests&&<button type="button" className="is-cancel" onClick={event=>{event.currentTarget.closest("details")?.removeAttribute("open");setCancelReason("");setCancelError("");setCancelTarget(item.id);}}><X size={14}/>Cancel approved leave</button>}
        </div>
       </details></td>
      </tr>)}</tbody>
     </table>
    </div></>}
    {detailRequest&&<div className="staff-leave-detail-backdrop" onMouseDown={event=>{if(event.target===event.currentTarget)setDetailRequestID(null);}}>
     <section className="staff-leave-detail-drawer" role="dialog" aria-modal="true" aria-labelledby="staff-leave-detail-title">
      <header className="staff-leave-detail-header">
       <div><span className="staff-leave-detail-eyebrow">STAFF LEAVE</span><h3 id="staff-leave-detail-title">Request overview</h3><p>Review application details and approval history</p></div>
       <button type="button" className="staff-leave-detail-close" aria-label="Close leave request details" onClick={()=>setDetailRequestID(null)}><X size={17}/></button>
      </header>
      <div className="staff-leave-detail-content">
       <div className="staff-leave-detail-person">
        <span className="staff-leave-detail-avatar"><UserRound size={21}/></span>
        <div><strong>{detailRequest.staff_name||"Staff"}</strong><span>{detailRequest.employee_code||"Employee code unavailable"}</span></div>
        <span className={"staff-leave-status "+detailRequest.status}>{leaveStatusLabel(detailRequest.status)}</span>
       </div>
       <section className="staff-leave-detail-section" aria-label="Leave information">
        <h4><CalendarDays size={15}/> Leave information</h4>
        <dl>
         <div><dt>Leave type</dt><dd>{detailRequest.leave_type_name||"Leave"}</dd></div>
         <div><dt>Duration</dt><dd>{leaveDurationLabel(detailRequest)}{detailRequest.duration_type==="half_day"?" · "+(detailRequest.half_day_session==="first_half"?"First half":"Second half"):" · Full day"}</dd></div>
         <div className="staff-leave-detail-wide"><dt>Original leave dates</dt><dd>{leaveDateRangeLabel(detailRequest.start_date,detailRequest.end_date)}</dd></div>
         {detailRequest.status==="partially_cancelled"&&<div className="staff-leave-detail-wide"><dt>Remaining approved dates</dt><dd>{leaveDateRangeLabel(detailRequest.start_date,detailRequest.effective_end_date||detailRequest.end_date)}</dd></div>}
         {detailRequest.cancelled_start_date&&detailRequest.cancelled_end_date&&<div className="staff-leave-detail-wide"><dt>Cancelled dates</dt><dd>{leaveDateRangeLabel(detailRequest.cancelled_start_date,detailRequest.cancelled_end_date)}</dd></div>}
         <div><dt>Submitted on</dt><dd>{detailRequest.created_at?formatSchoolTimestamp(detailRequest.created_at,timeZone):"—"}</dd></div>
        </dl>
       </section>
       <section className="staff-leave-detail-section staff-leave-detail-reason-section" aria-label="Reason for leave">
        <h4><FileText size={15}/> Reason for leave</h4><p className="staff-leave-detail-reason">{detailRequest.reason||"No reason provided"}</p>
       </section>
       <section className="staff-leave-detail-section" aria-label="Decision history">
        <h4><Clock3 size={15}/> Decision history</h4>
        <dl>
         <div><dt>Decision by</dt><dd>{detailRequest.decided_by_username||"Awaiting decision"}</dd></div>
         <div><dt>Decision date</dt><dd>{detailRequest.decided_at?formatSchoolTimestamp(detailRequest.decided_at,timeZone):"—"}</dd></div>
         <div className="staff-leave-detail-wide"><dt>Decision comment</dt><dd>{detailRequest.decision_comment||"No decision comment"}</dd></div>
        </dl>
       </section>
       {detailRequest.cancelled_start_date&&<section className="staff-leave-detail-section" aria-label="Cancellation history">
        <h4><Clock3 size={15}/> Cancellation history</h4>
        <dl>
         <div><dt>Cancelled by</dt><dd>{detailRequest.cancelled_by_username||"—"}</dd></div>
         <div><dt>Cancelled on</dt><dd>{detailRequest.cancelled_at?formatSchoolTimestamp(detailRequest.cancelled_at,timeZone):"—"}</dd></div>
         <div className="staff-leave-detail-wide"><dt>Cancellation reason</dt><dd>{detailRequest.cancellation_reason||"—"}</dd></div>
        </dl>
       </section>}
      </div>
      {detailRequest.status==="pending"&&(canDecide||canManageRequests)&&<footer>
       {canManageRequests&&<button type="button" className="staff-secondary-button" onClick={()=>{setCancelReason("");setCancelError("");setCancelTarget(detailRequest.id);setDetailRequestID(null);}}>Cancel request</button>}
       {canDecide&&<><button type="button" className="staff-secondary-button staff-leave-approve" onClick={()=>{setDecisionTarget({id:detailRequest.id,decision:"approve"});setDecisionComment("");setDecisionCommentError("");setDecisionError("");setDetailRequestID(null);}}>Approve</button><button type="button" className="staff-secondary-button staff-leave-reject" onClick={()=>{setDecisionTarget({id:detailRequest.id,decision:"reject"});setDecisionComment("");setDecisionCommentError("");setDecisionError("");setDetailRequestID(null);}}>Reject</button></>}
      </footer>}
      {detailRequest.status==="approved"&&todayDate&&detailRequest.end_date>=todayDate&&canManageRequests&&<footer>
       <button type="button" className="staff-secondary-button" onClick={()=>{setCancelReason("");setCancelError("");setCancelTarget(detailRequest.id);setDetailRequestID(null);}}>Cancel approved leave</button>
      </footer>}
     </section>
    </div>}
    {validRequestDateRange&&requests.data?.pagination&&requests.data.pagination.total>requestPageSize&&<div className="staff-leave-pagination"><span className="staff-leave-pagination-summary">Showing <strong>{(requestPage-1)*requestPageSize+1}–{Math.min(requestPage*requestPageSize,requests.data.pagination.total)}</strong> of <strong>{requests.data.pagination.total}</strong> requests</span><nav className="staff-leave-pagination-controls" aria-label="Leave request pagination"><span className="staff-leave-pagination-page">Page {requestPage} of {Math.max(1,Math.ceil(requests.data.pagination.total/requestPageSize))}</span><button type="button" className="staff-secondary-button" onClick={()=>setRequestPage(page=>Math.max(1,page-1))} disabled={requestPage===1||requests.isFetching} aria-label="Previous page">Previous</button><button type="button" className="staff-secondary-button staff-leave-pagination-next" onClick={()=>setRequestPage(page=>page+1)} disabled={requestPage*requestPageSize>=requests.data.pagination.total||requests.isFetching} aria-label="Next page">Next <span aria-hidden="true">›</span></button></nav></div>}
   </div>
  </div>}

  {activePane==="holidays"&&<div className="staff-leave-grid staff-leave-holidays-grid">
   <div className="staff-leave-panel staff-leave-holiday-panel"><div className="staff-leave-list-heading"><h3>School holiday calendar</h3><div className="staff-leave-list-actions">{canManageHolidays&&<button type="button" className="primary" onClick={()=>{resetHolidayForm();setHolidayModalOpen(true);}} disabled={!holidayAcademicYear}><Plus size={14}/> Add holiday</button>}<StaffRefreshButton className="staff-secondary-button" onClick={()=>void holidays.refetch()} disabled={!holidayAcademicYear} loading={holidays.isFetching}/></div></div>{<label><FieldLabel label="Academic Year" status="none"/><Select value={holidayAcademicYearID} onChange={v=>{setHolidayAcademicYearID(v);setHolidayDate("");setHolidayEndDate("");setHolidayEditingID(null);setHolidayName("");setHolidayCategory("");setHolidayDescription("");setHolidayFieldErrors({});setHolidayFormError("");}} ariaLabel="Calendar Academic Year" placeholder="Select Academic Year" options={(holidayAcademicYears.data?.data??[]).map(item=>({value:String(item.id),label:item.name+" · "+item.starts_on+" to "+item.ends_on}))} disabled={holidayModalOpen||holidayAcademicYears.isPending||!(holidayAcademicYears.data?.data.length)}/></label>}{holidayAcademicYears.isPending&&<p role="status">Loading Academic Years…</p>}{holidayAcademicYears.isError&&<p className="staff-leave-error" role="alert">Unable to load Academic Years. <button type="button" onClick={()=>void holidayAcademicYears.refetch()}>Try again</button></p>}{!holidayAcademicYears.isPending&&holidayAcademicYears.data?.data.length===0&&<p className="staff-leave-empty">Create an Academic Year in Academic Settings before adding school holidays.</p>}{holidayAcademicYear&&holidays.isPending&&<p role="status">Loading holidays…</p>}{holidayAcademicYear&&holidays.isError&&<p className="staff-leave-error" role="alert">Unable to load holidays. <button type="button" onClick={()=>void holidays.refetch()}>Try again</button></p>}{holidayAcademicYear&&holidays.data?.data.length===0&&<p className="staff-leave-empty">No holidays have been added for this Academic Year.</p>}{holidayAcademicYear&&holidays.data&&holidays.data.data.length>0&&<div className="staff-leave-holiday-summary"><span className="is-active">{holidays.data.data.filter(item=>item.is_active).length} active</span><span className="is-inactive">{holidays.data.data.filter(item=>!item.is_active).length} inactive</span><span className="is-info">{holidays.data.data.length} total</span></div>}{holidayAcademicYear&&holidayRows.map(item=><div className="staff-leave-holiday-row" key={item.id}><div className="staff-leave-holiday-dates"><time dateTime={item.start_date}>{formatHolidayDate(item.start_date)}</time>{item.start_date!==item.end_date&&<><span aria-hidden="true">–</span><time dateTime={item.end_date}>{formatHolidayDate(item.end_date)}</time></>}<small>{holidayDurationDays(item.start_date,item.end_date)} {holidayDurationDays(item.start_date,item.end_date)===1?"day":"days"}</small></div><div className="staff-leave-holiday-details"><strong>{item.name}</strong><span className="staff-leave-category is-info">{holidayCategoryLabel(item.category)}</span>{item.description&&<small>{item.description}</small>}</div><span className={item.is_active?"staff-leave-holiday-active is-active":"staff-leave-holiday-inactive is-inactive"}>{item.is_active?"Active":"Inactive"}</span>{canManageHolidays&&<div className="staff-leave-holiday-actions"><button type="button" className="staff-secondary-button" onClick={()=>{setHolidayEditingID(item.id);setHolidayEditingIsActive(item.is_active);setHolidayDate(item.start_date);setHolidayEndDate(item.end_date);setHolidayName(item.name);setHolidayCategory(item.category);setHolidayDescription(item.description??"");setHolidayFieldErrors({});setHolidayFormError("");setHolidayModalOpen(true);}}>Edit</button>{item.is_active?<button type="button" className="staff-leave-reject" onClick={()=>setHolidayToDeactivate(item)}>Deactivate</button>:<button type="button" className="staff-secondary-button" onClick={()=>setHolidayToReactivate(item)}>Reactivate</button>}</div>}</div>)}</div>
  </div>}

  <Modal open={requestModalOpen} title="New request on behalf of staff" description="Submit a leave application for an eligible employee. It will remain pending until an authorized reviewer decides it." onClose={closeRequestModal} closeDisabled={createRequest.isPending}>
   <form className="staff-leave-panel staff-leave-form" onSubmit={submitRequest} noValidate>
    <p className="staff-leave-note">This request will be submitted by your account for the selected employee and will remain pending until an authorized reviewer decides it.</p>
    <label><FieldLabel label="Staff member" required/><StaffMemberCombobox value={requestStaffID} options={requestStaffOptions} onChange={v=>{setRequestStaffID(v);setStartDate("");setEndDate("");setErrors({});setRequestFormError("");}} invalid={Boolean(errors.staff)} describedBy={errors.staff?"leave-staff-error":undefined}/>{errors.staff&&<small id="leave-staff-error" className="app-field-error" role="alert">{errors.staff}</small>}</label>
    <label><FieldLabel label="Leave type" required/><Select value={leaveTypeID} onChange={v=>{setLeaveTypeID(v);setErrors(current=>({...current,leave_type:""}));setRequestFormError("");}} ariaLabel="Leave type" placeholder="Select leave type" options={typeOptions} invalid={Boolean(errors.leave_type)} describedBy={errors.leave_type?"leave-type-error":undefined}/>{errors.leave_type&&<small id="leave-type-error" className="app-field-error" role="alert">{errors.leave_type}</small>}{types.isPending&&<small role="status">Loading the system leave catalogue…</small>}
     {types.isError&&<p className="staff-leave-error" role="alert">Unable to load leave types. <button type="button" onClick={()=>void types.refetch()}>Try again</button></p>}
     {!types.isPending&&!types.isError&&activeTypes.length===0&&<small className="app-field-error" role="alert">No active system leave types are available. Contact support before submitting a request.</small>}</label>
    <div className="staff-leave-date-grid"><label><FieldLabel label="Start date" required/><DatePicker value={startDate} min={requestMinDate} max={requestMaxDate} onChange={v=>{setStartDate(v);setErrors(current=>({...current,start_date:"",end_date:v&&endDate&&endDate<v?"End date must be on or after the start date.":"",duration:duration==="half_day"&&v!==endDate?"Half-day leave must cover one date only.":""}));setRequestFormError("");}} ariaLabel="Leave start date" placeholder="Start date" withinModal invalid={Boolean(errors.start_date)} describedBy={errors.start_date?"leave-start-date-error":undefined}/>{errors.start_date&&<small id="leave-start-date-error" className="app-field-error" role="alert">{errors.start_date}</small>}</label><label><FieldLabel label="End date" required/><DatePicker value={endDate} min={requestMinDate&&startDate&&startDate>requestMinDate?startDate:requestMinDate} max={requestMaxDate} onChange={v=>{setEndDate(v);setErrors(current=>({...current,end_date:v&&startDate&&v<startDate?"End date must be on or after the start date.":"",duration:duration==="half_day"&&v!==startDate?"Half-day leave must cover one date only.":""}));setRequestFormError("");}} ariaLabel="Leave end date" placeholder="End date" withinModal invalid={Boolean(errors.end_date)} describedBy={errors.end_date?"leave-end-date-error":undefined}/>{errors.end_date&&<small id="leave-end-date-error" className="app-field-error" role="alert">{errors.end_date}</small>}</label></div>
    {selectedRequestStaff&&<p className="staff-leave-note">Leave dates must be today or later, on or after joining date{selectedRequestStaff.joining_date?` (${formatHolidayDate(selectedRequestStaff.joining_date.slice(0,10))})`:""}{selectedRequestStaff.employment_end_date?`, and no later than the last working date (${formatHolidayDate(selectedRequestStaff.employment_end_date.slice(0,10))})`:""}. The last working date is included.</p>}
    <label><FieldLabel label="Duration" required/><Select value={duration} onChange={v=>{setDuration(v as Duration);setErrors(current=>({...current,duration:v==="half_day"&&startDate!==endDate?"Half-day leave must cover one date only.":""}));setRequestFormError("");}} ariaLabel="Leave duration" options={[{value:"full_day",label:"Full day"},{value:"half_day",label:"Half day"}]} invalid={Boolean(errors.duration)} describedBy={errors.duration?"leave-duration-error":undefined}/>{errors.duration&&<small id="leave-duration-error" className="app-field-error" role="alert">{errors.duration}</small>}</label>
    {duration==="half_day"&&<label><FieldLabel label="Half-day session" conditional/><Select value={halfDaySession} onChange={v=>{setHalfDaySession(v);setRequestFormError("");}} ariaLabel="Half-day session" options={[{value:"first_half",label:"First half"},{value:"second_half",label:"Second half"}]}/></label>}
    <label><FieldLabel label="Reason" required/><textarea value={reason} onChange={e=>{setReason(e.target.value);setErrors(current=>({...current,reason:""}));setRequestFormError("");}} maxLength={1000} rows={3} aria-invalid={Boolean(errors.reason)} aria-describedby={errors.reason?"leave-reason-error":undefined}/>{errors.reason&&<small id="leave-reason-error" className="app-field-error" role="alert">{errors.reason}</small>}</label>
    {requestFormError&&<p className="staff-leave-error" role="alert">{requestFormError}</p>}
   <div className="app-modal-actions staff-leave-modal-actions"><button type="button" className="staff-secondary-button" onClick={closeRequestModal} disabled={createRequest.isPending}>Cancel</button><button className="primary" type="submit" disabled={createRequest.isPending||!activeTypes.length||!activeStaff.length}>{createRequest.isPending?"Submitting…":"Submit request"}</button></div>
   </form>
  </Modal>
  <Modal open={holidayModalOpen} title={holidayEditingID?"Edit school holiday":"Add school holiday"} description={holidayEditingID?"Update the holiday details for the selected Academic Year.":"Add a one-day holiday or a continuous date range to the selected Academic Year."} onClose={closeHolidayModal} closeDisabled={saveHoliday.isPending}>
   <form className="staff-leave-modal-form" onSubmit={submitHoliday} noValidate><p className="staff-leave-note">Academic Year: <strong>{holidayAcademicYear?.name??"Not selected"}</strong>{holidayAcademicYear?` · ${holidayAcademicYear.starts_on} to ${holidayAcademicYear.ends_on}`:""}</p><div className="staff-leave-date-grid"><label><FieldLabel label="Start date" required/><DatePicker value={holidayDate} min={holidayAcademicYear?.starts_on} max={holidayAcademicYear?.ends_on} disabled={!holidayAcademicYear} onChange={v=>{setHolidayDate(v);if(!holidayEndDate||holidayEndDate===holidayDate)setHolidayEndDate(v);setHolidayFieldErrors(current=>({...current,start_date:"",end_date:v&&holidayEndDate&&holidayEndDate<v?"End date must be on or after the start date.":""}));setHolidayFormError("");}} ariaLabel="Holiday start date" placeholder="Start date" withinModal invalid={Boolean(holidayFieldErrors.start_date)} describedBy={holidayFieldErrors.start_date?"holiday-start-date-error":undefined}/>{holidayFieldErrors.start_date&&<small id="holiday-start-date-error" className="app-field-error" role="alert">{holidayFieldErrors.start_date}</small>}</label><label><FieldLabel label="End date" required/><DatePicker value={holidayEndDate} min={holidayDate||holidayAcademicYear?.starts_on} max={holidayAcademicYear?.ends_on} disabled={!holidayAcademicYear} onChange={v=>{setHolidayEndDate(v);setHolidayFieldErrors(current=>({...current,end_date:v&&holidayDate&&v<holidayDate?"End date must be on or after the start date.":""}));setHolidayFormError("");}} ariaLabel="Holiday end date" placeholder="End date" withinModal invalid={Boolean(holidayFieldErrors.end_date)} describedBy={holidayFieldErrors.end_date?"holiday-end-date-error":undefined}/>{holidayFieldErrors.end_date&&<small id="holiday-end-date-error" className="app-field-error" role="alert">{holidayFieldErrors.end_date}</small>}</label></div><label><FieldLabel label="Category" required/><Select value={holidayCategory} onChange={v=>{setHolidayCategory(v as SchoolHolidayCategory|"");setHolidayFieldErrors(current=>({...current,category:""}));setHolidayFormError("");}} ariaLabel="Holiday category" placeholder="Select category" options={SCHOOL_HOLIDAY_CATEGORIES.map(item=>({value:item.value,label:item.label}))} invalid={Boolean(holidayFieldErrors.category)} describedBy={holidayFieldErrors.category?"holiday-category-error":undefined}/>{holidayFieldErrors.category&&<small id="holiday-category-error" className="app-field-error" role="alert">{holidayFieldErrors.category}</small>}</label><label><FieldLabel label="Holiday name" required/><input value={holidayName} onChange={e=>{setHolidayName(e.target.value);setHolidayFieldErrors(current=>({...current,name:""}));setHolidayFormError("");}} maxLength={160} placeholder="e.g. Summer Vacation, Winter Vacation or Vacation" aria-invalid={Boolean(holidayFieldErrors.name)} aria-describedby={holidayFieldErrors.name?"holiday-name-error":undefined}/>{holidayFieldErrors.name&&<small id="holiday-name-error" className="app-field-error" role="alert">{holidayFieldErrors.name}</small>}</label><label><FieldLabel label="Description"/><textarea value={holidayDescription} onChange={e=>{setHolidayDescription(e.target.value);setHolidayFormError("");}} maxLength={1000} rows={3}/></label>{holidayFormError&&<p className="staff-leave-error" role="alert">{holidayFormError}</p>}<div className="app-modal-actions staff-leave-modal-actions"><button type="button" className="staff-secondary-button" onClick={closeHolidayModal} disabled={saveHoliday.isPending}>Cancel</button><button className="primary" type="submit" disabled={saveHoliday.isPending||!holidayAcademicYear}>{saveHoliday.isPending?"Saving…":holidayEditingID?"Save changes":"Save holiday"}</button></div></form>
  </Modal>
  <Modal open={decisionTarget!==null} title={decisionTarget?.decision==="approve"?"Approve leave request":"Reject leave request"} description={<>{decisionTarget?.decision==="approve"?"Confirm approval for ":"A rejection comment is required for "}<strong className="staff-leave-confirm-value">{requests.data?.data.find(item=>item.id===decisionTarget?.id)?.staff_name||"the selected staff member"}</strong> — <strong className="staff-leave-confirm-value">{requests.data?.data.find(item=>item.id===decisionTarget?.id)?.leave_type_name||"Leave"}</strong> on <strong className="staff-leave-confirm-value">{(()=>{const item=requests.data?.data.find(row=>row.id===decisionTarget?.id);return item?leaveDateRangeLabel(item.start_date,item.end_date):"the selected dates";})()}</strong>. {decisionTarget?.decision==="approve"?"This will create linked L attendance entries for the approved date(s). Existing attendance conflicts will block the entire approval.":"This decision will be recorded in the audit history."}</>} onClose={()=>{if(!decide.isPending){setDecisionTarget(null);setDecisionCommentError("");setDecisionError("");}}} closeDisabled={decide.isPending}>
   {decisionTarget?.decision==="reject"&&<div className="staff-leave-modal-form"><label><FieldLabel label="Decision comment" required/><textarea value={decisionComment} onChange={e=>{setDecisionComment(e.target.value);setDecisionError("");if(e.target.value.trim())setDecisionCommentError("");}} maxLength={1000} rows={3} aria-invalid={Boolean(decisionCommentError)} aria-describedby={decisionCommentError?"leave-decision-comment-error":undefined}/>{decisionCommentError&&<small id="leave-decision-comment-error" className="app-field-error" role="alert">{decisionCommentError}</small>}</label></div>}
   {decisionError&&<p className="staff-leave-error" role="alert">{decisionError}</p>}
   <div className="app-modal-actions staff-leave-modal-actions"><button type="button" className="staff-secondary-button" onClick={()=>{setDecisionTarget(null);setDecisionCommentError("");setDecisionError("");}} disabled={decide.isPending}>Back</button><button type="button" className="primary" onClick={()=>void confirmDecision()} disabled={decide.isPending}>{decide.isPending?"Saving…":decisionTarget?.decision==="approve"?"Confirm approval":"Confirm rejection"}</button></div>
  </Modal>

  <ConfirmDialog open={holidayToDeactivate!==null} title="Deactivate school holiday?" description={holidayToDeactivate ? <>This will deactivate <strong className="staff-leave-confirm-value">{holidayToDeactivate.name}</strong> in the school calendar. Existing attendance records will not be changed.</> : ""} confirmLabel="Deactivate holiday" pending={saveHoliday.isPending} onCancel={()=>setHolidayToDeactivate(null)} onConfirm={()=>{if(!canManageHolidays||!holidayToDeactivate){setHolidayToDeactivate(null);return;}if(writeLocks.current.holiday)return;writeLocks.current.holiday=true;void saveHoliday.mutateAsync({id:holidayToDeactivate.id,academic_year_id:holidayToDeactivate.academic_year_id,holiday_date:holidayToDeactivate.start_date,start_date:holidayToDeactivate.start_date,end_date:holidayToDeactivate.end_date,name:holidayToDeactivate.name,category:holidayToDeactivate.category,description:holidayToDeactivate.description??null,is_active:false}).then(()=>{notifyToast("success","Holiday deactivated.");if(holidayEditingID===holidayToDeactivate.id)setHolidayEditingIsActive(false);setHolidayToDeactivate(null);}).catch(e=>notifyToast("error",errorText(e,"Unable to deactivate holiday."))).finally(()=>{writeLocks.current.holiday=false;});}}/>
  <ConfirmDialog open={holidayToReactivate!==null} title="Reactivate school holiday?" description={holidayToReactivate ? <>Restore <strong className="staff-leave-confirm-value">{holidayToReactivate.name}</strong> to the active school calendar?</> : ""} confirmLabel="Reactivate holiday" pending={saveHoliday.isPending} onCancel={()=>setHolidayToReactivate(null)} onConfirm={()=>{if(!canManageHolidays||!holidayToReactivate){setHolidayToReactivate(null);return;}if(writeLocks.current.holiday)return;writeLocks.current.holiday=true;void saveHoliday.mutateAsync({id:holidayToReactivate.id,academic_year_id:holidayToReactivate.academic_year_id,holiday_date:holidayToReactivate.start_date,start_date:holidayToReactivate.start_date,end_date:holidayToReactivate.end_date,name:holidayToReactivate.name,category:holidayToReactivate.category,description:holidayToReactivate.description??null,is_active:true}).then(()=>{notifyToast("success","Holiday reactivated.");if(holidayEditingID===holidayToReactivate.id)setHolidayEditingIsActive(true);setHolidayToReactivate(null);}).catch(e=>notifyToast("error",errorText(e,"Unable to reactivate holiday."))).finally(()=>{writeLocks.current.holiday=false;});}}/>
  <ConfirmDialog open={requestConfirmOpen} title="Submit leave request?" description={<>
   <div className="staff-leave-submit-summary">
    <p><strong className="staff-leave-confirm-value">{activeStaff.find(item=>String(item.principal_id)===requestStaffID)?.full_name||"The selected staff member"}</strong> is applying for <strong className="staff-leave-confirm-value">{activeTypes.find(item=>String(item.id)===leaveTypeID)?.name||"leave"}</strong> {startDate===endDate?"on":"from"} <strong className="staff-leave-confirm-value">{startDate&&formatHolidayDate(startDate)}{startDate!==endDate&&endDate?" to "+formatHolidayDate(endDate):""}</strong> ({duration==="half_day"?"half day":"full day"}).</p>
    <p>Your request will be sent to the school for approval.</p>
   </div>
   {pendingRequestCount===1&&existingPendingRequest&&<div className="staff-leave-pending-warning"><strong>One other request is waiting for approval:</strong><span>{existingPendingRequest.leave_type_name||"Leave"} · {leaveDateRangeLabel(existingPendingRequest.start_date,existingPendingRequest.end_date)} · Pending</span><small>You can still submit this request because the dates are different.</small></div>}
   {pendingRequestCount>1&&<div className="staff-leave-pending-warning"><strong>You already have {pendingRequestCount} requests waiting for approval.</strong><small>You can still submit this request because the dates are different.</small></div>}
  </>} confirmLabel="Submit request" pending={createRequest.isPending} onCancel={()=>setRequestConfirmOpen(false)} onConfirm={()=>void confirmRequest()}/>
  <ConfirmDialog open={requestCloseConfirmOpen} title="Discard leave request details?" description="The information entered in this form will be lost. No request has been submitted." confirmLabel="Discard details" onCancel={()=>setRequestCloseConfirmOpen(false)} onConfirm={()=>{setRequestCloseConfirmOpen(false);setRequestModalOpen(false);resetRequestForm();}}/>
  <ConfirmDialog open={holidayCloseConfirmOpen} title="Discard holiday details?" description="The holiday details entered in this form will be lost. No changes have been saved." confirmLabel="Discard details" onCancel={()=>setHolidayCloseConfirmOpen(false)} onConfirm={()=>{setHolidayCloseConfirmOpen(false);setHolidayModalOpen(false);resetHolidayForm();}}/>
  <ConfirmDialog open={holidayConfirmOpen} title={holidayEditingID?"Confirm holiday changes?":"Confirm new school holiday?"} description={<>{holidayEditingID?"Save changes to":"Add"} <strong className="staff-leave-confirm-value">{holidayName.trim()}</strong> from <strong className="staff-leave-confirm-value">{holidayDate&&formatHolidayDate(holidayDate)} to {holidayEndDate&&formatHolidayDate(holidayEndDate)}</strong> ({holidayDate&&holidayEndDate?holidayDurationDays(holidayDate,holidayEndDate):0} inclusive day(s)) in <strong className="staff-leave-confirm-value">{holidayAcademicYear?.name||"the selected Academic Year"}</strong>?</>} confirmLabel={holidayEditingID?"Confirm changes":"Save holiday"} pending={saveHoliday.isPending} onCancel={()=>setHolidayConfirmOpen(false)} onConfirm={()=>void confirmHoliday()}/>
  <Modal open={cancelTarget!==null}
    title={requests.data?.data.find(item=>item.id===cancelTarget)?.status==="pending"?"Cancel leave request?":"Cancel approved leave?"}
    description={(()=>{const item=requests.data?.data.find(row=>row.id===cancelTarget);if(!item)return "";if(item.status==="pending")return <>Cancel <strong className="staff-leave-confirm-value">{item.staff_name||"the selected staff member"}</strong>’s pending <strong className="staff-leave-confirm-value">{item.leave_type_name||"Leave"}</strong> request for <strong className="staff-leave-confirm-value">{leaveDateRangeLabel(item.start_date,item.end_date)}</strong>?</>;if(item.status!=="approved")return "";const from=item.start_date<todayDate?todayDate:item.start_date;return <>Cancel <strong className="staff-leave-confirm-value">{item.staff_name||"the selected staff member"}</strong>’s approved <strong className="staff-leave-confirm-value">{item.leave_type_name||"Leave"}</strong> from <strong className="staff-leave-confirm-value">{leaveDateRangeLabel(from,item.end_date)}</strong>. Past approved dates will remain unchanged; only today and future dates will be cancelled.</>;})()}
    onClose={()=>{if(!cancel.isPending){setCancelTarget(null);setCancelReason("");setCancelError("");}}}
    closeDisabled={cancel.isPending}>
    <div className="staff-leave-cancel-content">
     {requests.data?.data.find(item=>item.id===cancelTarget)?.status==="approved"&&<label className="staff-leave-cancellation-reason"><FieldLabel label="Cancellation reason" required/><textarea value={cancelReason} maxLength={1000} rows={3} onChange={event=>{setCancelReason(event.target.value);setCancelError("");}} placeholder="Explain why this approved leave is being cancelled."/></label>}
     {cancelError&&<p className="staff-leave-error" role="alert">{cancelError}</p>}
     <div className="app-modal-actions staff-leave-modal-actions">
      <button type="button" className="app-modal-cancel staff-secondary-button" onClick={()=>{setCancelTarget(null);setCancelReason("");setCancelError("");}} disabled={cancel.isPending}>Cancel</button>
      <button type="button" className="app-modal-confirm primary" onClick={()=>void confirmCancel()} disabled={cancel.isPending}>{cancel.isPending?"Saving…":requests.data?.data.find(item=>item.id===cancelTarget)?.status==="pending"?"Cancel request":"Confirm cancellation"}</button>
     </div>
    </div>
   </Modal>
 </section>;
}
