import { useEffect, useRef, useState, type FormEvent } from "react";
import { notifyToast } from "../../../shared/notifications";
import { CalendarDays, BookOpen, Layers3, FlaskConical, Pencil, Plus, RefreshCw, UsersRound } from "lucide-react";
import { TeacherAssignmentsPage } from "./TeacherAssignmentsPage";
import { ClassCurriculumSetupPanel } from "./ClassCurriculumSetupPanel";
import { api, ApiError } from "../../../lib/api";
import { Select } from "../../../shared/components/Select";
import { DatePicker } from "../../../shared/components/DatePicker";
import { FieldLabel } from "../../../shared/components/FieldLabel";
import { Modal } from "../../../shared/components/Modal";
import "./AcademicStructurePage.css";

type Year = { id:number; name:string; starts_on:string; ends_on:string; status:"planned"|"active"|"closed"; is_current:boolean };
type SchoolClass = { id:number; name:string; display_order:number; is_active:boolean };
type Section = { id:number; academic_year_id:number; class_id:number; name:string; medium?:"hindi"|"english"|null; display_order:number; is_active:boolean };
type Subject = { id:number; name:string; subject_code?:string; is_active:boolean };
type ClassDeactivationImpact = {
  class_id:number; class_name:string; active_section_count:number; inactive_section_count:number;
  active_enrollment_count:number; historical_enrollment_count:number; active_curriculum_count:number;
  active_teacher_assignment_count:number; active_class_incharge_count:number;
  affected_students:Array<{student_id:number;full_name:string;admission_number:string;section_name:string;academic_year_name:string}>;
  impact_fingerprint:string;
};
type SectionDeactivationImpact = {
  section_id:number; section_name:string; class_name:string; academic_year_name:string;
  active_enrollment_count:number; historical_enrollment_count:number; active_curriculum_count:number;
  active_teacher_assignment_count:number; active_class_incharge_count:number;
  affected_students:Array<{student_id:number;full_name:string;admission_number:string;enrollment_status:string}>;
  impact_fingerprint:string;
};
type SubjectDeactivationImpact = {
  subject_id:number; subject_name:string; curriculum_subject_count:number; active_teacher_assignment_count:number;
  active_student_selection_count:number; historical_student_selection_count:number;
  affected_students:Array<{student_id:number;full_name:string;admission_number:string;class_name:string;section_name:string;academic_year_name:string}>;
  impact_fingerprint:string;
};
type Kind = "year"|"class"|"section"|"subject"|"curriculum"|"assignments";
type EditableKind = Exclude<Kind, "assignments"|"curriculum">;
type Action = { kind:EditableKind; record?: Year|SchoolClass|Section|Subject } | null;
type Props = { permissions:string[] };

