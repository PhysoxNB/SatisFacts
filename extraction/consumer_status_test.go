package extraction

import "testing"

func TestPausedAndBlockedStatus(t *testing.T) {
	if err := LoadDataFiles(""); err != nil {
		t.Fatal(err)
	}
	const (
		sink        = "/Game/X/Build_ResourceSink.Build_ResourceSink_C"
		constructor = "/Game/X/Build_ConstructorMk1.Build_ConstructorMk1_C"
		pump        = "/Game/X/Build_WaterPump.Build_WaterPump_C"
		water       = "/Game/X/Desc_Water.Desc_Water_C"
	)
	tests := []struct {
		name      string
		typePath  string
		draw      float32
		producing bool
		paused    bool
		full      bool
		progress  float32
		status    string
		reason    string
	}{
		{"sink without items", sink, 0.1, false, false, false, 1, "Idle", "Standby (not actively producing)"},
		{"constructor without recipe", constructor, 0.1, false, false, false, 1, "Idle", "No recipe set"},
		{"paused constructor", constructor, 0.1, false, true, false, 1, "Paused", "Manually paused"},
		{"paused with a full output", pump, 0.1, false, true, true, 1, "Paused", "Manually paused"},
		{"full pump that still runs", pump, 20, true, false, true, 1, "Running", "Producing at 100% clock"},
		{"running pump at the start of a cycle", pump, 20, true, false, false, 0.05, "Running", "Producing at 100% clock"},
		{"full pump that stopped", pump, 0.1, false, false, true, 1, "Blocked", "Output full (waiting for space)"},
	}
	for _, tt := range tests {
		const id = "L.Building"
		inv := ResolvedInventory{}
		if tt.full {
			inv.OutputStacks = []InventoryStack{{Count: 1e6, rawClass: water}}
		}
		data := ExtractPowerConsumption(
			map[string]*BuildingFacts{id: {
				TypePath: tt.typePath, PowerInfoRef: "p", WireCount: 1,
				HasTargetConsumption: true, TargetConsumption: tt.draw,
				HasIsProducing: tt.producing, IsProducing: tt.producing, IsProductionPaused: tt.paused,
			}},
			nil, map[string]ResolvedInventory{id: inv}, nil, nil, nil,
			map[string]float32{id: tt.progress}, nil,
		)
		got := data.Consumers[0]
		if got.Status != tt.status || got.Reason != tt.reason {
			t.Errorf("%s: got %s (%s), want %s (%s)", tt.name, got.Status, got.Reason, tt.status, tt.reason)
		}
	}
}
