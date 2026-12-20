package extraction

import (
	"encoding/json"
	"strings"
)

// RecipeProduct represents a product output of a recipe.
type RecipeProduct struct {
	Item   string  `json:"item"`
	Amount float64 `json:"amount"`
}

// Recipe represents a crafting recipe.
type Recipe struct {
	Name        string          `json:"name"`
	ClassName   string          `json:"className"`
	Ingredients []RecipeProduct `json:"ingredients"`
	Products    []RecipeProduct `json:"products"`
	Duration    float64         `json:"duration"`
	ProducedIn  []string        `json:"producedIn"`
}

var recipeMap map[string]*Recipe

// LoadRecipes loads recipes from the embedded JSON file.
func LoadRecipes(path string) error {
	data, err := dataFilesFS.ReadFile("report/data/recipes.json")
	if err != nil {
		return err
	}
	recipeMap = make(map[string]*Recipe)
	if err := json.Unmarshal(data, &recipeMap); err != nil {
		return err
	}
	return nil
}

// GetPerCycleOutputs returns a recipe's per-cycle outputs, or nil if we don't
// know the recipe or it has no products.
func GetPerCycleOutputs(recipePath string) []RecipeProduct {
	if recipePath == "" || recipeMap == nil {
		return nil
	}
	recipe, ok := recipeMap[recipePath]
	if !ok || recipe.Products == nil {
		return nil
	}
	return recipe.Products
}

// GetRecipeIngredients returns a recipe's ingredients, or nil if we don't
// know the recipe or it has no ingredients.
func GetRecipeIngredients(recipePath string) []RecipeProduct {
	if recipePath == "" || recipeMap == nil {
		return nil
	}
	recipe, ok := recipeMap[recipePath]
	if !ok || recipe.Ingredients == nil {
		return nil
	}
	return recipe.Ingredients
}

// itemClass pulls the class name off an item path, e.g.
// "/Game/.../Desc_IronPlate.Desc_IronPlate_C" -> "Desc_IronPlate_C".
func itemClass(itemPath string) string {
	if idx := strings.LastIndex(itemPath, "/"); idx >= 0 {
		itemPath = itemPath[idx+1:]
	}
	if idx := strings.Index(itemPath, "."); idx >= 0 {
		itemPath = itemPath[idx+1:]
	}
	return itemPath
}

// recipeItem is an item path written the way recipes.json does, e.g. "IronPlate".
func recipeItem(itemPath string) string {
	return strings.TrimPrefix(strings.TrimSuffix(itemClass(itemPath), "_C"), "Desc_")
}

// Names that usually mean fluid or gas. Only used for modded items, everything
// from the base game is in item_stacks.json.
var fluidNames = []string{"water", "fuel", "oil", "liquid", "gas", "acid", "solution", "residue"}

// isFluidItem reports whether an item is a fluid or gas.
func isFluidItem(itemPath string) bool {
	class := itemClass(itemPath)
	if itemStacksLoaded != nil {
		if _, ok := itemStacksLoaded.StackSizes[class]; ok {
			return false
		}
		for _, fluid := range itemStacksLoaded.Fluids {
			if fluid == class {
				return true
			}
		}
	}
	lower := strings.ToLower(class)
	if strings.Contains(lower, "packaged") {
		return false
	}
	for _, name := range fluidNames {
		if strings.Contains(lower, name) {
			return true
		}
	}
	return false
}

// GetStackSize returns how many of an item fit in one slot. Unknown items get
// 100, the most common size.
func GetStackSize(itemPath string) int {
	if itemStacksLoaded != nil {
		if size, ok := itemStacksLoaded.StackSizes[itemClass(itemPath)]; ok {
			return size
		}
	}
	return 100
}

// GetBuildingOutputStackSize is the max a building output slot holds. Fluids and
// gases cap at 50m³ per slot; solids just use the normal stack size.
func GetBuildingOutputStackSize(itemPath string) int {
	if isFluidItem(itemPath) {
		return 50
	}
	return GetStackSize(itemPath)
}

// hasRecipeInputs reports whether there's enough of every ingredient for one
// more cycle.
func hasRecipeInputs(ingredients []RecipeProduct, stacks []InventoryStack) bool {
	for _, ing := range ingredients {
		have := 0.0
		for _, stack := range stacks {
			if recipeItem(stack.rawClass) == ing.Item {
				have += stack.Count
			}
		}
		if have < ing.Amount {
			return false
		}
	}
	return true
}

// isOutputFull reports whether the next cycle wouldn't fit anymore. Somersloops
// add items to a cycle. The clock speed doesn't, it only makes cycles shorter.
func isOutputFull(products []RecipeProduct, stacks []InventoryStack, sloopMult float64) bool {
	for _, stack := range stacks {
		for _, p := range products {
			if recipeItem(stack.rawClass) == p.Item &&
				stack.Count+p.Amount*sloopMult > float64(GetBuildingOutputStackSize(stack.rawClass)) {
				return true
			}
		}
	}
	return false
}
