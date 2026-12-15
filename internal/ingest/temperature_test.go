package ingest

import (
	"testing"

	"github.com/bolkedebruin/openaps/codec"
)

// TestTelemetryFromReply_Temperature verifies that the codec's inverter
// temperature reaches the wire Telemetry, and stays unset without one.
func TestTelemetryFromReply_Temperature(t *testing.T) {
	temp := 23.15
	got := telemetryFromReply(codec.Reply{PeerUID: "999900000001", Cmd: codec.CmdReplyDS3, TemperatureC: &temp}, 1)
	if got.TemperatureC == nil || got.GetTemperatureC() != 23.15 {
		t.Errorf("TemperatureC: got %v want 23.15", got.TemperatureC)
	}
	none := telemetryFromReply(codec.Reply{PeerUID: "999900000001", Cmd: codec.CmdReplyDS3}, 1)
	if none.TemperatureC != nil {
		t.Errorf("TemperatureC without a reading: got %v want unset", *none.TemperatureC)
	}
}
