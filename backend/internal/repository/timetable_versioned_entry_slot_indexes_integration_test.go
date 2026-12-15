package repository

import (
	"context"
	"testing"
	"time"
)

func TestTimetableVersionedEntrySlotIndexesPreserveLegacyAndIsolateVersionsPostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	expected := map[string]string{
		"ux_timetable_entries_section_slot":         "timetable_version_id IS NULL",
		"ux_timetable_entries_teacher_slot":         "timetable_version_id IS NULL",
		"ux_timetable_entries_version_section_slot": "timetable_version_id IS NOT NULL",
		"ux_timetable_entries_version_teacher_slot": "timetable_version_id IS NOT NULL",
	}
	for name, predicate := range expected {
		var unique, valid bool
		var actualPredicate string
		var definition string
		err := pool.QueryRow(ctx, `
			SELECT i.indisunique, i.indisvalid,
			       pg_catalog.pg_get_expr(i.indpred,i.indrelid),
			       pg_catalog.pg_get_indexdef(i.indexrelid)
			  FROM pg_catalog.pg_index i
			  JOIN pg_catalog.pg_class idx ON idx.oid=i.indexrelid
			  JOIN pg_catalog.pg_namespace n ON n.oid=idx.relnamespace
			 WHERE n.nspname='public' AND idx.relname=$1`, name,
		).Scan(&unique,&valid,&actualPredicate,&definition)
		if err != nil {
			t.Fatalf("load %s: %v",name,err)
		}
		if !unique || !valid || actualPredicate != predicate {
			t.Fatalf("%s unique=%v valid=%v predicate=%q; want unique valid index predicate %q",name,unique,valid,actualPredicate,predicate)
		}
		if name == "ux_timetable_entries_version_section_slot" && !containsAll(definition, []string{"timetable_version_id","section_id","day_of_week","period_id"}) {
			t.Fatalf("%s has unexpected key definition: %s",name,definition)
		}
		if name == "ux_timetable_entries_version_teacher_slot" && !containsAll(definition, []string{"timetable_version_id","teacher_principal_id","day_of_week","period_id"}) {
			t.Fatalf("%s has unexpected key definition: %s",name,definition)
		}
	}
}
