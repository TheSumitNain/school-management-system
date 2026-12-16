package config

import (
	"encoding/base64"
	"fmt"
	"strings"
)

const timetablePublicationKeyBytes = 32

// TimetablePublicationKeyring keeps one active signing key and a set of
// verify-only keys during rotation. Previous keys are never used to sign.
type TimetablePublicationKeyring struct {
	ActiveKeyID string
	ActiveKey   []byte
	VerifyKeys  map[string][]byte
}

// parseTimetablePublicationKeyring accepts a Base64 active key and optional
// comma-separated keyID:Base64 verify-only entries. Key material is never
// included in validation errors.
func parseTimetablePublicationKeyring(activeKeyID, activeEncoded, verifyEncoded string) (TimetablePublicationKeyring, string) {
	activeKeyID = strings.TrimSpace(activeKeyID)
	activeEncoded = strings.TrimSpace(activeEncoded)
	verifyEncoded = strings.TrimSpace(verifyEncoded)
	if activeKeyID == "" && activeEncoded == "" && verifyEncoded == "" {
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

	verifyKeys := make(map[string][]byte)
	if verifyEncoded != "" {
		for _, entry := range strings.Split(verifyEncoded, ",") {
			parts := strings.SplitN(strings.TrimSpace(entry), ":", 2)
			if len(parts) != 2 {
				return TimetablePublicationKeyring{}, "TIMETABLE_PUBLICATION_VERIFY_KEYS entries must use keyID:Base64 format"
			}
			keyID := strings.TrimSpace(parts[0])
			if !validPublicationKeyID(keyID) || keyID == activeKeyID {
				return TimetablePublicationKeyring{}, "TIMETABLE_PUBLICATION_VERIFY_KEYS contains an invalid or active key ID"
			}
			if _, exists := verifyKeys[keyID]; exists {
				return TimetablePublicationKeyring{}, "TIMETABLE_PUBLICATION_VERIFY_KEYS contains a duplicate key ID"
			}
			key, decodeErr := base64.StdEncoding.DecodeString(strings.TrimSpace(parts[1]))
			if decodeErr != nil || len(key) != timetablePublicationKeyBytes {
				return TimetablePublicationKeyring{}, "each previous publication key must be Base64 encoding of exactly 32 bytes"
			}
			verifyKeys[keyID] = key
		}
	}
	return TimetablePublicationKeyring{ActiveKeyID: activeKeyID, ActiveKey: activeKey, VerifyKeys: verifyKeys}, ""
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
		len(cfg.TimetablePublicationVerifyKeys) == 0 && cfg.TimetablePublicationKeysError == "" {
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
