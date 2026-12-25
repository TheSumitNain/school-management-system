package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

type timetableWorkspaceBoundaryRow struct {
	hidden bool
	err error
}

func (r timetableWorkspaceBoundaryRow) Scan(dest ...any) error {
	if r.err != nil { return r.err }
	if len(dest) != 1 { return errors.New("unexpected workspace predicate scan shape") }
	value, ok := dest[0].(*bool)
	if !ok { return errors.New("workspace predicate scan target is not bool") }
	*value = r.hidden
	return nil
}

type timetableWorkspaceBoundaryQueryer struct {
	row timetableWorkspaceBoundaryRow
	query string
	args []any
}

func (q *timetableWorkspaceBoundaryQueryer) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	q.query = query
	q.args = append([]any(nil), args...)
	return q.row
}

func TestRejectTimetableWorkspaceChildFailsClosedAndUsesRestrictedPredicate(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		row timetableWorkspaceBoundaryRow
		want error
	}{
		{name:"registered child denied regardless of workspace state",row:timetableWorkspaceBoundaryRow{hidden:true},want:ErrTimetableAccessDenied},
		{name:"ordinary version allowed",row:timetableWorkspaceBoundaryRow{hidden:false},want:nil},
		{name:"predicate failure fails closed",row:timetableWorkspaceBoundaryRow{err:errors.New("database unavailable")},want:errors.New("database unavailable")},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T){
			q:=&timetableWorkspaceBoundaryQueryer{row:tt.row}
			err:=rejectTimetableWorkspaceChild(ctx,q,12,34,56)
			if tt.want==nil {
				if err!=nil { t.Fatalf("guard error=%v, want nil",err) }
			} else if errors.Is(tt.want,ErrTimetableAccessDenied) {
				if !errors.Is(err,ErrTimetableAccessDenied) { t.Fatalf("guard error=%v, want access denied",err) }
			} else if err==nil || !strings.Contains(err.Error(),"database unavailable") {
				t.Fatalf("guard error=%v, want wrapped database error",err)
			}
			if !strings.Contains(q.query,"is_timetable_published_edit_workspace_child") {
				t.Fatalf("guard query=%q does not use the restricted predicate",q.query)
			}
			if len(q.args)!=3 || q.args[0]!=int64(12) || q.args[1]!=int64(34) || q.args[2]!=int64(56) {
				t.Fatalf("predicate args=%v, want school/year/version 12/34/56",q.args)
			}
		})
	}
}


func TestPublishedEditWorkspaceOpenResponseDoesNotExposeChildVersionID(t *testing.T) {
	item := TimetablePublishedEditWorkspace{
		ID: "a1b2c3d4-e5f6-4789-9012-3456789abcde",
		SchoolID: 12,
		AcademicYearID: 34,
		SourceVersionID: 56,
		SourcePublicationID: 78,
		SourceLifecycleHeadEventID: 90,
		ContentRevision: 1,
		State: "editing",
	}
	encoded, err := json.Marshal(item)
	if err != nil { t.Fatalf("marshal workspace response: %v", err) }
	if strings.Contains(string(encoded), "child_version_id") {
		t.Fatalf("workspace open response leaked internal child version ID: %s", encoded)
	}
	if !strings.Contains(string(encoded), item.ID) || !strings.Contains(string(encoded), "source_version_id") {
		t.Fatalf("workspace open response omitted its opaque ID or source reference: %s", encoded)
	}
}


