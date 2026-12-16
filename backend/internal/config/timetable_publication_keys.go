package config

import (
	"encoding/base64"
	"fmt"
	"strings"
)

const timetablePublicationKeyBytes = 32

// TimetablePublicationKeyring contains only the active signing key. Rotation
// overlap is controlled by the database fingerprint registry, not extra app
// configuration.
type TimetablePublicationKeyring struct {
	ActiveKeyID string
	ActiveKey   []byte
}

// parseTimetablePublicationKeyring accepts one Base64-encoded 256-bit active
// key. Key material is never included in validation errors.
func parseTimetablePublicationKeyring(activeKeyID, activeEncoded string) (TimetablePublicationKeyring, string) {
	activeKeyID = strings.TrimSpace(activeKeyID)
	activeEncoded = strings.TrimSpace(activeEncoded)
	if activeKeyID == "" && activeEncoded == "" {
		return TimetablePublicationKeyring{}, ""
	}
	if activeKeyID == "" || activeEncoded == "" {
		return TimetablePublicationKeyring{}, "TIMETABLE_PUBLICATION_SIGNING_KEY_ID and TIMETABLE_PUBLICATION_SIGNING_KEY must be configured together"
	}
	if !validPublicationKeyID(activeKeyID) {
		return TimetablePublicationKeyring{}, "TIMETABLE_PUBLICATION_SIGNING_KEY_ID is invalid"
	}
	activeKey, err := base64.StdEncoding.DecodeString(activeEncoded)
	if err != nil || len(activeKey) != timetablePublicationKeyBytes {
		return TimetablePublicationKeyring{}, "TIMETABLE_PUBLICATION_SIGNING_KEY must be Base64 encoding of exactly 32 bytes"
	}
	return TimetablePublicationKeyring{ActiveKeyID: activeKeyID, ActiveKey: activeKey}, ""
}

func validPublicationKeyID(value string) bool {
	if value == "" || len(value) > 64 || strings.TrimSpace(value) != value {
		return false
	}
	for _, char := range value {
		if !((char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') || char == '-' || char == '_' || char == '.') {
			return false
		}
	}
	return true
}

func (cfg Config) ValidateTimetablePublicationKeys() error {
	if cfg.TimetablePublisherDBUser == "" && cfg.TimetablePublisherDBPassword == "" &&
		cfg.TimetablePublicationSigningKeyID == "" && len(cfg.TimetablePublicationSigningKey) == 0 &&
		cfg.TimetablePublicationKeysError == "" {
		return nil
	}
	if cfg.TimetablePublicationKeysError != "" {
		return fmt.Errorf("%s", cfg.TimetablePublicationKeysError)
	}
	if err := cfg.ValidateTimetablePublisherDatabase(); err != nil {
		return err
	}
	if cfg.TimetablePublisherDBUser == "" {
		return fmt.Errorf("timetable publication keys require the dedicated publisher database identity")
	}
	if !validPublicationKeyID(cfg.TimetablePublicationSigningKeyID) ||
		len(cfg.TimetablePublicationSigningKey) != timetablePublicationKeyBytes {
		return fmt.Errorf("a valid 32-byte active timetable publication signing key and key ID are required")
	}
	return nil
}