export function AcademicStructurePage({permissions}:Props) {
  const canReadYears=permissions.includes("academic_years.read");
  const canManageYears=permissions.includes("academic_years.manage");
  const canReadClasses=permissions.includes("classes.read");
  const canManageClasses=permissions.includes("classes.manage");
  const canReadSubjects=permissions.includes("subjects.read");
  const canManageSubjects=permissions.includes("subjects.manage");
  const canReadAssignments=permissions.includes("teacher_assignments.read")||permissions.includes("class_incharge_assignments.read");
  const [years,setYears]=useState<Year[]>([]);
  const [classes,setClasses]=useState<SchoolClass[]>([]);
  const [sections,setSections]=useState<Section[]>([]);
  const [subjects,setSubjects]=useState<Subject[]>([]);
  const [loading,setLoading]=useState(true);
  const [saving,setSaving]=useState(false);
  const [formDirty,setFormDirty]=useState(false);
  const [error,setError]=useState("");
  const [feedback,setFeedback]=useState<{kind:"success"|"error";message:string}|null>(null);
  const [tab,setTab]=useState<Kind>("year");
  const tabsRef=useRef<HTMLDivElement>(null);
  const editFormRef=useRef<HTMLFormElement>(null);
  const [tabsHidden,setTabsHidden]=useState(false);
  const [action,setAction]=useState<Action>(null);
  const [filterYear,setFilterYear]=useState("");
  const [fieldErrors,setFieldErrors]=useState<Record<string,string>>({});
  const [startsOn,setStartsOn]=useState("");
  const [endsOn,setEndsOn]=useState("");
  const [yearStatus,setYearStatus]=useState<Year["status"]>("planned");
  const [isCurrentYear,setIsCurrentYear]=useState(false);
  const [sectionYearID,setSectionYearID]=useState("");
  const [sectionClassID,setSectionClassID]=useState("");
  const [sectionMedium,setSectionMedium]=useState("");
  const [sectionStatus,setSectionStatus]=useState<"active"|"inactive">("active");
  const [recordStatus,setRecordStatus]=useState<"active"|"inactive">("active");
  const [classDeactivationImpact,setClassDeactivationImpact]=useState<ClassDeactivationImpact|null>(null);
  const [loadingClassImpact,setLoadingClassImpact]=useState(false);
  const [sectionDeactivationImpact,setSectionDeactivationImpact]=useState<SectionDeactivationImpact|null>(null);
  const [loadingSectionImpact,setLoadingSectionImpact]=useState(false);
  const [subjectDeactivationImpact,setSubjectDeactivationImpact]=useState<SubjectDeactivationImpact|null>(null);
  const [loadingSubjectImpact,setLoadingSubjectImpact]=useState(false);
  const deactivationConfirmedRef=useRef(false);
  const deactivationFingerprintRef=useRef("");

  async function load() {
    setLoading(true); setError("");
    const jobs:Promise<unknown>[]=[];
    const keys:Kind[]=[];
    if(canReadYears){keys.push("year");jobs.push(api<{academic_years:Year[]}>("/school/academic-years"));}
    if(canReadClasses){keys.push("class");jobs.push(api<{classes:SchoolClass[]}>("/school/classes"));}
    if(canReadClasses){keys.push("section");jobs.push(api<{sections:Section[]}>("/school/sections"));}
    if(canReadSubjects){keys.push("subject");jobs.push(api<{subjects:Subject[]}>("/school/subjects"));}
    const results=await Promise.allSettled(jobs);
    const errors:string[]=[];
    results.forEach((result,index)=>{
      const key=keys[index];
      if(result.status==="rejected"){errors.push(result.reason instanceof Error?result.reason.message:"Unable to load academic data.");return;}
      const data=result.value as Record<string,unknown>;
      if(key==="year")setYears((data.academic_years as Year[])??[]);
      if(key==="class")setClasses((data.classes as SchoolClass[])??[]);
      if(key==="section")setSections((data.sections as Section[])??[]);
      if(key==="subject")setSubjects((data.subjects as Subject[])??[]);
    });
    setError(errors.join(" · "));setLoading(false);
  }
  useEffect(()=>{void load();},[canReadYears,canReadClasses,canReadSubjects]);
  const availableTabs:Kind[]=[];
  if(canReadYears)availableTabs.push("year");
  if(canReadClasses)availableTabs.push("class","section");
  if(canReadSubjects)availableTabs.push("subject");
  if(canReadYears&&canReadClasses&&canReadSubjects)availableTabs.push("curriculum");
  if(canReadAssignments)availableTabs.push("assignments");
  useEffect(()=>{if(!availableTabs.includes(tab)&&availableTabs.length)setTab(availableTabs[0]??"year");},[tab,canReadYears,canReadClasses,canReadSubjects,canReadAssignments]);
  useEffect(()=>{
    let previousY=window.scrollY;
    let accumulated=0;
    let previousDirection=0;
    const onScroll=()=>{
      const currentY=Math.max(0,window.scrollY);
      const delta=currentY-previousY;
      previousY=currentY;
      if(currentY<=8){accumulated=0;previousDirection=0;setTabsHidden(false);return;}
      if(Math.abs(delta)<1)return;
      const direction=delta>0?1:-1;
      if(direction!==previousDirection){accumulated=0;previousDirection=direction;}
      accumulated+=Math.abs(delta);
      if(accumulated<10)return;
      const tabsTop=tabsRef.current?.getBoundingClientRect().top??Number.POSITIVE_INFINITY;
      if(direction>0&&tabsTop<=72)setTabsHidden(true);
      else if(direction<0)setTabsHidden(false);
      accumulated=0;
    };
    window.addEventListener("scroll",onScroll,{passive:true});
    return()=>window.removeEventListener("scroll",onScroll);
  },[]);

  function begin(kind:EditableKind,record?:Year|SchoolClass|Section|Subject){setAction({kind,record});setFormDirty(false);setFieldErrors({});setFeedback(null);setStartsOn(kind==="year"&&record?(record as Year).starts_on.slice(0,10):"");setEndsOn(kind==="year"&&record?(record as Year).ends_on.slice(0,10):"");setYearStatus(kind==="year"&&record?(record as Year).status:"planned");setIsCurrentYear(kind==="year"&&record?(record as Year).is_current:false);setSectionYearID(kind==="section"&&record?String((record as Section).academic_year_id):kind==="section"?(filterYear||String(years.find(item=>item.is_current&&item.status==="active")?.id??"")):"");setSectionClassID(kind==="section"&&record?String((record as Section).class_id):"");setSectionMedium(kind==="section"&&record?((record as Section).medium??""):"");setSectionStatus(kind==="section"&&record?((record as Section).is_active?"active":"inactive"):"active");setRecordStatus((kind==="class"||kind==="subject")&&record?((record as SchoolClass|Subject).is_active?"active":"inactive"):"active");}
  function close(){setAction(null);setFormDirty(false);setFieldErrors({});setClassDeactivationImpact(null);setSectionDeactivationImpact(null);setSubjectDeactivationImpact(null);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}
  async function submit(event:FormEvent<HTMLFormElement>){
    event.preventDefault();if(!action)return;
    const form=new FormData(event.currentTarget);
    const id=action.record?.id;
    const isSectionDeactivation=action.kind==="section"&&Boolean(id)&&(action.record as Section).is_active&&form.get("is_active")==="false";
    const isClassDeactivation=action.kind==="class"&&Boolean(id)&&(action.record as SchoolClass).is_active&&form.get("is_active")==="false";
    const isSubjectDeactivation=action.kind==="subject"&&Boolean(id)&&(action.record as Subject).is_active&&form.get("is_active")==="false";
    if(isClassDeactivation&&!deactivationConfirmedRef.current){
      setLoadingClassImpact(true);
      try{
        const result=await api<{impact:ClassDeactivationImpact}>(`/school/classes/${id}/deactivation-impact`);
        setClassDeactivationImpact(result.impact);
      }catch(e){
        const message=e instanceof Error?e.message:"Unable to check class dependencies.";
        notifyToast("error",message);setFeedback({kind:"error",message});
      }finally{setLoadingClassImpact(false);}
      return;
    }
    if(isSectionDeactivation&&!deactivationConfirmedRef.current){
      setLoadingSectionImpact(true);
      try{
        const result=await api<{impact:SectionDeactivationImpact}>(`/school/sections/${id}/deactivation-impact`);
        setSectionDeactivationImpact(result.impact);
      }catch(e){
        const message=e instanceof Error?e.message:"Unable to check section dependencies.";
        notifyToast("error",message);setFeedback({kind:"error",message});
      }finally{setLoadingSectionImpact(false);}
      return;
    }
    if(isSubjectDeactivation&&!deactivationConfirmedRef.current){
      setLoadingSubjectImpact(true);
      try{
        const result=await api<{impact:SubjectDeactivationImpact}>(`/school/subjects/${id}/deactivation-impact`);
        setSubjectDeactivationImpact(result.impact);
      }catch(e){
        const message=e instanceof Error?e.message:"Unable to check subject dependencies."; 
        notifyToast("error",message);setFeedback({kind:"error",message});
      }finally{setLoadingSubjectImpact(false);}
      return;
    }
    const method=id?"PATCH":"POST";
    const path=action.kind==="year"?"/school/academic-years"+(id?"/"+id:"")
      :action.kind==="class"?"/school/classes"+(id?"/"+id:"")
      :action.kind==="section"?"/school/sections"+(id?"/"+id:"")
      :"/school/subjects"+(id?"/"+id:"");
    let body:Record<string,unknown>;
    const errors:Record<string,string>={};
    const name=String(form.get("name")??"").trim();
    if(!name)errors.name="Enter a name for this academic record.";
    else if(action.kind==="subject"&&Array.from(name).length<2)errors.name="Subject name must contain at least 2 characters.";
    else if(action.kind==="class"&&Array.from(name).length<2)errors.name="Class name must contain at least 2 characters.";
    else if(action.kind==="year"&&Array.from(name).length<4)errors.name="Academic year name must contain at least 4 characters.";
    if(action.kind==="class"||action.kind==="section"){const order=Number(form.get("display_order")??0);if(!Number.isInteger(order)||order<0)errors.display_order="Enter a whole number of zero or greater."; }
    if(action.kind==="year"){const startsOn=String(form.get("starts_on")??"");const endsOn=String(form.get("ends_on")??"");const status=String(form.get("status")??"planned");const isCurrent=isCurrentYear;if(!startsOn)errors.starts_on="Choose the academic year start date.";if(!endsOn)errors.ends_on="Choose the academic year end date.";else if(startsOn&&endsOn<=startsOn)errors.ends_on="The end date must be later than the start date.";if(isCurrent&&status!=="active")errors.status="Only an active academic year can be marked as current.";if(Object.keys(errors).length){setFieldErrors(errors);return;}body={name,starts_on:startsOn,ends_on:endsOn,status,is_current:isCurrent};}
    else if(action.kind==="class")body={name,display_order:Number(form.get("display_order")??0),is_active:form.get("is_active")==="true",...(deactivationFingerprintRef.current?{impact_fingerprint:deactivationFingerprintRef.current}:{})};
    else if(action.kind==="section"){if(!Number(form.get("academic_year_id")))errors.academic_year_id="Select an academic year.";if(!Number(form.get("class_id")))errors.class_id="Select a class.";if(Object.keys(errors).length){setFieldErrors(errors);return;}body={academic_year_id:Number(form.get("academic_year_id")),class_id:Number(form.get("class_id")),name,medium:sectionMedium||null,display_order:Number(form.get("display_order")??0),is_active:form.get("is_active")==="true",...(deactivationFingerprintRef.current?{impact_fingerprint:deactivationFingerprintRef.current}:{})};}
    else body={name,subject_code:String(form.get("subject_code")??"").trim()||null,is_active:form.get("is_active")==="true",...(deactivationFingerprintRef.current?{impact_fingerprint:deactivationFingerprintRef.current}:{})};
    if(Object.keys(errors).length){setFieldErrors(errors);return;}
    if(id&&currentRecord){
      const original:Record<string,unknown>=action.kind==="year"
        ? {name:currentRecord.name,starts_on:(currentRecord as Year).starts_on.slice(0,10),ends_on:(currentRecord as Year).ends_on.slice(0,10),status:(currentRecord as Year).status,is_current:(currentRecord as Year).is_current}
        : action.kind==="class"
          ? {name:currentRecord.name,display_order:(currentRecord as SchoolClass).display_order,is_active:(currentRecord as SchoolClass).is_active}
          : action.kind==="section"
            ? {name:currentRecord.name,academic_year_id:(currentRecord as Section).academic_year_id,class_id:(currentRecord as Section).class_id,medium:(currentRecord as Section).medium??null,display_order:(currentRecord as Section).display_order,is_active:(currentRecord as Section).is_active}
            : {name:currentRecord.name,subject_code:(currentRecord as Subject).subject_code??null,is_active:(currentRecord as Subject).is_active};
      const signature=(value:Record<string,unknown>)=>JSON.stringify(Object.keys(value).sort().map(key=>[key,value[key]??null]));
      if(signature(body)===signature(original)){
        setFormDirty(false);
        notifyToast("info","No change to save.");
        return;
      }
    }
    setFieldErrors({});setSaving(true);setFeedback(null);
    try{await api(path,{method,body:JSON.stringify(body)});const resource=action.kind==="year"?"Academic year":action.kind==="class"?"Class":action.kind==="section"?"Section":"Subject";const outcome=id?"updated":"created";const closed=action.kind==="year"&&body.status==="closed";notifyToast("success",closed?`${resource} "${name}" closed and archived successfully.`:`${resource} "${name}" ${outcome} successfully.`);setAction(null);setFeedback(null);deactivationConfirmedRef.current=false;setSectionDeactivationImpact(null);await load();}
    catch(e){const message=e instanceof Error?e.message:"Unable to save academic information.";if(e instanceof ApiError&&Object.keys(e.fieldErrors).length){setFieldErrors(e.fieldErrors);}notifyToast("error",message);setFeedback({kind:"error",message});}
    finally{setSaving(false);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}
  }

  const titles:Record<Kind,string>={year:"Academic years",class:"Classes",section:"Sections",subject:"Subjects",curriculum:"Class curriculum",assignments:"Teacher assignments"};
  const currentRecord=action?.record as Year|SchoolClass|Section|Subject|undefined;
  function refreshEditDirty(overrides:Record<string,unknown>={}) {
    if(!currentRecord||!action){setFormDirty(true);return;}
    const form=editFormRef.current;
    if(!form)return;
    const values=new FormData(form);
    const read=(key:string)=>Object.prototype.hasOwnProperty.call(overrides,key)?overrides[key]:values.get(key);
    const name=String(read("name")??"").trim();
    let changed=false;
    if(action.kind==="year"){
      const item=currentRecord as Year;
      changed=name!==item.name||String(read("starts_on")??"")!==item.starts_on.slice(0,10)||String(read("ends_on")??"")!==item.ends_on.slice(0,10)||String(read("status")??"planned")!==item.status||Boolean(read("is_current")??isCurrentYear)!==item.is_current;
    }else if(action.kind==="class"){
      const item=currentRecord as SchoolClass;
      changed=name!==item.name||Number(read("display_order")??0)!==item.display_order||(String(read("is_active")??"true")==="true")!==item.is_active;
    }else if(action.kind==="section"){
      const item=currentRecord as Section;
      changed=name!==item.name||Number(read("academic_year_id")??0)!==item.academic_year_id||Number(read("class_id")??0)!==item.class_id||(String(read("medium")??"")||null)!==(item.medium??null)||Number(read("display_order")??0)!==item.display_order||(String(read("is_active")??"true")==="true")!==item.is_active;
    }else{
      const item=currentRecord as Subject;
      changed=name!==item.name||(String(read("subject_code")??"").trim()||null)!==(item.subject_code??null)||(String(read("is_active")??"true")==="true")!==item.is_active;
    }
    setFormDirty(changed);
  }
  const sectionRows=sections.filter(item=>!filterYear||String(item.academic_year_id)===filterYear);
  return <div className="content academic-page">
    <div className="heading"><div><span className="eyebrow">SCHOOL SETUP</span><h1>Academic structure</h1><p>Configure academic years, classes, sections and subjects for this school.</p></div><button type="button" className="academic-refresh" onClick={()=>void load()} disabled={loading}><RefreshCw size={15}/> Refresh</button></div>
    <div ref={tabsRef} className={`academic-tabs${tabsHidden?" is-hidden":""}`} role="tablist" aria-label="Academic structure" onFocusCapture={()=>setTabsHidden(false)}>
      {availableTabs.map(item=><button key={item} type="button" role="tab" aria-selected={tab===item} className={tab===item?"selected":""} onClick={()=>{setTab(item);setAction(null);setFeedback(null);}}>
        {item==="year"?<CalendarDays size={16}/>:item==="class"?<BookOpen size={16}/>:item==="section"?<Layers3 size={16}/>:item==="assignments"?<UsersRound size={16}/>:<FlaskConical size={16}/>} {titles[item]}
      </button>)}
    </div>
    {feedback&&!(action&&feedback.kind==="error")&&<div className={"academic-feedback "+feedback.kind} role="status">{feedback.message}</div>}
    {error&&<div className="academic-feedback error" role="alert">{error}</div>}
    <Modal open={Boolean(action)} title={action ? (currentRecord?"Edit":"Add")+" "+(action.kind==="year"?"academic year":action.kind==="class"?"class":action.kind==="section"?"section":"subject") : ""} description="Enter the details carefully. Required fields are marked by the form controls." onClose={close} closeDisabled={saving}>
      {action && <>
      {feedback?.kind==="error"&&<p className="academic-feedback error" role="alert">{feedback.message}</p>}
      <form ref={editFormRef} onChange={()=>refreshEditDirty()} onSubmit={submit} noValidate>
        <label><FieldLabel label="Name" required/><input name="name" placeholder={action.kind==="year"?"e.g. 2026–2027":action.kind==="class"?"e.g. Class 1":action.kind==="section"?"e.g. A":"e.g. Mathematics"} defaultValue={(currentRecord as {name?:string}|undefined)?.name??""} minLength={action.kind==="subject"||action.kind==="class"?2:action.kind==="year"?4:1} maxLength={action.kind==="year"?80:action.kind==="section"?40:action.kind==="subject"?120:100} required aria-invalid={Boolean(fieldErrors.name)} aria-describedby={fieldErrors.name?"academic-name-error":undefined} onChange={()=>{setFieldErrors(current=>({...current,name:""}));}}/>{fieldErrors.name&&<small className="app-field-error" id="academic-name-error" role="alert">{fieldErrors.name}</small>}</label>
        {action.kind==="year"&&<><label><FieldLabel label="Starts on" required/><DatePicker ariaLabel="Academic year start date" placeholder="Choose the academic year start date" invalid={Boolean(fieldErrors.starts_on)} describedBy={fieldErrors.starts_on?"academic-start-error":undefined} value={startsOn} onChange={value=>{setStartsOn(value);refreshEditDirty({starts_on:value});setFieldErrors(current=>({...current,starts_on:""}));}}/><input type="hidden" name="starts_on" value={startsOn}/>{fieldErrors.starts_on&&<small className="app-field-error" id="academic-start-error" role="alert">{fieldErrors.starts_on}</small>}</label><label><FieldLabel label="Ends on" required/><DatePicker ariaLabel="Academic year end date" placeholder="Choose the academic year end date" invalid={Boolean(fieldErrors.ends_on)} describedBy={fieldErrors.ends_on?"academic-end-error":undefined} value={endsOn} onChange={value=>{setEndsOn(value);refreshEditDirty({ends_on:value});setFieldErrors(current=>({...current,ends_on:""}));}}/><input type="hidden" name="ends_on" value={endsOn}/>{fieldErrors.ends_on&&<small className="app-field-error" id="academic-end-error" role="alert">{fieldErrors.ends_on}</small>}</label><label><FieldLabel label="Status" required/><input type="hidden" name="status" value={yearStatus}/><Select ariaLabel="Academic year status" invalid={Boolean(fieldErrors.status)} describedBy={fieldErrors.status?"academic-status-error":undefined} value={yearStatus} onChange={value=>{setYearStatus(value as Year["status"]);if(value==="closed")setIsCurrentYear(false);refreshEditDirty({status:value,is_current:value==="closed"?false:isCurrentYear});setFieldErrors(current=>({...current,status:""}));}} options={[{value:"planned",label:"Planned"},{value:"active",label:"Active"},{value:"closed",label:"Closed"}]}/><small>Closed academic years are archived and retained for historical records; they cannot be edited or deleted.</small>{fieldErrors.status&&<small className="app-field-error" id="academic-status-error" role="alert">{fieldErrors.status}</small>}</label><div className="academic-check"><button type="button" className="academic-check-control" role="checkbox" aria-checked={isCurrentYear} aria-label="Set as current academic year" onClick={()=>{setIsCurrentYear(current=>!current);refreshEditDirty({is_current:!isCurrentYear});setFieldErrors(current=>({...current,status:""}));}}><span aria-hidden="true">{isCurrentYear?"✓":""}</span></button><span>Set as current academic year</span></div></>}
        {(action.kind==="class"||action.kind==="section")&&<label><FieldLabel label="Display order"/><input name="display_order" type="number" min="0" step="1" placeholder="e.g. 1" defaultValue={(currentRecord as SchoolClass|Section|undefined)?.display_order??0} aria-invalid={Boolean(fieldErrors.display_order)} aria-describedby={fieldErrors.display_order?"academic-display-order-error":undefined} onChange={()=>{setFieldErrors(current=>({...current,display_order:""}));}}/><small>Lower numbers appear first in the list. Use 0 for the first item.</small>{fieldErrors.display_order&&<small className="app-field-error" id="academic-display-order-error" role="alert">{fieldErrors.display_order}</small>}</label>}
        {action.kind==="section"&&<><label><FieldLabel label="Academic year" required/><input type="hidden" name="academic_year_id" value={sectionYearID}/><Select ariaLabel="Section academic year" invalid={Boolean(fieldErrors.academic_year_id)} describedBy={fieldErrors.academic_year_id?"section-year-error":undefined} value={sectionYearID} onChange={value=>{setSectionYearID(value);setFormDirty(true);setFieldErrors(current=>({...current,academic_year_id:""}));}} placeholder="Select academic year" disabled={Boolean(currentRecord)} options={years.filter(x=>x.status!=="closed").map(x=>({value:String(x.id),label:x.name}))}/>{fieldErrors.academic_year_id&&<small className="app-field-error" id="section-year-error" role="alert">{fieldErrors.academic_year_id}</small>}</label><label><FieldLabel label="Class" required/><input type="hidden" name="class_id" value={sectionClassID}/><Select ariaLabel="Section class" invalid={Boolean(fieldErrors.class_id)} describedBy={fieldErrors.class_id?"section-class-error":undefined} value={sectionClassID} onChange={value=>{setSectionClassID(value);setFormDirty(true);setFieldErrors(current=>({...current,class_id:""}));}} placeholder="Select class" disabled={Boolean(currentRecord)} options={classes.filter(x=>x.is_active).map(x=>({value:String(x.id),label:x.name}))}/>{fieldErrors.class_id&&<small className="app-field-error" id="section-class-error" role="alert">{fieldErrors.class_id}</small>}</label><label><FieldLabel label="Medium of instruction"/><input type="hidden" name="medium" value={sectionMedium}/><Select ariaLabel="Section medium of instruction" value={sectionMedium} onChange={value=>{setSectionMedium(value);refreshEditDirty({medium:value});}} placeholder="Not specified (optional)" options={[{value:"",label:"Not specified"},{value:"hindi",label:"Hindi"},{value:"english",label:"English"}]}/><small>Optional. The section name and medium are managed independently.</small></label></>}
        {action.kind==="subject"&&<label><FieldLabel label="Subject code"/><input name="subject_code" placeholder="e.g. MATH or ENG" defaultValue={(currentRecord as Subject|undefined)?.subject_code??""} maxLength={40} onChange={()=>refreshEditDirty()}/><small>Optional. Must be unique within this school when provided.</small></label>}
        {action.kind==="section"&&<label><FieldLabel label="Status" required/><input type="hidden" name="is_active" value={sectionStatus==="active"?"true":"false"}/><Select ariaLabel="Section status" value={sectionStatus} onChange={value=>{setSectionStatus(value as "active"|"inactive");refreshEditDirty({is_active:value==="active"});}} options={[{value:"active",label:"Active"},{value:"inactive",label:"Inactive"}]}/><small>Inactive sections are retained. Existing student records and history are not deleted.</small></label>}
        {(action.kind==="class"||action.kind==="subject")&&<label><FieldLabel label="Status" required/><input type="hidden" name="is_active" value={recordStatus==="active"?"true":"false"}/><Select ariaLabel="Record status" value={recordStatus} onChange={value=>{setRecordStatus(value as "active"|"inactive");refreshEditDirty({is_active:value==="active"});}} options={[{value:"active",label:"Active"},{value:"inactive",label:"Inactive"}]}/><small>Inactive records are retained; this does not delete existing student or curriculum history.</small></label>}
        <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={close} disabled={saving}>Cancel</button><button className="primary" type="submit" disabled={saving||loadingSectionImpact||loadingClassImpact||loadingSubjectImpact||(Boolean(currentRecord)&&!formDirty)}>{loadingClassImpact||loadingSectionImpact||loadingSubjectImpact?"Checking impact…":saving?"Saving…":"Save changes"}</button></div>
      </form>
      </>}
    </Modal>
    <Modal open={Boolean(classDeactivationImpact)} title="Review class deactivation" description="Review all sections and student records linked to this class. Confirmation will only deactivate the class; linked records and history are retained." onClose={()=>{setClassDeactivationImpact(null);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}} closeDisabled={saving}>
      {classDeactivationImpact&&<div className="academic-impact-review">
        <p><b>{classDeactivationImpact.class_name}</b> currently has:</p>
        <ul>
          <li><b>{classDeactivationImpact.active_section_count}</b> active sections</li>
          <li><b>{classDeactivationImpact.inactive_section_count}</b> inactive sections</li>
          <li><b>{classDeactivationImpact.active_enrollment_count}</b> active student enrollments</li>
          <li><b>{classDeactivationImpact.historical_enrollment_count}</b> historical enrollments retained</li>
          <li><b>{classDeactivationImpact.active_curriculum_count}</b> active curricula</li>
          <li><b>{classDeactivationImpact.active_teacher_assignment_count}</b> active teacher-subject assignments</li>
          <li><b>{classDeactivationImpact.active_class_incharge_count}</b> active class-in-charge assignments</li>
        </ul>
        {classDeactivationImpact.affected_students.length>0&&<div><h3>Students with active enrollments ({classDeactivationImpact.affected_students.length})</h3><div className="table-scroll"><table><thead><tr><th>Student</th><th>Admission number</th><th>Section</th><th>Academic year</th></tr></thead><tbody>{classDeactivationImpact.affected_students.map((student,index)=><tr key={student.student_id+"-"+index}><td>{student.full_name}</td><td>{student.admission_number||"—"}</td><td>{student.section_name}</td><td>{student.academic_year_name}</td></tr>)}</tbody></table></div></div>}
        <p><b>Deactivation does not deactivate sections, transfer students or revoke assignments.</b> Existing records remain linked for history and require separate administrative follow-up.</p>
        <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={()=>{setClassDeactivationImpact(null);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}}>Go back</button><button type="button" className="primary" onClick={()=>{deactivationFingerprintRef.current=classDeactivationImpact.impact_fingerprint;deactivationConfirmedRef.current=true;setClassDeactivationImpact(null);editFormRef.current?.requestSubmit();}}>Confirm deactivation</button></div>
      </div>}
    </Modal>
    <Modal open={Boolean(sectionDeactivationImpact)} title="Review section deactivation" description="Check the exact school records linked to this section before confirming. No student, curriculum or assignment history will be deleted." onClose={()=>{setSectionDeactivationImpact(null);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}} closeDisabled={saving}>
      {sectionDeactivationImpact&&<div className="academic-impact-review">
        <p><b>{sectionDeactivationImpact.class_name} · Section {sectionDeactivationImpact.section_name}</b> — {sectionDeactivationImpact.academic_year_name}</p>
        <p>This section currently has:</p>
        <ul>
          <li><b>{sectionDeactivationImpact.active_enrollment_count}</b> active student enrollments</li>
          <li><b>{sectionDeactivationImpact.historical_enrollment_count}</b> historical enrollments retained</li>
          <li><b>{sectionDeactivationImpact.active_curriculum_count}</b> active section curricula</li>
          <li><b>{sectionDeactivationImpact.active_teacher_assignment_count}</b> active teacher-subject assignments</li>
          <li><b>{sectionDeactivationImpact.active_class_incharge_count}</b> active class-in-charge assignments</li>
        </ul>
        {sectionDeactivationImpact.affected_students.length>0&&<div><h3>Students with active enrollments ({sectionDeactivationImpact.affected_students.length})</h3><div className="table-scroll"><table><thead><tr><th>Student</th><th>Admission number</th></tr></thead><tbody>{sectionDeactivationImpact.affected_students.map(student=><tr key={student.student_id}><td>{student.full_name}</td><td>{student.admission_number||"—"}</td></tr>)}</tbody></table></div></div>}
        <p><b>Deactivation does not transfer students or revoke assignments automatically.</b> Existing records remain linked for history. Review and plan those follow-up changes separately.</p>
        <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={()=>{setSectionDeactivationImpact(null);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}}>Go back</button><button type="button" className="primary" onClick={()=>{deactivationFingerprintRef.current=sectionDeactivationImpact.impact_fingerprint;deactivationConfirmedRef.current=true;setSectionDeactivationImpact(null);editFormRef.current?.requestSubmit();}}>Confirm deactivation</button></div>
      </div>}
    </Modal>
    <Modal open={Boolean(subjectDeactivationImpact)} title="Review subject deactivation" description="Review every curriculum reference, active teacher assignment and current student choice before deactivating this subject. Existing history will be retained." onClose={()=>{setSubjectDeactivationImpact(null);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}} closeDisabled={saving}>
      {subjectDeactivationImpact&&<div className="academic-impact-review">
        <p><b>{subjectDeactivationImpact.subject_name}</b> currently has:</p>
        <ul>
          <li><b>{subjectDeactivationImpact.curriculum_subject_count}</b> curriculum references (retained)</li>
          <li><b>{subjectDeactivationImpact.active_teacher_assignment_count}</b> active teacher-subject assignments (not revoked automatically)</li>
          <li><b>{subjectDeactivationImpact.active_student_selection_count}</b> active student subject selections</li>
          <li><b>{subjectDeactivationImpact.historical_student_selection_count}</b> historical student selections retained</li>
        </ul>
        {subjectDeactivationImpact.affected_students.length>0&&<div><h3>Students with this active subject choice ({subjectDeactivationImpact.affected_students.length})</h3><div className="table-scroll"><table><thead><tr><th>Student</th><th>Admission number</th><th>Class / Section</th><th>Academic year</th></tr></thead><tbody>{subjectDeactivationImpact.affected_students.map((student,index)=><tr key={student.student_id+"-"+index}><td>{student.full_name}</td><td>{student.admission_number||"—"}</td><td>{student.class_name} / {student.section_name}</td><td>{student.academic_year_name}</td></tr>)}</tbody></table></div></div>}
        <p><b>No curriculum rows, teacher assignments or student choices will be silently deleted or revoked.</b> Deactivation only prevents future use of this subject; plan any required curriculum/student-choice corrections separately.</p>
        <div className="app-modal-actions"><button type="button" className="app-modal-cancel" onClick={()=>{setSubjectDeactivationImpact(null);deactivationConfirmedRef.current=false;deactivationFingerprintRef.current="";}}>Go back</button><button type="button" className="primary" onClick={()=>{deactivationFingerprintRef.current=subjectDeactivationImpact.impact_fingerprint;deactivationConfirmedRef.current=true;setSubjectDeactivationImpact(null);editFormRef.current?.requestSubmit();}}>Confirm deactivation</button></div>
      </div>}
    </Modal>
    {loading?<div className="table-message">Loading academic structure…</div>:tab==="year"?<section className="table-panel"><div className="toolbar"><div><h2>Academic years</h2><small>{years.length} records</small></div>{canManageYears&&<button className="primary academic-add" type="button" onClick={()=>begin("year")}><Plus size={15}/> Add academic year</button>}</div>{years.length===0?<div className="table-message">No academic years configured yet.</div>:<div className="table-scroll"><table><thead><tr><th>Name</th><th>Period</th><th>Status</th><th>Current</th>{canManageYears&&<th>Action</th>}</tr></thead><tbody>{years.map(item=><tr key={item.id}><td><b>{item.name}</b></td><td>{item.starts_on.slice(0,10)} – {item.ends_on.slice(0,10)}</td><td><span className={`academic-status-badge status-${item.status}`}>{item.status==="planned"?"Planned":item.status==="active"?"Active":"Closed"}</span></td><td>{item.is_current?"Yes":"—"}</td>{canManageYears&&<td><button type="button" className="academic-edit" disabled={item.status==="closed"} onClick={()=>begin("year",item)} aria-label={"Edit "+item.name}><Pencil size={15}/></button></td>}</tr>)}</tbody></table></div>}</section>
    :tab==="class"?<section className="table-panel"><div className="toolbar"><div><h2>Classes</h2><small>{classes.length} records</small></div>{canManageClasses&&<button className="primary academic-add" type="button" onClick={()=>begin("class")}><Plus size={15}/> Add class</button>}</div>{classes.length===0?<div className="table-message">No classes configured yet.</div>:<div className="table-scroll"><table><thead><tr><th>Class</th><th>Order</th><th>Status</th>{canManageClasses&&<th>Action</th>}</tr></thead><tbody>{classes.map(item=><tr key={item.id}><td><b>{item.name}</b></td><td>{item.display_order}</td><td><span className={`academic-status-badge status-${item.is_active?"active":"inactive"}`}>{item.is_active?"Active":"Inactive"}</span></td>{canManageClasses&&<td><button type="button" className="academic-edit" onClick={()=>begin("class",item)} aria-label={"Edit "+item.name}><Pencil size={15}/></button></td>}</tr>)}</tbody></table></div>}</section>
    :tab==="section"?<section className="table-panel"><div className="toolbar"><div><h2>Sections</h2><small>{sectionRows.length} records</small></div><div className="academic-toolbar-actions">{years.length>0&&<Select ariaLabel="Filter sections by academic year" value={filterYear} onChange={setFilterYear} placeholder="All academic years" options={[{value:"",label:"All academic years"},...years.map(x=>({value:String(x.id),label:x.name}))]} />}{canManageClasses&&canReadYears&&<button className="primary academic-add" type="button" onClick={()=>begin("section")} disabled={!years.some(x=>x.status!=="closed")||!classes.some(x=>x.is_active)}><Plus size={15}/> Add section</button>}</div></div>{sectionRows.length===0?<div className="table-message">No sections configured for this selection.</div>:<div className="table-scroll"><table><thead><tr><th>Section</th><th>Medium</th><th>Class</th><th>Academic year</th><th>Status</th>{canManageClasses&&canReadYears&&<th>Action</th>}</tr></thead><tbody>{sectionRows.map(item=><tr key={item.id}><td><b>{item.name}</b></td><td>{item.medium?item.medium==="hindi"?"Hindi":"English":"—"}</td><td>{classes.find(x=>x.id===item.class_id)?.name??"—"}</td><td>{years.find(x=>x.id===item.academic_year_id)?.name??"—"}</td><td><span className={`academic-status-badge status-${item.is_active?"active":"inactive"}`}>{item.is_active?"Active":"Inactive"}</span></td>{canManageClasses&&canReadYears&&<td><button type="button" className="academic-edit" onClick={()=>begin("section",item)} aria-label={"Edit "+item.name}><Pencil size={15}/></button></td>}</tr>)}</tbody></table></div>}</section>
    :tab==="assignments"?<TeacherAssignmentsPage permissions={permissions}/>
    :tab==="curriculum"?<ClassCurriculumSetupPanel years={years} classes={classes} sections={sections} subjects={subjects} canManage={canManageSubjects}/>
    :<section className="table-panel"><div className="toolbar"><div><h2>Subjects</h2><small>{subjects.length} records</small></div>{canManageSubjects&&<button className="primary academic-add" type="button" onClick={()=>begin("subject")}><Plus size={15}/> Add subject</button>}</div>{subjects.length===0?<div className="table-message">No subjects configured yet.</div>:<div className="table-scroll"><table><thead><tr><th>Subject</th><th>Code</th><th>Status</th>{canManageSubjects&&<th>Action</th>}</tr></thead><tbody>{subjects.map(item=><tr key={item.id}><td><b>{item.name}</b></td><td>{item.subject_code??"—"}</td><td><span className={`academic-status-badge status-${item.is_active?"active":"inactive"}`}>{item.is_active?"Active":"Inactive"}</span></td>{canManageSubjects&&<td><button type="button" className="academic-edit" onClick={()=>begin("subject",item)} aria-label={"Edit "+item.name}><Pencil size={15}/></button></td>}</tr>)}</tbody></table></div>}</section>}
  </div>;
}
