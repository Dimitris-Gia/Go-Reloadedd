package reloaded

import "testing"

func TestPunctuation(t *testing.T) {
	input := "I was sitting over there ,and then BAMM !!"
	expected := "I was sitting over there, and then BAMM!!"

	result := ProcessPunctuation(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}

}
