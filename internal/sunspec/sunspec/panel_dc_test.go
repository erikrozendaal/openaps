package sunspec

import (
	"math"
	"testing"

	"github.com/bolkedebruin/openaps/internal/sunspec/source"
)

// panelDCInverter is a DS3 with measured panel voltage and current.
func panelDCInverter() source.Inverter {
	inv := sampleInverter()
	inv.PanelDCVolts = []float64{30.46, 28.0}
	inv.PanelDCAmps = []float64{8.11, 7.89}
	return inv
}

func float32At(bank Bank, off uint16) float32 {
	return math.Float32frombits(uint32(bank.At(off))<<16 | uint32(bank.At(off+1)))
}

// Model 160 module registers, relative to the module's first register.
const (
	offModDCA uint16 = 9
	offModDCV uint16 = 10
)

// TestEncodePerInverter_Model160_PanelDC verifies that a module's DCV and DCA
// carry the measured panel voltage and current, both with scale factor -1.
func TestEncodePerInverter_Model160_PanelDC(t *testing.T) {
	bank := encodePerInverter(panelDCInverter(), "ECU", 2, Options{})
	mppt, ok := findModel(bank, MultiMPPTModelID)
	if !ok {
		t.Fatal("Model 160 missing")
	}
	body := mppt + 2
	if got := int16(bank.At(body + 0)); got != -1 {
		t.Errorf("DCA_SF=%d want -1", got)
	}
	if got := int16(bank.At(body + 1)); got != -1 {
		t.Errorf("DCV_SF=%d want -1", got)
	}
	for i, want := range []struct{ dcv, dca uint16 }{{305, 81}, {280, 79}} {
		module := body + 8 + uint16(i)*MultiMPPTPerModuleLen
		if got := bank.At(module + offModDCV); got != want.dcv {
			t.Errorf("module %d DCV=%d want %d (0.1 V)", i, got, want.dcv)
		}
		if got := bank.At(module + offModDCA); got != want.dca {
			t.Errorf("module %d DCA=%d want %d (0.1 A)", i, got, want.dca)
		}
	}
}

// TestEncodePerInverter_Model160_NoPanelDC verifies that without measured
// panel values DCV and DCA are "not implemented", not the grid voltage.
func TestEncodePerInverter_Model160_NoPanelDC(t *testing.T) {
	bank := encodePerInverter(sampleInverter(), "ECU", 2, Options{})
	mppt, _ := findModel(bank, MultiMPPTModelID)
	module := mppt + 2 + 8
	if got := bank.At(module + offModDCV); got != notImplU16 {
		t.Errorf("DCV=%#04x want not implemented", got)
	}
	if got := bank.At(module + offModDCA); got != notImplU16 {
		t.Errorf("DCA=%#04x want not implemented", got)
	}
}

// TestEncode_Model160_PanelDC verifies unit 1's Model 160: the panels of an
// inverter with measured values carry them, the others are not implemented.
func TestEncode_Model160_PanelDC(t *testing.T) {
	s := sampleSnapshot()
	s.Inverters[0].PanelDCVolts = []float64{30.46, 28.0}
	s.Inverters[0].PanelDCAmps = []float64{8.11, 7.89}
	bank := Encode(s, Options{})
	mppt, ok := findModel(bank, MultiMPPTModelID)
	if !ok {
		t.Fatal("Model 160 missing")
	}
	body := mppt + 2
	if got := int16(bank.At(body + 1)); got != -1 {
		t.Errorf("DCV_SF=%d want -1", got)
	}
	module0 := body + 8
	if got := bank.At(module0 + offModDCV); got != 305 {
		t.Errorf("module 0 DCV=%d want 305", got)
	}
	if got := bank.At(module0 + offModDCA); got != 81 {
		t.Errorf("module 0 DCA=%d want 81", got)
	}
	module2 := body + 8 + 2*MultiMPPTPerModuleLen // first panel of inverter 2 (no measured values)
	if got := bank.At(module2 + offModDCV); got != notImplU16 {
		t.Errorf("module 2 DCV=%#04x want not implemented", got)
	}
}

// TestEncodePerInverter_Model114_PanelDC verifies the float DC model carries
// the measured panel voltage and current.
func TestEncodePerInverter_Model114_PanelDC(t *testing.T) {
	bank := encodePerInverter(panelDCInverter(), "ECU", 2, Options{})
	dc, ok := findModel(bank, DCDataFloatModelID)
	if !ok {
		t.Fatal("Model 114 missing")
	}
	body := dc + 2
	dca := body + uint16(2*DCDataFloatChannels)
	for i, want := range []struct{ v, a float32 }{{30.46, 8.11}, {28.0, 7.89}} {
		if got := float32At(bank, body+uint16(2*i)); math.Abs(float64(got-want.v)) > 0.001 {
			t.Errorf("DCV%d=%v want %v", i+1, got, want.v)
		}
		if got := float32At(bank, dca+uint16(2*i)); math.Abs(float64(got-want.a)) > 0.001 {
			t.Errorf("DCA%d=%v want %v", i+1, got, want.a)
		}
	}
}
