package repository

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"strconv"
	"time"
)

// TimetablePublicationWithdrawalAssertion is deliberately distinct from the
// publish assertion: a publish signature can never authorize a withdrawal.
// Its canonical payload is mirrored by the V169 SQL verifier.
type TimetablePublicationWithdrawalAssertion struct {
	KeyID                    string
	ActorPrincipalID         int64
	SchoolID                 int64
	TimetableVersionID       int64
	PublicationID            int64
	ExpectedLifecycleHeadID  *int64
	EffectiveSchoolDate      string
	Reason                   string
	IssuedAt                 time.Time
	Nonce                    [32]byte
}

func (a TimetablePublicationWithdrawalAssertion) CanonicalBytes() ([]byte, error) {
	if !validTimetablePublicationAssertionKeyID(a.KeyID) ||
		a.ActorPrincipalID <= 0 || a.SchoolID <= 0 ||
		a.TimetableVersionID <= 0 || a.PublicationID <= 0 ||
		a.IssuedAt.IsZero() || a.IssuedAt.UTC().Unix() <= 0 || a.IssuedAt.Nanosecond() != 0 ||
		a.Nonce == ([32]byte{}) {
		return nil, ErrInvalidTimetablePublicationAssertion
	}
	effectiveDate, err := parseTimetablePublicationDate(a.EffectiveSchoolDate)
	if err != nil || effectiveDate.Year() < 1 {
		return nil, ErrInvalidTimetablePublicationAssertion
	}
	reason, err := normalizeTimetablePublicationReason(a.Reason)
	if err != nil {
		return nil, err
	}

	head := "-1:"
	if a.ExpectedLifecycleHeadID != nil {
		if *a.ExpectedLifecycleHeadID <= 0 {
			return nil, ErrInvalidTimetablePublicationAssertion
		}
		head = assertionField(strconv.FormatInt(*a.ExpectedLifecycleHeadID, 10))
	}
	fields := []string{
		"SMS-TIMETABLE-WITHDRAW-AUTH-V1",
		a.KeyID,
		"withdraw_timetable_publication",
		"timetable.manage",
		strconv.FormatInt(a.ActorPrincipalID, 10),
		strconv.FormatInt(a.SchoolID, 10),
		strconv.FormatInt(a.TimetableVersionID, 10),
		strconv.FormatInt(a.PublicationID, 10),
		a.EffectiveSchoolDate,
		reason,
	}
	payload := make([]byte, 0, 256+len(reason))
	for _, field := range fields {
		payload = append(payload, assertionField(field)...)
	}
	payload = append(payload, []byte(head)...)
	payload = append(payload, assertionField(strconv.FormatInt(a.IssuedAt.UTC().Unix(), 10))...)
	payload = append(payload, assertionField(fmt.Sprintf("%x", a.Nonce[:]))...)
	return payload, nil
}

// SignTimetablePublicationWithdrawalAssertion uses the active publisher key
// but a withdrawal-only domain separator and operation name.
func SignTimetablePublicationWithdrawalAssertion(a TimetablePublicationWithdrawalAssertion, key []byte) ([]byte, []byte, error) {
	if len(key) < timetablePublicationAssertionKeyMinBytes {
		return nil, nil, fmt.Errorf("%w: signing key must contain at least %d bytes", ErrInvalidTimetablePublicationAssertion, timetablePublicationAssertionKeyMinBytes)
	}
	payload, err := a.CanonicalBytes()
	if err != nil {
		return nil, nil, err
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(payload)
	return payload, mac.Sum(nil), nil
}
