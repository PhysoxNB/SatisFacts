package extraction

import (
	"testing"

	"satisfacts/parser"
)

func TestIdleGeneratorsGiveNoPower(t *testing.T) {
	const fuel = "/Game/FactoryGame/Buildable/Factory/GeneratorFuel/Build_GeneratorFuel.Build_GeneratorFuel_C"
	const apa = "/Game/FactoryGame/Buildable/Factory/AlienPower/Build_AlienPowerBuilding.Build_AlienPowerBuilding_C"
	types := map[string]string{"running": fuel, "idle": fuel, "paused": fuel, "apa": apa}
	facts := map[string]*BuildingFacts{
		"running": {WireCount: 1, HasIsProducing: true, IsProducing: true, HasCurrentPotential: true, CurrentPotential: 2,
			HasDynamicProductionCapacity: true, DynamicProductionCapacity: 500},
		// has run before, but no mIsProducing means it's idle now
		"idle":   {WireCount: 1, HasProductivityMonitor: true, HasCurrentPotential: true, CurrentPotential: 2},
		"paused": {WireCount: 1, IsProductionPaused: true},
		"apa":    {WireCount: 1, HasBaseProduction: true, BaseProduction: 500},
	}
	data := ExtractGeneratorPower(types, facts, nil, nil)

	if data.ActiveGenerators != 1 || data.ActiveCapacityMW != 500 {
		t.Errorf("active: got %d generators, %v MW", data.ActiveGenerators, data.ActiveCapacityMW)
	}
	if data.StandbyGenerators != 2 || data.StandbyCapacityMW != 750 {
		t.Errorf("standby: got %d generators, %v MW", data.StandbyGenerators, data.StandbyCapacityMW)
	}
	if data.TheoreticalMaxMW != 1250 {
		t.Errorf("max should leave the APA out, got %v MW", data.TheoreticalMaxMW)
	}
	want := map[string]string{"running": "Running", "idle": "Standby", "paused": "Standby", "apa": "Running"}
	for _, g := range data.Generators {
		if g.Status != want[g.InstanceName] {
			t.Errorf("%s: got %s (%s)", g.InstanceName, g.Status, g.Reason)
		}
	}
}

func TestIdleNuclearPlant(t *testing.T) {
	var waste NuclearWasteData
	for _, producing := range []bool{true, false} {
		extractNuclearPlant(&BuildingFacts{
			WireCount: 1, IsProducing: producing, CurrentPotential: 2,
			CurrentFuelClass: "/Game/X/Desc_NuclearFuelRod.Desc_NuclearFuelRod_C",
		}, "plant", &waste, nil)
	}
	got := calculateNuclearWasteAnalytics(AnalyticsInput{NuclearWaste: waste})
	if got["plant_count"] != 2 || got["total_power_output"] != 5000.0 || got["total_waste_production"] != 20.0 {
		t.Errorf("got %v plants, %v MW, %v waste", got["plant_count"], got["total_power_output"], got["total_waste_production"])
	}
}

func TestCollectedFromBothLists(t *testing.T) {
	if err := LoadDataFiles(""); err != nil {
		t.Fatal(err)
	}
	slugs := sortedKeys(collectiblePositionsLoaded.PowerSlugs.Blue)[:2]
	e := NewExtractedData(false)
	e.ProcessCollectables1([]parser.ObjectRef{{PathName: slugs[0]}})
	e.ProcessDestroyedActors([]*parser.Level{{DestroyedActors: []parser.ObjectRef{{PathName: slugs[0]}, {PathName: slugs[1]}}}})
	if n := len(e.CollectedCollectibles.PowerSlugsBlue); n != 2 {
		t.Errorf("got %d collected slugs, want 2", n)
	}
}
