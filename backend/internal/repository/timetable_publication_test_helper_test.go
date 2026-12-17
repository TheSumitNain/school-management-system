package repository

import (
	"bytes"
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const timetablePublicationIntegrationKeyID = "integration-timetable-publisher-2026"

var timetablePublicationIntegrationKey = bytes.Repeat([]byte{0x6d}, timetablePublicationAssertionKeyMinBytes)

// newTimetablePublicationIntegrationRepository provisions a deterministic key
// fingerprint only inside the disposable PostgreSQL integration database.
// Production key material is never created or stored by application code.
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
	return NewAcademicRepositoryWithPublicationSecurity(
		pool, pool, timetablePublicationIntegrationKeyID, timetablePublicationIntegrationKey,
	)
}
