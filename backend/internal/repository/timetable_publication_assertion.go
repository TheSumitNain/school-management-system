package repository

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	timetablePublicationAssertionFormat = "SMS-TIMETABLE-PUBLISH-AUTH-V1"
	timetablePublicationAssertionOperation = "publish_timetable_version"
	timetablePublicationAssertionPermission = "timetable.manage"
	timetablePublicationAssertionKeyMinBytes = 32
)

var ErrInvalidTimetablePublicationAssertion = errors.New("invalid timetable publication authorization assertion")

// TimetablePublicationAssertion binds one live, authorized publication attempt
// to the exact arguments that will be passed to V129. Nonce must be 32 random
// bytes generated for this attempt; IssuedAt is serialized at Unix-second
// precision. The canonical representation is length-prefixed UTF-8 fields,
// making embedded delimiters unambiguous and reproducible in PostgreSQL.
type TimetablePublicationAssertion struct {
	KeyID                   string
	ActorPrincipalID        int64
	SchoolID                int64
	AcademicYearID          int64
	TimetableVersionID      int64
	EffectiveFrom           string
	Reason                  string
	ExpectedPredecessorID   *int64
	IssuedAt                time.Time
	Nonce                   [32]byte
}

// normalizeTimetablePublicationReason matches PostgreSQL btrim(text)'s
// default ASCII-space trimming and V129's 1–500 UTF-8-byte text contract.
func normalizeTimetablePublicationReason(reason string) (string, error) {
	normalized := strings.Trim(reason, " ")
	if normalized == "" || len([]byte(normalized)) > 500 ||
		!utf8.ValidString(normalized) || strings.ContainsRune(normalized, '\x00') {
		return "", ErrInvalidTimetablePublicationAssertion
	}
	return normalized, nil
}

// CanonicalBytes returns the byte-exact payload contract shared with the
// PostgreSQL verifier: each field is encoded as decimal UTF-8 byte length,
// colon, then field bytes. A nullable predecessor uses the unique -1: marker.
func (a TimetablePublicationAssertion) CanonicalBytes() ([]byte, error) {
	if !validTimetablePublicationAssertionKeyID(a.KeyID) ||
		a.ActorPrincipalID <= 0 || a.SchoolID <= 0 ||
		a.AcademicYearID <= 0 || a.TimetableVersionID <= 0 ||
		a.IssuedAt.IsZero() || a.IssuedAt.UTC().Unix() <= 0 || a.Nonce == ([32]byte{}) {
		return nil, ErrInvalidTimetablePublicationAssertion
	}
	effectiveDate, err := time.Parse("2006-01-02", a.EffectiveFrom)
	// PostgreSQL DATE has no year zero; reject it here so the signed domain
	// cannot contain a date that PostgreSQL cannot represent identically.
	if err != nil || effectiveDate.Year() < 1 || effectiveDate.Format("2006-01-02") != a.EffectiveFrom {
		return nil, ErrInvalidTimetablePublicationAssertion
	}
	reason, err := normalizeTimetablePublicationReason(a.Reason)
	if err != nil {
		return nil, err
	}

	predecessor := "-1:"
	if a.ExpectedPredecessorID != nil {
		if *a.ExpectedPredecessorID <= 0 {
			return nil, ErrInvalidTimetablePublicationAssertion
		}
		predecessor = assertionField(strconv.FormatInt(*a.ExpectedPredecessorID, 10))
	}

	fields := []string{
		timetablePublicationAssertionFormat,
		a.KeyID,
		timetablePublicationAssertionOperation,
		timetablePublicationAssertionPermission,
		strconv.FormatInt(a.ActorPrincipalID, 10),
		strconv.FormatInt(a.SchoolID, 10),
		strconv.FormatInt(a.AcademicYearID, 10),
		strconv.FormatInt(a.TimetableVersionID, 10),
		a.EffectiveFrom,
		reason,
	}
	payload := make([]byte, 0, 256+len(reason))
	for _, field := range fields {
		payload = append(payload, assertionField(field)...)
	}
	payload = append(payload, []byte(predecessor)...)
	payload = append(payload, assertionField(strconv.FormatInt(a.IssuedAt.UTC().Unix(), 10))...)
	payload = append(payload, assertionField(hex.EncodeToString(a.Nonce[:]))...)
	return payload, nil
}

// NewTimetablePublicationAssertionNonce returns a cryptographically random
// 256-bit nonce. Call it once per publication attempt; never reuse a nonce.
func NewTimetablePublicationAssertionNonce() ([32]byte, error) {
	var nonce [32]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return [32]byte{}, fmt.Errorf("generate timetable publication assertion nonce: %w", err)
	}
	return nonce, nil
}

func validTimetablePublicationAssertionKeyID(keyID string) bool {
	if keyID == "" || len(keyID) > 64 || strings.TrimSpace(keyID) != keyID {
		return false
	}
	for _, char := range keyID {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '-' || char == '_' || char == '.') {
			return false
		}
	}
	return true
}

func assertionField(value string) string {
	return strconv.Itoa(len([]byte(value))) + ":" + value
}

// SignTimetablePublicationAssertion produces an HMAC-SHA-256 over the
// canonical payload. The key is deployment-provided and never serialized.
func SignTimetablePublicationAssertion(a TimetablePublicationAssertion, key []byte) ([]byte, []byte, error) {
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

// VerifyTimetablePublicationAssertion is shared by tests and trusted callers;
// the database verifier must independently reconstruct and verify the same
// canonical payload before V129 performs any write.
func VerifyTimetablePublicationAssertion(payload, signature, key []byte) bool {
	if len(key) < timetablePublicationAssertionKeyMinBytes || len(signature) != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(payload)
	return hmac.Equal(signature, mac.Sum(nil))
}
