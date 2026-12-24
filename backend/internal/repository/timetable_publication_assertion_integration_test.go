package repository

import (
	"bytes"
	"context"
	"errors"
	"net"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TestTimetablePublisherLoginCanOnlyInvokePublicationWrapperPostgresIntegration
// connects with the dedicated publisher login, not the privileged fixture pool.
// It proves the wrapper EXECUTE path and the internal verifier denial at runtime.
func TestTimetablePublisherLoginCanOnlyInvokePublicationWrapperPostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	user := strings.TrimSpace(os.Getenv("TIMETABLE_PUBLISHER_DB_USER"))
	password := os.Getenv("TIMETABLE_PUBLISHER_DB_PASSWORD")
	if user == "" || password == "" {
		t.Skip("set TIMETABLE_PUBLISHER_DB_USER and TIMETABLE_PUBLISHER_DB_PASSWORD for publisher-login proof")
	}
	if user != "school_timetable_publisher" {
		t.Fatalf("unsafe publisher test identity %q", user)
	}
	databaseName := envOrDefault("DB_NAME", "school_management_test")
	if databaseName != "school_management_test" {
		t.Fatalf("unsafe publisher test database %q; expected school_management_test", databaseName)
	}
	connectionURL := &url.URL{
		Scheme: "postgres",
		User: url.UserPassword(user, password),
		Host: net.JoinHostPort(envOrDefault("DB_HOST", "127.0.0.1"), envOrDefault("DB_PORT", "5432")),
		Path: "/" + databaseName,
	}
	query := connectionURL.Query()
	query.Set("sslmode", envOrDefault("DB_SSLMODE", "disable"))
	connectionURL.RawQuery = query.Encode()

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, connectionURL.String())
	if err != nil {
		t.Fatalf("connect using dedicated publisher identity: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping dedicated publisher database: %v", err)
	}

	var sessionUser, currentUser string
	if err := pool.QueryRow(ctx, "SELECT session_user,current_user").Scan(&sessionUser, &currentUser); err != nil {
		t.Fatalf("inspect publisher connection identity: %v", err)
	}
	if sessionUser != user || currentUser != user {
		t.Fatalf("publisher identity mismatch: session_user=%q current_user=%q expected=%q", sessionUser, currentUser, user)
	}

	// Invalid assertion input must reach the SECURITY DEFINER wrapper and fail
	// in its assertion verifier, rather than failing with permission denied.
	_, err = pool.Exec(ctx, `
		SELECT * FROM public.publish_timetable_version_with_lifecycle(
			0::bigint,0::bigint,0::bigint,0::bigint,NULL::date,NULL::text,
			NULL::bigint,NULL::text,NULL::bytea,NULL::bytea,NULL::timestamptz,NULL::bytea
		)
	`)
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "PZ001" {
		t.Fatalf("publisher wrapper invocation error=%v, want assertion rejection SQLSTATE PZ001 (not permission denied)", err)
	}

	// Direct access to the legacy writer is revoked so publication cannot
	// bypass the lifecycle event append.
	_, err = pool.Exec(ctx, `
		SELECT * FROM public.publish_timetable_version(
			NULL::bigint,NULL::bigint,NULL::bigint,NULL::bigint,NULL::date,NULL::text,
			NULL::bigint,NULL::text,NULL::bytea,NULL::bytea,NULL::timestamptz,NULL::bytea
		)
	`)
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("direct legacy publish writer invocation error=%v, want permission denied SQLSTATE 42501", err)
	}

	// The publisher must not bypass the wrapper by calling the internal
	// assertion/nonce-consumption helper directly.
	_, err = pool.Exec(ctx, `
		SELECT public.consume_timetable_publication_assertion(
			NULL::text,NULL::bytea,NULL::bytea,NULL::timestamptz,NULL::bytea,
			NULL::bigint,NULL::bigint,NULL::bigint,NULL::bigint,NULL::date,NULL::text,NULL::bigint
		)
	`)

	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("direct assertion-helper invocation error=%v, want permission denied SQLSTATE 42501", err)
	}

	// The withdrawal verifier is also an internal helper. Only the future
	// SECURITY DEFINER withdrawal wrapper may invoke it; publisher login must
	// not be able to consume withdrawal nonces directly.
	_, err = pool.Exec(ctx, `
		SELECT public.consume_timetable_publication_withdrawal_assertion(
			NULL::text,NULL::bytea,NULL::bytea,NULL::timestamptz,NULL::bytea,
			NULL::bigint,NULL::bigint,NULL::bigint,NULL::bigint,NULL::date,NULL::text,NULL::bigint
		)
	`)

	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("direct withdrawal assertion-helper invocation error=%v, want permission denied SQLSTATE 42501", err)
	}

	// The publisher may only inspect a lease through the narrow owner-controlled
	// assertion function; it must not read or mutate the schedule table itself.
	var leaseValid bool
	if err := pool.QueryRow(ctx, `
		SELECT public.assert_timetable_publication_schedule_lease(
			9223372036854775807,'00000000-0000-0000-0000-000000000001'::uuid,1,1
		)
	`).Scan(&leaseValid); err != nil {
		t.Fatalf("publisher could not invoke schedule lease assertion boundary: %v", err)
	}
	if leaseValid {
		t.Fatal("nonexistent schedule lease was reported as valid")
	}

	_, err = pool.Exec(ctx, `
		SELECT public.cancel_timetable_publication_schedules_for_withdrawal(1,1,1)
	`)
	if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
		t.Fatalf("direct withdrawal schedule cancellation invocation error=%v, want permission denied SQLSTATE 42501", err)
	}
}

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

	// Accept assertions comfortably inside both freshness boundaries. Keep
	// a margin from the exact edge because statement_timestamp() is evaluated
	// by PostgreSQL after the Go timestamp is created.
	recent := newAssertion(timetablePublicationIntegrationKeyID)
	recent.IssuedAt = time.Now().UTC().Add(-110 * time.Second).Truncate(time.Second)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, recent, timetablePublicationIntegrationKey); err != nil {
		t.Fatalf("recent assertion inside the two-minute window rejected: %v", err)
	}

	nearFuture := newAssertion(timetablePublicationIntegrationKeyID)
	nearFuture.IssuedAt = time.Now().UTC().Add(20 * time.Second).Truncate(time.Second)
	if err := consumeTimetablePublicationAssertionForTest(t, fixture, nearFuture, timetablePublicationIntegrationKey); err != nil {
		t.Fatalf("slightly future assertion inside the 30-second skew allowance rejected: %v", err)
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


func TestV131PublicationKeyRotationWindowIsBoundedToSevenDaysPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	_ = newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)

	assertCheckViolation := func(name string, err error) {
		t.Helper()
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
			t.Fatalf("%s error=%v, want SQLSTATE 23514", name, err)
		}
	}

	eightDayKey := bytes.Repeat([]byte{0x51}, timetablePublicationAssertionKeyMinBytes)
	_, err := fixture.pool.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_signing_keys
			(key_id,key_fingerprint,signing_enabled,verify_until)
		VALUES ('integration-eight-day-key',public.digest($1,'sha256'),FALSE,
		        statement_timestamp()+INTERVAL '8 days')
	`, eightDayKey)
	assertCheckViolation("initial eight-day overlap", err)

	previousKey := bytes.Repeat([]byte{0x52}, timetablePublicationAssertionKeyMinBytes)
	if _, err := fixture.pool.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_signing_keys
			(key_id,key_fingerprint,signing_enabled,verify_until)
		VALUES ('integration-seven-day-key',public.digest($1,'sha256'),FALSE,
		        statement_timestamp()+INTERVAL '7 days')
	`, previousKey); err != nil {
		t.Fatalf("register previous key with exactly seven-day overlap: %v", err)
	}

	_, err = fixture.pool.Exec(fixture.ctx, `
		UPDATE public.timetable_publication_signing_keys
		   SET verify_until=verify_started_at+INTERVAL '8 days'
		 WHERE key_id='integration-seven-day-key'
	`)
	assertCheckViolation("extension beyond seven-day overlap", err)

	_, err = fixture.pool.Exec(fixture.ctx, `
		UPDATE public.timetable_publication_signing_keys
		   SET signing_enabled=TRUE,verify_until=NULL
		 WHERE key_id='integration-seven-day-key'
	`)
	assertCheckViolation("reactivation of verify-only key", err)

	if _, err := fixture.pool.Exec(fixture.ctx, `
		UPDATE public.timetable_publication_signing_keys
		   SET verify_until=statement_timestamp()-INTERVAL '1 second'
		 WHERE key_id='integration-seven-day-key'
	`); err != nil {
		t.Fatalf("allow emergency early retirement of previous key: %v", err)
	}
}


