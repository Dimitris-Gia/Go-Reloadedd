package reloaded

import "testing"

func TestUp(t *testing.T) {
	input := "go (up)"
	expected := "GO"

	result := ProcessCaseModifiers(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestLow(t *testing.T) {
	input := "I SHOULD STOP SHOUTING (low, 3)"
	expected := "I should stop shouting"

	result := ProcessCaseModifiers(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}

func TestCap(t *testing.T) {
	input := "Welcome to the Brooklyn bridge (cap)"
	expected := "Welcome to the Brooklyn Bridge"

	result := ProcessCaseModifiers(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}
}
