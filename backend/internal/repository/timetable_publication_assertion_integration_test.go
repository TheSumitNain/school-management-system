package repository

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

func consumeTimetablePublicationAssertionForTest(t *testing.T, fixture *staffLeaveIntegrationFixture, assertion TimetablePublicationAssertion, key []byte) error {
	t.Helper()
	_, signature, err := SignTimetablePublicationAssertion(assertion, key)
	if err != nil {
		t.Fatalf("sign integration assertion: %v", err)
	}
	_, err = fixture.pool.Exec(fixture.ctx, `
		SELECT public.consume_timetable_publication_assertion(
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12
		)
	`,
		assertion.KeyID, key, signature, assertion.IssuedAt, assertion.Nonce[:],
		assertion.ActorPrincipalID, assertion.SchoolID, assertion.AcademicYearID,
		assertion.TimetableVersionID, assertion.EffectiveFrom, assertion.Reason,
		assertion.ExpectedPredecessorID,
	)
	return err
}

func TestV130PublicationAssertionEnforcesSignatureFreshnessReplayAndRotationPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	_ = newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)

	newAssertion := func(keyID string) TimetablePublicationAssertion {
		nonce, err := NewTimetablePublicationAssertionNonce()
		if err != nil {
			t.Fatalf("generate assertion nonce: %v", err)
		}
		return TimetablePublicationAssertion{
			KeyID: keyID,
			ActorPrincipalID: fixture.adminPrincipalID,
			SchoolID: fixture.schoolID,
			AcademicYearID: fixture.academicYearID,
			TimetableVersionID: 1,
			EffectiveFrom: "2027-04-01",
			Reason: "V130 assertion integration",
			IssuedAt: time.Now().UTC().Truncate(time.Second),
			Nonce: nonce,
		}
	}
	assertSQLState := func(name string, err error, want string) {
		t.Helper()
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != want {
			t.Fatalf("%s error=%v, want SQLSTATE %s", name, err, want)
		}
	}

	active := newAssertion(timetablePublicationIntegrationKeyID)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, active, timetablePublicationIntegrationKey); err != nil {
		t.Fatalf("valid active-key assertion rejected: %v", err)
	}
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, active, timetablePublicationIntegrationKey); err == nil {
		t.Fatal("replayed assertion nonce was accepted")
	} else {
		assertSQLState("replayed nonce", err, "PZ001")
	}

	stale := newAssertion(timetablePublicationIntegrationKeyID)
	stale.IssuedAt = time.Now().UTC().Add(-3 * time.Minute).Truncate(time.Second)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, stale, timetablePublicationIntegrationKey); err == nil {
		t.Fatal("assertion older than the two-minute freshness window was accepted")
	} else {
		assertSQLState("stale assertion", err, "PZ001")
	}

	future := newAssertion(timetablePublicationIntegrationKeyID)
	future.IssuedAt = time.Now().UTC().Add(31 * time.Second).Truncate(time.Second)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, future, timetablePublicationIntegrationKey); err == nil {
		t.Fatal("assertion beyond the 30-second future-skew allowance was accepted")
	} else {
		assertSQLState("future assertion", err, "PZ001")
	}

	tampered := newAssertion(timetablePublicationIntegrationKeyID)
	wrongKey := bytes.Repeat([]byte{0x2a}, timetablePublicationAssertionKeyMinBytes)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, tampered, wrongKey); err == nil {
		t.Fatal("assertion signed with a key that does not match the trusted fingerprint was accepted")
	} else {
		assertSQLState("untrusted signing key", err, "PZ001")
	}

	previousKey := bytes.Repeat([]byte{0x3c}, timetablePublicationAssertionKeyMinBytes)
	const previousKeyID = "integration-timetable-publisher-previous"
	if _, err := fixture.pool.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_signing_keys
			(key_id,key_fingerprint,signing_enabled,verify_until)
		VALUES ($1,public.digest($2,'sha256'),FALSE,statement_timestamp()+INTERVAL '7 days')
	`, previousKeyID, previousKey); err != nil {
		t.Fatalf("register verify-only previous key fingerprint: %v", err)
	}
	previous := newAssertion(previousKeyID)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, previous, previousKey); err != nil {
		t.Fatalf("valid previous key during rotation overlap rejected: %v", err)
	}

	if _, err := fixture.pool.Exec(fixture.ctx, `
		UPDATE public.timetable_publication_signing_keys
		   SET verify_until=statement_timestamp()-INTERVAL '1 second'
		 WHERE key_id=$1
	`, previousKeyID); err != nil {
		t.Fatalf("expire previous key verification window: %v", err)
	}
	expired := newAssertion(previousKeyID)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, expired, previousKey); err == nil {
		t.Fatal("expired verify-only key was accepted")
	} else {
		assertSQLState("expired previous key", err, "PZ001")
	}
}
