// Package planning implements "mealie mealplan", "mealie list" (shopping lists) and "mealie cookbook".
package planning

// MealplanCmd is the "mealie mealplan" command group.
type MealplanCmd struct {
	List    MealplanListCmd    `cmd:"" help:"List meal plan entries."`
	Get     MealplanGetCmd     `cmd:"" help:"Get a meal plan entry."`
	Create  MealplanCreateCmd  `cmd:"" help:"Create a meal plan entry."`
	Update  MealplanUpdateCmd  `cmd:"" help:"Update a meal plan entry (read, merge, write)."`
	Delete  MealplanDeleteCmd  `cmd:"" help:"Delete a meal plan entry."`
	Today   MealplanTodayCmd   `cmd:"" help:"Today's meal plan entries."`
	Random  MealplanRandomCmd  `cmd:"" help:"Create a meal plan entry with a random recipe."`
	Reorder MealplanReorderCmd `cmd:"" help:"Reorder the entries of one or more days."`
	Rule    RuleCmd            `cmd:"" help:"Meal plan rules used by random entries."`
	Ical    IcalCmd            `cmd:"" name:"ical" help:"iCal feed token and feed download."`
}

// ListCmd is the "mealie list" command group.
type ListCmd struct {
	List          ShoppingListListCmd   `cmd:"" help:"List shopping lists."`
	Get           ShoppingListGetCmd    `cmd:"" help:"Get a shopping list with its items."`
	Create        ShoppingListCreateCmd `cmd:"" help:"Create a shopping list."`
	Update        ShoppingListUpdateCmd `cmd:"" help:"Update a shopping list (read, merge, write)."`
	Delete        ShoppingListDeleteCmd `cmd:"" help:"Delete a shopping list."`
	LabelSettings LabelSettingsCmd      `cmd:"" name:"label-settings" help:"Replace the label settings of a shopping list."`
	AddRecipes    AddRecipesCmd         `cmd:"" name:"add-recipes" help:"Add the ingredients of several recipes to a shopping list."`
	AddRecipe     AddRecipeCmd          `cmd:"" name:"add-recipe" help:"Add the ingredients of one recipe to a shopping list."`
	RemoveRecipe  RemoveRecipeCmd       `cmd:"" name:"remove-recipe" help:"Remove the ingredients of one recipe from a shopping list."`
	Item          ItemCmd               `cmd:"" help:"Shopping list items."`
}

// CookbookCmd is the "mealie cookbook" command group.
type CookbookCmd struct {
	List       CookbookListCmd       `cmd:"" help:"List cookbooks."`
	Get        CookbookGetCmd        `cmd:"" help:"Get a cookbook by id or slug."`
	Create     CookbookCreateCmd     `cmd:"" help:"Create a cookbook."`
	Update     CookbookUpdateCmd     `cmd:"" help:"Update a cookbook (read, merge, write)."`
	UpdateMany CookbookUpdateManyCmd `cmd:"" name:"update-many" help:"Update several cookbooks from a JSON array."`
	Delete     CookbookDeleteCmd     `cmd:"" help:"Delete a cookbook."`
	Pdf        CookbookPdfCmd        `cmd:"" help:"Download a cookbook as PDF."`
}
