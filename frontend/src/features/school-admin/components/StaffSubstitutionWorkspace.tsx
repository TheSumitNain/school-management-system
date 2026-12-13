import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { useDebouncedValue } from "../../../shared/hooks/useDebouncedValue";
import { CalendarDays, Clock3, Download, Plus, Search, UserRound, XCircle } from "lucide-react";
import { StaffRefreshButton } from "./StaffRefreshButton";
import { ApiError } from "../../../lib/api";
import { notifyToast } from "../../../shared/notifications";
import { ConfirmDialog } from "../../../shared/components/ConfirmDialog";
import { Modal } from "../../../shared/components/Modal";
import { DatePicker } from "../../../shared/components/DatePicker";
import { Select } from "../../../shared/components/Select";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { useSchoolTimezone } from "../../../shared/date/SchoolTimezoneContext";
import { schoolDateValueForTimezone } from "../../../shared/date/schoolDate";
import { getStaffSubstitutions } from "../api";
import type { StaffRecord, StaffSubstitution, StaffSubstitutionUncoveredPeriod } from "../api";
import {
  staffSubstitutionQueryKeys, staffLeaveQueryKeys, useCancelStaffSubstitutionMutation, useCreateStaffSubstitutionMutation, useReplaceStaffSubstitutionMutation, useStaffSubstitutionsQuery,
  useStaffSubstitutionLessonOptionsQuery, useStaffSubstitutionTimetableYearQuery, useStaffLeaveRequestsQuery, useStaffSubstitutionCandidatesQuery, useStaffSubstitutionUncoveredQuery, useMarkStaffSubstitutionUncoveredMutation,
} from "../queries";
import "./StaffSubstitutionWorkspace.css";

