package repository

import "testing"

func TestResolvePublishedTimetableForDatePostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)

	var yearStart, yearEndInclusive, yearEndExclusive string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT to_char(starts_on, 'YYYY-MM-DD'),
		       to_char(ends_on, 'YYYY-MM-DD'),
		       to_char(ends_on + 1, 'YYYY-MM-DD')
		FROM public.academic_years
		WHERE id = $1 AND school_id = $2
	`, fixture.academicYearID, fixture.schoolID).Scan(&yearStart, &yearEndInclusive, &yearEndExclusive); err != nil {
		t.Fatalf("load academic-year bounds: %v", err)
	}

	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Resolver integration",
		StartDate: &yearStart,
		EndDate: &yearStart,
	})
	if err != nil {
		t.Fatalf("create timetable version: %v", err)
	}
	var classID, sectionID int64
	tx, err := fixture.pool.Begin(fixture.ctx)
	if err != nil {
		t.Fatalf("begin publication fixture transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(fixture.ctx) }()
	if err := lockAcademicScheduleWrite(fixture.ctx, tx, fixture.schoolID); err != nil {
		t.Fatalf("lock timetable writer prefix: %v", err)
	}
	if err := tx.QueryRow(fixture.ctx, `
		INSERT INTO public.classes (school_id, name)
		VALUES ($1, 'Resolver integration class')
		RETURNING id
	`, fixture.schoolID).Scan(&classID); err != nil {
		t.Fatalf("create class for resolver: %v", err)
	}
	if err := tx.QueryRow(fixture.ctx, `
		INSERT INTO public.sections (school_id, academic_year_id, class_id, name)
		VALUES ($1, $2, $3, 'A')
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create section for resolver: %v", err)
	}
	var publicationID int64
	if err := tx.QueryRow(fixture.ctx, `
		INSERT INTO public.timetable_publications (
			school_id, academic_year_id, scope_type, section_id,
			day_scope_type, weekday_mask, priority, timetable_version_id,
			effective_from, supersedes_publication_id, published_by_principal_id, reason
		) VALUES ($1, $2, 'school_default', NULL, 'all_week', 127, 0, $3, $4, NULL, $5, 'resolver integration')
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, version.ID, yearStart, fixture.adminPrincipalID).Scan(&publicationID); err != nil {
		t.Fatalf("insert publication fixture: %v", err)
	}
	if _, err := tx.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`, publicationID, fixture.schoolID, yearStart); err != nil {
		t.Fatalf("insert global publication lineage fixture: %v", err)
	}
	if err:=appendTimetablePublicationLifecycleFixture(fixture.ctx,tx,fixture.schoolID,publicationID);err!=nil {
		t.Fatalf("append resolver publication lifecycle event: %v",err)
	}
	if _, err := tx.Exec(fixture.ctx, `
		UPDATE public.timetable_versions
		SET status = 'published', updated_by_principal_id = $2, updated_at = statement_timestamp()
		WHERE id = $1 AND school_id = $3 AND status = 'draft'
	`, version.ID, fixture.adminPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("mark fixture version published: %v", err)
	}
	if err := tx.Commit(fixture.ctx); err != nil {
		t.Fatalf("commit publication fixture: %v", err)
	}

	selected, err := repo.ResolvePublishedTimetableForDate(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, sectionID, yearStart,
	)
	if err != nil {
		t.Fatalf("resolve published timetable: %v", err)
	}
	if selected == nil || selected.ID != publicationID || selected.TimetableVersionID != version.ID {
		t.Fatalf("resolved publication = %+v, want publication %d for version %d", selected, publicationID, version.ID)
	}
	var dayAfterConfiguredEnd string
	if err := fixture.pool.QueryRow(fixture.ctx, "SELECT to_char($1::date + 1, 'YYYY-MM-DD')", yearStart).Scan(&dayAfterConfiguredEnd); err != nil {
		t.Fatalf("calculate date after configured end: %v", err)
	}
	expired, err := repo.ResolvePublishedTimetableForDate(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, sectionID, dayAfterConfiguredEnd,
	)
	if err != nil { t.Fatalf("resolve date after configured end: %v", err) }
	if expired != nil { t.Fatalf("expired timetable must not resolve or fall back: %+v", expired) }
	if _, err := repo.ResolvePublishedTimetableForDate(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, sectionID+1000000, yearStart,
	); err != ErrTimetableNotFound {
		t.Fatalf("out-of-scope section error = %v, want ErrTimetableNotFound", err)
	}

	draft, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 1,
		Name: "Unpublished ledger guard",
		StartDate: &yearStart,
		EndDate: &yearEndInclusive,
	})
	if err != nil {
		t.Fatalf("create draft for unpublished-ledger guard: %v", err)
	}
	draftTx, err := fixture.pool.Begin(fixture.ctx)
	if err != nil {
		t.Fatalf("begin unpublished-ledger fixture: %v", err)
	}
	defer func() { _ = draftTx.Rollback(fixture.ctx) }()
	if err := lockAcademicScheduleWrite(fixture.ctx, draftTx, fixture.schoolID); err != nil {
		t.Fatalf("lock unpublished-ledger fixture: %v", err)
	}
	if _, err := draftTx.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publications (
			school_id, academic_year_id, scope_type, section_id,
			day_scope_type, weekday_mask, priority, timetable_version_id,
			effective_from, supersedes_publication_id, published_by_principal_id, reason
		) VALUES ($1, $2, 'school_default', NULL, 'all_week', 127, 1, $3, $4::date, $5, $6, 'unpublished guard')
	`, fixture.schoolID, fixture.academicYearID, draft.ID, dayAfterConfiguredEnd, publicationID, fixture.adminPrincipalID); err != nil {
		t.Fatalf("insert unpublished ledger fixture: %v", err)
	}
	if _,err:=draftTx.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
		SELECT id,$2,$3,$4::date FROM public.timetable_publications
		 WHERE timetable_version_id=$1 AND school_id=$2
	`,draft.ID,fixture.schoolID,publicationID,dayAfterConfiguredEnd);err!=nil {
		t.Fatalf("insert successor lineage for unpublished fixture: %v",err)
	}
	if err := draftTx.Commit(fixture.ctx); err != nil {
		t.Fatalf("commit unpublished-ledger fixture: %v", err)
	}
	if _, err := repo.ResolvePublishedTimetableForDate(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, sectionID, yearStart,
	); err == nil {
		t.Fatal("resolver accepted a ledger containing an unpublished version")
	}

	if yearEndExclusive <= yearStart {
		t.Fatalf("invalid academic-year boundaries: [%s,%s)", yearStart, yearEndExclusive)
	}
}
