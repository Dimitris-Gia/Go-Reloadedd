package reloaded

import "testing"

func TestProcess(t *testing.T) {
	input := "it (cap) was great ,really !"
	expected := "It was great, really!"

	result := ProcessText(input)

	if result != expected {
		t.Fail()
	}
}
