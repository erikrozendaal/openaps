package ingest

import (
	"context"
	"testing"
	"time"

	"github.com/bolkedebruin/openaps/codec"
	"github.com/bolkedebruin/openaps/internal/events"
	"github.com/bolkedebruin/openaps/wire"
)

// A DS3-L reports the DS3's model code. With an operator override the store
// keeps the reported code (the radio protocol keys off it) while subscribers
// and the fleet nameplate see the DS3-L.
func TestModelOverride_StoreReportedPublishOverride(t *testing.T) {
	ctx := context.Background()
	in := newIngestor(t)
	in.Pub = events.New()
	in.ModelOverride = func(uid string) (uint8, bool) {
		if uid == "703000732994" {
			return codec.ModelDS3L, true
		}
		return 0, false
	}
	ch, unsub := in.Pub.Subscribe()
	defer unsub()

	reported := uint32(codec.ModelDS3)
	info := &wire.InverterInfo{TsMs: time.Now().UnixMilli(), PeerUid: "703000732994", ShortAddr: 0x1234, ModelCode: &reported}
	if err := in.storeAndPublishInfo(ctx, info); err != nil {
		t.Fatalf("storeAndPublishInfo: %v", err)
	}

	if mc, found, err := in.S.InverterModelCode(ctx, "703000732994"); err != nil || !found || mc != uint32(codec.ModelDS3) {
		t.Errorf("stored model_code = %#x (found %v, err %v), want the reported DS3", mc, found, err)
	}
	if info.GetModelCode() != uint32(codec.ModelDS3) {
		t.Errorf("caller's InverterInfo changed to %#x", info.GetModelCode())
	}
	var published *wire.InverterInfo
	for published == nil {
		select {
		case env := <-ch:
			published = env.GetInfo()
		case <-time.After(time.Second):
			t.Fatal("no InverterInfo published")
		}
	}
	if published.GetModelCode() != uint32(codec.ModelDS3L) {
		t.Errorf("published model_code = %#x, want DS3-L", published.GetModelCode())
	}
	if fleet := in.BuildFleetSummary(ctx); fleet.GetNameplateTotalW() != codec.NameplateWattsForModel(codec.ModelDS3L) {
		t.Errorf("fleet nameplate = %d, want %d", fleet.GetNameplateTotalW(), codec.NameplateWattsForModel(codec.ModelDS3L))
	}
}

func TestModelOverride_NoneKeepsReported(t *testing.T) {
	ctx := context.Background()
	in := newIngestor(t)
	reported := uint32(codec.ModelDS3)
	if err := in.storeAndPublishInfo(ctx, &wire.InverterInfo{TsMs: 1, PeerUid: "703000732994", ShortAddr: 0x1234, ModelCode: &reported}); err != nil {
		t.Fatal(err)
	}
	if fleet := in.BuildFleetSummary(ctx); fleet.GetNameplateTotalW() != codec.NameplateWattsForModel(codec.ModelDS3) {
		t.Errorf("fleet nameplate = %d, want the DS3's", fleet.GetNameplateTotalW())
	}
}

// An InverterInfo from a backend (Handle) is re-published with the override.
func TestModelOverride_HandleInfoEnvelope(t *testing.T) {
	ctx := context.Background()
	in := newIngestor(t)
	in.Pub = events.New()
	in.ModelOverride = func(uid string) (uint8, bool) { return codec.ModelDS3L, uid == "703000732994" }
	ch, unsub := in.Pub.Subscribe()
	defer unsub()
	reported := uint32(codec.ModelDS3)
	env := &wire.Envelope{Body: &wire.Envelope_Info{Info: &wire.InverterInfo{TsMs: 1, PeerUid: "703000732994", ShortAddr: 0x1234, ModelCode: &reported}}}
	if err := in.Handle(ctx, "ecu-zb", env); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	select {
	case got := <-ch:
		if got.GetInfo().GetModelCode() != uint32(codec.ModelDS3L) {
			t.Errorf("re-published model_code = %#x, want DS3-L", got.GetInfo().GetModelCode())
		}
	case <-time.After(time.Second):
		t.Fatal("nothing published")
	}
	if mc, _, _ := in.S.InverterModelCode(ctx, "703000732994"); mc != uint32(codec.ModelDS3) {
		t.Errorf("stored model_code = %#x, want the reported DS3", mc)
	}
}
