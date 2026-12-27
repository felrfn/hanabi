package content

import (
	"errors"
	"testing"
	"time"
)

func TestLoadTimezone(t *testing.T) {
	location, err := loadTimezone(" Asia/Jakarta ")
	if err != nil || location == nil || location.String() != "Asia/Jakarta" {
		t.Fatalf("loadTimezone valid: %v %v", location, err)
	}
	location, err = loadTimezone("")
	if err != nil || location != time.UTC {
		t.Fatalf("loadTimezone empty: %v %v", location, err)
	}
	for _, invalidValue := range []string{"Invalid/Zone", "Local"} {
		_, err := loadTimezone(invalidValue)
		var appErr *Error
		if !errors.As(err, &appErr) || appErr.Code != "invalid_timezone" {
			t.Fatalf("loadTimezone(%q) error = %v", invalidValue, err)
		}
	}
}
