package repository

import (
 "context"
 "encoding/json"
 "fmt"

 "github.com/jackc/pgx/v5"
)

// TimetablePublicationContentSnapshot is immutable content for one publication
// episode. Child payloads remain JSON so schema evolution does not silently
// discard columns captured by PostgreSQL's to_jsonb(row) snapshot.
type TimetablePublicationContentSnapshot struct {
 PublicationID int64
 SchoolID int64
 AcademicYearID int64
 TimetableVersionID int64
 Content json.RawMessage
 SHA256 []byte
 WeekdayCount int
 TimingSetCount int
 PeriodCount int
 AllocationCount int
}

type timetablePublicationContentShape struct {
 SchemaVersion int `json:"schema_version"`
 Publication struct {
  ID int64 `json:"id"`
  SchoolID int64 `json:"school_id"`
  AcademicYearID int64 `json:"academic_year_id"`
  TimetableVersionID int64 `json:"timetable_version_id"`
  EffectiveFrom string `json:"effective_from"`
 } `json:"publication"`
 Version struct {
  ID int64 `json:"id"`
  SchoolID int64 `json:"school_id"`
  AcademicYearID int64 `json:"academic_year_id"`
  Name string `json:"name"`
  StartDate *string `json:"start_date"`
  EndDate *string `json:"end_date"`
  SchoolStartAt *string `json:"school_start_at"`
  SchoolEndAt *string `json:"school_end_at"`
 } `json:"version"`
 ConfiguredWindow struct {
  StartDate string `json:"start_date"`
  EndDate string `json:"end_date"`
 } `json:"configured_window"`
 Weekdays []json.RawMessage `json:"weekdays"`
 TimingSets []json.RawMessage `json:"timing_sets"`
 Periods []json.RawMessage `json:"periods"`
 Allocations []json.RawMessage `json:"allocations"`
}


func decodeTimetablePublicationVersionSummary(snapshot TimetablePublicationContentSnapshot) (*OperationalTimetableSummary, error) {
	if err := validateTimetablePublicationContentSnapshot(snapshot); err != nil {
		return nil, err
	}
	var shape timetablePublicationContentShape
	if err := json.Unmarshal(snapshot.Content, &shape); err != nil {
		return nil, fmt.Errorf("decode timetable publication version summary: %w", err)
	}
	normalizeTime := func(value *string) *string {
		if value == nil || len(*value) < 5 { return nil }
		result := (*value)[:5]
		return &result
	}
	return &OperationalTimetableSummary{
		PublicationID: snapshot.PublicationID,
		TimetableVersionID: snapshot.TimetableVersionID,
		Name: shape.Version.Name,
		EffectiveFrom: shape.Publication.EffectiveFrom,
		StartDate: shape.ConfiguredWindow.StartDate,
		EndDate: shape.ConfiguredWindow.EndDate,
		SchoolStartAt: normalizeTime(shape.Version.SchoolStartAt),
		SchoolEndAt: normalizeTime(shape.Version.SchoolEndAt),
	}, nil
}

func validateTimetablePublicationContentSnapshot(snapshot TimetablePublicationContentSnapshot) error {
 if snapshot.PublicationID<=0 || snapshot.SchoolID<=0 || snapshot.AcademicYearID<=0 ||
  snapshot.TimetableVersionID<=0 || len(snapshot.SHA256)!=32 || len(snapshot.Content)==0 {
  return fmt.Errorf("publication content snapshot has invalid identity or digest")
 }
 var shape timetablePublicationContentShape
 if err:=json.Unmarshal(snapshot.Content,&shape);err!=nil{return fmt.Errorf("decode publication content snapshot: %w",err)}
 if shape.SchemaVersion!=1 || shape.Publication.ID!=snapshot.PublicationID ||
  shape.Publication.SchoolID!=snapshot.SchoolID || shape.Publication.AcademicYearID!=snapshot.AcademicYearID ||
  shape.Publication.TimetableVersionID!=snapshot.TimetableVersionID ||
  shape.Version.ID!=snapshot.TimetableVersionID || shape.Version.SchoolID!=snapshot.SchoolID ||
  shape.Version.AcademicYearID!=snapshot.AcademicYearID {
  return fmt.Errorf("publication content snapshot identity does not match its reader metadata")
 }
 start,err:=parseTimetablePublicationDate(shape.ConfiguredWindow.StartDate)
 if err!=nil{return fmt.Errorf("publication content snapshot has invalid configured start date")}
 end,err:=parseTimetablePublicationDate(shape.ConfiguredWindow.EndDate)
 if err!=nil || end.Before(start){return fmt.Errorf("publication content snapshot has invalid configured end date")}
 effective,err:=parseTimetablePublicationDate(shape.Publication.EffectiveFrom)
 if err!=nil || effective.Before(start) || effective.After(end){return fmt.Errorf("publication content snapshot effective date is outside its immutable window")}
 if len(shape.Weekdays)!=snapshot.WeekdayCount || len(shape.TimingSets)!=snapshot.TimingSetCount ||
  len(shape.Periods)!=snapshot.PeriodCount || len(shape.Allocations)!=snapshot.AllocationCount ||
  snapshot.WeekdayCount!=7 {
  return fmt.Errorf("publication content snapshot completeness metadata mismatch")
 }
 return nil
}

// loadTimetablePublicationContentSnapshot uses only the V173 SECURITY DEFINER
// reader; runtime code never selects from the protected snapshot table.
func loadTimetablePublicationContentSnapshot(ctx context.Context, queryer timetablePublicationQueryer, schoolID, publicationID int64) (*TimetablePublicationContentSnapshot,error) {
 if queryer==nil || schoolID<=0 || publicationID<=0{return nil,ErrInvalidTimetableInput}
 var item TimetablePublicationContentSnapshot
 err:=queryer.QueryRow(ctx,`
  SELECT publication_id,school_id,academic_year_id,timetable_version_id,
   content_snapshot,content_sha256,weekday_count,timing_set_count,period_count,allocation_count
  FROM public.read_timetable_publication_content_snapshot($1,$2)
 `,schoolID,publicationID).Scan(&item.PublicationID,&item.SchoolID,&item.AcademicYearID,
  &item.TimetableVersionID,&item.Content,&item.SHA256,&item.WeekdayCount,
  &item.TimingSetCount,&item.PeriodCount,&item.AllocationCount)
 if err!=nil {
  if err==pgx.ErrNoRows{return nil,ErrTimetableNotFound}
  return nil,fmt.Errorf("read timetable publication content snapshot: %w",err)
 }
 if item.SchoolID!=schoolID{return nil,fmt.Errorf("publication content snapshot crossed school boundary")}
 if err:=validateTimetablePublicationContentSnapshot(item);err!=nil{return nil,err}
 return &item,nil
}