type Props={active:boolean;permissions:string[];staff:StaffRecord[];canSearchStaff:boolean;staffSearch:string;staffSearchPending:boolean;staffSearchError:boolean;onStaffSearchChange:(value:string)=>void;onRetryStaffSearch:()=>void};
const weekdays=["Monday","Tuesday","Wednesday","Thursday","Friday","Saturday","Sunday"];
function monthRange(today:string){const parts=today.split("-").map(Number);const year=parts[0],month=parts[1];const last=new Date(Date.UTC(year,month,0)).getUTCDate();return {from:year+"-"+String(month).padStart(2,"0")+"-01",to:year+"-"+String(month).padStart(2,"0")+"-"+String(last).padStart(2,"0")};}
function substitutionStatus(item:StaffSubstitution,today:string){return item.status==="cancelled"?"Cancelled":!today?"Unavailable":item.cover_date<today?"Completed":"Scheduled";}
function weekdayOf(value:string){const day=new Date(value+"T00:00:00Z").getUTCDay();return day===0?7:day;}
function formatDate(value:string){return new Date(value+"T00:00:00Z").toLocaleDateString("en-IN",{timeZone:"UTC",day:"2-digit",month:"short",year:"numeric"});}
class StaffSubstitutionExportError extends Error{constructor(message:string){super(message);this.name="StaffSubstitutionExportError";}}
function errorText(error:unknown,fallback:string){return error instanceof ApiError?error.message:error instanceof StaffSubstitutionExportError?error.message:fallback;}
function substitutionCsvCell(value:string|number|null|undefined){
  const raw=String(value??"");
  const safe=/^\s*(?:=|\+|-|@)/.test(raw)?"'"+raw:raw;
  return '"'+safe.replace(/"/g,'""')+'"';
}
function downloadSubstitutionCsv(rows:StaffSubstitution[],today:string){
  const header=["Cover date","Class","Section","Subject","Period","Start time","End time","Room","Original teacher","Substitute teacher","Status","Leave request ID"];
  const values=[header,...rows.map(item=>[
    item.cover_date,item.class_name,item.section_name,item.subject_name,item.period_number,
    item.starts_at,item.ends_at,item.room??"",item.original_teacher_name,item.substitute_teacher_name,
    substitutionStatus(item,today),
    item.approved_leave_request_id??"",
  ])];
  const csv=values.map(row=>row.map(substitutionCsvCell).join(",")).join("\r\n");
  const blob=new Blob(["\uFEFF",csv],{type:"text/csv;charset=utf-8"});
  const url=URL.createObjectURL(blob);
  const link=document.createElement("a");
  link.href=url;link.download="staff-substitution-history.csv";
  document.body.appendChild(link);link.click();link.remove();
  window.setTimeout(()=>URL.revokeObjectURL(url),1000);
}

export function StaffSubstitutionWorkspace({active,permissions,staff,canSearchStaff,staffSearch,staffSearchPending,staffSearchError,onStaffSearchChange,onRetryStaffSearch}:Props){
  const {timeZone,configured}=useSchoolTimezone();
  const todayDate=configured&&timeZone?schoolDateValueForTimezone(timeZone):"";
  const canRead=permissions.includes("staff.substitutions.read");
  const canManage=permissions.includes("staff.substitutions.manage");
  const canReadTimetable=permissions.includes("timetable.read");
  const canReadLeave=permissions.includes("staff.leave.read");
  const range=useMemo(()=>todayDate?monthRange(todayDate):{from:"",to:""},[todayDate]);
  const [fromDate,setFromDate]=useState(range.from);
  const [toDate,setToDate]=useState(range.to);
  const [filterStaffID,setFilterStaffID]=useState("0");
  const [staffSuggestionsOpen,setStaffSuggestionsOpen]=useState(false);
  const [activeStaffSuggestion,setActiveStaffSuggestion]=useState(0);
  const [substitutionPage,setSubstitutionPage]=useState(1);
  const [uncoveredPage,setUncoveredPage]=useState(1);
  const [uncoveredConfirmOpen,setUncoveredConfirmOpen]=useState(false);
  const [isExporting,setIsExporting]=useState(false);
  const substitutionPageSize=50;
  const [assignModalOpen,setAssignModalOpen]=useState(false);
  const [entryID,setEntryID]=useState("");
  const [lessonSearch,setLessonSearch]=useState("");
  const [lessonPage,setLessonPage]=useState(1);
  const debouncedLessonSearch=useDebouncedValue(lessonSearch,300);
  const lessonSearchPending=lessonSearch!==debouncedLessonSearch;
  const [coverDate,setCoverDate]=useState("");
  const [substituteID,setSubstituteID]=useState("");
  const [leaveRequestID,setLeaveRequestID]=useState("");
  const [reason,setReason]=useState("");
  const [fieldErrors,setFieldErrors]=useState<Record<string,string>>({});
  const [formError,setFormError]=useState("");
  const [cancelTarget,setCancelTarget]=useState<StaffSubstitution|null>(null);
  const [replaceTarget,setReplaceTarget]=useState<StaffSubstitution|null>(null);
  const [replaceConfirmOpen,setReplaceConfirmOpen]=useState(false);
  const writeLocks=useRef({create:false,cancel:false,uncovered:false});
  const exportAbortController=useRef<AbortController|null>(null);
  useEffect(()=>{
    if(todayDate&&!fromDate&&!toDate){
      setFromDate(range.from);
      setToDate(range.to);
    }
  },[todayDate,range.from,range.to,fromDate,toDate]);
  useEffect(()=>{
    if(!canManage){setCancelTarget(null);setReplaceTarget(null);setReplaceConfirmOpen(false);}
    if(!canReadTimetable)setEntryID("");
    if(!canReadLeave)setLeaveRequestID("");
  },[canManage,canReadTimetable,canReadLeave]);

  const yearQuery=useStaffSubstitutionTimetableYearQuery(active&&canManage&&canReadTimetable);
  const academicYearID=yearQuery.data?.academic_year?.id??0;
  // Resolve the persisted lesson with the cleared search immediately; do not issue a stale-debounce lookup first.
  const timetableSearch=replaceTarget?"":debouncedLessonSearch;
  const timetableQuery=useStaffSubstitutionLessonOptionsQuery(academicYearID,timetableSearch,lessonPage,active&&canManage&&canReadTimetable,replaceTarget?.timetable_entry_id??0);
  const entries=canManage&&canReadTimetable?(timetableQuery.data?.entries??[]):[];
  const selectedEntry=entries.find(item=>String(item.id)===entryID);
  const originalTeacherID=selectedEntry?.teacher_principal_id??0;
  // Keep replacement eligibility keyed to the persisted cover while the lesson-options query refreshes.
  // Clearing the disabled lesson search can briefly remove selectedEntry; deriving the candidate
  // query from that transient list state would disable/re-enable it and issue a duplicate lookup.
  const candidateTimetableEntryID=replaceTarget?.timetable_entry_id??selectedEntry?.id??0;
  const candidateCoverDate=replaceTarget?.cover_date??coverDate;
  const candidateQuery=useStaffSubstitutionCandidatesQuery(
    candidateTimetableEntryID,
    candidateCoverDate,
    active&&canManage&&canReadTimetable&&candidateTimetableEntryID>0&&Boolean(candidateCoverDate)&&
      (Boolean(replaceTarget)||(selectedEntry!==undefined&&weekdayOf(coverDate)===selectedEntry.day_of_week)),
    replaceTarget?.id??0,
  );
  const leaveQuery=useStaffLeaveRequestsQuery({status:"approved",staffPrincipalID:originalTeacherID,fromDate:coverDate||undefined,toDate:coverDate||undefined,page:1,pageSize:50},active&&canManage&&canReadLeave&&Boolean(selectedEntry)&&originalTeacherID>0&&Boolean(coverDate)&&weekdayOf(coverDate)===selectedEntry?.day_of_week);
  const eligibleLeaveRequests=canManage&&canReadLeave?(leaveQuery.data?.data??[]).filter(item=>item.status==="approved"&&item.duration_type==="full_day"&&item.start_date<=coverDate&&(item.effective_end_date||item.end_date)>=coverDate):[];
  const validRange=Boolean(fromDate&&toDate&&fromDate<=toDate);
  const filtersChanged=fromDate!==range.from||toDate!==range.to||filterStaffID!=="0"||staffSearch.trim().length>0;
  const queryClient=useQueryClient();
  const substitutionsQuery=useStaffSubstitutionsQuery({fromDate,toDate,staffPrincipalID:Number(filterStaffID)||undefined,page:substitutionPage,pageSize:substitutionPageSize},active&&canRead&&validRange);
  const uncoveredQuery=useStaffSubstitutionUncoveredQuery({fromDate,toDate,page:uncoveredPage,pageSize:substitutionPageSize},active&&canRead&&validRange);
  const substitutionPageOutOfRange=Boolean(substitutionsQuery.data?.pagination&&substitutionPage>Math.max(1,Math.ceil(substitutionsQuery.data.pagination.total/substitutionPageSize)));
  const uncoveredPageOutOfRange=Boolean(uncoveredQuery.data?.pagination&&uncoveredPage>Math.max(1,Math.ceil(uncoveredQuery.data.pagination.total/substitutionPageSize)));
  useEffect(()=>{
    if(!active){
      exportAbortController.current?.abort();
      exportAbortController.current=null;
      void queryClient.cancelQueries({queryKey:staffSubstitutionQueryKeys.all});
      void queryClient.cancelQueries({queryKey:["school-admin","staff","substitutions","lesson-options"]});
      void queryClient.cancelQueries({queryKey:staffLeaveQueryKeys.requestLists()});
    }
    return ()=>{exportAbortController.current?.abort();};
  },[active,queryClient]);

  // Permission changes can disable observers without unmounting this retained tab.
  // Explicitly cancel reads whose access has just been withdrawn so a late response
  // cannot repopulate data that the current permission set no longer allows us to show.
  useEffect(()=>{
    if(!active)return;
    if(!canRead){
      void queryClient.cancelQueries({queryKey:staffSubstitutionQueryKeys.history()});
      void queryClient.cancelQueries({queryKey:[...staffSubstitutionQueryKeys.all,"uncovered"]});
    }
    if(!canManage){
      void queryClient.cancelQueries({queryKey:staffSubstitutionQueryKeys.timetableYear()});
      void queryClient.cancelQueries({queryKey:["school-admin","staff","substitutions","lesson-options"]});
      void queryClient.cancelQueries({queryKey:staffSubstitutionQueryKeys.candidateLists()});
      void queryClient.cancelQueries({queryKey:staffLeaveQueryKeys.requestLists()});
    }
    if(!canReadTimetable){
      void queryClient.cancelQueries({queryKey:staffSubstitutionQueryKeys.timetableYear()});
      void queryClient.cancelQueries({queryKey:["school-admin","staff","substitutions","lesson-options"]});
      void queryClient.cancelQueries({queryKey:staffSubstitutionQueryKeys.candidateLists()});
    }
    if(!canReadLeave){
      void queryClient.cancelQueries({queryKey:staffLeaveQueryKeys.requestLists()});
    }
  },[active,canRead,canManage,canReadTimetable,canReadLeave,queryClient]);

  const create=useCreateStaffSubstitutionMutation();
  const cancel=useCancelStaffSubstitutionMutation();
  const replace=useReplaceStaffSubstitutionMutation();
  const markUncovered=useMarkStaffSubstitutionUncoveredMutation();

  useEffect(()=>{
    const total=substitutionsQuery.data?.pagination?.total;
    if(total===undefined)return;
    const lastPage=Math.max(1,Math.ceil(total/substitutionPageSize));
    if(substitutionPage>lastPage){
      void queryClient.invalidateQueries({queryKey:staffSubstitutionQueryKeys.list({fromDate,toDate,staffPrincipalID:Number(filterStaffID)||undefined,page:lastPage,pageSize:substitutionPageSize}),exact:true,refetchType:"none"});
      setSubstitutionPage(lastPage);
    }
  },[substitutionsQuery.data?.pagination?.total,substitutionPage,substitutionPageSize,fromDate,toDate,filterStaffID,queryClient]);

  useEffect(()=>{
    const total=uncoveredQuery.data?.pagination?.total;
    if(total===undefined)return;
    const lastPage=Math.max(1,Math.ceil(total/substitutionPageSize));
    if(uncoveredPage>lastPage){
      void queryClient.invalidateQueries({queryKey:staffSubstitutionQueryKeys.uncovered({fromDate,toDate,page:lastPage,pageSize:substitutionPageSize}),exact:true,refetchType:"none"});
      setUncoveredPage(lastPage);
    }
  },[uncoveredQuery.data?.pagination?.total,uncoveredPage,substitutionPageSize,fromDate,toDate,queryClient]);


  const staffSuggestions=staff.filter(item=>{
    const query=staffSearch.trim().toLocaleLowerCase();
    return query.length>0&&[item.full_name,item.username,item.employee_code].some(value=>value?.toLocaleLowerCase().includes(query));
  }).slice(0,8);
  const selectStaffSuggestion=(item:StaffRecord)=>{
    const value=item.full_name||item.username||item.employee_code||"";
    setFilterStaffID(String(item.principal_id));
    onStaffSearchChange(value);
    setStaffSuggestionsOpen(false);
    setActiveStaffSuggestion(0);
    setSubstitutionPage(1);
  };
  const entryOptions=useMemo(()=>entries.map(item=>({
    value:String(item.id),label:weekdays[item.day_of_week-1]+" · "+item.class_name+" "+item.section_name+" · "+item.subject_name+" · P"+item.period_number+" ("+item.starts_at+"–"+item.ends_at+")"
  })),[entries]);
  const substituteOptions=(candidateQuery.data?.candidates??[]).map(item=>({value:String(item.principal_id),label:item.full_name+" · "+(item.designation||"Teacher")+" · Today "+item.daily_cover_count+" · Week "+item.weekly_cover_count}));
  const leaveOptions=[{value:"",label:"No linked leave request"},...eligibleLeaveRequests.map(item=>({value:String(item.id),label:"#"+item.id+" · "+(item.leave_type_name||"Leave")+" · "+formatDate(item.start_date)+" to "+formatDate(item.effective_end_date||item.end_date)}))];

  const submit=async(event:FormEvent<HTMLFormElement>)=>{
    event.preventDefault();
    if(!canManage||!canReadTimetable)return;
    const next:Record<string,string>={};
    if(!selectedEntry)next.entry="Select a recurring timetable entry.";
    if(!coverDate)next.date="Select the date for this cover.";
    else if(selectedEntry&&weekdayOf(coverDate)!==selectedEntry.day_of_week)next.date="This date is not a "+weekdays[selectedEntry.day_of_week-1]+"; choose a matching date.";
    if(!substituteID)next.substitute="Select an active substitute staff member.";
    if(substituteID&&Number(substituteID)===originalTeacherID)next.substitute="The substitute must be different from the original teacher.";
    if(!reason.trim())next.reason="Enter a reason for this cover.";
    else if(reason.trim().length>1000)next.reason="Reason must be 1,000 characters or fewer.";
    if(leaveRequestID&&!eligibleLeaveRequests.some(item=>item.id===Number(leaveRequestID)))next.leave="Choose an approved full-day leave request covering this date, or leave it unlinked.";
    setFieldErrors(next);
    setFormError("");
    if(Object.keys(next).length)return;
    if(replaceTarget){
      setReplaceConfirmOpen(true);
      return;
    }
    if(writeLocks.current.create)return;
    writeLocks.current.create=true;
    try{
      await create.mutateAsync({
        timetable_entry_id:selectedEntry!.id,
        original_teacher_principal_id:selectedEntry!.teacher_principal_id,
        substitute_teacher_principal_id:Number(substituteID),
        cover_date:coverDate,
        approved_leave_request_id:leaveRequestID?Number(leaveRequestID):null,
        reason:reason.trim(),
      });
      notifyToast("success","Substitute teacher assigned. The recurring timetable remains unchanged.");
      setEntryID("");setCoverDate("");setSubstituteID("");setLeaveRequestID("");setReason("");setFieldErrors({});setAssignModalOpen(false);
    }catch(error){
      const message=errorText(error,"Unable to assign substitute. Check staff eligibility and timetable conflicts.");
      let candidateStillEligible=true;
      try{
        const refreshed=await candidateQuery.refetch();
        candidateStillEligible=(refreshed.data?.candidates??[]).some(item=>item.principal_id===Number(substituteID));
      }catch{
        // Keep the server mutation error visible if the availability refresh also fails.
      }
      if(!candidateStillEligible){
        setSubstituteID("");
        setFieldErrors(current=>({...current,substitute:"Availability changed. Select an updated eligible substitute."}));
        setFormError(message+" The selected teacher is no longer available; choose from the refreshed list.");
      }else{
        setFormError(message);
      }
    }
    finally{writeLocks.current.create=false;}
  };

  const confirmReplace=async()=>{
    if(!replaceTarget||!canManage||!selectedEntry||!substituteID)return;
    if(writeLocks.current.create)return;
    writeLocks.current.create=true;
    try{
      await replace.mutateAsync({substitutionID:replaceTarget.id,substituteTeacherPrincipalID:Number(substituteID),reason:reason.trim()});
      notifyToast("success","Substitute replaced. Cancellation and new assignment were saved together.");
      setReplaceConfirmOpen(false);setReplaceTarget(null);setEntryID("");setCoverDate("");setSubstituteID("");setLeaveRequestID("");setReason("");setFieldErrors({});setFormError("");
    }catch(error){
      const message=errorText(error,"Unable to replace substitute. Check staff eligibility and timetable conflicts.");
      let candidateStillEligible=true;
      try{
        const refreshed=await candidateQuery.refetch();
        candidateStillEligible=(refreshed.data?.candidates??[]).some(item=>item.principal_id===Number(substituteID));
      }catch{
        // Preserve the replacement error if availability refresh also fails.
      }
      setReplaceConfirmOpen(false);
      if(!candidateStillEligible){
        setSubstituteID("");
        setFieldErrors(current=>({...current,substitute:"Availability changed. Select an updated eligible substitute."}));
        setFormError(message+" The selected teacher is no longer available; choose from the refreshed list.");
      }else{
        setFormError(message);
      }
    }finally{writeLocks.current.create=false;}
  };

  const exportAllSubstitutions=async()=>{
    if(!active||!canRead||!todayDate||!validRange||isExporting||substitutionsQuery.isFetching)return;
    const controller=new AbortController();
    exportAbortController.current=controller;
    setIsExporting(true);
    try{
      const collected:StaffSubstitution[]=[];
      const ids=new Set<number>();
      let expectedTotal:number|undefined;
      let page=1;
      while(expectedTotal===undefined||collected.length<expectedTotal){
        const response=await getStaffSubstitutions({
          fromDate,toDate,staffPrincipalID:Number(filterStaffID)||undefined,
          page,pageSize:substitutionPageSize,
        },controller.signal);
        const pagination=response.pagination;
        if(!pagination||pagination.page!==page||pagination.page_size!==substitutionPageSize||
          !Number.isInteger(pagination.total)||pagination.total<0||
          (expectedTotal!==undefined&&pagination.total!==expectedTotal)){
          throw new StaffSubstitutionExportError("Substitution history changed while exporting. No partial CSV was created.");
        }
        expectedTotal=pagination.total;
        if(response.substitutions.length>substitutionPageSize||
          response.substitutions.length!==Math.min(substitutionPageSize,Math.max(0,expectedTotal-collected.length))){
          throw new StaffSubstitutionExportError("Substitution history returned an incomplete page. No partial CSV was created.");
        }
        for(const item of response.substitutions){
          if(!Number.isSafeInteger(item.id)||item.id<=0||ids.has(item.id)){
            throw new StaffSubstitutionExportError("Substitution history contained a duplicate or invalid record. No partial CSV was created.");
          }
          ids.add(item.id);collected.push(item);
        }
        page+=1;
        if(expectedTotal===0)break;
      }
      if(collected.length!==expectedTotal)throw new StaffSubstitutionExportError("Substitution history was incomplete. No partial CSV was created.");
      downloadSubstitutionCsv(collected,todayDate);
      notifyToast("success",collected.length+" substitution records exported.");
    }catch(error){
      if(!controller.signal.aborted)notifyToast("error","Unable to export substitution history. "+errorText(error,"The report could not be loaded.")+" No partial CSV was created.");
    }finally{
      if(exportAbortController.current===controller)exportAbortController.current=null;
      setIsExporting(false);
    }
  };

  const confirmMarkUncovered=async()=>{
    if(!canManage||!selectedEntry||!coverDate||!reason.trim()||replaceTarget)return;
    if(writeLocks.current.uncovered)return;
    writeLocks.current.uncovered=true;
    try{
      await markUncovered.mutateAsync({timetable_entry_id:selectedEntry.id,cover_date:coverDate,reason:reason.trim()});
      notifyToast("success","Lesson marked uncovered. The decision and reason were saved to history.");
      setUncoveredConfirmOpen(false);setReason("");setSubstituteID("");setFormError("");setFieldErrors({});
    }catch(error){
      notifyToast("error",errorText(error,"Unable to mark this lesson uncovered. Refresh and check whether cover was assigned."));
    }finally{writeLocks.current.uncovered=false;}
  };

  const confirmCancel=async()=>{
    if(!cancelTarget)return;
    if(!canManage){setCancelTarget(null);return;}
    if(writeLocks.current.cancel)return;
    writeLocks.current.cancel=true;
    try{
      await cancel.mutateAsync(cancelTarget.id);
      notifyToast("success","Substitution cancelled. Its history has been retained.");
      setCancelTarget(null);
    }catch(error){notifyToast("error",errorText(error,"Unable to cancel this substitution."));}
    finally{writeLocks.current.cancel=false;}
  };

  return <section className="staff-substitution-workspace">
    <header className="staff-substitution-heading">
      <div><h2>Substitute Teacher Coverage</h2><p>Assign a substitute for one dated lesson without changing the recurring weekly timetable.</p></div>
      {canManage&&!replaceTarget&&<button type="button" className="primary staff-substitution-open-form" onClick={()=>{setFormError("");setFieldErrors({});setAssignModalOpen(true);}}><Plus size={15}/> Add substitution</button>}
    </header>
    <Modal open={canManage&&(assignModalOpen||Boolean(replaceTarget))} title={replaceTarget?"Replace substitute":"Assign substitute"} description="Choose one dated lesson and an eligible teacher. The recurring timetable will not be changed." onClose={()=>{if(create.isPending||replace.isPending)return;setAssignModalOpen(false);setReplaceTarget(null);setEntryID("");setCoverDate("");setSubstituteID("");setLeaveRequestID("");setReason("");setFieldErrors({});setFormError("");}} closeDisabled={create.isPending||replace.isPending}>
      <form className="staff-substitution-form" onSubmit={submit} noValidate>
        {replaceTarget&&<p className="staff-substitution-note" role="status">Replacing cover #{replaceTarget.id} on {formatDate(replaceTarget.cover_date)}. The existing cover stays active unless the replacement commits successfully. Its original date, lesson and linked leave reference are retained.</p>}
        {!configured&&<p className="staff-substitution-error" role="alert">This school's timezone is not configured. A Platform Admin must configure it before assigning or cancelling coverage. No IST or browser-time fallback is used.</p>}
        {!canReadTimetable&&<p className="staff-substitution-error" role="alert">Timetable read permission is required to select the lesson to cover.</p>}
        {canReadTimetable&&yearQuery.isLoading&&<p className="staff-substitution-muted">Loading the current academic timetable…</p>}
        {canReadTimetable&&yearQuery.isError&&<p className="staff-substitution-error" role="alert">Unable to load the current academic year. <button type="button" onClick={()=>void yearQuery.refetch()}>Retry</button></p>}
        <label><FieldLabel label="Find recurring timetable lesson" required/>
          <input type="search" value={lessonSearch} maxLength={100} placeholder="Search class, section, subject or teacher" aria-label="Search recurring timetable lessons" onChange={event=>{setLessonSearch(event.target.value);setLessonPage(1);setEntryID("");setSubstituteID("");setLeaveRequestID("");}} disabled={Boolean(replaceTarget)}/>
          <span className="staff-substitution-lesson-help">{lessonSearchPending||timetableQuery.isFetching?"Searching lessons…":(timetableQuery.data?.pagination?.total??0)+" matching lessons · showing up to 50 per page"}</span>
          {timetableQuery.isError&&<div className="staff-substitution-inline-error" role="alert">Unable to load timetable lessons. <button type="button" onClick={()=>void timetableQuery.refetch()}>Retry</button></div>}
          {!timetableQuery.isError&&<Select value={entryID} onChange={value=>{setEntryID(value);setSubstituteID("");setFieldErrors(current=>({...current,entry:"",substitute:"",date:"",leave:""}));setLeaveRequestID("");setFormError("");}} ariaLabel="Recurring timetable lesson" placeholder={timetableQuery.isLoading?"Loading lessons…":lessonSearchPending||timetableQuery.isFetching?"Searching lessons…":"Select class, subject and period"} options={entryOptions} disabled={Boolean(replaceTarget)||timetableQuery.isLoading||lessonSearchPending||timetableQuery.isFetching||entryOptions.length===0} invalid={Boolean(fieldErrors.entry)} describedBy={fieldErrors.entry?"substitution-entry-error":undefined}/>}
          {fieldErrors.entry&&<small id="substitution-entry-error" className="app-field-error" role="alert">{fieldErrors.entry}</small>}
          {(timetableQuery.data?.pagination?.total??0)>50&&<div className="staff-substitution-lesson-pagination"><span>Page {lessonPage} of {Math.ceil((timetableQuery.data?.pagination?.total??0)/50)}</span><button type="button" onClick={()=>{setLessonPage(value=>Math.max(1,value-1));setEntryID("");setSubstituteID("");}} disabled={lessonPage===1||lessonSearchPending||timetableQuery.isFetching}>Previous</button><button type="button" onClick={()=>{setLessonPage(value=>value+1);setEntryID("");setSubstituteID("");}} disabled={lessonPage*50>=(timetableQuery.data?.pagination?.total??0)||lessonSearchPending||timetableQuery.isFetching}>Next</button></div>}
          {!timetableQuery.isLoading&&!lessonSearchPending&&!timetableQuery.isFetching&&!timetableQuery.isError&&entryOptions.length===0&&<small>No timetable lessons match this search.</small>}
        </label>
        {selectedEntry&&<div className="staff-substitution-lesson-preview">
          <strong>{selectedEntry.class_name} · {selectedEntry.section_name} · {selectedEntry.subject_name}</strong>
          <span>{weekdays[selectedEntry.day_of_week-1]} · Period {selectedEntry.period_number} · {selectedEntry.starts_at}–{selectedEntry.ends_at}</span>
          <span>Original teacher: {staff.find(item=>item.principal_id===originalTeacherID)?.full_name||selectedEntry.teacher_username}</span>
        </div>}
        <label><FieldLabel label="Cover date" required/>
          <DatePicker value={coverDate} min={yearQuery.data?.academic_year?.starts_on} max={yearQuery.data?.academic_year?.ends_on} disabled={Boolean(replaceTarget)} onChange={value=>{setCoverDate(value);setSubstituteID("");setFieldErrors(current=>({...current,date:"",leave:""}));setLeaveRequestID("");setFormError("");}} ariaLabel="Substitution cover date" placeholder="Select cover date" invalid={Boolean(fieldErrors.date)} describedBy={fieldErrors.date?"substitution-date-error":undefined}/>
          {fieldErrors.date&&<small id="substitution-date-error" className="app-field-error" role="alert">{fieldErrors.date}</small>}
          {selectedEntry&&<small>Choose a {weekdays[selectedEntry.day_of_week-1]} within the timetable academic year.</small>}
        </label>
        <label><FieldLabel label="Substitute staff member" required/>
          <Select value={substituteID} onChange={value=>{setSubstituteID(value);setFieldErrors(current=>({...current,substitute:""}));setFormError("");}} ariaLabel="Substitute staff member" placeholder={candidateQuery.isLoading?"Checking eligible teachers…":"Select eligible substitute"} options={substituteOptions} disabled={!selectedEntry||!coverDate||weekdayOf(coverDate)!==selectedEntry?.day_of_week||candidateQuery.isLoading||candidateQuery.isError||substituteOptions.length===0} invalid={Boolean(fieldErrors.substitute)} describedBy={fieldErrors.substitute?"substitution-substitute-error":undefined}/>
          {fieldErrors.substitute&&<small id="substitution-substitute-error" className="app-field-error" role="alert">{fieldErrors.substitute}</small>}
          <small>Only teachers with a matching active subject assignment, free recurring period, no approved leave and no conflicting cover are listed. Workload counts help compare eligible teachers; availability is rechecked when you assign.</small>
          {selectedEntry&&coverDate&&weekdayOf(coverDate)===selectedEntry.day_of_week&&candidateQuery.isLoading&&<small>Checking availability for this lesson and date…</small>}
          {candidateQuery.isError&&<small className="app-field-error" role="alert">Unable to check eligible teachers. <button type="button" onClick={()=>void candidateQuery.refetch()}>Retry</button></small>}
          {candidateQuery.isSuccess&&substituteOptions.length===0&&<small role="status">No eligible substitute is available for this lesson on the selected date.</small>}
          {!replaceTarget&&candidateQuery.isSuccess&&substituteOptions.length===0&&<button type="button" className="staff-substitution-refresh" onClick={()=>setUncoveredConfirmOpen(true)} disabled={!reason.trim()||markUncovered.isPending}>Mark lesson uncovered</button>}
        </label>
        {canReadLeave&&selectedEntry&&!replaceTarget&&<label><FieldLabel label="Approved full-day leave reference"/>
          <Select value={leaveRequestID} onChange={value=>{setLeaveRequestID(value);setFieldErrors(current=>({...current,leave:""}));setFormError("");}} ariaLabel="Approved full-day leave reference" options={leaveOptions} invalid={Boolean(fieldErrors.leave)} describedBy={fieldErrors.leave?"substitution-leave-error":undefined}/>
          {fieldErrors.leave&&<small id="substitution-leave-error" className="app-field-error" role="alert">{fieldErrors.leave}</small>}
          {leaveQuery.isLoading&&<small>Checking approved full-day leave requests…</small>}
          {coverDate&&eligibleLeaveRequests.length===0&&!leaveQuery.isLoading&&<small>No matching approved full-day leave request; you can continue without linking one.</small>}
        </label>}
        <label><FieldLabel label="Reason" required/>
          <textarea rows={3} maxLength={1000} value={reason} onChange={event=>{setReason(event.target.value);setFieldErrors(current=>({...current,reason:""}));setFormError("");}} placeholder="e.g. Original teacher on approved leave" aria-invalid={Boolean(fieldErrors.reason)} aria-describedby={fieldErrors.reason?"substitution-reason-error":undefined}/>
          {fieldErrors.reason&&<small id="substitution-reason-error" className="app-field-error" role="alert">{fieldErrors.reason}</small>}
        </label>
        <p className="staff-substitution-note">The substitute must not have another class or cover in the same period. Approved leave is not created or approved by this action. Unscheduled timetable slots are not treated as availability.</p>
        {formError&&<p className="staff-substitution-error" role="alert">{formError}</p>}
        <div className="app-modal-actions">
          <button type="button" className="app-modal-cancel" onClick={()=>{if(!create.isPending&&!replace.isPending){setAssignModalOpen(false);setReplaceTarget(null);setEntryID("");setCoverDate("");setSubstituteID("");setLeaveRequestID("");setReason("");setFieldErrors({});setFormError("");}}} disabled={create.isPending||replace.isPending}>Cancel</button>
          <button className="primary" type="submit" disabled={(create.isPending||replace.isPending)||isExporting||!configured||!canReadTimetable||entries.length===0}>{replaceTarget?(replace.isPending?"Replacing…":"Replace substitute"):(create.isPending?"Assigning…":"Assign substitute")}</button>
        </div>
      </form>
    </Modal>

    {canRead&&<section className="staff-substitution-panel">
      <div className="staff-substitution-list-heading"><h3><CalendarDays size={16}/> Dated coverage records</h3><div className="staff-substitution-filter-actions"><button type="button" className="staff-substitution-refresh" onClick={()=>void exportAllSubstitutions()} disabled={!todayDate||!validRange||substitutionsQuery.isLoading||substitutionsQuery.isFetching||isExporting||!substitutionsQuery.data?.pagination?.total}><Download size={14}/>{isExporting?"Exporting…":"Export all CSV"}</button><StaffRefreshButton className="staff-substitution-refresh" onClick={()=>void substitutionsQuery.refetch()} disabled={isExporting} loading={substitutionsQuery.isFetching}/></div></div>
      <div className="staff-substitution-filters">
        <label className="staff-substitution-staff-filter"><FieldLabel label="Search staff" status="none"/>
          {canSearchStaff&&<div className="staff-substitution-autocomplete">
            <span className="staff-substitution-search"><Search size={16} aria-hidden="true"/><input className="staff-substitution-search-input" type="search" maxLength={100} value={staffSearch} onFocus={()=>setStaffSuggestionsOpen(true)} onBlur={()=>window.setTimeout(()=>setStaffSuggestionsOpen(false),120)} onChange={event=>{const value=event.target.value;const selected=staff.find(item=>[item.full_name,item.username,item.employee_code].some(candidate=>candidate?.toLocaleLowerCase()===value.trim().toLocaleLowerCase()));setFilterStaffID(selected?String(selected.principal_id):"0");onStaffSearchChange(value);setSubstitutionPage(1);setActiveStaffSuggestion(0);setStaffSuggestionsOpen(true);}} onKeyDown={event=>{if(event.key==="ArrowDown"&&staffSuggestions.length){event.preventDefault();setStaffSuggestionsOpen(true);setActiveStaffSuggestion(index=>Math.min(index+1,staffSuggestions.length-1));}else if(event.key==="ArrowUp"&&staffSuggestions.length){event.preventDefault();setActiveStaffSuggestion(index=>Math.max(index-1,0));}else if(event.key==="Enter"&&staffSuggestionsOpen&&staffSuggestions[activeStaffSuggestion]){event.preventDefault();selectStaffSuggestion(staffSuggestions[activeStaffSuggestion]);}else if(event.key==="Escape")setStaffSuggestionsOpen(false);}} placeholder="Search by staff name or employee code" aria-label="Search staff for substitution filter" role="combobox" aria-autocomplete="list" aria-expanded={staffSuggestionsOpen&&Boolean(staffSearch.trim())} aria-controls="staff-substitution-filter-options" aria-activedescendant={staffSuggestionsOpen&&staffSuggestions[activeStaffSuggestion]?"staff-substitution-option-"+staffSuggestions[activeStaffSuggestion].principal_id:undefined} disabled={isExporting}/></span>
            {staffSuggestionsOpen&&staffSearch.trim()&&!staffSearchPending&&!staffSearchError&&<div className="staff-substitution-autocomplete-options" id="staff-substitution-filter-options" role="listbox" aria-label="Matching staff">
              {staffSuggestions.length?staffSuggestions.map((item,index)=><button type="button" role="option" aria-selected={index===activeStaffSuggestion} id={"staff-substitution-option-"+item.principal_id} key={item.principal_id} className={index===activeStaffSuggestion?"is-active":""} onMouseDown={event=>event.preventDefault()} onClick={()=>selectStaffSuggestion(item)}><span>{item.full_name||item.username}</span><small>{item.employee_code||item.username}</small></button>):<p role="status">No matching staff found.</p>}
            </div>}
          </div>}
          {staffSearchPending&&<small>Searching staff…</small>}
          {staffSearchError&&<small className="app-field-error" role="alert">Unable to load staff suggestions. <button type="button" className="staff-substitution-refresh" onClick={onRetryStaffSearch}>Retry</button></small>}
          {canSearchStaff&&!staffSearch.trim()&&<small>Start typing to select a staff member; leave blank to show everyone.</small>}
          {canSearchStaff&&staffSearch.trim()&&filterStaffID==="0"&&!staffSearchPending&&!staffSearchError&&<small>Choose a staff suggestion to apply the staff filter.</small>}
          {!canSearchStaff&&<small>Staff read permission is required to filter by staff member.</small>}
        </label>
        <label><FieldLabel label="Start date" status="none"/><DatePicker value={fromDate} max={toDate||undefined} onChange={value=>{setFromDate(value);setSubstitutionPage(1);setUncoveredPage(1);}} disabled={isExporting} ariaLabel="Substitution history start date" placeholder="Select start date"/></label>
        <label><FieldLabel label="End date" status="none"/><DatePicker value={toDate} min={fromDate||undefined} onChange={value=>{setToDate(value);setSubstitutionPage(1);setUncoveredPage(1);}} disabled={isExporting} ariaLabel="Substitution history end date" placeholder="Select end date" invalid={Boolean(toDate&&fromDate&&toDate<fromDate)} /></label>
      </div>
      {!configured&&<p className="staff-substitution-error" role="status">Timezone is unresolved. Select a manual date range to view history; active/completed status and cancellation actions remain unavailable until the school timezone is configured.</p>}
      {!fromDate||!toDate?<p className="staff-substitution-error" role="alert">Select both a From date and a To date.</p>:!validRange&&<p className="staff-substitution-error" role="alert">To date must be on or after from date.</p>}
      {filtersChanged&&<div className="staff-substitution-filter-actions"><button type="button" className="staff-substitution-refresh" onClick={()=>{setFromDate(range.from);setToDate(range.to);setFilterStaffID("0");onStaffSearchChange("");setSubstitutionPage(1);setUncoveredPage(1);}} disabled={isExporting}>Clear filters</button></div>}
      {validRange&&substitutionsQuery.isLoading&&<p className="staff-substitution-muted">Loading substitution records…</p>}
      {validRange&&substitutionsQuery.isError&&<p className="staff-substitution-error" role="alert">Unable to load substitution records. <button type="button" onClick={()=>void substitutionsQuery.refetch()}>Retry</button></p>}
      {validRange&&substitutionPageOutOfRange&&<p className="staff-substitution-muted" role="status">Updating history page…</p>}
      {validRange&&substitutionsQuery.isSuccess&&!substitutionPageOutOfRange&&substitutionsQuery.data.substitutions.length===0&&<p className="staff-substitution-empty">No substitute coverage records in this date range.</p>}
      {validRange&&!substitutionPageOutOfRange&&substitutionsQuery.data?.substitutions.map(item=>{
        const status=substitutionStatus(item,todayDate);
        const canCancel=Boolean(todayDate)&&canManage&&item.status==="active"&&item.cover_date>=todayDate;
        return <article className="staff-substitution-record" key={item.id}>
          <div className="staff-substitution-record-main">
            <div className="staff-substitution-record-title"><strong>{item.class_name} · {item.section_name} · {item.subject_name}</strong><span className={"staff-substitution-status "+status.toLowerCase()}>{status}</span></div>
            <p><CalendarDays size={13}/> {formatDate(item.cover_date)} · Period {item.period_number} ({item.starts_at}–{item.ends_at}){item.room?" · Room "+item.room:""}</p>
            <p><UserRound size={13}/> {item.original_teacher_name} <span aria-hidden="true">→</span> <strong>{item.substitute_teacher_name}</strong></p>
            <small>{item.reason}{item.approved_leave_request_id?" · Leave request #"+item.approved_leave_request_id:""}</small>
          </div>
          {canCancel&&<div className="staff-substitution-record-actions"><button type="button" className="staff-substitution-refresh" onClick={()=>{setReplaceTarget(item);setLessonSearch("");setLessonPage(1);setEntryID(String(item.timetable_entry_id));setCoverDate(item.cover_date);setSubstituteID("");setLeaveRequestID("");setReason("Replacement for existing cover");setFieldErrors({});setFormError("");}} disabled={isExporting||replace.isPending}>Replace cover</button><button type="button" className="staff-substitution-cancel" onClick={()=>setCancelTarget(item)} disabled={isExporting||cancel.isPending}><XCircle size={14}/> Cancel cover</button></div>}
        </article>;
      })}
      {validRange&&!substitutionPageOutOfRange&&substitutionsQuery.data?.pagination&&substitutionsQuery.data.pagination.total>0&&<div className="staff-substitution-filter-actions" aria-label="Substitution history pagination"><span>Showing {(substitutionPage-1)*substitutionPageSize+1}–{Math.min(substitutionPage*substitutionPageSize,substitutionsQuery.data.pagination.total)} of {substitutionsQuery.data.pagination.total}</span><button type="button" className="staff-substitution-refresh" onClick={()=>setSubstitutionPage(page=>Math.max(1,page-1))} disabled={substitutionPage===1||substitutionsQuery.isFetching||isExporting}>Previous</button><button type="button" className="staff-substitution-refresh" onClick={()=>setSubstitutionPage(page=>page+1)} disabled={substitutionPage*substitutionPageSize>=substitutionsQuery.data.pagination.total||substitutionsQuery.isFetching||isExporting}>Next</button></div>}
      <p className="staff-substitution-footnote"><Clock3 size={13}/> Completed is derived from the cover date. Cancelled records remain in history. Timetable entries with substitution history cannot be hard-deleted.</p>
    </section>}
    {canRead&&<section className="staff-substitution-panel staff-substitution-uncovered-history">
      <div className="staff-substitution-list-heading"><h3><XCircle size={16}/> Uncovered lesson decisions</h3></div>
      {validRange&&uncoveredQuery.isLoading&&<p className="staff-substitution-muted">Loading uncovered-period history…</p>}
      {validRange&&uncoveredQuery.isError&&<p className="staff-substitution-error" role="alert">Unable to load uncovered-period history. <button type="button" onClick={()=>void uncoveredQuery.refetch()}>Retry</button></p>}
      {validRange&&uncoveredPageOutOfRange&&<p className="staff-substitution-muted" role="status">Updating uncovered-history page…</p>}
      {validRange&&uncoveredQuery.isSuccess&&!uncoveredPageOutOfRange&&uncoveredQuery.data.uncovered_periods.length===0&&<p className="staff-substitution-empty">No uncovered-period decisions in this date range.</p>}
      {validRange&&!uncoveredPageOutOfRange&&uncoveredQuery.data?.uncovered_periods.map((item:StaffSubstitutionUncoveredPeriod)=>( 
        <article className="staff-substitution-record" key={item.id}>
          <div className="staff-substitution-record-main">
            <div className="staff-substitution-record-title"><strong>{item.class_name} · {item.section_name} · {item.subject_name}</strong><span className={"staff-substitution-status "+item.status}>{item.status==="open"?"Uncovered":"Resolved"}</span></div>
            <p><CalendarDays size={13}/> {formatDate(item.cover_date)} · Period {item.period_number} ({item.starts_at}–{item.ends_at}){item.room?" · Room "+item.room:""}</p>
            <p><UserRound size={13}/> Original teacher: <strong>{item.original_teacher_name}</strong></p>
            <small>{item.reason}</small>
            <small>Recorded by principal #{item.recorded_by_principal_id} · {item.recorded_at}</small>
            {item.status==="resolved"&&<small>Resolved by principal #{item.resolved_by_principal_id} · Substitution #{item.resolved_substitution_id} · {item.resolved_at}</small>}
          </div>
        </article>
      ))}
      {validRange&&!uncoveredPageOutOfRange&&uncoveredQuery.data?.pagination&&uncoveredQuery.data.pagination.total>0&&<div className="staff-substitution-filter-actions" aria-label="Uncovered-period history pagination"><span>Showing {(uncoveredPage-1)*substitutionPageSize+1}–{Math.min(uncoveredPage*substitutionPageSize,uncoveredQuery.data.pagination.total)} of {uncoveredQuery.data.pagination.total}</span><button type="button" className="staff-substitution-refresh" onClick={()=>setUncoveredPage(page=>Math.max(1,page-1))} disabled={uncoveredPage===1||uncoveredQuery.isFetching}>Previous</button><button type="button" className="staff-substitution-refresh" onClick={()=>setUncoveredPage(page=>page+1)} disabled={uncoveredPage*substitutionPageSize>=uncoveredQuery.data.pagination.total||uncoveredQuery.isFetching}>Next</button></div>}
      <p className="staff-substitution-footnote">A resolved decision remains in history. Cancelling a later cover does not silently reopen it; record a new uncovered decision when appropriate.</p>
    </section>}
    {!canRead&&!canManage&&<p className="staff-substitution-error" role="alert">You do not have permission to view or manage substitute coverage.</p>}
    <ConfirmDialog open={replaceConfirmOpen&&replaceTarget!==null} title="Confirm substitute replacement?" description={replaceTarget&&selectedEntry?<>Replace cover #{replaceTarget.id} for {replaceTarget.class_name} {replaceTarget.section_name} · {replaceTarget.subject_name} on {formatDate(replaceTarget.cover_date)} (Period {replaceTarget.period_number})? <strong>{replaceTarget.substitute_teacher_name}</strong> will be replaced by <strong>{candidateQuery.data?.candidates.find(item=>item.principal_id===Number(substituteID))?.full_name||"the selected teacher"}</strong>. Original teacher: {replaceTarget.original_teacher_name}. The recurring timetable stays unchanged. Reason: {reason.trim()}</>:"Review the replacement details before confirming."} confirmLabel="Replace substitute" pending={replace.isPending} onCancel={()=>{if(!replace.isPending)setReplaceConfirmOpen(false);}} onConfirm={()=>void confirmReplace()}/>
    <ConfirmDialog open={uncoveredConfirmOpen} title="Mark lesson as uncovered?" description={selectedEntry?<>Record that {selectedEntry.class_name} {selectedEntry.section_name} · {selectedEntry.subject_name} on {formatDate(coverDate)} (Period {selectedEntry.period_number}) will remain without a substitute. Reason: {reason.trim()}. This creates a separate audited decision; it does not mark attendance or payroll.</>:"Review the uncovered-period decision."} confirmLabel="Mark uncovered" pending={markUncovered.isPending} onCancel={()=>{if(!markUncovered.isPending)setUncoveredConfirmOpen(false);}} onConfirm={()=>void confirmMarkUncovered()}/>
    <ConfirmDialog open={cancelTarget!==null} title="Cancel substitute coverage?" description={cancelTarget?"Cancel the cover for "+cancelTarget.class_name+" "+cancelTarget.section_name+" on "+formatDate(cancelTarget.cover_date)+"? The original recurring timetable will remain unchanged and the cancellation will be audited.":""} confirmLabel="Cancel cover" pending={cancel.isPending} onCancel={()=>{if(!cancel.isPending){setCancelTarget(null);}}} onConfirm={()=>void confirmCancel()}/>
  </section>;
}