func TestV139PublicationAssertionRejectsTamperedSignatureAtEveryComparedRegionPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	_ = newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)

	for _, byteIndex := range []int{0, 15, 31} {
		nonce, err := NewTimetablePublicationAssertionNonce()
		if err != nil {
			t.Fatalf("generate nonce for signature byte %d: %v", byteIndex, err)
		}
		assertion := TimetablePublicationAssertion{
			KeyID:              timetablePublicationIntegrationKeyID,
			ActorPrincipalID:   fixture.adminPrincipalID,
			SchoolID:           fixture.schoolID,
			AcademicYearID:     fixture.academicYearID,
			TimetableVersionID: 1,
			EffectiveFrom:      "2027-04-01",
			Reason:             "tampered signature integration",
			IssuedAt:           time.Now().UTC().Truncate(time.Second),
			Nonce:              nonce,
		}
		_, signature, err := SignTimetablePublicationAssertion(assertion, timetablePublicationIntegrationKey)
		if err != nil {
			t.Fatalf("sign assertion for byte %d: %v", byteIndex, err)
		}
		signature[byteIndex] ^= 0xff

		_, err = fixture.pool.Exec(fixture.ctx, `
			SELECT public.consume_timetable_publication_assertion(
				$1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12
			)
		`,
			assertion.KeyID, timetablePublicationIntegrationKey, signature,
			assertion.IssuedAt, assertion.Nonce[:], assertion.ActorPrincipalID,
			assertion.SchoolID, assertion.AcademicYearID, assertion.TimetableVersionID,
			assertion.EffectiveFrom, assertion.Reason, assertion.ExpectedPredecessorID,
		)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "PZ001" {
			t.Fatalf("tampered signature byte %d error=%v, want SQLSTATE PZ001", byteIndex, err)
		}
	}
}