func TestWorkspaceScheduleAndSubstitutionGuardsInstalledPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var scheduleGuard, substitutionGuard bool
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pg_catalog.pg_trigger
			 WHERE tgrelid='public.timetable_publication_schedules'::regclass
			   AND tgname='trg_guard_timetable_workspace_publication_schedule'
			   AND tgenabled='O' AND NOT tgisinternal
		), EXISTS (
			SELECT 1 FROM pg_catalog.pg_trigger
			 WHERE tgrelid='public.staff_substitutions'::regclass
			   AND tgname='trg_guard_staff_substitution_workspace_target'
			   AND tgenabled='O' AND NOT tgisinternal
		)
	`).Scan(&scheduleGuard, &substitutionGuard); err != nil {
		t.Fatalf("inspect workspace operational guards: %v", err)
	}
	if !scheduleGuard || !substitutionGuard {
		t.Fatalf("workspace operational guards schedule=%t substitution=%t; both must be enabled", scheduleGuard, substitutionGuard)
	}
	var predicateBody string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT pg_catalog.pg_get_functiondef('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)'::regprocedure)
	`).Scan(&predicateBody); err != nil {
		t.Fatalf("read workspace-child predicate definition: %v", err)
	}
	if strings.Contains(predicateBody, "w.state") {
		t.Fatalf("workspace-child predicate must continue hiding closed and expired children: %s", predicateBody)
	}
}


func TestRejectTimetableWorkspaceSourcePreventsGenericWithdrawal(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		row timetableWorkspaceBoundaryRow
		wantBlocked bool
	}{
		{name:"active workspace locks source",row:timetableWorkspaceBoundaryRow{hidden:true},wantBlocked:true},
		{name:"source without workspace remains withdrawable",row:timetableWorkspaceBoundaryRow{hidden:false}},
		{name:"predicate error fails closed",row:timetableWorkspaceBoundaryRow{err:errors.New("database unavailable")},wantBlocked:true},
	}
	for _,tt:=range tests {
		t.Run(tt.name,func(t *testing.T){
			q:=&timetableWorkspaceBoundaryQueryer{row:tt.row}
			err:=rejectTimetableWorkspaceSource(ctx,q,12,34,56)
			if tt.wantBlocked {
				if err==nil { t.Fatal("source guard allowed an active/unknown workspace state") }
				if tt.row.hidden && !errors.Is(err,ErrTimetableRevisionBlocked) { t.Fatalf("active workspace error=%v, want revision blocked",err) }
				if tt.row.err!=nil && !strings.Contains(err.Error(),"database unavailable") { t.Fatalf("predicate error=%v, want wrapped database error",err) }
			} else if err!=nil { t.Fatalf("source guard error=%v, want nil",err) }
			if !strings.Contains(q.query,"has_active_timetable_published_edit_workspace_source") {
				t.Fatalf("source guard query=%q does not use the source predicate",q.query)
			}
		})
	}
}


