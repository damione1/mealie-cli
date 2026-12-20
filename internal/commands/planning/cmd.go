// Package planning implements "mealie mealplan", "mealie list" (shopping lists) and "mealie cookbook".
package planning

import (
	"net/http"
	"net/url"

	"github.com/damione1/mealie-cli/internal/cmdutil"
)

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

// arrayBody returns the --data body of bulk endpoints, which take a JSON array and have no field flags.
func arrayBody(env *cmdutil.Env, d *cmdutil.DataFlags) (any, error) {
	if !d.HasData() {
		return nil, cmdutil.Usagef("this command needs a JSON array in --data or --file")
	}
	body, err := d.Body(env, nil)
	if err != nil {
		return nil, err
	}
	if _, ok := body.([]any); !ok {
		return nil, cmdutil.Usagef("this command needs a JSON array in --data or --file")
	}
	return body, nil
}

// get sends a GET through the configured client. It is used where the generated method takes an anonymous union
// path parameter that cannot be built outside the mealie package (cookbook id or slug).
func get(env *cmdutil.Env, path string) (*http.Response, error) {
	c := env.Client()
	base, err := url.Parse(c.Server)
	if err != nil {
		return nil, cmdutil.Configf("invalid server URL: %v", err)
	}
	u, err := base.Parse("." + path)
	if err != nil {
		return nil, cmdutil.Internalf("building URL: %v", err)
	}
	req, err := http.NewRequestWithContext(env.Ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, cmdutil.Internalf("building request: %v", err)
	}
	for _, edit := range c.RequestEditors {
		if err := edit(env.Ctx, req); err != nil {
			return nil, err
		}
	}
	return c.Client.Do(req)
}