func TestV130PublicationAssertionNonceConsumptionRollsBackWithTransaction(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	_ = newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	nonce, err := NewTimetablePublicationAssertionNonce()
	if err != nil {
		t.Fatalf("generate assertion nonce: %v", err)
	}
	assertion := TimetablePublicationAssertion{
		KeyID: timetablePublicationIntegrationKeyID,
		ActorPrincipalID: fixture.adminPrincipalID,
		SchoolID: fixture.schoolID,
		AcademicYearID: fixture.academicYearID,
		TimetableVersionID: 1,
		EffectiveFrom: "2027-04-01",
		Reason: "nonce rollback integration",
		IssuedAt: time.Now().UTC().Truncate(time.Second),
		Nonce: nonce,
	}
	_, signature, err := SignTimetablePublicationAssertion(assertion, timetablePublicationIntegrationKey)
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}

	tx, err := fixture.pool.BeginTx(fixture.ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin assertion transaction: %v", err)
	}
	if _, err := tx.Exec(fixture.ctx, `
		SELECT public.consume_timetable_publication_assertion(
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12
		)
	`,
		assertion.KeyID, timetablePublicationIntegrationKey, signature,
		assertion.IssuedAt, assertion.Nonce[:], assertion.ActorPrincipalID,
		assertion.SchoolID, assertion.AcademicYearID, assertion.TimetableVersionID,
		assertion.EffectiveFrom, assertion.Reason, assertion.ExpectedPredecessorID,
	); err != nil {
		_ = tx.Rollback(fixture.ctx)
		t.Fatalf("consume assertion nonce inside transaction: %v", err)
	}
	if err := tx.Rollback(fixture.ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		t.Fatalf("rollback assertion transaction: %v", err)
	}

	var count int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT COUNT(*) FROM public.timetable_publication_assertion_nonces WHERE nonce=$1
	`, nonce[:]).Scan(&count); err != nil {
		t.Fatalf("check rolled-back nonce: %v", err)
	}
	if count != 0 {
		t.Fatalf("rolled-back assertion nonce remains in ledger: count=%d", count)
	}
}


func TestV130PublicationAssertionConcurrentReplayAllowsExactlyOneConsumerPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	_ = newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)

	nonce, err := NewTimetablePublicationAssertionNonce()
	if err != nil {
		t.Fatalf("generate assertion nonce: %v", err)
	}
	assertion := TimetablePublicationAssertion{
		KeyID: timetablePublicationIntegrationKeyID,
		ActorPrincipalID: fixture.adminPrincipalID,
		SchoolID: fixture.schoolID,
		AcademicYearID: fixture.academicYearID,
		TimetableVersionID: 1,
		EffectiveFrom: "2027-04-01",
		Reason: "concurrent replay integration",
		IssuedAt: time.Now().UTC().Truncate(time.Second),
		Nonce: nonce,
	}
	_, signature, err := SignTimetablePublicationAssertion(assertion, timetablePublicationIntegrationKey)
	if err != nil {
		t.Fatalf("sign assertion: %v", err)
	}

	const callers = 2
	start := make(chan struct{})
	results := make(chan error, callers)
	var ready sync.WaitGroup
	ready.Add(callers)
	for i := 0; i < callers; i++ {
		go func() {
			ready.Done()
			<-start
			_, execErr := fixture.pool.Exec(fixture.ctx, `
				SELECT public.consume_timetable_publication_assertion(
					$1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11,$12
				)
			`,
				assertion.KeyID, timetablePublicationIntegrationKey, signature,
				assertion.IssuedAt, assertion.Nonce[:], assertion.ActorPrincipalID,
				assertion.SchoolID, assertion.AcademicYearID, assertion.TimetableVersionID,
				assertion.EffectiveFrom, assertion.Reason, assertion.ExpectedPredecessorID,
			)
			results <- execErr
		}()
	}
	ready.Wait()
	close(start)

	successes, replayRejections := 0, 0
	for i := 0; i < callers; i++ {
		err := <-results
		if err == nil {
			successes++
			continue
		}
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "PZ001" {
			t.Fatalf("concurrent assertion consumer error=%v, want success or SQLSTATE PZ001", err)
		}
		replayRejections++
	}
	if successes != 1 || replayRejections != 1 {
		t.Fatalf("concurrent nonce consumption: successes=%d replay_rejections=%d, want 1 each", successes, replayRejections)
	}

	var count int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT COUNT(*) FROM public.timetable_publication_assertion_nonces WHERE nonce=$1
	`, nonce[:]).Scan(&count); err != nil {
		t.Fatalf("count consumed nonce: %v", err)
	}
	if count != 1 {
		t.Fatalf("concurrent nonce ledger rows=%d, want exactly 1", count)
	}
}