func TestWorkspacePeriodMutationFunctionIsRestrictedAndRevisionFenced(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var exists, runtimeExecute, publisherExecute, runtimeTableRead bool
	var definition string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  to_regprocedure('public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)') IS NOT NULL,
		  has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)','EXECUTE'),
		  has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)','EXECUTE'),
		  has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT'),
		  pg_catalog.pg_get_functiondef('public.mutate_timetable_published_edit_workspace_period(bigint,bigint,uuid,bigint,text,bigint,bigint,integer,text,text,text,boolean)'::regprocedure)
	`).Scan(&exists,&runtimeExecute,&publisherExecute,&runtimeTableRead,&definition); err != nil {
		t.Fatalf("inspect workspace period mutation routine: %v", err)
	}
	if !exists || !runtimeExecute || publisherExecute || runtimeTableRead {
		t.Fatalf("workspace period mutation ACL: exists=%t runtime_execute=%t publisher_execute=%t runtime_table_read=%t",exists,runtimeExecute,publisherExecute,runtimeTableRead)
	}
	for _, required := range []string{"p_expected_revision","content_revision","expires_at","editor_principal_id","FOR UPDATE","school-schedule-write:"} {
		if !strings.Contains(definition,required) {
			t.Fatalf("workspace period mutation routine missing %q revision/ownership/serialization guard",required)
		}
	}
}


func TestWorkspaceConfigurationMutationFunctionIsRestrictedAndRevisionFenced(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var exists, runtimeExecute, publisherExecute, runtimeTableRead bool
	var definition string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  to_regprocedure('public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)') IS NOT NULL,
		  has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)','EXECUTE'),
		  has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)','EXECUTE'),
		  has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT'),
		  pg_catalog.pg_get_functiondef('public.mutate_timetable_published_edit_workspace_configuration(bigint,bigint,uuid,bigint,text,bigint,text,integer,smallint,text,bigint)'::regprocedure)
	`).Scan(&exists,&runtimeExecute,&publisherExecute,&runtimeTableRead,&definition); err != nil {
		t.Fatalf("inspect workspace configuration mutation routine: %v", err)
	}
	if !exists || !runtimeExecute || publisherExecute || runtimeTableRead {
		t.Fatalf("workspace configuration mutation ACL: exists=%t runtime_execute=%t publisher_execute=%t runtime_table_read=%t",exists,runtimeExecute,publisherExecute,runtimeTableRead)
	}
	for _, required := range []string{"p_expected_revision","content_revision","expires_at","editor_principal_id","FOR UPDATE","school-schedule-write:","weekday_mask","timetable_periods","weekday configuration cannot change while timetable allocations use its current timing set"} {
		if !strings.Contains(definition,required) {
			t.Fatalf("workspace configuration mutation routine missing %q ownership/revision/scope/dependency guard",required)
		}
	}
}

func TestWorkspaceMetadataMutationFunctionIsRestrictedAndRevisionFenced(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var exists, runtimeExecute, publisherExecute, runtimeWorkspaceRead, runtimeVersionUpdate bool
	var definition string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  to_regprocedure('public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)') IS NOT NULL,
		  has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)','EXECUTE'),
		  has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)','EXECUTE'),
		  has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT'),
		  has_table_privilege('school_runtime','public.timetable_versions','UPDATE'),
		  pg_catalog.pg_get_functiondef('public.mutate_timetable_published_edit_workspace_metadata(bigint,bigint,uuid,bigint,text,date,date)'::regprocedure)
	`).Scan(&exists,&runtimeExecute,&publisherExecute,&runtimeWorkspaceRead,&runtimeVersionUpdate,&definition); err != nil {
		t.Fatalf("inspect workspace metadata mutation boundary: %v", err)
	}
	if !exists || !runtimeExecute || publisherExecute || runtimeWorkspaceRead || runtimeVersionUpdate {
		t.Fatalf("workspace metadata mutation boundary exists=%t runtime_execute=%t publisher_execute=%t runtime_workspace_read=%t runtime_version_update=%t",
			exists,runtimeExecute,publisherExecute,runtimeWorkspaceRead,runtimeVersionUpdate)
	}
	for _, required := range []string{"content_revision","expires_at","editor_principal_id","start_date","end_date","auto_publish=false","school-schedule-write:"} {
		if !strings.Contains(strings.ToLower(definition),strings.ToLower(required)) {
			t.Fatalf("workspace metadata mutation definition missing %q",required)
		}
	}
}

func TestWorkspaceAllocationMutationFunctionIsRestrictedAndRevisionFenced(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var exists, runtimeExecute, publisherExecute, runtimeWorkspaceRead bool
	var runtimeEntryInsert, runtimeEntryUpdate, runtimeEntryDelete bool
	var definition string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  to_regprocedure('public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)') IS NOT NULL,
		  has_function_privilege('school_runtime','public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)','EXECUTE'),
		  has_function_privilege('school_timetable_publisher','public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)','EXECUTE'),
		  has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT'),
		  has_table_privilege('school_runtime','public.timetable_entries','INSERT'),
		  has_table_privilege('school_runtime','public.timetable_entries','UPDATE'),
		  has_table_privilege('school_runtime','public.timetable_entries','DELETE'),
		  pg_catalog.pg_get_functiondef('public.mutate_timetable_published_edit_workspace_allocation(bigint,bigint,uuid,bigint,text,bigint,bigint,bigint,bigint,bigint,bigint,smallint,text)'::regprocedure)
	`).Scan(&exists,&runtimeExecute,&publisherExecute,&runtimeWorkspaceRead,&runtimeEntryInsert,&runtimeEntryUpdate,&runtimeEntryDelete,&definition); err != nil {
		t.Fatalf("inspect workspace allocation mutation boundary: %v",err)
	}
	if !exists || !runtimeExecute || publisherExecute || runtimeWorkspaceRead || runtimeEntryInsert || runtimeEntryUpdate || runtimeEntryDelete {
		t.Fatalf("workspace allocation mutation ACL exists=%t runtime_execute=%t publisher_execute=%t workspace_read=%t entry_insert=%t entry_update=%t entry_delete=%t",
			exists,runtimeExecute,publisherExecute,runtimeWorkspaceRead,runtimeEntryInsert,runtimeEntryUpdate,runtimeEntryDelete)
	}
	for _,required:=range []string{"content_revision","expires_at","editor_principal_id","timetable_entries","teacher_subject_assignments","staff_substitutions","school-schedule-write:","day_state"} {
		if !strings.Contains(strings.ToLower(definition),strings.ToLower(required)) {
			t.Fatalf("workspace allocation mutation definition missing %q",required)
		}
	}
}

