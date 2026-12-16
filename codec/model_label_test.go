package codec

import "testing"

func TestModelCodeForLabel(t *testing.T) {
	for _, c := range []struct {
		in   string
		want uint8
		ok   bool
	}{
		{"DS3-L", ModelDS3L, true},
		{"ds3l", ModelDS3L, true},
		{" DS3L ", ModelDS3L, true},
		{"DS3", ModelDS3, true},
		{"DS3-H", ModelDS3H, true},
		{"QS1A", ModelQS1A, true},
		{"YC600", ModelYC600, true},
		{"", 0, false},
		{"DS4", 0, false},
	} {
		got, ok := ModelCodeForLabel(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("ModelCodeForLabel(%q) = %#x, %v; want %#x, %v", c.in, got, ok, c.want, c.ok)
		}
	}
	// Every pinned label round-trips to a code with the same label.
	for code := 0; code < 256; code++ {
		label := ModelLabelForCode(uint8(code))
		if got, ok := ModelCodeForLabel(label); ok && ModelLabelForCode(got) != label {
			t.Errorf("label %q of %#x parses to %#x labelled %q", label, code, got, ModelLabelForCode(got))
		}
	}
}
