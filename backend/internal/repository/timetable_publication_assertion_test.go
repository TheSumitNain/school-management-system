package repository

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func validTimetablePublicationAssertion() TimetablePublicationAssertion {
	var nonce [32]byte
	for i := range nonce {
		nonce[i] = byte(i + 1)
	}
	return TimetablePublicationAssertion{
		KeyID: "key-2026-01",
		ActorPrincipalID: 17,
		SchoolID: 3,
		AcademicYearID: 9,
		TimetableVersionID: 41,
		EffectiveFrom: "2027-04-01",
		Reason: "  approved timetable  ",
		IssuedAt: time.Unix(1798761600, 987654321).In(time.FixedZone("test", 5*60*60+30*60)),
		Nonce: nonce,
	}
}

func TestTimetablePublicationAssertionCanonicalBytes(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	payload, err := assertion.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes returned error: %v", err)
	}
	expectedFields := []string{
		"SMS-TIMETABLE-PUBLISH-AUTH-V1",
		"key-2026-01",
		"publish_timetable_version",
		"timetable.manage",
		"17",
		"3",
		"9",
		"41",
		"2027-04-01",
		"approved timetable",
	}
	var expected strings.Builder
	for _, field := range expectedFields {
		expected.WriteString(assertionField(field))
	}
	expected.WriteString("-1:")
	expected.WriteString(assertionField("1798761600"))
	expected.WriteString(assertionField("0102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f20"))
	if !bytes.Equal(payload, []byte(expected.String())) {
		t.Fatalf("canonical payload mismatch\n got: %q\nwant: %q", payload, expected.String())
	}
}

func TestTimetablePublicationAssertionBindsEveryVariableField(t *testing.T) {
	base := validTimetablePublicationAssertion()
	basePayload, err := base.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes returned error: %v", err)
	}

	predecessor := int64(88)
	cases := []struct {
		name   string
		mutate func(*TimetablePublicationAssertion)
	}{
		{"key ID", func(a *TimetablePublicationAssertion) { a.KeyID = "key-2026-02" }},
		{"actor principal", func(a *TimetablePublicationAssertion) { a.ActorPrincipalID++ }},
		{"school", func(a *TimetablePublicationAssertion) { a.SchoolID++ }},
		{"academic year", func(a *TimetablePublicationAssertion) { a.AcademicYearID++ }},
		{"timetable version", func(a *TimetablePublicationAssertion) { a.TimetableVersionID++ }},
		{"effective date", func(a *TimetablePublicationAssertion) { a.EffectiveFrom = "2027-04-02" }},
		{"reason", func(a *TimetablePublicationAssertion) { a.Reason = "  different reason  " }},
		{"predecessor", func(a *TimetablePublicationAssertion) { a.ExpectedPredecessorID = &predecessor }},
		{"issued-at second", func(a *TimetablePublicationAssertion) { a.IssuedAt = a.IssuedAt.Add(time.Second) }},
		{"nonce", func(a *TimetablePublicationAssertion) { a.Nonce[0] ^= 0xff }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			changed := base
			tc.mutate(&changed)
			changedPayload, err := changed.CanonicalBytes()
			if err != nil {
				t.Fatalf("CanonicalBytes returned error: %v", err)
			}
			if bytes.Equal(basePayload, changedPayload) {
				t.Fatalf("changing %s did not change the canonical payload", tc.name)
			}
		})
	}
}

func TestTimetablePublicationAssertionUsesUTF8ByteLengthsAndRejectsNUL(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	assertion.Reason = "é"
	payload, err := assertion.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes returned error: %v", err)
	}
	if !bytes.Contains(payload, []byte("2:é")) {
		t.Fatalf("expected UTF-8 octet length 2 for é: %q", payload)
	}
	if bytes.Contains(payload, []byte("1:é")) {
		t.Fatalf("encoded UTF-8 character count instead of byte count: %q", payload)
	}
	assertion.Reason = "bad\x00reason"
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted a NUL byte that PostgreSQL text cannot represent")
	}
}

