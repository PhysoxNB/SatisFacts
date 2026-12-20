package extraction

import (
	"testing"

	"satisfacts/parser"
)

func TestInventoryFill(t *testing.T) {
	if err := LoadDataFiles(""); err != nil {
		t.Fatal(err)
	}
	const (
		water = "/Game/X/Desc_Water.Desc_Water_C"
		screw = "/Game/X/Desc_IronScrew.Desc_IronScrew_C"
	)
	tests := []struct {
		name     string
		item     string
		amount   int
		slotSize []interface{}
		slots    int
		want     int
		known    bool
	}{
		{"old fluid wagon, half full", water, 800000, []interface{}{int32(1600000)}, 1, 50, true},
		{"new fluid wagon, same amount", water, 800000, []interface{}{int32(2400000)}, 1, 33, true},
		{"a few drops", water, 7363, []interface{}{int32(1600000)}, 1, 0, true},
		{"full platform", water, 3200000, []interface{}{int32(3200000)}, 1, 100, true},
		{"no size in the save", water, 800000, nil, 1, 0, false},
		{"one of two slots full of screws", screw, 500, []interface{}{int32(0), int32(0)}, 2, 50, true},
	}
	for _, tt := range tests {
		e := NewExtractedData(false)
		stacks := []InventoryStack{{rawClass: tt.item, numItems: tt.amount, StackSize: GetStackSize(tt.item)}}
		obj := &parser.SaveObject{Properties: map[string]parser.Property{}}
		if tt.slotSize != nil {
			obj.Properties["mArbitrarySlotSizes"] = parser.Property{Value: map[string]interface{}{"items": tt.slotSize}}
		}
		e.InventoryStacks["inv"] = stacks
		e.InventoryTotalSlots["inv"] = tt.slots
		e.inventoryFluidCapacity["inv"] = fluidCapacity(obj, stacks)
		if got, ok := e.inventoryFill("inv"); got != tt.want || ok != tt.known {
			t.Errorf("%s: got %d%% (known: %v), want %d%% (%v)", tt.name, got, ok, tt.want, tt.known)
		}
	}
}
