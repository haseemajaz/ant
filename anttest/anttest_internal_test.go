package anttest

import (
	"encoding/json"
	"testing"
)

// A fixture number that is not an int64 keeps every digit the file
// wrote, so a decimal column stores it exactly (#567).
func TestPlainKeepsDecimalDigits(t *testing.T) {
	got, err := plain(json.Number("12345678901234567890.1234567891"))
	if err != nil {
		t.Fatal(err)
	}

	if got != "12345678901234567890.1234567891" {
		t.Fatalf("plain() = %#v, want the exact digits as text", got)
	}
}