func TestTimetablePublicationReasonMatchesV129UTF8ByteBoundary(t *testing.T) {
	accepted, err := normalizeTimetablePublicationReason(strings.Repeat("é", 250))
	if err != nil || len([]byte(accepted)) != 500 {
		t.Fatalf("accepted 500-byte UTF-8 reason incorrectly: bytes=%d err=%v", len([]byte(accepted)), err)
	}
	if _, err := normalizeTimetablePublicationReason(strings.Repeat("é", 251)); err == nil {
		t.Fatal("accepted 502-byte UTF-8 reason")
	}
	if got, err := normalizeTimetablePublicationReason("  approved  "); err != nil || got != "approved" {
		t.Fatalf("ASCII-space normalization mismatch: got=%q err=%v", got, err)
	}
	if got, err := normalizeTimetablePublicationReason("\u00a0"); err != nil || got != "\u00a0" {
		t.Fatalf("normalization diverged from PostgreSQL btrim for non-ASCII whitespace: got=%q err=%v", got, err)
	}
	if _, err := normalizeTimetablePublicationReason("   "); err == nil {
		t.Fatal("accepted an empty reason after PostgreSQL-compatible trimming")
	}
	if _, err := normalizeTimetablePublicationReason("bad\x00reason"); err == nil {
		t.Fatal("accepted NUL in PostgreSQL text reason")
	}
}

func TestTimetablePublicationAssertionSignsAndVerifies(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	key := bytes.Repeat([]byte{0x5a}, timetablePublicationAssertionKeyMinBytes)
	payload, signature, err := SignTimetablePublicationAssertion(assertion, key)
	if err != nil {
		t.Fatalf("SignTimetablePublicationAssertion returned error: %v", err)
	}
	if !VerifyTimetablePublicationAssertion(payload, signature, key) {
		t.Fatal("valid assertion signature did not verify")
	}
	tampered := append([]byte(nil), payload...)
	tampered[len(tampered)-1] ^= 1
	if VerifyTimetablePublicationAssertion(tampered, signature, key) {
		t.Fatal("tampered assertion payload verified")
	}
	if VerifyTimetablePublicationAssertion(payload, signature, bytes.Repeat([]byte{0x33}, len(key))) {
		t.Fatal("assertion verified with a different key")
	}
}

func TestTimetablePublicationAssertionEncodesPredecessorAndRejectsInvalidInput(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	predecessor := int64(88)
	assertion.ExpectedPredecessorID = &predecessor
	payload, err := assertion.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes returned error: %v", err)
	}
	if !bytes.Contains(payload, []byte(assertionField("88"))) || bytes.Contains(payload, []byte("-1:")) {
		t.Fatalf("expected explicit non-null predecessor encoding: %q", payload)
	}

	assertion.ExpectedPredecessorID = nil
	assertion.EffectiveFrom = "2027-4-1"
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted non-canonical effective date")
	}
	assertion = validTimetablePublicationAssertion()
	zero := int64(0)
	assertion.ExpectedPredecessorID = &zero
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted non-positive predecessor")
	}
	assertion = validTimetablePublicationAssertion()
	assertion.Reason = strings.Repeat("r", 501)
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted reason longer than V129 limit")
	}
	assertion = validTimetablePublicationAssertion()
	assertion.KeyID = " key-2026-01 "
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted a key ID with non-canonical surrounding whitespace")
	}
}

func TestNewTimetablePublicationAssertionNonce(t *testing.T) {
	first, err := NewTimetablePublicationAssertionNonce()
	if err != nil {
		t.Fatalf("NewTimetablePublicationAssertionNonce returned error: %v", err)
	}
	second, err := NewTimetablePublicationAssertionNonce()
	if err != nil {
		t.Fatalf("NewTimetablePublicationAssertionNonce returned error: %v", err)
	}
	if first == ([32]byte{}) || second == ([32]byte{}) {
		t.Fatal("nonce generator returned an all-zero nonce")
	}
	if first == second {
		t.Fatal("nonce generator reused a nonce")
	}
}

func TestTimetablePublicationAssertionRejectsInvalidUTF8AndMissingEntropy(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	assertion.Reason = string([]byte{0xff, 0xfe})
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted an invalid UTF-8 reason")
	}

	assertion = validTimetablePublicationAssertion()
	assertion.IssuedAt = time.Time{}
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted a zero issuance timestamp")
	}

	assertion = validTimetablePublicationAssertion()
	assertion.Nonce = [32]byte{}
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted an all-zero nonce")
	}

	assertion = validTimetablePublicationAssertion()
	assertion.IssuedAt = time.Unix(-1, 0).UTC()
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted a pre-epoch issuance timestamp")
	}
}

