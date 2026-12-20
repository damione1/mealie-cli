package planning

import (
	"io"
	"net/http"

	"github.com/damione1/mealie-cli/internal/cmdutil"
	"github.com/damione1/mealie-cli/internal/mealie"
)

// ShoppingListListCmd is "mealie list list".
type ShoppingListListCmd struct {
	cmdutil.PageFlags
}

func (c *ShoppingListListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_shopping_lists_get"}
}

func (c *ShoppingListListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "name", "createdAt", "updatedAt"}
}

func (c *ShoppingListListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetAllApiHouseholdsShoppingListsGetParams{}
	if err := c.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiHouseholdsShoppingListsGet(env.Ctx, params, edit)
	})
}

// ShoppingListGetCmd is "mealie list get <id>".
type ShoppingListGetCmd struct {
	ID string `arg:"" help:"Shopping list id."`
}

func (c *ShoppingListGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_shopping_lists__item_id__get"}
}

func (c *ShoppingListGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiHouseholdsShoppingListsItemIdGet(env.Ctx, c.ID, nil))
}

// ShoppingListCreateCmd is "mealie list create".
type ShoppingListCreateCmd struct {
	cmdutil.DataFlags
	Name *string `name:"name" help:"List name."`
}

func (c *ShoppingListCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_shopping_lists_post"}
}

func (c *ShoppingListCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"name": c.Name})
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsShoppingListsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ShoppingListUpdateCmd is "mealie list update <id>".
type ShoppingListUpdateCmd struct {
	ID string `arg:"" help:"Shopping list id."`
	cmdutil.UpdateFlags
	Name *string `name:"name" help:"List name."`
}

func (c *ShoppingListUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_shopping_lists__item_id__put"}
}

