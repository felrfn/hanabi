package moderation

import (
	"testing"
	"time"
)

func TestValidateCategoryName(t *testing.T) {
	if name, err := validateCategoryName("  copyright  "); err != nil || name != "copyright" {
		t.Fatalf("validateCategoryName valid = %q, %v", name, err)
	}
	if _, err := validateCategoryName(""); err == nil {
		t.Fatal("empty category name should fail")
	}
	if _, err := validateCategoryName(string(make([]byte, 81))); err == nil {
		t.Fatal("long category name should fail")
	}
}

func TestNormalizeDetectedAt(t *testing.T) {
	now := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	if value, err := normalizeDetectedAt("", now); err != nil || value != "2026-12-30T10:00:00Z" {
		t.Fatalf("empty detected_at = %q, %v", value, err)
	}
	if value, err := normalizeDetectedAt("2026-12-30T12:00:00+07:00", now); err != nil || value != "2026-12-30T05:00:00Z" {
		t.Fatalf("detected_at = %q, %v", value, err)
	}
	if _, err := normalizeDetectedAt("not-a-date", now); err == nil {
		t.Fatal("invalid detected_at should fail")
	}
}

func TestNormalizeFilterBound(t *testing.T) {
	if value, err := normalizeFilterBound("2026-12-01", false); err != nil || value != "2026-12-01T00:00:00Z" {
		t.Fatalf("from bound = %q, %v", value, err)
	}
	if value, err := normalizeFilterBound("2026-12-01", true); err != nil || value != "2026-12-01T23:59:59Z" {
		t.Fatalf("to bound = %q, %v", value, err)
	}
	if _, err := normalizeFilterBound("bad", false); err == nil {
		t.Fatal("invalid bound should fail")
	}
}
