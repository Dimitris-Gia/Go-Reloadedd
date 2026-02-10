package reloaded

import "testing"

func TestArticles(t *testing.T) {
	input := "There it was. A amazing rock!"
	expected := "There it was. An amazing rock!"

	result := ProcessArticles(input)

	if result != expected {
		t.Errorf("expected %q, got %q", expected, result)
	}

}
