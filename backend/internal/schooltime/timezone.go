package schooltime

import (
	"errors"
	"regexp"
	"strings"
	"time"

	_ "time/tzdata"
)

var (
	ErrInvalidTimeZone = errors.New("invalid IANA timezone identifier")
	fixedOffsetPattern = regexp.MustCompile(`^[+-][0-9]{2}(:?[0-9]{2})?package schooltime

import (
	"errors"
	"regexp"
	"strings"
	"time"

	_ "time/tzdata"
)

var (
	ErrInvalidTimeZone = errors.New("invalid IANA timezone identifier")
	fixedOffsetPattern = regexp.MustCompile()
)

// ValidateIdentifier validates an exact timezone identifier using the bundled
// Go timezone database. It deliberately does not trim or canonicalize aliases.
func ValidateIdentifier(identifier string) error {
	if identifier == "" || identifier != strings.TrimSpace(identifier) ||
		identifier == "Local" || identifier == "UTC" ||
		strings.ContainsAny(identifier, " \t\r\n") ||
		fixedOffsetPattern.MatchString(identifier) {
		return ErrInvalidTimeZone
	}
	switch identifier {
	case "EST", "EDT", "CST", "CDT", "MST", "MDT", "PST", "PDT", "IST", "GMT":
		return ErrInvalidTimeZone
	}
	if _, err := time.LoadLocation(identifier); err != nil {
		return ErrInvalidTimeZone
	}
	return nil
}
