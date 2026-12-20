package extraction

import "testing"

func TestSomersloopCount(t *testing.T) {
	const manufacturer = "/Game/FactoryGame/Buildable/Factory/ManufacturerMk1/Build_ManufacturerMk1.Build_ManufacturerMk1_C"
	for boost, want := range map[float32]float32{1.25: 1, 1.5: 2, 1.75: 3, 2: 4} {
		_, sloops, _ := ExtractClockSpeeds(map[string]*BuildingFacts{
			"m": {TypePath: manufacturer, CurrentProductionBoost: boost, HasCurrentProductionBoost: true},
		})
		if sloops["m"] != want {
			t.Errorf("boost %v: got %v sloops, want %v", boost, sloops["m"], want)
		}
		if got := sloopMultiplier(ClassNameLower(manufacturer), want); got != float64(boost) {
			t.Errorf("%v sloops: got %vx, want %vx", want, got, boost)
		}
	}
}
