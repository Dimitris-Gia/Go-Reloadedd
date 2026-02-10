package reloaded

import "testing"

func TestHex(t *testing.T) {
	input := "Add 1E (hex) yes"
	expected := "Add 30 yes"

	result := ProcessHexBin(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestBin(t *testing.T) {
	input := "10 (bin) years"
	expected := "2 years"

	result := ProcessHexBin(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}