func TestVerifyTimetablePublicationAssertionRejectsInvalidKeyAndSignatureLengths(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	key := bytes.Repeat([]byte{0x5a}, timetablePublicationAssertionKeyMinBytes)
	payload, signature, err := SignTimetablePublicationAssertion(assertion, key)
	if err != nil {
		t.Fatalf("SignTimetablePublicationAssertion returned error: %v", err)
	}
	if len(signature) != 32 {
		t.Fatalf("HMAC-SHA-256 signature length = %d, want 32", len(signature))
	}

	if VerifyTimetablePublicationAssertion(payload, signature, key[:timetablePublicationAssertionKeyMinBytes-1]) {
		t.Fatal("verified assertion with a key shorter than 256 bits")
	}
	for _, size := range []int{0, 31, 33} {
		malformed := make([]byte, size)
		if VerifyTimetablePublicationAssertion(payload, malformed, key) {
			t.Errorf("verified assertion with signature length %d", size)
		}
	}
}

func TestSignTimetablePublicationAssertionRejectsShortKey(t *testing.T) {
	_, _, err := SignTimetablePublicationAssertion(validTimetablePublicationAssertion(), []byte("short"))
	if err == nil {
		t.Fatal("accepted a signing key shorter than 256 bits")
	}
}

func TestTimetablePublicationAssertionLengthPrefixPreservesDelimiterAndMultilineText(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	assertion.Reason = "  first:line\nदूसरी पंक्ति  "

	payload, err := assertion.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes returned error: %v", err)
	}
	normalizedReason := "first:line\nदूसरी पंक्ति"
	encodedReason := assertionField(normalizedReason)
	if !bytes.Contains(payload, []byte(encodedReason)) {
		t.Fatalf("canonical payload did not preserve the exact length-prefixed reason: %q", payload)
	}

	predecessor := int64(88)
	withPredecessor := assertion
	withPredecessor.ExpectedPredecessorID = &predecessor
	withPredecessorPayload, err := withPredecessor.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes with predecessor returned error: %v", err)
	}
	if bytes.Equal(payload, withPredecessorPayload) {
		t.Fatal("NULL predecessor and positive predecessor produced identical canonical payloads")
	}
}

func TestTimetablePublicationAssertionRejectsPostgreSQLYearZeroDate(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	assertion.EffectiveFrom = "0000-01-01"
	if _, err := assertion.CanonicalBytes(); err == nil {
		t.Fatal("accepted year zero, which PostgreSQL DATE cannot represent")
	}
}

func TestTimetablePublicationAssertionIssuedAtUsesUTCUnixSecondPrecision(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	payload, err := assertion.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes returned error: %v", err)
	}

	// The assertion contract binds an instant at Unix-second precision, not
	// the caller's local timezone representation or sub-second clock jitter.
	sameInstant := assertion
	sameInstant.IssuedAt = assertion.IssuedAt.UTC()
	sameInstantPayload, err := sameInstant.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes for UTC instant returned error: %v", err)
	}
	if !bytes.Equal(payload, sameInstantPayload) {
		t.Fatalf("timezone representation changed canonical payload: got %q want %q", sameInstantPayload, payload)
	}

	sameSecond := assertion
	sameSecond.IssuedAt = assertion.IssuedAt.Add(-100 * time.Millisecond)
	if sameSecond.IssuedAt.Unix() != assertion.IssuedAt.Unix() {
		t.Fatal("same-second test fixture crossed a Unix-second boundary")
	}
	sameSecondPayload, err := sameSecond.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes for same Unix second returned error: %v", err)
	}
	if !bytes.Equal(payload, sameSecondPayload) {
		t.Fatalf("sub-second precision changed canonical payload: got %q want %q", sameSecondPayload, payload)
	}

	nextSecond := assertion
	nextSecond.IssuedAt = assertion.IssuedAt.Add(time.Second)
	nextSecondPayload, err := nextSecond.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes for next Unix second returned error: %v", err)
	}
	if bytes.Equal(payload, nextSecondPayload) {
		t.Fatal("different Unix seconds produced the same canonical payload")
	}
}

func TestTimetablePublicationAssertionKeyIDUsesCanonicalASCIIAllowlist(t *testing.T) {
	assertion := validTimetablePublicationAssertion()
	assertion.KeyID = strings.Repeat("K", 64)
	if _, err := assertion.CanonicalBytes(); err != nil {
		t.Fatalf("accepted maximum-length canonical key ID: %v", err)
	}

	for _, invalid := range []string{
		strings.Repeat("K", 65),
		"key/2026",
		"key id",
		"clé-2026",
	} {
		assertion := validTimetablePublicationAssertion()
		assertion.KeyID = invalid
		if _, err := assertion.CanonicalBytes(); err == nil {
			t.Errorf("accepted invalid key ID %q", invalid)
		}
	}
}
