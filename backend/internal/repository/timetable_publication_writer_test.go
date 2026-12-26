package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type timetablePublisherBoundaryDB struct {
	beginCalls int
}

func (db *timetablePublisherBoundaryDB) Begin(context.Context) (pgx.Tx, error) {
	db.beginCalls++
	return nil, errors.New("unexpected transaction begin")
}

func (*timetablePublisherBoundaryDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, errors.New("unexpected Exec")
}

func (*timetablePublisherBoundaryDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query")
}

func (*timetablePublisherBoundaryDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func TestPublishTimetableVersionFailsClosedWithoutPublisherDatabase(t *testing.T) {
	runtimeDB := &timetablePublisherBoundaryDB{}
	repo := NewAcademicRepositoryWithPublicationDB(runtimeDB, nil)

	_, err := repo.PublishTimetableVersion(
		context.Background(),
		11,
		22,
		33,
		PublishTimetableVersionInput{
			EffectiveFrom: "2026-12-21",
			Reason:        "publisher boundary regression",
		},
	)
	if !errors.Is(err, ErrTimetablePublisherUnavailable) {
		t.Fatalf("PublishTimetableVersion error = %v, want %v", err, ErrTimetablePublisherUnavailable)
	}
	if runtimeDB.beginCalls != 0 {
		t.Fatalf("runtime database Begin called %d times; publication must never fall back to runtime identity", runtimeDB.beginCalls)
	}
}

func TestNewAcademicRepositoryDoesNotConfigurePublisherDatabase(t *testing.T) {
	runtimeDB := &timetablePublisherBoundaryDB{}
	repo := NewAcademicRepository(runtimeDB)

	if repo.db != runtimeDB {
		t.Fatal("runtime database was not retained")
	}
	if repo.publicationDB != nil {
		t.Fatal("runtime database must not implicitly become the timetable publisher")
	}
}

func TestTimetablePublicationAuthorizationSQLStateHasDedicatedMapping(t *testing.T) {
	err := timetablePublicationWriteError(fmt.Errorf("append timetable publication: %w", &pgconn.PgError{
		Code: "PZ001", Message: "sensitive verifier detail",
	}))
	if !errors.Is(err, ErrTimetablePublicationAuthorization) {
		t.Fatalf("PZ001 mapped to %v, want ErrTimetablePublicationAuthorization", err)
	}
	if errors.Is(err, ErrTimetablePublicationConflict) || errors.Is(err, ErrInvalidTimetableInput) {
		t.Fatalf("PZ001 must not be mapped as conflict or invalid input: %v", err)
	}
	if strings.Contains(err.Error(), "sensitive verifier detail") {
		t.Fatalf("repository error leaked database verifier detail: %v", err)
	}
}

func TestTimetablePublicationWithdrawalStaleStateMapsToConflict(t *testing.T) {
	for _, code := range []string{"40001", "55000"} {
		err := timetablePublicationWithdrawalWriteError(fmt.Errorf("withdraw timetable publication: %w", &pgconn.PgError{
			Code: code, Message: "only a currently Published timetable can be moved to Draft",
		}))
		if !errors.Is(err, ErrTimetablePublicationConflict) {
			t.Errorf("SQLSTATE %s mapped to %v, want ErrTimetablePublicationConflict", code, err)
		}
	}
}

func TestTimetablePublicationUnrelatedSQLStatesKeepExistingMappings(t *testing.T) {
	tests := []struct {
		name string
		err error
		want error
	}{
		{name: "serialization", err: &pgconn.PgError{Code: "40001"}, want: ErrTimetablePublicationConflict},
		{name: "known chain unique", err: &pgconn.PgError{Code: "23505", ConstraintName: "ux_timetable_publications_successor"}, want: ErrTimetablePublicationConflict},
		{name: "ordinary validation", err: &pgconn.PgError{Code: "23514"}, want: ErrInvalidTimetableInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := timetablePublicationWriteError(tt.err); !errors.Is(got, tt.want) {
				t.Fatalf("mapping = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTimetablePublicationAuthorizationMappingDoesNotCaptureOrdinaryPermissionErrors(t *testing.T) {
	err := timetablePublicationWriteError(&pgconn.PgError{Code: "42501", Message: "permission denied"})
	if errors.Is(err, ErrTimetablePublicationAuthorization) {
		t.Fatalf("ordinary PostgreSQL permission failure was misclassified as assertion rejection: %v", err)
	}
	if err == nil {
		t.Fatal("ordinary permission failure was swallowed")
	}
}

func TestTimetablePublicationUnknownUniqueConstraintKeepsExistingMapping(t *testing.T) {
	err := timetablePublicationWriteError(&pgconn.PgError{
		Code: "23505", ConstraintName: "unrelated_unique_constraint",
	})
	if !errors.Is(err, ErrTimetableConflict) {
		t.Fatalf("unrelated unique violation mapped to %v, want existing ErrTimetableConflict", err)
	}
	if errors.Is(err, ErrTimetablePublicationAuthorization) {
		t.Fatalf("unrelated unique violation was misclassified as assertion rejection: %v", err)
	}
}

func TestPublishTimetableVersionFailsClosedWithoutSigningKey(t *testing.T) {
	publisherDB := &timetablePublisherBoundaryDB{}
	repo := NewAcademicRepositoryWithPublicationSecurity(
		publisherDB,
		publisherDB,
		"pub-2026-01",
		nil,
	)

	_, err := repo.PublishTimetableVersion(
		context.Background(),
		11,
		22,
		33,
		PublishTimetableVersionInput{
			EffectiveFrom: "2026-12-21",
			Reason:        "missing signing key must fail closed",
		},
	)
	if !errors.Is(err, ErrTimetablePublisherUnavailable) {
		t.Fatalf("PublishTimetableVersion error = %v, want %v", err, ErrTimetablePublisherUnavailable)
	}
	if publisherDB.beginCalls != 0 {
		t.Fatalf("publisher database Begin called %d times without a signing key", publisherDB.beginCalls)
	}
}

func TestNewAcademicRepositoryWithPublicationSecurityCopiesSigningKey(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	repo := NewAcademicRepositoryWithPublicationSecurity(nil, nil, "pub-2026-01", key)
	key[0] ^= 0xff
	if repo.publicationSigningKey[0] == key[0] {
		t.Fatal("repository retained caller-owned mutable signing key bytes")
	}
	if repo.publicationKeyID != "pub-2026-01" {
		t.Fatalf("publication key ID = %q", repo.publicationKeyID)
	}
}



func TestTimetablePublicationScheduleLeaseContext(t *testing.T) {
	ctx := context.Background()
	if _, ok := timetablePublicationScheduleLeaseFromContext(ctx); ok {
		t.Fatal("ordinary manual publication context unexpectedly contains a worker lease")
	}

	ctx = withTimetablePublicationScheduleLease(ctx, 41, "a1b2c3d4-e5f6-4789-9012-3456789abcde")
	lease, ok := timetablePublicationScheduleLeaseFromContext(ctx)
	if !ok {
		t.Fatal("worker publication context lost its schedule lease")
	}
	if lease.ScheduleID != 41 || lease.LeaseToken != "a1b2c3d4-e5f6-4789-9012-3456789abcde" {
		t.Fatalf("lease context = %+v, want schedule 41 and original lease token", lease)
	}
}


func TestTimetablePublicationConfiguredDateRangeIsInclusive(t *testing.T) {
	start, end := "2026-12-01", "2026-12-31"
	for _, date := range []string{"2026-12-01", "2026-12-15", "2026-12-31"} {
		if err := validateTimetablePublicationConfiguredDateRange(&start, &end, date); err != nil {
			t.Errorf("effective date %s should be accepted inside inclusive range: %v", date, err)
		}
	}
	for _, date := range []string{"2026-11-30", "2027-01-01"} {
		if err := validateTimetablePublicationConfiguredDateRange(&start, &end, date); !errors.Is(err, ErrTimetablePublicationDateOutsideConfiguredRange) {
			t.Errorf("effective date %s error=%v, want outside-configured-range", date, err)
		}
	}
	if err := validateTimetablePublicationConfiguredDateRange(nil, &end, "2026-12-15"); !errors.Is(err, ErrTimetablePublicationDateOutsideConfiguredRange) {
		t.Errorf("legacy timetable without configured start date error=%v, want outside-configured-range", err)
	}
}