func TestWorkspaceApplyCompletionIsRestrictedAndRequiresLinkedLifecyclePair(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var exists, runtimeExecute, publisherExecute, runtimeWorkspaceRead bool
	var hasResultColumns bool
	var definition string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  to_regprocedure('public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)') IS NOT NULL,
		  has_function_privilege('school_runtime','public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)','EXECUTE'),
		  has_function_privilege('school_timetable_publisher','public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)','EXECUTE'),
		  has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT'),
		  (SELECT count(*)=3 FROM information_schema.columns
		    WHERE table_schema='public' AND table_name='timetable_published_edit_workspaces'
		      AND column_name IN ('applied_withdrawal_event_id','successor_publication_id','applied_effective_date')),
		  pg_catalog.pg_get_functiondef('public.complete_timetable_published_edit_workspace_apply(bigint,bigint,uuid,bigint,bigint,bigint,date)'::regprocedure)
	`).Scan(&exists,&runtimeExecute,&publisherExecute,&runtimeWorkspaceRead,&hasResultColumns,&definition); err != nil {
		t.Fatalf("inspect workspace Apply completion boundary: %v",err)
	}
	if !exists || !runtimeExecute || !publisherExecute || runtimeWorkspaceRead || !hasResultColumns {
		t.Fatalf("workspace Apply completion ACL exists=%t runtime_execute=%t publisher_execute=%t workspace_read=%t result_columns=%t",
			exists,runtimeExecute,publisherExecute,runtimeWorkspaceRead,hasResultColumns)
	}
	for _,required:=range []string{"state='applied'","content_revision","source_publication_id","child_version_id","event_type='withdrawn'","event_type='published'","predecessor_event_id","source_lifecycle_head_event_id","effective_school_date","source.status='draft'","child.status='published'"} {
		if !strings.Contains(strings.ToLower(definition),strings.ToLower(required)) {
			t.Fatalf("workspace Apply completion definition missing %q",required)
		}
	}
}

func TestWorkspaceApplyResultReaderIsActorBoundAndRestricted(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	var exists,runtimeExecute,publisherExecute,runtimeWorkspaceRead bool
	var definition string
	if err:=fixture.pool.QueryRow(fixture.ctx,`
		SELECT to_regprocedure('public.read_timetable_published_edit_workspace_apply_result(bigint,bigint,uuid,bigint)') IS NOT NULL,
		       has_function_privilege('school_runtime','public.read_timetable_published_edit_workspace_apply_result(bigint,bigint,uuid,bigint)','EXECUTE'),
		       has_function_privilege('school_timetable_publisher','public.read_timetable_published_edit_workspace_apply_result(bigint,bigint,uuid,bigint)','EXECUTE'),
		       has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT'),
		       pg_catalog.pg_get_functiondef('public.read_timetable_published_edit_workspace_apply_result(bigint,bigint,uuid,bigint)'::regprocedure)
	`).Scan(&exists,&runtimeExecute,&publisherExecute,&runtimeWorkspaceRead,&definition);err!=nil{t.Fatalf("inspect workspace Apply result reader: %v",err)}
	if !exists||!runtimeExecute||!publisherExecute||runtimeWorkspaceRead{t.Fatalf("Apply result reader boundary exists=%t runtime=%t publisher=%t direct_read=%t",exists,runtimeExecute,publisherExecute,runtimeWorkspaceRead)}
	for _,required:=range []string{"editor_principal_id","state='applied'","content_revision","successor_publication_id","applied_effective_date"}{
		if !strings.Contains(strings.ToLower(definition),strings.ToLower(required)){t.Fatalf("Apply result reader missing %q",required)}
	}
}

func TestAppliedWorkspaceChildIsReleasedFromNormalTimetableIsolation(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	var predicateDefinition,listDefinition string
	if err:=fixture.pool.QueryRow(fixture.ctx,`
		SELECT pg_catalog.pg_get_functiondef('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)'::regprocedure),
		       pg_catalog.pg_get_functiondef('public.list_timetable_versions(bigint,bigint)'::regprocedure)
	`).Scan(&predicateDefinition,&listDefinition);err!=nil{t.Fatalf("inspect applied workspace child release: %v",err)}
	for _,definition:=range []string{predicateDefinition,listDefinition}{
		if !strings.Contains(strings.ToLower(definition),"state <> 'applied'"){t.Fatal("applied workspace child is not released from isolation")}
	}
}

func TestWorkspaceApplyWithdrawalDefersSourceDraftTransition(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	const signature="public.withdraw_timetable_publication_for_workspace_apply(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint,uuid,bigint)"
	var exists,runtimeExecute,publisherExecute,publisherWorkspaceRead bool
	var definition string
	if err:=fixture.pool.QueryRow(fixture.ctx,`
		SELECT to_regprocedure($1) IS NOT NULL,
		       has_function_privilege('school_runtime',$1,'EXECUTE'),
		       has_function_privilege('school_timetable_publisher',$1,'EXECUTE'),
		       has_table_privilege('school_timetable_publisher','public.timetable_published_edit_workspaces','SELECT'),
		       pg_catalog.pg_get_functiondef($1::regprocedure)
	`,signature).Scan(&exists,&runtimeExecute,&publisherExecute,&publisherWorkspaceRead,&definition);err!=nil{
		t.Fatalf("inspect deferred workspace withdrawal boundary: %v",err)
	}
	if !exists||runtimeExecute||!publisherExecute||publisherWorkspaceRead{
		t.Fatalf("deferred withdrawal ACL exists=%t runtime=%t publisher=%t publisher_workspace_read=%t",exists,runtimeExecute,publisherExecute,publisherWorkspaceRead)
	}
	lower:=strings.ToLower(definition)
	for _,required:=range []string{"v_workspace.state<>'editing'","content_revision","source_version_id","source_publication_id","source_lifecycle_head_event_id","event_type","insert into public.timetable_publication_lifecycle_events","source_status_transition_deferred_until_successor_append","school-schedule-write:"}{
		if !strings.Contains(lower,strings.ToLower(required)){t.Fatalf("deferred withdrawal definition missing %q",required)}
	}
	if strings.Contains(lower,"update public.timetable_versions"){
		t.Fatal("workspace withdrawal must not transition the source before the successor publication append")
	}
}
