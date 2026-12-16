package config

import (
	"encoding/base64"
	"testing"
)

func TestParseTimetablePublicationKeyringSupportsActiveAndVerifyOnlyKeys(t *testing.T) {
	active := make([]byte, 32)
	previous := make([]byte, 32)
	previous[0] = 9
	ring, message := parseTimetablePublicationKeyring(
		"pub-2026-02",
		base64.StdEncoding.EncodeToString(active),
		"pub-2026-01:"+base64.StdEncoding.EncodeToString(previous),
	)
	if message != "" {
		t.Fatalf("valid keyring rejected: %s", message)
	}
	if ring.ActiveKeyID != "pub-2026-02" || len(ring.ActiveKey) != 32 {
		t.Fatalf("active key not loaded: %#v", ring)
	}
	if len(ring.VerifyKeys) != 1 || len(ring.VerifyKeys["pub-2026-01"]) != 32 {
		t.Fatalf("verify-only key not loaded: %#v", ring.VerifyKeys)
	}
}

func TestParseTimetablePublicationKeyringRejectsInvalidRotationEntries(t *testing.T) {
	valid := base64.StdEncoding.EncodeToString(make([]byte, 32))
	cases := []struct {
		name, activeID, active, previous string
	}{
		{"partial active pair", "pub-1", "", ""},
		{"invalid active key", "pub-1", "not-base64!", ""},
		{"short active key", "pub-1", base64.StdEncoding.EncodeToString(make([]byte, 31)), ""},
		{"invalid key ID", "pub key", valid, ""},
		{"duplicate active key in verify set", "pub-1", valid, "pub-1:"+valid},
		{"duplicate verify key ID", "pub-1", valid, "pub-0:"+valid+",pub-0:"+valid},
		{"malformed verify entry", "pub-1", valid, "broken"},
		{"short verify key", "pub-1", valid, "pub-0:"+base64.StdEncoding.EncodeToString(make([]byte, 31))},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, message := parseTimetablePublicationKeyring(tc.activeID, tc.active, tc.previous); message == "" {
				t.Fatal("invalid keyring entry was accepted")
			}
		})
	}
}

func TestValidateTimetablePublicationKeysRequiresDedicatedPublisherAndActiveKey(t *testing.T) {
	key := make([]byte, 32)
	valid := Config{
		TimetablePublisherDBUser: "school_timetable_publisher",
		TimetablePublisherDBPassword: "publisher-secret",
		TimetablePublicationSigningKeyID: "pub-2026-01",
		TimetablePublicationSigningKey: key,
		TimetablePublicationVerifyKeys: map[string][]byte{},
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

func TestLoadTimetablePublicationKeyringFromEnvironment(t *testing.T) {
	active := make([]byte, 32)
	previous := make([]byte, 32)
	previous[0] = 1
	t.Setenv("TIMETABLE_PUBLICATION_SIGNING_KEY_ID", "pub-2026-02")
	t.Setenv("TIMETABLE_PUBLICATION_SIGNING_KEY", base64.StdEncoding.EncodeToString(active))
	t.Setenv("TIMETABLE_PUBLICATION_VERIFY_KEYS", "pub-2026-01:"+base64.StdEncoding.EncodeToString(previous))
	cfg := Load()
	if err := cfg.ValidateTimetablePublicationKeys(); err == nil {
		t.Fatal("publisher identity is required when publication keys are configured")
	}
	if cfg.TimetablePublicationSigningKeyID != "pub-2026-02" ||
		len(cfg.TimetablePublicationSigningKey) != 32 ||
		len(cfg.TimetablePublicationVerifyKeys["pub-2026-01"]) != 32 {
		t.Fatalf("publication keyring not loaded from environment: %#v", cfg.TimetablePublicationSigningKeyID)
	}
}
