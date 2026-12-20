package extraction

import "strings"

// Anything that can actually put power into a circuit. If a circuit has none
// of these on it, nothing attached to it is running.
var circuitPowerSourceMarkers = []string{
	"generator",          // every generator type
	"alienpowerbuilding", // APA
	"powerstorage",       // can discharge back into the circuit
}

// locomotivePower is what the save has on a single locomotive.
type locomotivePower struct {
	drawMW  float64
	hasDraw bool
	powered bool
}

// ResolvePowerCircuits tags every building with the circuit it sits on and
// whether that circuit gets power from somewhere, then adds up what the
// locomotives are drawing.
//
// The reason this exists: train stations and freight platforms get their power
// down the third rail, so checking WireCount on them tells you nothing (it's
// always 0). Connected track ends up sharing a circuit though, so we can look
// at which circuit a station landed in and whether a generator feeds it.
//
// Needs to run after streaming and before the power pass.
func (e *ExtractedData) ResolvePowerCircuits() {
	powered := e.poweredCircuits()

	for _, c := range e.PowerGrid.Circuits {
		for _, comp := range c.Components {
			// Entries look like "<building>.PowerConnection", so drop the last
			// segment to get back to the building. Things that aren't owned by a
			// building (ThirdRail4 and friends) just won't match anything.
			owner := stripLastComponent(comp)
			if loco, ok := e.locomotivePower[owner]; ok {
				loco.powered = loco.powered || powered[c.ID]
				continue
			}
			bf, ok := e.BuildingFacts[owner]
			if !ok || bf == nil {
				continue
			}
			bf.CircuitID = c.ID
			bf.HasCircuit = true
			// A building can have more than one connection. If any of them is on
			// a live circuit, it's powered.
			if powered[c.ID] {
				bf.CircuitHasGenerator = true
			}
		}
	}

	e.sumLocomotivePower()
}

// poweredCircuits returns the IDs of all circuits that have a power source,
// either their own or one behind a power switch.
//
// The game keeps a separate circuit on each side of a switch, even while it's
// on. So a rail network behind a switch has no generator in its own circuit
// and would look dead if we didn't follow the switches.
func (e *ExtractedData) poweredCircuits() map[int32]bool {
	powered := make(map[int32]bool)
	switchCircuits := make(map[string][]int32)

	for _, c := range e.PowerGrid.Circuits {
		for _, comp := range c.Components {
			if owner := stripLastComponent(comp); e.closedPowerSwitches[owner] {
				switchCircuits[owner] = append(switchCircuits[owner], c.ID)
			}
			if !powered[c.ID] && isPowerSource(comp) {
				powered[c.ID] = true
			}
		}
	}

	// Power can pass through several switches in a row, so keep going until
	// nothing new lights up.
	for changed := true; changed; {
		changed = false
		for _, ids := range switchCircuits {
			live := false
			for _, id := range ids {
				live = live || powered[id]
			}
			if !live {
				continue
			}
			for _, id := range ids {
				if !powered[id] {
					powered[id] = true
					changed = true
				}
			}
		}
	}
	return powered
}

func isPowerSource(component string) bool {
	low := strings.ToLower(component)
	for _, marker := range circuitPowerSourceMarkers {
		if strings.Contains(low, marker) {
			return true
		}
	}
	return false
}

// sumLocomotivePower totals up the locomotives. Ones without power on the
// track aren't drawing anything, so they only get counted.
func (e *ExtractedData) sumLocomotivePower() {
	e.Trains.LocomotivePowerMW = 0
	e.Trains.UnpoweredLocomotives = 0

	// Sorted so the sum is the same on every run.
	for _, name := range sortedKeys(e.locomotivePower) {
		loco := e.locomotivePower[name]
		switch {
		case !loco.powered:
			e.Trains.UnpoweredLocomotives++
		case loco.hasDraw:
			e.Trains.LocomotivePowerMW += loco.drawMW
		default:
			// Nothing stored, but it needs at least the minimum.
			e.Trains.LocomotivePowerMW += getConsumerBasePower("locomotive")
		}
	}
}
