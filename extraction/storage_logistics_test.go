package extraction

import (
	"testing"

	"satisfacts/parser"
)

func TestPumpAndHypertubeCounts(t *testing.T) {
	e := NewExtractedData(false)
	for i, class := range []string{
		"/Game/X/Build_PipelinePump.Build_PipelinePump_C",
		"/Game/X/Build_PipelinePumpMK2.Build_PipelinePumpMk2_C",
		"/Game/X/Build_PipelinePumpMK2.Build_PipelinePumpMk2_C",
		"/Game/X/Build_PipeHyperStart.Build_PipeHyperStart_C",
		"/Game/X/Build_HypertubeTJunction.Build_HypertubeTJunction_C",
		"/Game/X/Build_HyperTubeWallSupport.Build_HyperTubeWallSupport_C",
		"/Game/X/Build_PipeHyper.Build_PipeHyper_C",
	} {
		obj := &parser.SaveObject{Header: &parser.ObjectHeader{ClassName: class}, Properties: map[string]parser.Property{}}
		obj.Header.Reference.PathName = "L.Thing_" + intToStr(i)
		e.ProcessObject(obj, false)
	}
	if got := e.PipePumps["/Game/X/Build_PipelinePumpMK2.Build_PipelinePumpMk2_C"]; got != 2 || len(e.PipePumps) != 2 {
		t.Errorf("pumps: got %v", e.PipePumps)
	}
	if e.HypertubeJunctions != 2 {
		t.Errorf("hypertubes: got %d, want one entrance and one junction", e.HypertubeJunctions)
	}
}

func TestVehicleFuel(t *testing.T) {
	e := NewExtractedData(false)
	e.InventoryStacks["Full.FuelInventory"] = []InventoryStack{{rawClass: "Fuel", numItems: 99}}
	e.InventoryStacks["Empty.FuelInventory"] = nil
	old := map[string]string{"Old": "Coal", "OldEmpty": ""}
	tests := []struct {
		vehicle, fuel string
		known         bool
	}{
		{"Full", "Fuel", true},
		{"Empty", "", true},
		{"Old", "Coal", true},
		{"OldEmpty", "", true},
		{"NoData", "", false},
	}
	for _, tt := range tests {
		if fuel, known := e.vehicleFuel(tt.vehicle, old); fuel != tt.fuel || known != tt.known {
			t.Errorf("%s: got %q (known: %v)", tt.vehicle, fuel, known)
		}
	}
}

func TestStorageSlots(t *testing.T) {
	if err := LoadDataFiles(""); err != nil {
		t.Fatal(err)
	}
	got := calculateStorageAnalytics(AnalyticsInput{
		Buildings: map[string]int{
			"/Game/X/Build_StorageContainerMk1.Build_StorageContainerMk1_C": 1,
			"/Game/X/Build_StorageContainerMk2.Build_StorageContainerMk2_C": 1,
			"/Game/X/Build_StorageIntegrated.Build_StorageIntegrated_C":     1,
		},
		StorageContainerDetails: []StorageContainerDetail{
			{Type: "/Game/X/Build_StoragePlayer.Build_StoragePlayer_C"},
			{Type: "/Game/FactoryGame/Buildable/Factory/StoragePlayer/Build_StorageIntegrated.Build_StorageIntegrated_C"},
			{Type: "/Game/X/Build_StorageMedkit.Build_StorageMedkit_C"},
			{Type: "/Game/X/Build_StorageBlueprint.Build_StorageBlueprint_C"},
		},
	})
	if want := 24 + 48 + 25 + 2*25 + 40; got["total_slots"] != want {
		t.Errorf("got %v slots, want %d", got["total_slots"], want)
	}
}

func TestStationLetters(t *testing.T) {
	for n, want := range map[int]string{1: "A", 26: "Z", 27: "AA", 52: "AZ", 53: "BA", 703: "AAA"} {
		if got := stationLetters(n); got != want {
			t.Errorf("station %d: got %s, want %s", n, got, want)
		}
	}
}
