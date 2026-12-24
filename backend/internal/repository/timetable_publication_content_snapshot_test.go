package repository

import (
 "encoding/json"
 "strings"
 "testing"
)

func validContentSnapshot() TimetablePublicationContentSnapshot {
 content:=map[string]any{
  "schema_version":1,
  "publication":map[string]any{"id":31,"school_id":4,"academic_year_id":8,"timetable_version_id":12,"effective_from":"2026-04-01"},
  "configured_window":map[string]any{"start_date":"2026-04-01","end_date":"2027-03-31"},
  "version":map[string]any{"id":12,"school_id":4,"academic_year_id":8},
  "weekdays":[]any{1,2,3,4,5,6,7},
  "timing_sets":[]any{},
  "periods":[]any{},
  "allocations":[]any{},
 }
 raw,_:=json.Marshal(content)
 return TimetablePublicationContentSnapshot{PublicationID:31,SchoolID:4,AcademicYearID:8,
  TimetableVersionID:12,Content:raw,SHA256:make([]byte,32),WeekdayCount:7}
}

func TestValidateTimetablePublicationContentSnapshot(t *testing.T) {
 if err:=validateTimetablePublicationContentSnapshot(validContentSnapshot());err!=nil{t.Fatal(err)}
}

func TestValidateTimetablePublicationContentSnapshotRejectsIdentityAndShapeMismatch(t *testing.T) {
 cases:=[]struct{name string;mutate func(*TimetablePublicationContentSnapshot)}{
  {"school mismatch",func(s *TimetablePublicationContentSnapshot){s.SchoolID=99}},
  {"version mismatch",func(s *TimetablePublicationContentSnapshot){s.TimetableVersionID=99}},
  {"missing digest",func(s *TimetablePublicationContentSnapshot){s.SHA256=nil}},
  {"weekday count mismatch",func(s *TimetablePublicationContentSnapshot){s.WeekdayCount=6}},
  {"malformed json",func(s *TimetablePublicationContentSnapshot){s.Content=[]byte("{")}},
  {"effective date outside window",func(s *TimetablePublicationContentSnapshot){
   var payload map[string]any;_ = json.Unmarshal(s.Content,&payload)
   publication:=payload["publication"].(map[string]any);publication["effective_from"]="2027-04-01"
   s.Content,_=json.Marshal(payload)
  }},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
  item:=validContentSnapshot();tc.mutate(&item)
  if err:=validateTimetablePublicationContentSnapshot(item);err==nil{t.Fatal("expected snapshot validation failure")}
 })}
}

func TestValidateTimetablePublicationContentSnapshotRejectsIncompleteArrays(t *testing.T) {
 item:=validContentSnapshot()
 var payload map[string]any
 if err:=json.Unmarshal(item.Content,&payload);err!=nil{t.Fatal(err)}
 payload["allocations"]=[]any{map[string]any{"entry":map[string]any{"id":1}}}
 item.Content,_=json.Marshal(payload)
 if err:=validateTimetablePublicationContentSnapshot(item);err==nil || !strings.Contains(err.Error(),"completeness"){
  t.Fatalf("expected completeness error, got %v",err)
 }
}