func (c *ShoppingListUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	client := env.Client()
	return env.Update(&c.UpdateFlags, cmdutil.Fields{"name": c.Name},
		func() (*http.Response, error) {
			return client.GetOneApiHouseholdsShoppingListsItemIdGet(env.Ctx, c.ID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return client.UpdateOneApiHouseholdsShoppingListsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// ShoppingListDeleteCmd is "mealie list delete <id>".
type ShoppingListDeleteCmd struct {
	ID string `arg:"" help:"Shopping list id."`
}

func (c *ShoppingListDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_shopping_lists__item_id__delete"}
}

func (c *ShoppingListDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsShoppingListsItemIdDelete(env.Ctx, c.ID, nil))
}

// LabelSettingsCmd is "mealie list label-settings <id>". The body is the full array of label settings.
type LabelSettingsCmd struct {
	ID string `arg:"" help:"Shopping list id."`
	cmdutil.DataFlags
}

func (c *LabelSettingsCmd) OperationIDs() []string {
	return []string{"update_label_settings_api_households_shopping_lists__item_id__label_settings_put"}
}

func (c *LabelSettingsCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := arrayBody(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateLabelSettingsApiHouseholdsShoppingListsItemIdLabelSettingsPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// AddRecipesCmd is "mealie list add-recipes <id>".
type AddRecipesCmd struct {
	ID string `arg:"" help:"Shopping list id."`
	cmdutil.DataFlags
	RecipeIDs []string `name:"recipe-id" placeholder:"UUID" help:"Recipe id to add (repeatable). Alternative to a --data array."`
}

func (c *AddRecipesCmd) OperationIDs() []string {
	return []string{"add_recipe_ingredients_to_list_api_households_shopping_lists__item_id__recipe_post"}
}

func (c *AddRecipesCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	var body any
	switch {
	case len(c.RecipeIDs) > 0 && c.HasData():
		return cmdutil.Usagef("use either --recipe-id or --data, not both")
	case len(c.RecipeIDs) > 0:
		items := make([]map[string]any, len(c.RecipeIDs))
		for i, id := range c.RecipeIDs {
			items[i] = map[string]any{"recipeId": id}
		}
		body = items
	default:
		var err error
		if body, err = arrayBody(env, &c.DataFlags); err != nil {
			return err
		}
	}
	return env.Print(env.Client().AddRecipeIngredientsToListApiHouseholdsShoppingListsItemIdRecipePostWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// AddRecipeCmd is "mealie list add-recipe <id> <recipe-id>".
type AddRecipeCmd struct {
	ID       string `arg:"" help:"Shopping list id."`
	RecipeID string `arg:"" name:"recipe-id" help:"Recipe id."`
	cmdutil.DataFlags
	Scale *float64 `name:"scale" help:"Multiply the recipe quantities (recipeIncrementQuantity, default 1)."`
}

func (c *AddRecipeCmd) OperationIDs() []string {
	return []string{"add_single_recipe_ingredients_to_list_api_households_shopping_lists__item_id__recipe__recipe_id__post"}
}

func (c *AddRecipeCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"recipeIncrementQuantity": c.Scale})
	if err != nil {
		return err
	}
	return env.Print(env.Client().AddSingleRecipeIngredientsToListApiHouseholdsShoppingListsItemIdRecipeRecipeIdPostWithBody(env.Ctx, c.ID, c.RecipeID, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// RemoveRecipeCmd is "mealie list remove-recipe <id> <recipe-id>".
type RemoveRecipeCmd struct {
	ID       string `arg:"" help:"Shopping list id."`
	RecipeID string `arg:"" name:"recipe-id" help:"Recipe id."`
	cmdutil.DataFlags
	Scale *float64 `name:"scale" help:"Multiply the quantities removed (recipeDecrementQuantity, default 1)."`
}

func (c *RemoveRecipeCmd) OperationIDs() []string {
	return []string{"remove_recipe_ingredients_from_list_api_households_shopping_lists__item_id__recipe__recipe_id__delete_post"}
}

func (c *RemoveRecipeCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, cmdutil.Fields{"recipeDecrementQuantity": c.Scale})
	if err != nil {
		return err
	}
	return env.Print(env.Client().RemoveRecipeIngredientsFromListApiHouseholdsShoppingListsItemIdRecipeRecipeIdDeletePostWithBody(env.Ctx, c.ID, c.RecipeID, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ItemCmd is "mealie list item".
type ItemCmd struct {
	List       ItemListCmd       `cmd:"" help:"List shopping list items."`
	Get        ItemGetCmd        `cmd:"" help:"Get a shopping list item."`
	Create     ItemCreateCmd     `cmd:"" help:"Add an item to a shopping list."`
	CreateMany ItemCreateManyCmd `cmd:"" name:"create-many" help:"Add several items from a JSON array."`
	Update     ItemUpdateCmd     `cmd:"" help:"Update an item (read, merge, write). Use --checked to tick it."`
	UpdateMany ItemUpdateManyCmd `cmd:"" name:"update-many" help:"Update several items from a JSON array."`
	Delete     ItemDeleteCmd     `cmd:"" help:"Delete an item."`
	DeleteMany ItemDeleteManyCmd `cmd:"" name:"delete-many" help:"Delete several items (requires --yes)."`
}

// ItemListCmd is "mealie list item list".
type ItemListCmd struct {
	cmdutil.PageFlags
}

func (c *ItemListCmd) OperationIDs() []string {
	return []string{"get_all_api_households_shopping_items_get"}
}

func (c *ItemListCmd) Columns() cmdutil.Columns {
	return cmdutil.Columns{"id", "checked", "quantity", "unit.name", "food.name", "note", "shoppingListId"}
}

func (c *ItemListCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.GetAllApiHouseholdsShoppingItemsGetParams{}
	if err := c.Fill(params); err != nil {
		return err
	}
	return env.PrintPages(&c.PageFlags, func(edit mealie.RequestEditorFn) (*http.Response, error) {
		return env.Client().GetAllApiHouseholdsShoppingItemsGet(env.Ctx, params, edit)
	})
}

// ItemGetCmd is "mealie list item get <id>".
type ItemGetCmd struct {
	ID string `arg:"" help:"Item id."`
}

func (c *ItemGetCmd) OperationIDs() []string {
	return []string{"get_one_api_households_shopping_items__item_id__get"}
}

func (c *ItemGetCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().GetOneApiHouseholdsShoppingItemsItemIdGet(env.Ctx, c.ID, nil))
}

// ItemFields are the field flags shared by item create and update.
type ItemFields struct {
	ListID   *string  `name:"list-id" placeholder:"UUID" help:"Shopping list id."`
	Note     *string  `name:"note" help:"Free text, or the item name when no food is set."`
	Quantity *float64 `name:"quantity" help:"Quantity."`
	FoodID   *string  `name:"food-id" placeholder:"UUID" help:"Food id."`
	UnitID   *string  `name:"unit-id" placeholder:"UUID" help:"Unit id."`
	LabelID  *string  `name:"label-id" placeholder:"UUID" help:"Label id."`
	Checked  *bool    `name:"checked" negatable:"" help:"Tick the item (--no-checked unticks it)."`
}

func (f *ItemFields) fields() cmdutil.Fields {
	return cmdutil.Fields{
		"shoppingListId": f.ListID, "note": f.Note, "quantity": f.Quantity, "foodId": f.FoodID,
		"unitId": f.UnitID, "labelId": f.LabelID, "checked": f.Checked,
	}
}

// ItemCreateCmd is "mealie list item create".
type ItemCreateCmd struct {
	cmdutil.DataFlags
	ItemFields
}

func (c *ItemCreateCmd) OperationIDs() []string {
	return []string{"create_one_api_households_shopping_items_post"}
}

func (c *ItemCreateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := c.Body(env, c.fields())
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateOneApiHouseholdsShoppingItemsPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ItemCreateManyCmd is "mealie list item create-many".
type ItemCreateManyCmd struct {
	cmdutil.DataFlags
}

func (c *ItemCreateManyCmd) OperationIDs() []string {
	return []string{"create_many_api_households_shopping_items_create_bulk_post"}
}

func (c *ItemCreateManyCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := arrayBody(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return env.Print(env.Client().CreateManyApiHouseholdsShoppingItemsCreateBulkPostWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ItemUpdateCmd is "mealie list item update <id>".
type ItemUpdateCmd struct {
	ID string `arg:"" help:"Item id."`
	cmdutil.UpdateFlags
	ItemFields
}

func (c *ItemUpdateCmd) OperationIDs() []string {
	return []string{"update_one_api_households_shopping_items__item_id__put"}
}

func (c *ItemUpdateCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	client := env.Client()
	return env.Update(&c.UpdateFlags, c.fields(),
		func() (*http.Response, error) {
			return client.GetOneApiHouseholdsShoppingItemsItemIdGet(env.Ctx, c.ID, nil)
		},
		func(body io.Reader) (*http.Response, error) {
			return client.UpdateOneApiHouseholdsShoppingItemsItemIdPutWithBody(env.Ctx, c.ID, nil, cmdutil.JSON, body)
		})
}

// ItemUpdateManyCmd is "mealie list item update-many".
type ItemUpdateManyCmd struct {
	cmdutil.DataFlags
}

func (c *ItemUpdateManyCmd) OperationIDs() []string {
	return []string{"update_many_api_households_shopping_items_put"}
}

func (c *ItemUpdateManyCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	body, err := arrayBody(env, &c.DataFlags)
	if err != nil {
		return err
	}
	return env.Print(env.Client().UpdateManyApiHouseholdsShoppingItemsPutWithBody(env.Ctx, nil, cmdutil.JSON, cmdutil.Reader(body)))
}

// ItemDeleteCmd is "mealie list item delete <id>".
type ItemDeleteCmd struct {
	ID string `arg:"" help:"Item id."`
}

func (c *ItemDeleteCmd) OperationIDs() []string {
	return []string{"delete_one_api_households_shopping_items__item_id__delete"}
}

func (c *ItemDeleteCmd) Run(env *cmdutil.Env) error {
	if err := env.RequireAuth(); err != nil {
		return err
	}
	return env.Print(env.Client().DeleteOneApiHouseholdsShoppingItemsItemIdDelete(env.Ctx, c.ID, nil))
}

// ItemDeleteManyCmd is "mealie list item delete-many --id ID... --yes".
type ItemDeleteManyCmd struct {
	IDs []string `name:"id" required:"" placeholder:"UUID" help:"Item id to delete (repeatable)."`
	cmdutil.YesFlag
}

func (c *ItemDeleteManyCmd) OperationIDs() []string {
	return []string{"delete_many_api_households_shopping_items_delete"}
}

func (c *ItemDeleteManyCmd) Run(env *cmdutil.Env) error {
	if err := c.Confirm("list item delete-many"); err != nil {
		return err
	}
	if err := env.RequireAuth(); err != nil {
		return err
	}
	params := &mealie.DeleteManyApiHouseholdsShoppingItemsDeleteParams{Ids: &c.IDs}
	return env.Print(env.Client().DeleteManyApiHouseholdsShoppingItemsDelete(env.Ctx, params))
}
