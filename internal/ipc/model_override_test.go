package ipc

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/bolkedebruin/openaps/codec"
	"github.com/bolkedebruin/openaps/internal/events"
	"github.com/bolkedebruin/openaps/internal/ingest"
	"github.com/bolkedebruin/openaps/internal/store"
	"github.com/bolkedebruin/openaps/wire"
)

func ds3lOverride(uid string) (uint8, bool) {
	if uid == "703000732994" {
		return codec.ModelDS3L, true
	}
	return 0, false
}

func overrideServer(t *testing.T) (*Server, *events.Publisher) {
	t.Helper()
	st, err := store.Open(context.Background(), t.TempDir()+"/state.db")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	seedInverter(t, st, "703000732994", uint32(codec.ModelDS3))
	seedInverter(t, st, "703000726741", uint32(codec.ModelDS3))
	pub := events.New()
	return &Server{
		Ingestor:  &ingest.Ingestor{S: st, ControllerBackends: []string{"ecu-web"}, ModelOverride: ds3lOverride},
		Store:     st,
		Publisher: pub,
	}, pub
}

func TestModelOverride_PhaseBroadcast(t *testing.T) {
	srv, pub := overrideServer(t)
	ch, unsub := pub.Subscribe()
	defer unsub()
	if r := callSetPhase(t, srv, 0, "ecu-web", &wire.SetInverterPhaseRequest{Uid: "703000732994", Leg: 1}); !r.GetOk() {
		t.Fatalf("set failed: %q", r.GetError())
	}
	select {
	case env := <-ch:
		if got := env.GetInfo().GetModelCode(); got != uint32(codec.ModelDS3L) {
			t.Errorf("broadcast model_code = %#x, want DS3-L", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("no InverterInfo broadcast")
	}
}

func TestModelOverride_SubscriberReplay(t *testing.T) {
	srv, _ := overrideServer(t)
	a, b := net.Pipe()
	defer a.Close()
	go func() {
		defer b.Close()
		_ = srv.replaySubscriberState(context.Background(), b)
	}()
	got := map[string]uint32{}
	_ = a.SetReadDeadline(time.Now().Add(2 * time.Second))
	for len(got) < 2 {
		env := &wire.Envelope{}
		if err := wire.ReadFrame(a, env); err != nil {
			t.Fatalf("read: %v (got %v)", err, got)
		}
		if info := env.GetInfo(); info != nil {
			got[info.GetPeerUid()] = info.GetModelCode()
		}
	}
	if got["703000732994"] != uint32(codec.ModelDS3L) || got["703000726741"] != uint32(codec.ModelDS3) {
		t.Errorf("replayed model codes = %v; want 732994 DS3-L, 726741 DS3", got)
	}
}
