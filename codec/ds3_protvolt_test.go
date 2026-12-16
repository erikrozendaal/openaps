package codec

import "testing"

// TestDS3ProtectionVoltsToCentivolt pins the protection voltage read-back to
// the value the inverter actually holds: raw × 0.268 V, to 0.01 V. Rounding
// to whole volts (or truncating, as main.exe's 60code does for AB) hides
// that a written 253 V is stored as raw 944 = 252.99 V.
func TestDS3ProtectionVoltsToCentivolt(t *testing.T) {
	for _, c := range []struct {
		raw  int
		want float64
	}{
		{944, 252.99}, // 253 V written (AB, AY): int(253 / 0.268)
		{985, 263.98}, // 264 V written (AI, AD)
		{731, 195.91}, // 196 V written (AC, AH)
		{0, 0},
	} {
		if got := dsVolt(c.raw); got != c.want {
			t.Errorf("dsVolt(%d) = %v, want %v", c.raw, got, c.want)
		}
	}
	for _, f := range ds3ReadPageB {
		if f.code == "AB" {
			if got := f.scale(944); got != 252.99 {
				t.Errorf("AB scale(944) = %v, want 252.99", got)
			}
		}
	}
}
