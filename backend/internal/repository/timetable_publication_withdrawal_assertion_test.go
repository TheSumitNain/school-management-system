package repository

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func validTimetablePublicationWithdrawalAssertion() TimetablePublicationWithdrawalAssertion {
	var nonce [32]byte
	for i := range nonce { nonce[i] = byte(255-i) }
	return TimetablePublicationWithdrawalAssertion{
		KeyID: "key-2026-01", ActorPrincipalID: 17, SchoolID: 3,
		TimetableVersionID: 41, PublicationID: 92,
		EffectiveSchoolDate: "2027-04-01", Reason: "  timetable changed  ",
		IssuedAt: time.Unix(1798761600, 0).UTC(), Nonce: nonce,
	}
}

func TestTimetablePublicationWithdrawalAssertionCanonicalBytesGoldenVector(t *testing.T) {
	a := validTimetablePublicationWithdrawalAssertion()
	payload, err := a.CanonicalBytes()
	if err != nil {
		t.Fatalf("CanonicalBytes: %v", err)
	}
	const want = "30:SMS-TIMETABLE-WITHDRAW-AUTH-V111:key-2026-0130:withdraw_timetable_publication16:timetable.manage2:171:32:412:9210:2027-04-0117:timetable changed-1:10:179876160064:fffefdfcfbfaf9f8f7f6f5f4f3f2f1f0efeeedecebeae9e8e7e6e5e4e3e2e1e0"
	if string(payload) != want {
		t.Fatalf("canonical payload mismatch:\n got: %s\nwant: %s", payload, want)
	}
}

func TestTimetablePublicationWithdrawalAssertionHasSeparateDomain(t *testing.T) {
	a := validTimetablePublicationWithdrawalAssertion()
	payload, err := a.CanonicalBytes()
	if err != nil { t.Fatalf("CanonicalBytes: %v", err) }
	for _, field := range []string{
		"SMS-TIMETABLE-WITHDRAW-AUTH-V1", "withdraw_timetable_publication",
		"timetable.manage", "17", "3", "41", "92", "2027-04-01",
		"timetable changed",
	} {
		if !bytes.Contains(payload, []byte(assertionField(field))) {
			t.Errorf("withdrawal payload does not bind %q: %q", field, payload)
		}
	}
	publishPayload, _, err := SignTimetablePublicationAssertion(validTimetablePublicationAssertion(), bytes.Repeat([]byte{0x5a}, 32))
	if err != nil { t.Fatalf("publish signer: %v", err) }
	if bytes.Equal(payload, publishPayload) {
		t.Fatal("withdrawal assertion shares the publication domain")
	}
}

func TestTimetablePublicationWithdrawalAssertionBindsLifecycleHeadAndNonce(t *testing.T) {
	a := validTimetablePublicationWithdrawalAssertion()
	base, err := a.CanonicalBytes()
	if err != nil { t.Fatal(err) }
	head := int64(88)
	a.ExpectedLifecycleHeadID = &head
	withHead, err := a.CanonicalBytes()
	if err != nil { t.Fatal(err) }
	if bytes.Equal(base, withHead) { t.Fatal("lifecycle head was not bound") }
	a.Nonce[0] ^= 0xff
	withNonce, err := a.CanonicalBytes()
	if err != nil { t.Fatal(err) }
	if bytes.Equal(withHead, withNonce) { t.Fatal("nonce was not bound") }
}

func TestSignTimetablePublicationWithdrawalAssertion(t *testing.T) {
	key := bytes.Repeat([]byte{0x5a}, timetablePublicationAssertionKeyMinBytes)
	payload, signature, err := SignTimetablePublicationWithdrawalAssertion(validTimetablePublicationWithdrawalAssertion(), key)
	if err != nil { t.Fatalf("sign: %v", err) }
	if !VerifyTimetablePublicationAssertion(payload, signature, key) {
		t.Fatal("valid withdrawal signature did not verify")
	}
	if VerifyTimetablePublicationAssertion(payload, signature, bytes.Repeat([]byte{0x33}, len(key))) {
		t.Fatal("withdrawal signature verified with another key")
	}
	if _, _, err := SignTimetablePublicationWithdrawalAssertion(validTimetablePublicationWithdrawalAssertion(), key[:31]); err == nil {
		t.Fatal("accepted signing key shorter than 256 bits")
	}
}

func TestTimetablePublicationWithdrawalAssertionRejectsInvalidInputs(t *testing.T) {
	cases := []struct {
		name string
		mutate func(*TimetablePublicationWithdrawalAssertion)
	}{
		{"missing publication", func(a *TimetablePublicationWithdrawalAssertion) { a.PublicationID = 0 }},
		{"missing version", func(a *TimetablePublicationWithdrawalAssertion) { a.TimetableVersionID = 0 }},
		{"invalid school date", func(a *TimetablePublicationWithdrawalAssertion) { a.EffectiveSchoolDate = "2027-4-1" }},
		{"year zero", func(a *TimetablePublicationWithdrawalAssertion) { a.EffectiveSchoolDate = "0000-01-01" }},
		{"empty reason", func(a *TimetablePublicationWithdrawalAssertion) { a.Reason = "   " }},
		{"oversized reason", func(a *TimetablePublicationWithdrawalAssertion) { a.Reason = strings.Repeat("x", 501) }},
		{"invalid key id", func(a *TimetablePublicationWithdrawalAssertion) { a.KeyID = "bad key" }},
		{"zero nonce", func(a *TimetablePublicationWithdrawalAssertion) { a.Nonce = [32]byte{} }},
		{"zero timestamp", func(a *TimetablePublicationWithdrawalAssertion) { a.IssuedAt = time.Time{} }},
		{"fractional timestamp", func(a *TimetablePublicationWithdrawalAssertion) { a.IssuedAt = a.IssuedAt.Add(500 * time.Millisecond) }},
		{"invalid lifecycle head", func(a *TimetablePublicationWithdrawalAssertion) { zero := int64(0); a.ExpectedLifecycleHeadID = &zero }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := validTimetablePublicationWithdrawalAssertion()
			tc.mutate(&a)
			if _, err := a.CanonicalBytes(); err == nil { t.Fatal("accepted invalid withdrawal assertion") }
		})
	}
}

func TestTimetablePublicationWithdrawalAssertionUsesUTF8ByteLength(t *testing.T) {
	a := validTimetablePublicationWithdrawalAssertion()
	a.Reason = "é"
	payload, err := a.CanonicalBytes()
	if err != nil { t.Fatal(err) }
	if !bytes.Contains(payload, []byte("2:é")) { t.Fatalf("expected UTF-8 byte length: %q", payload) }
}
