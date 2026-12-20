package extraction

import "testing"

func TestManufacturerStatus(t *testing.T) {
	if err := LoadRecipes(""); err != nil {
		t.Fatal(err)
	}
	if err := LoadDataFiles(""); err != nil {
		t.Fatal(err)
	}
	defer SetItemDisplayLanguage("en")

	const (
		ingot    = "/Game/X/Desc_IronIngot.Desc_IronIngot_C"
		plate    = "/Game/X/Desc_IronPlate.Desc_IronPlate_C"
		canister = "/Game/X/Desc_Fuel.Desc_Fuel_C"
		recipe   = "/Game/FactoryGame/Recipes/Constructor/Recipe_IronPlate.Recipe_IronPlate_C"
	)
	// Iron Plate: 3 ingots in, 2 plates out, plates stack to 200.
	tests := []struct {
		name        string
		in, out     int
		clock       float32
		sloops      float32
		isProducing bool
		want        string
	}{
		{"enough of everything", 3, 198, 100, 0, false, "Idle"},
		{"no room for the next cycle", 3, 199, 100, 0, false, "Blocked"},
		{"too few ingots", 2, 0, 100, 0, false, "Starving"},
		{"overclocked still makes 2 at a time", 3, 197, 250, 0, false, "Idle"},
		{"underclocked too", 3, 199, 10, 0, false, "Blocked"},
		{"somersloop makes 4 at a time", 3, 197, 100, 1, false, "Blocked"},
		{"running on its last ingots", 0, 0, 100, 0, true, "Running"},
	}
	for _, lang := range []string{"en", "de"} {
		SetItemDisplayLanguage(lang)
		for _, tt := range tests {
			stack := func(path string, n int) []InventoryStack {
				return []InventoryStack{{Item: CleanItemName(path), Count: float64(n), rawClass: path}}
			}
			draw := float32(0.1)
			if tt.isProducing {
				draw = 4
			}
			const id = "L.Constructor"
			data := ExtractPowerConsumption(
				map[string]*BuildingFacts{id: {
					TypePath: "/Game/X/Build_ConstructorMk1.Build_ConstructorMk1_C", PowerInfoRef: "p", WireCount: 1,
					HasTargetConsumption: true, TargetConsumption: draw, HasProductivityMonitor: true,
					HasIsProducing: tt.isProducing, IsProducing: tt.isProducing,
				}},
				nil,
				map[string]ResolvedInventory{id: {InputStacks: stack(ingot, tt.in), OutputStacks: stack(plate, tt.out)}},
				map[string]string{id: recipe},
				map[string]float32{id: tt.clock},
				map[string]float32{id: tt.sloops},
				nil, nil,
			)
			if got := data.Consumers[0].Status; got != tt.want {
				t.Errorf("%s (%s): got %s, want %s", tt.name, lang, got, tt.want)
			}
		}
	}

	if isFluidItem(canister) || !isFluidItem("/Game/X/Desc_LiquidFuel.Desc_LiquidFuel_C") {
		t.Error("packaged fuel is a solid, fuel is a fluid")
	}
}

// Nothing in the game uses more than 100 m³ of a fluid per cycle, so a bigger
// number means it was entered in liters.
func TestRecipeFluidsInCubicMeters(t *testing.T) {
	if err := LoadRecipes(""); err != nil {
		t.Fatal(err)
	}
	if err := LoadDataFiles(""); err != nil {
		t.Fatal(err)
	}
	for _, recipe := range recipeMap {
		for _, item := range append(append([]RecipeProduct{}, recipe.Ingredients...), recipe.Products...) {
			if isFluidItem("Desc_"+item.Item+"_C") && item.Amount > 100 {
				t.Errorf("%s: %v m³ of %s", recipe.Name, item.Amount, item.Item)
			}
		}
	}
}
