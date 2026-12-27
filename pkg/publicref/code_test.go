package publicref

import (
	"strings"
	"testing"
)

func TestGenerateAndNormalize(t *testing.T) {
	code, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 11 || code[5] != '-' {
		t.Fatalf("unexpected format: %q", code)
	}
	for _, input := range []string{code, string([]byte(code)), " " + code + " "} {
		normalized, err := Normalize(input)
		if err != nil || normalized != code {
			t.Fatalf("normalize %q = %q, %v", input, normalized, err)
		}
	}
	upper := code[:5] + code[6:]
	upper = strings.ToUpper(upper)
	normalized, err := Normalize(upper)
	if err != nil || normalized != code {
		t.Fatalf("uppercase normalize = %q, %v", normalized, err)
	}
	if _, err := Normalize("short"); err == nil {
		t.Fatal("short code should fail")
	}
	if _, err := Normalize("0000i-00000"); err == nil {
		t.Fatal("ambiguous character should fail")
	}
}
