package reloaded

import "testing"

func TestQuotation(t *testing.T) {
	input := "As Elton John said:' I am the most well-known homosexual in the world '"
	expected := "As Elton John said: 'I am the most well-known homosexual in the world'"

	result := ProcessQuotes(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}

}
