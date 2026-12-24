package lei

import "testing"

func TestValid(t *testing.T) {
	for in, want := range map[string]bool{
		"5493000EXAMPLE0LEI67":   true,
		"506700GE1G29325QX363":   true,
		"5493000EXAMPLE0LEI68":   false, // wrong check digits
		"5493000EXAMPLE0LIE67":   false, // swapped letters
		"5493000example0lei67":   false,
		"5493000EXAMPLE0LEIAB":   false,
		"5493000EXAMPLE0LEI6":    false,
		"5493000EXAMPLE0LEI67\n": false,
		"":                       false,
	} {
		if got := Valid(in); got != want {
			t.Errorf("Valid(%q) = %v, want %v", in, got, want)
		}
	}
}
