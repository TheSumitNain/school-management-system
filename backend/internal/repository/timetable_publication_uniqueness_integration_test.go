package repository

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestTimetablePublicationVersionCanBePublishedOnlyOncePostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var yearStart, yearEnd string
	if err := fixture.pool.QueryRow(fixture.ctx,`
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&yearStart,&yearEnd);err!=nil {
		t.Fatalf("load timetable version date range: %v",err)
	}
	version, err := NewAcademicRepository(fixture.pool).CreateTimetableVersion(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
			AcademicYearID: fixture.academicYearID,
			ScopeType:      "school_default",
			DayScopeType:   "all_week",
			WeekdayMask:    127,
			Priority:       0,
			Name:           "Single-publication invariant",
			StartDate:      &yearStart,
			EndDate:        &yearEnd,
		},
	)
	if err != nil {
		t.Fatalf("create timetable version: %v", err)
	}

	var firstPublicationID int64
	err = fixture.pool.QueryRow(fixture.ctx, `
		INSERT INTO public.timetable_publications
			(school_id, academic_year_id, scope_type, section_id,
			 day_scope_type, weekday_mask, priority, timetable_version_id,
			 effective_from, supersedes_publication_id,
			 published_by_principal_id, reason)
		VALUES ($1,$2,'school_default',NULL,'all_week',127,0,$3,
		        $5::date,NULL,$4,'Integration test initial publication')
		RETURNING id`,
		fixture.schoolID, fixture.academicYearID, version.ID, fixture.adminPrincipalID, yearStart,
	).Scan(&firstPublicationID)
	if err != nil {
		t.Fatalf("insert first publication row: %v", err)
	}

	if _,err:=fixture.pool.Exec(fixture.ctx,`
		INSERT INTO public.timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`,firstPublicationID,fixture.schoolID,yearStart);err!=nil {
		t.Fatalf("insert first publication global lineage: %v",err)
	}

	// A successor row is otherwise valid (same chain, later effective date).
	// The V128 unique index must reject reuse of the immutable version itself.
	var duplicatePublicationID int64
	err = fixture.pool.QueryRow(fixture.ctx, `
		INSERT INTO public.timetable_publications
			(school_id, academic_year_id, scope_type, section_id,
			 day_scope_type, weekday_mask, priority, timetable_version_id,
			 effective_from, supersedes_publication_id,
			 published_by_principal_id, reason)
		VALUES ($1,$2,'school_default',NULL,'all_week',127,0,$3,
		        $6::date + 1,$4,$5,'Integration test duplicate version publication')
		RETURNING id`,
		fixture.schoolID, fixture.academicYearID, version.ID,
		firstPublicationID, fixture.adminPrincipalID, yearStart,
	).Scan(&duplicatePublicationID)
	if err == nil {
		t.Fatalf("second publication unexpectedly reused immutable timetable version; inserted id=%d", duplicatePublicationID)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" ||
		pgErr.ConstraintName != "ux_timetable_publications_version_once" {
		t.Fatalf("duplicate version publication error=%v; want unique violation from ux_timetable_publications_version_once", err)
	}

	var publicationCount int
	if err := fixture.pool.QueryRow(fixture.ctx,
		"SELECT count(*) FROM public.timetable_publications WHERE timetable_version_id=$1",
		version.ID,
	).Scan(&publicationCount); err != nil {
		t.Fatalf("count publication rows after rejected duplicate: %v", err)
	}
	if publicationCount != 1 {
		t.Fatalf("publication rows for version=%d, want exactly one after rejected duplicate", publicationCount)
	}
}
