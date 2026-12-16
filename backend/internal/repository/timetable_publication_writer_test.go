package repository

import (
	"context"
	"errors"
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
