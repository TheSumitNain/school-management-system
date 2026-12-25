package repository

import (
	"bytes"
	"context"
	"net"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const timetablePublicationIntegrationKeyID = "integration-timetable-publisher-2026"

var timetablePublicationIntegrationKey = bytes.Repeat([]byte{0x6d}, timetablePublicationAssertionKeyMinBytes)


func timetableTestStringPointer(value string) *string { return &value }

func appendTimetablePublicationLifecycleFixture(ctx context.Context, tx pgx.Tx, schoolID, publicationID int64) error {
	var effectiveDate, reason string
	var actorID int64
	var predecessorPublicationID *int64
	if err := tx.QueryRow(ctx, `
		SELECT to_char(publication.effective_from,'YYYY-MM-DD'),
		       publication.published_by_principal_id,
		       publication.reason,
		       lineage.predecessor_publication_id
		  FROM public.timetable_publications publication
		  JOIN public.timetable_publication_school_lineage lineage
		    ON lineage.school_id=publication.school_id
		   AND lineage.publication_id=publication.id
		 WHERE publication.school_id=$1 AND publication.id=$2
	`, schoolID, publicationID).Scan(&effectiveDate,&actorID,&reason,&predecessorPublicationID); err != nil {
		return err
	}
	var predecessorEventID any
	if predecessorPublicationID != nil {
		var eventID int64
		if err := tx.QueryRow(ctx, `
			SELECT id FROM public.timetable_publication_lifecycle_events
			 WHERE school_id=$1 AND publication_id=$2 AND event_type='published'
		`, schoolID,*predecessorPublicationID).Scan(&eventID); err != nil {
			return err
		}
		predecessorEventID=eventID
	}
	_,err:=tx.Exec(ctx, `
		INSERT INTO public.timetable_publication_lifecycle_events(
			school_id,event_type,publication_id,predecessor_event_id,
			effective_school_date,actor_principal_id,reason,recorded_at,provenance
		)
		VALUES($1,'published',$2,$3,$4::date,$5,btrim($6),statement_timestamp(),'migration_backfill')
	`,schoolID,publicationID,predecessorEventID,effectiveDate,actorID,reason)
	return err
}

// newTimetablePublicationIntegrationRepository provisions a deterministic key
// fingerprint only inside the disposable PostgreSQL integration database.
// Production key material is never created or stored by application code.
// When the CI publisher credentials are present, publication writes use the
// actual restricted publisher login while ordinary reads retain the fixture pool.
func newTimetablePublicationIntegrationRepository(t *testing.T, ctx context.Context, pool *pgxpool.Pool) *AcademicRepository {
	t.Helper()
	_, err := pool.Exec(ctx, `
		INSERT INTO public.timetable_publication_signing_keys
			(key_id,key_fingerprint,signing_enabled,verify_until)
		VALUES ($1,public.digest($2,'sha256'),TRUE,NULL)
		ON CONFLICT (key_id) DO UPDATE
		   SET key_fingerprint=EXCLUDED.key_fingerprint,
		       signing_enabled=TRUE,
		       verify_until=NULL
	`, timetablePublicationIntegrationKeyID, timetablePublicationIntegrationKey)
	if err != nil {
		t.Fatalf("provision disposable timetable publication signing-key fingerprint: %v", err)
	}

	publisherPool := pool
	publisherUser := strings.TrimSpace(os.Getenv("TIMETABLE_PUBLISHER_DB_USER"))
	publisherPassword := os.Getenv("TIMETABLE_PUBLISHER_DB_PASSWORD")
	if publisherUser != "" || publisherPassword != "" {
		if publisherUser != "school_timetable_publisher" || publisherPassword == "" {
			t.Fatal("publisher integration credentials must identify the dedicated school_timetable_publisher login")
		}
		databaseName := envOrDefault("DB_NAME", "school_management_test")
		if databaseName != "school_management_test" {
			t.Fatalf("unsafe publisher integration database %q; expected school_management_test", databaseName)
		}
		connectionURL := &url.URL{
			Scheme: "postgres",
			User: url.UserPassword(publisherUser, publisherPassword),
			Host: net.JoinHostPort(envOrDefault("DB_HOST", "127.0.0.1"), envOrDefault("DB_PORT", "5432")),
			Path: "/" + databaseName,
		}
		query := connectionURL.Query()
		query.Set("sslmode", envOrDefault("DB_SSLMODE", "disable"))
		connectionURL.RawQuery = query.Encode()
		publisherPool, err = pgxpool.New(ctx, connectionURL.String())
		if err != nil {
			t.Fatalf("connect publication integration pool using dedicated publisher login: %v", err)
		}
		t.Cleanup(publisherPool.Close)
		if err := publisherPool.Ping(ctx); err != nil {
			t.Fatalf("ping dedicated publisher integration pool: %v", err)
		}
	}
	return NewAcademicRepositoryWithPublicationSecurity(
		pool, publisherPool, timetablePublicationIntegrationKeyID, timetablePublicationIntegrationKey,
	)
}
