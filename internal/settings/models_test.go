package settings

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/bolkedebruin/openaps/codec"
	"github.com/bolkedebruin/openaps/wire"
)

func TestModelOverrideFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	body := `{"ecu_id":"roof","inverter_models":{"703000732994":"DS3-L","703000726741":"bogus"}}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if code, ok := st.ModelOverride("703000732994"); !ok || code != codec.ModelDS3L {
		t.Errorf("override 732994 = %#x, %v; want DS3-L", code, ok)
	}
	if _, ok := st.ModelOverride("703000726741"); ok {
		t.Error("an unknown label must not override")
	}
	if _, ok := st.ModelOverride("703000999999"); ok {
		t.Error("an inverter without an entry must not override")
	}
}

// The settings API carries no inverter_models, and a SET replaces the whole
// file: the overrides must survive it.
func TestHandle_SetKeepsInverterModels(t *testing.T) {
	h, st := newHandler(t)
	if err := st.Save(Settings{EcuID: "roof", InverterModels: map[string]string{"703000732994": "DS3-L"}}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	resp := h.Handle(context.Background(), setReq(&wire.Settings{EcuId: "garage"}))
	if !resp.GetOk() {
		t.Fatalf("set: %s", resp.GetError())
	}
	got := st.Get()
	if got.EcuID != "garage" || got.InverterModels["703000732994"] != "DS3-L" {
		t.Errorf("after SET: %+v", got)
	}
	reopened, err := Open(st.path)
	if err != nil {
		t.Fatal(err)
	}
	if code, ok := reopened.ModelOverride("703000732994"); !ok || code != codec.ModelDS3L {
		t.Errorf("not persisted: %#x, %v", code, ok)
	}
}
