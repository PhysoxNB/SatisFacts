package extraction

import "testing"

func TestPowerThroughSwitches(t *testing.T) {
	// generator - switch A - (nothing) - switch B - rails
	build := func(closed ...string) *ExtractedData {
		e := NewExtractedData(false)
		e.PowerGrid.Circuits = []CircuitInfo{
			{ID: 1, Components: []string{"L.Station.PowerConnection", "L.Loco.SlidingShoe", "L.Parked.SlidingShoe", "L.SwitchB.PowerConnection1"}},
			{ID: 2, Components: []string{"L.SwitchB.PowerConnection2", "L.SwitchA.PowerConnection1"}},
			{ID: 3, Components: []string{"L.SwitchA.PowerConnection2", "L.Build_GeneratorFuel_C_1.PowerConnection"}},
		}
		e.BuildingFacts["L.Station"] = &BuildingFacts{}
		e.locomotivePower["L.Loco"] = &locomotivePower{drawMW: 80, hasDraw: true}
		e.locomotivePower["L.Parked"] = &locomotivePower{drawMW: 25, hasDraw: true}
		for _, name := range closed {
			e.closedPowerSwitches[name] = true
		}
		e.ResolvePowerCircuits()
		return e
	}

	on := build("L.SwitchA", "L.SwitchB")
	if !on.BuildingFacts["L.Station"].CircuitHasGenerator {
		t.Error("station should get power through both switches")
	}
	if on.Trains.LocomotivePowerMW != 105 || on.Trains.UnpoweredLocomotives != 0 {
		t.Errorf("switches on: got %v MW, %d unpowered", on.Trains.LocomotivePowerMW, on.Trains.UnpoweredLocomotives)
	}

	off := build("L.SwitchB")
	if off.BuildingFacts["L.Station"].CircuitHasGenerator {
		t.Error("station should be dead with switch A off")
	}
	if off.Trains.LocomotivePowerMW != 0 || off.Trains.UnpoweredLocomotives != 2 {
		t.Errorf("switch A off: got %v MW, %d unpowered", off.Trains.LocomotivePowerMW, off.Trains.UnpoweredLocomotives)
	}
}

func TestHypertubePowerStatus(t *testing.T) {
	if mw, _, status, _ := hypertubePowerStatus(10, 10, &BuildingFacts{WireCount: 1}); mw != 10 || status != "Running" {
		t.Errorf("wired entrance: got %v MW, %s", mw, status)
	}
	if mw, _, status, _ := hypertubePowerStatus(10, 10, &BuildingFacts{}); mw != 0 || status != "Standby" {
		t.Errorf("entrance without a wire: got %v MW, %s", mw, status)
	}
}

func TestLightPowerStatus(t *testing.T) {
	wired := &BuildingFacts{WireCount: 1}
	if mw, _, status, _ := lightPowerStatus(6, 6, wired); mw != 6 || status != "Running" {
		t.Errorf("light on: got %v MW, %s", mw, status)
	}
	if mw, _, status, _ := lightPowerStatus(0, 6, wired); mw != 0 || status != "Idle" {
		t.Errorf("light off: got %v MW, %s", mw, status)
	}
	if mw, _, status, _ := lightPowerStatus(6, 6, &BuildingFacts{}); mw != 0 || status != "Standby" {
		t.Errorf("light without a wire: got %v MW, %s", mw, status)
	}
}

func TestTruckStationPower(t *testing.T) {
	if err := LoadDataFiles(""); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"TruckStation", "FluidTruckStation"} {
		typePath := "/Game/FactoryGame/Buildable/Factory/" + name + "/Build_" + name + ".Build_" + name + "_C"
		station := func(mw float32, wires int) *BuildingFacts {
			return &BuildingFacts{TypePath: typePath, PowerInfoRef: "p", TargetConsumption: mw, HasTargetConsumption: true, WireCount: wires}
		}
		data := ExtractPowerConsumption(map[string]*BuildingFacts{
			"a": station(20, 1), "b": station(0.1, 1), "c": station(0.1, 0),
		}, nil, nil, nil, nil, nil, nil, nil)
		if len(data.Consumers) != 3 {
			t.Fatalf("%s: got %d consumers, want 3", name, len(data.Consumers))
		}
		for i, want := range []string{"Running", "Idle", "Standby"} {
			if c := data.Consumers[i]; c.Status != want || c.MaxMW != 20 {
				t.Errorf("%s: got %s with %v MW max, want %s with 20", name, c.Status, c.MaxMW, want)
			}
		}
	}
}
