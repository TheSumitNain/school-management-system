package config

import (
	"encoding/base64"
	"testing"
)

func TestParseTimetablePublicationKeyringLoadsOnlyActiveSigningKey(t *testing.T) {
	active := make([]byte, 32)
	ring, message := parseTimetablePublicationKeyring("pub-2026-02", base64.StdEncoding.EncodeToString(active))
	if message != "" {
		t.Fatalf("valid active key rejected: %s", message)
	}
	if ring.ActiveKeyID != "pub-2026-02" || len(ring.ActiveKey) != 32 {
		t.Fatalf("active key not loaded: %#v", ring)
	}
}

func TestParseTimetablePublicationKeyringRejectsInvalidActiveKey(t *testing.T) {
	valid := base64.StdEncoding.EncodeToString(make([]byte, 32))
	cases := []struct {
		name, activeID, active string
	}{
		{"partial active pair", "pub-1", ""},
		{"invalid active key", "pub-1", "not-base64!"},
		{"short active key", "pub-1", base64.StdEncoding.EncodeToString(make([]byte, 31))},
		{"invalid key ID", "pub key", valid},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, message := parseTimetablePublicationKeyring(tc.activeID, tc.active); message == "" {
				t.Fatal("invalid active signing key was accepted")
			}
		})
	}
	if ring, message := parseTimetablePublicationKeyring("", ""); message != "" || ring.ActiveKeyID != "" {
		t.Fatalf("empty configuration should keep publication disabled: ring=%#v error=%q", ring, message)
	}
}

func TestValidateTimetablePublicationKeysRequiresDedicatedPublisherAndActiveKey(t *testing.T) {
	valid := Config{
		TimetablePublisherDBUser: "school_timetable_publisher",
		TimetablePublisherDBPassword: "publisher-secret",
		TimetablePublisherDBMaxConns: 3,
		TimetablePublicationSigningKeyID: "pub-2026-01",
		TimetablePublicationSigningKey: make([]byte, 32),
	}
	if err := valid.ValidateTimetablePublicationKeys(); err != nil {
		t.Fatalf("valid publisher key configuration rejected: %v", err)
	}

	missingKey := valid
	missingKey.TimetablePublicationSigningKey = nil
	if err := missingKey.ValidateTimetablePublicationKeys(); err == nil {
		t.Fatal("publisher configured without an active signing key was accepted")
	}
	missingPublisher := valid
	missingPublisher.TimetablePublisherDBUser = ""
	missingPublisher.TimetablePublisherDBPassword = ""
	if err := missingPublisher.ValidateTimetablePublicationKeys(); err == nil {
		t.Fatal("publication keyring without dedicated publisher identity was accepted")
	}
	if err := (Config{}).ValidateTimetablePublicationKeys(); err != nil {
		t.Fatalf("fully disabled publication configuration should remain valid: %v", err)
	}
}

func TestLoadTimetablePublicationSigningKeyFromEnvironment(t *testing.T) {
	active := make([]byte, 32)
	t.Setenv("TIMETABLE_PUBLICATION_SIGNING_KEY_ID", "pub-2026-02")
	t.Setenv("TIMETABLE_PUBLICATION_SIGNING_KEY", base64.StdEncoding.EncodeToString(active))
	cfg := Load()
	if err := cfg.ValidateTimetablePublicationKeys(); err == nil {
		t.Fatal("publisher identity is required when publication keys are configured")
	}
	if cfg.TimetablePublicationSigningKeyID != "pub-2026-02" || len(cfg.TimetablePublicationSigningKey) != 32 {
		t.Fatalf("active publication key not loaded from environment: %#v", cfg.TimetablePublicationSigningKeyID)
	}
}
